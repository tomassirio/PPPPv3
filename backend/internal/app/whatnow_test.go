package app

import (
	"context"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/guide"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestWhatNow(t *testing.T) {
	g, err := guide.New(testkit.Redis(t), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	var lookups int
	var sent []any
	hook := whatNow(g, func(_ context.Context, run int64) (runs.Run, error) {
		lookups++
		return runs.Run{ID: run, PibID: 4, Game: carts.Game(gen3.Ruby), Active: run == 7}, nil
	}, func(pib int64, v any) {
		if pib != 4 {
			t.Fatalf("sent to %d", pib)
		}
		sent = append(sent, v)
	})
	ctx := context.Background()
	s := gen3.Snapshot{Flags: make([]byte, 0x120), Vars: make([]uint16, 256), PlayMinutes: 5}
	hook(ctx, 7, s)
	hook(ctx, 7, s)
	if len(sent) != 1 || sent[0].(guide.Now).Step == "" {
		t.Fatalf("sent %+v", sent)
	}
	s.PlayHours = 2
	hook(ctx, 7, s)
	if len(sent) != 2 || !sent[1].(guide.Now).Stuck {
		t.Fatalf("not stuck after 2 h: %+v", sent)
	}
	if lookups != 1 {
		t.Fatalf("%d run lookups for 3 snapshots, want 1 (cached)", lookups)
	}
	hook(ctx, 8, s) // an inactive run: looked up each time, never tracked
	hook(ctx, 8, s)
	if len(sent) != 2 || lookups != 3 {
		t.Fatalf("inactive run: %d sent, %d lookups", len(sent), lookups)
	}
}
