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
	if _, err := db.Exec(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ('sapphire', '1.0', 'y')"); err != nil {
		t.Fatal(err)
	}
	p, _ := pibs.New(db).Ensure(ctx, "a@x.io", "a")
	s := runs.New(db, cs, pibs.New(db))
	s.Strength = func(context.Context) (map[runs.Side]float64, error) {
		return map[runs.Side]float64{runs.Magma: 100, runs.Aqua: 100}, nil
	}
	h := runs.Handlers{S: s, PibOf: func(context.Context) int64 { return p.ID }}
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
	if w := do(h.Sides, ""); !strings.Contains(w.Body.String(), `"magma":{"strength":100,"open":true}`) {
		t.Fatalf("sides = %s", w.Body)
	}
	var switched []int64
	h.OnSwitch = func(pib int64) { switched = append(switched, pib) }
	if w := do(h.Switch, `{"game":"emerald","side":"magma"}`); w.Code != http.StatusConflict {
		t.Fatalf("same run = %d %s", w.Code, w.Body)
	}
	if w := do(h.Switch, `{"game":"sapphire"}`); w.Code != http.StatusConflict ||
		!strings.Contains(w.Body.String(), "weaker") {
		t.Fatalf("to an equal side = %d %s", w.Code, w.Body)
	}
	s.Strength = func(context.Context) (map[runs.Side]float64, error) {
		return map[runs.Side]float64{runs.Magma: 100, runs.Aqua: 90}, nil
	}
	if w := do(h.Switch, `{"game":"sapphire"}`); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"side":"aqua"`) {
		t.Fatalf("switch = %d %s", w.Code, w.Body)
	}
	if len(switched) != 1 || switched[0] != p.ID {
		t.Fatalf("OnSwitch calls = %v", switched)
	}
}
