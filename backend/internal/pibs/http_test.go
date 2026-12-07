package pibs_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestAdminHandlers(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	_ = s.RequestAccess(ctx, "a@x.io", "A")
	h := pibs.AdminHandlers{S: s}
	call := func(f http.HandlerFunc, email string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/", nil)
		r.SetPathValue("email", email)
		w := httptest.NewRecorder()
		f(w, r)
		return w
	}
	if w := call(h.ListRequests, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "a@x.io") {
		t.Fatalf("list = %d %s", w.Code, w.Body)
	}
	if w := call(h.Approve, "a@x.io"); w.Code != 200 {
		t.Fatalf("approve = %d", w.Code)
	}
	if w := call(h.Deny, "ghost@x.io"); w.Code != 404 {
		t.Fatalf("deny unknown = %d", w.Code)
	}
	if _, err := s.ByEmail(ctx, "a@x.io"); err != nil {
		t.Fatalf("approved pib missing: %v", err)
	}
}
