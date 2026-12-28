package app

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"sync"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

var boxCry = map[carts.Game]int{
	carts.GameRuby:     gen3.CryGroudon,
	carts.GameSapphire: gen3.CryKyogre,
	carts.GameEmerald:  gen3.CryRayquaza,
}

// cryHandler serves GET /api/v1/cries/{game}, the cry of the legendary on the cartridge's box, and
// GET /api/v1/cries/{game}/{cry}, any of its cries: a WAV cut from it.
func cryHandler(cs *carts.Service) http.HandlerFunc {
	type key struct {
		game carts.Game
		cry  int
	}
	var mu sync.Mutex // held while one is cut, once each
	cries := make(map[key][]byte)

	cut := func(r *http.Request, g carts.Game, cry int) ([]byte, error) {
		mu.Lock()
		defer mu.Unlock()
		if wav, ok := cries[key{g, cry}]; ok {
			return wav, nil
		}
		cart, err := cs.ForGame(r.Context(), g)
		if err != nil {
			return nil, err
		}
		rom, err := cs.Load(r.Context(), cart.ID)
		if err != nil {
			return nil, err
		}
		wav, ok := gen3.CryWAV(rom, cry)
		if !ok {
			return nil, errors.New("cry not found in cartridge")
		}
		cries[key{g, cry}] = wav
		return wav, nil
	}

	return func(w http.ResponseWriter, r *http.Request) {
		g := carts.Game(r.PathValue("game"))
		cry, ok := boxCry[g]
		if !ok {
			web.Error(w, http.StatusNotFound, "unknown game")
			return
		}
		if s := r.PathValue("cry"); s != "" {
			n, err := strconv.Atoi(s)
			if err != nil || n < 0 || n >= gen3.CryCount {
				web.Error(w, http.StatusNotFound, "unknown cry")
				return
			}
			cry = n
		}
		wav, err := cut(r, g, cry)
		switch {
		case r.Context().Err() != nil:
			return
		case errors.Is(err, carts.ErrNotFound):
			web.Error(w, http.StatusNotFound, "cartridge not found")
			return
		case err != nil:
			slog.Error("cry", "game", g, "err", err)
			web.Error(w, http.StatusInternalServerError, "could not read the cry")
			return
		}
		w.Header().Set("Content-Type", "audio/wav")
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		w.Header().Set("Content-Length", strconv.Itoa(len(wav)))
		_, _ = w.Write(wav)
	}
}
