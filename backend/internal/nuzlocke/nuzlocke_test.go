package nuzlocke

import (
	"context"
	"errors"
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
	if _, err := s.Report(ctx, run.ID, snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{}), world); err != nil {
		t.Fatal(err)
	}
	a.HP = 0
	r, err := s.Report(ctx, run.ID, snap(0, []gen3.Mon{a, b}, nil, wild(288)), world)
	if err != nil || len(r.Graves) != 1 || len(r.Areas) != 1 {
		t.Fatalf("report: %+v %v", r, err)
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
	r, err = s.Report(ctx, run.ID, snap(0, []gen3.Mon{a, b}, nil, wild(288)), world)
	if err != nil || len(r.Graves) != 0 || len(r.Areas) != 0 || len(r.Remove) != 1 || r.Status.Kind != "encounter" {
		t.Fatalf("reloaded: %+v %v", r, err)
	}
	g, err := s.Graveyard(ctx, run.ID)
	if err != nil || len(g) != 1 || g[0].Nick != "Leafy" || g[0].Name != "Treecko" || g[0].Area != "Route 104" || g[0].Level != 5 || !g[0].At.Equal(t0) {
		t.Fatalf("graveyard: %+v %v", g, err)
	}
}
