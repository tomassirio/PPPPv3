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
	got, d, err := ss.decode(ctx, es[2])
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

// gameWorld is two Pibs with a run each and the four ev:game projections.
type gameWorld struct {
	db     *pgxpool.Pool
	rdb    *redis.Client
	rs     *runs.Service
	ps     *pibs.Service
	cs     *carts.Service
	a, b   runs.Run
	tables []string
}

func (w gameWorld) readers() []events.Reader {
	f := feed.New(w.db)
	tu := turf.New(w.db, w.rs, w.ps)
	sc := score.New(w.db, w.rs, w.ps)
	sc.DayStart, sc.WeekStart = turf.LastTick, turf.WeekStart
	dx := dex.New(w.db, w.rs, w.ps, w.cs)
	return projections(w.rdb, f, tu, sc, dx, veterans.New(w.db), w.rs.ByID, effects{})
}

// dump is every projection table as text, rows in a fixed order.
func (w gameWorld) dump(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, tb := range w.tables {
		row := "to_jsonb(x)"
		if tb == "turf_points" { // its reset keeps invasion rows, so ids go on from the sequence
			row = "to_jsonb(x) - 'id'"
		}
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
	for _, g := range []string{"ruby", "emerald"} {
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
		"scores", "trainer_points", "achievements", "achievement_checks", "records", "dex_owners", "vet_progress", "vet_milestones"}}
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
	w.a, w.b = start("a@x.io", runs.Magma, carts.GameRuby), start("b@x.io", runs.Aqua, carts.GameEmerald)
	// Before go-live: b had a Pokédex row (and so does the genesis copy the migration made).
	for _, tb := range []string{"dex_owners", "genesis_dex_owners"} {
		if _, err := db.Exec(ctx, "INSERT INTO "+tb+" (pib_id, species, kind, at) VALUES ($1, 1, 'caught', NULL)", w.b.PibID); err != nil {
			t.Fatal(err)
		}
	}

	g := newGameLog(rdb)
	t0 := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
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
	report(t0, w.a, a, ev("seen", map[string]any{"dex": 252}))
	report(t0.Add(5*time.Second), w.b, b, ev("seen", map[string]any{"dex": 258}))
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
	report(t0.Add(12*time.Minute), w.a, a)
	// b enters the Hall of Fame with a 21 streak: two veterans' milestones.
	b.GameClear, b.Tower = true, [2]uint16{21, 0}
	report(t0.Add(13*time.Minute), w.b, b)

	// Live: the readers take every event.
	for _, r := range w.readers() {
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
	var presence int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM turf_points WHERE source = 'presence'").Scan(&presence); err != nil || presence == 0 {
		t.Fatalf("presence rows %d %v", presence, err)
	}

	// Wiped and replayed: the same tables.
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
}
