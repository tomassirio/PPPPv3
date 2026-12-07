package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// setup serves the handlers under test paths of its own: the real URLs live in app/routes.go.
func setup(t *testing.T, dev bool) http.Handler {
	p := pibs.New(testkit.Postgres(t))
	a := New(NewSessions(testkit.Redis(t), time.Hour), p, false)
	h := Handlers{Auth: a, Pibs: p, DevLogin: dev}
	mux := http.NewServeMux()
	mux.HandleFunc("/google", h.GoogleStart)
	mux.HandleFunc("/dev", h.Dev)
	mux.HandleFunc("/options", h.Options)
	mux.HandleFunc("/logout", h.Logout)
	mux.Handle("/me", a.Required(http.HandlerFunc(h.Me)))
	return a.Middleware(mux)
}

func do(h http.Handler, method, path string, cookies []*http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestDevLoginMeLogout(t *testing.T) {
	h := setup(t, true)
	if w := do(h, "GET", "/me", nil); w.Code != 401 {
		t.Fatalf("me signed out = %d", w.Code)
	}
	w := do(h, "GET", "/dev?email=Dev@x.io", nil)
	if w.Code != http.StatusFound || w.Header().Get("Location") != "/" {
		t.Fatalf("dev login = %d %s", w.Code, w.Header().Get("Location"))
	}
	cookies := w.Result().Cookies()
	w = do(h, "GET", "/me", cookies)
	var me pibs.Pib
	_ = json.NewDecoder(w.Body).Decode(&me)
	if w.Code != 200 || me.Email != "dev@x.io" {
		t.Fatalf("me = %d %+v", w.Code, me)
	}
	if w := do(h, "POST", "/logout", cookies); w.Code != 204 {
		t.Fatalf("logout = %d", w.Code)
	}
	if w := do(h, "GET", "/me", cookies); w.Code != 401 {
		t.Fatalf("me after logout = %d", w.Code)
	}
}

func TestDevLoginOffIs404(t *testing.T) {
	if w := do(setup(t, false), "GET", "/dev?email=a@x.io", nil); w.Code != 404 {
		t.Fatalf("dev login off = %d", w.Code)
	}
}

func TestGoogleOffIs503(t *testing.T) {
	if w := do(setup(t, false), "GET", "/google", nil); w.Code != 503 {
		t.Fatalf("google off = %d", w.Code)
	}
}

func TestStrangerGetsAccessRequest(t *testing.T) {
	p := pibs.New(testkit.Postgres(t))
	rt := Handlers{Auth: New(NewSessions(testkit.Redis(t), time.Hour), p, false), Pibs: p}
	w := httptest.NewRecorder()
	rt.signInEmail(w, httptest.NewRequest("GET", "/", nil), "Stranger@x.io", "S")
	if w.Header().Get("Location") != "/pending" || len(w.Result().Cookies()) != 0 {
		t.Fatalf("stranger: %s cookies=%d", w.Header().Get("Location"), len(w.Result().Cookies()))
	}
	if reqs, _ := p.PendingRequests(context.Background()); len(reqs) != 1 || reqs[0].Email != "stranger@x.io" {
		t.Fatalf("requests = %+v", reqs)
	}
}

func TestDevLoginAsAdmin(t *testing.T) {
	h := setup(t, true)
	cookies := do(h, "GET", "/dev?email=boss@x.io&admin=true", nil).Result().Cookies()
	var me pibs.Pib
	_ = json.NewDecoder(do(h, "GET", "/me", cookies).Body).Decode(&me)
	if me.Role != pibs.RoleAdmin {
		t.Fatalf("role = %q, want admin", me.Role)
	}
}

func TestOptions(t *testing.T) {
	var o struct{ Google, Dev bool }
	_ = json.NewDecoder(do(setup(t, true), "GET", "/options", nil).Body).Decode(&o)
	if o.Google || !o.Dev {
		t.Fatalf("options = %+v", o)
	}
}
