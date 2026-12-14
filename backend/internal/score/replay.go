package score

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
)

// Reset puts the Score's ev:game tables back to before its first event (a replay). Achievements only
// the tick or a good note unlock come back at the next AchieveAll.
func Reset(ctx context.Context, tx pgx.Tx) error {
	for _, t := range []string{"scores", "trainer_points", "achievements", "achievement_checks", "records"} {
		if err := events.Restore(ctx, tx, t, ""); err != nil {
			return err
		}
	}
	return nil
}
