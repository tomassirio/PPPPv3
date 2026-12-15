package score

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
)

// Reset puts the Score's tables back to before its first event (a replay): ev:game's reports and
// ev:world's tick checks write them. Achievements only a good note unlocks (ev:social, later) come
// back at the next check.
func Reset(ctx context.Context, tx pgx.Tx) error {
	for _, t := range []string{"scores", "trainer_points", "achievements", "achievement_checks", "records", "tier_ups"} {
		if err := events.Restore(ctx, tx, t, ""); err != nil {
			return err
		}
	}
	return nil
}
