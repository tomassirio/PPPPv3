// Package runs owns each Pib's runs: one per game they have played. The active one is the cartridge
// their console boots and the side they fight for; the cartridge decides the side (Ruby is Magma,
// Sapphire is Aqua, Emerald chooses).
package runs

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
)

type Side string

const (
	Magma Side = "magma"
	Aqua  Side = "aqua"
)

func other(s Side) Side {
	if s == Magma {
		return Aqua
	}
	return Magma
}

type Run struct {
	ID          int64      `json:"id"`
	PibID       int64      `json:"pibId"`
	CartridgeID int64      `json:"cartridgeId"`
	Game        carts.Game `json:"game"`
	Side        Side       `json:"side"`
	Active      bool       `json:"active"`
	StartedAt   time.Time  `json:"startedAt"`
}

type SideState struct {
	Strength float64 `json:"strength"`
	Open     bool    `json:"open"`
}

var (
	ErrNoRun       = errors.New("no run")
	ErrHasRun      = errors.New("you already have a run")
	ErrSideClosed  = errors.New("side is full for now")
	ErrNoCartridge = errors.New("no cartridge for that game yet")
	ErrBadChoice   = errors.New("Ruby fights for Magma, Sapphire for Aqua; Emerald picks magma or aqua")
	ErrSameRun     = errors.New("that is the game you are playing")
	ErrTooSoon     = errors.New("you switched sides less than 4 weeks ago")
	ErrNotWeaker   = errors.New("you can only switch to the weaker side")
)

// SwitchEvery is how long a Pib waits between side switches.
const SwitchEvery = 28 * 24 * time.Hour

// Closed says whether a side of strength mine, against theirs, takes no new Pibs: it is 15% or more
// stronger. Strengths are at least 1 (see Service.Strength).
func Closed(mine, theirs float64) bool { return mine >= theirs*1.15 }

// SideOf is the side a run of g fights for: Ruby is always Magma, Sapphire always Aqua, Emerald the
// chosen one. "" when chosen does not fit g, or g is no game.
func SideOf(g carts.Game, chosen Side) Side {
	switch {
	case g == carts.GameRuby && (chosen == "" || chosen == Magma):
		return Magma
	case g == carts.GameSapphire && (chosen == "" || chosen == Aqua):
		return Aqua
	case g == carts.GameEmerald && (chosen == Magma || chosen == Aqua):
		return chosen
	}
	return ""
}

type Service struct {
	db    *pgxpool.Pool
	carts *carts.Service
	pibs  *pibs.Service
	// Strength gives each side's team strength, at least 1 each; app wires it to turf. Nil: active
	// Pibs per side.
	Strength func(ctx context.Context) (map[Side]float64, error)
}

func New(db *pgxpool.Pool, c *carts.Service, p *pibs.Service) *Service {
	return &Service{db: db, carts: c, pibs: p}
}

const cols = "id, pib_id, cartridge_id, game, side, active, started_at"

func scan(row pgx.Row) (Run, error) {
	var r Run
	err := row.Scan(&r.ID, &r.PibID, &r.CartridgeID, &r.Game, &r.Side, &r.Active, &r.StartedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNoRun
	}
	return r, err
}

// Current is the Pib's active run.
func (s *Service) Current(ctx context.Context, pibID int64) (Run, error) {
	return scan(s.db.QueryRow(ctx, "SELECT "+cols+" FROM runs WHERE pib_id = $1 AND active", pibID))
}

func (s *Service) ByID(ctx context.Context, runID int64) (Run, error) {
	return scan(s.db.QueryRow(ctx, "SELECT "+cols+" FROM runs WHERE id = $1", runID))
}

// OnSide is the Pibs whose active run fights for side, by id.
func (s *Service) OnSide(ctx context.Context, side Side) ([]int64, error) {
	rows, err := s.db.Query(ctx, "SELECT pib_id FROM runs WHERE active AND side = $1 ORDER BY pib_id", side)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

func (s *Service) strength(ctx context.Context) (map[Side]float64, error) {
	if s.Strength != nil {
		return s.Strength(ctx)
	}
	// ponytail: heads until turf wires Strength (plan C): active runs per side, at least 1.
	rows, err := s.db.Query(ctx, "SELECT side, count(*) FROM runs WHERE active GROUP BY side")
	if err != nil {
		return nil, err
	}
	n := map[Side]float64{Magma: 1, Aqua: 1}
	var side Side
	var c int
	_, err = pgx.ForEachRow(rows, []any{&side, &c}, func() error { n[side] = max(1, float64(c)); return nil })
	return n, err
}

// Sides gives each side's strength and whether it takes new Pibs.
func (s *Service) Sides(ctx context.Context) (map[Side]SideState, error) {
	st, err := s.strength(ctx)
	if err != nil {
		return nil, err
	}
	return map[Side]SideState{
		Magma: {Strength: st[Magma], Open: !Closed(st[Magma], st[Aqua])},
		Aqua:  {Strength: st[Aqua], Open: !Closed(st[Aqua], st[Magma])},
	}, nil
}

func (s *Service) cartFor(ctx context.Context, g carts.Game) (carts.Cartridge, error) {
	c, err := s.carts.ForGame(ctx, g)
	if errors.Is(err, carts.ErrNotFound) {
		return c, ErrNoCartridge
	}
	return c, err
}

// Start gives a Pib with no run their first, on the newest cartridge of game, for SideOf(game, side).
//
// ponytail: the guard reads strength outside the insert, so two Pibs starting in the same instant
// can both join a side that is just closing; one new Pib barely moves team strength.
func (s *Service) Start(ctx context.Context, pibID int64, side Side, game carts.Game) (Run, error) {
	if side = SideOf(game, side); side == "" {
		return Run{}, ErrBadChoice
	}
	c, err := s.cartFor(ctx, game)
	if err != nil {
		return Run{}, err
	}
	st, err := s.strength(ctx)
	if err != nil {
		return Run{}, err
	}
	if Closed(st[side], st[other(side)]) {
		return Run{}, ErrSideClosed
	}
	r, err := scan(s.db.QueryRow(ctx, `INSERT INTO runs (pib_id, cartridge_id, game, side)
		SELECT $1, $2, $3, $4 WHERE NOT EXISTS (SELECT 1 FROM runs WHERE pib_id = $1)
		RETURNING `+cols, pibID, c.ID, game, side))
	// ErrNoRun: the INSERT ... WHERE NOT EXISTS inserted nothing, so the Pib already had a run.
	if pgErr := (*pgconn.PgError)(nil); errors.Is(err, ErrNoRun) || errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Run{}, ErrHasRun
	}
	return r, err
}

// Switch makes the Pib's run of game active, with the side SideOf gives, starting it on the newest
// cartridge if they have none. Changing side is allowed once every SwitchEvery, only to the weaker
// side, and marks the Pib a defector; another game on the same side is free. The run left keeps its
// save and states; points it earned stay with its side.
func (s *Service) Switch(ctx context.Context, pibID int64, game carts.Game, side Side) (Run, error) {
	if side = SideOf(game, side); side == "" {
		return Run{}, ErrBadChoice
	}
	cur, err := s.Current(ctx, pibID)
	if err != nil {
		return Run{}, err
	}
	if cur.Game == game && cur.Side == side {
		return Run{}, ErrSameRun
	}
	defect := side != cur.Side
	if defect {
		p, err := s.pibs.ByID(ctx, pibID)
		if err != nil {
			return Run{}, err
		}
		if p.DefectedAt != nil && time.Since(*p.DefectedAt) < SwitchEvery {
			return Run{}, ErrTooSoon
		}
		st, err := s.strength(ctx)
		if err != nil {
			return Run{}, err
		}
		if st[side] >= st[cur.Side] {
			return Run{}, ErrNotWeaker
		}
	}
	c, err := s.cartFor(ctx, game) // used only when the Pib has no run of game yet
	if err != nil {
		return Run{}, err
	}
	var r Run
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE runs SET active = false WHERE pib_id = $1 AND active", pibID); err != nil {
			return err
		}
		var err error
		r, err = scan(tx.QueryRow(ctx, `INSERT INTO runs (pib_id, cartridge_id, game, side) VALUES ($1, $2, $3, $4)
			ON CONFLICT (pib_id, game) DO UPDATE SET active = true, side = EXCLUDED.side
			RETURNING `+cols, pibID, c.ID, game, side))
		if err != nil || !defect {
			return err
		}
		return pibs.MarkDefected(ctx, tx, pibID)
	})
	if pgErr := (*pgconn.PgError)(nil); errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Run{}, ErrSameRun // a concurrent double-click got there first
	}
	return r, err
}
