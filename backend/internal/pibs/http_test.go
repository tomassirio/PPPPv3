package pibs_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestAdminHandlers(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	_ = s.RequestAccess(ctx, "a@x.io", "A", "")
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
func TestSetHandleAndMute(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "Ana")
	b, _ := s.Ensure(ctx, "b@x.io", "Bea")
	call := func(f http.HandlerFunc, pib, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("PUT", "/", strings.NewReader(body))
		r.SetPathValue("pib", pib)
		w := httptest.NewRecorder()
		f(w, r)
		return w
	}
	h := pibs.Handlers{S: s, PibOf: func(context.Context) int64 { return a.ID }}
	for body, code := range map[string]int{`{"handle":"JO"}`: 200, `{"handle":"Bea"}`: 409, `{"handle":"x"}`: 400, `{"nope":1}`: 400} {
		if w := call(h.SetHandle, "", body); w.Code != code {
			t.Errorf("handle %s = %d %s, want %d", body, w.Code, w.Body, code)
		}
	}
	ah := pibs.AdminHandlers{S: s}
	id := strconv.FormatInt(b.ID, 10)
	for _, c := range []struct {
		pib, body string
		code      int
	}{
		{id, `{"for":"1h"}`, 200}, {id, `{"for":"2h"}`, 400}, {"x", `{"for":"1h"}`, 400}, {"999", `{"for":"10m"}`, 404}, {id, `{"for":"0"}`, 200},
	} {
		if w := call(ah.Mute, c.pib, c.body); w.Code != c.code {
			t.Errorf("mute %s %s = %d %s, want %d", c.pib, c.body, w.Code, w.Body, c.code)
		}
	}
	if p, _ := s.ByID(ctx, b.ID); p.MutedUntil != nil {
		t.Fatalf("still muted: %+v", p)
	}
}

func TestSetModeHandler(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "Ana")
	h := pibs.Handlers{S: s, PibOf: func(context.Context) int64 { return a.ID }}
	for body, code := range map[string]int{`{"mode":"rookie"}`: 200, `{"mode":"pro"}`: 400, `{}`: 400, `nope`: 400} {
		w := httptest.NewRecorder()
		h.SetMode(w, httptest.NewRequest("PUT", "/", strings.NewReader(body)))
		if w.Code != code {
			t.Errorf("mode %s = %d %s, want %d", body, w.Code, w.Body, code)
		}
	}
	if p, _ := s.ByID(ctx, a.ID); p.Mode != "rookie" {
		t.Fatalf("stored = %q", p.Mode)
	}
	w := httptest.NewRecorder()
	h.SetMode(w, httptest.NewRequest("PUT", "/", strings.NewReader(`{"mode":"nuzlocke"}`)))
	if w.Code != 409 {
		t.Fatalf("rookie up to nuzlocke = %d %s, want 409", w.Code, w.Body)
	}
}

func TestSetAdviceHandler(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "Ana")
	var told []bool
	h := pibs.Handlers{S: s, PibOf: func(context.Context) int64 { return a.ID }, OnAdvice: func(pib int64, on bool) {
		if pib != a.ID {
			t.Fatalf("told %d", pib)
		}
		told = append(told, on)
	}}
	for body, code := range map[string]int{`{"on":false}`: 200, `nope`: 400} {
		w := httptest.NewRecorder()
		h.SetAdvice(w, httptest.NewRequest("PUT", "/", strings.NewReader(body)))
		if w.Code != code {
			t.Errorf("advice %s = %d %s, want %d", body, w.Code, w.Body, code)
		}
		if code == 200 && !strings.Contains(w.Body.String(), `"advice":false`) {
			t.Errorf("body %s", w.Body)
		}
	}
	if p, _ := s.ByID(ctx, a.ID); p.Advice {
		t.Fatal("stored on")
	}
	if len(told) != 1 || told[0] {
		t.Fatalf("told %v", told)
	}
}

func TestSetAreaHintsHandler(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "Ana")
	if !a.AreaHints {
		t.Fatal("area hints off by default")
	}
	h := pibs.Handlers{S: s, PibOf: func(context.Context) int64 { return a.ID }}
	for body, code := range map[string]int{`{"on":false}`: 200, `nope`: 400} {
		w := httptest.NewRecorder()
		h.SetAreaHints(w, httptest.NewRequest("PUT", "/", strings.NewReader(body)))
		if w.Code != code || code == 200 && !strings.Contains(w.Body.String(), `"areaHints":false`) {
			t.Errorf("area hints %s = %d %s, want %d", body, w.Code, w.Body, code)
		}
	}
	if p, _ := s.ByID(ctx, a.ID); p.AreaHints {
		t.Fatal("stored on")
	}
}
