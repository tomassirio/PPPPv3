package carts

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestHandlers(t *testing.T) {
	s, err := New(testkit.Postgres(t), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := Handlers{S: s}
	do := func(f http.HandlerFunc, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		f(w, httptest.NewRequest("POST", "/", strings.NewReader(body)))
		return w
	}
	rom := string(fakeROM(t, GameRuby))
	if w := do(h.Upload, rom); w.Code != http.StatusCreated {
		t.Fatalf("upload = %d %s", w.Code, w.Body)
	}
	if w := do(h.Upload, "homebrew"); w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "sha1") {
		t.Fatalf("homebrew = %d %s", w.Code, w.Body)
	}
	if w := do(h.List, ""); !strings.Contains(w.Body.String(), `"game":"ruby"`) {
		t.Fatalf("list = %s", w.Body)
	}
	if w := do(h.Games, ""); strings.TrimSpace(w.Body.String()) != `["ruby"]` {
		t.Fatalf("games = %s", w.Body)
	}
	big := strings.Repeat("x", maxROM+1)
	if w := do(h.Upload, big); w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("too big = %d", w.Code)
	}
}
