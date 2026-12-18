package app

import (
	"context"
	"errors"
	"log/slog"

	"github.com/tomassirio/PPPPv3/backend/internal/auth"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/guide"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// hello is what a new /ws/live socket gets first: who the Pib is (with their mute's end, and their
// dark hour's end, null when not dark) and the chat's limits, then their map if they stand on one,
// and what lies on it. Later plans add unread alerts.
func hello(rs *runs.Service, g *ground.Service, m *ground.Marks, chatMaxLen int, last func(context.Context, int64) (guide.Now, int64, bool, error),
	battle, learn func(int64) []any) func(context.Context, int64) []any {
	return func(ctx context.Context, pib int64) []any {
		p, _ := auth.Current(ctx)
		me := map[string]any{"pib": pib, "handle": p.Handle, "side": nil, "game": nil, "mutedUntil": p.MutedUntil, "darkUntil": nil}
		if until, err := m.DarkUntil(ctx, pib); err != nil {
			slog.Warn("live hello: dark", "pib", pib, "err", err)
		} else if until != nil {
			me["darkUntil"] = until
		}
		r, err := rs.Current(ctx, pib)
		runKnown := err == nil
		if err == nil {
			me["side"] = r.Side
			me["game"] = r.Game
		} else if !errors.Is(err, runs.ErrNoRun) {
			slog.Warn("live hello: run", "pib", pib, "err", err)
		}
		out := []any{map[string]any{"t": "hello", "me": me, "limits": map[string]any{"chatMaxLen": chatMaxLen}}}
		if h, ok := g.Here(pib); ok {
			out = append(out, h)
			g.Entered(pib, h.Map) // what lies on the map (notes) follows the hello, from ground's OnEnter hooks
		}
		if w, run, ok, err := last(ctx, pib); err != nil {
			slog.Warn("live hello: what now", "pib", pib, "err", err)
		} else if ok && runKnown && run == r.ID { // a step tracked on another run is not this one's
			out = append(out, w)
		}
		out = append(out, battle(pib)...) // the foe card and advice up now: a tab opened mid-battle
		return append(out, learn(pib)...) // the move-learning card up now: a tab opened mid-prompt
	}
}
