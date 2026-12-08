package ground

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Handlers serve ground's HTTP side. Their URLs and guards are in app/routes.go. PibOf is the
// requesting Pib, Admin whether they are an admin.
type Handlers struct {
	S     *Service
	N     *Notes
	PibOf func(context.Context) int64
	Admin func(context.Context) bool
}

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

// NoteWords serves the composer's lists.
func (h Handlers) NoteWords(w http.ResponseWriter, r *http.Request) {
	words, err := h.N.Words(r.Context())
	if err != nil {
		noteFail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, words)
}

// LeaveNote takes a Draft and answers 201 with the note.
func (h Handlers) LeaveNote(w http.ResponseWriter, r *http.Request) {
	var d Draft
	if err := web.Decode(r, &d); err != nil {
		web.Error(w, http.StatusBadRequest, "bad note")
		return
	}
	n, err := h.N.Leave(r.Context(), h.PibOf(r.Context()), d)
	if err != nil {
		noteFail(w, err)
		return
	}
	web.JSON(w, http.StatusCreated, n)
}

// GoodNote serves …/notes/{id}/good.
func (h Handlers) GoodNote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		web.Error(w, http.StatusNotFound, ErrNoNote.Error())
		return
	}
	if err := h.N.Good(r.Context(), h.PibOf(r.Context()), id); err != nil {
		noteFail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// RemoveNote serves DELETE …/notes/{id}.
func (h Handlers) RemoveNote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		web.Error(w, http.StatusNotFound, ErrNoNote.Error())
		return
	}
	if err := h.N.Remove(r.Context(), h.PibOf(r.Context()), h.Admin(r.Context()), id); err != nil {
		noteFail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func noteFail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrBadNote):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotStanding), errors.Is(err, ErrTaken):
		web.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrOwnNote), errors.Is(err, ErrNotYours):
		web.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, ErrNoNote):
		web.Error(w, http.StatusNotFound, err.Error())
	default:
		slog.Error("notes", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}
