package turf

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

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
	// Scene is a screen of a zone in a look ("" the game's own, "magma", "aqua") as a PNG, likewise.
	Scene func(ctx context.Context, zone, look string) ([]byte, bool)
	// Stone is one of Mt. Pyre's gravestones as a PNG, likewise.
	Stone func(context.Context) ([]byte, bool)
}

// RegionPNG serves the picture of Hoenn the turf map is drawn on; 404 before any cartridge is.
func (h Handlers) RegionPNG(w http.ResponseWriter, r *http.Request) {
	b, ok := h.Region(r.Context())
	picture(w, b, ok)
}

// ScenePNG serves a screen of a zone, tinted for ?look; 404 for no such zone or look, or no cartridge.
func (h Handlers) ScenePNG(w http.ResponseWriter, r *http.Request) {
	b, ok := h.Scene(r.Context(), r.PathValue("zone"), r.URL.Query().Get("look"))
	picture(w, b, ok)
}

// StonePNG serves the gravestone the Nuzlocke map marks the fallen with; 404 before any cartridge is.
func (h Handlers) StonePNG(w http.ResponseWriter, r *http.Request) {
	b, ok := h.Stone(r.Context())
	picture(w, b, ok)
}

func picture(w http.ResponseWriter, b []byte, ok bool) {
	if !ok {
		web.Error(w, http.StatusNotFound, "no cartridge to draw it from yet")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(b)
}

// AdvanceTick (dev tools) runs the next daily tick immediately.
func (h Handlers) AdvanceTick(w http.ResponseWriter, r *http.Request) {
	at, err := h.S.AdvanceTick(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, map[string]any{"tick": at})
}

// ResetSeason (dev tools) resets season ticks & claims back to Season 1 Day 1.
func (h Handlers) ResetSeason(w http.ResponseWriter, r *http.Request) {
	at, err := h.S.ResetSeason(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, map[string]any{"tick": at})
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
	run, ok := h.run(w, r)
	if !ok {
		return
	}
	t, err := h.S.Team(r.Context(), run.Side)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, t)
}

// Today is the requesting Pib's base points so far today.
func (h Handlers) Today(w http.ResponseWriter, r *http.Request) {
	used, err := h.S.Today(r.Context(), h.PibOf(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, map[string]float64{"used": used})
}

// Rules is the turf war's rules, the worked example for the requesting Pib's side and mode (Magma's
// before they have a run).
func (h Handlers) Rules(w http.ResponseWriter, r *http.Request) {
	pib := h.PibOf(r.Context())
	run, err := h.S.runs.Current(r.Context(), pib)
	if errors.Is(err, runs.ErrNoRun) {
		run, err = runs.Run{Side: runs.Magma}, nil
	}
	if err != nil {
		fail(w, err)
		return
	}
	p, err := h.S.pibs.ByID(r.Context(), pib)
	if err != nil {
		fail(w, err)
		return
	}
	rules, err := h.S.Rules(r.Context(), run.Side, p.Mode, run.ClearedMode)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, rules)
}

// ZoneToday is the requesting Pib's points in /…/zones/{id} since the tick, and their side's there.
func (h Handlers) ZoneToday(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := zones[id]; !ok {
		web.Error(w, http.StatusNotFound, ErrNoZone.Error())
		return
	}
	run, ok := h.run(w, r)
	if !ok {
		return
	}
	sh, err := h.S.Share(r.Context(), run.PibID, run.Side, id)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, sh)
}

// ZoneFeed serves /…/zones/{id}/feed?before=<earning id>: the next page of the zone's Live.
func (h Handlers) ZoneFeed(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := zones[id]; !ok {
		web.Error(w, http.StatusNotFound, ErrNoZone.Error())
		return
	}
	h.feed(w, r, id, "")
}

// TeamFeed serves ?before=<earning id>: a page of what the requesting Pib's side earned, newest first.
func (h Handlers) TeamFeed(w http.ResponseWriter, r *http.Request) {
	run, ok := h.run(w, r)
	if ok {
		h.feed(w, r, "", run.Side)
	}
}

// YourWeek is the requesting Pib's week for their side.
func (h Handlers) YourWeek(w http.ResponseWriter, r *http.Request) {
	run, ok := h.run(w, r)
	if !ok {
		return
	}
	wk, err := h.S.Week(r.Context(), run.PibID, run.Side)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, wk)
}

// run is the requesting Pib's run; false (and a 404 or 500 written) without one.
func (h Handlers) run(w http.ResponseWriter, r *http.Request) (runs.Run, bool) {
	run, err := h.S.runs.Current(r.Context(), h.PibOf(r.Context()))
	if errors.Is(err, runs.ErrNoRun) {
		web.Error(w, http.StatusNotFound, err.Error())
		return run, false
	}
	if err != nil {
		fail(w, err)
		return run, false
	}
	return run, true
}

func (h Handlers) feed(w http.ResponseWriter, r *http.Request, zone string, side runs.Side) {
	var before int64
	if b := r.URL.Query().Get("before"); b != "" {
		var err error
		if before, err = strconv.ParseInt(b, 10, 64); err != nil {
			web.Error(w, http.StatusBadRequest, "before is an earning id")
			return
		}
	}
	es, err := h.S.Feed(r.Context(), zone, side, before)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, es)
}

func fail(w http.ResponseWriter, err error) {
	slog.Error("turf", "err", err)
	web.Error(w, http.StatusInternalServerError, "something went wrong")
}
