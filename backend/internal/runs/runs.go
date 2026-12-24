// Package runs owns each Pib's run: one per Pib, its game picked once when joining. The run is the
// cartridge their console boots and the side they fight for; the cartridge decides the side (Ruby is
// Aqua, Sapphire is Magma, Emerald chooses). Runs from before one run per Pib (migration 0010) are
// inactive rows: the archive.
package runs

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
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
	Tone        int        `json:"tone"`                  // the shade of the side's colour this Pib's name wears; unique per side among active runs
	EndedAt     *time.Time `json:"endedAt,omitempty"`     // a USOABDNTT run with no living Pokémon left (game over)
	EndReason   string     `json:"endReason,omitempty"`   // "nuzlocke", or "reset" (an admin's Start over)
	ClearedAt   *time.Time `json:"clearedAt,omitempty"`   // entered the Hall of Fame
	ClearedMode string     `json:"clearedMode,omitempty"` // the Pib's mode then: it sets the rates from then on (pibs.Rate)
	TierSeen    string     `json:"tierSeen,omitempty"`    // the grade whose tier-up moment the Pib has seen ('' = none: F)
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
	ErrBadChoice   = errors.New("Ruby fights for Aqua, Sapphire for Magma; Emerald picks magma or aqua")
)

// Closed says whether a side of strength mine, against theirs, takes no new Pibs: it is 15% or more
// stronger. Strengths are at least 1 (see Service.Strength).
func Closed(mine, theirs float64) bool { return mine >= theirs*ClosedAt }

// ClosedAt is how much stronger than the other a side is when it closes to new Pibs.
const ClosedAt = 1.15

// SideOf is the side a run of g fights for: Ruby is always Aqua, Sapphire always Magma, Emerald the
// chosen one. "" when chosen does not fit g, or g is no game.
func SideOf(g carts.Game, chosen Side) Side {
	switch {
	case g == carts.GameRuby && (chosen == "" || chosen == Aqua):
		return Aqua
	case g == carts.GameSapphire && (chosen == "" || chosen == Magma):
		return Magma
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
	// Played says whether the run's game has reported anything (app wires it to feed); nil: no.
	Played func(ctx context.Context, run int64) (bool, error)
	// Player and Game append an ev:player (a run started) or ev:game (cleared, game over) event and
	// wait for the runs reader to apply it (app wires them); nil: applied at once (tests, tools).
	Player, Game func(context.Context, events.Event) error
}

func New(db *pgxpool.Pool, c *carts.Service, p *pibs.Service) *Service {
	return &Service{db: db, carts: c, pibs: p}
}

const cols = "id, pib_id, cartridge_id, game, side, active, started_at, coalesce(tone, 0), ended_at, coalesce(end_reason, ''), cleared_at, coalesce(cleared_mode, ''), tier_seen"

func scan(row pgx.Row) (Run, error) {
	var r Run
	err := row.Scan(&r.ID, &r.PibID, &r.CartridgeID, &r.Game, &r.Side, &r.Active, &r.StartedAt, &r.Tone, &r.EndedAt, &r.EndReason, &r.ClearedAt, &r.ClearedMode, &r.TierSeen)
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

// sinceReset keeps the runs of Pib $1 started after an admin last started them over (progress_reset):
// the older ones are not theirs to continue or to count.
const sinceReset = "id > coalesce((SELECT max(z.id) FROM runs z WHERE z.pib_id = $1 AND z.end_reason = 'reset'), 0)"

// CanRepick says whether r can still change cartridge: the Pib's only run (since a Start over), no mode picked yet and
// nothing played. Runs from before there were modes have no mode but do have a game: those stay.
func (s *Service) CanRepick(ctx context.Context, r Run) (bool, error) {
	p, err := s.pibs.ByID(ctx, r.PibID)
	if err != nil || p.Mode != "" || !r.Active || r.ClearedAt != nil {
		return false, err
	}
	var others bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM runs WHERE pib_id = $1 AND id <> $2 AND "+sinceReset+")", r.PibID, r.ID).Scan(&others); err != nil || others {
		return false, err
	}
	if s.Played == nil {
		return true, nil
	}
	played, err := s.Played(ctx, r.ID)
	return !played && err == nil, err
}

// Start gives a Pib with no run their first, on the newest cartridge of game, for SideOf(game, side).
// A run that CanRepick changes to that game and side instead, keeping its id.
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
	var has bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM runs WHERE pib_id = $1 AND "+sinceReset+")", pibID).Scan(&has); err != nil {
		return Run{}, err
	}
	var id int64 // 0: a new run
	if has {
		cur, err := s.Current(ctx, pibID)
		if errors.Is(err, ErrNoRun) {
			return Run{}, ErrHasRun // an ended one: Again
		}
		if err != nil {
			return Run{}, err
		}
		if ok, err := s.CanRepick(ctx, cur); err != nil {
			return Run{}, err
		} else if !ok {
			return Run{}, ErrHasRun
		}
		if cur.Game == game && cur.Side == side {
			return cur, nil
		}
		id = cur.ID
	}
	st, err := s.strength(ctx)
	if err != nil {
		return Run{}, err
	}
	if Closed(st[side], st[other(side)]) {
		return Run{}, ErrSideClosed
	}
	return s.start(ctx, id, pibID, c.ID, game, side)
}

// start appends run_started for run id (0: reserves a new one); the run, once applied. ErrHasRun when the
// Pib had an active run by then (a second click): the event changed nothing.
func (s *Service) start(ctx context.Context, id, pib, cart int64, game carts.Game, side Side) (Run, error) {
	if id == 0 {
		if err := s.db.QueryRow(ctx, "SELECT nextval(pg_get_serial_sequence('runs', 'id'))").Scan(&id); err != nil {
			return Run{}, err
		}
	}
	d := started{Run: id, Cartridge: cart, Game: game, Side: side}
	if err := events.Do(ctx, s.db, s.Player, Apply, events.Event{Kind: "run_started", Pib: pib, Run: id, Data: events.Data(d)}); err != nil {
		return Run{}, err
	}
	r, err := s.ByID(ctx, id)
	if errors.Is(err, ErrNoRun) || err == nil && (r.PibID != pib || !r.Active) {
		return Run{}, ErrHasRun
	}
	return r, err
}

// Grades are the Trainer Score's grades, lowest first (score.Title's).
var Grades = []string{"F", "E", "D", "C", "B", "A", "S", "S+"}

// ErrBadGrade is a grade not in Grades.
var ErrBadGrade = errors.New("no such grade")

// SeenTier records that the Pib saw the tier-up moment of their active run up to grade (ev:player's
// tier_seen); nothing when the run has seen that grade or a higher one. The run, as it is after.
func (s *Service) SeenTier(ctx context.Context, pibID int64, grade string) (Run, error) {
	if !slices.Contains(Grades, grade) {
		return Run{}, ErrBadGrade
	}
	r, err := s.Current(ctx, pibID)
	if err != nil || slices.Index(Grades, grade) <= slices.Index(Grades, r.TierSeen) {
		return r, err
	}
	if err := events.Do(ctx, s.db, s.Player, Apply, events.Event{Kind: "tier_seen", Pib: pibID, Run: r.ID,
		Data: events.Data(map[string]string{"grade": grade})}); err != nil {
		return Run{}, err
	}
	return s.ByID(ctx, r.ID)
}

// End ends an active run for reason ("nuzlocke": no living Pokémon left): it becomes an inactive row
// whose files the brain archives at its next start, and the Pib has no run until Again. ErrNoRun
// when it is not active.
func (s *Service) End(ctx context.Context, runID int64, reason string) error {
	r, err := s.ByID(ctx, runID)
	if err != nil {
		return err
	}
	if !r.Active {
		return ErrNoRun
	}
	return events.Do(ctx, s.db, s.Game, Apply, events.Event{Kind: "game_over", Pib: r.PibID, Run: runID, Data: events.Data(map[string]string{"reason": reason})})
}

// Ended is the Pib's latest ended run, while they have no active one: the Game over screen's.
func (s *Service) Ended(ctx context.Context, pibID int64) (Run, error) {
	return scan(s.db.QueryRow(ctx, "SELECT "+cols+` FROM runs WHERE pib_id = $1 AND ended_at IS NOT NULL AND `+sinceReset+`
		AND NOT EXISTS (SELECT 1 FROM runs WHERE pib_id = $1 AND active) ORDER BY ended_at DESC LIMIT 1`, pibID))
}

// Again starts the Pib's next run after one ended: the same game and side, the newest cartridge of
// that game, a fresh save (saves go by run). No strength guard: the Pib was already on that side.
// ErrNoRun without an ended run, ErrHasRun with an active one.
func (s *Service) Again(ctx context.Context, pibID int64) (Run, error) {
	last, err := s.Ended(ctx, pibID)
	if errors.Is(err, ErrNoRun) {
		if _, cur := s.Current(ctx, pibID); cur == nil {
			return Run{}, ErrHasRun
		}
	}
	if err != nil {
		return Run{}, err
	}
	c, err := s.cartFor(ctx, last.Game)
	if err != nil {
		return Run{}, err
	}
	return s.start(ctx, 0, pibID, c.ID, last.Game, last.Side)
}

// Clear records that the run entered the Hall of Fame, with the Pib's mode then; once: false when
// it was already cleared (or is not active).
func (s *Service) Clear(ctx context.Context, runID int64, mode string) (bool, error) {
	r, err := s.ByID(ctx, runID)
	if err != nil || !r.Active || r.ClearedAt != nil {
		return false, err
	}
	err = events.Do(ctx, s.db, s.Game, Apply, events.Event{Kind: "cleared", Pib: r.PibID, Run: runID, Data: events.Data(map[string]string{"mode": mode})})
	return err == nil, err
}

// Archived is every inactive run: the runs Pibs left when one run per Pib came (migration 0010) and
// the runs that ended (End).
func (s *Service) Archived(ctx context.Context) ([]Run, error) {
	rows, err := s.db.Query(ctx, "SELECT "+cols+" FROM runs WHERE NOT active ORDER BY id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Run, error) { return scan(row) })
}

// Actives is every active run, by Pib: who plays for each side now (rosters, strength).
func (s *Service) Actives(ctx context.Context) ([]Run, error) {
	rows, err := s.db.Query(ctx, "SELECT "+cols+" FROM runs WHERE active ORDER BY pib_id")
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
