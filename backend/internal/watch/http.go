package watch

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Handlers serve the wall, the intel and the last frames. Their URLs and guards are in
// app/routes.go; PibOf gives the id of the Pib making the request, Admin whether they are an admin
// (who may watch anyone; nil: nobody is).
type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64
	Admin func(context.Context) bool
}

func fail(w http.ResponseWriter, err error) {
	slog.Error("watch", "err", err)
	web.Error(w, http.StatusInternalServerError, "something went wrong")
}

// Wall serves the Pib's teammates and today's spy target (Service.Wall).
func (h Handlers) Wall(w http.ResponseWriter, r *http.Request) {
	tiles, err := h.S.Wall(r.Context(), h.PibOf(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, tiles)
}

// may takes the Pib from the path value "pib" and answers 400 or 403 when it is not one the
// requesting Pib may watch (an admin may watch anyone).
func (h Handlers) may(w http.ResponseWriter, r *http.Request) (int64, bool) {
	pib, err := strconv.ParseInt(r.PathValue("pib"), 10, 64)
	if err != nil {
		web.Error(w, http.StatusBadRequest, "bad pib")
		return 0, false
	}
	if h.Admin != nil && h.Admin(r.Context()) {
		return pib, true
	}
	ok, _, err := h.S.May(r.Context(), h.PibOf(r.Context()), pib)
	if err != nil {
		fail(w, err)
		return 0, false
	}
	if !ok {
		web.Error(w, http.StatusForbidden, "you may watch your side and today's spy target only")
	}
	return pib, ok
}

// Intel serves a watched Pib's party, location and today's activity (Service.Intel).
func (h Handlers) Intel(w http.ResponseWriter, r *http.Request) {
	pib, ok := h.may(w, r)
	if !ok {
		return
	}
	run, err := h.S.runs.Current(r.Context(), pib)
	if err != nil {
		fail(w, err)
		return
	}
	v, err := h.S.Intel(r.Context(), run)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, v)
}

// Last serves a watched Pib's last frame as a PNG, its time in Last-Modified; 404 before the first.
func (h Handlers) Last(w http.ResponseWriter, r *http.Request) {
	pib, ok := h.may(w, r)
	if !ok {
		return
	}
	png, at, ok, err := h.S.Still(r.Context(), pib)
	if err != nil {
		fail(w, err)
		return
	}
	if !ok {
		web.Error(w, http.StatusNotFound, "no frame yet")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Last-Modified", at.UTC().Format(http.TimeFormat))
	_, _ = w.Write(png)
}
