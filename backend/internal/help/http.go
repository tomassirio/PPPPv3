package help

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Handlers serve asking, closing and marking. Their URLs and guards are in app/routes.go; PibOf gives
// the id of the Pib making the request.
type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotRookie), errors.Is(err, ErrNotMate):
		web.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, ErrNoRun):
		web.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrNotOpen):
		web.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrTooMany):
		web.Error(w, http.StatusTooManyRequests, err.Error())
	case errors.Is(err, ErrBadMark):
		web.Error(w, http.StatusBadRequest, err.Error())
	default:
		slog.Error("help", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}

// Mine serves the Pib's own open request, or null.
func (h Handlers) Mine(w http.ResponseWriter, r *http.Request) {
	req, ok, err := h.S.Open(r.Context(), h.PibOf(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	if !ok {
		web.JSON(w, http.StatusOK, nil)
		return
	}
	web.JSON(w, http.StatusOK, req)
}

// Ask opens the Pib's request: 201 with it (200 when already open); 409 {error, until} inside the cooldown.
func (h Handlers) Ask(w http.ResponseWriter, r *http.Request) {
	me := h.PibOf(r.Context())
	if req, ok, err := h.S.Open(r.Context(), me); err == nil && ok { // already asking: 200, the same request
		web.JSON(w, http.StatusOK, req)
		return
	}
	req, err := h.S.Ask(r.Context(), me)
	if errors.Is(err, ErrCooldown) {
		web.JSON(w, http.StatusConflict, map[string]any{"error": err.Error(), "until": h.S.Cooldown(r.Context(), me)})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusCreated, req)
}

// Done closes the Pib's request: 204, open or not.
func (h Handlers) Done(w http.ResponseWriter, r *http.Request) {
	if err := h.S.Done(r.Context(), h.PibOf(r.Context())); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Mark takes {kind, points} for the Pib in the path: 204.
func (h Handlers) Mark(w http.ResponseWriter, r *http.Request) {
	to, err := strconv.ParseInt(r.PathValue("pib"), 10, 64)
	if err != nil {
		web.Error(w, http.StatusBadRequest, "bad pib")
		return
	}
	var m Mark
	if err := web.Decode(r, &m); err != nil {
		fail(w, ErrBadMark)
		return
	}
	if err := h.S.Mark(r.Context(), h.PibOf(r.Context()), to, m); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
