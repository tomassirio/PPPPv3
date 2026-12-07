package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/auth"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestSessions(t *testing.T) {
	ctx := context.Background()
	s := auth.NewSessions(testkit.Redis(t), time.Hour)
	a, _ := s.Create(ctx, 7)
	b, _ := s.Create(ctx, 7)
	if id, err := s.Lookup(ctx, a); err != nil || id != 7 {
		t.Fatalf("lookup = %d %v", id, err)
	}
	if _, err := s.Lookup(ctx, "nope"); !errors.Is(err, auth.ErrNoSession) {
		t.Fatalf("unknown token: %v", err)
	}
	if err := s.Delete(ctx, a); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Lookup(ctx, a); !errors.Is(err, auth.ErrNoSession) {
		t.Fatal("deleted session still valid")
	}
	if err := s.RevokeAll(ctx, 7); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Lookup(ctx, b); !errors.Is(err, auth.ErrNoSession) {
		t.Fatal("revoked session still valid")
	}
}
