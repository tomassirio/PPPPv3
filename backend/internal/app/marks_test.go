package app

import (
	"context"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestMarks(t *testing.T) {
	var stains []ground.StainView
	g := ground.New(func(_ int64, v any) {
		if m, ok := v.(ground.StainsHere); ok {
			stains = m.Stains
		}
	}, nil)
	s, err := ground.NewMarks(g, testkit.Redis(t), t.TempDir(), ground.Limits{StainsFor: time.Hour, StainsPerPib: 10,
		FootprintsFor: time.Hour, StepsFor: time.Hour, StepsPerMap: 300, DarkFor: time.Hour, DarkEvery: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	asked := 0
	hook := marks(s, func(_ context.Context, run int64) (runs.Run, error) {
		asked++
		return runs.Run{ID: run, PibID: 4, Game: carts.Game(gen3.Ruby), Side: runs.Aqua}, nil
	})
	ctx := context.Background()
	snap := gen3.Snapshot{MapGroup: 0, MapNum: 16} // Route 101
	hook(ctx, 7, snap, []gen3.Event{{Kind: "catch"}}, false)
	if asked != 0 {
		t.Fatal("asked for the run with nothing to mark")
	}
	blackout := gen3.Event{Kind: "blackout", Data: map[string]any{"group": 0.0, "num": 16.0, "x": 3.0, "y": 4.0}}
	hook(ctx, 7, snap, []gen3.Event{blackout}, true)
	s.Enter(4, "MAP_ROUTE101")
	if len(stains) != 1 || stains[0].X != 3 || stains[0].Y != 4 || !stains[0].Mine {
		t.Fatalf("stains %+v", stains)
	}
	if seen, err := s.Footprints(ctx, "magma"); err != nil || seen["route-101"].IsZero() {
		t.Fatalf("Magma sees %v %v", seen, err)
	}
}
