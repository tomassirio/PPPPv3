package app

import (
	"context"
	"net/http"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// windowFrames serves GET /api/v1/frames/{n}: window frame n (1–20) as a 24x24 PNG, cut from a
// cartridge (Settings' frame picker dresses every .win in it); 404 before any cartridge is.
func windowFrames(cs *carts.Service) http.HandlerFunc {
	art := cartArt(cs, "the window frames", gen3.Frames)
	return func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil || n < 1 || n > gen3.FrameCount {
			web.Error(w, http.StatusNotFound, "a frame is 1 to 20")
			return
		}
		pngs, ok := art(context.WithoutCancel(r.Context()))
		if !ok {
			web.Error(w, http.StatusNotFound, "no cartridge to cut it from yet")
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "private, max-age=86400")
		_, _ = w.Write(pngs[n-1])
	}
}
