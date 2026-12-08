package pibs_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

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

func TestImportV2(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "a")
	b, _ := s.Ensure(ctx, "b@x.io", "b")
	matched, skipped, err := s.ImportV2(ctx, strings.NewReader(
		"email,trainer_score\n A@x.io ,120\nb@x.io,80\nnobody@x.io,5\nbad\n"))
	if err != nil || matched != 2 || skipped != 3 { // the header, nobody, bad
		t.Fatalf("import = %d matched, %d skipped, %v", matched, skipped, err)
	}
	if got, _ := s.V2Scores(ctx); len(got) != 2 || got[a.ID] != 120 || got[b.ID] != 80 {
		t.Fatalf("scores = %v", got)
	}
	if _, _, err := s.ImportV2(ctx, strings.NewReader("a@x.io,130\n")); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.V2Scores(ctx); got[a.ID] != 130 {
		t.Fatalf("again = %v", got)
	}
}

func TestMarkDefected(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	s := pibs.New(db)
	a, _ := s.Ensure(ctx, "a@x.io", "a")
	if a.DefectedAt != nil {
		t.Fatal("new Pib is a defector")
	}
	if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { return pibs.MarkDefected(ctx, tx, a.ID) }); err != nil {
		t.Fatal(err)
	}
	if p, _ := s.ByID(ctx, a.ID); p.DefectedAt == nil {
		t.Fatal("not marked")
	}
}

func TestEmailAlerts(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "A")
	b, _ := s.Ensure(ctx, "b@x.io", "B")
	if a.EmailAlerts {
		t.Fatal("email alerts on by default")
	}
	if err := s.SetEmailAlerts(ctx, a.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := s.SetEmailAlerts(ctx, 999, true); !errors.Is(err, pibs.ErrNotFound) {
		t.Fatalf("unknown pib: %v", err)
	}
	if p, _ := s.ByID(ctx, a.ID); !p.EmailAlerts {
		t.Fatal("not stored")
	}
	m, err := s.Mailable(ctx)
	if err != nil || len(m) != 1 || m[a.ID] != "a@x.io" {
		t.Fatalf("mailable = %v %v", m, err)
	}
	if err := s.SetEmailAlerts(ctx, a.ID, false); err != nil {
		t.Fatal(err)
	}
	if m, _ := s.Mailable(ctx); len(m) != 0 {
		t.Fatalf("after off: %v (b %d never opted in)", m, b.ID)
	}
}
