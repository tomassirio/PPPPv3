package feed_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestRecordAndProgress(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	var run int64
	err := db.QueryRow(ctx, `WITH p AS (INSERT INTO pibs (email, name) VALUES ('a@x.io', 'a') RETURNING id),
		c AS (INSERT INTO cartridges (game, revision, sha1) VALUES ('emerald', '1.0', 'x') RETURNING id)
		INSERT INTO runs (pib_id, cartridge_id, game, side) SELECT p.id, c.id, 'emerald', 'aqua' FROM p, c RETURNING id`).Scan(&run)
	if err != nil {
		t.Fatal(err)
	}
	s := feed.New(db)
	if _, err := s.Progress(ctx, run); !errors.Is(err, feed.ErrNotFound) {
		t.Fatalf("before: %v", err)
	}
	snap := gen3.Snapshot{Name: "MAY", Badges: 0b101, DexSeen: 3, DexOwned: 1, MapNum: 9, PlayHours: 1, PlayMinutes: 2, PlaySeconds: 3,
		Party: []gen3.Mon{{Species: 280, Level: 5, HP: 20, MaxHP: 20}}}
	ev := []gen3.Event{{Kind: "badge", Data: map[string]any{"badge": 3}}}
	if err := s.Record(ctx, run, snap, ev); err != nil {
		t.Fatal(err)
	}
	snap.PlaySeconds = 4
	if err := s.Record(ctx, run, snap, nil); err != nil {
		t.Fatal(err)
	}
	p, err := s.Progress(ctx, run)
	if err != nil || p.Trainer != "MAY" || p.Badges != 2 || p.PlaySeconds != 3724 || len(p.Party) != 1 || p.Party[0].Species != 280 {
		t.Fatalf("progress = %+v %v", p, err)
	}
	if es, err := s.Events(ctx, run); err != nil || len(es) != 1 || es[0].Kind != "badge" {
		t.Fatalf("events = %+v %v", es, err)
	}

	h := feed.Handlers{S: s, RunOf: func(context.Context) (int64, bool) { return run, true }}
	w := httptest.NewRecorder()
	h.Mine(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"dexOwned":1`) {
		t.Fatalf("mine = %d %s", w.Code, w.Body)
	}
	h.RunOf = func(context.Context) (int64, bool) { return 0, false }
	w = httptest.NewRecorder()
	h.Mine(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("no run = %d", w.Code)
	}
}
