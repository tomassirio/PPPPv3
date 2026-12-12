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
	active := true
	var sent []any
	hook := whatNow(g, func(_ context.Context, run int64) (runs.Run, error) {
		return runs.Run{ID: run, PibID: 4, Game: carts.Game(gen3.Ruby), Active: active}, nil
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
	active = false
	s.PlayHours = 3
	hook(ctx, 7, s)
	if len(sent) != 2 {
		t.Fatal("an inactive run was tracked")
	}
}
