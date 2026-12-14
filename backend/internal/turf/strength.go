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

// members is every Pib who has reported, with their strength (their Trainer Score, or their v2 one
// if higher, × (0.5 + the share of Hoenn's zones their side held at the last tick)) and whether
// they are active: they earned points on 3 or more of the last 7 days (in the tick's zone).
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
		if h := view(zone, z[zone.ID]).Holder; h != nil {
			held[runs.Side(*h)]++
		}
	}
	rows, err := s.db.Query(ctx, `SELECT p.pib_id, p.side, p.game,
			(SELECT count(DISTINCT (t.at AT TIME ZONE $2)::date) FROM turf_points t
			 WHERE t.pib_id = p.pib_id AND t.at > $1) >= 3
		FROM turf_pibs p ORDER BY p.pib_id`, s.Now().Add(-7*24*time.Hour), Zone())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (member, error) {
		var m member
		err := row.Scan(&m.Pib, &m.Side, &m.Game, &m.Active)
		m.Strength = float64(score[m.Pib]) * (0.5 + held[m.Side]/float64(len(gen3.Zones)))
		return m, err
	})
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

// Refresh recomputes the handicap from the sides' strength now and each zone's look from the last
// tick, and passes the looks to OnLooks. The tick calls it, and the brain on start.
// ponytail: the handicap is held in memory, so a restart recomputes it from now rather than the last tick.
func (s *Service) Refresh(ctx context.Context) error {
	st, err := s.Strength(ctx)
	if err != nil {
		return err
	}
	z, err := s.zonesNow(ctx, false)
	if err != nil {
		return fmt.Errorf("looks: %w", err)
	}
	looks := map[string]string{}
	for _, zone := range gen3.Zones {
		if v := view(zone, z[zone.ID]); v.Holder != nil && !v.Contested {
			looks[zone.ID] = *v.Holder
		}
	}
	h := map[runs.Side]float64{
		runs.Magma: handicap(st[runs.Magma], st[runs.Aqua]),
		runs.Aqua:  handicap(st[runs.Aqua], st[runs.Magma]),
	}
	// From now on reports pay with it (Apply reads it at their own time).
	if _, err := s.db.Exec(ctx, `INSERT INTO turf_handicaps (at, magma, aqua) VALUES ($1, $2, $3)
		ON CONFLICT (at) DO UPDATE SET magma = EXCLUDED.magma, aqua = EXCLUDED.aqua`, s.Now(), h[runs.Magma], h[runs.Aqua]); err != nil {
		return fmt.Errorf("handicap: %w", err)
	}
	s.mu.Lock()
	s.handicap = h
	s.looks = looks
	s.mu.Unlock()
	if s.OnLooks != nil {
		s.OnLooks(maps.Clone(looks))
	}
	return nil
}

func (s *Service) looksNow() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.looks // replaced whole, never changed: safe to read after the lock
}

// Handicaps is what each side's points are multiplied by until the next tick.
func (s *Service) Handicaps() map[runs.Side]float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.handicap)
}

// handicapAt is the handicap in force at t: the last Refresh at or before it (1 for both before any).
func handicapAt(ctx context.Context, tx pgx.Tx, t time.Time) (map[runs.Side]float64, error) {
	h := map[runs.Side]float64{runs.Magma: 1, runs.Aqua: 1}
	var m, a float64
	err := tx.QueryRow(ctx, "SELECT magma, aqua FROM turf_handicaps WHERE at <= $1 ORDER BY at DESC LIMIT 1", t).Scan(&m, &a)
	if errors.Is(err, pgx.ErrNoRows) {
		return h, nil
	}
	h[runs.Magma], h[runs.Aqua] = m, a
	return h, err
}

func (s *Service) handicapOf(side runs.Side) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.handicap[side]
}
