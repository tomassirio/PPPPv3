package live

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestHub(t *testing.T) {
	h := New()
	srv := httptest.NewServer(h.Handler(
		func(context.Context) int64 { return 7 },
		func(_ context.Context, pib int64) []any { return []any{map[string]any{"t": "hello", "pib": pib}} },
	))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	read := func() string {
		typ, b, err := ws.Read(ctx)
		if err != nil || typ != websocket.MessageText {
			t.Fatalf("read: %v %v", typ, err)
		}
		return string(b)
	}
	if got := read(); got != `{"pib":7,"t":"hello"}` {
		t.Fatalf("first message %s", got)
	}
	h.Send(8, "not yours")
	h.Send(7, map[string]int{"n": 1})
	if got := read(); got != `{"n":1}` {
		t.Fatalf("got %s", got)
	}

	ws.Close(websocket.StatusNormalClosure, "")
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		h.mu.Lock()
		n := len(h.socks[7])
		h.mu.Unlock()
		if n == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("closed socket still registered")
		}
	}
}

// A socket whose queue is full is dropped, not waited for: its client reconnects and gets hello.
func TestSlowSocketDropped(t *testing.T) {
	h := New()
	ch := make(chan []byte, 1)
	h.socks[7] = map[chan []byte]bool{ch: true}
	h.Send(7, 1)
	h.Send(7, 2)
	if b := <-ch; string(b) != "1" {
		t.Fatalf("first %q", b)
	}
	if _, open := <-ch; open {
		t.Fatal("a full socket was not closed")
	}
	if len(h.socks[7]) != 0 {
		t.Fatal("a dropped socket is still registered")
	}
}

// Broadcast reaches every Pib's sockets.
func TestBroadcast(t *testing.T) {
	h := New()
	a, b := h.join(7), h.join(8)
	h.Broadcast(map[string]string{"t": "dex_first"})
	for _, ch := range []chan []byte{a, b} {
		if got := string(<-ch); got != `{"t":"dex_first"}` {
			t.Fatalf("got %s", got)
		}
	}
}

// A socket that fell behind is closed with TryAgainLater after what it had queued: the client
// reconnects and starts again from hello.
func TestHandlerFellBehind(t *testing.T) {
	h := New()
	release := make(chan struct{})
	srv := httptest.NewServer(h.Handler(
		func(context.Context) int64 { return 7 },
		func(context.Context, int64) []any { <-release; return nil }, // holds the socket before its loop
	))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		h.mu.Lock()
		n := len(h.socks[7])
		h.mu.Unlock()
		if n == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("socket never joined")
		}
	}
	for i := 0; i <= sockBuffer; i++ {
		h.Send(7, i)
	}
	close(release)
	for i := 0; ; i++ {
		if _, _, err := ws.Read(ctx); err != nil {
			if websocket.CloseStatus(err) != websocket.StatusTryAgainLater || i != sockBuffer {
				t.Fatalf("after %d messages: %v", i, err)
			}
			return
		}
	}
}
func TestOnline(t *testing.T) {
	h := New()
	ch := h.join(7)
	if !h.Online(7) || h.Online(8) {
		t.Fatal("online wrong while joined")
	}
	h.leave(7, ch)
	if h.Online(7) {
		t.Fatal("online after leaving")
	}
}
