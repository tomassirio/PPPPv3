package app

import (
	"context"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/chat"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// Every unlock rings the bell; only a gold one posts on Everyone.
func TestUnlocks(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ps := pibs.New(db)
	ana, err := ps.Ensure(ctx, "ana@x.io", "ana")
	if err != nil {
		t.Fatal(err)
	}
	as := alerts.New(db, ps, func(int64, any) {})
	var lines []chat.Line
	ch := chat.New(db, testkit.Redis(t), ps, runs.New(db, cs, ps), chat.Limits{MaxLen: 300})
	ch.Send = func(_ int64, v any) { lines = append(lines, v.(chat.Line)) }
	unlocks(ps, as, ch)(ctx, ana.ID, []score.Entry{score.Entries[0], score.Entries[3]}) // First Badge, Champion
	page, err := as.List(ctx, ana.ID, 0)
	if err != nil || len(page.Alerts) != 2 || page.Alerts[0].Text != "Champion unlocked · +40 points" || page.Alerts[0].Ref != "1:champion" {
		t.Fatalf("alerts = %+v %v", page.Alerts, err)
	}
	if len(lines) != 1 || !lines[0].System || lines[0].Text != ana.Handle+" unlocked Champion!" {
		t.Fatalf("lines = %+v", lines)
	}
}
