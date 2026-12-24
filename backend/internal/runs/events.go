package runs

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
)

// The runs reader (docs/superpowers/specs/2026-12-14-events-design.md): ev:player's runs started
// (the first and each Again) and tier-up moments seen (tier_seen), ev:game's game clear (cleared) and
// USOABDNTT game over (game_over) and an admin's Start over (progress_reset).

// fromGenesis is a run's tier_seen before any tier_seen event: its grade when tier-ups shipped
// (genesis_tiers, migration 0055), else none.
const fromGenesis = "coalesce((SELECT g.grade FROM genesis_tiers g WHERE g.run_id = runs.id), '')"

// started is run_started's data: the run's id, reserved by the handler (other events name it), and
// what the handler chose.
type started struct {
	Run       int64      `json:"run"`
	Cartridge int64      `json:"cartridge"`
	Game      carts.Game `json:"game"`
	Side      Side       `json:"side"`
}

// Apply is the runs reader's handler: e changes the runs table in tx, at e.At.
func Apply(ctx context.Context, tx pgx.Tx, e events.Event) error {
	var d struct {
		started
		Mode   string `json:"mode"`
		Reason string `json:"reason"`
		Grade  string `json:"grade"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		return fmt.Errorf("runs: %s: %w", e.Kind, err)
	}
	var err error
	switch e.Kind {
	case "run_started":
		// Nothing when the Pib has another active run by now (a second click). The tone: the lowest
		// free on the side. On a replay the row is there (Reset left it inactive): it starts again.
		_, err = tx.Exec(ctx, `INSERT INTO runs (id, pib_id, cartridge_id, game, side, started_at, active, tone, tier_seen) OVERRIDING SYSTEM VALUE
			SELECT $1, $2, $3, $4, $5, $6, true, (SELECT min(n) FROM generate_series(0, 1000) n
				WHERE NOT EXISTS (SELECT 1 FROM runs WHERE side = $5 AND active AND tone = n AND id <> $1)),
				coalesce((SELECT g.grade FROM genesis_tiers g WHERE g.run_id = $1), '')
			WHERE NOT EXISTS (SELECT 1 FROM runs WHERE pib_id = $2 AND active AND id <> $1)
			ON CONFLICT (id) DO UPDATE SET pib_id = EXCLUDED.pib_id, cartridge_id = EXCLUDED.cartridge_id, game = EXCLUDED.game,
				side = EXCLUDED.side, started_at = EXCLUDED.started_at, active = true, tone = EXCLUDED.tone,
				ended_at = NULL, end_reason = NULL, cleared_at = NULL, cleared_mode = NULL, tier_seen = EXCLUDED.tier_seen`,
			d.Run, e.Pib, d.Cartridge, d.Game, d.Side, e.At)
	case "tier_seen": // only up: a stale tab never lowers it
		_, err = tx.Exec(ctx, `UPDATE runs SET tier_seen = $2 WHERE id = $1
			AND array_position($3::text[], $2) > coalesce(array_position($3::text[], tier_seen), 0)`, e.Run, d.Grade, Grades)
	case "cleared": // the mode it was cleared in sets the rates from then on (pibs.Rate)
		_, err = tx.Exec(ctx, "UPDATE runs SET cleared_at = $2, cleared_mode = $3 WHERE id = $1 AND active AND cleared_at IS NULL",
			e.Run, e.At, cmp.Or(d.Mode, "experienced"))
	case "game_over": // an inactive row from now on; its files go to the archive at the brain's next start
		_, err = tx.Exec(ctx, "UPDATE runs SET active = false, ended_at = $2, end_reason = $3 WHERE id = $1 AND active",
			e.Run, e.At, cmp.Or(d.Reason, "nuzlocke"))
	case "progress_reset": // an admin's Start over: nothing before it counts when the Pib picks again (sinceReset)
		_, err = tx.Exec(ctx, "UPDATE runs SET active = false, ended_at = coalesce(ended_at, $2), end_reason = 'reset' WHERE id = $1",
			e.Run, e.At)
	}
	if err != nil {
		return fmt.Errorf("runs: %s: %w", e.Kind, err)
	}
	return nil
}

// Reset puts the runs back to genesis (a replay). Runs are never deleted (every game table points at
// them): those in the genesis copy get its state back, the ones started since wait inactive, with no
// tone, until their run_started starts them again. Inactive first: no two active runs meet midway.
// ponytail: a run made outside ev:player (`pppp3 dev-seed`) stays inactive after a runs replay.
func Reset(ctx context.Context, tx pgx.Tx) error {
	if err := events.Missing(ctx, tx, "runs"); err != nil {
		return err
	}
	for _, q := range []string{
		`UPDATE runs SET active = false, tone = NULL, ended_at = NULL, end_reason = NULL, cleared_at = NULL, cleared_mode = NULL
			WHERE id NOT IN (SELECT id FROM genesis_runs)`,
		`UPDATE runs r SET pib_id = g.pib_id, cartridge_id = g.cartridge_id, game = g.game, side = g.side, started_at = g.started_at,
			active = g.active, tone = g.tone, ended_at = g.ended_at, end_reason = g.end_reason, cleared_at = g.cleared_at,
			cleared_mode = g.cleared_mode FROM genesis_runs g WHERE r.id = g.id`,
		"UPDATE runs SET tier_seen = " + fromGenesis,
	} {
		if _, err := tx.Exec(ctx, q); err != nil {
			return fmt.Errorf("runs: reset: %w", err)
		}
	}
	return nil
}
