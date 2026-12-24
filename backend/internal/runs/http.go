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
	// OnStart gets each new run's tone, for the live socket. Nil: nobody hears.
	OnStart func(Tone)
}

// Tones lists every active run's tone, for colouring names.
func (h Handlers) Tones(w http.ResponseWriter, r *http.Request) {
	t, err := h.S.Tones(r.Context(), 0)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, t)
}

// Current serves the Pib's run, with whether Start may still change its cartridge (repick).
func (h Handlers) Current(w http.ResponseWriter, r *http.Request) {
	run, err := h.S.Current(r.Context(), h.PibOf(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	repick, err := h.S.CanRepick(r.Context(), run)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, struct {
		Run
		Repick bool `json:"repick,omitempty"`
	}{run, repick})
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
	if t, err := h.S.Tones(r.Context(), run.PibID); err == nil && len(t) == 1 && h.OnStart != nil {
		h.OnStart(t[0])
	}
	web.JSON(w, http.StatusCreated, run)
}

// Ended serves the Pib's ended run (the Game over screen), 404 while they play or never ended one.
func (h Handlers) Ended(w http.ResponseWriter, r *http.Request) {
	run, err := h.S.Ended(r.Context(), h.PibOf(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, run)
}

// Again starts the next run after one ended: same game and side, a fresh save; 201 with it.
func (h Handlers) Again(w http.ResponseWriter, r *http.Request) {
	run, err := h.S.Again(r.Context(), h.PibOf(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	if t, err := h.S.Tones(r.Context(), run.PibID); err == nil && len(t) == 1 && h.OnStart != nil {
		h.OnStart(t[0])
	}
	web.JSON(w, http.StatusCreated, run)
}

// SeenTier takes {"grade": "B"}: the tier-up moment up to that grade was shown. 200 the run.
func (h Handlers) SeenTier(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Grade string `json:"grade"`
	}
	if err := web.Decode(r, &in); err != nil {
		web.Error(w, http.StatusBadRequest, ErrBadGrade.Error())
		return
	}
	run, err := h.S.SeenTier(r.Context(), h.PibOf(r.Context()), in.Grade)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, run)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNoRun):
		web.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrBadChoice), errors.Is(err, ErrBadGrade):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrHasRun):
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
		return "Magma is full: play Ruby, or Emerald as Aqua"
	}
	return "Aqua is full: play Sapphire, or Emerald as Magma"
}
