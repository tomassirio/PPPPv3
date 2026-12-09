package turf

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Handlers serve the turf war. Their URLs and guards are in app/routes.go; PibOf gives the id of
// the Pib making the request.
type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64
	// Region is the region map as a PNG, from an uploaded cartridge; ok false while none is.
	Region func(context.Context) ([]byte, bool)
}

// RegionPNG serves the picture of Hoenn the turf map is drawn on; 404 before any cartridge is.
func (h Handlers) RegionPNG(w http.ResponseWriter, r *http.Request) {
	b, ok := h.Region(r.Context())
	if !ok {
		web.Error(w, http.StatusNotFound, "no cartridge to draw it from yet")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(b)
}

func (h Handlers) Map(w http.ResponseWriter, r *http.Request) {
	m, err := h.S.Map(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, m)
}

// Zone serves /…/zones/{id}.
func (h Handlers) Zone(w http.ResponseWriter, r *http.Request) {
	p, err := h.S.Zone(r.Context(), r.PathValue("id"))
	if errors.Is(err, ErrNoZone) {
		web.Error(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

// Team is the requesting Pib's side; 404 before they have a run.
func (h Handlers) Team(w http.ResponseWriter, r *http.Request) {
	run, err := h.S.runs.Current(r.Context(), h.PibOf(r.Context()))
	if errors.Is(err, runs.ErrNoRun) {
		web.Error(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	t, err := h.S.Team(r.Context(), run.Side)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, t)
}

// Today is the requesting Pib's base points so far today, against the cap.
func (h Handlers) Today(w http.ResponseWriter, r *http.Request) {
	used, err := h.S.Today(r.Context(), h.PibOf(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, map[string]float64{"used": used, "cap": Cap})
}

// ZoneToday is the requesting Pib's points in /…/zones/{id} since the tick, and their side's there.
func (h Handlers) ZoneToday(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := zones[id]; !ok {
		web.Error(w, http.StatusNotFound, ErrNoZone.Error())
		return
	}
	run, err := h.S.runs.Current(r.Context(), h.PibOf(r.Context()))
	if errors.Is(err, runs.ErrNoRun) {
		web.Error(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	you, side, err := h.S.Share(r.Context(), run.PibID, run.Side, id)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, map[string]float64{"you": you, "side": side})
}

func fail(w http.ResponseWriter, err error) {
	slog.Error("turf", "err", err)
	web.Error(w, http.StatusInternalServerError, "something went wrong")
}
