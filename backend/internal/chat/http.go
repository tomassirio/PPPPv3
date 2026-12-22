package chat

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Handlers serve chat. Their URLs and guards are in app/routes.go; Me is the Pib asking.
type Handlers struct {
	S  *Service
	Me func(context.Context) pibs.Pib
}

// History takes ?ch=log|team|all|dm&with=<pib, for dm>&before=<line id>.
func (h Handlers) History(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	with, _ := strconv.ParseInt(q.Get("with"), 10, 64)
	before, _ := strconv.ParseInt(q.Get("before"), 10, 64)
	ls, err := h.S.History(r.Context(), h.Me(r.Context()).ID, Channel(q.Get("ch")), with, before)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, ls)
}

func (h Handlers) DMs(w http.ResponseWriter, r *http.Request) {
	cs, err := h.S.DMs(r.Context(), h.Me(r.Context()).ID)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, cs)
}

func (h Handlers) People(w http.ResponseWriter, r *http.Request) {
	ps, err := h.S.People(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, ps)
}

// Post takes {"ch": "team", "to": "", "text": "hi"}; to is a DM's receiver by handle.
func (h Handlers) Post(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Ch   Channel `json:"ch"`
		To   string  `json:"to"`
		Text string  `json:"text"`
	}
	if err := web.Decode(r, &in); err != nil {
		web.Error(w, http.StatusBadRequest, "send {ch, to, text}")
		return
	}
	l, err := h.S.Post(r.Context(), h.Me(r.Context()), in.Ch, in.To, in.Text)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusCreated, l)
}

// Delete deletes the line in path value "id".
func (h Handlers) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		err = ErrNotFound
	} else {
		err = h.S.Delete(r.Context(), h.Me(r.Context()), id)
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ClearSystem clears every system line (admin): 200 {"cleared": n}.
func (h Handlers) ClearSystem(w http.ResponseWriter, r *http.Request) {
	n, err := h.S.ClearSystem(r.Context(), h.Me(r.Context()).ID)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, map[string]int{"cleared": n})
}

func fail(w http.ResponseWriter, err error) {
	var wait WaitError
	switch {
	case errors.As(err, &wait) && wait.Muted:
		web.JSON(w, http.StatusForbidden, map[string]any{"error": "you are muted", "until": wait.Until})
	case errors.As(err, &wait):
		web.JSON(w, http.StatusTooManyRequests, map[string]any{"error": "slow down", "until": wait.Until})
	case errors.Is(err, ErrBadText), errors.Is(err, ErrTooLong), errors.Is(err, ErrBadChan), errors.Is(err, ErrNoTarget):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNoSide), errors.Is(err, ErrNotYours):
		web.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, ErrNowhere):
		web.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrNotFound):
		web.Error(w, http.StatusNotFound, err.Error())
	default:
		slog.Error("chat", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}
