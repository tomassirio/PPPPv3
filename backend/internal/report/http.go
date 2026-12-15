package report

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Handlers serve the daily report. Their URLs and guards are in app/routes.go; PibOf gives the id
// of the Pib making the request; Dev (PPPP_DEV_TOOLS) lets ?day=N&streak=S preview a reward.
type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64
	Dev   bool
}

// preview is ?day=N&streak=S under dev tools; nil otherwise, or without day.
func (h Handlers) preview(r *http.Request) *Preview {
	day, err := strconv.Atoi(r.URL.Query().Get("day"))
	if !h.Dev || err != nil {
		return nil
	}
	streak, _ := strconv.Atoi(r.URL.Query().Get("streak"))
	return &Preview{Day: day, Streak: streak}
}

// Report serves the latest tick's report for the Pib; 404 before the first tick or without a run.
func (h Handlers) Report(w http.ResponseWriter, r *http.Request) {
	rep, err := h.S.Report(r.Context(), h.PibOf(r.Context()), h.preview(r))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, rep)
}

// Claim pays the latest tick's reward into the Pib's gifts: the Reward; 409 once claimed.
func (h Handlers) Claim(w http.ResponseWriter, r *http.Request) {
	rw, err := h.S.Claim(r.Context(), h.PibOf(r.Context()), h.preview(r))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, rw)
}

// Pick takes the Pib's Grand Champion pack, {"pack": "birds"}: the Pack; 409 once picked, 404 without one.
func (h Handlers) Pick(w http.ResponseWriter, r *http.Request) {
	var body struct{ Pack string }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		web.Error(w, http.StatusBadRequest, "want {\"pack\": id}")
		return
	}
	p, err := h.S.Pick(r.Context(), h.PibOf(r.Context()), body.Pack)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

// Konami pays the Konami code's gift: 200 {"item", "qty", "name"}; 409 the second time, 404 without a run.
func (h Handlers) Konami(w http.ResponseWriter, r *http.Request) {
	g, err := h.S.Konami(r.Context(), h.PibOf(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, g)
}

// Reset (dev tools) forgets the Pib's claim of the latest tick: the report plays again.
func (h Handlers) Reset(w http.ResponseWriter, r *http.Request) {
	if err := h.S.Reset(r.Context(), h.PibOf(r.Context())); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrBadPack):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrClaimed), errors.Is(err, ErrPicked), errors.Is(err, ErrKonami):
		web.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrNoTick), errors.Is(err, runs.ErrNoRun), errors.Is(err, ErrNoPack):
		web.Error(w, http.StatusNotFound, err.Error())
	default:
		slog.Error("report", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}

// Hall serves the Hall of Fame.
func (h Handlers) Hall(w http.ResponseWriter, r *http.Request) {
	hall, err := h.S.Hall(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, hall)
}
