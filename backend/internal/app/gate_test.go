package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/auth"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestGateClosed(t *testing.T) {
	at := time.Date(2026, 12, 20, 21, 30, 0, 0, time.UTC)
	for _, c := range []struct {
		g    gate
		now  time.Time
		want bool
	}{
		{gate{}, at, false},
		{gate{on: true}, at, true},
		{gate{on: true, at: at}, at.Add(-time.Second), true},
		{gate{on: true, at: at}, at, false},
		{gate{at: at}, at.Add(-time.Hour), false},
	} {
		if got := c.g.closed(c.now); got != c.want {
			t.Errorf("%+v at %v: closed %v, want %v", c.g, c.now, got, c.want)
		}
	}
}

// While closed, every signed-in route (sockets too) answers 403 "coming soon" to non-admins; the
// sign-in routes and the gate's own status stay open; admins pass.
func TestGateRoutes(t *testing.T) {
	db := testkit.Postgres(t)
	ps := pibs.New(db)
	sessions := auth.NewSessions(testkit.Redis(t), time.Hour)
	a := auth.New(sessions, ps, false)
	at := time.Date(2026, 12, 20, 21, 30, 0, 0, time.UTC)
	g := gate{on: true, at: at, now: func() time.Time { return at.Add(-time.Hour) }}
	ctx := context.Background()
	cookie := func(email string, admin bool) *http.Cookie {
		p, err := ps.Ensure(ctx, email, "x")
		if err == nil && admin {
			err = ps.SeedAdmins(ctx, []string{email})
		}
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		if err := a.SignIn(rec, httptest.NewRequest("GET", "/", nil), p.ID); err != nil {
			t.Fatal(err)
		}
		return rec.Result().Cookies()[0]
	}
	pib, boss := cookie("pib@x.io", false), cookie("boss@x.io", true)
	h := a.Middleware(routes(handlers{auth: a, signIn: auth.Handlers{Auth: a, Pibs: ps}, gate: g}))
	do := func(path string, c *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		if c != nil {
			r.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec
	}
	for _, path := range []string{"/api/v1/me", "/api/v1/turf", "/ws/play", "/ws/live"} {
		for _, c := range []*http.Cookie{nil, pib} {
			rec := do(path, c)
			var body struct {
				Error    string    `json:"error"`
				LaunchAt time.Time `json:"launch_at"`
			}
			_ = json.NewDecoder(rec.Body).Decode(&body)
			if rec.Code != http.StatusForbidden || body.Error != "coming soon" || !body.LaunchAt.Equal(at) {
				t.Errorf("%s (signed in %v): %d %+v", path, c != nil, rec.Code, body)
			}
		}
	}
	if rec := do("/api/v1/me", boss); rec.Code != http.StatusOK {
		t.Errorf("admin /me: %d", rec.Code)
	}
	alphaPib, err := ps.Invite(ctx, 0, "alpha@x.io", true)
	if err != nil || !alphaPib.EarlyAccess {
		t.Fatalf("invite alpha: %+v %v", alphaPib, err)
	}
	alphaRec := httptest.NewRecorder()
	if err := a.SignIn(alphaRec, httptest.NewRequest("GET", "/", nil), alphaPib.ID); err != nil {
		t.Fatal(err)
	}
	alpha := alphaRec.Result().Cookies()[0]
	if rec := do("/api/v1/me", alpha); rec.Code != http.StatusOK {
		t.Errorf("alpha /me: %d", rec.Code)
	}
	if rec := do("/api/v1/admin/meta", alpha); rec.Code != http.StatusForbidden {
		t.Errorf("alpha /admin/meta: %d, want 403", rec.Code)
	}
	if _, err := ps.SetEarlyAccess(ctx, 0, alphaPib.ID, false); err != nil {
		t.Fatal(err)
	}
	if rec := do("/api/v1/me", alpha); rec.Code != http.StatusForbidden {
		t.Errorf("revoked alpha /me: %d, want 403", rec.Code)
	}
	if rec := do("/api/v1/auth/options", nil); rec.Code != http.StatusOK {
		t.Errorf("options: %d", rec.Code)
	}
	var st struct {
		Closed   bool       `json:"closed"`
		LaunchAt *time.Time `json:"launch_at"`
	}
	rec := do("/api/v1/gate", nil)
	_ = json.NewDecoder(rec.Body).Decode(&st)
	if rec.Code != http.StatusOK || !st.Closed || st.LaunchAt == nil || !st.LaunchAt.Equal(at) {
		t.Errorf("gate: %d %+v", rec.Code, st)
	}

	g.now = func() time.Time { return at } // launch time: open for everyone
	h = a.Middleware(routes(handlers{auth: a, signIn: auth.Handlers{Auth: a, Pibs: ps}, gate: g}))
	if rec := do("/api/v1/me", pib); rec.Code != http.StatusOK {
		t.Errorf("open /me: %d", rec.Code)
	}
	rec = do("/api/v1/gate", nil)
	_ = json.NewDecoder(rec.Body).Decode(&st)
	if st.Closed {
		t.Errorf("gate open: %+v", st)
	}
}
