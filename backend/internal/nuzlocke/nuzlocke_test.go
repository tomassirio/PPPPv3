package nuzlocke

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// TestService: what a report finds is stored, survives the run's memory, and a typed name is checked.
func TestService(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	if _, err := db.Exec(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ('ruby', '1.0', 'r')"); err != nil {
		t.Fatal(err)
	}
	cs, _ := carts.New(db, t.TempDir())
	ps := pibs.New(db)
	rs := runs.New(db, cs, ps)
	p, _ := ps.Ensure(ctx, "a@x.io", "a")
	run, err := rs.Start(ctx, p.ID, runs.Magma, carts.GameRuby)
	if err != nil {
		t.Fatal(err)
	}
	s := New(db)
	s.Now = func() time.Time { return t0 }
	a, b := mon(1, 277, 16), mon(2, 265, 16)
	a.Nick = "Leafy"
	if _, err := s.Report(ctx, run.ID, snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{}), world, false); err != nil {
		t.Fatal(err)
	}
	a.HP = 0
	r, err := s.Report(ctx, run.ID, snap(0, []gen3.Mon{a, b}, nil, wild(288)), world, false)
	if err != nil || len(r.Graves) != 1 || len(r.Areas) != 1 {
		t.Fatalf("report: %+v %v", r, err)
	}
	// POST /api/v1/nuzlocke/name: only for a Never Taxi Pib whose run is not cleared.
	post := func(mode string) int {
		h := Handlers{S: s, Runs: rs, PibOf: func(context.Context) int64 { return p.ID }, ModeOf: func(context.Context) string { return mode }}
		body := fmt.Sprintf(`{"key": {"personality": %d, "otid": %d}, "name": "Fuzz"}`, b.Personality, b.OTID)
		w := httptest.NewRecorder()
		h.Name(w, httptest.NewRequest("POST", "/api/v1/nuzlocke/name", strings.NewReader(body)))
		return w.Code
	}
	if code := post("experienced"); code != http.StatusConflict {
		t.Fatalf("name, not Never Taxi: %d", code)
	}
	// Names: only the Pokémon the report asked for, a name that fits, not the species'.
	for name, want := range map[string]error{"": ErrBadName, "Way too long a name": ErrBadName, "wurmple": ErrSameName} {
		if err := s.Name(run.ID, b.Key(), name); !errors.Is(err, want) {
			t.Errorf("name %q: %v, want %v", name, err, want)
		}
	}
	if err := s.Name(run.ID, gen3.Key{PID: 9}, "Pip"); !errors.Is(err, ErrNoMon) {
		t.Errorf("name of nobody: %v", err)
	}
	if err := s.Name(run.ID, b.Key(), "Fuzz"); err != nil {
		t.Fatal(err)
	}
	if last, _ := s.Last(run.ID); len(last.Unnamed) != 0 || len(last.Names) != 1 {
		t.Fatalf("after the name: %+v", last)
	}
	// The memory goes (a restart): the dead and the area come back from Postgres.
	s.Forget(run.ID)
	a.HP = 20
	r, err = s.Report(ctx, run.ID, snap(0, []gen3.Mon{a, b}, nil, wild(288)), world, false)
	if err != nil || len(r.Graves) != 0 || len(r.Areas) != 0 || len(r.Remove) != 1 || r.Status.Kind != "encounter" {
		t.Fatalf("reloaded: %+v %v", r, err)
	}
	// GET /api/v1/nuzlocke: the areas (Route 104's Zigzagoon got away) and who is alive where.
	w := world
	w.Areas = gen3.NewAreas([][]uint8{{16, 17}}, []string{16: "Route 104", 17: "Route 102"}, gen3.Section{ID: 16, Name: "Route 104"}, gen3.Section{ID: 17, Name: "Route 102"})
	h := Handlers{S: s, Runs: rs, PibOf: func(context.Context) int64 { return p.ID }, World: func(context.Context, int64) (World, bool) { return w, true }}
	rec := httptest.NewRecorder()
	h.Get(rec, httptest.NewRequest("GET", "/api/v1/nuzlocke", nil))
	var v View
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil || len(v.Areas) != 2 || v.Areas[0].SpeciesName != "Zigzagoon" || v.Areas[0].Caught ||
		v.Areas[1].Species != 0 || v.Alive == nil || *v.Alive != (Alive{Party: 1}) || len(v.Graves) != 1 {
		t.Fatalf("view: %+v %v", v, err)
	}
	g, err := s.Graveyard(ctx, run.ID)
	if err != nil || len(g) != 1 || g[0].Nick != "Leafy" || g[0].Name != "Treecko" || g[0].Area != "Route 104" || g[0].Level != 5 || !g[0].At.Equal(t0) {
		t.Fatalf("graveyard: %+v %v", g, err)
	}

	// A failed write (a nickname Postgres refuses) keeps the memory of the reports: the next report
	// still knows the foe and judges the Pokémon caught meanwhile (not taken as a new baseline).
	p2, _ := ps.Ensure(ctx, "b@x.io", "b")
	run2, err := rs.Start(ctx, p2.ID, runs.Magma, carts.GameRuby)
	if err != nil {
		t.Fatal(err)
	}
	c, d := mon(5, 277, 16), mon(6, 290, 16)
	c.Nick, d.Nick = "Leafy", "Gull"
	if _, err := s.Report(ctx, run2.ID, snap(0, []gen3.Mon{c, d}, nil, gen3.Battle{}), world, false); err != nil {
		t.Fatal(err)
	}
	c.HP, c.Nick = 0, "\xff"
	if _, err := s.Report(ctx, run2.ID, snap(0, []gen3.Mon{c, d}, nil, wild(265)), world, false); err == nil {
		t.Fatal("a nickname Postgres refuses was written")
	}
	c.HP, c.Nick = 20, "Leafy"
	caught := mon(7, 265, 16)
	r, err = s.Report(ctx, run2.ID, snap(0, []gen3.Mon{c, d, caught}, nil, gen3.Battle{}), world, false)
	if err != nil || len(r.Areas) != 1 || r.Areas[0].Caught == nil || *r.Areas[0].Caught != caught.Key() {
		t.Fatalf("after a failed write: %+v %v", r, err)
	}
}
