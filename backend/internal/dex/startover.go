package dex

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// StartOver deletes the Pokédex of a Pib an admin starts over (ev:game's progress_reset). A species they
// were first to catch passes to the next Pib who did.
func StartOver(ctx context.Context, tx pgx.Tx, pib int64) error {
	if _, err := tx.Exec(ctx, "DELETE FROM dex_owners WHERE pib_id = $1", pib); err != nil {
		return fmt.Errorf("dex: start over: %w", err)
	}
	return nil
}
