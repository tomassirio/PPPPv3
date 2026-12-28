package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/auth"
	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/mentor"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
	"github.com/tomassirio/PPPPv3/backend/internal/veterans"
)

// An admin starts a Pib over: only admins may, on themselves too; the Pib's progress goes and nobody
// else's, turf stays, a late report of the old run changes nothing, they pick another game and side,
// and a wiped and replayed world is the same.
func TestStartOver(t *testing.T) {
	ctx := context.Background()
	db, rdb := testkit.Postgres(t), testkit.Redis(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	cs, err := carts.New(db, t.TempDir())
	must(err)
	for _, g := range []string{"sapphire", "emerald"} {
		_, err := db.Exec(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ($1, '1.0', $1)", g)
		must(err)
	}
	ps := pibs.New(db)
	rs := runs.New(db, cs, ps)
	rs.Strength = func(context.Context) (map[runs.Side]float64, error) {
		return map[runs.Side]float64{runs.Magma: 1, runs.Aqua: 1}, nil
	}
	t0 := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	re := report.New(db, rs, ps)
	re.Tick, re.NextTick = func(context.Context) (time.Time, error) { return turf.LastTick(t0), nil }, turf.NextTick
	me := mentor.New(db, rs, ps, time.UTC)
	me.Alert = func(context.Context, int64, string, string) error { return nil }
	pibUUIDs(db)
	t.Cleanup(func() { events.PibUUID, events.PibOf = nil, nil })
	wire(db, rdb, ps, rs, re, me, veterans.New(db))
	w := gameWorld{db: db, rdb: rdb, rs: rs, ps: ps, cs: cs, tables: projectionTables()}
	readers := func() []events.Reader { return append(append(w.readers(), playerReaders()...), socialReaders()...) }
	live, stop := context.WithCancel(ctx)
	defer stop()
	lr := readers()
	for _, r := range lr {
		must(r.Ensure(ctx, db, rdb))
		go r.Run(live, db, rdb)
	}

	must(ps.SeedAdmins(ctx, []string{"boss@x.io"}))
	boss, err := ps.ByEmail(ctx, "boss@x.io")
	must(err)
	rae, err := ps.Ensure(ctx, "rae@x.io", "Rae")
	must(err)
	sc := score.New(db, rs, ps)
	g := newGameLog(rdb)
	g.who = func(ctx context.Context, r runs.Run) (score.Who, error) { return sc.WhoOf(ctx, r, false) }
	play := func(p pibs.Pib, mode string, dex uint16, at time.Time) runs.Run {
		t.Helper()
		_, err := ps.SetMode(ctx, p.ID, mode)
		must(err)
		r, err := rs.Start(ctx, p.ID, runs.Magma, carts.GameSapphire)
		must(err)
		snap := gen3.Snapshot{Name: "X", MapNum: 9, TopLevel: 5, Party: []gen3.Mon{{Dex: dex, Level: 5}}}
		must(g.report(ctx, at, r, snap, nil, true))
		snap.Badges, snap.Owned, snap.Seen = 1, dexSet(dex), dexSet(dex)
		must(g.report(ctx, at.Add(time.Second), r, snap, []gen3.Event{{Kind: "badge", Data: map[string]any{"badge": 1}},
			{Kind: "catch", Data: map[string]any{"dex": int(dex)}}, {Kind: "catch_any", Data: map[string]any{"n": 1}}}, true))
		_, err = ps.Toured(ctx, p.ID)
		must(err)
		_, err = re.Claim(ctx, p.ID, nil)
		must(err)
		_, err = re.Konami(ctx, p.ID)
		must(err)
		return r
	}
	raeRun := play(rae, "rookie", 252, t0)
	play(boss, "experienced", 258, t0.Add(time.Minute))
	must(me.Pick(ctx, boss.ID, rae.ID))
	_, err = me.Send(ctx, boss.ID, "rare-candy")
	must(err)
	caughtUp(t, db, rdb, lr)

	wiped := []string{"scores", "trainer_points", "tier_ups", "dex_owners", "daily_claims", "konami", "gifts"}
	count := func(table string, pib int64) (n int) {
		t.Helper()
		must(db.QueryRow(ctx, "SELECT count(*) FROM "+table+" WHERE pib_id = $1", pib).Scan(&n))
		return n
	}
	bossHad := map[string]int{}
	for _, tb := range append(wiped, "turf_points") {
		if bossHad[tb] = count(tb, boss.ID); bossHad[tb] == 0 || count(tb, rae.ID) == 0 {
			t.Fatalf("%s is empty before the start over", tb)
		}
	}
	turfHad := count("turf_points", rae.ID)

	// The route, behind its guard.
	a := auth.New(auth.NewSessions(rdb, time.Hour), ps, false)
	var told []int64
	var ended []int64
	h := a.Middleware(routes(handlers{auth: a, startOver: startOver{runs: rs, log: g, forget: func(int64) {},
		wait: func(ctx context.Context, reader, id string) error { return events.Wait(ctx, db, reader, evGame, id) },
		send: func(pib int64, _ any) { told = append(told, pib) },
		end:  func(pib int64) error { ended = append(ended, pib); return nil }}.ServeHTTP}))
	post := func(as, on int64) int {
		t.Helper()
		in := httptest.NewRecorder()
		must(a.SignIn(in, httptest.NewRequest("GET", "/", nil), as))
		r := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/admin/pibs/%d/start-over", on), nil)
		r.AddCookie(in.Result().Cookies()[0])
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec.Code
	}
	if c := post(rae.ID, rae.ID); c != http.StatusForbidden {
		t.Fatalf("a Pib starts themselves over: %d", c)
	}
	if c := post(boss.ID, rae.ID); c != http.StatusNoContent {
		t.Fatalf("start over: %d", c)
	}
	if c := post(boss.ID, rae.ID); c != http.StatusNotFound {
		t.Fatalf("start over without a run: %d", c)
	}
	if len(told) != 1 || len(ended) != 1 || told[0] != rae.ID || ended[0] != rae.ID {
		t.Fatalf("told %v, ended %v", told, ended)
	}
	must(g.report(ctx, t0.Add(time.Hour), raeRun, gen3.Snapshot{Name: "X", Badges: 3, Owned: dexSet(1, 2, 3)}, nil, true)) // late
	caughtUp(t, db, rdb, lr)
	for _, tb := range wiped {
		if n := count(tb, rae.ID); n != 0 {
			t.Errorf("%s: %d rows left", tb, n)
		}
		if n := count(tb, boss.ID); n != bossHad[tb] {
			t.Errorf("%s: another Pib's %d rows are %d", tb, bossHad[tb], n)
		}
	}
	if n := count("turf_points", rae.ID); n != turfHad {
		t.Errorf("turf: %d rows, had %d", n, turfHad)
	}
	var waiting int
	must(db.QueryRow(ctx, "SELECT count(*) FROM mentor_gifts WHERE pupil_id = $1", rae.ID).Scan(&waiting))
	if ms, err := me.Mentors(ctx, rae.ID); err != nil || len(ms) != 0 || waiting != 0 {
		t.Errorf("mentors %v %v, gifts waiting %d", ms, err, waiting)
	}
	p, err := ps.ByID(ctx, rae.ID)
	must(err)
	if p.Mode != "" || p.Handle != rae.Handle || p.Toured { // not toured: the hosts welcome them again
		t.Errorf("rae after: %+v", p)
	}
	if _, err := rs.Ended(ctx, rae.ID); !errors.Is(err, runs.ErrNoRun) {
		t.Errorf("a Game over screen waits: %v", err)
	}

	// They pick again: another game and side, and may still change it until a mode is picked.
	_, err = rs.Start(ctx, rae.ID, runs.Magma, carts.GameEmerald)
	must(err)
	next, err := rs.Start(ctx, rae.ID, runs.Aqua, carts.GameEmerald)
	must(err)
	if rep, err := re.Report(ctx, rae.ID, nil); err != nil || rep.Reward.Claimed {
		t.Errorf("the next run's daily report: claimed %v, %v", rep.Reward.Claimed, err)
	}
	if next.ID == raeRun.ID || next.Side != runs.Aqua || next.TierSeen != "" {
		t.Fatalf("the next run %+v", next)
	}
	if c := post(boss.ID, boss.ID); c != http.StatusNoContent {
		t.Fatalf("an admin starts themselves over: %d", c)
	}
	if p, err := ps.ByID(ctx, boss.ID); err != nil || p.Role != pibs.RoleAdmin {
		t.Fatalf("boss after: %+v %v", p, err)
	}
	caughtUp(t, db, rdb, lr)
	stop()

	_, err = db.Exec(ctx, "UPDATE pibs SET last_seen_at = NULL") // the requests above set it: no event does
	must(err)
	before := w.dump(t)
	all := readers()
	sortReaders(all)
	_, err = db.Exec(ctx, "TRUNCATE "+strings.Join(projectionTables(), ", ")+" CASCADE")
	must(err)
	for _, r := range all {
		must(r.Replay(ctx, db, rdb, true))
	}
	after := w.dump(t)
	for _, tb := range w.tables {
		if before[tb] != after[tb] {
			t.Errorf("%s differs after a replay:\nlive     %s\nreplayed %s", tb, before[tb], after[tb])
		}
	}
}
