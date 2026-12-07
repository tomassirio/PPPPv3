package runs

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Handlers serve the signed-in Pib's run. Their URLs and guards are in app/routes.go; PibOf gives
// the id of the Pib making the request.
type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64
	// OnSwitch, if set, is told the Pib whose active run changed (app ends their console).
	OnSwitch func(pib int64)
}

func (h Handlers) Current(w http.ResponseWriter, r *http.Request) {
	run, err := h.S.Current(r.Context(), h.PibOf(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, run)
}

func (h Handlers) Sides(w http.ResponseWriter, r *http.Request) {
	sides, err := h.S.Sides(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, sides)
}

// Start takes {"side": "magma", "game": "emerald"}.
func (h Handlers) Start(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Side Side       `json:"side"`
		Game carts.Game `json:"game"`
	}
	if err := web.Decode(r, &in); err != nil {
		web.Error(w, http.StatusBadRequest, ErrBadChoice.Error())
		return
	}
	run, err := h.S.Start(r.Context(), h.PibOf(r.Context()), in.Side, in.Game)
	if errors.Is(err, ErrSideClosed) {
		web.Error(w, http.StatusConflict, fullText(SideOf(in.Game, in.Side)))
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusCreated, run)
}

// Switch takes {"game": "sapphire", "side": ""}: side is needed only for Emerald.
func (h Handlers) Switch(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Side Side       `json:"side"`
		Game carts.Game `json:"game"`
	}
	if err := web.Decode(r, &in); err != nil {
		web.Error(w, http.StatusBadRequest, ErrBadChoice.Error())
		return
	}
	pib := h.PibOf(r.Context())
	run, err := h.S.Switch(r.Context(), pib, in.Game, in.Side)
	if err != nil {
		fail(w, err)
		return
	}
	if h.OnSwitch != nil {
		h.OnSwitch(pib)
	}
	web.JSON(w, http.StatusOK, run)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNoRun):
		web.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrBadChoice):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrHasRun), errors.Is(err, ErrSameRun), errors.Is(err, ErrTooSoon), errors.Is(err, ErrNotWeaker):
		web.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrNoCartridge):
		web.Error(w, http.StatusUnprocessableEntity, err.Error())
	default:
		slog.Error("runs", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}

// fullText tells a Pib whose side is closed what they can play instead.
func fullText(s Side) string {
	if s == Magma {
		return "Magma is full: play Sapphire, or Emerald as Aqua"
	}
	return "Aqua is full: play Ruby, or Emerald as Magma"
}
