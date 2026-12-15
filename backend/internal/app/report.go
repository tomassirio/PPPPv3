package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/dex"
	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/mentor"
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
			War:      report.War{Score: n.Held, Flips: []report.Flip{}, WeekLeader: n.WeekLeader, Share: n.Share, PrevShare: n.PrevShare},
			MVP:      map[runs.Side]*report.Who{},
			Forecast: report.Forecast{Tint: n.Tint, AtRisk: zones(n.AtRisk), NeedYou: zones(n.NeedYou)}}
		for _, j := range n.Jackpots {
			r.Jackpots = append(r.Jackpots, j.Name)
		}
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

// parcel is a gift on its way from either queue: the daily report's or a mentor's (from: their name).
type parcel struct {
	report.Gift
	name, from string
	delivered  func(context.Context) error
	full       func(context.Context) error        // ev:delivery's full
	failed     func(context.Context, error) error // ev:delivery's failed: the write reached the game and failed
}

// gifts delivers a run's Pib's pending gifts into their running game, the report's then their
// mentors', oldest first, and tells the Pib on the live socket: {"t": "gift", "item": "Great Ball",
// "qty": 3} (a Pokémon: {"item": "Mew", "qty": 1, "level": 5}; a mentor's: "from": "Dante"), or once
// with "full": true while the PC (or its boxes) is full, and while the player is not free on the
// overworld (a menu, the PC itself) how many wait: {"t": "gifts_waiting", "n": 2}. The recorder calls
// it (in its own goroutine) with every report's run, so a gift waiting for a free overworld is tried
// again at the next report. One delivery per Pib at a time: two writes of the same gift would pay it
// twice. me nil: no mentors' gifts.
//
// ponytail: a write the worker made whose answer is lost (the link drops right then) stays pending
// and is written again: the Pib gets it twice. Rare; an id in the game's memory would stop it.
// ponytail: three queries per report per running console; an in-memory set of Pibs with gifts when
// it shows.
// Each outcome is an ev:delivery event (Delivered, Full, Failed wait for their reader): full once
// while the PC stays full, failed once per gift per brain; not running or not now, none.
func gifts(runOf func(context.Context, int64) (runs.Run, error), re *report.Service, me *mentor.Service, gift func(pib int64, g report.Gift) error, send func(pib int64, v any)) func(run int64) {
	var mu sync.Mutex
	busy, full := map[int64]bool{}, map[int64]bool{} // full: told already, until a gift lands
	failed := map[string]bool{}                      // gifts whose failure is recorded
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
		ps := make([]parcel, 0, len(gs))
		for _, g := range gs {
			from := ""
			if g.Mystery {
				from = "Mystery Gift"
			}
			ps = append(ps, parcel{Gift: g, name: report.ItemName(g.Item), from: from, delivered: func(ctx context.Context) error { return re.Delivered(ctx, g.ID) },
				full: func(ctx context.Context) error { return re.Full(ctx, g.ID) }, failed: func(ctx context.Context, err error) error { return re.Failed(ctx, g.ID, err) }})
		}
		if me != nil {
			ms, err := me.Pending(ctx, r.PibID)
			if err != nil {
				slog.Error("mentor gifts", "pib", r.PibID, "err", err)
			}
			for _, m := range ms {
				ps = append(ps, parcel{Gift: report.Gift{ID: m.ID, Pib: r.PibID, Item: m.Item, Qty: m.Qty}, name: m.Name, from: m.From,
					delivered: func(ctx context.Context) error { return me.Delivered(ctx, m.ID) },
					full:      func(ctx context.Context) error { return me.Full(ctx, m.ID) },
					failed:    func(ctx context.Context, err error) error { return me.Failed(ctx, m.ID, err) }})
			}
		}
		for i, p := range ps {
			msg := map[string]any{"t": "gift", "item": p.name, "qty": p.Qty}
			if p.Species != 0 {
				msg["item"], msg["level"] = cmp.Or(report.MonName(p.Species), fmt.Sprintf("No. %d", p.Species)), p.Level
			}
			if p.from != "" {
				msg["from"] = p.from
			}
			err := gift(r.PibID, p.Gift)
			switch {
			case err == nil:
				if err := p.delivered(ctx); err != nil {
					slog.Error("gift delivered but not marked: it lands again", "gift", p.ID, "from", p.from, "err", err)
					return
				}
				mu.Lock()
				delete(full, r.PibID)
				mu.Unlock()
				send(r.PibID, msg)
			case errors.Is(err, fleet.ErrPCFull), errors.Is(err, fleet.ErrBoxesFull):
				mu.Lock()
				told := full[r.PibID]
				full[r.PibID] = true
				mu.Unlock()
				if !told {
					if err := p.full(ctx); err != nil {
						slog.Error("gift full not marked", "gift", p.ID, "err", err)
					}
					msg["full"] = true
					send(r.PibID, msg)
				}
				if errors.Is(err, fleet.ErrBoxesFull) {
					continue // boxes only hold Pokémon: the items behind it still fit
				}
				return
			default: // not running, not on the overworld, no worker, or failed: the next report tries again
				if errors.Is(err, fleet.ErrNotNow) {
					send(r.PibID, map[string]any{"t": "gifts_waiting", "n": len(ps) - i})
				}
				if notTried(err) {
					return
				}
				key := fmt.Sprint(p.from != "", p.ID)
				mu.Lock()
				first := !failed[key]
				failed[key] = true
				mu.Unlock()
				if first {
					if err := p.failed(ctx, err); err != nil {
						slog.Error("gift failure not recorded", "gift", p.ID, "err", err)
					}
				}
				return
			}
		}
	}
}

// seasonsOf is report.Service.Seasons: turf's closed seasons in the report's words.
func seasonsOf(t *turf.Service) func(context.Context) ([]report.Season, error) {
	return func(ctx context.Context) ([]report.Season, error) {
		ss, err := t.Seasons(ctx)
		out := make([]report.Season, 0, len(ss))
		for _, x := range ss {
			out = append(out, report.Season(x))
		}
		return out, err
	}
}

// seasonAt is report.Service.SeasonAt: turf's running season at tick at.
func seasonAt(at time.Time) *report.SeasonInfo {
	st, ok := turf.SeasonAt(at)
	if !ok {
		return nil
	}
	return &report.SeasonInfo{
		N:         st.N,
		Pos:       st.Pos,
		Day:       st.Day,
		TotalDays: st.TotalDays,
		From:      st.From,
		To:        st.To,
		Prized:    st.Prized,
	}
}

// mvps is report.Service.MVPs: turf's top Pibs in the report's words.
func mvps(t *turf.Service) func(context.Context, time.Time, time.Time) (map[runs.Side]*report.Who, error) {
	return func(ctx context.Context, from, to time.Time) (map[runs.Side]*report.Who, error) {
		m, err := t.MVPs(ctx, from, to)
		out := map[runs.Side]*report.Who{}
		for side, top := range m {
			w := report.Who(*top)
			out[side] = &w
		}
		return out, err
	}
}

// giftInto is gifts' gift: an item into the PC, a Pokémon into its boxes, on the Pib's console.
func giftInto(f *fleet.Fleet) func(int64, report.Gift) error {
	return func(pib int64, g report.Gift) error {
		if g.Species != 0 {
			return f.GiftMon(pib, g.Species, g.Level)
		}
		return f.Gift(pib, g.Item, g.Qty)
	}
}

// podium is report.Service.Podium: turf's podium in the report's words.
func podium(t *turf.Service) func(context.Context, time.Time, time.Time, int) (map[runs.Side][]report.Who, error) {
	return func(ctx context.Context, from, to time.Time, n int) (map[runs.Side][]report.Who, error) {
		p, err := t.Podium(ctx, from, to, n)
		out := map[runs.Side][]report.Who{}
		for side, ts := range p {
			for _, x := range ts {
				out[side] = append(out[side], report.Who(x))
			}
		}
		return out, err
	}
}

// serverFirsts is report.Service.ServerFirsts: score's firsts.
func serverFirsts(s *score.Service) func(context.Context) ([]report.Feat, error) {
	return func(ctx context.Context) ([]report.Feat, error) {
		fs, err := s.Firsts(ctx)
		out := make([]report.Feat, 0, len(fs))
		for _, f := range fs {
			out = append(out, report.Feat(f))
		}
		return out, err
	}
}

// holders is report.Service.Holders: score's record holders.
func holders(s *score.Service) func(context.Context) ([]report.Holder, error) {
	return func(ctx context.Context) ([]report.Holder, error) {
		hs, err := s.Holders(ctx)
		out := make([]report.Holder, 0, len(hs))
		for _, h := range hs {
			out = append(out, report.Holder(h))
		}
		return out, err
	}
}
