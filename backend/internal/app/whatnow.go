package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/guide"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// whatNow is the recorder's hook for What now?: the active run's step, pushed to the Pib's tabs on
// /ws/live when it (or stuck) changes. Every mode gets it; the page decides what to show.
func whatNow(g *guide.Guide, runOf func(context.Context, int64) (runs.Run, error), send func(int64, any)) func(context.Context, int64, gen3.Snapshot) {
	// ponytail: only the recorder goroutine calls this, so no lock. Active runs are remembered for a
	// minute (a run that just ended is tracked up to a minute longer); the map is never pruned, one
	// small entry per run seen. Add eviction if runs reach the tens of thousands.
	type cached struct {
		r  runs.Run
		at time.Time
	}
	cache := map[int64]cached{}
	return func(ctx context.Context, run int64, snap gen3.Snapshot) {
		c, ok := cache[run]
		if !ok || time.Since(c.at) > time.Minute {
			r, err := runOf(ctx, run)
			if err != nil {
				slog.Error("what now: run", "run", run, "err", err)
				return
			}
			if !r.Active {
				delete(cache, run)
				return
			}
			c = cached{r, time.Now()}
			cache[run] = c
		}
		r := c.r
		id, text := g.Step(gen3.Game(r.Game), snap)
		now, changed, err := g.Track(ctx, r.PibID, run, id, text, guide.Played(snap))
		if err != nil {
			slog.Error("what now: track", "pib", r.PibID, "err", err)
			return
		}
		if changed {
			send(r.PibID, now)
		}
	}
}
