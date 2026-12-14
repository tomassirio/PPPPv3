package turf

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
)

// Reset puts turf's ev:game tables back to before its first event (a replay). Invasion points are
// not ev:game's: they stay.
func Reset(ctx context.Context, tx pgx.Tx) error {
	if err := events.Restore(ctx, tx, "turf_points", "source = 'invasion'"); err != nil {
		return err
	}
	return events.Restore(ctx, tx, "turf_pibs", "")
}

// Settle gives every ledger row no tick has counted the first tick after it, as the tick did when
// it ran (after a replay).
// ponytail: live, a report applied after its midnight's tick ran was counted by the next tick; this
// counts it in its own. Exact once ticks are ev:world events (phase 3).
func Settle(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `UPDATE turf_points p SET tick = (SELECT min(at) FROM ticks t WHERE t.at > p.at)
		WHERE tick IS NULL`)
	return err
}
