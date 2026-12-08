package ground

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Handlers serve ground's HTTP side. Their URLs and guards are in app/routes.go.
type Handlers struct{ S *Service }

// Sprite serves a ghost's sheet: path values "game" (ruby, sapphire, emerald) and "sheet"
// (brendan.png or may.png).
func (h Handlers) Sprite(w http.ResponseWriter, r *http.Request) {
	gender, ok := map[string]uint8{"brendan.png": 0, "may.png": 1}[r.PathValue("sheet")]
	if !ok {
		web.Error(w, http.StatusNotFound, "no such sprite")
		return
	}
	b, err := h.S.Sheet(r.Context(), carts.Game(r.PathValue("game")), gender)
	if errors.Is(err, ErrNoSheet) {
		web.Error(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		slog.Error("sprite sheet", "game", r.PathValue("game"), "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(b)
}
