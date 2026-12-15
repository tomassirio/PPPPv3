package app

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// TestInkBar: a burst of earnings is one broadcast with both sides; a tick alone carries none.
func TestInkBar(t *testing.T) {
	out := make(chan any, 4)
	calls := 0
	share := func(context.Context) (map[runs.Side]float64, error) {
		calls++
		return map[runs.Side]float64{runs.Magma: 0.5, runs.Aqua: 0.25}, nil
	}
	ink := inkBar(20*time.Millisecond, share, func(v any) { out <- v })
	ink(runs.Aqua)
	ink(runs.Magma)
	ink(runs.Aqua)
	got := fmt.Sprint(<-out)
	if want := "map[live:map[aqua:0.25 magma:0.5] sides:[aqua magma] t:turf]"; got != want {
		t.Fatalf("burst = %s", got)
	}
	ink("")
	if got := fmt.Sprint(<-out); got != "map[live:map[aqua:0.25 magma:0.5] sides:[] t:turf]" {
		t.Fatalf("tick = %s", got)
	}
	if calls != 2 {
		t.Fatalf("share read %d times", calls)
	}
}
