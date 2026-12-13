package app

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/mentor"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// TestMentorGifts: a mentor's gift waits while the player is busy, is marked full on a full PC, and
// lands after the report's gifts, toasted with who sent it; both bells ring once.
func TestMentorGifts(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	var pupil, men int64
	if err := db.QueryRow(ctx, "INSERT INTO pibs (email, name) VALUES ('roo@x.io', 'Roo') RETURNING id").Scan(&pupil); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, "INSERT INTO pibs (email, name) VALUES ('dante@x.io', 'Dante') RETURNING id").Scan(&men); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "INSERT INTO gifts (pib_id, tick, item, qty) VALUES ($1, now(), 3, 3)", pupil); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO mentor_gifts (mentor_id, pupil_id, gift, item, qty, sent_at)
		VALUES ($1, $2, 'rare-candy', 68, 3, now())`, men, pupil); err != nil {
		t.Fatal(err)
	}
	me := mentor.New(db, nil, pibs.New(db), time.UTC)
	var alerts []string
	me.Alert = func(_ context.Context, pib int64, text, ref string) error {
		alerts = append(alerts, text)
		return nil
	}
	var answer error
	var wrote []report.Gift
	var sent []string
	give := gifts(func(_ context.Context, run int64) (runs.Run, error) { return runs.Run{ID: run, PibID: pupil}, nil }, report.New(db, nil, nil), me,
		func(_ int64, g report.Gift) error {
			if answer == nil {
				wrote = append(wrote, g)
			}
			return answer
		},
		func(_ int64, v any) {
			b, _ := json.Marshal(v)
			sent = append(sent, string(b))
		})

	answer = fleet.ErrNotNow
	give(1)
	if len(sent) != 1 || sent[0] != `{"n":2,"t":"gifts_waiting"}` {
		t.Fatalf("not now: sent %q", sent)
	}
	var full bool
	sent, answer = nil, fleet.ErrPCFull
	if _, err := db.Exec(ctx, "UPDATE gifts SET delivered_at = now()"); err != nil { // the report's gift is in: the mentor's is next
		t.Fatal(err)
	}
	give(1)
	if err := db.QueryRow(ctx, "SELECT full_at IS NOT NULL FROM mentor_gifts").Scan(&full); err != nil || !full {
		t.Fatalf("full not marked: %v %v", full, err)
	}
	if len(sent) != 1 || sent[0] != `{"from":"Dante","full":true,"item":"Rare Candy","qty":3,"t":"gift"}` {
		t.Fatalf("full: sent %q", sent)
	}
	sent, answer = nil, nil
	give(1)
	give(1)
	if len(wrote) != 1 || wrote[0].Item != 68 || wrote[0].Qty != 3 || len(sent) != 1 || sent[0] != `{"from":"Dante","item":"Rare Candy","qty":3,"t":"gift"}` {
		t.Fatalf("wrote %v, sent %q", wrote, sent)
	}
	if len(alerts) != 2 || alerts[0] != "Dante sent you 3 Rare Candies. Pick them up at any Pokémon Center PC." || alerts[1] != "Your gift reached Roo" {
		t.Fatalf("alerts %q", alerts)
	}
}
