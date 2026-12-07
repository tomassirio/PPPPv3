package turf_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
)

var amsterdam, _ = time.LoadLocation("Europe/Amsterdam")

func ams(y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, amsterdam)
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
		return []gen3.Event{{Kind: "trainer", Data: map[string]any{"trainer": id}}}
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

	// The day's cap: 60 base points, 13 already used, so 50 catches (five reports of 10) pay 47.
	for range 5 {
		if _, err := s.Earn(ctx, run, snap, []gen3.Event{{Kind: "catch_any", Data: map[string]any{"n": 10}}}, false); err != nil {
			t.Fatal(err)
		}
	}
	if used, err := s.Today(ctx, pib); err != nil || used != 60 {
		t.Fatalf("today = %v %v", used, err)
	}
	if got, err := s.Earn(ctx, run, snap, tr(8), false); err != nil || len(got) != 0 {
		t.Fatalf("past the cap = %+v %v", got, err)
	}

	// 20:00 starts a new day.
	now = ams(2026, 12, 7, 20, 1)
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

	// Presence stops at 30 base points a day: 15 payments of 2.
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
	// twice in one report pays once; a second run of the same pib would be its own game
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
