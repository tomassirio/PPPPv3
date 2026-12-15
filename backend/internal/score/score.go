// Package score owns the Trainer Score (0–1000, each part at its best ever) and Points (one row
// per award, each paid once, uncapped): the scoreboard and the trainer card. The brain's recorder
// hands it every report (Record).
package score

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

const (
	dailyCatches = 20  // repeat catches paid a day
	dailyBerries = 20  // plants and picks paid a day, together
	frontierCap  = 280 // Emerald's Tower and Frontier together: what R/S's Tower pays, 2 × (10 + 30 + 100)
)

type Service struct {
	db   *pgxpool.Pool
	runs *runs.Service
	pibs *pibs.Service

	Now func() time.Time // tests set a fixed clock
	// DayStart is when the day of t began: daily caps reset then. app: turf.LastTick (the tick).
	DayStart func(t time.Time) time.Time
	// WeekStart is when the week of t began: a Row's Week counts Points since then. app: turf.WeekStart.
	WeekStart func(t time.Time) time.Time
	// BaseTotals reads base-stat totals from a cartridge (gen3.BaseTotals); ok false while there is
	// none. Nil, or until it answers: every species F but the legends.
	BaseTotals func(ctx context.Context) ([387]int, bool)
	// Veterans gives the PPPPv1 players' and PPPPv2 veterans' emails, lower case
	// (veterans.Service.Veterans): their rows wear the tag (a v2 Trainer Score imported counts as v2
	// too, and gives the tag its tier). Nil: none but those scores.
	Veterans func(context.Context) (v1, v2 map[string]bool, err error)
	// TurfOf gives each Pib's turf points for their side, all time (turf.Totals). Nil: 0.
	TurfOf func(ctx context.Context) (map[int64]float64, error)
	// Online says whether a Pib has the site open (the live socket). Nil: nobody.
	Online func(pib int64) bool
	// Dark says whether a Pib went dark (ground.Marks.Dark): the board hides their zone. Nil: nobody.
	Dark func(ctx context.Context, pib int64) bool
	// OnTitle, if set, is told a Pib's new title ("Magma Ace Trainer") when it changes.
	OnTitle func(pib int64, title, grade string)
	// Counts gives what achievements read from other modules; full adds turf's and the seasons'
	// (Zones, Heaviest, Season, Grand: they change at the tick), left 0 otherwise. Nil: all 0.
	Counts func(ctx context.Context, pib int64, full bool) (Counts, error)
	// OnUnlock, if set, hears of a Pib's achievements unlocked by a check.
	OnUnlock func(ctx context.Context, pib int64, unlocked []Entry)
	// Mentors is a pupil's mentors (mentor.Mentors): each earns the mentor bonus on every Points
	// row the pupil is paid. Nil: nobody mentors.
	Mentors func(ctx context.Context, pupil int64) ([]Mentor, error)

	mu     sync.Mutex
	tiers  *Tiers // once BaseTotals answers
	warned bool
}

func New(db *pgxpool.Pool, r *runs.Service, p *pibs.Service) *Service {
	return &Service{db: db, runs: r, pibs: p, Now: time.Now,
		DayStart:  func(t time.Time) time.Time { return t.Truncate(24 * time.Hour) },
		WeekStart: func(t time.Time) time.Time { return t.Truncate(7 * 24 * time.Hour) }}
}

// Titled is a title as Pibs see it, with the side: "Magma Ace Trainer".
func Titled(side runs.Side, title string) string {
	if side == runs.Aqua {
		return "Aqua " + title
	}
	return "Magma " + title
}

// tiersNow is the tiers from the first cartridge BaseTotals reads; until then, tiers without totals.
func (s *Service) tiersNow(ctx context.Context) *Tiers {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tiers != nil {
		return s.tiers
	}
	if s.BaseTotals != nil {
		if bst, ok := s.BaseTotals(ctx); ok {
			t := NewTiers(bst)
			s.tiers = &t
			return s.tiers
		}
	}
	if !s.warned {
		s.warned = true
		slog.Warn("score: no cartridge to read base stats from: every species counts F but the legends")
	}
	var none [387]int
	t := NewTiers(none)
	return &t
}

// Tiers is every species' tier as the Score counts it (the Pokédex shows them).
func (s *Service) Tiers(ctx context.Context) Tiers { return *s.tiersNow(ctx) }

type dot struct {
	Dex   uint16 `json:"dex"`
	Level uint8  `json:"level"`
}

// Who is what a check needs to know about a run's Pib from other modules, as it was when the event
// happened: ev:game's reports and ev:world's ticked carry it (the writer reads it live), so a replay
// checks with what the live check saw. Counts has Season and Grand only on the tick's (full) check.
type Who struct {
	Run     runs.Run `json:"run"`
	Mode    string   `json:"mode,omitempty"` // the Pib's
	Mentors []Mentor `json:"mentors,omitempty"`
	Counts  Counts   `json:"counts"`
}

// WhoOf is r's Who now, read live (the writers of ev:game and ev:world; tests and tools). full adds
// the counts that change at the tick (Counts' full).
func (s *Service) WhoOf(ctx context.Context, r runs.Run, full bool) (Who, error) {
	w := Who{Run: r}
	p, err := s.pibs.ByID(ctx, r.PibID)
	if err != nil {
		return w, fmt.Errorf("score: %w", err)
	}
	w.Mode = p.Mode
	if s.Mentors != nil {
		if w.Mentors, err = s.Mentors(ctx, r.PibID); err != nil {
			return w, fmt.Errorf("score: mentors: %w", err)
		}
	}
	if s.Counts != nil {
		if w.Counts, err = s.Counts(ctx, r.PibID, full); err != nil {
			return w, fmt.Errorf("score: counts: %w", err)
		}
	}
	return w, nil
}

// WhoOfRun is the Who of run, read live: a report from before reports carried their Who (ev:game's
// readers).
func (s *Service) WhoOfRun(ctx context.Context, run int64) (Who, error) {
	r, err := s.runs.ByID(ctx, run)
	if err != nil {
		return Who{}, fmt.Errorf("score: %w", err)
	}
	return s.WhoOf(ctx, r, false)
}

// Record is Apply in a transaction of its own, timed now, with the run's Who read live (tests,
// tools). A report of an inactive run (an old console during the one-run rollout) changes nothing;
// ev:game has none (app drops them).
func (s *Service) Record(ctx context.Context, runID int64, snap gen3.Snapshot, events []gen3.Event) error {
	r, err := s.runs.ByID(ctx, runID)
	if err != nil {
		return fmt.Errorf("score: %w", err)
	}
	if !r.Active {
		return nil
	}
	w, err := s.WhoOf(ctx, r, false)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return s.Apply(ctx, tx, s.Now(), w, snap, events, nil) })
}

// Apply updates a run's Score from a report (ev:game) in tx, at the report's time now, pays its
// events' Points and checks achievements, with w (the run, its Pib's mode, mentors and counts as the
// report carries them). Reports must be applied in order, one at a time (ev:game's score reader). A
// torn report changes nothing, unless imported (nil: never) says it is a Pokédex written into the
// game on purpose (veterans: ev:game's dex_import before it); imported takes that once.
func (s *Service) Apply(ctx context.Context, tx pgx.Tx, now time.Time, w Who, snap gen3.Snapshot, events []gen3.Event, imported func() bool) error {
	r, runID := w.Run, w.Run.ID
	if gen3.Torn(events) {
		if imported == nil || !imported() {
			slog.Warn("score: report dropped as a torn read", "run", runID, "events", len(events))
			return nil
		}
	}
	t := s.tiersNow(ctx)
	day := s.DayStart(now)
	game := gen3.Game(r.Game)
	awards := Awards(snap, events, t, day.Unix()/86400)
	party := []dot{}
	for _, m := range snap.Party {
		if !m.Egg {
			party = append(party, dot{m.Dex, m.Level})
		}
	}
	pj, err := json.Marshal(party)
	if err != nil {
		return err
	}
	var was, wasGrade, title, grade string
	b := &bonus{pupil: r.PibID, mentors: w.Mentors}
	err = pgx.BeginFunc(ctx, tx, func(tx pgx.Tx) error {
		// One Pib at a time: caps are read and paid under it. Namespace 5 (turf's Earn is 3).
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(5, $1)", int32(r.PibID)); err != nil {
			return err
		}
		if err := s.pay(ctx, tx, b, r, pibs.PointsRate(w.Mode, r.ClearedMode), awards, day, now); err != nil {
			return err
		}
		var planted bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM trainer_points WHERE pib_id = $1 AND source = 'plant')",
			r.PibID).Scan(&planted); err != nil {
			return err
		}
		var old Parts
		var hof, full bool
		err := tx.QueryRow(ctx, `SELECT story, pokedex, team, key_items, side_quests, rarities, title, grade, hall_of_fame, full_dex
			FROM scores WHERE run_id = $1`, r.ID).Scan(&old.Story, &old.Pokedex, &old.Team, &old.KeyItems, &old.Side,
			&old.Rarities, &was, &wasGrade, &hof, &full)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		best := old.Best(Of(snap, game, t, planted))
		hof, full = hof || snap.GameClear, full || FullDex(snap)
		title, grade = Title(best.Total(), hof, full)
		_, err = tx.Exec(ctx, `INSERT INTO scores (run_id, pib_id, team_side, story, pokedex, team, key_items, side_quests, rarities, total,
				title, grade, hall_of_fame, full_dex, reached_at, game, badges, dex_owned, play_seconds, party, map_group, map_num, updated_at)
			VALUES ($1, $2, $22, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $14)
			ON CONFLICT (run_id) DO UPDATE SET story = EXCLUDED.story, pokedex = EXCLUDED.pokedex, team = EXCLUDED.team,
				key_items = EXCLUDED.key_items, side_quests = EXCLUDED.side_quests, team_side = EXCLUDED.team_side, rarities = EXCLUDED.rarities, total = EXCLUDED.total,
				title = EXCLUDED.title, grade = EXCLUDED.grade, hall_of_fame = EXCLUDED.hall_of_fame, full_dex = EXCLUDED.full_dex,
				reached_at = CASE WHEN EXCLUDED.total > scores.total THEN EXCLUDED.reached_at ELSE scores.reached_at END,
				game = EXCLUDED.game, badges = EXCLUDED.badges, dex_owned = EXCLUDED.dex_owned, play_seconds = EXCLUDED.play_seconds,
				party = EXCLUDED.party, map_group = EXCLUDED.map_group, map_num = EXCLUDED.map_num, updated_at = EXCLUDED.updated_at`,
			r.ID, r.PibID, best.Story, best.Pokedex, best.Team, best.KeyItems, best.Side, best.Rarities, best.Total(),
			title, grade, hof, full, now, string(game), int(snap.Badges), snap.DexOwned,
			int(snap.PlayHours)*3600+int(snap.PlayMinutes)*60+int(snap.PlaySeconds), pj, int(snap.MapGroup), int(snap.MapNum), string(r.Side))
		if err != nil {
			return err
		}
		// Every tier this report reached, dated by the report (a run's first report reaches F up to its grade).
		from, to := slices.Index(runs.Grades, wasGrade)+1, slices.Index(runs.Grades, grade)
		if to >= from {
			_, err = tx.Exec(ctx, `INSERT INTO tier_ups (run_id, pib_id, grade, at) SELECT $1, $2, g, $4 FROM unnest($3::text[]) g
				ON CONFLICT DO NOTHING`, r.ID, r.PibID, runs.Grades[from:to+1], now)
		}
		return err
	})
	if err != nil {
		return fmt.Errorf("score: %w", err)
	}
	if was != "" && was != title && s.OnTitle != nil {
		s.OnTitle(r.PibID, Titled(r.Side, title), grade)
	}
	// ponytail: a check on every report (every 30 s per player): a few small queries; skip reports
	// without events if it ever shows.
	return s.achieve(ctx, tx, w, &snap, now, nil)
}

// pay inserts a report's awards: each (pib, source, ref) once, a server first once on the server,
// the capped sources clipped to what is left (today's repeat catches and berries; Emerald's Tower
// and Frontier ever). Each row's points are its base × the Pib's mode rate; the caps count base. Each
// row pays the Pib's mentors their bonus.
func (s *Service) pay(ctx context.Context, tx pgx.Tx, b *bonus, r runs.Run, rate float64, awards []Award, day, now time.Time) error {
	var catches, berries, frontier int
	if err := tx.QueryRow(ctx, `SELECT coalesce(sum(base) FILTER (WHERE source = 'catch_any' AND at >= $2), 0),
			coalesce(sum(base) FILTER (WHERE source IN ('plant', 'pick') AND at >= $2), 0),
			coalesce(sum(base) FILTER (WHERE source IN ('tower', 'frontier')), 0)
		FROM trainer_points WHERE pib_id = $1`, r.PibID, day).Scan(&catches, &berries, &frontier); err != nil {
		return err
	}
	for _, a := range awards {
		var used *int
		limit := 0
		switch {
		case a.Source == "catch_any":
			used, limit = &catches, dailyCatches
		case a.Source == "plant" || a.Source == "pick":
			used, limit = &berries, dailyBerries
		case r.Game == "emerald" && (a.Source == "tower" || a.Source == "frontier"):
			used, limit = &frontier, frontierCap
		}
		base := a.Points
		if used != nil {
			if base = min(base, limit-*used); base <= 0 {
				continue
			}
		}
		var id int64
		err := tx.QueryRow(ctx, `INSERT INTO trainer_points (pib_id, run_id, source, ref, base, points, at)
			VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT DO NOTHING RETURNING id`, r.PibID, r.ID, a.Source, a.Ref, base, scaled(base, rate), now).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			continue // paid before
		}
		if err != nil {
			return err
		}
		if used != nil {
			*used += base
		}
		if err := b.pay(ctx, tx, id, scaled(base, rate), now); err != nil {
			return err
		}
	}
	return nil
}

// Mentor is a pupil's mentor and the run their bonus is paid into.
type Mentor struct{ Pib, Run int64 }

const srcMentor = "mentor"

// bonus pays a pupil's mentors a quarter of each of the pupil's Points rows, rounded down, as their
// own row: source mentor, ref the pupil's row. Never on a mentor row, so a bonus is never shared
// again. The mentors are the event's (Who).
type bonus struct {
	pupil   int64
	mentors []Mentor
}

func (b *bonus) pay(ctx context.Context, tx pgx.Tx, row int64, points int, now time.Time) error {
	if points/4 == 0 {
		return nil
	}
	for _, m := range b.mentors {
		if _, err := tx.Exec(ctx, `INSERT INTO trainer_points (pib_id, run_id, source, ref, base, points, at)
			VALUES ($1, $2, $3, $4, $5, $5, $6) ON CONFLICT DO NOTHING`, m.Pib, m.Run, srcMentor, row, points/4, now); err != nil {
			return err
		}
	}
	return nil
}

// MentorBonus is the Points pib earned as a mentor, all time.
func (s *Service) MentorBonus(ctx context.Context, pib int64) (int, error) {
	var n int
	if err := s.db.QueryRow(ctx, "SELECT coalesce(sum(points), 0) FROM trainer_points WHERE pib_id = $1 AND source = $2",
		pib, srcMentor).Scan(&n); err != nil {
		return 0, fmt.Errorf("mentor bonus: %w", err)
	}
	return n, nil
}

// scaled is a Points award's base at a mode's rate (pibs.Rate), at least 1.
// ponytail: 1-point awards round to 1 for Rookies and 2 for USOABDNTT; fine while most are 5 and up.
func scaled(base int, rate float64) int {
	return max(1, int(math.Round(float64(base)*rate)))
}

// Totals is each Pib's Trainer Score, for those with one (turf's strength).
func (s *Service) Totals(ctx context.Context) (map[int64]int, error) {
	rows, err := s.db.Query(ctx, "SELECT pib_id, total FROM scores")
	if err != nil {
		return nil, fmt.Errorf("score totals: %w", err)
	}
	out := map[int64]int{}
	var pib int64
	var total int
	_, err = pgx.ForEachRow(rows, []any{&pib, &total}, func() error { out[pib] = max(out[pib], total); return nil })
	return out, err
}
