// Package runs owns each Pib's run: one per Pib, its game picked once when joining. The run is the
// cartridge their console boots and the side they fight for; the cartridge decides the side (Ruby is
// Magma, Sapphire is Aqua, Emerald chooses). Runs from before one run per Pib (migration 0010) are
// inactive rows: the archive.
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
	Tone        int        `json:"tone"` // the shade of the side's colour this Pib's name wears; unique per side among active runs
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
)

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

const cols = "id, pib_id, cartridge_id, game, side, active, started_at, coalesce(tone, 0)"

func scan(row pgx.Row) (Run, error) {
	var r Run
	err := row.Scan(&r.ID, &r.PibID, &r.CartridgeID, &r.Game, &r.Side, &r.Active, &r.StartedAt, &r.Tone)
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
	var r Run
	// A Pib starting at the same instant can take the tone first: the unique index refuses one, so retry once.
	for try := 0; try < 2; try++ {
		r, err = scan(s.db.QueryRow(ctx, `INSERT INTO runs (pib_id, cartridge_id, game, side, tone)
			SELECT $1, $2, $3, $4, (SELECT min(n) FROM generate_series(0, 1000) n
				WHERE NOT EXISTS (SELECT 1 FROM runs WHERE side = $4 AND active AND tone = n))
			WHERE NOT EXISTS (SELECT 1 FROM runs WHERE pib_id = $1)
			RETURNING `+cols, pibID, c.ID, game, side))
		if pgErr := (*pgconn.PgError)(nil); errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "runs_side_tone" {
			continue
		}
		break
	}
	// ErrNoRun: the INSERT ... WHERE NOT EXISTS inserted nothing, so the Pib already had a run.
	if pgErr := (*pgconn.PgError)(nil); errors.Is(err, ErrNoRun) || errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Run{}, ErrHasRun
	}
	return r, err
}

// Archived is every inactive run: the runs Pibs left when one run per Pib came (migration 0010).
func (s *Service) Archived(ctx context.Context) ([]Run, error) {
	rows, err := s.db.Query(ctx, "SELECT "+cols+" FROM runs WHERE NOT active ORDER BY id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Run, error) { return scan(row) })
}

// Joined is the active runs started in [from, to), oldest first: the Pibs who joined a side then.
func (s *Service) Joined(ctx context.Context, from, to time.Time) ([]Run, error) {
	rows, err := s.db.Query(ctx, "SELECT "+cols+" FROM runs WHERE active AND started_at >= $1 AND started_at < $2 ORDER BY started_at, id", from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Run, error) { return scan(r) })
}

// Tone is a name's tone for the live list: who, which side, which shade.
type Tone struct {
	Pib    int64  `json:"pib"`
	Handle string `json:"handle"`
	Name   string `json:"name"`
	Side   Side   `json:"side"`
	Tone   int    `json:"tone"`
}

// Tones is every active run's tone, with the Pib's handle and name; one Pib's when pib is not 0.
func (s *Service) Tones(ctx context.Context, pib int64) ([]Tone, error) {
	rows, err := s.db.Query(ctx, `SELECT p.id, p.handle, p.name, r.side, coalesce(r.tone, 0)
		FROM runs r JOIN pibs p ON p.id = r.pib_id WHERE r.active AND ($1 = 0 OR p.id = $1) ORDER BY r.id`, pib)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Tone])
}
