package score_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
)

func TestAchievements(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	var told []string
	w.s.OnUnlock = func(_ context.Context, pib int64, es []score.Entry) {
		for _, e := range es {
			told = append(told, e.ID)
		}
	}
	counts := score.Counts{}
	var fulls []bool // each check's full flag
	w.s.Counts = func(_ context.Context, _ int64, full bool) (score.Counts, error) {
		fulls = append(fulls, full)
		return counts, nil
	}
	a := w.runs["a"].PibID
	unlocked := func() (ids []string) {
		t.Helper()
		as, err := w.s.Achievements(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range as {
			if x.At != nil {
				ids = append(ids, x.ID)
			}
		}
		return ids
	}
	achPoints := func() (n int) {
		t.Helper()
		if err := w.db.QueryRow(ctx, "SELECT coalesce(sum(points), 0) FROM trainer_points WHERE pib_id = $1 AND source LIKE 'achievement%'", a).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// The first check unlocks what is already reached, quietly, and pays it.
	w.record(t, "a", gen3.Snapshot{Badges: 0x0F, DexOwned: 45})
	if got := unlocked(); !slices.Equal(got, []string{"badge1", "badge4"}) || len(told) != 0 {
		t.Fatalf("first check unlocked %v, told %v; want badge1 badge4 quietly", got, told)
	}
	if n := achPoints(); n != 5+15 {
		t.Errorf("achievement points %d, want 20", n)
	}
	// The backfill counts toward the Pib's Points, not this week's.
	if c, err := w.s.Card(ctx, a); err != nil || c.Points-c.Week != 20 {
		t.Errorf("card points %d week %d %v: the backfill's 20 belong in points only", c.Points, c.Week, err)
	}
	if rs, err := w.s.History(ctx, a, 0); err != nil || rs[0].Name == "" {
		t.Errorf("history starts %+v %v, want a named achievement", rs[0], err)
	}

	// After it, an unlock is told, once; a check without a snapshot keeps the report's values.
	counts.Zones, counts.Heaviest = 1, 5
	if err := w.s.AchieveAll(ctx); err != nil {
		t.Fatal(err)
	}
	w.record(t, "a", gen3.Snapshot{Badges: 0xFF, DexOwned: 45, GameClear: true})
	w.record(t, "a", gen3.Snapshot{Badges: 0xFF, DexOwned: 45, GameClear: true})
	if want := []string{"zone1", "zone5x", "badge8", "champion"}; !slices.Equal(told, want) {
		t.Errorf("told %v, want %v", told, want)
	}
	if n := achPoints(); n != 20+5+15+40+40 {
		t.Errorf("achievement points %d, want 120", n)
	}
	// Only the first report check, the list and the checks without a snapshot count turf and seasons.
	if want := []bool{true, true, true, false, false}; !slices.Equal(fulls, want) {
		t.Errorf("full checks %v, want %v", fulls, want)
	}
	if c, err := w.s.Card(ctx, a); err != nil || c.Week < 100 {
		t.Errorf("card week %d %v: announced unlocks count this week", c.Week, err)
	}
	if rs, err := w.s.History(ctx, a, 0); err != nil || rs[0].Source != "achievement" || rs[0].Name != "Champion" {
		t.Errorf("history starts %+v %v, want the Champion achievement", rs[0], err)
	}

	// The list: progress toward a locked one, and how many Pibs have each.
	w.record(t, "b", gen3.Snapshot{Badges: 1})
	as, err := w.s.Achievements(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range as {
		switch x.ID {
		case "own50":
			if x.Have != 45 || x.Goal != 50 || x.At != nil {
				t.Errorf("own50 %+v, want 45/50 locked", x)
			}
		case "badge1":
			if x.Pibs != 2 || x.At == nil {
				t.Errorf("badge1 %+v, want unlocked, 2 Pibs", x)
			}
		}
	}
}

func TestAchievementsHandler(t *testing.T) {
	w := newWorld(t)
	h := score.Handlers{S: w.s}
	for q, want := range map[string]int{"pib=x": http.StatusBadRequest, "pib=1": http.StatusOK} {
		rec := httptest.NewRecorder()
		h.Achievements(rec, httptest.NewRequest("GET", "/api/v1/achievements?"+q, nil))
		if rec.Code != want {
			t.Errorf("%s: %d, want %d", q, rec.Code, want)
		}
		if want == http.StatusOK && !strings.Contains(rec.Body.String(), `"id":"badge1","name":"First Badge"`) {
			t.Errorf("%s: %s", q, rec.Body)
		}
	}
}

// Checks racing (reports and the tick) unlock, pay and announce each achievement once.
func TestAchieveRace(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	var mu sync.Mutex
	var told []string
	w.s.OnUnlock = func(_ context.Context, _ int64, es []score.Entry) {
		mu.Lock()
		defer mu.Unlock()
		for _, e := range es {
			told = append(told, e.ID)
		}
	}
	a := w.runs["a"]
	w.record(t, "a", gen3.Snapshot{}) // the quiet first check
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var err error
			if i%2 == 0 {
				err = w.s.Record(ctx, a.ID, gen3.Snapshot{Badges: 1}, nil)
			} else {
				err = w.s.Achieve(ctx, a.PibID, &gen3.Snapshot{Badges: 1})
			}
			if err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	var n int
	if err := w.db.QueryRow(ctx, "SELECT count(*) FROM trainer_points WHERE pib_id = $1 AND source LIKE 'achievement%'", a.PibID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(told, []string{"badge1"}) || n != 1 {
		t.Errorf("told %v, paid %d times; want badge1 once", told, n)
	}
}
