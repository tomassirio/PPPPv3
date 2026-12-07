package runs_test

import (
	"context"
	"errors"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestClosed(t *testing.T) {
	for _, c := range []struct {
		mine, theirs int
		closed       bool
	}{
		{0, 0, false}, {1, 0, true}, {1, 1, false}, {2, 1, true}, // 1 of 3 = 33%
		{4, 3, false},  // 1 of 7 = 14.3%
		{10, 9, false}, // 5.3%
		{11, 9, true},  // leads by 2
		{0, 5, false},
	} {
		if got := runs.Closed(c.mine, c.theirs); got != c.closed {
			t.Errorf("Closed(%d, %d) = %v", c.mine, c.theirs, got)
		}
	}
}

func TestStartGuardsSideAndOneRun(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	ps := pibs.New(db)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// a cartridge row is enough to start a run: no file needed
	if _, err := db.Exec(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ('emerald', '1.0', 'x')"); err != nil {
		t.Fatal(err)
	}
	s := runs.New(db, cs)
	a, _ := ps.Ensure(ctx, "a@x.io", "a")
	b, _ := ps.Ensure(ctx, "b@x.io", "b")
	if _, err := s.Start(ctx, a.ID, runs.Magma, carts.GameRuby); !errors.Is(err, runs.ErrNoCartridge) {
		t.Fatalf("no ruby cartridge: %v", err)
	}
	if _, err := s.Start(ctx, a.ID, "rocket", carts.GameEmerald); !errors.Is(err, runs.ErrBadChoice) {
		t.Fatalf("bad side: %v", err)
	}
	if _, err := s.Start(ctx, a.ID, runs.Magma, "crystal"); !errors.Is(err, runs.ErrBadChoice) {
		t.Fatalf("bad game: %v", err)
	}
	r, err := s.Start(ctx, a.ID, runs.Magma, carts.GameEmerald)
	if err != nil || r.Side != runs.Magma || r.Game != carts.GameEmerald {
		t.Fatalf("start: %+v %v", r, err)
	}
	if _, err := s.Start(ctx, a.ID, runs.Aqua, carts.GameEmerald); !errors.Is(err, runs.ErrHasRun) {
		t.Fatalf("second run: %v", err)
	}
	if _, err := s.Start(ctx, b.ID, runs.Magma, carts.GameEmerald); !errors.Is(err, runs.ErrSideClosed) {
		t.Fatalf("magma 1-0 should be closed: %v", err)
	}
	sides, _ := s.Sides(ctx)
	if sides[runs.Magma].Open || !sides[runs.Aqua].Open || sides[runs.Magma].Pibs != 1 {
		t.Fatalf("sides = %+v", sides)
	}
	if cur, err := s.Current(ctx, a.ID); err != nil || cur.ID != r.ID || cur.Game != carts.GameEmerald {
		t.Fatalf("current: %+v %v", cur, err)
	}
	if _, err := s.Current(ctx, b.ID); !errors.Is(err, runs.ErrNoRun) {
		t.Fatalf("b current: %v", err)
	}
}
