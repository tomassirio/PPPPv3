package veterans

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"log/slog"
	"net/http"
	"sync"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Handlers serve the Veterans page. Their URLs and guards are in app/routes.go. Me is the signed-in
// Pib's id and email; RunOf their current run (false: none); Names the page's words; Deliver starts
// delivering the run's pending rewards (app, through fleet; it must not block).
type Handlers struct {
	S       *Service
	Me      func(context.Context) (int64, string)
	RunOf   func(context.Context, int64) (int64, bool)
	Names   func(context.Context) Names
	Deliver func(pib, run int64)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNoMon):
		web.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrLocked), errors.Is(err, ErrEgg), errors.Is(err, ErrTaken), errors.Is(err, ErrNoRun):
		web.Error(w, http.StatusConflict, err.Error())
	default:
		slog.Error("veterans", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}

func (h Handlers) view(w http.ResponseWriter, r *http.Request) {
	pib, email := h.Me(r.Context())
	run, _ := h.RunOf(r.Context(), pib)
	v, err := h.S.View(r.Context(), run, email, h.Names(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, v)
}

// Get serves the Pib's View.
func (h Handlers) Get(w http.ResponseWriter, r *http.Request) { h.view(w, r) }

// Withdraw takes {"mon": id}: the Pokémon is on its way into the PC; 200 with the View.
func (h Handlers) Withdraw(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Mon int64 `json:"mon"`
	}
	if err := web.Decode(r, &body); err != nil {
		web.Error(w, http.StatusBadRequest, "bad body")
		return
	}
	pib, email := h.Me(r.Context())
	run, ok := h.RunOf(r.Context(), pib)
	if !ok {
		fail(w, ErrNoRun)
		return
	}
	if err := h.S.Withdraw(r.Context(), run, email, body.Mon); err != nil {
		fail(w, err)
		return
	}
	h.Deliver(pib, run)
	h.view(w, r)
}

// Who serves {"v1", "v2"}: whether the signed-in Pib played v1 and has a v2 collection (the sidebar's tab).
func (h Handlers) Who(w http.ResponseWriter, r *http.Request) {
	_, email := h.Me(r.Context())
	v1, v2, err := h.S.Who(r.Context(), email)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, map[string]bool{"v1": v1, "v2": v2})
}

// ribbons is each ribbon's badge as a PNG, drawn once.
var ribbons = sync.OnceValue(func() map[string][]byte {
	out := map[string][]byte{}
	for file, v2 := range map[string]bool{"v1.png": false, "v2.png": true} {
		var b bytes.Buffer
		png.Encode(&b, gen3.RibbonBadge(v2))
		out[file] = b.Bytes()
	}
	return out
})

// Ribbon serves …/ribbon/{file}: v1.png or v2.png, the ribbon's badge.
func (h Handlers) Ribbon(w http.ResponseWriter, r *http.Request) {
	b, ok := ribbons()[r.PathValue("file")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Write(b)
}
