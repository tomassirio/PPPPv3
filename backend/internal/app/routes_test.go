package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// The dev routes exist only with PPPP_DEV_TOOLS: 404 without, the sign-in guard with.
func TestDevRoutes(t *testing.T) {
	for on, want := range map[bool]int{false: http.StatusNotFound, true: http.StatusUnauthorized} {
		rec := httptest.NewRecorder()
		routes(handlers{devTools: on}).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/dev/ghosts", nil))
		if rec.Code != want {
			t.Errorf("dev tools %v: %d, want %d", on, rec.Code, want)
		}
	}
}
