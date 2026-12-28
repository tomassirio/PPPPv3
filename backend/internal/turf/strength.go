package turf

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

type member struct {
	Pib      int64
	Side     runs.Side
	Game     string
	Strength float64
	Active   bool
}

// members is every Pib with an active run, on its side (runs.Actives: from the moment they pick a
// side, on the one they fight for now; not turf_pibs, which only a report writes), with their
// strength (their Trainer Score, or their v2 one if higher, × (0.5 + the share of Hoenn's zones
// their side held at the last tick)) and whether they are active: they earned points on 3 or more
// of the last 7 days (in the tick's zone).
func (s *Service) members(ctx context.Context) ([]member, error) {
	score, err := s.pibs.V2Scores(ctx)
	if err != nil {
		return nil, err
	}
	if s.Scores != nil {
		v3, err := s.Scores(ctx)
		if err != nil {
			return nil, err
		}
		for pib, v := range v3 {
			score[pib] = max(score[pib], v)
		}
	}
	z, err := s.zonesNow(ctx, false)
	if err != nil {
		return nil, err
	}
	held := map[runs.Side]float64{}
	for _, zone := range gen3.Zones {
		if h := view(zone, z[zone.ID], nil).Holder; h != nil {
			held[runs.Side(*h)]++
		}
	}
	rs, err := s.runs.Actives(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `SELECT pib_id FROM turf_points WHERE at > $1
		GROUP BY pib_id HAVING count(DISTINCT (at AT TIME ZONE $2)::date) >= $3`, s.Now().Add(-activeWindow*24*time.Hour), Zone(), activeDays)
	if err != nil {
		return nil, err
	}
	act := map[int64]bool{}
	var pib int64
	if _, err := pgx.ForEachRow(rows, []any{&pib}, func() error { act[pib] = true; return nil }); err != nil {
		return nil, err
	}
	out := make([]member, 0, len(rs))
	for _, r := range rs {
		out = append(out, member{Pib: r.PibID, Side: r.Side, Game: string(r.Game), Active: act[r.PibID],
			Strength: float64(score[r.PibID]) * (0.5 + held[r.Side]/float64(len(gen3.Zones)))})
	}
	return out, nil
}

// Totals is each Pib's turf points, all time: what they inked for their side (a blackout inks for
// the other side, so it is not theirs).
func (s *Service) Totals(ctx context.Context) (map[int64]float64, error) {
	rows, err := s.db.Query(ctx, "SELECT pib_id, sum(points) FROM turf_points WHERE source <> 'blackout' GROUP BY pib_id")
	if err != nil {
		return nil, fmt.Errorf("turf totals: %w", err)
	}
	out := map[int64]float64{}
	var pib int64
	var pts float64
	_, err = pgx.ForEachRow(rows, []any{&pib, &pts}, func() error { out[pib] = pts; return nil })
	return out, err
}

// sum is each side's strength: its active Pibs' strength added up, at least 1 (so an empty side
// is not "15% stronger" than another empty one, and the handicap never divides by 0).
func sum(ms []member) map[runs.Side]float64 {
	st := map[runs.Side]float64{runs.Magma: 0, runs.Aqua: 0}
	for _, m := range ms {
		if m.Active {
			st[m.Side] += m.Strength
		}
	}
	for side, v := range st {
		st[side] = max(v, 1)
	}
	return st
}

// Strength is each side's strength (at least 1); runs' side guard asks for it.
func (s *Service) Strength(ctx context.Context) (map[runs.Side]float64, error) {
	ms, err := s.members(ctx)
	if err != nil {
		return nil, fmt.Errorf("strength: %w", err)
	}
	return sum(ms), nil
}

// Handicap is each side's handicap from their strength now (the brain's clock puts it in ev:world's
// ticked, after the tick).
func (s *Service) Handicap(ctx context.Context) (map[runs.Side]float64, error) {
	st, err := s.Strength(ctx)
	if err != nil {
		return nil, err
	}
	return map[runs.Side]float64{
		runs.Magma: handicap(st[runs.Magma], st[runs.Aqua]),
		runs.Aqua:  handicap(st[runs.Aqua], st[runs.Magma]),
	}, nil
}

// ApplyHandicap is ev:world's ticked in tx: from at on, reports pay with h (Apply reads the one in
// force at their own time).
func ApplyHandicap(ctx context.Context, tx pgx.Tx, at time.Time, h map[runs.Side]float64) error {
	if _, err := tx.Exec(ctx, `INSERT INTO turf_handicaps (at, magma, aqua) VALUES ($1, $2, $3)
		ON CONFLICT (at) DO UPDATE SET magma = EXCLUDED.magma, aqua = EXCLUDED.aqua`, at, h[runs.Magma], h[runs.Aqua]); err != nil {
		return fmt.Errorf("handicap: %w", err)
	}
	return nil
}

// Looks recomputes each zone's look and passes them to OnLooks when one changed: at the brain's start,
// after a tick and after points. Contested goes by the points so far, as the map and the Here card
// say it, so the game never shows a zone plain that they call held; holders move only at ticks.
func (s *Service) Looks(ctx context.Context) error {
	s.looking.Lock() // one at a time: an older read must not land last
	defer s.looking.Unlock()
	z, err := s.zonesNow(ctx, true)
	if err != nil {
		return fmt.Errorf("looks: %w", err)
	}
	looks := map[string]string{}
	for _, zone := range gen3.Zones {
		if v := view(zone, z[zone.ID], nil); v.Holder != nil && !v.Contested {
			looks[zone.ID] = *v.Holder
		}
	}
	s.mu.Lock()
	same := s.looks != nil && maps.Equal(s.looks, looks)
	s.looks = looks
	s.mu.Unlock()
	if s.OnLooks != nil && !same {
		s.OnLooks(maps.Clone(looks))
	}
	return nil
}

// Refresh is Handicap, stored from now on in a transaction of its own, and Looks (tests, tools).
func (s *Service) Refresh(ctx context.Context) error {
	h, err := s.Handicap(ctx)
	if err != nil {
		return err
	}
	if err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return ApplyHandicap(ctx, tx, s.Now(), h) }); err != nil {
		return err
	}
	return s.Looks(ctx)
}

func (s *Service) looksNow() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.looks // replaced whole, never changed: safe to read after the lock
}

// Handicaps is what each side's points are multiplied by now, until the next tick.
func (s *Service) Handicaps(ctx context.Context) (map[runs.Side]float64, error) {
	return handicapAt(ctx, s.db, s.Now())
}

// handicapAt is the handicap in force at t: the last one stored at or before it (1 for both before any).
func handicapAt(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, t time.Time) (map[runs.Side]float64, error) {
	h := map[runs.Side]float64{runs.Magma: 1, runs.Aqua: 1}
	var m, a float64
	err := q.QueryRow(ctx, "SELECT magma, aqua FROM turf_handicaps WHERE at <= $1 ORDER BY at DESC LIMIT 1", t).Scan(&m, &a)
	if errors.Is(err, pgx.ErrNoRows) {
		return h, nil
	}
	h[runs.Magma], h[runs.Aqua] = m, a
	return h, err
}

// Pibs is every Pib who has reported (turf_pibs), by id.
func (s *Service) Pibs(ctx context.Context) ([]int64, error) {
	rows, err := s.db.Query(ctx, "SELECT pib_id FROM turf_pibs ORDER BY pib_id")
	if err != nil {
		return nil, fmt.Errorf("turf pibs: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}
