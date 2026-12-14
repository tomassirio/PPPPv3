package score_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
)

// Apply (ev:game) takes time from the report, never the clock: the Score, its Points, the
// achievement it unlocks and the record it sets are all at the report's time; and the run paid is
// the report's, even once it is no longer the Pib's current one; the Pib's mode is the report's (a
// Never Taxi rate here, whatever the table says now).
func TestApplyAtTheReportsTime(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	w.s.Now = func() time.Time { t.Fatal("Apply read the clock"); return time.Time{} }
	at := time.Date(2026, 12, 14, 3, 4, 5, 0, time.UTC)
	run := w.runs["a"]
	if _, err := w.db.Exec(ctx, "UPDATE runs SET active = false WHERE id = $1", run.ID); err != nil {
		t.Fatal(err)
	}
	snap := gen3.Snapshot{Badges: 1, TopLevel: 12}
	if err := pgx.BeginFunc(ctx, w.db, func(tx pgx.Tx) error {
		return w.s.Apply(ctx, tx, at, score.Who{Run: run, Mode: "nuzlocke"}, snap, []gen3.Event{ev("badge", map[string]any{"badge": 1})}, nil)
	}); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		"SELECT count(*) FROM scores WHERE run_id = $1 AND updated_at = $2 AND reached_at = $2",
		"SELECT count(*) FROM trainer_points WHERE run_id = $1 AND at = $2 AND source = 'badge' AND points > base",
		"SELECT count(*) FROM trainer_points WHERE run_id = $1 AND at = $2 AND source = 'achievement'",
		"SELECT count(*) FROM achievements a JOIN runs r ON r.pib_id = a.pib_id WHERE r.id = $1 AND a.id = 'badge1' AND unlocked_at = $2",
		"SELECT count(*) FROM achievement_checks c JOIN runs r ON r.pib_id = c.pib_id WHERE r.id = $1 AND c.at = $2",
	} {
		var n int
		if err := w.db.QueryRow(ctx, q, run.ID, at).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
}
