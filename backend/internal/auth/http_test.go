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
	rt.signInEmail(w, httptest.NewRequest("GET", "/", nil), "Stranger@x.io", "S", "https://lh3.googleusercontent.com/s")
	if w.Header().Get("Location") != "/pending" || len(w.Result().Cookies()) != 0 {
		t.Fatalf("stranger: %s cookies=%d", w.Header().Get("Location"), len(w.Result().Cookies()))
	}
	if reqs, _ := p.PendingRequests(context.Background()); len(reqs) != 1 || reqs[0].Email != "stranger@x.io" || reqs[0].Picture != "https://lh3.googleusercontent.com/s" {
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

// While the launch gate is closed only admins get a session: anyone else lands on / signed out.
func TestGateClosedSignsOnlyAdminsIn(t *testing.T) {
	db := testkit.Postgres(t)
	p := pibs.New(db)
	a := New(NewSessions(testkit.Redis(t), time.Hour), p, false)
	closed := true
	h := Handlers{Auth: a, Pibs: p, DevLogin: true, Closed: func() bool { return closed }}
	ctx := context.Background()
	if _, err := p.Ensure(ctx, "pib@x.io", "Pib"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Ensure(ctx, "boss@x.io", "Boss"); err != nil {
		t.Fatal(err)
	}
	if err := p.SeedAdmins(ctx, []string{"boss@x.io"}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name    string
		sign    func(w http.ResponseWriter)
		session bool
	}{
		{"google pib", func(w http.ResponseWriter) {
			h.signInEmail(w, httptest.NewRequest("GET", "/", nil), "pib@x.io", "Pib", "")
		}, false},
		{"google admin", func(w http.ResponseWriter) {
			h.signInEmail(w, httptest.NewRequest("GET", "/", nil), "boss@x.io", "Boss", "")
		}, true},
		{"dev pib", func(w http.ResponseWriter) { h.Dev(w, httptest.NewRequest("GET", "/dev?email=new@x.io", nil)) }, false},
		{"dev admin", func(w http.ResponseWriter) {
			h.Dev(w, httptest.NewRequest("GET", "/dev?email=new2@x.io&admin=true", nil))
		}, true},
		{"dev known admin", func(w http.ResponseWriter) { h.Dev(w, httptest.NewRequest("GET", "/dev?email=boss@x.io", nil)) }, true},
	} {
		w := httptest.NewRecorder()
		c.sign(w)
		if got := len(w.Result().Cookies()) == 1; got != c.session || w.Header().Get("Location") != "/" {
			t.Errorf("%s: session %v, want %v (%d %s)", c.name, got, c.session, w.Code, w.Header().Get("Location"))
		}
	}
	closed = false
	w := httptest.NewRecorder()
	h.signInEmail(w, httptest.NewRequest("GET", "/", nil), "pib@x.io", "Pib", "https://lh3.googleusercontent.com/pib")
	if len(w.Result().Cookies()) != 1 {
		t.Fatal("gate open: pib not signed in")
	}
	if got, err := p.ByEmail(ctx, "pib@x.io"); err != nil || got.Picture != "https://lh3.googleusercontent.com/pib" {
		t.Fatalf("picture not saved on sign-in: %+v, %v", got, err)
	}
}
