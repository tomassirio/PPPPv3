package fleet

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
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
				reason := "fell behind"
				if v.reason != "" {
					reason = v.reason
				}
				ws.Close(websocket.StatusTryAgainLater, reason)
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

// AdminHandlers serve the console list. Their URLs and guards are in app/routes.go. RunOf gives a
// Pib's current run (ErrNoCart without one); NameOf a Pib's name for the list.
type AdminHandlers struct {
	F      *Fleet
	RunOf  func(ctx context.Context, pib int64) (int64, error)
	NameOf func(ctx context.Context, pib int64) string
}

type consoleRow struct {
	ConsoleInfo
	Name string `json:"name"`
}

func (h AdminHandlers) Consoles(w http.ResponseWriter, r *http.Request) {
	list := h.F.List()
	out := make([]consoleRow, len(list))
	for i, c := range list {
		out[i] = consoleRow{c, h.NameOf(r.Context(), c.PibID)}
	}
	web.JSON(w, http.StatusOK, out)
}

// Restart takes the Pib from the path value "pib".
func (h AdminHandlers) Restart(w http.ResponseWriter, r *http.Request) {
	pib, ok := intPath(w, r, "pib")
	if !ok {
		return
	}
	adminFail(w, h.F.Restart(pib))
}

func (h AdminHandlers) Snapshots(w http.ResponseWriter, r *http.Request) {
	pib, ok := intPath(w, r, "pib")
	if !ok {
		return
	}
	run, err := h.RunOf(r.Context(), pib)
	if err != nil {
		adminFail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, h.F.Snapshots(pib, run))
}

// Restore takes the Pib and the state's stamp from the path values "pib" and "stamp".
func (h AdminHandlers) Restore(w http.ResponseWriter, r *http.Request) {
	pib, ok := intPath(w, r, "pib")
	if !ok {
		return
	}
	stamp, ok := intPath(w, r, "stamp")
	if !ok {
		return
	}
	run, err := h.RunOf(r.Context(), pib)
	if err == nil {
		err = h.F.Restore(pib, run, stamp)
	}
	adminFail(w, err)
}

func intPath(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	n, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil {
		web.Error(w, http.StatusBadRequest, "bad "+name)
	}
	return n, err == nil
}

// adminFail answers 204 for nil, else the error's status.
func adminFail(w http.ResponseWriter, err error) {
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, ErrNotRunning), errors.Is(err, ErrNoSnapshot):
		web.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrNoCart):
		web.Error(w, http.StatusNotFound, "no run yet")
	default:
		slog.Error("console admin", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}
