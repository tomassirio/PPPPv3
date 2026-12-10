package score

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Handlers serve the scoreboard and trainer cards. Their URLs and guards are in app/routes.go; PibOf
// gives the id of the Pib making the request.
type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64
}

// Board serves ?side=magma|aqua (none: everyone) and ?sort= one of Sorts (none: score).
func (h Handlers) Board(w http.ResponseWriter, r *http.Request) {
	rows, err := h.S.Board(r.Context(), runs.Side(r.URL.Query().Get("side")), r.URL.Query().Get("sort"))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, rows)
}

// Card serves /…/trainers/{pib}.
func (h Handlers) Card(w http.ResponseWriter, r *http.Request) {
	pib, err := strconv.ParseInt(r.PathValue("pib"), 10, 64)
	if err != nil {
		web.Error(w, http.StatusNotFound, ErrNoScore.Error())
		return
	}
	c, err := h.S.Card(r.Context(), pib)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, c)
}

// Points serves /…/trainers/{pib}/points?before=<award id>: the next page of the card's Recent points.
func (h Handlers) Points(w http.ResponseWriter, r *http.Request) {
	pib, err1 := strconv.ParseInt(r.PathValue("pib"), 10, 64)
	before, err2 := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
	if err1 != nil || err2 != nil {
		web.Error(w, http.StatusBadRequest, "before is an award id")
		return
	}
	rs, err := h.S.History(r.Context(), pib, before)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, rs)
}

// Achievements serves ?pib=: every achievement as that Pib has it, with how many Pibs have each.
func (h Handlers) Achievements(w http.ResponseWriter, r *http.Request) {
	pib, err := strconv.ParseInt(r.URL.Query().Get("pib"), 10, 64)
	if err != nil {
		web.Error(w, http.StatusBadRequest, "pib is a Pib id")
		return
	}
	as, err := h.S.Achievements(r.Context(), pib)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, as)
}

// RecordBoard serves ?id= one of RecordKinds and ?side=magma|aqua (none: everyone), with the
// asker's row when it is below the top.
func (h Handlers) RecordBoard(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	b, err := h.S.RecordBoard(r.Context(), q.Get("id"), runs.Side(q.Get("side")), h.PibOf(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, b)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrBadSide), errors.Is(err, ErrBadSort), errors.Is(err, ErrBadRecord):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNoScore):
		web.Error(w, http.StatusNotFound, err.Error())
	default:
		slog.Error("score", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}
