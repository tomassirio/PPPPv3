package pibs_test

import (
	"context"
	"errors"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestSeedAdminsUpgradesAndCreates(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	if _, err := s.Ensure(ctx, "a@x.io", "A"); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedAdmins(ctx, []string{" A@X.io ", "b@x.io", ""}); err != nil {
		t.Fatal(err)
	}
	for _, e := range []string{"a@x.io", "b@x.io"} {
		p, err := s.ByEmail(ctx, e)
		if err != nil || p.Role != pibs.RoleAdmin {
			t.Fatalf("%s: %+v %v", e, p, err)
		}
	}
	if b, _ := s.ByEmail(ctx, "b@x.io"); b.Name != "b" {
		t.Fatalf("seeded name = %q, want the email's local part", b.Name)
	}
}

func TestAccessRequestApproveAndDeny(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	if _, err := s.ByEmail(ctx, "new@x.io"); !errors.Is(err, pibs.ErrNotFound) {
		t.Fatalf("unknown email: %v", err)
	}
	for _, e := range []string{"New@x.io", "new@x.io", "no@x.io"} { // a repeat is not an error
		if err := s.RequestAccess(ctx, e, "N"); err != nil {
			t.Fatal(err)
		}
	}
	reqs, err := s.PendingRequests(ctx)
	if err != nil || len(reqs) != 2 {
		t.Fatalf("pending = %+v %v", reqs, err)
	}
	p, err := s.Approve(ctx, "new@x.io")
	if err != nil || p.Email != "new@x.io" || p.Role != pibs.RolePib {
		t.Fatalf("approve: %+v %v", p, err)
	}
	if err := s.Deny(ctx, "no@x.io"); err != nil {
		t.Fatal(err)
	}
	if err := s.RequestAccess(ctx, "no@x.io", "N"); err != nil { // denied stays denied, silently
		t.Fatal(err)
	}
	if reqs, _ := s.PendingRequests(ctx); len(reqs) != 0 {
		t.Fatalf("still pending: %+v", reqs)
	}
	if _, err := s.Approve(ctx, "ghost@x.io"); !errors.Is(err, pibs.ErrNotFound) {
		t.Fatalf("approve unknown: %v", err)
	}
}
