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
