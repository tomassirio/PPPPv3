package app

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/tomassirio/PPPPv3/backend/internal/auth"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// hello is what a new /ws/live socket gets first: who the Pib is (and when their dark hour ends,
// null when not dark), then their map if they stand on one, and what lies on it. Later plans add the
// chat limits, unread alerts and the mute end.
func hello(rs *runs.Service, g *ground.Service, m *ground.Marks) func(context.Context, int64) []any {
	return func(ctx context.Context, pib int64) []any {
		p, _ := auth.Current(ctx)
		me := map[string]any{"pib": pib, "handle": tagOf(p.Name), "side": nil, "dark_until": nil}
		if until, err := m.DarkUntil(ctx, pib); err != nil {
			slog.Warn("live hello: dark", "pib", pib, "err", err)
		} else if until != nil {
			me["dark_until"] = until
		}
		r, err := rs.Current(ctx, pib)
		if err == nil {
			me["side"] = r.Side
		} else if !errors.Is(err, runs.ErrNoRun) {
			slog.Warn("live hello: run", "pib", pib, "err", err)
		}
		out := []any{map[string]any{"t": "hello", "me": me}}
		if h, ok := g.Here(pib); ok {
			out = append(out, h)
			g.Entered(pib, h.Map) // what lies on the map (notes) follows the hello, from ground's OnEnter hooks
		}
		return out
	}
}

// tagOf is a Pib's name tag until handles exist (social plan 2 replaces it with pibs.handle): the
// first word of their name, ASCII letters, digits and _ only, at most 16; "PIB" if nothing is left.
func tagOf(name string) string {
	f := strings.Fields(name)
	if len(f) == 0 {
		return "PIB"
	}
	var b strings.Builder
	for _, r := range f[0] {
		if b.Len() < 16 && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_') {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "PIB"
	}
	return b.String()
}
