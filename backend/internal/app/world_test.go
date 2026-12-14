package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// TestWorldOnce: each tick and what follows it is appended once, even by a second clock (a restart);
// a season_reset (dev tools) lets the ticks run again.
func TestWorldOnce(t *testing.T) {
	ctx := context.Background()
	rdb := testkit.Redis(t)
	t1 := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	add := func(w *world, kind string, tick time.Time) {
		t.Helper()
		if _, err := w.append(ctx, kind, tick, worldData{Tick: tick}); err != nil {
			t.Fatal(err)
		}
	}
	a, b := newWorld(nil, rdb, nil), newWorld(nil, rdb, nil)
	add(a, "tick", t1)
	add(b, "tick", t1)                    // restarted: done
	add(a, "ticked", t1)                  // what follows it, once
	add(b, "ticked", t1)                  //
	add(b, "tick", t1.Add(-24*time.Hour)) // an older tick: done too
	add(a, "season_reset", t1)
	add(b, "tick", t1) // runs again after a reset
	add(a, "tick", t1.Add(24*time.Hour))
	if got := strings.Join(worldKinds(t, rdb), " "); got != "tick ticked season_reset tick tick" {
		t.Fatalf("ev:world %s", got)
	}
}
