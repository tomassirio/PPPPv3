package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// The dev routes exist only with PPPP_DEV_TOOLS: 404 without, the sign-in guard with.
func TestDevRoutes(t *testing.T) {
	for on, want := range map[bool]int{false: http.StatusNotFound, true: http.StatusUnauthorized} {
		for _, r := range []*http.Request{httptest.NewRequest(http.MethodPost, "/api/v1/dev/ghosts", nil),
			httptest.NewRequest(http.MethodDelete, "/api/v1/dev/report", nil)} {
			rec := httptest.NewRecorder()
			routes(handlers{devTools: on}).ServeHTTP(rec, r)
			if rec.Code != want {
				t.Errorf("dev tools %v: %s %s %d, want %d", on, r.Method, r.URL.Path, rec.Code, want)
			}
		}
	}
}

func TestMusicScoreRoute(t *testing.T) {
	called := false
	h := routes(handlers{
		music: func(w http.ResponseWriter, r *http.Request) {
			t.Errorf("hit music handler instead of musicScore for %s", r.URL.Path)
		},
		musicScore: func(w http.ResponseWriter, r *http.Request) {
			called = true
		},
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/music/emerald/400/score?v=1", nil))
	// Without a signed-in session, auth.Required answers 401 (never 404).
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/v1/music/emerald/400/score = %d, want 401 (route registered behind auth)", rec.Code)
	}
	if called {
		t.Fatalf("handler ran without auth")
	}
}
