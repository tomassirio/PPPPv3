package feed_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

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
	snap.MapGroup, snap.MapNum, snap.X, snap.Y = 0, 10, 12, 7 // Oldale, then into a house: still at its door
	if err := s.Record(ctx, run, snap, nil); err != nil {
		t.Fatal(err)
	}
	snap.MapGroup, snap.MapNum, snap.X, snap.Y = 2, 3, 1, 1
	if err := s.Record(ctx, run, snap, nil); err != nil {
		t.Fatal(err)
	}
	if at, err := s.Spots(ctx); err != nil || at[run].Group != 2 || at[run].OutNum == nil || *at[run].OutNum != 10 || *at[run].OutX != 12 || len(at[run].Party) != 1 || *at[run].OutY != 7 {
		t.Fatalf("spots = %+v %v", at, err)
	}
	if es, err := s.Events(ctx, run); err != nil || len(es) != 1 || es[0].Kind != "badge" {
		t.Fatalf("events = %+v %v", es, err)
	}
	if n, err := s.Count(ctx, run, "badge"); err != nil || n != 1 {
		t.Fatalf("badge count = %d %v", n, err)
	}
	catch := []gen3.Event{{Kind: "seen", Data: map[string]any{"dex": 25}}, {Kind: "catch", Data: map[string]any{"dex": 25}}}
	if err := s.Record(ctx, run, snap, catch); err != nil {
		t.Fatal(err)
	}
	if err := s.Record(ctx, run, snap, catch[1:]); err != nil { // a soft reset catches it again
		t.Fatal(err)
	}
	// Applied from ev:game: every row at the report's own time, not the clock's.
	at := time.Date(2026, 12, 14, 3, 0, 0, 0, time.UTC)
	if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { return s.Apply(ctx, tx, at, run, snap, catch) }); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM game_events WHERE at = $1", at).Scan(&n); err != nil || n != 2 {
		t.Fatalf("events at the report's time = %d %v", n, err)
	}
	if p, err := s.Progress(ctx, run); err != nil || !p.UpdatedAt.Equal(at) {
		t.Fatalf("progress updated %v, want %v (%v)", p.UpdatedAt, at, err)
	}

	h := feed.Handlers{S: s, RunOf: func(context.Context) (int64, bool) { return run, true }}
	w := httptest.NewRecorder()
	h.Mine(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"dexOwned":1`) {
		t.Fatalf("mine = %d %s", w.Code, w.Body)
	}
	// The Game Boy was power-cycled: the card's party is gone until the next report.
	if err := s.ClearParty(ctx, run); err != nil {
		t.Fatal(err)
	}
	if p, err := s.Progress(ctx, run); err != nil || p.Party == nil || len(p.Party) != 0 || p.Trainer != "MAY" {
		t.Fatalf("cleared = %+v %v", p, err)
	}
	h.RunOf = func(context.Context) (int64, bool) { return 0, false }
	w = httptest.NewRecorder()
	h.Mine(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("no run = %d", w.Code)
	}
}

// Played is the runs that reported since a time; Since a run's events of some kinds since a time.
func TestPlayedAndSince(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	var run int64
	if err := db.QueryRow(ctx, `WITH p AS (INSERT INTO pibs (email, name) VALUES ('a@x.io', 'a') RETURNING id),
		c AS (INSERT INTO cartridges (game, revision, sha1) VALUES ('emerald', '1.0', 'x') RETURNING id)
		INSERT INTO runs (pib_id, cartridge_id, game, side) SELECT p.id, c.id, 'emerald', 'aqua' FROM p, c RETURNING id`).Scan(&run); err != nil {
		t.Fatal(err)
	}
	s := feed.New(db)
	start := time.Now().Add(-time.Second)
	if err := s.Record(ctx, run, gen3.Snapshot{}, []gen3.Event{{Kind: "badge", Data: map[string]any{"badge": 1}},
		{Kind: "catch", Data: map[string]any{"dex": 25}}, {Kind: "seen", Data: map[string]any{"dex": 26}}}); err != nil {
		t.Fatal(err)
	}
	var idle int64 // a console that only booted: its progress refreshed, nothing happened
	if err := db.QueryRow(ctx, `WITH p AS (INSERT INTO pibs (email, name) VALUES ('i@x.io', 'i') RETURNING id),
		c AS (INSERT INTO cartridges (game, revision, sha1) VALUES ('ruby', '1.0', 'y') RETURNING id)
		INSERT INTO runs (pib_id, cartridge_id, game, side) SELECT p.id, c.id, 'ruby', 'magma' FROM p, c RETURNING id`).Scan(&idle); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := s.Record(ctx, idle, gen3.Snapshot{}, nil); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := s.Played(ctx, start); err != nil || len(got) != 1 || got[0] != run {
		t.Fatalf("played = %v %v", got, err)
	}
	if got, err := s.Played(ctx, time.Now().Add(time.Minute)); err != nil || len(got) != 0 {
		t.Fatalf("played later = %v %v", got, err)
	}
	ev, err := s.Since(ctx, run, start, "badge", "catch")
	if err != nil || len(ev) != 2 || ev[0].Kind != "badge" || ev[1].Kind != "catch" {
		t.Fatalf("since = %+v %v", ev, err)
	}
	if ev, err := s.Since(ctx, run, time.Now().Add(time.Minute), "badge"); err != nil || len(ev) != 0 {
		t.Fatalf("since later = %+v %v", ev, err)
	}
}
