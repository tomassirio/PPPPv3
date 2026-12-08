package runs_test

import (
	"context"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func TestActiveSides(t *testing.T) {
	ctx := context.Background()
	s, ps, _ := newService(t, "ruby", "sapphire")
	a, _ := ps.Ensure(ctx, "a@x.io", "a")
	b, _ := ps.Ensure(ctx, "b@x.io", "b")
	c, _ := ps.Ensure(ctx, "c@x.io", "c") // no run
	if _, err := s.Start(ctx, a.ID, "", carts.GameRuby); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Start(ctx, b.ID, "", carts.GameSapphire); err != nil {
		t.Fatal(err)
	}
	got, err := s.ActiveSides(ctx)
	if err != nil || len(got) != 2 || got[a.ID] != runs.Magma || got[b.ID] != runs.Aqua || got[c.ID] != "" {
		t.Fatalf("active sides = %v %v", got, err)
	}
}
