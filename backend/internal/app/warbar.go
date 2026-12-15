package app

import (
	"context"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// inkBar is the war bar's live push: the sides that earned turf points (and ticks, side "") are
// gathered for every, then one broadcast carries the live map share and those sides, so a burst of
// reports costs one LiveShare. Live only (an effect), nothing stored.
func inkBar(every time.Duration, share func(context.Context) (map[runs.Side]float64, error), broadcast func(any)) func(runs.Side) {
	var mu sync.Mutex
	sides := map[runs.Side]bool{}
	armed := false
	flush := func() {
		mu.Lock()
		got := slices.Sorted(maps.Keys(sides))
		clear(sides)
		armed = false
		mu.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		live, err := share(ctx)
		if err != nil {
			slog.Error("war bar share", "err", err)
			return
		}
		broadcast(map[string]any{"t": "turf", "live": live, "sides": got})
	}
	return func(side runs.Side) {
		mu.Lock()
		defer mu.Unlock()
		if side != "" {
			sides[side] = true
		}
		if !armed {
			armed = true
			time.AfterFunc(every, flush)
		}
	}
}
