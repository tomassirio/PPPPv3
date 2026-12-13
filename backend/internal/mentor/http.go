package mentor

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Handlers serve the Mentor panel and a Rookie's mentors. Their URLs and guards are in app/routes.go;
// PibOf gives the id of the Pib making the request.
type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotMentor), errors.Is(err, ErrNotRookie), errors.Is(err, ErrOtherSide):
		web.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, ErrNoRun), errors.Is(err, ErrPupilNoRun), errors.Is(err, ErrFull), errors.Is(err, ErrSwitched), errors.Is(err, ErrNoPupil),
		errors.Is(err, ErrOnce), errors.Is(err, ErrAllowance):
		web.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrBadGift):
		web.Error(w, http.StatusBadRequest, err.Error())
	default:
		slog.Error("mentor", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}

func (h Handlers) view(w http.ResponseWriter, r *http.Request, code int) {
	v, err := h.S.View(r.Context(), h.PibOf(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, code, v)
}

// Get serves the Pib's View.
func (h Handlers) Get(w http.ResponseWriter, r *http.Request) { h.view(w, r, http.StatusOK) }

// Pick takes {"pib": n}: the Pib becomes n's mentor; 200 with the View.
func (h Handlers) Pick(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Pib int64 `json:"pib"`
	}
	if err := web.Decode(r, &body); err != nil {
		web.Error(w, http.StatusBadRequest, "bad body")
		return
	}
	if err := h.S.Pick(r.Context(), h.PibOf(r.Context()), body.Pib); err != nil {
		fail(w, err)
		return
	}
	h.view(w, r, http.StatusOK)
}

// Send takes {"gift": id} (an id of List, nothing else): 201 with the View.
func (h Handlers) Send(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Gift string `json:"gift"`
	}
	if err := web.Decode(r, &body); err != nil {
		web.Error(w, http.StatusBadRequest, "bad body")
		return
	}
	if _, err := h.S.Send(r.Context(), h.PibOf(r.Context()), body.Gift); err != nil {
		fail(w, err)
		return
	}
	h.view(w, r, http.StatusCreated)
}

// Drop ends the Pib's pairing with the mentor in the path: 204, paired or not.
func (h Handlers) Drop(w http.ResponseWriter, r *http.Request) {
	m, err := strconv.ParseInt(r.PathValue("pib"), 10, 64)
	if err != nil {
		web.Error(w, http.StatusBadRequest, "bad pib")
		return
	}
	if err := h.S.Drop(r.Context(), h.PibOf(r.Context()), m); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
