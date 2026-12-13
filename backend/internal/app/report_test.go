package app

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// TestGifts: pending gifts land in order and each is toasted (a prize Pokémon by name and level); a
// full PC stops the queue and is told once; "not now" tells how many wait; delivered gifts are not
// written again.
func TestGifts(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	var pib int64
	if err := db.QueryRow(ctx, "INSERT INTO pibs (email, name) VALUES ('ana@x.io', 'Ana') RETURNING id").Scan(&pib); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO gifts (pib_id, tick, kind, item, qty, species, level) VALUES ($1, now(), 'item', 3, 3, NULL, NULL),
		($1, now(), 'item', 110, 1, NULL, NULL), ($1, now(), 'pokemon', 0, 1, 151, 5)`, pib); err != nil {
		t.Fatal(err)
	}
	re := report.New(db, nil, nil)
	var answer error
	var wrote []report.Gift
	var sent []string
	give := gifts(func(_ context.Context, run int64) (runs.Run, error) { return runs.Run{ID: run, PibID: pib}, nil }, re, nil,
		func(p int64, g report.Gift) error {
			if p != pib {
				t.Fatalf("gift for pib %d", p)
			}
			if answer == nil {
				wrote = append(wrote, g)
			}
			return answer
		},
		func(_ int64, v any) {
			b, _ := json.Marshal(v)
			sent = append(sent, string(b))
		})

	answer = fleet.ErrNotNow // the PC open: nothing written, the count told (/play shows it)
	give(7)
	if len(sent) != 1 || sent[0] != `{"n":3,"t":"gifts_waiting"}` || len(wrote) != 0 {
		t.Fatalf("not now: sent %q", sent)
	}
	sent = nil
	answer = fleet.ErrPCFull // told once, however many reports
	give(7)
	give(7)
	if len(sent) != 1 || sent[0] != `{"full":true,"item":"Great Ball","qty":3,"t":"gift"}` {
		t.Fatalf("full: sent %q", sent)
	}
	answer = nil // room made: all three land, in order
	give(7)
	if len(wrote) != 3 || wrote[0].Item != 3 || wrote[1].Item != 110 || wrote[2].Species != 151 || wrote[2].Level != 5 || len(sent) != 4 ||
		sent[2] != `{"item":"Nugget","qty":1,"t":"gift"}` || sent[3] != `{"item":"Mew","level":5,"qty":1,"t":"gift"}` {
		t.Fatalf("wrote %v, sent %q", wrote, sent)
	}
	give(7) // nothing left
	if gs, _ := re.Pending(ctx, pib); len(wrote) != 3 || len(gs) != 0 {
		t.Fatalf("again: wrote %v, %d pending", wrote, len(gs))
	}
}

// Full boxes hold back a Pokémon, not the items queued behind it.
func TestGiftsBoxesFull(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	var pib int64
	if err := db.QueryRow(ctx, "INSERT INTO pibs (email, name) VALUES ('ana@x.io', 'Ana') RETURNING id").Scan(&pib); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO gifts (pib_id, tick, kind, item, qty, species, level) VALUES ($1, now(), 'pokemon', 0, 1, 151, 5),
		($1, now(), 'item', 3, 3, NULL, NULL)`, pib); err != nil {
		t.Fatal(err)
	}
	re := report.New(db, nil, nil)
	var wrote []report.Gift
	give := gifts(func(_ context.Context, run int64) (runs.Run, error) { return runs.Run{ID: run, PibID: pib}, nil }, re, nil,
		func(_ int64, g report.Gift) error {
			if g.Species != 0 {
				return fleet.ErrBoxesFull
			}
			wrote = append(wrote, g)
			return nil
		}, func(int64, any) {})
	give(7)
	if gs, _ := re.Pending(ctx, pib); len(wrote) != 1 || wrote[0].Item != 3 || len(gs) != 1 {
		t.Fatalf("wrote %v, %d pending", wrote, len(gs))
	}
}
