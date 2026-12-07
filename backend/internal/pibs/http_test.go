package pibs_test

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestAdminRoutes(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	_ = s.RequestAccess(ctx, "a@x.io", "A")
	h := pibs.AdminRoutes(s)
	call := func(method, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		return w
	}
	if w := call("GET", "/api/v1/admin/access-requests"); w.Code != 200 || !strings.Contains(w.Body.String(), "a@x.io") {
		t.Fatalf("list = %d %s", w.Code, w.Body)
	}
	if w := call("POST", "/api/v1/admin/access-requests/a@x.io/approve"); w.Code != 200 {
		t.Fatalf("approve = %d", w.Code)
	}
	if w := call("POST", "/api/v1/admin/access-requests/ghost@x.io/deny"); w.Code != 404 {
		t.Fatalf("deny unknown = %d", w.Code)
	}
	if _, err := s.ByEmail(ctx, "a@x.io"); err != nil {
		t.Fatalf("approved pib missing: %v", err)
	}
}
