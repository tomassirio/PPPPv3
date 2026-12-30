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
	"github.com/tomassirio/PPPPv3/backend/internal/nuzlocke"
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
	Full    bool                       `json:"full,omitempty"`
	Snap    map[string]json.RawMessage `json:"snap"`
	Events  []gen3.Event               `json:"events,omitempty"`
	Active  bool                       `json:"active,omitempty"`
	Invaded bool                       `json:"invaded,omitempty"` // an invasion or live PvP battle was on (the Nuzlocke rules)
}

// whoKey is the snapshot field that carries the report's score.Who (the run, its Pib's mode, mentors
// and counts as they were): sent whole or when it changed, like the snapshot's own fields.
const whoKey = "_who"

// gameLog writes ev:game: the recorder's reports and the play page's power cycles.
type gameLog struct {
	rdb *redis.Client
	// who reads what the readers need about the run from other modules (score.Service.WhoOf), carried
	// in each report; nil (tests): none, the readers read it live.
	who func(ctx context.Context, r runs.Run) (score.Who, error)
	// invaded says whether an invasion or live PvP battle is on for the Pib (link.Battling); nil: never.
	invaded func(pib int64) bool

	mu    sync.Mutex
	last  map[int64]map[string]json.RawMessage // by run: the snapshot as last appended
	full  map[int64]time.Time                  // by run: when its last full one was
	trust map[int64]bool                       // by run: a Pokédex import's report may look torn (dex_import)
	over  map[int64]bool                       // by run: an admin started its Pib over: its late reports are dropped
	used  map[int64]string                     // by run: the ev:delivery Pokédex write a torn report was taken for
}

func newGameLog(rdb *redis.Client) *gameLog {
	return &gameLog{rdb: rdb, last: map[int64]map[string]json.RawMessage{}, full: map[int64]time.Time{}, trust: map[int64]bool{}, over: map[int64]bool{}, used: map[int64]string{}}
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

// fields is a snapshot as its top-level JSON fields, the battle on screen left out but for a run
// under the Nuzlocke rules (battle): it changes every turn and only battle advice (live) and the
// rules read it.
func fields(s gen3.Snapshot, battle bool) (map[string]json.RawMessage, error) {
	s.Battle = s.Battle.Bare() // the foe card's details change every turn and are live only
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	var f map[string]json.RawMessage
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	if !battle {
		delete(f, "Battle")
	}
	return f, nil
}

// report appends a report of run r at at: whole on the run's first since the brain started, after
// a power cycle or fullEvery after its last whole one; otherwise only what changed. Two are never
// appended, for every reader alike: one whose events look torn (gen3.Torn; unless a Pokédex import
// of the run came before it: the first one after that is taken whole, as dex and score do), and one
// where nothing changed and nothing happened (a paused game's heartbeat; turf presence only counts
// the time between reports, at most a minute each, so a pause earns none).
func (g *gameLog) report(ctx context.Context, at time.Time, r runs.Run, snap gen3.Snapshot, evs []gen3.Event, active bool) error {
	_, err := g.add(ctx, at, r, snap, evs, active)
	return err
}

// add is report, with the event's id ("" when none was appended).
func (g *gameLog) add(ctx context.Context, at time.Time, r runs.Run, snap gen3.Snapshot, evs []gen3.Event, active bool) (string, error) {
	var who []byte
	ruled := false
	if g.who != nil {
		w, err := g.who(ctx, r)
		if err != nil {
			return "", err
		}
		if who, err = json.Marshal(w); err != nil {
			return "", err
		}
		ruled = w.Mode == "nuzlocke" && r.ClearedAt == nil
	}
	f, err := fields(snap, ruled)
	if err != nil {
		return "", err
	}
	if who != nil {
		f[whoKey] = who
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.over[r.ID] {
		return "", nil
	}
	if gen3.Torn(evs) {
		if !g.trust[r.ID] && !g.written(ctx, at, r.ID) {
			slog.Warn("report dropped as a torn read", "run", r.ID, "events", len(evs))
			return "", nil
		}
		if g.trust[r.ID] {
			g.used[r.ID] = "trusted"
		}
		delete(g.trust, r.ID)
	}
	d := gameReport{Snap: f, Events: evs, Active: active, Invaded: g.invaded != nil && g.invaded(r.PibID)}
	prev, ok := g.last[r.ID]
	if ok {
		changed := map[string]json.RawMessage{}
		for k, v := range f {
			if !bytes.Equal(prev[k], v) {
				changed[k] = v
			}
		}
		if len(changed) == 0 && len(evs) == 0 {
			return "", nil
		}
		if at.Sub(g.full[r.ID]) < fullEvery {
			d.Snap = changed
		}
	}
	d.Full = !ok || at.Sub(g.full[r.ID]) >= fullEvery
	data, err := json.Marshal(d)
	if err != nil {
		return "", err
	}
	id, err := events.Append(ctx, g.rdb, evGame, events.Event{At: at, Kind: "report", Pib: r.PibID, Run: r.ID, Data: data})
	if err != nil {
		delete(g.last, r.ID) // the next one whole: its readers never saw this one
		return "", err
	}
	g.last[r.ID] = f
	if d.Full {
		g.full[r.ID] = at
	}
	return id, nil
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

// startOver appends an admin's (by) Start over of pib, whose run is run, and drops that run's reports from
// then on: score and dex do not ask if a run is active, and a late report would fill the tables again.
func (g *gameLog) startOver(ctx context.Context, at time.Time, pib, run, by int64) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	id, err := events.Append(ctx, g.rdb, evGame, events.Event{At: at, Kind: progressReset, Pib: pib, Run: run, Data: events.Data(map[string]int64{"by": by})})
	if err == nil {
		g.over[run] = true // a restart loses it: by then the run is inactive and the recorder drops them
	}
	return id, err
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

// decode is report e's data, the run's whole snapshot after it and the Who it carries (nil: a report
// from before reports carried one). Reports must come in order. A run's first report seen here that
// is not whole (the reader started mid-stream) walks back.
func (s *snaps) decode(ctx context.Context, e events.Event) (gen3.Snapshot, gameReport, *score.Who, error) {
	var d gameReport
	if err := json.Unmarshal(e.Data, &d); err != nil {
		return gen3.Snapshot{}, d, nil, fmt.Errorf("report %s: %w", e.ID, err)
	}
	f := d.Snap
	if !d.Full {
		base, ok := s.last[e.Run]
		if !ok {
			var err error
			if base, err = s.back(ctx, e); err != nil {
				return gen3.Snapshot{}, d, nil, err
			}
		}
		f = maps.Clone(base)
		maps.Copy(f, d.Snap)
	}
	s.last[e.Run] = f
	var who *score.Who
	if raw, ok := f[whoKey]; ok {
		who = &score.Who{}
		if err := json.Unmarshal(raw, who); err != nil {
			return gen3.Snapshot{}, d, nil, fmt.Errorf("report %s: who: %w", e.ID, err)
		}
	}
	b, err := json.Marshal(f)
	if err != nil {
		return gen3.Snapshot{}, d, nil, err
	}
	var snap gen3.Snapshot
	if err := json.Unmarshal(b, &snap); err != nil {
		return gen3.Snapshot{}, d, nil, fmt.Errorf("report %s: %w", e.ID, err)
	}
	return snap, d, who, nil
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
// value (no toasts, no live messages). Each runs after its event committed (Reader.After).
type effects struct {
	toast func(pib int64, text string)
	send  func(pib int64, v any)
	tick  func(ctx context.Context, flips []turf.Flip)           // turf applied a tick: bells, looks, the clock
	inked func(side runs.Side)                                   // a side earned turf points ("" a tick): the war bar's push
	spy   func(ctx context.Context, targets map[runs.Side]int64) // the day's spy targets: team chat, spies' streams end
}

// later is a reader's live side effects of the event it is applying, run by its After once the
// event committed; a failed try's are dropped. Only the reader's goroutine uses it.
type later struct{ fns []func() }

func (l *later) add(f func()) { l.fns = append(l.fns, f) }

func (l *later) run() {
	fns := l.fns
	l.fns = nil
	for _, f := range fns {
		f()
	}
}

// deferred makes r's side effects wait for the commit: apply starts each try with none, After runs
// them (live only: with no After wired, nothing is queued).
func deferred(r *events.Reader, l *later) {
	apply, after := r.Apply, r.After
	r.Apply = func(ctx context.Context, tx pgx.Tx, topic string, e events.Event) error {
		l.fns = nil
		return apply(ctx, tx, topic, e)
	}
	r.After = func(ctx context.Context, topic string, e events.Event) {
		l.run()
		if after != nil {
			after(ctx, topic, e)
		}
	}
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

// projections are ev:game's and ev:world's readers (with turf's ev:link), one per module, each at
// its own offset. dx.Firsts is set here: a Pib's first report takes its times from its own seen and
// catch events. A report's Who is its own (score.Who); one from before reports carried it is read
// live. Side effects (toasts, titles, unlocks, server firsts, bells) wait for the commit.
func projections(rdb *redis.Client, f *feed.Service, t *turf.Service, sc *score.Service, dx *dex.Service, vs *veterans.Service, nz nuzReader, fx effects) []events.Reader {
	live := fx.toast != nil // the brain: side effects after the commit
	whoOf := func(ctx context.Context, e events.Event, w *score.Who) (score.Who, error) {
		if w != nil {
			w.Run.ID, w.Run.PibID = e.Run, e.Pib
			return *w, nil
		}
		return sc.WhoOfRun(ctx, e.Run)
	}
	type gameApply func(ctx context.Context, tx pgx.Tx, e events.Event, snap gen3.Snapshot, d gameReport, w *score.Who) error
	reader := func(name string, apply gameApply) events.Reader {
		ss := newSnaps(rdb)
		return events.Reader{Name: name, Topics: []string{evGame},
			Apply: func(ctx context.Context, tx pgx.Tx, _ string, e events.Event) error {
				if e.Kind != "report" {
					return apply(ctx, tx, e, gen3.Snapshot{}, gameReport{}, nil)
				}
				snap, d, w, err := ss.decode(ctx, e)
				if err != nil {
					return err
				}
				return apply(ctx, tx, e, snap, d, w)
			},
			Moved: func() { ss.last = map[int64]map[string]json.RawMessage{} }}
	}
	fr := reader("feed", func(ctx context.Context, tx pgx.Tx, e events.Event, snap gen3.Snapshot, d gameReport, _ *score.Who) error {
		switch e.Kind {
		case "reset":
			return f.Clear(ctx, tx, e.At, e.Run)
		case "report":
			return f.Apply(ctx, tx, e.At, e.Run, snap, d.Events)
		}
		return nil
	})
	fr.Reset = feed.Reset
	turfLater := &later{}
	tr := reader("turf", func(ctx context.Context, tx pgx.Tx, e events.Event, snap gen3.Snapshot, d gameReport, w *score.Who) error {
		if e.Kind != "report" {
			return nil
		}
		who, err := whoOf(ctx, e, w)
		if err != nil {
			return err
		}
		earned, err := t.Apply(ctx, tx, e.At, who.Run, who.Mode, snap, d.Events, d.Active)
		if live {
			for _, x := range earned {
				turfLater.add(func() { fx.send(x.Pib, earnedLive(x)) })
			}
			if len(earned) > 0 && fx.inked != nil {
				turfLater.add(func() { fx.inked(who.Run.Side) })
			}
		}
		return err
	})
	tr.Reset = turf.Reset
	var flips []turf.Flip // the tick just applied (one goroutine), for After
	withWorld(&tr, func(ctx context.Context, tx pgx.Tx, e events.Event, d worldData) (err error) {
		switch e.Kind {
		case "tick":
			flips, err = turf.ApplyTick(ctx, tx, d.Tick, d.Jackpots)
		case "ticked":
			err = turf.ApplyHandicap(ctx, tx, e.At, d.Handicap)
		case "season_reset":
			err = turf.ApplySeasonReset(ctx, tx)
		}
		return err
	})
	withLink(&tr, func(ctx context.Context, tx pgx.Tx, e events.Event, d linkData) error {
		if e.Kind != "invasion_won" || d.Who == nil {
			return nil
		}
		won, err := t.ApplyInvasion(ctx, tx, e.At, d.Who.Run, d.Who.Mode, d.Game, d.Group, d.Num, d.Mode)
		if live && err == nil && won.Points > 0 {
			turfLater.add(func() { fx.send(won.Pib, earnedLive(won)) })
			if fx.inked != nil {
				turfLater.add(func() { fx.inked(d.Who.Run.Side) })
			}
		}
		return err
	})
	if fx.tick != nil {
		tr.After = func(ctx context.Context, topic string, e events.Event) {
			if topic == evWorld && e.Kind == "tick" {
				fx.tick(ctx, flips)
			}
			if topic == evWorld && (e.Kind == "tick" || e.Kind == "season_reset") && fx.inked != nil {
				fx.inked("") // holders moved or the map emptied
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
	scoreLater := &later{}
	if live { // titles and unlocks after the commit
		if on := sc.OnTitle; on != nil {
			sc.OnTitle = func(pib int64, title, grade string) { scoreLater.add(func() { on(pib, title, grade) }) }
		}
		if on := sc.OnUnlock; on != nil {
			sc.OnUnlock = func(ctx context.Context, pib int64, es []score.Entry) { scoreLater.add(func() { on(ctx, pib, es) }) }
		}
	}
	sr := reader("score", func(ctx context.Context, tx pgx.Tx, e events.Event, snap gen3.Snapshot, d gameReport, w *score.Who) error {
		took := scoreImports(e)
		if e.Kind == progressReset {
			return score.StartOver(ctx, tx, e.Pib)
		}
		if e.Kind != "report" {
			return nil
		}
		who, err := whoOf(ctx, e, w)
		if err != nil {
			return err
		}
		return sc.Apply(ctx, tx, e.At, who, snap, d.Events, took)
	})
	sr.Reset = score.Reset
	withWorld(&sr, func(ctx context.Context, tx pgx.Tx, e events.Event, d worldData) error {
		if e.Kind != "ticked" {
			return nil
		}
		return sc.Ticked(ctx, tx, e.At, d.Turf, d.Who)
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
	dexLater := &later{}
	if on := dx.OnFirst; live && on != nil {
		dx.OnFirst = func(x dex.First) { dexLater.add(func() { on(x) }) }
	}
	dr := reader("dex", func(ctx context.Context, tx pgx.Tx, e events.Event, snap gen3.Snapshot, d gameReport, _ *score.Who) error {
		took := dexImports(e)
		if e.Kind == progressReset {
			return dex.StartOver(ctx, tx, e.Pib)
		}
		if e.Kind != "report" {
			return nil
		}
		cur, curEvents = e, d.Events
		return dx.Apply(ctx, tx, e.At, e.Run, snap, took)
	})
	dr.Reset = dex.Reset
	// veterans: ev:game's reports (progress, milestones) and game clears (the Hall of Fame), ev:player's
	// withdrawals, ev:delivery's Pokémon and Pokédexes written, ev:admin's imports.
	vetLater := &later{}
	vapply := vetApply(vs, fx, vetLater)
	vr := reader("veterans", func(ctx context.Context, tx pgx.Tx, e events.Event, snap gen3.Snapshot, d gameReport, _ *score.Who) error {
		return vapply(ctx, tx, e, snap, d)
	})
	vr.Reset = veterans.Reset
	vr.Topics = []string{evGame, evPlayer, evDelivery, evAdmin}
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
	// nuzlocke: the rules on each report of a USOABDNTT run not cleared (by the report's Who), from
	// its own tables and memory; live, each result goes to the recorder's hook (nz.box).
	var res *nuzlocke.Result
	nr := reader("nuzlocke", func(ctx context.Context, tx pgx.Tx, e events.Event, snap gen3.Snapshot, d gameReport, w *score.Who) error {
		res = nil
		if e.Kind != "report" || snap.GameClear {
			return nil
		}
		who, err := whoOf(ctx, e, w)
		if err != nil {
			return err
		}
		if who.Mode != "nuzlocke" || who.Run.ClearedAt != nil {
			return nil
		}
		world, ok := nz.world(ctx, who.Run.CartridgeID)
		if !ok {
			return nil
		}
		r, err := nz.svc.Apply(ctx, tx, e.At, e.Run, snap, world, d.Invaded)
		if err == nil {
			res = &r
		}
		return err
	})
	nr.Reset, nr.Late = nuzlocke.Reset, true
	moved := nr.Moved
	nr.Moved = func() { moved(); nz.svc.Drop() }
	if nz.box != nil {
		nr.After = func(_ context.Context, _ string, e events.Event) {
			if res != nil {
				nz.box.put(e.ID, *res)
			}
		}
	}
	if live {
		deferred(&tr, turfLater)
		deferred(&sr, scoreLater)
		deferred(&dr, dexLater)
		deferred(&vr, vetLater)
	}
	return []events.Reader{fr, tr, sr, dr, vr, wr, nr}
}

// earnedLive tells a Pib on the live socket what they just won for their side.
func earnedLive(e turf.Earning) map[string]any {
	return map[string]any{"t": "earned", "points": e.Points, "source": e.Source, "zone": e.ZoneName}
}
