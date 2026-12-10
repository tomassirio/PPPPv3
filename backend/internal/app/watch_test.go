package app

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
)

// TestIntel: the watch panel carries the trainer card's score, rank and badge bits, and who holds the
// zone they stand in; before a score or a report those stay empty.
func TestIntel(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	var pib, run int64
	if err := db.QueryRow(ctx, `WITH p AS (INSERT INTO pibs (email, name) VALUES ('a@x.io', 'a') RETURNING id),
		c AS (INSERT INTO cartridges (game, revision, sha1) VALUES ('ruby', '1.0', 'x') RETURNING id)
		INSERT INTO runs (pib_id, cartridge_id, game, side) SELECT p.id, c.id, 'ruby', 'magma' FROM p, c RETURNING pib_id, id`).
		Scan(&pib, &run); err != nil {
		t.Fatal(err)
	}
	f := feed.New(db)
	tu := turf.New(db, nil, pibs.New(db))
	var card score.Card
	cardErr := score.ErrNoScore
	aqua := "aqua"
	read := intel(f, tu, func(_ context.Context, p int64) (score.Card, error) {
		if p != pib {
			t.Fatalf("card for %d", p)
		}
		return card, cardErr
	}, func(context.Context) (turf.Map, error) {
		return turf.Map{Zones: []turf.ZoneView{{ID: "littleroot", Holder: &aqua}, {ID: "oldale", Contested: true}}}, nil
	})
	get := func() string {
		v, err := read(ctx, runs.Run{ID: run, PibID: pib, Game: "ruby", Side: runs.Magma})
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(v.(watchIntel))
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		out, _ := json.Marshal(map[string]any{"badgeFlags": m["badgeFlags"], "score": m["score"], "zone": m["zone"]})
		return string(out)
	}

	if got := get(); got != `{"badgeFlags":0,"score":null,"zone":null}` {
		t.Errorf("nothing yet: %s", got)
	}
	// Littleroot in Ruby (0, 9), 3 badges: the first three until the card says which.
	if err := f.Record(ctx, run, gen3.Snapshot{Badges: 0b10101, MapGroup: 0, MapNum: 9}, nil); err != nil {
		t.Fatal(err)
	}
	if got := get(); got != `{"badgeFlags":7,"score":null,"zone":{"contested":false,"holder":"aqua","id":"littleroot","name":"Littleroot Town"}}` {
		t.Errorf("reported: %s", got)
	}
	card, cardErr = score.Card{Row: score.Row{Score: 1234, Rank: 2, Title: "Magma Grunt"}, BadgeFlags: 0b10101}, nil
	if got := get(); got != `{"badgeFlags":21,"score":{"rank":2,"score":1234,"title":"Magma Grunt"},"zone":{"contested":false,"holder":"aqua","id":"littleroot","name":"Littleroot Town"}}` {
		t.Errorf("scored: %s", got)
	}
}
