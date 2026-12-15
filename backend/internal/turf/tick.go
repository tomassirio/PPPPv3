package turf

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// tally is one zone's points per side and its holder.
type tally struct {
	magma, aqua float64
	holder      runs.Side
}

func (t *tally) add(side runs.Side, points float64) {
	if side == runs.Magma {
		t.magma += points
	} else {
		t.aqua += points
	}
}

// Due is every tick due at now that has not run, oldest first (the first ever is the latest tick).
func (s *Service) Due(ctx context.Context, now time.Time) ([]time.Time, error) {
	var last *time.Time
	if err := s.db.QueryRow(ctx, "SELECT max(at) FROM ticks").Scan(&last); err != nil {
		return nil, fmt.Errorf("due ticks: %w", err)
	}
	next := LastTick(now)
	if last != nil {
		next = NextTick(*last)
	}
	var out []time.Time
	for ; !next.After(now); next = NextTick(next) {
		out = append(out, next)
	}
	return out, nil
}

// RunDue applies every due tick, each in a transaction of its own, telling OnFlip after each, then
// Refresh: the brain's clock without ev:world (tests, tools).
func (s *Service) RunDue(ctx context.Context) error {
	due, err := s.Due(ctx, s.Now())
	if err != nil {
		return err
	}
	for _, at := range due {
		var flips []Flip
		jp, err := s.TickJackpots(ctx, at)
		if err != nil {
			return err
		}
		if err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) (err error) { flips, err = ApplyTick(ctx, tx, at, jp); return err }); err != nil {
			return fmt.Errorf("tick %s: %w", at, err)
		}
		if s.OnFlip != nil {
			for _, f := range flips {
				s.OnFlip(ctx, zones[f.Zone], f.From, f.To)
			}
		}
	}
	if len(due) == 0 {
		return nil
	}
	return s.Refresh(ctx)
}

// TickJackpots is what the clock puts in the tick at at: the ×10 zones it picks when that tick opens
// a season (PickJackpots), none for any other.
func (s *Service) TickJackpots(ctx context.Context, at time.Time) ([]string, error) {
	if st, ok := SeasonAt(at); ok && st.Day == 1 {
		return s.PickJackpots(ctx, st.N)
	}
	return nil, nil
}

// ApplyTick is ev:world's tick at at, in tx: it decays every zone, counts every ledger row no tick
// has counted yet (applied before it in stream order: the tick decides, not the rows' time),
// decides holders and, at a season's close or on Sunday, the season or the week. jackpots are the
// ×10 zones of the season it opens, as the event carries them. Once: a tick that ran is a no-op. It
// returns the zones that changed hands.
func ApplyTick(ctx context.Context, tx pgx.Tx, at time.Time, jackpots []string) ([]Flip, error) {
	if jackpots == nil {
		jackpots = []string{}
	}
	tag, err := tx.Exec(ctx, "INSERT INTO ticks (at, ran_at, jackpots) VALUES ($1, $1, $2) ON CONFLICT DO NOTHING", at, jackpots)
	if err != nil || tag.RowsAffected() == 0 {
		return nil, err // already ran
	}
	// ponytail: rows from before ev:world (a replay of ev:game reports whose ticks are in the genesis
	// copy) keep the genesis tick that counted them live; once every genesis tick is archived, drop it.
	if _, err := tx.Exec(ctx, `UPDATE turf_points p SET tick = coalesce(
			(SELECT min(g.at) FROM genesis_ticks g JOIN ticks t USING (at) WHERE g.at > p.at AND g.at < $1), $1)
		WHERE tick IS NULL`, at); err != nil {
		return nil, err
	}
	fs, err := settle(ctx, tx, at)
	out := make([]Flip, 0, len(fs))
	for _, f := range fs {
		out = append(out, Flip{Zone: f.zone, Name: zones[f.zone].Name, From: f.from, To: f.to})
	}
	return out, err
}

// ApplySeasonReset is ev:world's season_reset (dev tools), in tx: no tick has run, no row counted.
func ApplySeasonReset(ctx context.Context, tx pgx.Tx) error {
	for _, q := range []string{
		"UPDATE turf_points SET tick = NULL",
		"DELETE FROM seasons",
		"DELETE FROM weeks",
		"DELETE FROM zone_days",
		"DELETE FROM ticks",
	} {
		if _, err := tx.Exec(ctx, q); err != nil {
			return fmt.Errorf("season reset: %w", err)
		}
	}
	return nil
}

// flip is a zone that changed hands at a tick.
type flip struct {
	zone     string
	from, to runs.Side
}

// settle writes tick at's zone_days (the tick before's, decayed, plus the ledger rows at counted;
// nothing of the tick before when that one emptied the map) and, at a season's close, its seasons
// row, or with seasons off, on Sunday, its week; it returns the zones that changed hands.
func settle(ctx context.Context, tx pgx.Tx, at time.Time) ([]flip, error) {
	var flips []flip
	z := map[string]*tally{}
	for _, zone := range gen3.Zones {
		z[zone.ID] = &tally{}
	}
	var id string
	var m, a, p float64
	var h, side runs.Side
	var prev *time.Time
	if err := tx.QueryRow(ctx, "SELECT max(at) FROM ticks WHERE at < $1", at).Scan(&prev); err != nil {
		return nil, err
	}
	if prev != nil && !resets(*prev) { // after a season's close the map starts empty
		rows, err := tx.Query(ctx, "SELECT zone, magma, aqua, coalesce(holder, '') FROM zone_days WHERE tick = $1", *prev)
		if err != nil {
			return nil, err
		}
		if _, err := pgx.ForEachRow(rows, []any{&id, &m, &a, &h}, func() error {
			if t := z[id]; t != nil {
				*t = tally{m * decay, a * decay, h}
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}
	rows, err := tx.Query(ctx, "SELECT zone, side, points FROM turf_points WHERE tick = $1", at)
	if err != nil {
		return nil, err
	}
	if _, err := pgx.ForEachRow(rows, []any{&id, &side, &p}, func() error {
		if t := z[id]; t != nil {
			t.add(side, p)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	held := map[runs.Side]int{}
	for id, t := range z {
		prev := t.holder
		t.holder = holder(t.magma, t.aqua, t.holder)
		if t.magma+t.aqua == 0 {
			t.holder = "" // holder(0, 0, prev) keeps prev: an empty zone is nobody's
		}
		if prev != "" && t.holder != prev {
			flips = append(flips, flip{id, prev, t.holder})
		}
		if t.holder != "" {
			held[t.holder]++
		}
		if _, err := tx.Exec(ctx, "INSERT INTO zone_days (zone, tick, magma, aqua, holder) VALUES ($1, $2, $3, $4, $5)",
			id, at, t.magma, t.aqua, sideOrNil(t.holder)); err != nil {
			return nil, err
		}
	}
	if n := closes(at); n > 0 {
		return flips, closeSeason(ctx, tx, n, at, z)
	}
	if seasons.on || at.In(zone).Weekday() != time.Sunday { // seasons replace the weekly close
		return flips, nil
	}
	var winner runs.Side
	switch {
	case held[runs.Magma] > held[runs.Aqua]:
		winner = runs.Magma
	case held[runs.Aqua] > held[runs.Magma]:
		winner = runs.Aqua
	}
	_, err = tx.Exec(ctx, "INSERT INTO weeks (tick, magma, aqua, winner) VALUES ($1, $2, $3, $4)",
		at, held[runs.Magma], held[runs.Aqua], sideOrNil(winner))
	return flips, err
}

// Rebuild derives every tick's zone_days, weeks and seasons again from the ledger, oldest first (each row
// keeps the tick that counted it), without OnFlip: for dev-seed, whose rows go into past ticks.
func Rebuild(ctx context.Context, tx pgx.Tx) error {
	for _, q := range []string{"DELETE FROM zone_days", "DELETE FROM weeks", "DELETE FROM seasons"} {
		if _, err := tx.Exec(ctx, q); err != nil {
			return fmt.Errorf("rebuild: %w", err)
		}
	}
	rows, err := tx.Query(ctx, "SELECT at FROM ticks ORDER BY at")
	if err != nil {
		return fmt.Errorf("rebuild: %w", err)
	}
	ticks, err := pgx.CollectRows(rows, pgx.RowTo[time.Time])
	if err != nil {
		return fmt.Errorf("rebuild: %w", err)
	}
	for _, at := range ticks {
		if _, err := settle(ctx, tx, at); err != nil {
			return fmt.Errorf("rebuild %s: %w", at, err)
		}
	}
	return nil
}

// sideOrNil is a side as JSON/SQL: null for nobody.
func sideOrNil(s runs.Side) *string {
	if s == "" {
		return nil
	}
	v := string(s)
	return &v
}
