package carts

import (
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// maxROM is the largest upload: GBA cartridges top out at 32 MB.
const maxROM = 32 << 20

// Handlers serve the cartridges. Their URLs and guards are in app/routes.go.
type Handlers struct{ S *Service }

// Upload takes the ROM as the raw request body.
func (h Handlers) Upload(w http.ResponseWriter, r *http.Request) {
	rom, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxROM))
	if tooBig := (*http.MaxBytesError)(nil); errors.As(err, &tooBig) {
		web.Error(w, http.StatusRequestEntityTooLarge, "a GBA ROM is 32 MB at most")
		return
	}
	if err != nil {
		web.Error(w, http.StatusBadRequest, "could not read the upload")
		return
	}
	c, err := h.S.Upload(r.Context(), rom)
	if errors.Is(err, ErrUnsupported) {
		web.Error(w, http.StatusUnprocessableEntity, err.Error()+": only US Ruby, Sapphire and Emerald are supported, and US HeartGold or SoulSilver for the walking Pokémon")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusCreated, c)
}

func (h Handlers) List(w http.ResponseWriter, r *http.Request) {
	cs, err := h.S.List(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	if c, ok := h.S.followersCart(); ok {
		cs = append(cs, c)
	}
	web.JSON(w, http.StatusOK, cs)
}

// Games lists the games a Pib can start, as ["ruby", ...].
func (h Handlers) Games(w http.ResponseWriter, r *http.Request) {
	gs, err := h.S.Games(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, gs)
}

func fail(w http.ResponseWriter, err error) {
	slog.Error("carts", "err", err)
	web.Error(w, http.StatusInternalServerError, "something went wrong")
}
