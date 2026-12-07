package runs_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestHandlers(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ('emerald', '1.0', 'x')"); err != nil {
		t.Fatal(err)
	}
	p, _ := pibs.New(db).Ensure(ctx, "a@x.io", "a")
	h := runs.Handlers{S: runs.New(db, cs), PibOf: func(context.Context) int64 { return p.ID }}
	do := func(f http.HandlerFunc, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		f(w, httptest.NewRequest("POST", "/", strings.NewReader(body)))
		return w
	}
	if w := do(h.Current, ""); w.Code != http.StatusNotFound {
		t.Fatalf("no run yet = %d", w.Code)
	}
	if w := do(h.Start, `{"side":"magma","game":"ruby"}`); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("no ruby = %d %s", w.Code, w.Body)
	}
	if w := do(h.Start, `{"side":"rocket","game":"emerald"}`); w.Code != http.StatusBadRequest {
		t.Fatalf("bad side = %d %s", w.Code, w.Body)
	}
	if w := do(h.Start, `{"side":"magma","game":"emerald"}`); w.Code != http.StatusCreated {
		t.Fatalf("start = %d %s", w.Code, w.Body)
	}
	if w := do(h.Start, `{"side":"aqua","game":"emerald"}`); w.Code != http.StatusConflict {
		t.Fatalf("again = %d %s", w.Code, w.Body)
	}
	if w := do(h.Current, ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"side":"magma"`) {
		t.Fatalf("current = %d %s", w.Code, w.Body)
	}
	if w := do(h.Sides, ""); !strings.Contains(w.Body.String(), `"magma":{"pibs":1,"open":false}`) {
		t.Fatalf("sides = %s", w.Body)
	}
}
