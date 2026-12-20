package app

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/dex"
	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/nuzlocke"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
	"github.com/tomassirio/PPPPv3/backend/internal/veterans"
)

// dexSet is a Pokédex bitset with these National Dex numbers.
func dexSet(ns ...uint16) (b [52]byte) {
	for _, n := range ns {
		b[(n-1)/8] |= 1 << ((n - 1) % 8)
	}
	return b
}

// A run's first report is full, the next ones only what changed (never the battle), a full one
// again 5 minutes on or after a power cycle; a reader rebuilds the whole snapshot from either, and
// one that starts mid-stream walks back to the last full report.
func TestGameCodec(t *testing.T) {
	ctx := context.Background()
	rdb := testkit.Redis(t)
	g := newGameLog(rdb)
	r := runs.Run{ID: 3, PibID: 4}
	t0 := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	snap := gen3.Snapshot{Name: "MAY", MapNum: 9, TopLevel: 5, Party: []gen3.Mon{{Dex: 252, Level: 5}},
		Battle: gen3.Battle{On: true}}
	report := func(at time.Time) {
		t.Helper()
		if err := g.report(ctx, at, r, snap, []gen3.Event{{Kind: "map", Data: map[string]any{}}}, true); err != nil {
			t.Fatal(err)
		}
	}
	report(t0)
	snap.MapNum, snap.PlaySeconds = 10, 7
	report(t0.Add(time.Minute))
	snap.TopLevel = 6
	report(t0.Add(2 * time.Minute))
	report(t0.Add(7 * time.Minute)) // 5 minutes after the last full one
	if err := g.reset(ctx, t0.Add(8*time.Minute), r.PibID, r.ID); err != nil {
		t.Fatal(err)
	}
	report(t0.Add(9 * time.Minute))

	es, err := events.Range(ctx, rdb, evGame, "0-0", 100)
	if err != nil || len(es) != 6 {
		t.Fatalf("events = %d %v", len(es), err)
	}
	var fulls []bool
	for _, e := range es {
		if e.Pib != 4 || e.Run != 3 {
			t.Fatalf("event %+v", e)
		}
		if strings.Contains(string(e.Data), "Battle") {
			t.Fatalf("the battle went into ev:game: %s", e.Data)
		}
		var d gameReport
		if err := json.Unmarshal(e.Data, &d); err != nil {
			t.Fatal(err)
		}
		fulls = append(fulls, d.Full)
	}
	if want := []bool{true, false, false, true, false, true}; !equalBools(fulls, want) || es[4].Kind != "reset" {
		t.Fatalf("full = %v, want %v; kinds %s", fulls, want, es[4].Kind)
	}
	var delta gameReport
	if err := json.Unmarshal(es[2].Data, &delta); err != nil || len(delta.Snap) != 1 || delta.Snap["TopLevel"] == nil {
		t.Fatalf("delta = %v %v", delta.Snap, err)
	}

	// A fresh reader at the third report: back to the first (full), then the second's changes.
	ss := newSnaps(rdb)
	got, d, _, err := ss.decode(ctx, es[2])
	if err != nil || got.MapNum != 10 || got.PlaySeconds != 7 || got.TopLevel != 6 || got.Name != "MAY" || len(got.Party) != 1 || got.Battle.On || !d.Active || len(d.Events) != 1 {
		t.Fatalf("rebuilt %+v %+v %v", got, d, err)
	}
}

func equalBools(a, b []bool) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// gameWorld is two Pibs with a run each and the ev:game and ev:world projections.
type gameWorld struct {
	db     *pgxpool.Pool
	rdb    *redis.Client
	rs     *runs.Service
	ps     *pibs.Service
	cs     *carts.Service
	a, b   runs.Run
	tables []string
	nz     func(context.Context, int64) (nuzlocke.World, bool) // the Nuzlocke rules' world; nil: none
}

func (w gameWorld) readers() []events.Reader {
	f := feed.New(w.db)
	tu := turf.New(w.db, w.rs, w.ps)
	sc := score.New(w.db, w.rs, w.ps)
	sc.DayStart, sc.WeekStart = turf.LastTick, turf.WeekStart
	sc.Counts = func(context.Context, int64, bool) (score.Counts, error) { return score.Counts{}, nil } // turf's come in ticked
	dx := dex.New(w.db, w.rs, w.ps, w.cs)
	nz := nuzReader{svc: nuzlocke.New(w.db), world: w.nz}
	if nz.world == nil {
		nz.world = func(context.Context, int64) (nuzlocke.World, bool) { return nuzlocke.World{}, false }
	}
	return projections(w.rdb, f, tu, sc, dx, veterans.New(w.db), nz, effects{})
}

// dump is every projection table as text, rows in a fixed order.
func (w gameWorld) dump(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, tb := range w.tables {
		row := "to_jsonb(x)"
		var s string
		if err := w.db.QueryRow(context.Background(), "SELECT coalesce(json_agg("+row+" ORDER BY "+row+"::text), '[]')::text FROM "+tb+" x").Scan(&s); err != nil {
			t.Fatal(err)
		}
		out[tb] = s
	}
	return out
}

// TestReplayIsDeterministic: recorded reports go through the recorder's log and the live readers;
// wiped and replayed (by fresh readers, as `pppp3 replay` runs them), every projection table comes
// back the same, rows from before go-live (genesis) included.
func TestReplayIsDeterministic(t *testing.T) {
	ctx := context.Background()
	db, rdb := testkit.Postgres(t), testkit.Redis(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range []string{"sapphire", "emerald"} {
		if _, err := db.Exec(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ($1, '1.0', $1)", g); err != nil {
			t.Fatal(err)
		}
	}
	ps := pibs.New(db)
	rs := runs.New(db, cs, ps)
	rs.Strength = func(context.Context) (map[runs.Side]float64, error) {
		return map[runs.Side]float64{runs.Magma: 1, runs.Aqua: 1}, nil
	}
	w := gameWorld{db: db, rdb: rdb, rs: rs, ps: ps, cs: cs, tables: []string{"game_events", "progress", "turf_points", "turf_pibs",
		"scores", "trainer_points", "achievements", "achievement_checks", "records", "dex_owners", "vet_progress", "vet_milestones",
		"ticks", "zone_days", "turf_handicaps", "spy_targets", "turf_presence"}}
	start := func(email string, side runs.Side, g carts.Game) runs.Run {
		p, err := ps.Ensure(ctx, email, strings.TrimSuffix(email, "@x.io"))
		if err != nil {
			t.Fatal(err)
		}
		r, err := rs.Start(ctx, p.ID, side, g)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	w.a, w.b = start("a@x.io", runs.Magma, carts.GameSapphire), start("b@x.io", runs.Aqua, carts.GameEmerald)
	// Before go-live: b had a Pokédex row (and so does the genesis copy the migration made).
	for _, tb := range []string{"dex_owners", "genesis_dex_owners"} {
		if _, err := db.Exec(ctx, "INSERT INTO "+tb+" (pib_id, species, kind, at) VALUES ($1, 1, 'caught', NULL)", w.b.PibID); err != nil {
			t.Fatal(err)
		}
	}

	g := newGameLog(rdb)
	t0 := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	// a won invasions on 3 days before go-live (the genesis copy has them): active, for the handicap.
	for d := 1; d <= 3; d++ {
		for _, tb := range []string{"turf_points", "genesis_turf_points"} {
			if _, err := db.Exec(ctx, `INSERT INTO `+tb+` (id, pib_id, run_id, side, zone, source, base, multiplier, points, at)
				OVERRIDING SYSTEM VALUE VALUES ($4, $1, $2, 'magma', 'route-101', 'invasion', 1, 1, 1, $3)`, w.a.PibID, w.a.ID, t0.AddDate(0, 0, -d), d); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := db.Exec(ctx, "SELECT setval(pg_get_serial_sequence('turf_points', 'id'), 3)"); err != nil {
		t.Fatal(err)
	}
	ev := func(kind string, data map[string]any) gen3.Event { return gen3.Event{Kind: kind, Data: data} }
	a := gen3.Snapshot{Name: "A", MapGroup: 0, MapNum: 9, TopLevel: 5, Party: []gen3.Mon{{Dex: 252, Level: 5}},
		Seen: dexSet(252), Owned: dexSet(252), Held: dexSet(252), DexSeen: 1, DexOwned: 1}
	b := gen3.Snapshot{Name: "B", MapGroup: 0, MapNum: 10, TopLevel: 7, Party: []gen3.Mon{{Dex: 258, Level: 7}},
		Seen: dexSet(1, 258), Owned: dexSet(1, 258), Held: dexSet(258), DexSeen: 2, DexOwned: 2}
	report := func(at time.Time, r runs.Run, s gen3.Snapshot, es ...gen3.Event) {
		t.Helper()
		if err := g.report(ctx, at, r, s, es, true); err != nil {
			t.Fatal(err)
		}
	}
	// Live: the readers take every event, each time some came.
	lr := w.readers()
	step := func() {
		t.Helper()
		for _, r := range lr {
			for {
				n, err := r.Step(ctx, db, rdb)
				if err != nil {
					t.Fatal(err)
				}
				if n == 0 {
					break
				}
			}
		}
	}
	report(t0, w.a, a, ev("seen", map[string]any{"dex": 252}))
	report(t0.Add(5*time.Second), w.b, b, ev("seen", map[string]any{"dex": 258}))
	// ev:link: b wins an invasion on a's ground, paid with b's run and mode as they were then.
	if _, err := events.Append(ctx, rdb, evLink, events.Event{At: t0.Add(5 * time.Second), Kind: "invasion_won", Pib: w.b.PibID, Run: w.b.ID,
		Data: events.Data(map[string]any{"who": score.Who{Run: w.b}, "game": "ruby", "group": 0, "num": 9, "mode": "pvp"})}); err != nil {
		t.Fatal(err)
	}
	// A torn read (80 berries and 2 trainers at once): no reader ever sees it. Then a paused game's
	// heartbeat (nothing changed): not appended either.
	var torn []gen3.Event
	for i := range 80 {
		torn = append(torn, ev("berry", map[string]any{"tree": i}))
	}
	report(t0.Add(6*time.Second), w.b, b, append(torn, ev("trainer", map[string]any{"trainer": 90}), ev("trainer", map[string]any{"trainer": 91}))...)
	report(t0.Add(36*time.Second), w.b, b)
	if n, err := rdb.XLen(ctx, evGame).Result(); err != nil || n != 2 {
		t.Fatalf("ev:game holds %d events after a torn read and a heartbeat, want 2 (%v)", n, err)
	}
	for i := 1; i <= 7; i++ { // a plays: presence, a trainer, a badge
		a.PlaySeconds = uint8(i)
		var es []gen3.Event
		switch i {
		case 2:
			es = append(es, ev("trainer", map[string]any{"trainer": 3}))
		case 4:
			a.Badges = 1
			es = append(es, ev("badge", map[string]any{"badge": 1}))
		}
		report(t0.Add(time.Duration(i)*50*time.Second), w.a, a, es...)
		if i == 3 { // the brain restarts mid-run: fresh readers, a's accrued presence kept (turf_presence)
			step()
			lr = w.readers()
		}
	}
	// b catches Zigzagoon first (a server first), then a does.
	b.Seen, b.Owned, b.Held, b.DexOwned = dexSet(1, 258, 263), dexSet(1, 258, 263), dexSet(258, 263), 3
	report(t0.Add(7*time.Minute), w.b, b, ev("seen", map[string]any{"dex": 263}), ev("catch", map[string]any{"dex": 263}), ev("catch_any", map[string]any{"n": 1}))
	a.Seen, a.Owned, a.Held, a.DexOwned = dexSet(252, 263), dexSet(252, 263), dexSet(252, 263), 2
	report(t0.Add(8*time.Minute), w.a, a, ev("seen", map[string]any{"dex": 263}), ev("catch", map[string]any{"dex": 263}), ev("catch_any", map[string]any{"n": 1}))
	if err := g.reset(ctx, t0.Add(9*time.Minute), w.a.PibID, w.a.ID); err != nil { // a power-cycles
		t.Fatal(err)
	}
	a.Party = nil
	report(t0.Add(10*time.Minute), w.a, a)
	// A veterans Pokédex written into a's game: 15 species at once, taken whole (not a torn read).
	if err := g.imported(ctx, t0.Add(11*time.Minute), w.a.PibID, w.a.ID); err != nil {
		t.Fatal(err)
	}
	jump := []uint16{252, 263}
	for n := uint16(1); n <= 15; n++ {
		jump = append(jump, n)
	}
	a.Seen = dexSet(jump...)
	var seen []gen3.Event // as the game reader diffs it: torn-looking, kept for the import before it
	for n := uint16(1); n <= 15; n++ {
		seen = append(seen, ev("seen", map[string]any{"dex": n}))
	}
	report(t0.Add(12*time.Minute), w.a, a, seen...)
	// b enters the Hall of Fame with a 21 streak: two veterans' milestones.
	b.GameClear, b.Tower = true, [2]uint16{21, 0}
	report(t0.Add(13*time.Minute), w.b, b)

	step()

	// ev:world: the clock's tick at 00:00 UTC (21:00 Buenos Aires), then, once turf applied it, the
	// handicap and the tick's achievement check, and the spy targets. A restarted clock appends none
	// of them again.
	tick1 := turf.NextTick(t0)
	// Seasons on, Season 1 opening at tick1: the clock picks its ×10 zones into the tick event.
	tz, _ := time.LoadLocation(turf.Zone())
	if err := turf.SetSeasons(true, tick1.In(tz).Format(time.DateOnly), 7, 5, false); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = turf.SetSeasons(false, "2026-12-14", 7, 5, false) }()
	clockTurf := turf.New(db, rs, ps)
	clockTurf.Scores = func(context.Context) (map[int64]int, error) { // a is far stronger: a handicap
		return map[int64]int{w.a.PibID: 800, w.b.PibID: 100}, nil
	}
	clock := func(now time.Time) *world {
		c := newWorld(db, rdb, clockTurf)
		c.now = func() time.Time { return now }
		clockTurf.Now = c.now // the strength's active window too, or it moves with the real date
		c.spy = func(context.Context, time.Time) (map[runs.Side]int64, error) {
			return map[runs.Side]int64{runs.Magma: w.b.PibID, runs.Aqua: w.a.PibID}, nil
		}
		return c
	}
	world1 := clock(tick1.Add(time.Second))
	if err := world1.step(ctx); err != nil { // the tick
		t.Fatal(err)
	}
	// A report stamped before the tick but appended after it (it waited in the recorder's queue): the
	// tick decides by stream order, so the next tick counts it, live and on replay alike. (Within one
	// millisecond the two streams' ids tie and ev:game goes first: the wait makes it later.)
	time.Sleep(2 * time.Millisecond)
	report(tick1.Add(-time.Second), w.a, a, ev("trainer", map[string]any{"trainer": 4}))
	step()
	for range 2 { // the ticked and spy events; then nothing: done
		if err := world1.step(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if err := clock(tick1.Add(time.Minute)).step(ctx); err != nil { // a brain restarted after the tick
		t.Fatal(err)
	}
	if kinds := worldKinds(t, rdb); strings.Join(kinds, " ") != "tick ticked spy" {
		t.Fatalf("ev:world %v, want one tick, ticked and spy", kinds)
	}
	if es, err := events.Range(ctx, rdb, evWorld, "0-0", 1); err != nil || !strings.Contains(string(es[0].Data), `"jackpots":[`) {
		t.Fatalf("Season 1's opening tick carries no ×10 zones: %v %v", es, err)
	}
	var jackpots int
	if err := db.QueryRow(ctx, "SELECT cardinality(jackpots) FROM ticks WHERE at = $1", tick1).Scan(&jackpots); err != nil || jackpots != 2 {
		t.Fatalf("Season 1's ×10 zones on its tick: %d %v", jackpots, err)
	}
	step()
	// After the tick: b plays, paid with the handicap the clock put in ticked.
	b.TopLevel = 9
	report(tick1.Add(time.Hour), w.b, b, ev("trainer", map[string]any{"trainer": 5}))
	step()
	tick2 := turf.NextTick(tick1)
	world2 := clock(tick2.Add(time.Second))
	for range 3 {
		if err := world2.step(ctx); err != nil {
			t.Fatal(err)
		}
		step()
	}
	if kinds := worldKinds(t, rdb); strings.Join(kinds, " ") != "tick ticked spy tick ticked spy" {
		t.Fatalf("ev:world %v after the second tick", kinds)
	}
	var early, late int
	if err := db.QueryRow(ctx, `SELECT count(*) FILTER (WHERE tick = $1), count(*) FILTER (WHERE tick = $2 AND at < $1)
		FROM turf_points`, tick1, tick2).Scan(&early, &late); err != nil || early == 0 || late != 1 {
		t.Fatalf("rows counted by the first tick %d, the late report's by the second %d (want 1) %v", early, late, err)
	}
	var hm, ha float64
	if err := db.QueryRow(ctx, "SELECT magma, aqua FROM turf_handicaps ORDER BY at LIMIT 1").Scan(&hm, &ha); err != nil || hm >= 1 || ha <= 1 {
		t.Fatalf("handicap magma %v aqua %v %v: want Magma (a) handicapped", hm, ha, err)
	}
	var spies int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM spy_targets").Scan(&spies); err != nil || spies != 4 {
		t.Fatalf("spy targets %d %v", spies, err)
	}
	live := w.dump(t)
	for tb, rows := range live {
		if rows == "[]" && tb != "records" {
			t.Errorf("%s is empty after the live readers", tb)
		}
	}
	var first int64
	if err := db.QueryRow(ctx, "SELECT pib_id FROM trainer_points WHERE source = 'first_catch'").Scan(&first); err != nil || first != w.b.PibID {
		t.Fatalf("server first catch by %d (want b, %d): %v", first, w.b.PibID, err)
	}
	var imported, milestones int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM dex_owners WHERE pib_id = $1 AND kind = 'seen'", w.a.PibID).Scan(&imported); err != nil || imported != 17 {
		t.Fatalf("a's Pokédex after the import: %d seen %v", imported, err)
	}
	if err := db.QueryRow(ctx, "SELECT count(*) FROM vet_milestones WHERE run_id = $1 AND at = $2", w.b.ID, t0.Add(13*time.Minute)).Scan(&milestones); err != nil || milestones != 2 {
		t.Fatalf("b's milestones %d %v", milestones, err)
	}
	var won int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM turf_points WHERE source = 'invasion' AND pib_id = $1", w.b.PibID).Scan(&won); err != nil || won != 1 {
		t.Fatalf("b's invasion rows %d %v", won, err)
	}
	var presence int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM turf_points WHERE source = 'presence'").Scan(&presence); err != nil || presence == 0 {
		t.Fatalf("presence rows %d %v", presence, err)
	}

	// Wiped and replayed: the same tables, ticks in the middle of reports included.
	for _, r := range w.readers() {
		if err := r.Replay(ctx, db, rdb, true); err != nil {
			t.Fatal(err)
		}
	}
	replayed := w.dump(t)
	for _, tb := range w.tables {
		if live[tb] != replayed[tb] {
			t.Errorf("%s differs after a replay:\nlive     %s\nreplayed %s", tb, live[tb], replayed[tb])
		}
	}
	// And the live readers have nothing left to do.
	for _, r := range w.readers() {
		if n, err := r.Step(ctx, db, rdb); err != nil || n != 0 {
			t.Fatalf("%s after the replay: %d %v", r.Name, n, err)
		}
	}

	// Archived (every event: their ids are today's) and trimmed from Redis: a replay from the files
	// is the same again, and the live readers still have nothing to do.
	dir := t.TempDir()
	for _, topic := range []string{evGame, evWorld, evLink} {
		if _, err := events.Archive(ctx, db, rdb, dir, topic, time.Now().Add(48*time.Hour)); err != nil {
			t.Fatal(err)
		}
		if n := rdb.XLen(ctx, topic).Val(); n != 0 {
			t.Fatalf("%s keeps %d events in Redis after the archive", topic, n)
		}
	}
	for _, r := range w.readers() {
		r.Archive = dir
		if err := r.Replay(ctx, db, rdb, true); err != nil {
			t.Fatal(err)
		}
		if n, err := r.Step(ctx, db, rdb); err != nil || n != 0 {
			t.Fatalf("%s after the archive: %d %v", r.Name, n, err)
		}
	}
	archived := w.dump(t)
	for _, tb := range w.tables {
		if live[tb] != archived[tb] {
			t.Errorf("%s differs after a replay from the archive:\nlive     %s\nreplayed %s", tb, live[tb], archived[tb])
		}
	}
}

// worldKinds is ev:world's events' kinds, oldest first.
func worldKinds(t *testing.T, rdb *redis.Client) (out []string) {
	t.Helper()
	es, err := events.Range(context.Background(), rdb, evWorld, "0-0", 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range es {
		out = append(out, e.Kind)
	}
	return out
}
