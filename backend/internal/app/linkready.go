package app

import (
	"context"
	"log/slog"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/link"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// linkReady hands each game reading to the Cable Club (link.Service.Observe): the Pokédex, Mauville,
// the party. Only the recorder goroutine calls it, so its run -> Pib cache needs no lock.
func linkReady(runOf func(context.Context, int64) (runs.Run, error), observe func(int64, link.Ready)) func(context.Context, int64, gen3.Snapshot) {
	// ponytail: one small entry per run seen, never pruned (as whatNow's); add eviction if runs reach the tens of thousands.
	cache := map[int64]runs.Run{}
	return func(ctx context.Context, run int64, snap gen3.Snapshot) {
		r, ok := cache[run]
		if !ok {
			var err error
			if r, err = runOf(ctx, run); err != nil {
				slog.Error("link ready: run", "run", run, "err", err)
				return
			}
			cache[run] = r
		}
		g := gen3.Game(r.Game)
		observe(r.PibID, link.ReadyOf(g, snap))
	}
}

// both calls each of fs with every reading, in order.
func both(fs ...func(context.Context, int64, gen3.Snapshot)) func(context.Context, int64, gen3.Snapshot) {
	return func(ctx context.Context, run int64, snap gen3.Snapshot) {
		for _, f := range fs {
			f(ctx, run, snap)
		}
	}
}
