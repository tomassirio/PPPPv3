package worker

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// A fake brain drives a real console through Link: watch, stream, press, unwatch, link lost.
func TestLink(t *testing.T) {
	f, cart := setup(t)
	links := make(chan *websocket.Conn, 8)
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer s3cret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		links <- ws
		<-done
	}))
	defer srv.Close()
	defer close(done) // before Close, which waits for the handlers
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() { f.Link(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), "s3cret"); close(stopped) }()
	defer func() { cancel(); <-stopped }()

	ws := <-links
	tctx, tcancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer tcancel()
	send := func(k wire.Kind, p []byte) {
		if err := ws.Write(tctx, websocket.MessageBinary, wire.Pack(k, cart.PibID, p)); err != nil {
			t.Fatal(err)
		}
	}
	c, _ := json.Marshal(cart)
	send(wire.Watch, c)
	ws.SetReadLimit(1 << 20)
	for kinds := map[wire.Kind]bool{}; !kinds[wire.Video] || !kinds[wire.Audio]; {
		_, b, err := ws.Read(tctx)
		if err != nil {
			t.Fatal(err)
		}
		k, pib, _, err := wire.Unpack(b)
		if err != nil || pib != cart.PibID {
			t.Fatalf("pib %d, %v", pib, err)
		}
		kinds[k] = true
	}
	send(wire.Press, append([]byte{1}, "start"...))
	f.mu.Lock()
	con := f.consoles[cart.PibID]
	f.mu.Unlock()
	eventually(t, "start held", func() bool { return con.keys == wire.Buttons["start"] }, con)
	send(wire.Looks, []byte(`{"route-104":"magma"}`))
	// Not eventually(): it holds con.mu, and looksNow takes f.mu (Watch and park lock the other way round).
	for deadline := time.Now().Add(5 * time.Second); f.looksNow()["route-104"] != "magma"; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("looks not taken")
		}
	}
	send(wire.Unwatch, nil)
	eventually(t, "unwatched", func() bool { return len(con.viewers) == 0 }, con)

	ws.CloseNow() // link lost: parked with a state, then a new link
	select {
	case ws = <-links:
		ws.CloseNow()
	case <-time.After(30 * time.Second):
		t.Fatal("no new link")
	}
	if len(con.stateFiles()) == 0 {
		t.Fatal("link lost without a state")
	}
	f.mu.Lock()
	n := len(f.consoles)
	f.mu.Unlock()
	if n != 0 {
		t.Fatalf("%d consoles left after the link went", n)
	}
}

func eventually(t *testing.T, what string, ok func() bool, c *console) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		c.mu.Lock()
		yes := ok()
		c.mu.Unlock()
		if yes {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("not " + what)
		}
	}
}
