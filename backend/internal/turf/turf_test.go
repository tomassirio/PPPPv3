package turf_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
)

var bsas, _ = time.LoadLocation("America/Argentina/Buenos_Aires")

func ams(y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, bsas)
}

func setup(t *testing.T) (*turf.Service, *pgxpool.Pool) {
	db := testkit.Postgres(t)
	c, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := pibs.New(db)
	return turf.New(db, runs.New(db, c, p), p), db
}

// player makes a Pib with an active Emerald run on side.
func player(t *testing.T, db *pgxpool.Pool, name string, side runs.Side) (pib, run int64) {
	ctx := context.Background()
	if err := db.QueryRow(ctx, "INSERT INTO pibs (email, name) VALUES ($1, $2) RETURNING id", name+"@x.io", name).Scan(&pib); err != nil {
		t.Fatal(err)
	}
	var cart int64
	if err := db.QueryRow(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ('emerald', '1.0', $1) RETURNING id", name).Scan(&cart); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, "INSERT INTO runs (pib_id, cartridge_id, game, side) VALUES ($1, $2, 'emerald', $3) RETURNING id",
		pib, cart, side).Scan(&run); err != nil {
		t.Fatal(err)
	}
	return pib, run
}

// add writes a ledger row directly.
func add(t *testing.T, db *pgxpool.Pool, pib, run int64, side runs.Side, zone string, pts float64, at time.Time) {
	if _, err := db.Exec(context.Background(), `INSERT INTO turf_points (pib_id, run_id, side, zone, source, base, multiplier, points, at)
		VALUES ($1, $2, $3, $4, 'test', $5, 1, $5, $6)`, pib, run, side, zone, pts, at); err != nil {
		t.Fatal(err)
	}
}

func at101(gen3.Game, int8, int8) (string, bool) { return "route-101", true }

func TestEarn(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	pib, run := player(t, db, "cami", runs.Magma)
	now := ams(2026, 12, 7, 12, 0)
	s.Now = func() time.Time { return now }
	s.ZoneOf = at101
	snap := gen3.Snapshot{TopLevel: 50}
	tr := func(id int) []gen3.Event {
		return []gen3.Event{{Kind: "trainer", Data: map[string]any{"trainer": 300 + id}}} // 300+: no team's (gen3.TeamTrainer)
	}
	trainer := tr(7)

	// A trainer on land pays Magma 2 × 1.15; a blackout pays Aqua 1, and is not Cami's toast.
	got, err := s.Earn(ctx, run, snap, append(trainer, gen3.Event{Kind: "blackout", Data: map[string]any{}}), false)
	if err != nil || len(got) != 1 || got[0].Points != 2.3 || got[0].Zone != "route-101" || got[0].ZoneName != "Route 101" || got[0].Pib != pib {
		t.Fatalf("earn = %+v %v", got, err)
	}
	var aqua float64
	if err := db.QueryRow(ctx, "SELECT points FROM turf_points WHERE side = 'aqua'").Scan(&aqua); err != nil || aqua != 1 {
		t.Fatalf("blackout = %v %v", aqua, err)
	}

	// A badge pays in its gym's town, wherever the player stands.
	got, err = s.Earn(ctx, run, snap, []gen3.Event{{Kind: "badge", Data: map[string]any{"badge": 1}}}, false)
	if err != nil || len(got) != 1 || got[0].Zone != gen3.BadgeTown(1) {
		t.Fatalf("badge = %+v %v", got, err)
	}

	// No daily cap: 13 base points used, 50 catches (five reports of 10) and a trainer all pay.
	for range 5 {
		if _, err := s.Earn(ctx, run, snap, []gen3.Event{{Kind: "catch_any", Data: map[string]any{"n": 10}}}, false); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := s.Earn(ctx, run, snap, tr(8), false); err != nil || len(got) != 1 {
		t.Fatalf("past 60 = %+v %v", got, err)
	}
	if used, err := s.Today(ctx, pib); err != nil || used != 65 {
		t.Fatalf("today = %v %v", used, err)
	}

	// 21:00 starts a new day.
	now = ams(2026, 12, 7, 21, 1)
	if got, err := s.Earn(ctx, run, snap, tr(9), false); err != nil || len(got) != 1 {
		t.Fatalf("next day = %+v %v", got, err)
	}

	// A map with no zone pays nothing but a badge.
	s.ZoneOf = func(gen3.Game, int8, int8) (string, bool) { return "", false }
	if got, err := s.Earn(ctx, run, snap, tr(10), false); err != nil || len(got) != 0 {
		t.Fatalf("no zone = %+v %v", got, err)
	}
}

func TestPresence(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	pib, run := player(t, db, "cami", runs.Magma)
	now := ams(2026, 12, 7, 12, 0)
	s.Now = func() time.Time { return now }
	s.ZoneOf = at101
	snap := gen3.Snapshot{TopLevel: 100} // 0.5 × 100 ÷ 25 = 2 base points per 5 active minutes
	report := func(active bool) []turf.Earning {
		got, err := s.Earn(ctx, run, snap, nil, active)
		if err != nil {
			t.Fatal(err)
		}
		now = now.Add(30 * time.Second)
		return got
	}

	// The first report starts the clock; ten more at 30 s complete 5 minutes.
	for i := range 10 {
		if got := report(true); len(got) != 0 {
			t.Fatalf("paid early, report %d: %+v", i, got)
		}
	}
	if got := report(true); len(got) != 1 || got[0].Points != 2.3 {
		t.Fatalf("presence = %+v", got)
	}

	// Idle reports add nothing.
	for range 20 {
		if got := report(false); len(got) != 0 {
			t.Fatalf("idle paid: %+v", got)
		}
	}

	// Presence stops at 30 base points a day in one zone: 15 payments of 2.
	for paid := 1; paid < 15; {
		paid += len(report(true))
	}
	for range 20 {
		if got := report(true); len(got) != 0 {
			t.Fatalf("past the presence cap: %+v", got)
		}
	}
	if used, err := s.Today(ctx, pib); err != nil || used != 30 {
		t.Fatalf("today = %v %v", used, err)
	}

	// Another zone has a cap of its own.
	s.ZoneOf = func(gen3.Game, int8, int8) (string, bool) { return "route-102", true }
	for paid := 0; paid < 1; {
		paid += len(report(true))
	}
	if used, err := s.Today(ctx, pib); err != nil || used != 32 {
		t.Fatalf("today in another zone = %v %v", used, err)
	}
}

func TestTrainerDedupe(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	_, run := player(t, db, "cami", runs.Magma)
	s.Now = func() time.Time { return ams(2026, 12, 7, 12, 0) }
	s.ZoneOf = at101
	ev := []gen3.Event{{Kind: "trainer", Data: map[string]any{"trainer": float64(7)}}}
	for i, want := range []int{1, 0} { // the same trainer fires again after a soft reset
		if got, err := s.Earn(ctx, run, gen3.Snapshot{}, ev, false); err != nil || len(got) != want {
			t.Fatalf("report %d = %+v %v", i, got, err)
		}
	}
	// twice in one report pays once
	two := append(ev, gen3.Event{Kind: "trainer", Data: map[string]any{"trainer": float64(8)}}, gen3.Event{Kind: "trainer", Data: map[string]any{"trainer": float64(8)}})
	if got, err := s.Earn(ctx, run, gen3.Snapshot{}, two, false); err != nil || len(got) != 1 {
		t.Fatalf("one report = %+v %v", got, err)
	}
}

func TestTornRead(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	_, run := player(t, db, "cami", runs.Magma)
	s.Now = func() time.Time { return ams(2026, 12, 7, 12, 0) }
	s.ZoneOf = at101
	var many []gen3.Event
	for i := range 11 {
		many = append(many, gen3.Event{Kind: "trainer", Data: map[string]any{"trainer": float64(i)}})
	}
	for _, evs := range [][]gen3.Event{many, {{Kind: "catch_any", Data: map[string]any{"n": float64(11)}}}} {
		if got, err := s.Earn(ctx, run, gen3.Snapshot{}, evs, false); err != nil || len(got) != 0 {
			t.Fatalf("torn = %+v %v", got, err)
		}
	}
	var n int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM turf_points").Scan(&n); err != nil || n != 0 {
		t.Fatalf("ledger = %d %v", n, err)
	}
	if got, err := s.Earn(ctx, run, gen3.Snapshot{}, many[:10], false); err != nil || len(got) != 10 {
		t.Fatalf("ten = %d %v", len(got), err)
	}
}

func TestStrength(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	pm, rm := player(t, db, "cami", runs.Magma)
	pa, ra := player(t, db, "tuvi", runs.Aqua)
	now := ams(2026, 12, 7, 12, 0)
	s.Now = func() time.Time { return now }
	s.ZoneOf = func(gen3.Game, int8, int8) (string, bool) { return "", false }
	for pib, score := range map[int64]int{pm: 100, pa: 50} {
		if _, err := db.Exec(ctx, "UPDATE pibs SET v2_trainer_score = $2 WHERE id = $1", pib, score); err != nil {
			t.Fatal(err)
		}
	}
	// Cami's Trainer Score 300 beats her v2 100; Tuvi has v2 50 only. No tick yet: no zones held.
	s.Scores = func(context.Context) (map[int64]int, error) { return map[int64]int{pm: 300}, nil }
	if _, err := s.Earn(ctx, rm, gen3.Snapshot{}, nil, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Earn(ctx, ra, gen3.Snapshot{}, nil, false); err != nil {
		t.Fatal(err)
	}
	// Cami played 3 of the last 7 days, Tuvi 2: Tuvi is not active.
	for d := 1; d <= 3; d++ {
		add(t, db, pm, rm, runs.Magma, "route-101", 1, now.AddDate(0, 0, -d))
	}
	for d := 1; d <= 2; d++ {
		add(t, db, pa, ra, runs.Aqua, "route-101", 1, now.AddDate(0, 0, -d))
	}
	st, err := s.Strength(ctx)
	if err != nil || st[runs.Magma] != 150 || st[runs.Aqua] != 1 { // 300 × 0.5; Aqua floored at 1
		t.Fatalf("strength = %v %v", st, err)
	}
	// A third day makes Tuvi active: 50 × 0.5.
	add(t, db, pa, ra, runs.Aqua, "route-101", 1, now.Add(-time.Hour))
	if st, err = s.Strength(ctx); err != nil || st[runs.Aqua] != 25 {
		t.Fatalf("strength = %v %v", st, err)
	}
	if err := s.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	if h, err := s.Handicaps(ctx); err != nil || h[runs.Magma] != 0.8 || h[runs.Aqua] != 1.25 {
		t.Fatalf("handicaps = %v", h)
	}
	// A report pays with the handicap in force at its own time (ev:game), not the one now.
	s.ZoneOf = at101
	pay := func(at time.Time, trainer int) float64 {
		t.Helper()
		var got []turf.Earning
		err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) (err error) {
			got, err = s.Apply(ctx, tx, at, runs.Run{ID: rm, PibID: pm, Game: "emerald", Side: runs.Magma}, "", gen3.Snapshot{}, []gen3.Event{{Kind: "trainer", Data: map[string]any{"trainer": trainer}}}, false)
			return err
		})
		if err != nil || len(got) != 1 {
			t.Fatalf("apply at %v = %+v %v", at, got, err)
		}
		return got[0].Points
	}
	if p := pay(now.Add(-time.Minute), 1); p != 2.3 { // 2 × 1.15 land, before the Refresh: × 1
		t.Fatalf("before the refresh = %v", p)
	}
	if p := pay(now, 302); p != 1.8 { // × 0.8
		t.Fatalf("after the refresh = %v", p)
	}
	var stamped time.Time
	if err := db.QueryRow(ctx, "SELECT updated_at FROM turf_pibs WHERE run_id = $1", rm).Scan(&stamped); err != nil || !stamped.Equal(now) {
		t.Fatalf("turf_pibs updated %v %v", stamped, err)
	}
	s.ZoneOf = gen3.ZoneOf
	// Magma holds 25 of the 50 zones at the last tick: Cami's strength × (0.5 + 0.5).
	if _, err := db.Exec(ctx, "INSERT INTO ticks (at) VALUES ($1)", now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	for _, z := range gen3.Zones[:25] {
		if _, err := db.Exec(ctx, "INSERT INTO zone_days (tick, zone, magma, aqua, holder) VALUES ($1, $2, 10, 0, 'magma')",
			now.Add(-2*time.Hour), z.ID); err != nil {
			t.Fatal(err)
		}
	}
	if st, err = s.Strength(ctx); err != nil || st[runs.Magma] != 300 || st[runs.Aqua] != 25 {
		t.Fatalf("strength with turf = %v %v", st, err)
	}
	tot, err := s.Totals(ctx)
	if err != nil || math.Abs(tot[pm]-7.1) > 1e-9 || tot[pa] != 3 { // 3 added + the two reports

		t.Fatalf("totals = %v %v", tot, err)
	}
}

func TestTick(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	pm, rm := player(t, db, "cami", runs.Magma)
	pa, ra := player(t, db, "tuvi", runs.Aqua)
	runAt := func(now time.Time) {
		t.Helper()
		s.Now = func() time.Time { return now }
		if err := s.RunDue(ctx); err != nil {
			t.Fatal(err)
		}
	}
	day := func(zone string, tick time.Time) (magma, aqua float64, holder string) {
		t.Helper()
		if err := db.QueryRow(ctx, "SELECT magma, aqua, coalesce(holder, '') FROM zone_days WHERE zone = $1 AND tick = $2",
			zone, tick).Scan(&magma, &aqua, &holder); err != nil {
			t.Fatal(err)
		}
		return
	}
	ticks := func() (n int) {
		if err := db.QueryRow(ctx, "SELECT count(*) FROM ticks").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return
	}
	tue := ams(2026, 12, 1, 21, 0) // a Tuesday

	// First tick: Route 101 40/20 goes to Magma; Route 102 has no points and nobody.
	add(t, db, pm, rm, runs.Magma, "route-101", 40, tue.Add(-time.Hour))
	add(t, db, pa, ra, runs.Aqua, "route-101", 20, tue.Add(-time.Hour))
	runAt(tue.Add(time.Minute))
	if m, a, h := day("route-101", tue); m != 40 || a != 20 || h != "magma" {
		t.Fatalf("day 1 = %v %v %q", m, a, h)
	}
	if _, _, h := day("route-102", tue); h != "" {
		t.Fatalf("untouched zone held by %q", h)
	}

	// Running again changes nothing.
	runAt(tue.Add(2 * time.Minute))
	if n := ticks(); n != 1 {
		t.Fatalf("ticks = %d", n)
	}

	// Next day: decay to 34/17, Aqua's 17 makes a tie: Magma keeps it.
	wed := ams(2026, 12, 2, 21, 0)
	add(t, db, pa, ra, runs.Aqua, "route-101", 17, wed.Add(-time.Hour))
	runAt(wed.Add(time.Minute))
	if m, a, h := day("route-101", wed); m != 34 || a != 34 || h != "magma" {
		t.Fatalf("day 2 = %v %v %q", m, a, h)
	}

	// The brain is down Thursday to Sunday: the four missed ticks run in order on Sunday evening.
	add(t, db, pa, ra, runs.Aqua, "route-101", 100, ams(2026, 12, 3, 12, 0))
	sun := ams(2026, 12, 6, 21, 0)
	runAt(sun.Add(time.Minute))
	if n := ticks(); n != 6 {
		t.Fatalf("ticks = %d", n)
	}
	if _, _, h := day("route-101", ams(2026, 12, 3, 21, 0)); h != "aqua" {
		t.Fatalf("thursday holder = %q", h)
	}

	// Sunday's tick decides the week: Aqua holds 1 zone, Magma none.
	var magma, aqua int
	var winner string
	if err := db.QueryRow(ctx, "SELECT magma, aqua, coalesce(winner, '') FROM weeks WHERE tick = $1", sun).Scan(&magma, &aqua, &winner); err != nil ||
		magma != 0 || aqua != 1 || winner != "aqua" {
		t.Fatalf("week = %d %d %q %v", magma, aqua, winner, err)
	}
}
func TestHandlers(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	pib, run := player(t, db, "cami", runs.Magma)
	now := ams(2026, 12, 7, 22, 0) // a Monday, after the tick
	s.Now = func() time.Time { return now }
	s.ZoneOf = func(gen3.Game, int8, int8) (string, bool) { return "", false }
	add(t, db, pib, run, runs.Magma, "route-101", 10, ams(2026, 12, 7, 20, 0))
	if err := s.RunDue(ctx); err != nil {
		t.Fatal(err)
	}
	add(t, db, pib, run, runs.Magma, "route-101", 2, now)                               // since the tick
	if _, err := s.Earn(ctx, run, gen3.Snapshot{TopLevel: 5}, nil, false); err != nil { // puts Cami on the roster
		t.Fatal(err)
	}

	h := turf.Handlers{S: s, PibOf: func(context.Context) int64 { return pib }}
	get := func(f http.HandlerFunc, id string) (int, string) {
		r := httptest.NewRequest("GET", "/", nil)
		r.SetPathValue("id", id)
		w := httptest.NewRecorder()
		f(w, r)
		return w.Code, w.Body.String()
	}
	for _, c := range []struct {
		name string
		f    http.HandlerFunc
		id   string
		code int
		want []string
	}{
		{"map", h.Map, "", 200, []string{
			`{"id":"route-101","name":"Route 101","sea":false,"magma":12,"aqua":0,"share":1,"holder":"magma","contested":false,"weight":1,"baseWeight":1,"count":{"magma":10.5,"aqua":0,"holder":"magma"},"nights":1}`, // no weather mark: PPPP_TURF_WEATHER off
			`"held":{"aqua":0,"magma":1}`, `"weeks":{"magma":0,"aqua":0,"draw":0}`, `"nextTick":"2026-12-09T00:00:00Z"`}},
		{"zone", h.Zone, "route-101", 200, []string{
			fmt.Sprintf(`"top":[{"pib":%d,"name":"cami","side":"magma","points":12}]`, pib),
			`"days":[{"tick":"2026-12-08T00:00:00Z","share":1,"holder":"magma"}]`, `"source":"test"`}},
		{"no zone", h.Zone, "nowhere", 404, []string{`"error"`}},
		{"team", h.Team, "", 200, []string{`"side":"magma"`,
			fmt.Sprintf(`"roster":[{"pib":%d,"name":"cami","picture":"/api/v1/avatars/%d.png","game":"emerald","strength":0,"active":false,"defector":false}]`, pib, pib*97%386+1),
			`"closed":{"aqua":false,"magma":false}`}},
		{"today", h.Today, "", 200, []string{`{"used":2}`}},
	} {
		code, body := get(c.f, c.id)
		if code != c.code {
			t.Errorf("%s = %d %s", c.name, code, body)
		}
		for _, w := range c.want {
			if !strings.Contains(body, w) {
				t.Errorf("%s: %s lacks %s", c.name, body, w)
			}
		}
	}
}

func TestZoneToday(t *testing.T) {
	s, db := setup(t)
	cami, cr := player(t, db, "cami", runs.Magma)
	ana, ar := player(t, db, "ana", runs.Magma)
	jo, jr := player(t, db, "jo", runs.Aqua)
	now := ams(2026, 12, 7, 22, 0)
	s.Now = func() time.Time { return now }
	add(t, db, cami, cr, runs.Magma, "route-101", 9, ams(2026, 12, 7, 20, 0)) // before the tick
	add(t, db, cami, cr, runs.Magma, "route-101", 2.5, now)
	add(t, db, cami, cr, runs.Magma, "route-102", 4, now) // another zone
	add(t, db, ana, ar, runs.Magma, "route-101", 3, now)
	add(t, db, jo, jr, runs.Aqua, "route-101", 7, now)   // the other side
	add(t, db, cami, cr, runs.Aqua, "route-101", 1, now) // Cami's blackout: ink for Aqua
	for _, c := range []struct {
		pib  int64
		id   string
		code int
		want string
	}{
		{cami, "route-101", 200, `{"you":2.5,"side":5.5,"weekYou":11.5,"weekSide":14.5,"seasonYou":11.5,"seasonBreakdown":[{"source":"test","count":2,"points":11.5}]}`},
		{jo, "route-101", 200, `{"you":7,"side":8,"weekYou":7,"weekSide":8,"seasonYou":7,"seasonBreakdown":[{"source":"test","count":1,"points":7}]}`},
		{cami, "route-103", 200, `{"you":0,"side":0,"weekYou":0,"weekSide":0,"seasonYou":0}`},
		{cami, "nowhere", 404, `"error"`},
	} {
		h := turf.Handlers{S: s, PibOf: func(context.Context) int64 { return c.pib }}
		r := httptest.NewRequest("GET", "/", nil)
		r.SetPathValue("id", c.id)
		w := httptest.NewRecorder()
		h.ZoneToday(w, r)
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.want) {
			t.Errorf("%d %s = %d %s, want %s", c.pib, c.id, w.Code, w.Body.String(), c.want)
		}
	}
}

func TestLooks(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	pm, rm := player(t, db, "cami", runs.Magma)
	pa, ra := player(t, db, "tuvi", runs.Aqua)
	var got map[string]string
	calls := 0
	s.OnLooks = func(l map[string]string) { got = l; calls++ }
	tue := ams(2026, 12, 1, 21, 0)
	for _, p := range []struct {
		zone        string
		magma, aqua float64
	}{
		{"route-101", 40, 0},  // Magma's
		{"route-102", 0, 30},  // Aqua's
		{"route-103", 10, 10}, // a tie: nobody's
		{"route-104", 11, 10}, // Magma's, but contested
		{"route-119", 40, 0},  // Magma's, story weather: a tint, no weather
	} {
		if p.magma > 0 {
			add(t, db, pm, rm, runs.Magma, p.zone, p.magma, tue.Add(-time.Hour))
		}
		if p.aqua > 0 {
			add(t, db, pa, ra, runs.Aqua, p.zone, p.aqua, tue.Add(-time.Hour))
		}
	}
	s.Now = func() time.Time { return tue.Add(time.Minute) }
	if err := s.RunDue(ctx); err != nil {
		t.Fatal(err)
	}
	if want := map[string]string{"route-101": "magma", "route-102": "aqua", "route-119": "magma"}; !maps.Equal(got, want) {
		t.Fatalf("looks %v, want %v", got, want)
	}

	// Points since the tick never move a holder.
	add(t, db, pa, ra, runs.Aqua, "route-101", 100, tue.Add(2*time.Minute))
	m, err := s.Map(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, z := range m.Zones {
		if z.Weather != "" {
			t.Errorf("%s weather %q with turf weather off", z.ID, z.Weather)
		}
	}
	s.Weather = true // PPPP_TURF_WEATHER=true: the marks come back
	if m, err = s.Map(ctx); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"route-101": "sun", "route-102": "rain", "route-103": "", "route-104": "", "route-119": ""}
	for _, z := range m.Zones {
		if w, ok := want[z.ID]; ok && z.Weather != w {
			t.Errorf("%s weather %q, want %q", z.ID, z.Weather, w)
		}
	}
	// The map's count: Magma's 40 decayed against tonight's 100 for Aqua flips it at the next tick,
	// and Magma has held it one night.
	for _, z := range m.Zones {
		if z.ID != "route-101" {
			continue
		}
		if c := z.Count; c == nil || c.Magma != 34 || c.Aqua != 100 || c.Holder == nil || *c.Holder != "aqua" || z.Nights != 1 {
			t.Errorf("route-101 count %+v, nights %d; want 34/100 to Aqua, 1 night", c, z.Nights)
		}
	}

	// They do settle or contest a zone: 21 to 10 is no longer close, 30 to 30 is. Holders stay.
	add(t, db, pm, rm, runs.Magma, "route-104", 10, tue.Add(3*time.Minute))
	add(t, db, pm, rm, runs.Magma, "route-102", 30, tue.Add(3*time.Minute))
	calls = 0
	for range 2 {
		if err := s.Looks(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if want := map[string]string{"route-101": "magma", "route-104": "magma", "route-119": "magma"}; !maps.Equal(got, want) {
		t.Errorf("looks after points %v, want %v", got, want)
	}
	if calls != 1 {
		t.Errorf("OnLooks called %d times, want once: nothing changed the second time", calls)
	}
}

func TestFlip(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	pa, ra := player(t, db, "tuvi", runs.Aqua)
	// Monday's tick, as if it ran: Magma held Route 101 and Route 102 (no points left), Aqua Route 103.
	mon, tue := ams(2026, 11, 30, 21, 0), ams(2026, 12, 1, 21, 0)
	if _, err := db.Exec(ctx, "INSERT INTO ticks (at) VALUES ($1)", mon); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO zone_days (zone, tick, magma, aqua, holder) VALUES
		('route-101', $1, 10, 0, 'magma'), ('route-102', $1, 0, 0, 'magma'), ('route-103', $1, 0, 5, 'aqua')`, mon); err != nil {
		t.Fatal(err)
	}
	add(t, db, pa, ra, runs.Aqua, "route-101", 20, tue.Add(-time.Hour))

	var got []string
	s.OnFlip = func(ctx context.Context, z gen3.Zone, from, to runs.Side) {
		var n int // called after the commit: the tick's rows are there
		if err := db.QueryRow(ctx, "SELECT count(*) FROM zone_days WHERE tick = $1", tue).Scan(&n); err != nil || n == 0 {
			t.Errorf("OnFlip before the commit: %d rows, %v", n, err)
		}
		got = append(got, fmt.Sprintf("%s %s>%s", z.Name, from, to))
	}
	run := func(now time.Time) {
		t.Helper()
		s.Now = func() time.Time { return now }
		if err := s.RunDue(ctx); err != nil {
			t.Fatal(err)
		}
	}
	run(tue.Add(time.Minute))
	slices.Sort(got)
	if want := []string{"Route 101 magma>aqua", "Route 102 magma>"}; !slices.Equal(got, want) {
		t.Fatalf("flips = %q, want %q", got, want)
	}
	run(tue.Add(2 * time.Minute)) // the tick does not run again, nothing flips again
	if len(got) != 2 {
		t.Fatalf("flips after a re-run = %q", got)
	}
}

func TestFeedAndWeek(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	cami, cr := player(t, db, "cami", runs.Magma)
	jo, jr := player(t, db, "jo", runs.Aqua)
	runAt := func(now time.Time) {
		t.Helper()
		s.Now = func() time.Time { return now }
		if err := s.RunDue(ctx); err != nil {
			t.Fatal(err)
		}
	}
	// Last week Jo holds Route 101; Sunday's count is the week's start.
	add(t, db, jo, jr, runs.Aqua, "route-101", 10, ams(2026, 11, 28, 12, 0))
	runAt(ams(2026, 11, 28, 21, 1))
	for d := 29; d <= 30; d++ { // eight ticks in all: the map's week-ago share is the first one's
		runAt(ams(2026, 11, d, 21, 1))
	}
	runAt(ams(2026, 12, 6, 21, 1))
	// This week Cami tips it on Monday, and adds to Route 102 on Tuesday, which nobody tipped.
	add(t, db, cami, cr, runs.Magma, "route-101", 30, ams(2026, 12, 7, 12, 0))
	runAt(ams(2026, 12, 7, 21, 1))
	add(t, db, cami, cr, runs.Magma, "route-102", 2, ams(2026, 12, 8, 12, 0))
	add(t, db, cami, cr, runs.Aqua, "route-102", 1, ams(2026, 12, 8, 12, 0)) // her blackout: Aqua's ink, not her week
	s.Now = func() time.Time { return ams(2026, 12, 8, 13, 0) }

	w, err := s.Week(ctx, cami, runs.Magma)
	if err != nil || w.Added != 32 || fmt.Sprint(w.Tipped) != "[route-101]" || fmt.Sprint(w.Days) != "[30 2]" {
		t.Fatalf("week = %+v %v", w, err)
	}
	if w, _ := s.Week(ctx, jo, runs.Aqua); w.Added != 0 || len(w.Tipped) != 0 {
		t.Errorf("jo's week = %+v", w)
	}
	// Captures, all time: Jo took Route 101 from nobody last week, Cami from Jo this week.
	for _, c := range []struct {
		pib  int64
		want string
	}{{cami, "1 1"}, {jo, "1 1"}} {
		n, heaviest, err := s.Captures(ctx, c.pib)
		if got := fmt.Sprint(n, heaviest); err != nil || got != c.want {
			t.Errorf("captures of %d = %s %v, want %s", c.pib, got, err, c.want)
		}
	}

	m, err := s.Map(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, z := range m.Zones {
		if z.ID == "route-101" && (z.WeekAgo == nil || *z.WeekAgo != 0) {
			t.Errorf("route-101 a week ago = %v, want Aqua's (0)", z.WeekAgo)
		}
	}

	// Feeds: newest first, paged without a gap.
	for i := range 60 {
		add(t, db, jo, jr, runs.Aqua, "route-103", 1, ams(2026, 12, 8, 12, i))
	}
	page1, err := s.Feed(ctx, "route-103", "", 0)
	if err != nil || len(page1) != turf.FeedPage || page1[0].At.Before(page1[1].At) {
		t.Fatalf("page 1 = %d %v", len(page1), err)
	}
	page2, err := s.Feed(ctx, "route-103", "", page1[len(page1)-1].ID)
	if err != nil || len(page2) != 60-turf.FeedPage || page2[0].ID == page1[len(page1)-1].ID {
		t.Fatalf("page 2 = %d %v", len(page2), err)
	}
	team, err := s.Feed(ctx, "", runs.Magma, 0)
	if err != nil || len(team) != 2 || team[0].Zone == "" || team[0].Side != runs.Magma || team[0].Name != "cami" {
		t.Fatalf("magma's feed = %+v %v", team, err)
	}
	if aqua, _ := s.Feed(ctx, "", runs.Aqua, 0); aqua[0].Zone != "route-103" {
		t.Errorf("aqua's feed starts %+v", aqua[0])
	}
}

func TestNight(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	if _, err := s.Night(ctx, 1, runs.Magma); !errors.Is(err, turf.ErrNoTick) {
		t.Fatalf("before any tick: %v", err)
	}
	cami, cr := player(t, db, "cami", runs.Magma)
	jo, jr := player(t, db, "jo", runs.Aqua)
	// Monday's tick, as if it ran: Magma held Route 101 and 103, Aqua Route 102.
	mon, tue := ams(2026, 11, 30, 21, 0), ams(2026, 12, 1, 21, 0)
	if _, err := db.Exec(ctx, "INSERT INTO ticks (at) VALUES ($1)", mon); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO zone_days (zone, tick, magma, aqua, holder) VALUES
		('route-101', $1, 10, 0, 'magma'), ('route-102', $1, 0, 5, 'aqua'), ('route-103', $1, 6, 4, 'magma')`, mon); err != nil {
		t.Fatal(err)
	}
	add(t, db, cami, cr, runs.Magma, "route-102", 20, tue.Add(-time.Hour)) // Cami tips Route 102
	add(t, db, jo, jr, runs.Aqua, "route-101", 30, tue.Add(-time.Hour))    // Jo takes Route 101
	add(t, db, cami, cr, runs.Aqua, "route-101", 1, tue.Add(-time.Hour))   // Cami's blackout: Aqua's ink, not her night
	s.Now = func() time.Time { return tue.Add(time.Minute) }
	if err := s.RunDue(ctx); err != nil {
		t.Fatal(err)
	}

	n, err := s.Night(ctx, cami, runs.Magma)
	if err != nil {
		t.Fatal(err)
	}
	// After decay: Route 101 8.5/31 Aqua's, Route 102 20/4.25 Magma's, Route 103 5.1/3.4 Magma's.
	spots := func(ss []turf.Spot) (ids []string) {
		for _, s := range ss {
			ids = append(ids, s.ID)
		}
		return
	}
	for _, c := range []struct{ name, got, want string }{
		{"tick", fmt.Sprint(n.Tick.Equal(tue), n.Prev.Equal(mon)), "true true"},
		{"held", fmt.Sprint(n.Held), "map[aqua:1 magma:2]"},
		{"flips", fmt.Sprint(n.Flips), "[{route-101 Route 101 magma aqua} {route-102 Route 102 aqua magma}]"},
		{"closest", n.Closest.ID, "route-103"},
		{"week", string(n.WeekLeader), "aqua"},
		{"share", fmt.Sprint(n.PrevShare, n.Share), "map[aqua:0.012 magma:0.024] map[aqua:0.012 magma:0.024]"}, // 2 zones and 1 before and after: a swap
		{"points", fmt.Sprint(n.Points, n.Tipped), "20 [Route 102]"},
		{"mvp", fmt.Sprintf("%s %v %s %v", n.MVP[runs.Magma].Name, n.MVP[runs.Magma].Points, n.MVP[runs.Aqua].Name, n.MVP[runs.Aqua].Points), "cami 20 jo 30"},
		{"tint", fmt.Sprint(n.Tint), "map[aqua:1 magma:2]"},
		{"at risk", fmt.Sprint(spots(n.AtRisk)), "[route-103 route-102]"},
		{"need you", fmt.Sprint(spots(n.NeedYou)), "[route-101]"},
	} {
		if c.got != c.want {
			t.Errorf("%s = %s, want %s", c.name, c.got, c.want)
		}
	}
	// Jo's night, Aqua's view: she tipped Route 101; Magma's two zones are hers to take.
	n, err = s.Night(ctx, jo, runs.Aqua)
	if err != nil || n.Points != 30 || fmt.Sprint(n.Tipped) != "[Route 101]" || fmt.Sprint(spots(n.NeedYou)) != "[route-103 route-102]" {
		t.Fatalf("jo's night = %+v %v", n, err)
	}
}

// TestSeasons runs two seasons of a 2-season cycle at 00:00 Buenos Aires from Monday 14 December 2026:
// the opening tick empties the map, a closing tick writes its season once, map share by weight
// decides it, the next season starts from nothing, and the cycle's last season names the Grand
// Champion. A third season, past the cycle with no new one, pays nothing.
func TestSeasons(t *testing.T) {
	ctx := context.Background()
	if err := turf.SetTick("00:00", "America/Argentina/Buenos_Aires"); err != nil {
		t.Fatal(err)
	}
	if err := turf.SetSeasons(true, "2026-12-14", 7, 2, false); err != nil {
		t.Fatal(err)
	}
	_ = turf.SetJackpots(0) // the base weights only (TestJackpots has the ×10 zones)
	defer func() {
		_ = turf.SetTick("21:00", "America/Argentina/Buenos_Aires")
		_ = turf.SetSeasons(false, "2026-12-14", 7, 5, false)
		_ = turf.SetJackpots(2)
	}()
	s, db := setup(t)
	pm, rm := player(t, db, "cami", runs.Magma)
	pa, ra := player(t, db, "tuvi", runs.Aqua)
	pl, rl := player(t, db, "lurk", runs.Magma)
	tick := func(d int) time.Time { return ams(2026, 12, d, 0, 0) }
	runAt := func(now time.Time) {
		t.Helper()
		s.Now = func() time.Time { return now }
		if err := s.RunDue(ctx); err != nil {
			t.Fatal(err)
		}
	}
	count := func(q string) (n int) {
		t.Helper()
		if err := db.QueryRow(ctx, q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return
	}

	// Before Season 1: Magma inks Route 101; the opening tick counts it, then the map is empty.
	add(t, db, pm, rm, runs.Magma, "route-101", 10, ams(2026, 12, 13, 12, 0))
	runAt(tick(13).Add(time.Minute))
	runAt(tick(14).Add(time.Minute))
	m, err := s.Map(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if m.Zones[0].Holder != nil || m.Held[runs.Magma] != 0 || m.Season == nil || m.Season.N != 1 || !m.Season.To.Equal(tick(21)) {
		t.Fatalf("after the opening tick: held %v, season %+v", m.Held, m.Season)
	}

	// Season 1: Aqua holds Rustboro and Dewford (3 + 3), Magma Ever Grande (5): Aqua wins 6 to 5.
	add(t, db, pa, ra, runs.Aqua, "rustboro", 10, ams(2026, 12, 15, 12, 0))
	add(t, db, pa, ra, runs.Aqua, "dewford", 10, ams(2026, 12, 15, 12, 0))
	add(t, db, pm, rm, runs.Magma, "ever-grande", 10, ams(2026, 12, 15, 12, 0))
	add(t, db, pl, rl, runs.Magma, "rustboro", 0.5, ams(2026, 12, 15, 12, 0)) // under 1 point, in a zone Aqua holds
	runAt(tick(21).Add(time.Minute))
	runAt(tick(21).Add(2 * time.Minute)) // twice: the season closes once
	if n := count("SELECT count(*) FROM seasons"); n != 1 {
		t.Fatalf("seasons = %d", n)
	}
	if n := count("SELECT count(*) FROM weeks"); n != 0 {
		t.Fatalf("weeks = %d: seasons replace the weekly close", n)
	}
	ss, err := s.Seasons(ctx)
	if err != nil || len(ss) != 1 {
		t.Fatalf("seasons = %+v %v", ss, err)
	}
	if x := ss[0]; x.N != 1 || x.Pos != 1 || x.Winner != runs.Aqua || x.Grand != "" || !x.Prized ||
		x.Share[runs.Aqua] != 0.073 || x.Share[runs.Magma] != 0.061 || !x.From.Equal(tick(14)) || !x.To.Equal(tick(21)) {
		t.Fatalf("season 1 = %+v", x)
	}
	if side, pts, err := s.Earned(ctx, pm, ss[0].From, ss[0].To); err != nil || side != runs.Magma || pts != 10 {
		t.Fatalf("cami earned %v %v %v (the pre-season 10 is not Season 1's)", side, pts, err)
	}
	if _, pts, _ := s.Earned(ctx, pl, ss[0].From, ss[0].To); pts != 0.5 {
		t.Fatalf("lurk earned %v", pts)
	}
	if mvp, err := s.MVPs(ctx, ss[0].From, ss[0].To); err != nil || mvp[runs.Magma].Pib != pm || mvp[runs.Aqua].Pib != pa {
		t.Fatalf("mvps = %+v %v", mvp, err)
	}
	m, _ = s.Map(ctx)
	if m.Held[runs.Aqua] != 0 || m.Share[runs.Aqua] != 0 || m.Season.N != 2 || len(m.Champions) != 1 || m.Weeks.Aqua != 1 {
		t.Fatalf("after the close: %+v", m)
	}

	// The night after the close: the map emptied, so no zone changed hands from the final map.
	runAt(tick(22).Add(time.Minute))
	if n, err := s.Night(ctx, pm, runs.Magma); err != nil || len(n.Flips) != 0 {
		t.Fatalf("the night after the close: flips %+v %v", n.Flips, err)
	}

	// Season 2 starts from nothing: Rustboro's points do not carry over. Magma takes Ever Grande.
	add(t, db, pm, rm, runs.Magma, "ever-grande", 10, ams(2026, 12, 22, 12, 0))
	add(t, db, pa, ra, runs.Aqua, "route-101", 10, ams(2026, 12, 22, 12, 0))
	runAt(tick(28).Add(time.Minute))
	var aqua float64
	if err := db.QueryRow(ctx, "SELECT aqua FROM zone_days WHERE zone = 'rustboro' AND tick = $1", tick(22)).Scan(&aqua); err != nil || aqua != 0 {
		t.Fatalf("rustboro on 22 Dec: aqua %v %v", aqua, err)
	}
	ss, _ = s.Seasons(ctx)
	if x := ss[0]; x.N != 2 || x.Pos != 2 || x.Winner != runs.Magma || x.Grand != "both" || !x.CycleFrom.Equal(tick(14)) {
		t.Fatalf("season 2 = %+v (one win each: both are Grand Champion)", x)
	}

	// Season 3: nobody plays, a draw; past the cycle without PPPP_SEASON_NEW_CYCLE, no prizes.
	runAt(ams(2027, 1, 4, 0, 1))
	ss, _ = s.Seasons(ctx)
	if x := ss[0]; x.N != 3 || x.Winner != "" || x.Prized || x.Grand != "" {
		t.Fatalf("season 3 = %+v", x)
	}

	// The Hall's podium, each side's best first; a Pib's best season (the pre-season apart).
	pod, err := s.Podium(ctx, ss[2].From, ss[2].To, 3)
	if err != nil || len(pod[runs.Magma]) != 2 || pod[runs.Magma][0].Pib != pm || pod[runs.Magma][1].Pib != pl || len(pod[runs.Aqua]) != 1 {
		t.Fatalf("season 1 podium %+v %v", pod, err)
	}
	add(t, db, pa, ra, runs.Aqua, "route-101", 5, ams(2027, 1, 4, 12, 0)) // the running season 4, not counted yet
	if best, err := s.SeasonBest(ctx, pa); err != nil || best != 20 {
		t.Fatalf("tuvi's best season %v %v, want Season 1's 20", best, err)
	}
	add(t, db, pm, rm, runs.Magma, "ever-grande", 15, ams(2027, 1, 4, 12, 0))
	runAt(ams(2027, 1, 5, 0, 1))
	if best, err := s.SeasonBest(ctx, pm); err != nil || best != 15 {
		t.Fatalf("cami's best season %v %v, want the running one's 15", best, err)
	}
}

func TestShareSeasonBreakdown(t *testing.T) {
	s, db := setup(t)
	ctx := context.Background()
	if err := turf.SetTick("00:00", "America/Argentina/Buenos_Aires"); err != nil {
		t.Fatal(err)
	}
	if err := turf.SetSeasons(true, "2026-12-14", 7, 2, false); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = turf.SetTick("21:00", "America/Argentina/Buenos_Aires")
		_ = turf.SetSeasons(false, "2026-12-14", 7, 2, false)
	})

	pm, rm := player(t, db, "season-p", runs.Magma)
	insert := func(source string, pts float64, at time.Time) {
		if _, err := db.Exec(ctx, `INSERT INTO turf_points (pib_id, run_id, side, zone, source, base, multiplier, points, at)
			VALUES ($1, $2, $3, 'littleroot', $4, $5, 1, $5, $6)`, pm, rm, runs.Magma, source, pts, at); err != nil {
			t.Fatal(err)
		}
	}
	// Pre-season points: must not be included in Season 1's total.
	insert("catch", 5, ams(2026, 12, 13, 12, 0))
	// Season 1 points: two catches + one invasion win.
	insert("catch", 1.5, ams(2026, 12, 14, 10, 0))
	insert("catch", 1.5, ams(2026, 12, 15, 10, 0))
	insert("invasion", 10, ams(2026, 12, 16, 12, 0))

	s.Now = func() time.Time { return ams(2026, 12, 16, 18, 0) }
	sh, err := s.Share(ctx, pm, runs.Magma, "littleroot")
	if err != nil {
		t.Fatal(err)
	}
	if sh.SeasonYou != 13 {
		t.Fatalf("SeasonYou = %v, want 13", sh.SeasonYou)
	}
	if len(sh.SeasonBreakdown) != 2 ||
		sh.SeasonBreakdown[0] != (turf.SourceShare{Source: "invasion", Count: 1, Points: 10}) ||
		sh.SeasonBreakdown[1] != (turf.SourceShare{Source: "catch", Count: 2, Points: 3}) {
		t.Fatalf("SeasonBreakdown = %+v, want [invasion:1:10 catch:2:3]", sh.SeasonBreakdown)
	}
}

// TestModeRate: the same trainer pays a Rookie ×0.75 and a USOABDNTT ×1.6 of an Experienced Pib,
// in the stored multiplier too; an invasion win the same.
func TestModeRate(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	s.Now = func() time.Time { return ams(2026, 12, 7, 12, 0) }
	s.ZoneOf = at101
	ps := pibs.New(db)
	trainer := []gen3.Event{{Kind: "trainer", Data: map[string]any{"trainer": 307}}}
	for _, c := range []struct {
		mode                   string
		mult, points, invasion float64 // 1.15 home ground × rate; 2 base; 10 base
	}{{"experienced", 1.15, 2.3, 11.5}, {"", 1.15, 2.3, 11.5}, {"rookie", 0.8625, 1.7, 8.6}, {"nuzlocke", 1.84, 3.7, 18.4}} {
		pib, run := player(t, db, "p"+c.mode, runs.Magma)
		if c.mode != "" {
			if _, err := ps.SetMode(ctx, pib, c.mode); err != nil {
				t.Fatal(err)
			}
		}
		got, err := s.Earn(ctx, run, gen3.Snapshot{}, trainer, false)
		if err != nil || len(got) != 1 || got[0].Points != c.points {
			t.Fatalf("%q earn = %+v %v, want %v", c.mode, got, err, c.points)
		}
		var mult float64
		if err := db.QueryRow(ctx, "SELECT multiplier FROM turf_points WHERE pib_id = $1", pib).Scan(&mult); err != nil || math.Abs(mult-c.mult) > 1e-9 {
			t.Fatalf("%q multiplier = %v %v, want %v", c.mode, mult, err, c.mult)
		}
		if inv, err := s.AwardInvasion(ctx, pib, gen3.Emerald, 0, 0, "pvp"); err != nil || inv.Points != c.invasion {
			t.Fatalf("%q invasion = %+v %v, want %v", c.mode, inv, err, c.invasion)
		}
	}
	// A Champion: the rate of the mode the game was cleared in (Experienced ×1.2).
	pib, run := player(t, db, "champ", runs.Magma)
	if _, err := db.Exec(ctx, "UPDATE runs SET cleared_at = now(), cleared_mode = 'experienced' WHERE id = $1", run); err != nil {
		t.Fatal(err)
	}
	if inv, err := s.AwardInvasion(ctx, pib, gen3.Emerald, 0, 0, "pvp"); err != nil || inv.Points != 13.8 {
		t.Fatalf("champion invasion = %+v %v, want 13.8", inv, err)
	}
}

// TestRules: the rules page's numbers are the game's, and its worked example pays as Apply would.
func TestRules(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	if _, err := db.Exec(ctx, "INSERT INTO turf_handicaps (at, magma, aqua) VALUES (now() - interval '1 hour', 1.09, 0.92)"); err != nil {
		t.Fatal(err)
	}
	r, err := s.Rules(ctx, runs.Magma, "rookie", "")
	if err != nil {
		t.Fatal(err)
	}
	if r.PresenceCap != 30 || r.Points["trainer"] != 2 || r.Home[runs.Aqua] != 1.3 || r.ClosedAt != runs.ClosedAt || r.Modes["nuzlocke"] != 1.6 || r.Modes["cleared:experienced"] != 1.2 {
		t.Fatalf("rules %+v", r)
	}
	if len(r.Weights) == 0 || r.Weights[0].Weight != 5 || r.MapWeight != 82 {
		t.Fatalf("weights %v of %d", r.Weights, r.MapWeight)
	}
	// Route 110 is land: trainer 2 × land 1.15 × handicap 1.09 × Rookie 0.75 = 1.88 → 1.9.
	if e := r.Example; e.Sea || e.Home != 1.15 || e.Handicap != 1.09 || e.Rate != 0.75 || e.Points != 1.9 {
		t.Fatalf("magma example %+v", e)
	}
	r, err = s.Rules(ctx, runs.Aqua, "experienced", "")
	if err != nil {
		t.Fatal(err)
	}
	// Route 124 is sea: 2 × 1.3 × 0.92 × 1 = 2.392 → 2.4.
	if e := r.Example; !e.Sea || e.Home != 1.3 || e.Points != 2.4 {
		t.Fatalf("aqua example %+v", e)
	}
}

// TestLiveShare: the bar's share is the map as the tick would leave it now; the held share waits.
func TestLiveShare(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	pm, rm := player(t, db, "cami", runs.Magma)
	pa, ra := player(t, db, "tuvi", runs.Aqua)
	tue := ams(2026, 12, 1, 21, 0)
	s.Now = func() time.Time { return tue.Add(-2 * time.Hour) }

	// Before any tick: Magma's uncounted 40 in Route 101 is Magma's map share already, not held yet.
	add(t, db, pm, rm, runs.Magma, "route-101", 40, tue.Add(-3*time.Hour))
	m, err := s.Map(ctx)
	if err != nil {
		t.Fatal(err)
	}
	one := m.Live[runs.Magma]
	if m.Share[runs.Magma] != 0 || one <= 0 || m.Live[runs.Aqua] != 0 {
		t.Fatalf("before the tick: share %v live %v", m.Share, m.Live)
	}

	// The tick: 40/0 Magma's. Then Aqua earns 35: 40×0.85 = 34 < 35, so Aqua would take it now.
	s.Now = func() time.Time { return tue.Add(time.Minute) }
	if err := s.RunDue(ctx); err != nil {
		t.Fatal(err)
	}
	add(t, db, pa, ra, runs.Aqua, "route-101", 35, tue.Add(time.Hour))
	live, err := s.LiveShare(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if m, _ = s.Map(ctx); m.Share[runs.Magma] != one || live[runs.Aqua] != one || live[runs.Magma] != 0 {
		t.Fatalf("after Aqua's 35: share %v live %v", m.Share, live)
	}
}

// TestTeamRoster: a side's roster is the Pibs whose active run fights for it, from the moment they
// pick it (before any report), on their side now, and not after their run ends.
func TestTeamRoster(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	pm, _ := player(t, db, "cami", runs.Magma)
	pa, ra := player(t, db, "tuvi", runs.Aqua)
	roster := func(side runs.Side) []int64 {
		t.Helper()
		tm, err := s.Team(ctx, side)
		if err != nil {
			t.Fatal(err)
		}
		var ids []int64
		for _, m := range tm.Roster {
			ids = append(ids, m.Pib)
		}
		return ids
	}
	// No report yet: each side has its one Pib.
	if got := roster(runs.Magma); !slices.Equal(got, []int64{pm}) {
		t.Fatalf("magma roster = %v", got)
	}
	if got := roster(runs.Aqua); !slices.Equal(got, []int64{pa}) {
		t.Fatalf("aqua roster = %v", got)
	}
	// Tuvi reported as Aqua, then switched to Magma: Magma's at once, not at the next report.
	if _, err := s.Earn(ctx, ra, gen3.Snapshot{}, nil, false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "UPDATE runs SET side = 'magma' WHERE id = $1", ra); err != nil {
		t.Fatal(err)
	}
	if got := roster(runs.Aqua); len(got) != 0 {
		t.Fatalf("aqua after the switch = %v", got)
	}
	if got := roster(runs.Magma); len(got) != 2 {
		t.Fatalf("magma after the switch = %v", got)
	}
	// A run that ended plays for nobody.
	if _, err := db.Exec(ctx, "UPDATE runs SET active = false WHERE id = $1", ra); err != nil {
		t.Fatal(err)
	}
	if got := roster(runs.Magma); !slices.Equal(got, []int64{pm}) {
		t.Fatalf("magma after the run ended = %v", got)
	}
}

// TestJackpots: the tick that opens a season picks its ×10 zones among those half the active Pibs
// reached and keeps them on its row; the map, the rules' map weight and the season's close weigh
// them 10. A season that started before (no picks on its row) keeps the base weights.
func TestJackpots(t *testing.T) {
	ctx := context.Background()
	if err := turf.SetTick("00:00", "America/Argentina/Buenos_Aires"); err != nil {
		t.Fatal(err)
	}
	if err := turf.SetSeasons(true, "2026-12-14", 7, 5, false); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = turf.SetTick("21:00", "America/Argentina/Buenos_Aires")
		_ = turf.SetSeasons(false, "2026-12-14", 7, 5, false)
	}()
	s, db := setup(t)
	pm, rm := player(t, db, "cami", runs.Magma)
	pa, ra := player(t, db, "tuvi", runs.Aqua)
	tick := func(d int) time.Time { return ams(2026, 12, d, 0, 0) }
	// Both active (3 of the last 7 days), both reached Route 101 and Route 102; only Cami Oldale.
	for d := 10; d <= 12; d++ {
		for _, z := range []string{"route-101", "route-102"} {
			add(t, db, pm, rm, runs.Magma, z, 1, ams(2026, 12, d, 12, 0))
			add(t, db, pa, ra, runs.Aqua, z, 1, ams(2026, 12, d, 12, 0))
		}
	}
	add(t, db, pm, rm, runs.Magma, "oldale", 1, ams(2026, 12, 12, 12, 0))
	runAt := func(now time.Time) {
		t.Helper()
		s.Now = func() time.Time { return now }
		if err := s.RunDue(ctx); err != nil {
			t.Fatal(err)
		}
	}
	runAt(tick(13).Add(time.Minute)) // before Season 1: no picks
	runAt(tick(14).Add(time.Minute)) // Season 1 opens
	jp, err := s.JackpotsNow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Oldale, reached by one of the two (half), is in the pool too: three zones to pick 2 from.
	if len(jp) != 2 {
		t.Fatalf("season 1's ×10 zones %v, want 2", jp)
	}
	for _, z := range jp {
		if z != "route-101" && z != "route-102" && z != "oldale" {
			t.Fatalf("%s picked: nobody reached it", z)
		}
	}
	base := map[string]int{"route-101": 1, "route-102": 1, "oldale": 2}
	wantWeight := 82 + 20 - base[jp[0]] - base[jp[1]]
	m, err := s.Map(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, z := range m.Zones {
		if j := slices.Contains(jp, z.ID); z.Jackpot != j || (j && (z.Weight != 10 || z.BaseWeight != base[z.ID])) {
			t.Fatalf("%s: weight %d base %d jackpot %v", z.ID, z.Weight, z.BaseWeight, z.Jackpot)
		}
	}
	r, err := s.Rules(ctx, runs.Magma, "rookie", "")
	if err != nil || r.MapWeight != wantWeight || r.Jackpot != 10 || r.Jackpots != 2 {
		t.Fatalf("rules: map weight %d (want %d), jackpot %d ×%d %v", r.MapWeight, wantWeight, r.Jackpot, r.Jackpots, err)
	}
	// Magma holds the first ×10 zone at the close: its share is 10 over the season's total.
	add(t, db, pm, rm, runs.Magma, jp[0], 5, ams(2026, 12, 15, 12, 0))
	runAt(tick(21).Add(time.Minute))
	ss, err := s.Seasons(ctx)
	if err != nil || len(ss) != 1 {
		t.Fatalf("seasons %+v %v", ss, err)
	}
	if want := math.Round(10/float64(wantWeight)*1000) / 1000; ss[0].Share[runs.Magma] != want || ss[0].Winner != runs.Magma {
		t.Fatalf("season 1 share %v, want magma %v", ss[0].Share, want)
	}
	// Season 2's picks are on the closing tick's row (it opens Season 2), seeded by 2: replayable.
	var two []string
	if err := db.QueryRow(ctx, "SELECT jackpots FROM ticks WHERE at = $1", tick(21)).Scan(&two); err != nil || len(two) != 2 {
		t.Fatalf("season 2's picks %v %v", two, err)
	}
	// A season already running when this shipped: its opening row has none, base weights.
	if _, err := db.Exec(ctx, "UPDATE ticks SET jackpots = '{}' WHERE at = $1", tick(21)); err != nil {
		t.Fatal(err)
	}
	if r, err = s.Rules(ctx, runs.Magma, "rookie", ""); err != nil || r.MapWeight != 82 {
		t.Fatalf("rules of a season with no picks: map weight %d %v", r.MapWeight, err)
	}
}
