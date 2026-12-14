package turf

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
)

// Reset puts turf's tables back to before its first event (a replay): ev:game's ledger and Pibs,
// ev:world's ticks and what they decided, ev:link's invasions, the handicaps and presence.
func Reset(ctx context.Context, tx pgx.Tx) error {
	for _, q := range []string{"DELETE FROM zone_days", "DELETE FROM weeks", "DELETE FROM seasons", // before their ticks
		"DELETE FROM turf_presence"} { // new with the events: nothing before the first
		if _, err := tx.Exec(ctx, q); err != nil {
			return err
		}
	}
	for _, t := range []string{"turf_points", "turf_pibs", "ticks", "zone_days", "weeks", "seasons", "turf_handicaps"} {
		if err := events.Restore(ctx, tx, t, ""); err != nil {
			return err
		}
	}
	return nil
}
