package app

import (
	"context"
	"log/slog"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/guide"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// whatNow is the recorder's hook for What now?: the active run's step, pushed to the Pib's tabs on
// /ws/live when it (or stuck) changes. Every mode gets it; the page decides what to show.
func whatNow(g *guide.Guide, runOf func(context.Context, int64) (runs.Run, error), send func(int64, any)) func(context.Context, int64, gen3.Snapshot) {
	return func(ctx context.Context, run int64, snap gen3.Snapshot) {
		r, err := runOf(ctx, run)
		if err != nil {
			slog.Error("what now: run", "run", run, "err", err)
			return
		}
		if !r.Active {
			return
		}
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
