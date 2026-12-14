package dex

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
)

// Reset puts the Pokédex back to before ev:game's first event (a replay).
func Reset(ctx context.Context, tx pgx.Tx) error { return events.Restore(ctx, tx, "dex_owners", "") }
