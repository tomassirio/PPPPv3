package fleet

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

func TestPlay(t *testing.T) {
	f, cart := setup(t)
	defer f.Stop(context.Background())
	srv := httptest.NewServer(http.HandlerFunc(Handlers{F: f, CartOf: func(context.Context) (Cart, error) { return cart, nil }}.Play))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	ws.SetReadLimit(1 << 20)
	for kinds := map[byte]bool{}; !kinds['V'] || !kinds['A']; {
		typ, data, err := ws.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if typ == websocket.MessageBinary {
			kinds[data[0]] = true
		}
	}
	if err := ws.Write(ctx, websocket.MessageText, []byte(`{"b":"start","d":true}`)); err != nil {
		t.Fatal(err)
	}
	c := f.consoles[cart.PibID]
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		c.mu.Lock()
		keys := c.keys
		c.mu.Unlock()
		if keys == wire.Buttons["start"] {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("keys = %b", keys)
		}
	}
}

func TestPlayWithoutRun(t *testing.T) {
	h := Handlers{F: New(t.TempDir(), "unused"), CartOf: func(context.Context) (Cart, error) { return Cart{}, ErrNoCart }}
	w := httptest.NewRecorder()
	h.Play(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 404 {
		t.Fatalf("code = %d", w.Code)
	}
}

func TestAdminErrors(t *testing.T) {
	h := AdminHandlers{F: New(t.TempDir(), "unused"), RunOf: func(context.Context, int64) (int64, error) { return 0, ErrNoCart }}
	for _, tc := range []struct {
		pib, stamp string
		f          http.HandlerFunc
		code       int
	}{
		{"x", "", h.Restart, 400},
		{"3", "", h.Restart, 404},
		{"3", "", h.Snapshots, 404},
		{"3", "nope", h.Restore, 400},
		{"3", "5", h.Restore, 404},
	} {
		r := httptest.NewRequest("POST", "/", nil)
		r.SetPathValue("pib", tc.pib)
		r.SetPathValue("stamp", tc.stamp)
		w := httptest.NewRecorder()
		tc.f(w, r)
		if w.Code != tc.code {
			t.Errorf("%+v: code = %d", tc, w.Code)
		}
	}
}
