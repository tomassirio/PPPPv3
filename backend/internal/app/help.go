package app

import (
	"context"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// helpZone is the zone name a Rookie's run stands in for their help alert; "" before a report or on
// a map of no zone.
func helpZone(f *feed.Service) func(context.Context, runs.Run) string {
	return func(ctx context.Context, r runs.Run) string {
		p, err := f.Progress(ctx, r.ID)
		if err != nil {
			return ""
		}
		z, _ := zoneAt(r.Game, p)
		return z.Name
	}
}

// helpAlert rings a teammate's bell for a Rookie's request: ref is the Rookie's pib.
func helpAlert(as *alerts.Service) func(ctx context.Context, pib int64, text, ref string) error {
	return func(ctx context.Context, pib int64, text, ref string) error {
		_, err := as.Add(ctx, pib, alerts.Help, text, ref)
		return err
	}
}
