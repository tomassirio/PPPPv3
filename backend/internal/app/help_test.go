package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/help"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// TestHelp: help wired as the brain wires it. A Rookie's ask rings their teammate's bell (a help
// alert naming the zone, ref their pib) and tells the side's tabs; a mark reaches the Rookie only.
func TestHelp(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	ids := map[string]int64{}
	var rookieRun int64
	for _, p := range []struct{ handle, mode, side string }{{"roo", "rookie", "magma"}, {"mate", "experienced", "magma"}, {"foe", "experienced", "aqua"}} {
		var pib, run int64
		if err := db.QueryRow(ctx, `WITH p AS (INSERT INTO pibs (email, name, handle, mode) VALUES ($1 || '@x.io', $1, $1, $2) RETURNING id),
			c AS (INSERT INTO cartridges (game, revision, sha1) VALUES ('ruby', '1.0', $1) RETURNING id)
			INSERT INTO runs (pib_id, cartridge_id, game, side) SELECT p.id, c.id, 'ruby', $3 FROM p, c RETURNING pib_id, id`,
			p.handle, p.mode, p.side).Scan(&pib, &run); err != nil {
			t.Fatal(err)
		}
		ids[p.handle] = pib
		if p.handle == "roo" {
			rookieRun = run
		}
	}
	f := feed.New(db)
	if err := f.Record(ctx, rookieRun, gen3.Snapshot{MapGroup: 0, MapNum: 9}, nil); err != nil { // Littleroot in Ruby
		t.Fatal(err)
	}
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ps := pibs.New(db)
	sent := map[int64][]any{}
	push := func(pib int64, v any) { sent[pib] = append(sent[pib], v) }
	as := alerts.New(db, ps, push)
	s := help.New(testkit.Redis(t), runs.New(db, cs, ps), ps)
	s.Zone, s.Alert, s.Send = helpZone(f), helpAlert(as), push

	if _, err := s.Ask(ctx, ids["roo"]); err != nil {
		t.Fatal(err)
	}
	page, err := as.List(ctx, ids["mate"], 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Alerts) != 1 || page.Alerts[0].Kind != alerts.Help || page.Alerts[0].Text != "roo needs help in Littleroot Town" ||
		page.Alerts[0].Ref != strconv.FormatInt(ids["roo"], 10) {
		t.Fatalf("mate's bell %+v", page.Alerts)
	}
	for _, who := range []string{"roo", "foe"} {
		if p, _ := as.List(ctx, ids[who], 0); len(p.Alerts) != 0 {
			t.Errorf("%s's bell %+v", who, p.Alerts)
		}
	}
	// The mate's tabs: the alert and the help message; the Rookie's: the help message; the foe's: nothing.
	if len(sent[ids["mate"]]) != 2 || len(sent[ids["roo"]]) != 1 || len(sent[ids["foe"]]) != 0 {
		t.Fatalf("sent %+v", sent)
	}
	clear(sent)
	if err := s.Mark(ctx, ids["mate"], ids["roo"], help.Mark{Kind: "tap", Points: [][2]float64{{0.5, 0.5}}}); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 1 || len(sent[ids["roo"]]) != 1 {
		t.Fatalf("mark sent %+v", sent)
	}
}

// The help routes sit behind sign-in.
func TestHelpRoutes(t *testing.T) {
	for _, r := range []*http.Request{httptest.NewRequest(http.MethodGet, "/api/v1/help", nil),
		httptest.NewRequest(http.MethodPost, "/api/v1/help", nil), httptest.NewRequest(http.MethodDelete, "/api/v1/help", nil),
		httptest.NewRequest(http.MethodPost, "/api/v1/help/4/marks", nil)} {
		rec := httptest.NewRecorder()
		routes(handlers{}).ServeHTTP(rec, r)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: %d", r.Method, r.URL.Path, rec.Code)
		}
	}
}
