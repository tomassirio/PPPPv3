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
// GET /api/v1/cries/{game}/{cry}, any of its cries: a WAV cut from it. GET /api/v1/cries/{game}/mon/{dex} is
// a Pokémon's, by its National Dex number.
func cryHandler(cs *carts.Service) http.HandlerFunc {
	type key struct {
		game carts.Game
		cry  int
		dex  uint16 // of a Pokémon's: cry is then not known yet
	}
	var mu sync.Mutex // held while one is cut, once each
	cries := make(map[key][]byte)

	cut := func(r *http.Request, g carts.Game, cry int, dex uint16) ([]byte, error) {
		mu.Lock()
		defer mu.Unlock()
		if wav, ok := cries[key{g, cry, dex}]; ok {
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
		of, ok := cry, true
		if dex != 0 {
			of, ok = gen3.CryOf(rom, dex)
		}
		if !ok {
			return nil, carts.ErrNotFound
		}
		wav, ok := gen3.CryWAV(rom, of)
		if !ok {
			return nil, errors.New("cry not found in cartridge")
		}
		cries[key{g, cry, dex}] = wav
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
		var dex uint16
		if s := r.PathValue("dex"); s != "" {
			n, err := strconv.ParseUint(s, 10, 16)
			if err != nil || n == 0 {
				web.Error(w, http.StatusNotFound, "unknown cry")
				return
			}
			dex = uint16(n)
		}
		wav, err := cut(r, g, cry, dex)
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
