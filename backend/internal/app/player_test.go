package app

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/mentor"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
	"github.com/tomassirio/PPPPv3/backend/internal/veterans"
)

// caughtUp waits until every reader has applied the last event of each of its topics.
func caughtUp(t *testing.T, db *pgxpool.Pool, rdb *redis.Client, rs []events.Reader) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for _, r := range rs {
		for _, topic := range r.Topics {
			last, err := events.Before(ctx, rdb, topic, "", 1)
			if err != nil {
				t.Fatal(err)
			}
			if len(last) == 0 {
				continue
			}
			if err := events.Wait(ctx, db, r.Name, topic, last[0].ID); err != nil {
				t.Fatalf("%s on %s: %v", r.Name, topic, err)
			}
		}
	}
}

// TestPlayerReplayIsDeterministic: a scripted player journey through the services as the brain wires
// them (each write appended to ev:player, ev:game or ev:delivery, then applied by the live readers):
// access asked and approved, a handle, a mode, a run, reports, a claim and its gifts delivered, a
// mentor's pick, gift and drop, a veterans withdrawal and Pokédex delivered, a game clear, a Never
// Taxi game over and the next run. Wiped and replayed, every table comes back the same, rows from
// before go-live (genesis) included.
func TestPlayerReplayIsDeterministic(t *testing.T) {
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
	// Before go-live: Gus, an Experienced Pib with a Magma run, in the tables and their genesis copies.
	var gus, gusRun int64
	if err := db.QueryRow(ctx, "INSERT INTO pibs (email, name, mode) VALUES ('gus@x.io', 'Gus', 'experienced') RETURNING id").Scan(&gus); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `INSERT INTO runs (pib_id, cartridge_id, game, side, tone)
		SELECT $1, id, 'ruby', 'magma', 0 FROM cartridges WHERE game = 'ruby' RETURNING id`, gus).Scan(&gusRun); err != nil {
		t.Fatal(err)
	}
	for _, tb := range []string{"pibs", "runs"} {
		if _, err := db.Exec(ctx, "INSERT INTO genesis_"+tb+" SELECT * FROM "+tb); err != nil {
			t.Fatal(err)
		}
	}

	ps := pibs.New(db)
	rs := runs.New(db, cs, ps)
	rs.Strength = func(context.Context) (map[runs.Side]float64, error) {
		return map[runs.Side]float64{runs.Magma: 1, runs.Aqua: 1}, nil
	}
	t0 := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	tick := turf.LastTick(t0)
	re := report.New(db, rs, ps)
	re.Tick, re.NextTick = func(context.Context) (time.Time, error) { return tick, nil }, turf.NextTick
	me := mentor.New(db, rs, ps, time.UTC)
	var bells int
	me.Alert = func(context.Context, int64, string, string) error { bells++; return nil }
	vs := veterans.New(db)
	wire(db, rdb, ps, rs, re, me, vs)
	w := gameWorld{db: db, rdb: rdb, rs: rs, ps: ps, cs: cs, tables: []string{"pibs", "access_requests", "runs", "daily_claims",
		"pack_picks", "gifts", "mentors", "mentor_gifts", "vet_withdrawals", "vet_dex_imports", "vet_progress", "vet_milestones", "progress"}}
	readers := func() []events.Reader { return append(w.readers(), playerReaders()...) }
	live, stop := context.WithCancel(ctx)
	defer stop()
	lr := readers()
	for _, r := range lr {
		go r.Run(live, db, rdb)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	// Rae asks for access and is let in; Dee is not; an admin joins.
	must(ps.RequestAccess(ctx, "rae@x.io", "Rae", ""))
	must(ps.RequestAccess(ctx, "dee@x.io", "Dee", ""))
	must(ps.RequestAccess(ctx, "rae@x.io", "Rae", "")) // again: nothing
	rae, err := ps.Approve(ctx, "rae@x.io")
	must(err)
	must(ps.Deny(ctx, "dee@x.io"))
	must(ps.SeedAdmins(ctx, []string{"boss@x.io"}))
	if _, err := ps.SetHandle(ctx, rae.ID, "Roo"); err != nil {
		t.Fatal(err)
	}
	if _, err := ps.SetHandle(ctx, gus, "Roo"); err != pibs.ErrHandleTaken {
		t.Fatalf("a taken handle: %v", err)
	}
	_, err = ps.SetMode(ctx, rae.ID, "rookie")
	must(err)
	_, err = ps.SetSprite(ctx, rae.ID, "steven")
	must(err)
	raeRun, err := rs.Start(ctx, rae.ID, runs.Magma, carts.GameRuby)
	must(err)
	if _, err := rs.Start(ctx, rae.ID, runs.Magma, carts.GameRuby); err != runs.ErrHasRun {
		t.Fatalf("a second start: %v", err)
	}
	// Nia plays Never Taxi on Aqua.
	nia, err := ps.Ensure(ctx, "nia@x.io", "Nia")
	must(err)
	_, err = ps.SetMode(ctx, nia.ID, "nuzlocke")
	must(err)
	niaRun, err := rs.Start(ctx, nia.ID, runs.Aqua, carts.GameEmerald)
	must(err)
	if raeRun.Tone != 1 || niaRun.Tone != 0 { // Gus has Magma's 0
		t.Fatalf("tones rae %d nia %d", raeRun.Tone, niaRun.Tone)
	}

	// Reports.
	g := newGameLog(rdb)
	rae1 := gen3.Snapshot{Name: "RAE", Badges: 1, Party: []gen3.Mon{{Dex: 252, Level: 7}}, Owned: dexSet(252), Seen: dexSet(252)}
	must(g.report(ctx, t0, raeRun, rae1, nil, true))
	must(g.report(ctx, t0.Add(time.Second), niaRun, gen3.Snapshot{Name: "NIA", Party: []gen3.Mon{{Dex: 258, Level: 5}}}, nil, true))

	// Gus mentors Rae and sends a gift; Rae claims the day's reward; the gifts land.
	must(me.Pick(ctx, gus, rae.ID))
	_, err = me.Send(ctx, gus, "rare-candy")
	must(err)
	_, err = re.Claim(ctx, rae.ID, nil)
	must(err)
	if _, err := re.Claim(ctx, rae.ID, nil); err != report.ErrClaimed {
		t.Fatalf("claimed twice: %v", err)
	}
	var landed []report.Gift
	gifts(rs.ByID, re, me, func(_ int64, gf report.Gift) error { landed = append(landed, gf); return nil }, func(int64, any) {})(raeRun.ID)
	if len(landed) < 2 || bells != 2 {
		t.Fatalf("landed %v, bells %d", landed, bells)
	}
	must(me.Drop(ctx, rae.ID, gus))

	// Rae, a v2 veteran, enters the Hall of Fame: her Pokémon and Pokédex come over.
	must(vs.Import(ctx, veterans.Collection{Source: "v2", Email: "rae@x.io", Game: "gold", Trainer: "RAE", Seen: []byte{1}, Caught: []byte{1},
		Mons: []veterans.Mon{{Box: 0, Slot: 0, Foreign: gen3.Foreign{Dex: 1, Name: "BULBASAUR", Level: 9}}}}))
	rae1.GameClear = true
	must(g.report(ctx, t0.Add(time.Minute), raeRun, rae1, nil, true))
	cleared, err := rs.Clear(ctx, raeRun.ID, "rookie") // the hook, on the game clear: ev:game
	must(err)
	if !cleared {
		t.Fatal("not cleared")
	}
	caughtUp(t, db, rdb, lr)
	var mon int64
	must(db.QueryRow(ctx, "SELECT id FROM vet_mons").Scan(&mon))
	must(vs.Withdraw(ctx, raeRun.ID, "rae@x.io", mon))
	var wrote, dexes int
	vetDeliverOnce(vets{run: rs.ByID, pib: ps.ByID, svc: vs, trust: func(int64, int64) {},
		mon: func(int64, gen3.Foreign) error { wrote++; return nil }, dex: func(int64, []byte, []byte) error { dexes++; return nil },
		toast: func(int64, string) {}, send: func(int64, any) {}})(rae.ID, raeRun.ID)
	if wrote != 1 || dexes != 1 {
		t.Fatalf("veterans wrote %d Pokémon, %d Pokédexes", wrote, dexes)
	}
	if p, _ := ps.ByID(ctx, rae.ID); p.Mode != "experienced" || p.Handle != "Roo" || p.Sprite != "steven" {
		t.Fatalf("rae after the clear: %+v", p)
	}

	// Nia's game over (the hook: ev:game), then her next run.
	must(rs.End(ctx, niaRun.ID, "nuzlocke"))
	caughtUp(t, db, rdb, lr)
	if p, _ := ps.ByID(ctx, nia.ID); p.Mode != "" {
		t.Fatalf("nia's mode after the game over: %q", p.Mode)
	}
	again, err := rs.Again(ctx, nia.ID)
	must(err)
	if again.Tone != 0 || again.Side != runs.Aqua {
		t.Fatalf("nia's next run %+v", again)
	}
	caughtUp(t, db, rdb, lr)
	stop()

	before := w.dump(t)
	for tb, rows := range before {
		if rows == "[]" && tb != "pack_picks" {
			t.Errorf("%s is empty after the live readers", tb)
		}
	}
	// Wiped (each reader's reset, committed) and replayed by fresh readers, as `pppp3 replay all` runs them.
	all := readers()
	sortReaders(all)
	for _, r := range all {
		must(pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { return r.Reset(ctx, tx) }))
	}
	wiped := w.dump(t)
	for _, tb := range []string{"pibs", "access_requests", "runs", "daily_claims", "gifts", "mentors", "mentor_gifts", "vet_withdrawals", "vet_dex_imports"} {
		if wiped[tb] == before[tb] {
			t.Errorf("%s: the wipe changed nothing", tb)
		}
	}
	for _, r := range all {
		if err := r.Replay(ctx, db, rdb, true); err != nil {
			t.Fatal(err)
		}
	}
	after := w.dump(t)
	for _, tb := range w.tables {
		if before[tb] != after[tb] {
			t.Errorf("%s differs after a replay:\nlive     %s\nreplayed %s", tb, before[tb], after[tb])
		}
	}
	for _, r := range readers() {
		if n, err := r.Step(ctx, db, rdb); err != nil || n != 0 {
			t.Fatalf("%s after the replay: %d %v", r.Name, n, err)
		}
	}
}

// A brain restarted between a Pokédex import and its report: the write's ev:delivery outcome lets
// the next torn-looking report of that run through, once; the live trust is not taken twice.
func TestTrustFromDelivery(t *testing.T) {
	ctx := context.Background()
	rdb := testkit.Redis(t)
	t0 := time.Now()
	r := runs.Run{ID: 5, PibID: 2}
	var torn []gen3.Event
	for n := 1; n <= 15; n++ {
		torn = append(torn, gen3.Event{Kind: "seen", Data: map[string]any{"dex": n}})
	}
	reports := func() int64 { n, _ := rdb.XLen(ctx, evGame).Result(); return n }
	delivered := func() {
		if _, err := events.Append(ctx, rdb, evDelivery, events.Event{At: t0, Kind: "delivered", Run: r.ID, Data: events.Data(map[string]any{"what": "vet_dex", "id": 1})}); err != nil {
			t.Fatal(err)
		}
	}
	g := newGameLog(rdb) // the brain before the restart wrote the Pokédex; this one never saw its import
	delivered()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(g.report(ctx, t0.Add(time.Second), r, gen3.Snapshot{Name: "A"}, torn, true))
	must(g.report(ctx, t0.Add(2*time.Second), r, gen3.Snapshot{Name: "B"}, torn, true))
	if n := reports(); n != 1 {
		t.Fatalf("after a restart: %d reports, want 1", n)
	}
	g = newGameLog(rdb) // live: the import's trust takes the report, the outcome after it takes none
	must(g.imported(ctx, t0, r.PibID, r.ID))
	must(g.report(ctx, t0.Add(3*time.Second), r, gen3.Snapshot{Name: "C"}, torn, true))
	delivered()
	must(g.report(ctx, t0.Add(4*time.Second), r, gen3.Snapshot{Name: "D"}, torn, true))
	if n := reports(); n != 3 { // 1 + dex_import + C
		t.Fatalf("live: %d events on ev:game, want 3", n)
	}
}
