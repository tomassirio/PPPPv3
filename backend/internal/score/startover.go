package score

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// StartOver deletes what the score reader keeps of a Pib an admin starts over (ev:game's
// progress_reset). Their server firsts go with their Points: the next Pib to do it takes them.
func StartOver(ctx context.Context, tx pgx.Tx, pib int64) error {
	for _, t := range []string{"scores", "trainer_points", "tier_ups", "achievements", "achievement_checks", "records"} {
		if _, err := tx.Exec(ctx, "DELETE FROM "+t+" WHERE pib_id = $1", pib); err != nil {
			return fmt.Errorf("score: start over: %s: %w", t, err)
		}
	}
	return nil
}
