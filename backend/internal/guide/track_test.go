package guide

import (
	"context"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestTrack(t *testing.T) {
	ctx := context.Background()
	g, err := New(testkit.Redis(t), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, ok, err := g.Last(ctx, 4); ok || err != nil {
		t.Fatalf("last before any: %v %v", ok, err)
	}
	type call struct {
		run     int64
		id      string
		played  time.Duration
		stuck   bool
		changed bool
	}
	for i, c := range []call{
		{7, "a", 10 * time.Minute, false, true},   // first: pushed
		{7, "a", 30 * time.Minute, false, false},  // same step, not stuck yet
		{7, "a", 70 * time.Minute, true, true},    // an hour on it: stuck
		{7, "a", 80 * time.Minute, true, false},   // still stuck: nothing new
		{7, "b", 81 * time.Minute, false, true},   // progress: the timer restarts
		{7, "b", 140 * time.Minute, false, false}, // 59 min on b
		{8, "b", 200 * time.Minute, false, false}, // another run: restarts (same step and text: nothing to push)
		{8, "b", 100 * time.Minute, false, false}, // an older save loaded: restarts from it
		{8, "b", 160 * time.Minute, true, true},   // an hour after the reload
	} {
		now, changed, err := g.Track(ctx, 4, c.run, c.id, "text "+c.id, c.played)
		if err != nil || now.Stuck != c.stuck || changed != c.changed || now.Step != c.id || now.Text != "text "+c.id || now.T != "whatnow" {
			t.Fatalf("call %d: %+v changed %v err %v, want stuck %v changed %v", i, now, changed, err, c.stuck, c.changed)
		}
	}
	if last, run, ok, err := g.Last(ctx, 4); !ok || err != nil || run != 8 || last != (Now{T: "whatnow", Step: "b", Text: "text b", Stuck: true}) {
		t.Fatalf("last %+v %v %v", last, ok, err)
	}
}
