package nuzlocke

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// TestService: what a report finds is stored and survives the run's memory; the page's view.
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
	h := Handlers{S: s, Runs: rs, PibOf: func(context.Context) int64 { return p.ID }, World: func(context.Context, int64) (World, bool) { return w, true },
		Where: func(context.Context, int64) (int8, int8, bool) { return 0, 0, true }}
	rec := httptest.NewRecorder()
	h.Get(rec, httptest.NewRequest("GET", "/api/v1/nuzlocke", nil))
	var v View
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil || len(v.Areas) != 2 || v.Areas[0].SpeciesName != "Zigzagoon" || v.Areas[0].Caught ||
		v.Areas[1].Species != 0 || v.Alive == nil || *v.Alive != (Alive{Party: 1}) || len(v.Graves) != 1 {
		t.Fatalf("view: %+v %v", v, err)
	}
	// No report since the brain started (a restart, /play closed): the pin is the stored report's
	// map, a town without wild Pokémon too (Littleroot, area 0, map 0.2).
	w.Areas = gen3.NewAreas([][]uint8{{16, 17, 0}}, []string{0: "Littleroot Town", 16: "Route 104", 17: "Route 102"}, gen3.Section{ID: 16, Name: "Route 104"})
	cold := h
	cold.S = New(db)
	cold.Where = func(context.Context, int64) (int8, int8, bool) { return 0, 2, true }
	rec = httptest.NewRecorder()
	cold.Get(rec, httptest.NewRequest("GET", "/api/v1/nuzlocke", nil))
	v = View{}
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil || v.Status.Here == nil || v.Status.Here.ID != 0 || v.Status.Here.Name != "Littleroot Town" || v.Alive != nil {
		t.Fatalf("cold view: %+v %v", v, err)
	}
	g, err := s.Graveyard(ctx, run.ID)
	if err != nil || len(g) != 1 || g[0].Nick != "Leafy" || g[0].Name != "Treecko" || g[0].Area != "Route 104" || g[0].Level != 5 || !g[0].At.Equal(t0) {
		t.Fatalf("graveyard: %+v %v", g, err)
	}
	// Having had Poké Balls is stored: out of them after a restart, Route 102's encounter still counts.
	s.Forget(run.ID)
	out := snap(1, []gen3.Mon{a, b}, nil, wild(290))
	out.Balls = 0
	if r, err = s.Report(ctx, run.ID, out, world, false); err != nil || len(r.Areas) != 1 || r.Areas[0].ID != 17 {
		t.Fatalf("balls reloaded: %+v %v", r, err)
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

// TestNewGame: a report with another trainer is a new game in the cartridge: the run's areas, dead and
// Poké Ball go, in Postgres and in memory, once. The intro's reports (trainer 0, no party) change
// nothing and judge nothing.
func TestNewGame(t *testing.T) {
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
	old := func(sn gen3.Snapshot) gen3.Snapshot { sn.OTID = 0xABCD0000 | trainer; return sn }
	a, b := mon(1, 277, 16), mon(2, 265, 16)
	s.Report(ctx, run.ID, old(snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{})), world, false)
	s.Report(ctx, run.ID, old(snap(0, []gen3.Mon{a, b}, nil, wild(288))), world, false)
	a.HP = 0
	if r, err := s.Report(ctx, run.ID, old(snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{})), world, false); err != nil || len(r.Graves) != 1 || r.NewGame {
		t.Fatalf("old game: %+v %v", r, err)
	}
	// The intro of the new game: no trainer yet, no party. Nothing starts over, nothing is judged.
	r, err := s.Report(ctx, run.ID, gen3.Snapshot{Name: "KENNY"}, world, false)
	if err != nil || r.NewGame || r.Over || r.Refill || !slices.Equal(r.Used, []uint8{16}) {
		t.Fatalf("intro: %+v %v", r, err)
	}
	// The truck: the new trainer, still no party. The run's Nuzlocke starts over.
	truck := gen3.Snapshot{Name: "MAY", TrainerID: 0x5678, OTID: 0x11115678}
	if r, err = s.Report(ctx, run.ID, truck, world, false); err != nil || !r.NewGame || r.Over || len(r.Used) != 0 {
		t.Fatalf("new game: %+v %v", r, err)
	}
	if r, err = s.Report(ctx, run.ID, truck, world, false); err != nil || r.NewGame {
		t.Fatalf("again: %+v %v", r, err)
	}
	s.Forget(run.ID) // and from Postgres
	areas, _ := s.Areas(ctx, run.ID)
	graves, _ := s.graves(ctx, run.ID, "")
	st, err := s.state(ctx, db, run.ID)
	if err != nil || len(areas) != 0 || len(graves) != 0 || st.Balls || st.Trainer != 0x11115678 {
		t.Fatalf("stored: areas %v graves %v state %+v %v", areas, graves, st, err)
	}
	// The starter: Route 104 is free again.
	starter := mon(9, 280, 16)
	starter.OTID = 0x11115678
	truck.Party, truck.Balls = []gen3.Mon{starter}, 5
	if r, err = s.Report(ctx, run.ID, truck, world, false); err != nil || r.NewGame || r.Status.Kind != "free" || len(r.Mons) != 1 {
		t.Fatalf("starter: %+v %v", r, err)
	}
}
