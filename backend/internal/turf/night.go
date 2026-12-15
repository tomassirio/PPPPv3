package turf

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

var ErrNoTick = errors.New("no tick has run yet")

// Spot is a zone in the daily report: its id, name and Magma's share (0–1) at the tick.
type Spot struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Share float64 `json:"share"`
}

// Flip is a zone that changed hands at a tick ("" is nobody).
type Flip struct {
	Zone string    `json:"zone"`
	Name string    `json:"name"`
	From runs.Side `json:"from"`
	To   runs.Side `json:"to"`
}

// Night is the latest tick as one Pib on one side reads it in the daily report.
type Night struct {
	Tick, Prev time.Time             // the latest tick and the one before (the first tick: a day before it)
	Held       map[runs.Side]int     // zones each side holds after it: the war's score
	Flips      []Flip                // zones that changed hands at it
	Closest    *Spot                 // the zone both sides inked closest to 50/50; nil if none
	WeekLeader runs.Side             // more points counted in the 7 days up to it; "" a draw
	Share      map[runs.Side]float64 // each side's map share after it (by zone weight, ×10 zones included)
	PrevShare  map[runs.Side]float64 // the same after the tick before (0 each on the first, or after a reset)
	Points     float64               // the Pib's points counted at it (blackouts are the other side's)
	Tipped     []string              // zone names that flipped to the Pib's side with their points in
	MVP        map[runs.Side]*Top
	Tint       map[runs.Side]int // zones each side tints in the games from it (held, not contested)
	Jackpots   []Spot            // the running season's ×10 zones (share: Magma's at the tick)
	AtRisk     []Spot            // the side's zones the other is closest to taking, 3 at most
	NeedYou    []Spot            // the other side's zones the side is closest to taking, 3 at most
}

// Latest is when the latest tick ran for; ErrNoTick before the first.
func (s *Service) Latest(ctx context.Context) (time.Time, error) {
	var at *time.Time
	if err := s.db.QueryRow(ctx, "SELECT max(at) FROM ticks").Scan(&at); err != nil {
		return time.Time{}, fmt.Errorf("latest tick: %w", err)
	}
	if at == nil {
		return time.Time{}, ErrNoTick
	}
	return *at, nil
}

// margin is how far from 50/50 a share is: 0 is a dead heat.
func margin(share float64) float64 { return math.Abs(share - 0.5) }

// Night is the latest tick for pib on side: the war, their part in it, each side's MVP and the
// forecast. No Pib's zone is in it but the Pib's own tipped zones: a dark Pib stays hidden.
func (s *Service) Night(ctx context.Context, pib int64, side runs.Side) (Night, error) {
	n := Night{Held: map[runs.Side]int{runs.Magma: 0, runs.Aqua: 0}, Flips: []Flip{}, Tipped: []string{},
		MVP: map[runs.Side]*Top{}, Tint: map[runs.Side]int{runs.Magma: 0, runs.Aqua: 0}, Jackpots: []Spot{}, AtRisk: []Spot{}, NeedYou: []Spot{}}
	var err error
	if n.Tick, err = s.Latest(ctx); err != nil {
		return n, err
	}
	fail := func(err error) (Night, error) { return n, fmt.Errorf("night: %w", err) }
	var prev *time.Time
	if err := s.db.QueryRow(ctx, "SELECT max(at) FROM ticks WHERE at < $1", n.Tick).Scan(&prev); err != nil {
		return fail(err)
	}
	n.Prev = n.Tick.AddDate(0, 0, -1)
	if prev != nil {
		n.Prev = *prev
	}

	now, was := map[string]*tally{}, map[string]runs.Side{}
	var id string
	var m, a float64
	var h, w runs.Side
	rows, err := s.db.Query(ctx, `SELECT d.zone, d.magma, d.aqua, coalesce(d.holder, ''), coalesce(p.holder, '')
		FROM zone_days d LEFT JOIN zone_days p ON p.zone = d.zone AND p.tick = $2 WHERE d.tick = $1`, n.Tick, n.Prev)
	if err != nil {
		return fail(err)
	}
	if _, err := pgx.ForEachRow(rows, []any{&id, &m, &a, &h, &w}, func() error {
		now[id], was[id] = &tally{m, a, h}, w
		return nil
	}); err != nil {
		return fail(err)
	}
	if resets(n.Prev) { // the map emptied after the tick before: nothing changed hands from it
		clear(was)
	}
	other := other(side)
	for _, z := range gen3.Zones {
		t := now[z.ID]
		if t == nil {
			continue
		}
		v := view(z, t, nil)
		spot := Spot{z.ID, z.Name, v.Share}
		if t.holder != "" {
			n.Held[t.holder]++
		}
		if t.holder != was[z.ID] {
			n.Flips = append(n.Flips, Flip{z.ID, z.Name, was[z.ID], t.holder})
		}
		if t.magma > 0 && t.aqua > 0 && (n.Closest == nil || margin(v.Share) < margin(n.Closest.Share)) {
			n.Closest = &spot
		}
		if resets(n.Tick) { // the map emptied after it: nothing held to forecast
			continue
		}
		if t.holder != "" && !v.Contested {
			n.Tint[t.holder]++
		}
		mine, theirs := t.magma, t.aqua
		if side == runs.Aqua {
			mine, theirs = theirs, mine
		}
		switch {
		case t.holder == side && theirs > 0:
			n.AtRisk = append(n.AtRisk, spot)
		case t.holder == other && mine > 0:
			n.NeedYou = append(n.NeedYou, spot)
		}
	}
	jpAt := func(at time.Time) ([]string, error) {
		if !seasons.on {
			return nil, nil
		}
		_, from, _ := seasonAt(at)
		return jackpotsOf(ctx, s.db, from)
	}
	jp, err := jpAt(n.Tick)
	if err != nil {
		return fail(err)
	}
	jpPrev, err := jpAt(n.Prev)
	if err != nil {
		return fail(err)
	}
	n.Share = mapShares(weighed(now, jp), jp)
	held := map[runs.Side]int{}
	for id, h := range was {
		if h != "" {
			held[h] += weightIn(id, jpPrev)
		}
	}
	n.PrevShare = mapShares(held, jpPrev)
	if seasons.on {
		for _, id := range jp {
			sh := 0.0
			if t := now[id]; t != nil {
				sh = share(t.magma, t.aqua)
			}
			n.Jackpots = append(n.Jackpots, Spot{id, zones[id].Name, sh})
		}
	}
	byClose := func(a, b Spot) int {
		return cmp.Or(cmp.Compare(margin(a.Share), margin(b.Share)), cmp.Compare(a.ID, b.ID))
	}
	slices.SortFunc(n.AtRisk, byClose)
	slices.SortFunc(n.NeedYou, byClose)
	n.AtRisk, n.NeedYou = n.AtRisk[:min(3, len(n.AtRisk))], n.NeedYou[:min(3, len(n.NeedYou))]

	week := map[runs.Side]float64{}
	var pts float64
	rows, err = s.db.Query(ctx, "SELECT side, sum(points) FROM turf_points WHERE tick > $1 AND tick <= $2 GROUP BY side",
		n.Tick.AddDate(0, 0, -7), n.Tick)
	if err != nil {
		return fail(err)
	}
	if _, err := pgx.ForEachRow(rows, []any{&h, &pts}, func() error { week[h] = pts; return nil }); err != nil {
		return fail(err)
	}
	switch {
	case week[runs.Magma] > week[runs.Aqua]:
		n.WeekLeader = runs.Magma
	case week[runs.Aqua] > week[runs.Magma]:
		n.WeekLeader = runs.Aqua
	}

	mine := map[string]bool{}
	rows, err = s.db.Query(ctx, `SELECT zone, sum(points) FROM turf_points
		WHERE pib_id = $1 AND side = $2 AND tick = $3 AND source <> 'blackout' GROUP BY zone`, pib, side, n.Tick)
	if err != nil {
		return fail(err)
	}
	if _, err := pgx.ForEachRow(rows, []any{&id, &pts}, func() error { mine[id], n.Points = true, n.Points+pts; return nil }); err != nil {
		return fail(err)
	}
	n.Points = round1(n.Points)
	for _, f := range n.Flips {
		if f.To == side && mine[f.Zone] {
			n.Tipped = append(n.Tipped, f.Name)
		}
	}

	if n.MVP, err = s.MVPs(ctx, n.Prev, n.Tick); err != nil {
		return fail(err)
	}
	return n, nil
}
