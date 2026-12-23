package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
)

func TestPulseGateClosedAndOpen(t *testing.T) {
	// Closed gate hides live war data even without a turf service.
	rec := httptest.NewRecorder()
	h := routes(handlers{pulse: pulse{gate: gate{on: true}}})
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/pulse", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("closed gate status %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=15" {
		t.Errorf("Cache-Control %q, want public, max-age=15", got)
	}
	var got pulseView
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Magma != 0 || got.Aqua != 0 || got.Zones != nil {
		t.Errorf("closed gate returned non-zero pulse: %+v", got)
	}
}

func TestPulseLiveShare(t *testing.T) {
	db := testkit.Postgres(t)
	c, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ps := pibs.New(db)
	rs := runs.New(db, c, ps)
	ts := turf.New(db, rs, ps)
	if err := turf.SetSeasons(true, "2026-12-14", 7, 5, false); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = turf.SetSeasons(false, "2026-12-14", 7, 5, false) })

	// Record uncounted turf points for Magma in Littleroot and verify the public pulse reflects it.
	ctx := context.Background()
	p, err := ps.Ensure(ctx, "magma@x.io", "Realname")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "UPDATE pibs SET handle = 'pibling' WHERE id = $1", p.ID); err != nil {
		t.Fatal(err)
	}
	var cartID, runID int64
	if err := db.QueryRow(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ('emerald', '1.0', 'pulse-test') RETURNING id").Scan(&cartID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, "INSERT INTO runs (pib_id, cartridge_id, game, side) VALUES ($1, $2, 'emerald', 'magma') RETURNING id", p.ID, cartID).Scan(&runID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "INSERT INTO turf_points (pib_id, run_id, side, zone, source, base, multiplier, points, at) VALUES ($1, $2, 'magma', 'littleroot', 'catch', 5, 1, 5, $3)", p.ID, runID, time.Now()); err != nil {
		t.Fatal(err)
	}

	snap := gen3.Snapshot{MapGroup: 0, MapNum: 10, X: 12, Y: 7} // Oldale, then into a house there
	if err := feed.New(db).Record(ctx, runID, snap, nil); err != nil {
		t.Fatal(err)
	}
	snap = gen3.Snapshot{MapGroup: 2, MapNum: 0, X: 1, Y: 1, Party: []gen3.Mon{{Dex: 255}, {Dex: 385, Egg: true}}}
	if err := feed.New(db).Record(ctx, runID, snap, nil); err != nil {
		t.Fatal(err)
	}
	// A dev-seed bot plays nobody.
	if _, err := db.Exec(ctx, `WITH p AS (INSERT INTO pibs (email, name, origin) VALUES ('bot@x.io', 'Bot', 'seed') RETURNING id),
		r AS (INSERT INTO runs (pib_id, cartridge_id, game, side) SELECT id, $1, 'emerald', 'magma' FROM p RETURNING id)
		INSERT INTO progress (run_id, trainer, badges, dex_seen, dex_owned, map_group, map_num, play_seconds, party) SELECT id, 'BOT', 0, 0, 0, 0, 10, 0, '[]' FROM r`, cartID); err != nil {
		t.Fatal(err)
	}

	h := routes(handlers{pulse: pulse{turf: ts, runs: rs, pibs: ps, feed: feed.New(db), gender: func(int64) string { return "may" }}})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/pulse", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("pulse status %d: %s", rec.Code, rec.Body.String())
	}
	if body := strings.ToLower(rec.Body.String()); strings.Contains(body, "realname") || strings.Contains(body, "x.io") {
		t.Errorf("the public pulse has a name or an email: %s", body)
	}
	var got pulseView
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if want := []pulsePlayer{{"pibling", "emerald", "may", "oldale", 12, 7, []uint16{255}}}; !reflect.DeepEqual(got.Players[runs.Magma], want) || len(got.Players[runs.Aqua]) != 0 {
		t.Errorf("players = %v, want magma's %v", got.Players, want)
	}
	if got.Magma <= 0 || got.Aqua != 0 {
		t.Errorf("live share = magma %v aqua %v, want magma > 0 and aqua == 0", got.Magma, got.Aqua)
	}
	if len(got.Zones) == 0 {
		t.Errorf("expected public zones list to be populated")
	}

	// With the launch gate closed, the same turf service returns an empty pulse.
	closedH := routes(handlers{pulse: pulse{turf: ts, gate: gate{on: true}}})
	rec = httptest.NewRecorder()
	closedH.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/pulse", nil))
	var closed pulseView
	if err := json.NewDecoder(rec.Body).Decode(&closed); err != nil {
		t.Fatal(err)
	}
	if closed.Magma != 0 || closed.Aqua != 0 || closed.Zones != nil || closed.Players != nil {
		t.Errorf("closed gate leaked pulse: %+v", closed)
	}
}
