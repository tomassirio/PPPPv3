package app

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/dex"
	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
)

// night is report.Service.Night: turf's night in the report's words.
func night(t *turf.Service) func(context.Context, int64, runs.Side) (report.Night, error) {
	return func(ctx context.Context, pib int64, side runs.Side) (report.Night, error) {
		n, err := t.Night(ctx, pib, side)
		if errors.Is(err, turf.ErrNoTick) {
			return report.Night{}, report.ErrNoTick
		}
		if err != nil {
			return report.Night{}, err
		}
		zones := func(ss []turf.Spot) []report.Zone {
			out := []report.Zone{}
			for _, s := range ss {
				out = append(out, report.Zone(s))
			}
			return out
		}
		r := report.Night{Tick: n.Tick, Prev: n.Prev, Points: n.Points, Tipped: n.Tipped,
			War:      report.War{Score: n.Held, Flips: []report.Flip{}, WeekLeader: n.WeekLeader},
			MVP:      map[runs.Side]*report.Who{},
			Forecast: report.Forecast{Weather: n.Weather, AtRisk: zones(n.AtRisk), NeedYou: zones(n.NeedYou)}}
		for _, f := range n.Flips {
			r.War.Flips = append(r.War.Flips, report.Flip(f))
		}
		if n.Closest != nil {
			c := report.Zone(*n.Closest)
			r.War.Closest = &c
		}
		for side, m := range n.MVP {
			w := report.Who(*m)
			r.MVP[side] = &w
		}
		return r, nil
	}
}

// firsts is report.Service.Firsts: the Pokédex's server-first catches.
func firsts(d *dex.Service) func(context.Context, time.Time, time.Time) ([]report.First, error) {
	return func(ctx context.Context, from, to time.Time) ([]report.First, error) {
		fs, err := d.FirstsBetween(ctx, from, to)
		out := make([]report.First, 0, len(fs))
		for _, f := range fs {
			out = append(out, report.First(f))
		}
		return out, err
	}
}

// standing is report.Service.Standing: the trainer card's rank and title.
func standing(sc *score.Service) func(context.Context, int64) (int, string, bool) {
	return func(ctx context.Context, pib int64) (int, string, bool) {
		c, err := sc.Card(ctx, pib)
		if err != nil {
			if !errors.Is(err, score.ErrNoScore) {
				slog.Error("report: standing", "pib", pib, "err", err)
			}
			return 0, "", false
		}
		return c.Rank, c.Title, true
	}
}

// gifts delivers a run's Pib's pending gifts into their running game, oldest first, and tells the
// Pib on the live socket: {"t": "gift", "item": "Great Ball", "qty": 3}, or once with "full": true
// while the PC is full. The recorder calls it (in its own goroutine) with every report's run, so a
// gift waiting for a free overworld is tried again at the next report. One delivery per Pib at a
// time: two writes of the same gift would pay it twice.
//
// ponytail: a write the worker made whose answer is lost (the link drops right then) stays pending
// and is written again: the Pib gets it twice. Rare; an id in the game's memory would stop it.
// ponytail: two queries per report per running console; an in-memory set of Pibs with gifts when
// it shows.
func gifts(runOf func(context.Context, int64) (runs.Run, error), re *report.Service, gift func(pib int64, item, qty uint16) error, send func(pib int64, v any)) func(run int64) {
	var mu sync.Mutex
	busy, full := map[int64]bool{}, map[int64]bool{} // full: told already, until a gift lands
	return func(run int64) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		r, err := runOf(ctx, run)
		if err != nil {
			slog.Error("gifts: run", "run", run, "err", err)
			return
		}
		mu.Lock() // before Pending: a list read while another delivery runs may hold a gift it lands
		if busy[r.PibID] {
			mu.Unlock()
			return
		}
		busy[r.PibID] = true
		mu.Unlock()
		defer func() {
			mu.Lock()
			delete(busy, r.PibID)
			mu.Unlock()
		}()
		gs, err := re.Pending(ctx, r.PibID)
		if err != nil {
			slog.Error("gifts", "pib", r.PibID, "err", err)
			return
		}
		for _, g := range gs {
			msg := map[string]any{"t": "gift", "item": report.ItemName(g.Item), "qty": g.Qty}
			err := gift(r.PibID, g.Item, g.Qty)
			switch {
			case err == nil:
				if err := re.Delivered(ctx, g.ID); err != nil {
					slog.Error("gift delivered but not marked: it lands again", "gift", g.ID, "err", err)
					return
				}
				mu.Lock()
				delete(full, r.PibID)
				mu.Unlock()
				send(r.PibID, msg)
			case errors.Is(err, fleet.ErrPCFull):
				mu.Lock()
				told := full[r.PibID]
				full[r.PibID] = true
				mu.Unlock()
				if !told {
					msg["full"] = true
					send(r.PibID, msg)
				}
				return
			default: // not running, not on the overworld, no worker: the next report tries again
				return
			}
		}
	}
}
