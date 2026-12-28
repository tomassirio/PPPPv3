package fleet

import (
	"context"
	"crypto/subtle"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/coder/websocket"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// ErrNoCart is CartOf's answer for a Pib with no run yet.
var ErrNoCart = errors.New("no run yet: pick a side first")

// Handlers serve the play socket and the workers' link. Their URLs and guards are in app/routes.go;
// CartOf gives the requesting Pib's cartridge, Secret is the workers' (PPPP_WORKER_SECRET).
//
// MayWatch says whether the requesting Pib may watch pib, and whether pib is their spy target.
// OnReset, if set, runs after a Reset went through.
type Handlers struct {
	F        *Fleet
	CartOf   func(context.Context) (Cart, error)
	Secret   string
	MayWatch func(ctx context.Context, pib int64) (ok, spy bool, err error)
	// Ground, if set, gives a watch socket the watched Pib's ground parts (ground.Service.Watch: ghosts,
	// notes, marks, borders, as their /play gets them), JSON text beside the frames; spy: a spy target.
	Ground  func(pib int64, spy bool) (parts <-chan any, stop func())
	OnReset func(context.Context, Cart)
}

// Worker is a worker's link (worker.Fleet.Link), authenticated by "Authorization: Bearer <Secret>".
func (h Handlers) Worker(w http.ResponseWriter, r *http.Request) {
	if h.Secret == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+h.Secret)) != 1 {
		web.Error(w, http.StatusUnauthorized, "wrong worker secret")
		return
	}
	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer ws.CloseNow()
	slog.Info("worker linked", "addr", r.RemoteAddr)
	err = h.F.serve(r.Context(), ws)
	slog.Warn("worker lost: its consoles count as parked", "addr", r.RemoteAddr, "err", err)
}

// Reset power-cycles the signed-in Pib's own GBA (keeping the .sav battery save intact).
func (h Handlers) Reset(w http.ResponseWriter, r *http.Request) {
	cart, err := h.CartOf(r.Context())
	if errors.Is(err, ErrNoCart) {
		web.Error(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		slog.Error("reset", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	err = h.F.Reset(cart.PibID)
	if err == nil && h.OnReset != nil {
		h.OnReset(r.Context(), cart)
	}
	adminFail(w, err)
}

// Play is the Pib's own console over a WebSocket. Out: binary [kind byte][payload] for Video ('V')
// and Audio ('A'), text {"status":"restarting"}, {"toast":"..."} and {"zone","name","look"} (the
// zone the Pib stands in and its holder, null for nobody or contested). In: text {"b":"start","d":true} per button change.
// The query's utc is the browser's minutes east of UTC, for the game's clock; without a real one the
// clock opens at the game's own time.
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
	if m, err := strconv.Atoi(r.URL.Query().Get("utc")); err == nil && m >= -12*60 && m <= 14*60 {
		cart.UTCOffset = &m
	}
	ws, err := websocket.Accept(w, r, nil) // same origin only
	if err != nil {
		return
	}
	defer ws.CloseNow()
	v, err := h.F.Watch(cart)
	if err != nil {
		ws.Close(websocket.StatusTryAgainLater, err.Error())
		return
	}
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
			switch m.Kind {
			case wire.Restarting:
				err = ws.Write(wctx, websocket.MessageText, restarting)
			case wire.Toast:
				err = ws.Write(wctx, websocket.MessageText, m.Payload)
			case wire.Music:
				if len(m.Payload) >= 6 {
					id := binary.LittleEndian.Uint16(m.Payload[0:2])
					ms := binary.LittleEndian.Uint32(m.Payload[2:6])
					err = ws.Write(wctx, websocket.MessageText, fmt.Appendf(nil, `{"music":%d,"musicMs":%d}`, id, ms))
				} else if len(m.Payload) == 2 {
					id := binary.LittleEndian.Uint16(m.Payload)
					err = ws.Write(wctx, websocket.MessageText, fmt.Appendf(nil, `{"music":%d}`, id))
				}
			case wire.Effect:
				if len(m.Payload) == 4 {
					err = ws.Write(wctx, websocket.MessageText, fmt.Appendf(nil, `{"fx":%d,"cry":%t,"on":%d}`,
						binary.LittleEndian.Uint16(m.Payload[2:]), m.Payload[1] == 1, m.Payload[0]))
				}
			default:
				err = ws.Write(wctx, websocket.MessageBinary, append([]byte{byte(m.Kind)}, m.Payload...))
			}
			done()
			if err != nil {
				return
			}
		}
	}
}

// Watch is a read-only stream of the Pib in the path value "pib" (403 unless MayWatch, asked on
// every open): binary 'V' frames as Play sends them, from a key frame on; no audio, no toasts, and
// whatever the browser sends is ignored. It closes StatusOffline when nobody plays that console (at
// once, or when the player leaves) and StatusSpyOver when the tick picks another spy target.
func (h Handlers) Watch(w http.ResponseWriter, r *http.Request) {
	pib, ok := intPath(w, r, "pib")
	if !ok {
		return
	}
	ok, spy, err := h.MayWatch(r.Context(), pib)
	if err != nil {
		slog.Error("watch", "pib", pib, "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	if !ok {
		web.Error(w, http.StatusForbidden, "you may watch your side and today's spy target only")
		return
	}
	ws, err := websocket.Accept(w, r, nil) // same origin only
	if err != nil {
		return
	}
	defer ws.CloseNow()
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go func() { // read only: whatever the browser sends is read and dropped, never reaches the console
		defer cancel()
		for {
			if _, _, err := ws.Read(ctx); err != nil {
				return
			}
		}
	}()
	v, ok := h.F.Spectate(pib, spy)
	if !ok {
		ws.Close(StatusOffline, "offline")
		return
	}
	defer v.Close()
	var parts <-chan any // nil without Ground: never ready
	if h.Ground != nil {
		var stop func()
		parts, stop = h.Ground(pib, spy)
		defer stop()
	}
	for {
		select {
		case <-ctx.Done():
			return
		case p := <-parts:
			b, err := json.Marshal(p) // ponytail: once per spectator; marshal once per part if crowds watch one Pib
			if err != nil {
				continue
			}
			wctx, done := context.WithTimeout(ctx, 5*time.Second)
			err = ws.Write(wctx, websocket.MessageText, b)
			done()
			if err != nil {
				return
			}
		case m, ok := <-v.C:
			if !ok {
				ws.Close(websocket.StatusCode(v.code), map[int]string{StatusSpyOver: "a new spy target"}[v.code])
				return
			}
			wctx, done := context.WithTimeout(ctx, 5*time.Second)
			err := ws.Write(wctx, websocket.MessageBinary, append([]byte{byte(m.Kind)}, m.Payload...))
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
	snaps, err := h.F.Snapshots(pib, run)
	if err != nil {
		adminFail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, snaps)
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

// Workers serves every linked worker: name, cores, load, consoles placed.
func (h AdminHandlers) Workers(w http.ResponseWriter, r *http.Request) {
	web.JSON(w, http.StatusOK, h.F.Workers())
}

// Save writes a state of the running console of the Pib in path value "pib": 204, 404 not running.
func (h AdminHandlers) Save(w http.ResponseWriter, r *http.Request) {
	pib, ok := intPath(w, r, "pib")
	if !ok {
		return
	}
	adminFail(w, h.F.Save(pib))
}

// Close parks the console of the Pib in path value "pib": 204, 404 not running.
func (h AdminHandlers) Close(w http.ResponseWriter, r *http.Request) {
	pib, ok := intPath(w, r, "pib")
	if !ok {
		return
	}
	adminFail(w, h.F.Close(pib))
}

// Sav serves the current run's .sav of the Pib in path value "pib" as a download, its time in
// Last-Modified; 404 before the game's first save or without a run.
func (h AdminHandlers) Sav(w http.ResponseWriter, r *http.Request) {
	pib, ok := intPath(w, r, "pib")
	if !ok {
		return
	}
	run, err := h.RunOf(r.Context(), pib)
	var s Sav
	if err == nil {
		s, err = h.F.Sav(pib, run)
	}
	if err != nil {
		adminFail(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="pib%d-run%d.sav"`, pib, run))
	w.Header().Set("Last-Modified", s.Time.UTC().Format(http.TimeFormat))
	_, _ = w.Write(s.Data)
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
	case errors.Is(err, ErrNoWorker):
		web.Error(w, http.StatusServiceUnavailable, err.Error())
	default:
		slog.Error("console admin", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}
