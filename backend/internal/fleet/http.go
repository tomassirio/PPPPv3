package fleet

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// ErrNoCart is CartOf's answer for a Pib with no run yet.
var ErrNoCart = errors.New("no run yet: pick a side first")

// Handlers serve the play socket. Its URL and guard are in app/routes.go; CartOf gives the
// requesting Pib's cartridge.
type Handlers struct {
	F      *Fleet
	CartOf func(context.Context) (Cart, error)
}

// Play is the Pib's own console over a WebSocket. Out: binary [kind byte][payload] for Video ('V')
// and Audio ('A'), text {"status":"restarting"}. In: text {"b":"start","d":true} per button change.
func (h Handlers) Play(w http.ResponseWriter, r *http.Request) {
	cart, err := h.CartOf(r.Context())
	if errors.Is(err, ErrNoCart) {
		web.Error(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		slog.Error("play", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	ws, err := websocket.Accept(w, r, nil) // same origin only
	if err != nil {
		return
	}
	defer ws.CloseNow()
	v := h.F.Watch(cart)
	defer v.Close()

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go func() {
		defer cancel()
		for {
			_, data, err := ws.Read(ctx)
			if err != nil {
				return
			}
			var in struct {
				B string `json:"b"`
				D bool   `json:"d"`
			}
			if json.Unmarshal(data, &in) == nil {
				v.Press(in.B, in.D)
			}
		}
	}()

	restarting := []byte(`{"status":"restarting"}`)
	for {
		select {
		case <-ctx.Done():
			return
		case m, ok := <-v.C:
			if !ok {
				ws.Close(websocket.StatusTryAgainLater, "fell behind")
				return
			}
			wctx, done := context.WithTimeout(ctx, 5*time.Second)
			if m.Kind == Restarting {
				err = ws.Write(wctx, websocket.MessageText, restarting)
			} else {
				err = ws.Write(wctx, websocket.MessageBinary, append([]byte{byte(m.Kind)}, m.Payload...))
			}
			done()
			if err != nil {
				return
			}
		}
	}
}
