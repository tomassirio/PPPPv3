package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/dex"
	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
	"github.com/tomassirio/PPPPv3/backend/internal/veterans"
	"github.com/tomassirio/PPPPv3/backend/internal/watch"
)

// ev:game (docs/superpowers/specs/2026-12-14-events-design.md): the consoles' reports, and the
// projections that read them.
const (
	evGame    = "ev:game"
	fullEvery = 5 * time.Minute // a run's full snapshot at least this often; its changes in between
)

// gameReport is a report event's data: the snapshot whole (Full) or the top-level fields that
// changed since the run's last report, and what happened.
type gameReport struct {
	Full   bool                       `json:"full,omitempty"`
	Snap   map[string]json.RawMessage `json:"snap"`
	Events []gen3.Event               `json:"events,omitempty"`
	Active bool                       `json:"active,omitempty"`
}

// gameLog writes ev:game: the recorder's reports and the play page's power cycles.
type gameLog struct {
	rdb   *redis.Client
	mu    sync.Mutex
	last  map[int64]map[string]json.RawMessage // by run: the snapshot as last appended
	full  map[int64]time.Time                  // by run: when its last full one was
	trust map[int64]bool                       // by run: a Pokédex import's report may look torn (dex_import)
	used  map[int64]string                     // by run: the ev:delivery Pokédex write a torn report was taken for
}

func newGameLog(rdb *redis.Client) *gameLog {
	return &gameLog{rdb: rdb, last: map[int64]map[string]json.RawMessage{}, full: map[int64]time.Time{}, trust: map[int64]bool{}, used: map[int64]string{}}
}

// written says whether ev:delivery has a Pokédex written into run's game in the 10 minutes before
// at that no torn report was taken for yet: the trust a restart between the import and its report
// lost. ev:delivery is quiet: its last 50 events reach back far enough.
func (g *gameLog) written(ctx context.Context, at time.Time, run int64) bool {
	es, err := events.Before(ctx, g.rdb, evDelivery, "", 50)
	if err != nil {
		slog.Warn("ev:delivery not read for a torn report", "run", run, "err", err)
		return false
	}
	for _, e := range es {
		var d struct{ What string }
		if e.Run != run || e.Kind != "delivered" || at.Sub(e.At) > 10*time.Minute || json.Unmarshal(e.Data, &d) != nil || d.What != "vet_dex" {
			continue
		}
		taken := g.used[run] == e.ID || g.used[run] == "trusted" // the live trust took this write's report
		g.used[run] = e.ID
		return !taken
	}
	return false
}

// fields is a snapshot as its top-level JSON fields, the battle on screen left out: it changes
// every turn and only battle advice (live) reads it.
func fields(s gen3.Snapshot) (map[string]json.RawMessage, error) {
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	var f map[string]json.RawMessage
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	delete(f, "Battle")
	return f, nil
}

// report appends a report of run r at at: whole on the run's first since the brain started, after
// a power cycle or fullEvery after its last whole one; otherwise only what changed. Two are never
// appended, for every reader alike: one whose events look torn (gen3.Torn; unless a Pokédex import
// of the run came before it: the first one after that is taken whole, as dex and score do), and one
// where nothing changed and nothing happened (a paused game's heartbeat; turf presence only counts
// the time between reports, at most a minute each, so a pause earns none).
func (g *gameLog) report(ctx context.Context, at time.Time, r runs.Run, snap gen3.Snapshot, evs []gen3.Event, active bool) error {
	f, err := fields(snap)
	if err != nil {
		return err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if gen3.Torn(evs) {
		if !g.trust[r.ID] && !g.written(ctx, at, r.ID) {
			slog.Warn("report dropped as a torn read", "run", r.ID, "events", len(evs))
			return nil
		}
		if g.trust[r.ID] {
			g.used[r.ID] = "trusted"
		}
		delete(g.trust, r.ID)
	}
	d := gameReport{Snap: f, Events: evs, Active: active}
	prev, ok := g.last[r.ID]
	if ok {
		changed := map[string]json.RawMessage{}
		for k, v := range f {
			if !bytes.Equal(prev[k], v) {
				changed[k] = v
			}
		}
		if len(changed) == 0 && len(evs) == 0 {
			return nil
		}
		if at.Sub(g.full[r.ID]) < fullEvery {
			d.Snap = changed
		}
	}
	d.Full = !ok || at.Sub(g.full[r.ID]) >= fullEvery
	data, err := json.Marshal(d)
	if err != nil {
		return err
	}
	if _, err := events.Append(ctx, g.rdb, evGame, events.Event{At: at, Kind: "report", Pib: r.PibID, Run: r.ID, Data: data}); err != nil {
		delete(g.last, r.ID) // the next one whole: its readers never saw this one
		return err
	}
	g.last[r.ID] = f
	if d.Full {
		g.full[r.ID] = at
	}
	return nil
}

// imported appends that the brain is writing a whole Pokédex into run's game (veterans): the report
// that shows it would look torn, and dex and score take it whole. Before the write: the report after
// it may come at once.
func (g *gameLog) imported(ctx context.Context, at time.Time, pib, run int64) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if _, err := events.Append(ctx, g.rdb, evGame, events.Event{At: at, Kind: "dex_import", Pib: pib, Run: run}); err != nil {
		return err
	}
	g.trust[run] = true // a restart loses it: then the write's ev:delivery outcome stands in (written)
	return nil
}

// reset appends a power cycle of run (the party is gone until the next report, which is whole).
func (g *gameLog) reset(ctx context.Context, at time.Time, pib, run int64) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.last, run)
	_, err := events.Append(ctx, g.rdb, evGame, events.Event{At: at, Kind: "reset", Pib: pib, Run: run})
	return err
}

// snaps rebuilds each run's whole snapshot from ev:game's reports, for one reader (each is at its
// own place in the stream).
type snaps struct {
	rdb  *redis.Client
	last map[int64]map[string]json.RawMessage // by run
}

func newSnaps(rdb *redis.Client) *snaps {
	return &snaps{rdb: rdb, last: map[int64]map[string]json.RawMessage{}}
}

// decode is report e's data and the run's whole snapshot after it. Reports must come in order. A
// run's first report seen here that is not whole (the reader started mid-stream) walks back.
func (s *snaps) decode(ctx context.Context, e events.Event) (gen3.Snapshot, gameReport, error) {
	var d gameReport
	if err := json.Unmarshal(e.Data, &d); err != nil {
		return gen3.Snapshot{}, d, fmt.Errorf("report %s: %w", e.ID, err)
	}
	f := d.Snap
	if !d.Full {
		base, ok := s.last[e.Run]
		if !ok {
			var err error
			if base, err = s.back(ctx, e); err != nil {
				return gen3.Snapshot{}, d, err
			}
		}
		f = maps.Clone(base)
		maps.Copy(f, d.Snap)
	}
	s.last[e.Run] = f
	b, err := json.Marshal(f)
	if err != nil {
		return gen3.Snapshot{}, d, err
	}
	var snap gen3.Snapshot
	if err := json.Unmarshal(b, &snap); err != nil {
		return gen3.Snapshot{}, d, fmt.Errorf("report %s: %w", e.ID, err)
	}
	return snap, d, nil
}

// back is e's run's snapshot before e, from the stream: its last whole report and the changes since.
func (s *snaps) back(ctx context.Context, e events.Event) (map[string]json.RawMessage, error) {
	var changes []map[string]json.RawMessage // newest first
	for before := e.ID; ; {
		es, err := events.Before(ctx, s.rdb, evGame, before, 256)
		if err != nil {
			return nil, err
		}
		if len(es) == 0 {
			return nil, fmt.Errorf("report %s: no whole report of run %d before it", e.ID, e.Run)
		}
		for _, x := range es {
			before = x.ID
			if x.Run != e.Run || x.Kind != "report" {
				continue
			}
			var d gameReport
			if err := json.Unmarshal(x.Data, &d); err != nil {
				return nil, fmt.Errorf("report %s: %w", x.ID, err)
			}
			if !d.Full {
				changes = append(changes, d.Snap)
				continue
			}
			for i := len(changes) - 1; i >= 0; i-- {
				maps.Copy(d.Snap, changes[i])
			}
			return d.Snap, nil
		}
	}
}

// effects is what projections do beyond their tables, in the brain only: `pppp3 replay` passes the zero
// value (no toasts, no live messages). tick and spy run after their event committed (Reader.After).
type effects struct {
	toast func(pib int64, text string)
	send  func(pib int64, v any)
	tick  func(ctx context.Context, flips []turf.Flip)           // turf applied a tick: bells, looks, the clock
	spy   func(ctx context.Context, targets map[runs.Side]int64) // the day's spy targets: team chat, spies' streams end
}

// withWorld makes r a reader of ev:world too, after ev:game (ties: ev:game first): apply gets
// ev:world's events with their data.
func withWorld(r *events.Reader, apply func(ctx context.Context, tx pgx.Tx, e events.Event, d worldData) error) {
	game := r.Apply
	r.Topics = append(r.Topics, evWorld)
	r.Apply = func(ctx context.Context, tx pgx.Tx, topic string, e events.Event) error {
		if topic != evWorld {
			return game(ctx, tx, topic, e)
		}
		var d worldData
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return fmt.Errorf("%s %s: %w", evWorld, e.ID, err)
		}
		return apply(ctx, tx, e, d)
	}
}

// projections are ev:game's and ev:world's readers, one per module, each at its own offset. dx.Firsts
// is set here: a Pib's first report takes its times from its own seen and catch events.
func projections(rdb *redis.Client, f *feed.Service, t *turf.Service, sc *score.Service, dx *dex.Service, vs *veterans.Service, fx effects) []events.Reader {
	reader := func(name string, apply func(ctx context.Context, tx pgx.Tx, e events.Event, snap gen3.Snapshot, d gameReport) error) events.Reader {
		ss := newSnaps(rdb)
		return events.Reader{Name: name, Topics: []string{evGame},
			Apply: func(ctx context.Context, tx pgx.Tx, _ string, e events.Event) error {
				if e.Kind != "report" {
					return apply(ctx, tx, e, gen3.Snapshot{}, gameReport{})
				}
				snap, d, err := ss.decode(ctx, e)
				if err != nil {
					return err
				}
				return apply(ctx, tx, e, snap, d)
			},
			Moved: func() { ss.last = map[int64]map[string]json.RawMessage{} }}
	}
	fr := reader("feed", func(ctx context.Context, tx pgx.Tx, e events.Event, snap gen3.Snapshot, d gameReport) error {
		switch e.Kind {
		case "reset":
			return f.Clear(ctx, tx, e.At, e.Run)
		case "report":
			return f.Apply(ctx, tx, e.At, e.Run, snap, d.Events)
		}
		return nil
	})
	fr.Reset = feed.Reset
	tr := reader("turf", func(ctx context.Context, tx pgx.Tx, e events.Event, snap gen3.Snapshot, d gameReport) error {
		if e.Kind != "report" {
			return nil
		}
		earned, err := t.Apply(ctx, tx, e.At, e.Run, snap, d.Events, d.Active)
		if fx.toast != nil {
			for _, x := range earned {
				fx.toast(x.Pib, fmt.Sprintf("+%.1f %s", x.Points, x.ZoneName))
			}
		}
		return err
	})
	tr.Reset = turf.Reset
	var flips []turf.Flip // the tick just applied (one goroutine), for After
	withWorld(&tr, func(ctx context.Context, tx pgx.Tx, e events.Event, d worldData) (err error) {
		switch e.Kind {
		case "tick":
			flips, err = turf.ApplyTick(ctx, tx, d.Tick)
		case "ticked":
			err = turf.ApplyHandicap(ctx, tx, e.At, d.Handicap)
		case "season_reset":
			err = turf.ApplySeasonReset(ctx, tx)
		}
		return err
	})
	if fx.tick != nil {
		tr.After = func(ctx context.Context, topic string, e events.Event) {
			if topic == evWorld && e.Kind == "tick" {
				fx.tick(ctx, flips)
			}
		}
	}
	// imports is a reader's runs with a Pokédex import whose report has not come yet (dex_import).
	imports := func() func(e events.Event) func() bool {
		pending := map[int64]bool{}
		return func(e events.Event) func() bool {
			if e.Kind == "dex_import" {
				pending[e.Run] = true
			}
			return func() bool { ok := pending[e.Run]; delete(pending, e.Run); return ok }
		}
	}
	scoreImports := imports()
	sr := reader("score", func(ctx context.Context, tx pgx.Tx, e events.Event, snap gen3.Snapshot, d gameReport) error {
		took := scoreImports(e)
		if e.Kind != "report" {
			return nil
		}
		return sc.Apply(ctx, tx, e.At, e.Run, snap, d.Events, took)
	})
	sr.Reset = score.Reset
	withWorld(&sr, func(ctx context.Context, tx pgx.Tx, e events.Event, d worldData) error {
		if e.Kind != "ticked" {
			return nil
		}
		return sc.Ticked(ctx, tx, e.At, d.Turf)
	})
	var cur events.Event // the dex reader's report being applied (one goroutine): dx.Firsts reads it
	var curEvents []gen3.Event
	dx.Firsts = func(context.Context, int64) (seen, caught map[uint16]time.Time, err error) {
		seen, caught = map[uint16]time.Time{}, map[uint16]time.Time{}
		for _, e := range curEvents {
			n, _ := e.Data["dex"].(float64) // from JSON
			switch e.Kind {
			case "seen":
				seen[uint16(n)] = cur.At
			case "catch":
				caught[uint16(n)] = cur.At
			}
		}
		return seen, caught, nil
	}
	dexImports := imports()
	dr := reader("dex", func(ctx context.Context, tx pgx.Tx, e events.Event, snap gen3.Snapshot, d gameReport) error {
		took := dexImports(e)
		if e.Kind != "report" {
			return nil
		}
		cur, curEvents = e, d.Events
		return dx.Apply(ctx, tx, e.At, e.Run, snap, took)
	})
	dr.Reset = dex.Reset
	// veterans: ev:game's reports (progress, milestones) and game clears (the Hall of Fame), ev:player's
	// withdrawals, ev:delivery's Pokémon and Pokédexes written.
	vr := reader("veterans", vetApply(vs, fx))
	vr.Reset = veterans.Reset
	vr.Topics = []string{evGame, evPlayer, evDelivery}
	reports := vr.Apply
	vr.Apply = func(ctx context.Context, tx pgx.Tx, topic string, e events.Event) error {
		if topic == evGame && e.Kind == "report" {
			return reports(ctx, tx, topic, e)
		}
		return veterans.Apply(ctx, tx, e)
	}
	wr := events.Reader{Name: "watch", Reset: watch.Reset} // ev:world only
	withWorld(&wr, func(ctx context.Context, tx pgx.Tx, e events.Event, d worldData) error {
		if e.Kind != "spy" {
			return nil
		}
		return watch.Apply(ctx, tx, d.Tick, d.Spy)
	})
	if fx.spy != nil {
		wr.After = func(ctx context.Context, _ string, e events.Event) {
			var d worldData
			if e.Kind == "spy" && json.Unmarshal(e.Data, &d) == nil {
				fx.spy(ctx, d.Spy)
			}
		}
	}
	return []events.Reader{fr, tr, sr, dr, vr, wr}
}
