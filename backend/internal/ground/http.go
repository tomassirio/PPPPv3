package ground

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Handlers serve ground's HTTP side. Their URLs and guards are in app/routes.go. PibOf is the
// requesting Pib, Admin whether they are an admin.
type Handlers struct {
	S     *Service
	N     *Notes
	M     *Marks
	PibOf func(context.Context) int64
	Admin func(context.Context) bool
	// SideOf is the side of pib's active run, "" without one (footprints: the other side's).
	SideOf func(ctx context.Context, pib int64) string
}

// SpriteChoices serves the selectable character sprites for path value "game".
func (h Handlers) SpriteChoices(w http.ResponseWriter, r *http.Request) {
	game := gen3.Game(r.PathValue("game"))
	if game != gen3.Ruby && game != gen3.Sapphire && game != gen3.Emerald {
		web.Error(w, http.StatusNotFound, "unknown game")
		return
	}
	web.JSON(w, http.StatusOK, gen3.SpritesFor(game))
}

// Sprite serves a character's walking sheet: path values "game" (ruby, sapphire, emerald) and
// "sheet" (<sprite-id>.png, e.g. brendan.png, may.png, steven.png).
func (h Handlers) Sprite(w http.ResponseWriter, r *http.Request) {
	id, ok := strings.CutSuffix(r.PathValue("sheet"), ".png")
	game := gen3.Game(r.PathValue("game"))
	if !ok || id == "" || !gen3.ValidSprite(game, id) {
		web.Error(w, http.StatusNotFound, "no such sprite")
		return
	}
	b, err := h.S.SheetByID(r.Context(), carts.Game(game), id)
	if errors.Is(err, ErrNoSheet) {
		web.Error(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		slog.Error("sprite sheet", "game", game, "sprite", id, "err", err)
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

// NoteItemIcon serves /…/notes/item/{file}: "Poké Ball.png" (the name escaped), the item word's bag
// icon from the cartridge the lists come from; 404 off Emerald.
func (h Handlers) NoteItemIcon(w http.ResponseWriter, r *http.Request) {
	name, ok := strings.CutSuffix(r.PathValue("file"), ".png")
	if !ok {
		noteFail(w, ErrNoIcon)
		return
	}
	b, err := h.N.ItemIcon(r.Context(), name)
	if err != nil {
		noteFail(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(b)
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
	case errors.Is(err, ErrNoNote), errors.Is(err, ErrNoIcon):
		web.Error(w, http.StatusNotFound, err.Error())
	default:
		slog.Error("notes", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}

// markFail turns the marks' errors into answers.
func markFail(w http.ResponseWriter, err error) {
	var soon TooSoon
	switch {
	case errors.Is(err, ErrNoStain):
		web.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrNotYourStain), errors.Is(err, ErrOwnStain):
		web.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, ErrFace):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.As(err, &soon):
		web.JSON(w, http.StatusTooManyRequests, map[string]any{"error": err.Error(), "until": soon.Until})
	default:
		slog.Error("marks", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}

// React sets the caller's face on stain {id}: {"face": "like"|"love"|"haha"|"wow"|"sad"|"angry"}.
func (h Handlers) React(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Face string `json:"face"`
	}
	if err := web.Decode(r, &body); err != nil {
		web.Error(w, http.StatusBadRequest, "a face, please")
		return
	}
	pib := h.PibOf(r.Context())
	if err := h.M.React(r.Context(), r.PathValue("id"), pib, body.Face); err != nil {
		markFail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Unreact takes the caller's face back from stain {id}.
func (h Handlers) Unreact(w http.ResponseWriter, r *http.Request) {
	pib := h.PibOf(r.Context())
	if err := h.M.Unreact(r.Context(), r.PathValue("id"), pib); err != nil {
		markFail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// RemoveStain deletes stain {id}: the owner's, or any by an admin.
func (h Handlers) RemoveStain(w http.ResponseWriter, r *http.Request) {
	if err := h.M.Remove(r.Context(), r.PathValue("id"), h.PibOf(r.Context()), h.Admin(r.Context())); err != nil {
		markFail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ReplayGIF serves stain {id}'s replay; 404 without one.
func (h Handlers) ReplayGIF(w http.ResponseWriter, r *http.Request) {
	path, err := h.M.ReplayFile(r.Context(), r.PathValue("id"))
	if err != nil {
		markFail(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/gif")
	w.Header().Set("Cache-Control", "private, max-age=86400") // a stain's replay never changes
	http.ServeFile(w, r, path)
}

// Footprints is {zone: lastSeen} of the side the caller is not on; {} without a run.
func (h Handlers) Footprints(w http.ResponseWriter, r *http.Request) {
	pib := h.PibOf(r.Context())
	got, err := h.M.Footprints(r.Context(), h.SideOf(r.Context(), pib))
	if err != nil {
		markFail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, got)
}

// GoDark hides the caller from footprints for an hour: {"until"}; 429 {"error", "until"} too soon.
func (h Handlers) GoDark(w http.ResponseWriter, r *http.Request) {
	pib := h.PibOf(r.Context())
	until, err := h.M.GoDark(r.Context(), pib)
	if err != nil {
		markFail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, map[string]time.Time{"until": until})
}
