// Package live is the site-wide socket (/ws/live): every signed-in tab holds one, and the brain
// pushes JSON to all of a Pib's tabs. Out only: sending stays on HTTP (CSRF, status codes), so there
// is no input to parse.
package live

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
)

const (
	sockBuffer = 64               // messages queued per socket before it counts as stuck
	pingEvery  = 30 * time.Second // under Cloudflare's 100 s idle cut
)

// Hub holds every open socket by Pib.
//
// ponytail: in one brain's memory; Redis pub/sub between brains when there are two.
type Hub struct {
	mu    sync.Mutex
	socks map[int64]map[chan []byte]bool
}

func New() *Hub { return &Hub{socks: map[int64]map[chan []byte]bool{}} }

// Send queues v, as JSON, for every open socket of pib. It never blocks: a socket this far behind is
// closed, and its client reconnects and starts again from hello.
func (h *Hub) Send(pib int64, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		slog.Error("live: message not encodable", "err", err)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.queue(pib, b)
}

// Broadcast queues v, as JSON, for every open socket: news for everyone on the site, as Send.
func (h *Hub) Broadcast(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		slog.Error("live: message not encodable", "err", err)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for pib := range h.socks {
		h.queue(pib, b)
	}
}

// queue hands b to pib's sockets, closing any that is full. h.mu is held.
func (h *Hub) queue(pib int64, b []byte) {
	for ch := range h.socks[pib] {
		select {
		case ch <- b:
		default:
			delete(h.socks[pib], ch)
			close(ch)
		}
	}
}

// Online says whether pib has a live socket open: a tab on the site.
func (h *Hub) Online(pib int64) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.socks[pib]) > 0
}

func (h *Hub) join(pib int64) chan []byte {
	ch := make(chan []byte, sockBuffer)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.socks[pib] == nil {
		h.socks[pib] = map[chan []byte]bool{}
	}
	h.socks[pib][ch] = true
	return ch
}

func (h *Hub) leave(pib int64, ch chan []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.socks[pib], ch)
	if len(h.socks[pib]) == 0 {
		delete(h.socks, pib)
	}
}

// Handler serves the socket. pibOf is the signed-in Pib (the route sits behind the signed-in guard);
// hello gives the messages a new socket gets first. Accept checks the Origin: same origin only, as
// /ws/play does.
func (h *Hub) Handler(pibOf func(context.Context) int64, hello func(ctx context.Context, pib int64) []any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer ws.CloseNow()
		pib := pibOf(r.Context())
		ch := h.join(pib) // before hello: nothing sent meanwhile is lost, it queues behind it
		defer h.leave(pib, ch)
		ctx := ws.CloseRead(r.Context()) // answers pings and the close; it ends ctx when the client goes
		write := func(b []byte) error {
			wctx, done := context.WithTimeout(ctx, 5*time.Second)
			defer done()
			return ws.Write(wctx, websocket.MessageText, b)
		}
		for _, m := range hello(ctx, pib) {
			b, err := json.Marshal(m)
			if err != nil {
				slog.Error("live: hello not encodable", "err", err)
				continue
			}
			if write(b) != nil {
				return
			}
		}
		ping := time.NewTicker(pingEvery)
		defer ping.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case b, ok := <-ch:
				if !ok {
					ws.Close(websocket.StatusTryAgainLater, "fell behind")
					return
				}
				if write(b) != nil {
					return
				}
			case <-ping.C:
				pctx, done := context.WithTimeout(ctx, 10*time.Second)
				err := ws.Ping(pctx)
				done()
				if err != nil {
					return
				}
			}
		}
	}
}
