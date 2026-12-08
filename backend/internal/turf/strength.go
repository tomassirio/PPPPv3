package turf

import (
	"context"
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

// members is every Pib who has reported, with their strength (badges × 10 + top party level +
// 50 × v2 Trainer Score ÷ the best one) and whether they are active: they earned points on 3 or
// more of the last 7 days (in the tick's zone).
func (s *Service) members(ctx context.Context) ([]member, error) {
	v2, err := s.pibs.V2Scores(ctx)
	if err != nil {
		return nil, err
	}
	best := 0
	for _, v := range v2 {
		best = max(best, v)
	}
	rows, err := s.db.Query(ctx, `SELECT p.pib_id, p.side, p.game, p.badges, p.top_level,
			(SELECT count(DISTINCT (t.at AT TIME ZONE $2)::date) FROM turf_points t
			 WHERE t.pib_id = p.pib_id AND t.at > $1) >= 3
		FROM turf_pibs p ORDER BY p.pib_id`, s.Now().Add(-7*24*time.Hour), Zone())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (member, error) {
		var m member
		var badges, top int
		err := row.Scan(&m.Pib, &m.Side, &m.Game, &badges, &top, &m.Active)
		m.Strength = float64(badges*10 + top)
		if best > 0 {
			m.Strength += 50 * float64(v2[m.Pib]) / float64(best)
		}
		return m, err
	})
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
	s.mu.Lock()
	s.handicap = map[runs.Side]float64{
		runs.Magma: handicap(st[runs.Magma], st[runs.Aqua]),
		runs.Aqua:  handicap(st[runs.Aqua], st[runs.Magma]),
	}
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

func (s *Service) handicapOf(side runs.Side) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.handicap[side]
}
