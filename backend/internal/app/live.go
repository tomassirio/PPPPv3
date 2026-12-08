package app

import (
	"context"
	"errors"
	"log/slog"

	"github.com/tomassirio/PPPPv3/backend/internal/auth"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// hello is what a new /ws/live socket gets first: who the Pib is (with their mute's end) and the
// chat's limits, then their map if they stand on one, and what lies on it. Later plans add unread
// alerts and the dark end.
func hello(rs *runs.Service, g *ground.Service, chatMaxLen int) func(context.Context, int64) []any {
	return func(ctx context.Context, pib int64) []any {
		p, _ := auth.Current(ctx)
		me := map[string]any{"pib": pib, "handle": p.Handle, "side": nil, "mutedUntil": p.MutedUntil}
		r, err := rs.Current(ctx, pib)
		if err == nil {
			me["side"] = r.Side
		} else if !errors.Is(err, runs.ErrNoRun) {
			slog.Warn("live hello: run", "pib", pib, "err", err)
		}
		out := []any{map[string]any{"t": "hello", "me": me, "limits": map[string]any{"chatMaxLen": chatMaxLen}}}
		if h, ok := g.Here(pib); ok {
			out = append(out, h)
			g.Entered(pib, h.Map) // what lies on the map (notes) follows the hello, from ground's OnEnter hooks
		}
		return out
	}
}
