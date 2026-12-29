package dex

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Handlers serve the Pokédex. Their URLs and guards are in app/routes.go.
type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64 // the signed-in Pib
}

// List serves the whole Pokédex.
func (h Handlers) List(w http.ResponseWriter, r *http.Request) {
	d, err := h.S.List(r.Context(), h.PibOf(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, d)
}

// Card serves /…/dex/{n}: one species, by National Dex number.
func (h Handlers) Card(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.ParseUint(r.PathValue("n"), 10, 16)
	if err != nil {
		fail(w, ErrNoSpecies)
		return
	}
	c, err := h.S.Card(r.Context(), h.PibOf(r.Context()), uint16(n))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, c)
}

// Sprite serves /…/dex/sprite/{file}: "359.png", a species' front sprite (?shiny=1 for shiny palette).
func (h Handlers) Sprite(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("shiny") == "1" {
		h.serveSprite(w, r, h.S.SpriteShiny)
		return
	}
	h.serveSprite(w, r, h.S.Sprite)
}

// Shadow serves /…/dex/shadow/{file}: the sprite, or a silhouette when nobody has seen it yet.
func (h Handlers) Shadow(w http.ResponseWriter, r *http.Request) {
	h.serveSprite(w, r, h.S.Shadow)
}

// PublicSprite serves /…/report/sprite/{file}: front sprites for broadcast prize, pack, and
// cover legendary species even before any Pib has seen them.
func (h Handlers) PublicSprite(w http.ResponseWriter, r *http.Request) {
	h.serveSprite(w, r, h.S.PublicSprite)
}

// Icon serves /…/dex/icon/{file}: a species' party menu icon, its two frames side by side.
func (h Handlers) Icon(w http.ResponseWriter, r *http.Request) {
	h.serveSprite(w, r, h.S.Icon)
}

// Avatar serves /…/avatars/{file}: a Pib's picture.
func (h Handlers) Avatar(w http.ResponseWriter, r *http.Request) {
	h.serveSprite(w, r, h.S.Avatar)
}

func (h Handlers) serveSprite(w http.ResponseWriter, r *http.Request, load func(context.Context, uint16) ([]byte, error)) {
	file, ok := strings.CutSuffix(r.PathValue("file"), ".png")
	n, err := strconv.ParseUint(file, 10, 16)
	if !ok || err != nil {
		fail(w, ErrNoSpecies)
		return
	}
	b, err := load(r.Context(), uint16(n))
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(b)
}

// Badge serves /…/badge/{file}: "3.png", gym badge 3 (Dynamo) as the trainer card draws it.
func (h Handlers) Badge(w http.ResponseWriter, r *http.Request) {
	file, ok := strings.CutSuffix(r.PathValue("file"), ".png")
	n, err := strconv.Atoi(file)
	if !ok || err != nil {
		fail(w, ErrNoBadge)
		return
	}
	b, err := h.S.Badge(r.Context(), n)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(b)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNoSpecies), errors.Is(err, ErrNoSprite), errors.Is(err, ErrUnseen), errors.Is(err, ErrNoBadge):
		web.Error(w, http.StatusNotFound, err.Error())
	default:
		slog.Error("dex", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}
