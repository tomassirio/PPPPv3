package feed

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Handlers serve progress. Their URLs and guards are in app/routes.go; RunOf gives the requesting
// Pib's run id (ok false: no run).
type Handlers struct {
	S     *Service
	RunOf func(context.Context) (int64, bool)
}

// Mine is the signed-in Pib's progress; 404 before they have a run or a first snapshot.
func (h Handlers) Mine(w http.ResponseWriter, r *http.Request) {
	run, ok := h.RunOf(r.Context())
	if !ok {
		web.Error(w, http.StatusNotFound, ErrNotFound.Error())
		return
	}
	p, err := h.S.Progress(r.Context(), run)
	if errors.Is(err, ErrNotFound) {
		web.Error(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		slog.Error("feed", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	web.JSON(w, http.StatusOK, p)
}
