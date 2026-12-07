# Turf war C: the turf engine Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A new `backend/internal/turf` module that turns game reports into points per zone, runs the daily 20:00 tick that decays them and decides who holds each zone, computes each side's strength and handicap, and serves the turf, zone, team and today APIs.

**Architecture:** An append-only ledger (`turf_points`) gets one row per earning; the daily tick sums the ledger rows it has not counted yet (marking them with the tick), decays the previous day's totals and writes one `zone_days` row per zone. Strength comes from `turf_pibs` (each Pib's latest badges and top level, upserted on every report) plus the v2 Trainer Score. `app`'s recorder calls `turf.Earn` after `feed.Record` and toasts the earnings through `fleet.Notify`.

**Tech Stack:** Go 1.26, pgx v5, Postgres (testcontainers via `internal/testkit`), stdlib `time/tzdata`.

## Global Constraints

- Binding contracts: `docs/superpowers/plans/2026-12-07-turf-war.md`. Plans A (game reads) and B (runs and pibs) are merged before this one: use their signatures exactly.
- Routes live only in `backend/internal/app/routes.go`, all under `/api/v1`: `/api/v1/turf`, `/api/v1/turf/zones/{id}`, `/api/v1/team`, `/api/v1/turf/today`.
- `turf` may import only `internal/platform/...`, `internal/gen3`, `internal/runs`, `internal/pibs` (enforced by `arch_test.go`). It never queries another module's tables; it asks in Go.
- Numbers from the spec: cap 60 base points a day per Pib, presence at most 30 of them; presence pays `0.5 × top party level ÷ 25` per 5 active minutes; catch +1, trainer +2, badge +10 (in that gym's town), blackout +1 to the other side; home ground Magma ×1.15 on land, Aqua ×1.3 on sea; handicap `clamp(their strength ÷ ours, 0.8, 1.25)`, a side with strength under 1 counts 1; decay ×0.85 at each tick; points rounded to 0.1.
- Tick: daily 20:00 Europe/Amsterdam; the day for the cap runs tick to tick; Sunday's tick decides the week (more zones held wins, equal is a draw).
- Holding: 55%+ holds, 45–55% goes to the side with more points, a tie keeps the holder, no points is nobody. These collapse to "more points holds, a tie keeps the holder"; `contested` (display only) is 45–55% with points on both sides.
- Lazy first; deliberate shortcuts carry a `ponytail:` comment naming the ceiling.
- Checks before each commit: `cd backend && gofmt -l . && go vet ./...`. DB tests need Docker running.
- Commits end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Decisions made in this plan

- **"Played on a day"** (for active = 3+ of the last 7 days) is "earned at least one turf point that Amsterdam calendar day", read from `turf_points`. Presence only pays while keys are pressed, so it tracks real play. A Pib who plays all day on maps with no zone does not count; acceptable.
- **Strength inputs** (badges, top level, side, game) are kept by turf in its own `turf_pibs` table, upserted by `Earn`, because turf may not read `progress` (feed's table) and `progress` has no top level. A switch shows up at the Pib's next report.
- **Presence** accumulates active seconds per run in memory (`min(gap, 1 min)` per report while active) and pays one ledger row each time 5 minutes are complete. A brain restart loses under 5 minutes of presence.
- **Late ledger rows** cannot be lost: the tick counts rows `WHERE tick IS NULL AND at < T` and stamps them; a row that commits after its tick ran is counted by the next one.
- **The handicap** lives in memory, recomputed by `Refresh` at brain start and after each tick.
- **`share` with no points** is 0 (and `holder` null).

## Files

| File | Responsibility |
| --- | --- |
| `backend/migrations/0006_turf.sql` | `turf_points`, `ticks`, `zone_days`, `weeks`, `turf_pibs` |
| `backend/internal/turf/rules.go` | Pure rules: tick times, holder, home ground, handicap, what an event is worth |
| `backend/internal/turf/rules_test.go` | Their unit tests (no Docker) |
| `backend/internal/turf/turf.go` | `Service`, `New`, `Earn`, presence |
| `backend/internal/turf/strength.go` | members, `Strength`, `Refresh`, `Handicaps` |
| `backend/internal/turf/tick.go` | `RunDue`, the tick, `Loop` |
| `backend/internal/turf/views.go` | `Map`, `Zone`, `Team`, `Today` and their JSON types |
| `backend/internal/turf/http.go` | `Handlers` |
| `backend/internal/turf/turf_test.go` | DB tests: Earn, presence, strength, tick, handlers |
| `backend/internal/app/brain.go` | wiring, recorder |
| `backend/internal/app/routes.go` | four routes |
| `backend/internal/arch_test.go` | turf's rule |
| `docs/architecture.md` | turf's row |

---

### Task 1: Pure rules

**Files:**
- Create: `backend/internal/turf/rules.go`
- Test: `backend/internal/turf/rules_test.go`

**Interfaces:**
- Consumes: `gen3.Zones`, `gen3.Zone{ID, Name, Sea}`, `gen3.Event{Kind, Data}`, `runs.Side`, `runs.Magma`, `runs.Aqua`.
- Produces (package-internal unless capitalised): `Cap = 60.0`, `LastTick(now) time.Time`, `NextTick(t) time.Time`, `weekStart(now)`, `holder(magma, aqua float64, prev runs.Side) runs.Side`, `home(side, sea) float64`, `handicap(mine, theirs float64) float64`, `round1`, `other(side)`, `worth(e) (source string, base float64, toOther bool, ok bool)`, `num(any) float64`, `zones map[string]gen3.Zone`, `amsterdam *time.Location`, constants `presenceCap`, `decay`, `presenceEvery`, `presenceGap`.

- [ ] **Step 1: Write the failing test**

`backend/internal/turf/rules_test.go`:

```go
package turf

import (
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func ams(y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, amsterdam)
}

func TestTickTimes(t *testing.T) {
	if got := LastTick(ams(2026, 12, 7, 19, 59)); !got.Equal(ams(2026, 12, 6, 20, 0)) {
		t.Errorf("before 20:00 = %v", got)
	}
	if got := LastTick(ams(2026, 12, 7, 20, 0)); !got.Equal(ams(2026, 12, 7, 20, 0)) {
		t.Errorf("at 20:00 = %v", got)
	}
	// Summer time starts 28 March 2027: that day is 23 hours long.
	if got := NextTick(ams(2027, 3, 27, 20, 0)); !got.Equal(ams(2027, 3, 28, 20, 0)) || got.Sub(ams(2027, 3, 27, 20, 0)) != 23*time.Hour {
		t.Errorf("over DST = %v", got)
	}
	// 6 Dec 2026 is a Sunday: the week starts at its tick.
	if got := weekStart(ams(2026, 12, 7, 12, 0)); !got.Equal(ams(2026, 12, 6, 20, 0)) {
		t.Errorf("week start = %v", got)
	}
	if got := weekStart(ams(2026, 12, 6, 19, 0)); !got.Equal(ams(2026, 11, 29, 20, 0)) {
		t.Errorf("week start before Sunday's tick = %v", got)
	}
}

func TestRules(t *testing.T) {
	if holder(2, 1, "") != runs.Magma || holder(1, 2, runs.Magma) != runs.Aqua || holder(1, 1, runs.Aqua) != runs.Aqua || holder(0, 0, "") != "" {
		t.Error("holder")
	}
	if home(runs.Magma, false) != 1.15 || home(runs.Aqua, true) != 1.3 || home(runs.Magma, true) != 1 || home(runs.Aqua, false) != 1 {
		t.Error("home")
	}
	if handicap(100, 50) != 0.8 || handicap(50, 100) != 1.25 || handicap(100, 110) != 1.1 || handicap(0, 0) != 1 {
		t.Error("handicap")
	}
	if round1(2*1.15) != 2.3 {
		t.Error("round1")
	}
	for _, c := range []struct {
		e       gen3.Event
		source  string
		base    float64
		toOther bool
	}{
		{gen3.Event{Kind: "catch_any", Data: map[string]any{"n": 3}}, "catch", 3, false},
		{gen3.Event{Kind: "catch_any", Data: map[string]any{"n": 2.0}}, "catch", 2, false}, // over the worker link numbers are float64
		{gen3.Event{Kind: "trainer", Data: map[string]any{"trainer": 7}}, "trainer", 2, false},
		{gen3.Event{Kind: "badge", Data: map[string]any{"badge": 1}}, "badge", 10, false},
		{gen3.Event{Kind: "blackout", Data: map[string]any{}}, "blackout", 1, true},
	} {
		source, base, toOther, ok := worth(c.e)
		if !ok || source != c.source || base != c.base || toOther != c.toOther {
			t.Errorf("worth(%v) = %s %v %v %v", c.e, source, base, toOther, ok)
		}
	}
	if _, _, _, ok := worth(gen3.Event{Kind: "level"}); ok {
		t.Error("level pays")
	}
	if len(zones) != 50 {
		t.Errorf("zones = %d", len(zones))
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/turf/`
Expected: FAIL, build errors (`undefined: amsterdam`, `LastTick`, ...).

- [ ] **Step 3: Write minimal implementation**

`backend/internal/turf/rules.go`:

```go
package turf

import (
	"math"
	"time"
	_ "time/tzdata" // the brain's image has no zoneinfo

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

const (
	Cap           = 60.0 // base points a Pib earns a day
	presenceCap   = 30.0 // of which presence, at most
	decay         = 0.85 // each zone's points at every tick
	presenceEvery = 5 * time.Minute
	presenceGap   = time.Minute // the most one report adds to a run's active time
)

var amsterdam = func() *time.Location {
	l, err := time.LoadLocation("Europe/Amsterdam")
	if err != nil {
		panic(err)
	}
	return l
}()

// zones is gen3.Zones by id.
var zones = func() map[string]gen3.Zone {
	m := map[string]gen3.Zone{}
	for _, z := range gen3.Zones {
		m[z.ID] = z
	}
	return m
}()

func at20(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 20, 0, 0, 0, amsterdam) }

// LastTick is the latest 20:00 Amsterdam at or before now.
func LastTick(now time.Time) time.Time {
	y, m, d := now.In(amsterdam).Date()
	if t := at20(y, m, d); !t.After(now) {
		return t
	}
	return at20(y, m, d-1)
}

// NextTick is the tick the day after t's.
func NextTick(t time.Time) time.Time {
	y, m, d := t.In(amsterdam).Date()
	return at20(y, m, d+1)
}

// weekStart is the last Sunday tick at or before now: the week runs Sunday tick to Sunday tick.
func weekStart(now time.Time) time.Time {
	t := LastTick(now)
	for t.In(amsterdam).Weekday() != time.Sunday {
		y, m, d := t.In(amsterdam).Date()
		t = at20(y, m, d-1)
	}
	return t
}

// holder is who holds a zone after a tick. 55%+ holds and 45–55% goes to the side with more
// points, so: more points holds, a tie keeps the holder ("" = nobody, until someone scores).
func holder(magma, aqua float64, prev runs.Side) runs.Side {
	switch {
	case magma > aqua:
		return runs.Magma
	case aqua > magma:
		return runs.Aqua
	}
	return prev
}

// home is the home-ground bonus: Magma on land, Aqua on sea.
func home(side runs.Side, sea bool) float64 {
	switch {
	case side == runs.Magma && !sea:
		return 1.15
	case side == runs.Aqua && sea:
		return 1.3
	}
	return 1
}

// handicap is what a side's points are multiplied by: the weaker side's count more.
func handicap(mine, theirs float64) float64 {
	return min(max(max(theirs, 1)/max(mine, 1), 0.8), 1.25)
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }

func other(s runs.Side) runs.Side {
	if s == runs.Magma {
		return runs.Aqua
	}
	return runs.Magma
}

// worth is what an event pays: its ledger source, base points, and whether they go to the other side.
func worth(e gen3.Event) (source string, base float64, toOther bool, ok bool) {
	switch e.Kind {
	case "catch_any":
		return "catch", num(e.Data["n"]), false, true
	case "trainer":
		return "trainer", 2, false, true
	case "badge":
		return "badge", 10, false, true
	case "blackout":
		return "blackout", 1, true, true
	}
	return "", 0, false, false
}

// num reads an event number: Go ints in the brain's own worker, float64 after the worker link's JSON.
func num(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case uint32:
		return float64(n)
	case uint8:
		return float64(n)
	}
	return 0
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd backend && go test -count=1 ./internal/turf/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd backend && gofmt -l . && go vet ./internal/turf/
git add internal/turf/rules.go internal/turf/rules_test.go
git commit -m "feat(turf): tick times and point rules

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 2: Migration, Service and Earn

**Files:**
- Create: `backend/migrations/0006_turf.sql`
- Create: `backend/internal/turf/turf.go`
- Create: `backend/internal/turf/strength.go` (only `handicapOf` and the handicap state here; Task 3 adds the rest)
- Test: `backend/internal/turf/turf_test.go`

**Interfaces:**
- Consumes: `runs.Service.ByID(ctx, runID) (runs.Run, error)` (Run has `ID, PibID, Game carts.Game, Side`; runs are one per Pib per game, migration 0005 adds `runs.game` and `runs.active` default true), `runs.New(db, carts, pibs)`, `gen3.Event{Kind, Data}` (`Data["n"]`, `Data["trainer"]`, `Data["badge"]`; float64 after the worker link; the `blackout` event arrives with the snapshot of the map where the party fell), `gen3.ZoneOf(g gen3.Game, group, num int8) (string, bool)`, `gen3.BadgeTown(badge int) string`, `gen3.Snapshot{Badges uint8, TopLevel uint8, MapGroup, MapNum int8}`.
- Produces: `turf.New(db *pgxpool.Pool, r *runs.Service, p *pibs.Service) *Service`; exported fields `Now func() time.Time`, `ZoneOf func(gen3.Game, int8, int8) (string, bool)` (tests override); `(*Service).Earn(ctx, runID int64, snap gen3.Snapshot, events []gen3.Event, active bool) ([]Earning, error)`; `type Earning struct{ Pib int64; Zone, ZoneName string; Points float64 }`; `(*Service).Today(ctx, pib int64) (float64, error)` (base points used since the last tick).

- [ ] **Step 1: Write the failing test**

`backend/internal/turf/turf_test.go`:

```go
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
	trainer := []gen3.Event{{Kind: "trainer", Data: map[string]any{"trainer": 7}}}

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

	// The day's cap: 60 base points, 13 already used, so 100 catches pay 47.
	if _, err := s.Earn(ctx, run, snap, []gen3.Event{{Kind: "catch_any", Data: map[string]any{"n": 100}}}, false); err != nil {
		t.Fatal(err)
	}
	if used, err := s.Today(ctx, pib); err != nil || used != 60 {
		t.Fatalf("today = %v %v", used, err)
	}
	if got, err := s.Earn(ctx, run, snap, trainer, false); err != nil || len(got) != 0 {
		t.Fatalf("past the cap = %+v %v", got, err)
	}

	// 20:00 starts a new day.
	now = ams(2026, 12, 7, 20, 1)
	if got, err := s.Earn(ctx, run, snap, trainer, false); err != nil || len(got) != 1 {
		t.Fatalf("next day = %+v %v", got, err)
	}

	// A map with no zone pays nothing but a badge.
	s.ZoneOf = func(gen3.Game, int8, int8) (string, bool) { return "", false }
	if got, err := s.Earn(ctx, run, snap, trainer, false); err != nil || len(got) != 0 {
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 -run 'TestEarn|TestPresence' ./internal/turf/`
Expected: FAIL, build errors (`undefined: turf.New`, ...).

- [ ] **Step 3: Write the migration**

`backend/migrations/0006_turf.sql`:

```sql
-- Every point earned in a zone, one row per earning (append-only). tick: the daily tick that counted
-- it, NULL until then (a row that commits after its tick ran is counted by the next one).
CREATE TABLE turf_points (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pib_id     bigint NOT NULL REFERENCES pibs (id),
    run_id     bigint NOT NULL REFERENCES runs (id),
    side       text NOT NULL CHECK (side IN ('magma', 'aqua')),
    zone       text NOT NULL,
    source     text NOT NULL,
    base       double precision NOT NULL,
    multiplier double precision NOT NULL,
    points     double precision NOT NULL,
    at         timestamptz NOT NULL DEFAULT now(),
    tick       timestamptz
);
CREATE INDEX turf_points_untallied ON turf_points (at) WHERE tick IS NULL;
CREATE INDEX turf_points_pib ON turf_points (pib_id, at);
CREATE INDEX turf_points_zone ON turf_points (zone, at);

-- One row per daily tick that ran: a tick never runs twice.
CREATE TABLE ticks (
    at     timestamptz PRIMARY KEY,
    ran_at timestamptz NOT NULL DEFAULT now()
);

-- Each zone after each tick: points per side (decayed, then the day's added) and who holds it.
CREATE TABLE zone_days (
    zone   text NOT NULL,
    tick   timestamptz NOT NULL REFERENCES ticks (at),
    magma  double precision NOT NULL,
    aqua   double precision NOT NULL,
    holder text CHECK (holder IN ('magma', 'aqua')),
    PRIMARY KEY (zone, tick)
);

-- Each Sunday tick: zones held per side and the week's winner (NULL: a draw).
CREATE TABLE weeks (
    tick   timestamptz PRIMARY KEY REFERENCES ticks (at),
    magma  int NOT NULL,
    aqua   int NOT NULL,
    winner text CHECK (winner IN ('magma', 'aqua'))
);

-- Each Pib's latest report, for strength: side, game, badges and top party level.
CREATE TABLE turf_pibs (
    pib_id     bigint PRIMARY KEY REFERENCES pibs (id),
    run_id     bigint NOT NULL REFERENCES runs (id),
    side       text NOT NULL CHECK (side IN ('magma', 'aqua')),
    game       text NOT NULL,
    badges     int NOT NULL,
    top_level  int NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);
```

- [ ] **Step 4: Write the Service and Earn**

`backend/internal/turf/turf.go`:

```go
// Package turf owns the war over Hoenn: points earned in each zone (a ledger), the daily tick that
// decays them and decides who holds what, and each side's strength and the handicap it sets.
package turf

import (
	"context"
	"fmt"
	"log/slog"
	"math/bits"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Earning is points a Pib earned for their own side, for a toast.
type Earning struct {
	Pib      int64
	Zone     string
	ZoneName string
	Points   float64
}

type Service struct {
	db   *pgxpool.Pool
	runs *runs.Service
	pibs *pibs.Service

	Now    func() time.Time                                   // tests set a fixed clock
	ZoneOf func(g gen3.Game, group, num int8) (string, bool) // tests set a fixed zone

	mu       sync.Mutex
	handicap map[runs.Side]float64
	presence map[int64]*presence // by run
	unknown  sync.Map            // maps with no zone, already logged
}

// presence is a run's active time not paid yet. ponytail: in memory, a restart loses under 5 minutes.
type presence struct {
	last time.Time
	secs float64
}

func New(db *pgxpool.Pool, r *runs.Service, p *pibs.Service) *Service {
	return &Service{db: db, runs: r, pibs: p, Now: time.Now, ZoneOf: gen3.ZoneOf,
		handicap: map[runs.Side]float64{runs.Magma: 1, runs.Aqua: 1}, presence: map[int64]*presence{}}
}

type pay struct {
	source, zone string
	base         float64
	side         runs.Side
}

// Earn pays a run's report: its events, and presence for its active time. Points past the day's
// cap are dropped. It returns what the Pib earned for their own side. Reports of one run must not
// be earned concurrently (the brain's recorder is one goroutine).
func (s *Service) Earn(ctx context.Context, runID int64, snap gen3.Snapshot, events []gen3.Event, active bool) ([]Earning, error) {
	r, err := s.runs.ByID(ctx, runID)
	if err != nil {
		return nil, fmt.Errorf("earn: %w", err)
	}
	now := s.Now()
	if _, err := s.db.Exec(ctx, `INSERT INTO turf_pibs (pib_id, run_id, side, game, badges, top_level) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (pib_id) DO UPDATE SET run_id = EXCLUDED.run_id, side = EXCLUDED.side, game = EXCLUDED.game,
			badges = EXCLUDED.badges, top_level = EXCLUDED.top_level, updated_at = now()
		WHERE (turf_pibs.run_id, turf_pibs.side, turf_pibs.badges, turf_pibs.top_level) IS DISTINCT FROM
			(EXCLUDED.run_id, EXCLUDED.side, EXCLUDED.badges, EXCLUDED.top_level)`,
		r.PibID, r.ID, r.Side, string(r.Game), bits.OnesCount8(snap.Badges), int(snap.TopLevel)); err != nil {
		return nil, fmt.Errorf("earn: %w", err)
	}

	game := gen3.Game(r.Game)
	here, known := s.ZoneOf(game, snap.MapGroup, snap.MapNum)
	if !known {
		if _, logged := s.unknown.LoadOrStore(fmt.Sprint(game, snap.MapGroup, snap.MapNum), true); !logged {
			slog.Warn("map has no zone", "game", game, "group", snap.MapGroup, "num", snap.MapNum)
		}
	}
	var pays []pay
	for _, e := range events {
		source, base, toOther, ok := worth(e)
		if !ok {
			continue
		}
		zone := here
		if e.Kind == "badge" {
			zone = gen3.BadgeTown(int(num(e.Data["badge"])))
		} else if !known {
			continue
		}
		side := r.Side
		if toOther {
			side = other(side)
		}
		pays = append(pays, pay{source, zone, base, side})
	}
	if s.present(runID, now, active) && known {
		pays = append(pays, pay{"presence", here, 0.5 * float64(snap.TopLevel) / 25, r.Side})
	}
	if len(pays) == 0 {
		return nil, nil
	}

	var out []Earning
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		out = nil
		var used, usedPresence float64
		if err := tx.QueryRow(ctx, `SELECT coalesce(sum(base), 0), coalesce(sum(base) FILTER (WHERE source = 'presence'), 0)
			FROM turf_points WHERE pib_id = $1 AND at >= $2`, r.PibID, LastTick(now)).Scan(&used, &usedPresence); err != nil {
			return err
		}
		for _, p := range pays {
			b := min(p.base, Cap-used)
			if p.source == "presence" {
				b = min(b, presenceCap-usedPresence)
				usedPresence += max(b, 0)
			}
			if b <= 0 {
				continue
			}
			used += b
			z := zones[p.zone]
			mult := home(p.side, z.Sea) * s.handicapOf(p.side)
			pts := round1(b * mult)
			if _, err := tx.Exec(ctx, `INSERT INTO turf_points (pib_id, run_id, side, zone, source, base, multiplier, points, at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, r.PibID, r.ID, p.side, p.zone, p.source, b, mult, pts, now); err != nil {
				return err
			}
			if p.side == r.Side {
				out = append(out, Earning{Pib: r.PibID, Zone: p.zone, ZoneName: z.Name, Points: pts})
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("earn: %w", err)
	}
	return out, nil
}

// present adds a report's active time to its run and says whether that completed 5 active minutes.
// One report adds at most a minute, so a console that was away does not pay for the gap.
func (s *Service) present(run int64, now time.Time, active bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.presence[run]
	if p == nil {
		p = &presence{}
		s.presence[run] = p
	}
	if active && !p.last.IsZero() {
		p.secs += max(min(now.Sub(p.last), presenceGap), 0).Seconds()
	}
	p.last = now
	if p.secs < presenceEvery.Seconds() {
		return false
	}
	p.secs -= presenceEvery.Seconds()
	return true
}

// Today is the base points the Pib used of the day's cap.
func (s *Service) Today(ctx context.Context, pib int64) (float64, error) {
	var used float64
	err := s.db.QueryRow(ctx, "SELECT coalesce(sum(base), 0) FROM turf_points WHERE pib_id = $1 AND at >= $2",
		pib, LastTick(s.Now())).Scan(&used)
	return round1(used), err
}
```

`backend/internal/turf/strength.go` (Task 3 completes it):

```go
package turf

import "github.com/tomassirio/PPPPv3/backend/internal/runs"

func (s *Service) handicapOf(side runs.Side) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.handicap[side]
}
```

- [ ] **Step 5: Run test to verify it passes**

Run: `cd backend && go test -count=1 -run 'TestEarn|TestPresence|TestRules|TestTickTimes' ./internal/turf/`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
cd backend && gofmt -l . && go vet ./internal/turf/
git add migrations/0006_turf.sql internal/turf/
git commit -m "feat(turf): points ledger, Earn with cap, multipliers and presence

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 3: Strength and handicap

**Files:**
- Modify: `backend/internal/turf/strength.go`
- Test: `backend/internal/turf/turf_test.go` (append)

**Interfaces:**
- Consumes: `pibs.Service.V2Scores(ctx) (map[int64]int, error)`; the `pibs.v2_trainer_score` column (plan B).
- Produces: `(*Service).Strength(ctx) (map[runs.Side]float64, error)` — matches `runs.Service.Strength`'s field type; `(*Service).Refresh(ctx) error`; `(*Service).Handicaps() map[runs.Side]float64`; internal `members(ctx) ([]member, error)`, `sum([]member) map[runs.Side]float64`, `type member struct{ Pib int64; Side runs.Side; Game string; Strength float64; Active bool }`.

- [ ] **Step 1: Write the failing test** (append to `turf_test.go`)

```go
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
	// Reports: Cami 8 badges, top level 60; Tuvi no badges, level 5.
	if _, err := s.Earn(ctx, rm, gen3.Snapshot{Badges: 0xFF, TopLevel: 60}, nil, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Earn(ctx, ra, gen3.Snapshot{TopLevel: 5}, nil, false); err != nil {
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
	if err != nil || st[runs.Magma] != 190 || st[runs.Aqua] != 1 { // 8×10 + 60 + 50 × 100/100; Aqua floored at 1
		t.Fatalf("strength = %v %v", st, err)
	}
	// A third day makes Tuvi active: 0 + 5 + 50 × 50/100.
	add(t, db, pa, ra, runs.Aqua, "route-101", 1, now.Add(-time.Hour))
	if st, err = s.Strength(ctx); err != nil || st[runs.Aqua] != 30 {
		t.Fatalf("strength = %v %v", st, err)
	}
	if err := s.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	if h := s.Handicaps(); h[runs.Magma] != 0.8 || h[runs.Aqua] != 1.25 {
		t.Fatalf("handicaps = %v", h)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 -run TestStrength ./internal/turf/`
Expected: FAIL, `s.Strength undefined`.

- [ ] **Step 3: Write the implementation** (replace `strength.go`)

```go
package turf

import (
	"context"
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

type member struct {
	Pib      int64
	Side     runs.Side
	Game     string
	Strength float64
	Active   bool
}

// members is every Pib who has reported, with their strength (badges × 10 + top party level +
// 50 × v2 Trainer Score ÷ the best one) and whether they are active: they earned points on 3 or
// more of the last 7 Amsterdam days.
func (s *Service) members(ctx context.Context) ([]member, error) {
	v2, err := s.pibs.V2Scores(ctx)
	if err != nil {
		return nil, err
	}
	best := 0
	for _, v := range v2 {
		best = max(best, v)
	}
	rows, err := s.db.Query(ctx, `SELECT p.pib_id, p.side, p.game, p.badges, p.top_level,
			(SELECT count(DISTINCT (t.at AT TIME ZONE 'Europe/Amsterdam')::date) FROM turf_points t
			 WHERE t.pib_id = p.pib_id AND t.at > $1) >= 3
		FROM turf_pibs p ORDER BY p.pib_id`, s.Now().Add(-7*24*time.Hour))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (member, error) {
		var m member
		var badges, top int
		err := row.Scan(&m.Pib, &m.Side, &m.Game, &badges, &top, &m.Active)
		m.Strength = float64(badges*10 + top)
		if best > 0 {
			m.Strength += 50 * float64(v2[m.Pib]) / float64(best)
		}
		return m, err
	})
}

// sum is each side's strength: its active Pibs' strength added up, at least 1 (so an empty side
// is not "15% stronger" than another empty one, and the handicap never divides by 0).
func sum(ms []member) map[runs.Side]float64 {
	st := map[runs.Side]float64{runs.Magma: 0, runs.Aqua: 0}
	for _, m := range ms {
		if m.Active {
			st[m.Side] += m.Strength
		}
	}
	for side, v := range st {
		st[side] = max(v, 1)
	}
	return st
}

// Strength is each side's strength (at least 1); runs' side guard asks for it.
func (s *Service) Strength(ctx context.Context) (map[runs.Side]float64, error) {
	ms, err := s.members(ctx)
	if err != nil {
		return nil, fmt.Errorf("strength: %w", err)
	}
	return sum(ms), nil
}

// Refresh recomputes the handicap from the sides' strength now. The tick calls it, and the brain on
// start. ponytail: held in memory, so a restart recomputes it from now rather than the last tick.
func (s *Service) Refresh(ctx context.Context) error {
	st, err := s.Strength(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handicap = map[runs.Side]float64{
		runs.Magma: handicap(st[runs.Magma], st[runs.Aqua]),
		runs.Aqua:  handicap(st[runs.Aqua], st[runs.Magma]),
	}
	return nil
}

// Handicaps is what each side's points are multiplied by until the next tick.
func (s *Service) Handicaps() map[runs.Side]float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.handicap)
}

func (s *Service) handicapOf(side runs.Side) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.handicap[side]
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd backend && go test -count=1 ./internal/turf/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd backend && gofmt -l . && go vet ./internal/turf/
git add internal/turf/
git commit -m "feat(turf): strength of each side and the handicap

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 4: The daily tick

**Files:**
- Create: `backend/internal/turf/tick.go`
- Test: `backend/internal/turf/turf_test.go` (append)

**Interfaces:**
- Consumes: `LastTick`, `NextTick`, `holder`, `decay`, `amsterdam` (Task 1), `Refresh` (Task 3).
- Produces: `(*Service).RunDue(ctx) error`, `(*Service).Loop(ctx)`, internal `type tally struct{ magma, aqua float64; holder runs.Side }` with `add(side, points)`.

- [ ] **Step 1: Write the failing test** (append)

```go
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
	tue := ams(2026, 12, 1, 20, 0) // a Tuesday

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
	wed := ams(2026, 12, 2, 20, 0)
	add(t, db, pa, ra, runs.Aqua, "route-101", 17, wed.Add(-time.Hour))
	runAt(wed.Add(time.Minute))
	if m, a, h := day("route-101", wed); m != 34 || a != 34 || h != "magma" {
		t.Fatalf("day 2 = %v %v %q", m, a, h)
	}

	// The brain is down Thursday to Sunday: the four missed ticks run in order on Sunday evening.
	add(t, db, pa, ra, runs.Aqua, "route-101", 100, ams(2026, 12, 3, 12, 0))
	sun := ams(2026, 12, 6, 20, 0)
	runAt(sun.Add(time.Minute))
	if n := ticks(); n != 6 {
		t.Fatalf("ticks = %d", n)
	}
	if _, _, h := day("route-101", ams(2026, 12, 3, 20, 0)); h != "aqua" {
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 -run TestTick$ ./internal/turf/`
Expected: FAIL, `s.RunDue undefined`.

- [ ] **Step 3: Write the implementation**

`backend/internal/turf/tick.go`:

```go
package turf

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// tally is one zone's points per side and its holder.
type tally struct {
	magma, aqua float64
	holder      runs.Side
}

func (t *tally) add(side runs.Side, points float64) {
	if side == runs.Magma {
		t.magma += points
	} else {
		t.aqua += points
	}
}

// RunDue runs every daily tick that is due, oldest first (the first ever is the latest 20:00), then
// refreshes the handicap.
func (s *Service) RunDue(ctx context.Context) error {
	now, ran := s.Now(), false
	for {
		var last *time.Time
		if err := s.db.QueryRow(ctx, "SELECT max(at) FROM ticks").Scan(&last); err != nil {
			return fmt.Errorf("tick: %w", err)
		}
		next := LastTick(now)
		if last != nil {
			next = NextTick(*last)
		}
		if next.After(now) {
			break
		}
		if err := s.tick(ctx, next); err != nil {
			return fmt.Errorf("tick %s: %w", next, err)
		}
		ran = true
	}
	if ran {
		return s.Refresh(ctx)
	}
	return nil
}

// tick decays every zone, adds the ledger rows no tick has counted yet, decides holders and, on
// Sunday, the week. All in one transaction with its ticks row, so it runs once.
func (s *Service) tick(ctx context.Context, at time.Time) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "INSERT INTO ticks (at) VALUES ($1) ON CONFLICT DO NOTHING", at)
		if err != nil || tag.RowsAffected() == 0 {
			return err // already ran
		}
		z := map[string]*tally{}
		for _, zone := range gen3.Zones {
			z[zone.ID] = &tally{}
		}
		var id string
		var m, a, p float64
		var h, side runs.Side
		rows, err := tx.Query(ctx, `SELECT zone, magma, aqua, coalesce(holder, '') FROM zone_days
			WHERE tick = (SELECT max(at) FROM ticks WHERE at < $1)`, at)
		if err != nil {
			return err
		}
		if _, err := pgx.ForEachRow(rows, []any{&id, &m, &a, &h}, func() error {
			if t := z[id]; t != nil {
				*t = tally{m * decay, a * decay, h}
			}
			return nil
		}); err != nil {
			return err
		}
		rows, err = tx.Query(ctx, "UPDATE turf_points SET tick = $1 WHERE tick IS NULL AND at < $1 RETURNING zone, side, points", at)
		if err != nil {
			return err
		}
		if _, err := pgx.ForEachRow(rows, []any{&id, &side, &p}, func() error {
			if t := z[id]; t != nil {
				t.add(side, p)
			}
			return nil
		}); err != nil {
			return err
		}
		held := map[runs.Side]int{}
		for id, t := range z {
			t.holder = holder(t.magma, t.aqua, t.holder)
			if t.holder != "" {
				held[t.holder]++
			}
			if _, err := tx.Exec(ctx, "INSERT INTO zone_days (zone, tick, magma, aqua, holder) VALUES ($1, $2, $3, $4, $5)",
				id, at, t.magma, t.aqua, sideOrNil(t.holder)); err != nil {
				return err
			}
		}
		if at.In(amsterdam).Weekday() != time.Sunday {
			return nil
		}
		var winner runs.Side
		switch {
		case held[runs.Magma] > held[runs.Aqua]:
			winner = runs.Magma
		case held[runs.Aqua] > held[runs.Magma]:
			winner = runs.Aqua
		}
		_, err = tx.Exec(ctx, "INSERT INTO weeks (tick, magma, aqua, winner) VALUES ($1, $2, $3, $4)",
			at, held[runs.Magma], held[runs.Aqua], sideOrNil(winner))
		return err
	})
}

// sideOrNil is a side as JSON/SQL: null for nobody.
func sideOrNil(s runs.Side) *string {
	if s == "" {
		return nil
	}
	v := string(s)
	return &v
}

// Loop runs due ticks now and then every minute until ctx ends.
func (s *Service) Loop(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		if err := s.RunDue(ctx); err != nil {
			slog.Error("turf tick", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd backend && go test -count=1 ./internal/turf/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd backend && gofmt -l . && go vet ./internal/turf/
git add internal/turf/
git commit -m "feat(turf): the daily tick: decay, holders, the week

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 5: Reads and HTTP handlers

**Files:**
- Create: `backend/internal/turf/views.go`
- Create: `backend/internal/turf/http.go`
- Test: `backend/internal/turf/turf_test.go` (append)

**Interfaces:**
- Consumes: `pibs.Service.ByID(ctx, id) (pibs.Pib, error)` (Pib has `Name`, `DefectedAt *time.Time`), `runs.Service.Current(ctx, pib) (runs.Run, error)`, `runs.ErrNoRun`, `runs.Closed(mine, theirs float64) bool`, `members`, `sum`, `Handicaps`, `tally`, `sideOrNil`, `weekStart`.
- Produces: `(*Service).Map(ctx) (Map, error)`, `(*Service).Zone(ctx, id) (ZonePage, error)`, `(*Service).Team(ctx, side) (Team, error)`, `turf.ErrNoZone`, `turf.Handlers{S *Service; PibOf func(context.Context) int64}` with `Map`, `Zone` (path value `id`), `Team`, `Today`. JSON exactly as the C→D contract.

- [ ] **Step 1: Write the failing test** (append; add `"fmt"`, `"net/http"`, `"net/http/httptest"`, `"strings"` to the imports)

```go
func TestHandlers(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	pib, run := player(t, db, "cami", runs.Magma)
	now := ams(2026, 12, 7, 21, 0) // a Monday, after the tick
	s.Now = func() time.Time { return now }
	s.ZoneOf = func(gen3.Game, int8, int8) (string, bool) { return "", false }
	add(t, db, pib, run, runs.Magma, "route-101", 10, ams(2026, 12, 7, 19, 0))
	if err := s.RunDue(ctx); err != nil {
		t.Fatal(err)
	}
	add(t, db, pib, run, runs.Magma, "route-101", 2, now) // since the tick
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
			`{"id":"route-101","name":"Route 101","sea":false,"magma":12,"aqua":0,"share":1,"holder":"magma","contested":false}`,
			`"held":{"aqua":0,"magma":1}`, `"weeks":{"magma":0,"aqua":0,"draw":0}`, `"nextTick":"2026-12-08T20:00:00+01:00"`}},
		{"zone", h.Zone, "route-101", 200, []string{
			fmt.Sprintf(`"top":[{"pib":%d,"name":"cami","side":"magma","points":12}]`, pib),
			`"days":[{"tick":"2026-12-07T20:00:00+01:00","share":1,"holder":"magma"}]`, `"source":"test"`}},
		{"no zone", h.Zone, "nowhere", 404, []string{`"error"`}},
		{"team", h.Team, "", 200, []string{`"side":"magma"`,
			fmt.Sprintf(`"roster":[{"pib":%d,"name":"cami","game":"emerald","strength":5,"active":false,"defector":false}]`, pib),
			`"closed":{"aqua":false,"magma":false}`, `"needYou":[]`}},
		{"today", h.Today, "", 200, []string{`{"cap":60,"used":2}`}},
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
```

Note: `nextTick` and `tick` are marshalled in whatever location `time.Time` carries. Ticks read from Postgres come back in the pool's session time zone; if the assertion's offset differs (UTC), compare against `"2026-12-08T19:00:00Z"` instead — do not change the code to force a zone, the frontend parses either.

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 -run TestHandlers ./internal/turf/`
Expected: FAIL, `turf.Handlers undefined`.

- [ ] **Step 3: Write `views.go`**

```go
package turf

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

var ErrNoZone = errors.New("no such zone")

type ZoneView struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Sea       bool    `json:"sea"`
	Magma     float64 `json:"magma"`
	Aqua      float64 `json:"aqua"`
	Share     float64 `json:"share"` // Magma's, 0–1; 0 with no points
	Holder    *string `json:"holder"`
	Contested bool    `json:"contested"`
}

type Weeks struct {
	Magma int `json:"magma"`
	Aqua  int `json:"aqua"`
	Draw  int `json:"draw"`
}

type Map struct {
	Zones    []ZoneView        `json:"zones"`
	Held     map[runs.Side]int `json:"held"`
	Weeks    Weeks             `json:"weeks"`
	NextTick time.Time         `json:"nextTick"`
}

type Day struct {
	Tick   time.Time `json:"tick"`
	Share  float64   `json:"share"`
	Holder *string   `json:"holder"`
}

type Top struct {
	Pib    int64     `json:"pib"`
	Name   string    `json:"name"`
	Side   runs.Side `json:"side"`
	Points float64   `json:"points"`
}

type Entry struct {
	Pib    int64     `json:"pib"`
	Name   string    `json:"name"`
	Side   runs.Side `json:"side"`
	Source string    `json:"source"`
	Points float64   `json:"points"`
	At     time.Time `json:"at"`
}

type ZonePage struct {
	Zone ZoneView `json:"zone"`
	Days []Day    `json:"days"` // last 14 ticks, oldest first
	Top  []Top    `json:"top"`  // this week, best first
	Feed []Entry  `json:"feed"` // last 50, newest first
}

type Member struct {
	Pib      int64   `json:"pib"`
	Name     string  `json:"name"`
	Game     string  `json:"game"`
	Strength float64 `json:"strength"`
	Active   bool    `json:"active"`
	Defector bool    `json:"defector"`
}

type Need struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Share float64 `json:"share"`
}

type Team struct {
	Side     runs.Side             `json:"side"`
	Roster   []Member              `json:"roster"`
	Strength map[runs.Side]float64 `json:"strength"`
	Handicap map[runs.Side]float64 `json:"handicap"`
	Closed   map[runs.Side]bool    `json:"closed"`
	NeedYou  []Need                `json:"needYou"`
}

func share(m, a float64) float64 {
	if m+a == 0 {
		return 0
	}
	return math.Round(m/(m+a)*1000) / 1000
}

func view(z gen3.Zone, t *tally) ZoneView {
	v := ZoneView{ID: z.ID, Name: z.Name, Sea: z.Sea, Magma: round1(t.magma), Aqua: round1(t.aqua),
		Share: share(t.magma, t.aqua), Holder: sideOrNil(t.holder)}
	v.Contested = t.magma > 0 && t.aqua > 0 && v.Share >= 0.45 && v.Share <= 0.55
	return v
}

// zonesNow is every zone as the last tick left it, plus what was earned since (not decayed yet).
// Holders change only at ticks.
func (s *Service) zonesNow(ctx context.Context) (map[string]*tally, error) {
	z := map[string]*tally{}
	for _, zone := range gen3.Zones {
		z[zone.ID] = &tally{}
	}
	var id string
	var m, a, p float64
	var h, side runs.Side
	rows, err := s.db.Query(ctx, "SELECT zone, magma, aqua, coalesce(holder, '') FROM zone_days WHERE tick = (SELECT max(at) FROM ticks)")
	if err != nil {
		return nil, err
	}
	if _, err := pgx.ForEachRow(rows, []any{&id, &m, &a, &h}, func() error {
		if t := z[id]; t != nil {
			*t = tally{m, a, h}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	rows, err = s.db.Query(ctx, "SELECT zone, side, sum(points) FROM turf_points WHERE tick IS NULL GROUP BY zone, side")
	if err != nil {
		return nil, err
	}
	_, err = pgx.ForEachRow(rows, []any{&id, &side, &p}, func() error {
		if t := z[id]; t != nil {
			t.add(side, p)
		}
		return nil
	})
	return z, err
}

// Map is the whole of Hoenn: every zone, zones held, weeks won and when the next tick is.
func (s *Service) Map(ctx context.Context) (Map, error) {
	z, err := s.zonesNow(ctx)
	if err != nil {
		return Map{}, fmt.Errorf("turf map: %w", err)
	}
	out := Map{Held: map[runs.Side]int{runs.Magma: 0, runs.Aqua: 0}, NextTick: NextTick(LastTick(s.Now()))}
	for _, zone := range gen3.Zones {
		t := z[zone.ID]
		out.Zones = append(out.Zones, view(zone, t))
		if t.holder != "" {
			out.Held[t.holder]++
		}
	}
	err = s.db.QueryRow(ctx, `SELECT count(*) FILTER (WHERE winner = 'magma'), count(*) FILTER (WHERE winner = 'aqua'),
		count(*) FILTER (WHERE winner IS NULL) FROM weeks`).Scan(&out.Weeks.Magma, &out.Weeks.Aqua, &out.Weeks.Draw)
	if err != nil {
		return Map{}, fmt.Errorf("turf map: %w", err)
	}
	return out, nil
}

// namer looks Pib names up once per call. ponytail: one query per Pib, a batch when lists grow.
func (s *Service) namer(ctx context.Context) func(int64) string {
	seen := map[int64]string{}
	return func(id int64) string {
		if n, ok := seen[id]; ok {
			return n
		}
		p, _ := s.pibs.ByID(ctx, id)
		seen[id] = p.Name
		return p.Name
	}
}

// Zone is one zone's page: its points, the last 14 ticks, this week's top Pibs and its feed.
func (s *Service) Zone(ctx context.Context, id string) (ZonePage, error) {
	zone, ok := zones[id]
	if !ok {
		return ZonePage{}, ErrNoZone
	}
	z, err := s.zonesNow(ctx)
	if err != nil {
		return ZonePage{}, fmt.Errorf("zone: %w", err)
	}
	p := ZonePage{Zone: view(zone, z[id]), Days: []Day{}, Top: []Top{}, Feed: []Entry{}}
	names := s.namer(ctx)

	var tick, at time.Time
	var m, a, pts float64
	var h, side runs.Side
	var pib int64
	var source string
	rows, err := s.db.Query(ctx, "SELECT tick, magma, aqua, coalesce(holder, '') FROM zone_days WHERE zone = $1 ORDER BY tick DESC LIMIT 14", id)
	if err != nil {
		return ZonePage{}, fmt.Errorf("zone: %w", err)
	}
	if _, err := pgx.ForEachRow(rows, []any{&tick, &m, &a, &h}, func() error {
		p.Days = append(p.Days, Day{Tick: tick, Share: share(m, a), Holder: sideOrNil(h)})
		return nil
	}); err != nil {
		return ZonePage{}, fmt.Errorf("zone: %w", err)
	}
	slices.Reverse(p.Days)

	// Blackouts are ink for the enemy, not a Pib's own push: they are not in the top.
	rows, err = s.db.Query(ctx, `SELECT pib_id, side, sum(points) FROM turf_points
		WHERE zone = $1 AND at >= $2 AND source <> 'blackout'
		GROUP BY pib_id, side ORDER BY sum(points) DESC LIMIT 10`, id, weekStart(s.Now()))
	if err != nil {
		return ZonePage{}, fmt.Errorf("zone: %w", err)
	}
	if _, err := pgx.ForEachRow(rows, []any{&pib, &side, &pts}, func() error {
		p.Top = append(p.Top, Top{Pib: pib, Name: names(pib), Side: side, Points: round1(pts)})
		return nil
	}); err != nil {
		return ZonePage{}, fmt.Errorf("zone: %w", err)
	}

	rows, err = s.db.Query(ctx, "SELECT pib_id, side, source, points, at FROM turf_points WHERE zone = $1 ORDER BY at DESC, id DESC LIMIT 50", id)
	if err != nil {
		return ZonePage{}, fmt.Errorf("zone: %w", err)
	}
	if _, err := pgx.ForEachRow(rows, []any{&pib, &side, &source, &pts, &at}, func() error {
		p.Feed = append(p.Feed, Entry{Pib: pib, Name: names(pib), Side: side, Source: source, Points: pts, At: at})
		return nil
	}); err != nil {
		return ZonePage{}, fmt.Errorf("zone: %w", err)
	}
	return p, nil
}

// Team is a side's page: its roster, both sides' strength, handicaps, which side is closed, and
// the contested zones where this side is behind.
func (s *Service) Team(ctx context.Context, mine runs.Side) (Team, error) {
	ms, err := s.members(ctx)
	if err != nil {
		return Team{}, fmt.Errorf("team: %w", err)
	}
	st := sum(ms)
	t := Team{Side: mine, Roster: []Member{}, NeedYou: []Need{}, Handicap: s.Handicaps(),
		Strength: map[runs.Side]float64{runs.Magma: round1(st[runs.Magma]), runs.Aqua: round1(st[runs.Aqua])},
		Closed: map[runs.Side]bool{runs.Magma: runs.Closed(st[runs.Magma], st[runs.Aqua]),
			runs.Aqua: runs.Closed(st[runs.Aqua], st[runs.Magma])}}
	for _, m := range ms {
		if m.Side != mine {
			continue
		}
		p, err := s.pibs.ByID(ctx, m.Pib) // ponytail: one query per teammate, a batch when teams grow
		if err != nil {
			return Team{}, fmt.Errorf("team: %w", err)
		}
		t.Roster = append(t.Roster, Member{Pib: m.Pib, Name: p.Name, Game: m.Game, Strength: round1(m.Strength),
			Active: m.Active, Defector: p.DefectedAt != nil})
	}
	slices.SortFunc(t.Roster, func(a, b Member) int { return cmp.Compare(b.Strength, a.Strength) })

	z, err := s.zonesNow(ctx)
	if err != nil {
		return Team{}, fmt.Errorf("team: %w", err)
	}
	for _, zone := range gen3.Zones {
		v := view(zone, z[zone.ID])
		ours, theirs := v.Magma, v.Aqua
		if mine == runs.Aqua {
			ours, theirs = theirs, ours
		}
		if v.Contested && ours < theirs {
			t.NeedYou = append(t.NeedYou, Need{ID: zone.ID, Name: zone.Name, Share: v.Share})
		}
	}
	return t, nil
}
```

- [ ] **Step 4: Write `http.go`**

```go
package turf

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Handlers serve the turf war. Their URLs and guards are in app/routes.go; PibOf gives the id of
// the Pib making the request.
type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64
}

func (h Handlers) Map(w http.ResponseWriter, r *http.Request) {
	m, err := h.S.Map(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, m)
}

// Zone serves /…/zones/{id}.
func (h Handlers) Zone(w http.ResponseWriter, r *http.Request) {
	p, err := h.S.Zone(r.Context(), r.PathValue("id"))
	if errors.Is(err, ErrNoZone) {
		web.Error(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

// Team is the requesting Pib's side; 404 before they have a run.
func (h Handlers) Team(w http.ResponseWriter, r *http.Request) {
	run, err := h.S.runs.Current(r.Context(), h.PibOf(r.Context()))
	if errors.Is(err, runs.ErrNoRun) {
		web.Error(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	t, err := h.S.Team(r.Context(), run.Side)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, t)
}

// Today is the requesting Pib's base points so far today, against the cap.
func (h Handlers) Today(w http.ResponseWriter, r *http.Request) {
	used, err := h.S.Today(r.Context(), h.PibOf(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, map[string]float64{"used": used, "cap": Cap})
}

func fail(w http.ResponseWriter, err error) {
	slog.Error("turf", "err", err)
	web.Error(w, http.StatusInternalServerError, "something went wrong")
}
```

- [ ] **Step 5: Run test to verify it passes**

Run: `cd backend && go test -count=1 ./internal/turf/`
Expected: PASS. If only the time strings fail on their offset, fix the expected strings (see the note in Step 1).

- [ ] **Step 6: Commit**

```bash
cd backend && gofmt -l . && go vet ./internal/turf/
git add internal/turf/
git commit -m "feat(turf): map, zone, team and today APIs

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 6: Wiring, routes, module rule and docs

**Files:**
- Modify: `backend/internal/app/brain.go` (services block after `runsSvc := runs.New(...)`; `recorder`; the `handlers{...}` literal)
- Modify: `backend/internal/app/routes.go` (`handlers` struct, a "Turf war" block)
- Modify: `backend/internal/arch_test.go` (`rules`)
- Modify: `docs/architecture.md` (module table and the arch_test sentence)

**Interfaces:**
- Consumes: `fleet.Fleet.OnProgress func(runID int64, s gen3.Snapshot, events []gen3.Event, active bool)` and `(*fleet.Fleet).Notify(pib int64, text string)` (plan A; turf only calls it), `runs.Service.Strength` field (plan B), everything above.
- Produces: the running feature.

- [ ] **Step 1: Write the failing check**

Add turf's rule to `backend/internal/arch_test.go`, after the `internal/feed` line:

```go
	{"internal/turf", []string{"internal/platform/", "internal/gen3", "internal/runs", "internal/pibs"}},
```

Run: `cd backend && go test -count=1 ./internal/`
Expected: PASS already (turf imports only those). This guards the rule from now on.

- [ ] **Step 2: Wire the brain**

In `backend/internal/app/brain.go`, add the import `"github.com/tomassirio/PPPPv3/backend/internal/turf"`. Replace

```go
	runsSvc := runs.New(db, cartsSvc, pibsSvc)
	consoles := fleet.New()
	prometheus.MustRegister(consoles.Collectors()...)
	feedSvc := feed.New(db)
	consoles.OnProgress = recorder(ctx, feedSvc)
```

(plans A and B changed some of these lines; replace whatever `runsSvc := ...` through `consoles.OnProgress = ...` lines are there, keeping anything else A or B added between them) with

```go
	runsSvc := runs.New(db, cartsSvc, pibsSvc)
	turfSvc := turf.New(db, runsSvc, pibsSvc)
	runsSvc.Strength = turfSvc.Strength
	if err := turfSvc.Refresh(ctx); err != nil {
		return fmt.Errorf("turf: %w", err)
	}
	go turfSvc.Loop(ctx)
	consoles := fleet.New()
	prometheus.MustRegister(consoles.Collectors()...)
	feedSvc := feed.New(db)
	consoles.OnProgress = recorder(ctx, feedSvc, turfSvc, consoles.Notify)
```

In the `handlers{...}` literal, after the `feed:` entry, add:

```go
		turf: turf.Handlers{S: turfSvc, PibOf: pibOf},
```

Replace the whole `recorder` function with:

```go
// recorder stores progress and pays turf points off the consoles' path: a game never waits on
// Postgres. A full queue drops the update (the next one, at most 30 s later, carries the snapshot;
// its events are lost). Earnings are toasted to the Pib's play sockets.
func recorder(ctx context.Context, f *feed.Service, t *turf.Service, notify func(pib int64, text string)) func(int64, gen3.Snapshot, []gen3.Event, bool) {
	type update struct {
		run    int64
		snap   gen3.Snapshot
		events []gen3.Event
		active bool
	}
	q := make(chan update, 256)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case u := <-q:
				wctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				if err := f.Record(wctx, u.run, u.snap, u.events); err != nil {
					slog.Error("progress not recorded", "run", u.run, "events", len(u.events), "err", err)
				}
				earned, err := t.Earn(wctx, u.run, u.snap, u.events, u.active)
				if err != nil {
					slog.Error("turf points not recorded", "run", u.run, "events", len(u.events), "err", err)
				}
				for _, e := range earned {
					notify(e.Pib, fmt.Sprintf("+%.1f %s", e.Points, e.ZoneName))
				}
				cancel()
			}
		}
	}()
	return func(run int64, snap gen3.Snapshot, events []gen3.Event, active bool) {
		select {
		case q <- update{run, snap, events, active}:
		default:
			slog.Error("progress queue full: update dropped", "run", run, "events", len(events))
		}
	}
}
```

- [ ] **Step 3: Add the routes**

In `backend/internal/app/routes.go`, add the import `"github.com/tomassirio/PPPPv3/backend/internal/turf"`, add `turf turf.Handlers` to the `handlers` struct after `feed`, and after the "Side and game" block add:

```go
	// Turf war
	signedIn("GET /api/v1/turf", h.turf.Map)
	signedIn("GET /api/v1/turf/today", h.turf.Today) // {"used": 41.0, "cap": 60}
	signedIn("GET /api/v1/turf/zones/{id}", h.turf.Zone)
	signedIn("GET /api/v1/team", h.turf.Team)
```

- [ ] **Step 4: Document the module**

In `docs/architecture.md`, add to the module table after the `feed` row:

```markdown
| `turf` | Zones' points ledger, the daily 20:00 tick (decay, holders, the week), each side's strength and handicap, the turf and team APIs | `platform`, `gen3`, `runs`, `pibs` |
```

and change "enforces the "may import" column for `platform`, `emu`, `wire`, `fleet`, `worker`, `feed` and `gen3`" to "... `fleet`, `worker`, `feed`, `turf` and `gen3`".

- [ ] **Step 5: Build, vet and test everything**

Run:

```bash
cd backend && gofmt -l . && go vet ./... && go build ./... && go test -count=1 ./internal/ ./internal/turf/ ./internal/app/
```

Expected: no gofmt output, vet clean, PASS. Then the full suite (Docker running): `PPPP_TEST_ROMS=~/Downloads go test -count=1 ./...` — PASS.

- [ ] **Step 6: Try it locally**

Run the brain (`cd backend && set -a && . ../.env && set +a && go run ./cmd/pppp3 brain`), sign in at `http://127.0.0.1:5173`, play a minute, then:

```bash
curl -s -b <session cookie> http://127.0.0.1:8080/api/v1/turf | head -c 400
```

Expected: 50 zones; after beating a trainer, a toast in the play page's socket (`{"toast":"+2.3 Route 101"}` in devtools) and `turf_points` rows.

- [ ] **Step 7: Commit**

```bash
git add backend/internal/app/ backend/internal/arch_test.go docs/architecture.md
git commit -m "feat(turf): wire the turf engine into the brain

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

## Self-review

- Spec coverage: points table (Task 1 `worth`, Task 2 Earn), cap and presence cap (Task 2), multipliers (Tasks 1–3), strength, active, v2 (Task 3), tick steps 1–6, idempotency, missed ticks (Task 4), screens' APIs (Task 5), fleet wiring and toasts (Task 6), errors: unknown map logged once (Task 2), brain down (Task 4), reports during a tick (ledger `tick IS NULL`), link lost (no reports, so no presence). The side guard and switching are plan B; `runs.Closed` is only read here.
- Types: `Earning`, `member`, `tally`, `sideOrNil` used consistently; `Strength` matches `runs.Service.Strength`'s type.
