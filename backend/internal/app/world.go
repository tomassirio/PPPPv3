package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
)

// ev:world (docs/superpowers/specs/2026-12-14-events-design.md): what the brain's clock decides.
//
//	kind tick          at the tick    data {"tick": T, "jackpots": [zone]}: turf decays, counts, holds, closes the
//	                                  week or season; jackpots: the season it opens' ×10 zones (picked here, once)
//	kind ticked        after it       data {"tick": T, "handicap": {…}, "turf": {pib: {…}}}: the handicap from
//	                                  then on (turf), the tick's achievement check with each Pib's turf (score)
//	kind spy           after it       data {"tick": T, "spy": {side: pib}}: the daily spy targets (watch)
//	kind season_reset  (dev tools)    data {}: no tick has run (turf)
const evWorld = "ev:world"

// worldData is an ev:world event's data.
type worldData struct {
	Tick     time.Time                  `json:"tick"`               // the tick it is (tick) or follows (ticked, spy)
	Jackpots []string                   `json:"jackpots,omitempty"` // tick: the ×10 zones of the season it opens
	Handicap map[runs.Side]float64      `json:"handicap,omitempty"` // ticked
	Turf     map[int64]score.TurfCounts `json:"turf,omitempty"`     // ticked: Pibs with any
	Spy      map[runs.Side]int64        `json:"spy,omitempty"`      // spy: sides with a target
	// ticked: each Pib with a Trainer Score and a run, as the tick's achievement check needs them
	// (null in a ticked from before it carried them: read live).
	Who map[int64]score.Who `json:"who,omitzero"`
}

// world is ev:world's one writer, the brain's clock: each tick when it is due, then, once turf has
// applied it, what follows it. Each once: before each append it looks back in the stream, so a
// brain that restarts around the tick appends nothing twice.
type world struct {
	db   *pgxpool.Pool
	rdb  *redis.Client
	t    *turf.Service
	spy  func(ctx context.Context, day time.Time) (map[runs.Side]int64, error) // watch.Choose; nil: PPPP_SPY off
	who  func(ctx context.Context) (map[int64]score.Who, error)                // whosOf: ticked's Who; nil (tests): none, read live
	now  func() time.Time
	mu   sync.Mutex // ponytail: one brain appends; a Redis lock if two ever run
	wake chan struct{}
}

func newWorld(db *pgxpool.Pool, rdb *redis.Client, t *turf.Service) *world {
	return &world{db: db, rdb: rdb, t: t, now: time.Now, wake: make(chan struct{}, 1)}
}

// done says whether ev:world has a kind event for tick or a later one since its last season_reset.
// Events of a kind come in tick order, so the newest one decides.
func (w *world) done(ctx context.Context, kind string, tick time.Time) (bool, error) {
	for before := ""; ; {
		es, err := events.Before(ctx, w.rdb, evWorld, before, 64)
		if err != nil || len(es) == 0 {
			return false, err
		}
		for _, e := range es {
			before = e.ID
			if e.Kind == "season_reset" {
				return false, nil
			}
			if e.Kind != kind {
				continue
			}
			var d worldData
			if err := json.Unmarshal(e.Data, &d); err != nil {
				return false, fmt.Errorf("%s %s: %w", evWorld, e.ID, err)
			}
			return !d.Tick.Before(tick), nil
		}
	}
}

// append adds a kind event at at, unless it is done (a season_reset always is added); its id, or
// "" when it was done.
func (w *world) append(ctx context.Context, kind string, at time.Time, d worldData) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if kind != "season_reset" {
		if ok, err := w.done(ctx, kind, d.Tick); err != nil || ok {
			return "", err
		}
	}
	d.Tick = d.Tick.UTC()
	data, err := json.Marshal(d)
	if err != nil {
		return "", err
	}
	return events.Append(ctx, w.rdb, evWorld, events.Event{At: at, Kind: kind, Data: data})
}

// step appends every due tick; with none left for turf to apply, what follows the latest.
func (w *world) step(ctx context.Context) error {
	due, err := w.t.Due(ctx, w.now())
	if err != nil {
		return err
	}
	for _, at := range due {
		jp, err := w.t.TickJackpots(ctx, at)
		if err != nil {
			return err
		}
		if _, err := w.append(ctx, "tick", at, worldData{Tick: at, Jackpots: jp}); err != nil {
			return err
		}
	}
	if len(due) > 0 {
		return nil // turf's reader wakes the clock once it has applied them
	}
	last, err := w.t.Latest(ctx)
	if errors.Is(err, turf.ErrNoTick) {
		return nil
	}
	if err != nil {
		return err
	}
	return w.after(ctx, last)
}

// after appends what follows tick, each once: the handicap and each Pib's turf (ticked), the spy
// targets (spy). Missed ticks get one of each, after the latest.
func (w *world) after(ctx context.Context, tick time.Time) error {
	if ok, err := w.done(ctx, "ticked", tick); err != nil {
		return err
	} else if !ok {
		d := worldData{Tick: tick, Turf: map[int64]score.TurfCounts{}}
		if d.Handicap, err = w.t.Handicap(ctx); err != nil {
			return err
		}
		ps, err := w.t.Pibs(ctx)
		if err != nil {
			return err
		}
		for _, p := range ps {
			var c score.TurfCounts
			if c.Zones, c.Heaviest, err = w.t.Captures(ctx, p); err != nil {
				return err
			}
			if c.SeasonTurf, err = w.t.SeasonBest(ctx, p); err != nil {
				return err
			}
			if c != (score.TurfCounts{}) {
				d.Turf[p] = c
			}
		}
		if w.who != nil {
			if d.Who, err = w.who(ctx); err != nil {
				return err
			}
		}
		if _, err := w.append(ctx, "ticked", w.now(), d); err != nil {
			return err
		}
	}
	if w.spy == nil {
		return nil
	}
	if ok, err := w.done(ctx, "spy", tick); err != nil || ok {
		return err
	}
	targets, err := w.spy(ctx, tick)
	if err != nil {
		return err
	}
	_, err = w.append(ctx, "spy", w.now(), worldData{Tick: tick, Spy: targets})
	return err
}

// nudge wakes the clock (turf applied a tick).
func (w *world) nudge() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// loop runs the clock until ctx ends: at each tick's time, when nudged, and every minute.
func (w *world) loop(ctx context.Context) {
	for {
		if err := w.step(ctx); err != nil && ctx.Err() == nil {
			slog.Error("world clock", "err", err)
		}
		now := w.now()
		wait := min(turf.NextTick(turf.LastTick(now)).Sub(now), time.Minute)
		select {
		case <-ctx.Done():
			return
		case <-w.wake:
		case <-time.After(wait):
		}
	}
}

// force is turf's Clock (dev tools): kind at at now, and back once turf has applied it.
func (w *world) force(ctx context.Context, kind string, at time.Time) error {
	d := worldData{Tick: at}
	if kind == "tick" {
		var err error
		if d.Jackpots, err = w.t.TickJackpots(ctx, at); err != nil {
			return err
		}
	}
	id, err := w.append(ctx, kind, at, d)
	if err != nil || id == "" {
		return err
	}
	wctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return events.Wait(wctx, w.db, "turf", evWorld, id)
}
