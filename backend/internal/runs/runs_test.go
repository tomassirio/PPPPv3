package runs_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// newService has a cartridge row for each game (no file needed to start a run).
func newService(t *testing.T, games ...string) (*runs.Service, *pibs.Service, *pgxpool.Pool) {
	t.Helper()
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range games {
		if _, err := db.Exec(context.Background(),
			"INSERT INTO cartridges (game, revision, sha1) VALUES ($1, '1.0', $1)", g); err != nil {
			t.Fatal(err)
		}
	}
	ps := pibs.New(db)
	return runs.New(db, cs, ps), ps, db
}

// fixed makes s see these strengths; change the map to change them.
func fixed(s *runs.Service, magma, aqua float64) map[runs.Side]float64 {
	m := map[runs.Side]float64{runs.Magma: magma, runs.Aqua: aqua}
	s.Strength = func(context.Context) (map[runs.Side]float64, error) { return m, nil }
	return m
}

func TestClosed(t *testing.T) {
	for _, c := range []struct {
		mine, theirs float64
		closed       bool
	}{
		{1, 1, false}, {114, 100, false}, {115, 100, true}, {100, 115, false}, {2, 1, true},
	} {
		if got := runs.Closed(c.mine, c.theirs); got != c.closed {
			t.Errorf("Closed(%v, %v) = %v", c.mine, c.theirs, got)
		}
	}
}

func TestSideOf(t *testing.T) {
	for _, c := range []struct {
		g      carts.Game
		chosen runs.Side
		want   runs.Side
	}{
		{carts.GameRuby, "", runs.Magma}, {carts.GameRuby, runs.Magma, runs.Magma}, {carts.GameRuby, runs.Aqua, ""},
		{carts.GameSapphire, "", runs.Aqua}, {carts.GameSapphire, runs.Magma, ""},
		{carts.GameEmerald, runs.Aqua, runs.Aqua}, {carts.GameEmerald, "", ""}, {carts.GameEmerald, "rocket", ""},
		{"crystal", runs.Magma, ""},
	} {
		if got := runs.SideOf(c.g, c.chosen); got != c.want {
			t.Errorf("SideOf(%s, %q) = %q", c.g, c.chosen, got)
		}
	}
}

func TestStart(t *testing.T) {
	ctx := context.Background()
	s, ps, _ := newService(t, "emerald", "sapphire")
	strength := fixed(s, 100, 100)
	a, _ := ps.Ensure(ctx, "a@x.io", "a")
	b, _ := ps.Ensure(ctx, "b@x.io", "b")
	if _, err := s.Start(ctx, a.ID, runs.Magma, carts.GameRuby); !errors.Is(err, runs.ErrNoCartridge) {
		t.Fatalf("no ruby cartridge: %v", err)
	}
	if _, err := s.Start(ctx, a.ID, runs.Magma, carts.GameSapphire); !errors.Is(err, runs.ErrBadChoice) {
		t.Fatalf("sapphire as magma: %v", err)
	}
	if _, err := s.Start(ctx, a.ID, "rocket", carts.GameEmerald); !errors.Is(err, runs.ErrBadChoice) {
		t.Fatalf("bad side: %v", err)
	}
	r, err := s.Start(ctx, a.ID, "", carts.GameSapphire) // the cartridge picks the side
	if err != nil || r.Side != runs.Aqua || r.Game != carts.GameSapphire || !r.Active {
		t.Fatalf("start: %+v %v", r, err)
	}
	if _, err := s.Start(ctx, a.ID, runs.Magma, carts.GameEmerald); !errors.Is(err, runs.ErrHasRun) {
		t.Fatalf("second start: %v", err)
	}
	strength[runs.Magma] = 115
	if _, err := s.Start(ctx, b.ID, runs.Magma, carts.GameEmerald); !errors.Is(err, runs.ErrSideClosed) {
		t.Fatalf("magma 15%% stronger should be closed: %v", err)
	}
	sides, _ := s.Sides(ctx)
	if sides[runs.Magma].Open || !sides[runs.Aqua].Open || sides[runs.Magma].Strength != 115 {
		t.Fatalf("sides = %+v", sides)
	}
	if cur, err := s.Current(ctx, a.ID); err != nil || cur.ID != r.ID {
		t.Fatalf("current: %+v %v", cur, err)
	}
	if got, err := s.ByID(ctx, r.ID); err != nil || got.PibID != a.ID || got.Game != carts.GameSapphire {
		t.Fatalf("by id: %+v %v", got, err)
	}
	if _, err := s.Current(ctx, b.ID); !errors.Is(err, runs.ErrNoRun) {
		t.Fatalf("b current: %v", err)
	}
	if _, err := s.ByID(ctx, 999); !errors.Is(err, runs.ErrNoRun) {
		t.Fatalf("by id 999: %v", err)
	}
}

func TestStrengthWithoutTurf(t *testing.T) {
	ctx := context.Background()
	s, ps, _ := newService(t, "emerald")                         // Strength nil: active Pibs per side, at least 1
	for i, want := range []error{nil, nil, runs.ErrSideClosed} { // 1v1 open, 2v1 closed
		p, _ := ps.Ensure(ctx, string(rune('a'+i))+"@x.io", "p")
		if _, err := s.Start(ctx, p.ID, runs.Magma, carts.GameEmerald); !errors.Is(err, want) {
			t.Fatalf("pib %d: %v, want %v", i, err, want)
		}
	}
}
