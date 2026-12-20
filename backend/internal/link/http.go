package link

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64
}

func (h Handlers) State(w http.ResponseWriter, r *http.Request) {
	web.JSON(w, http.StatusOK, h.S.State(h.PibOf(r.Context())))
}

func (h Handlers) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Kind       string `json:"kind"`
		MaxPlayers int    `json:"maxPlayers"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		web.Error(w, http.StatusBadRequest, "bad json")
		return
	}
	room, err := h.S.CreateRoom(h.PibOf(r.Context()), body.Kind, body.MaxPlayers)
	if err != nil {
		writeErr(w, err)
		return
	}
	web.JSON(w, http.StatusCreated, room)
}

func (h Handlers) JoinRoom(w http.ResponseWriter, r *http.Request) {
	room, err := h.S.JoinRoom(h.PibOf(r.Context()), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	web.JSON(w, http.StatusOK, room)
}

func (h Handlers) LeaveRoom(w http.ResponseWriter, r *http.Request) {
	if err := h.S.LeaveRoom(h.PibOf(r.Context())); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h Handlers) StartRoom(w http.ResponseWriter, r *http.Request) {
	sess, err := h.S.StartRoom(h.PibOf(r.Context()))
	if err != nil {
		writeErr(w, err)
		return
	}
	web.JSON(w, http.StatusOK, sess)
}

func (h Handlers) Unplug(w http.ResponseWriter, r *http.Request) {
	h.S.Unplug(h.PibOf(r.Context()))
	w.WriteHeader(http.StatusNoContent)
}

func (h Handlers) Invade(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Target int64  `json:"target"`
		Mode   string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		web.Error(w, http.StatusBadRequest, "bad json")
		return
	}
	inv, err := h.S.Invade(h.PibOf(r.Context()), body.Target, body.Mode)
	if err != nil {
		writeErr(w, err)
		return
	}
	web.JSON(w, http.StatusCreated, inv)
}

func (h Handlers) RespondInvasion(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Accept bool `json:"accept"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		web.Error(w, http.StatusBadRequest, "bad json")
		return
	}
	inv, err := h.S.RespondInvasion(h.PibOf(r.Context()), r.PathValue("id"), body.Accept)
	if err != nil {
		writeErr(w, err)
		return
	}
	web.JSON(w, http.StatusOK, inv)
}

// ResetCooldowns is an admin endpoint that clears the 1-hour invasion cooldown for one Pib
// (?pib=<id>) or for all Pibs when omitted.
func (h Handlers) ResetCooldowns(w http.ResponseWriter, r *http.Request) {
	var pib int64
	if raw := r.URL.Query().Get("pib"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			web.Error(w, http.StatusBadRequest, "bad pib")
			return
		}
		pib = id
	}
	h.S.ResetCooldown(pib)
	w.WriteHeader(http.StatusNoContent)
}

// Invite takes {"to": pib}: an invite into the caller's room.
func (h Handlers) Invite(w http.ResponseWriter, r *http.Request) {
	var body struct {
		To int64 `json:"to"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.To == 0 {
		web.Error(w, http.StatusBadRequest, "bad json")
		return
	}
	inv, err := h.S.Invite(h.PibOf(r.Context()), body.To)
	if err != nil {
		writeErr(w, err)
		return
	}
	web.JSON(w, http.StatusCreated, inv)
}

// RespondInvite takes {"accept": bool}: accepting answers with the room joined, declining with 204.
func (h Handlers) RespondInvite(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Accept bool `json:"accept"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		web.Error(w, http.StatusBadRequest, "bad json")
		return
	}
	room, err := h.S.RespondInvite(h.PibOf(r.Context()), r.PathValue("id"), body.Accept)
	if err != nil {
		writeErr(w, err)
		return
	}
	if room == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	web.JSON(w, http.StatusOK, room)
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrBadKind), errors.Is(err, ErrSelfTarget), errors.Is(err, ErrTooFewPlayers):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrRoomNotFound), errors.Is(err, ErrInvasionGone), errors.Is(err, ErrInviteGone):
		web.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrNotHost):
		web.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, ErrAlreadyInRoom), errors.Is(err, ErrNotInRoom), errors.Is(err, ErrRoomFull),
		errors.Is(err, ErrNotStanding), errors.Is(err, ErrDifferentMap), errors.Is(err, ErrSafeZone),
		errors.Is(err, ErrCooldown), errors.Is(err, ErrSameSide), errors.Is(err, ErrTooFar),
		errors.Is(err, ErrOffline), errors.Is(err, ErrBusy):
		web.Error(w, http.StatusConflict, err.Error())
	default:
		web.Error(w, http.StatusBadGateway, err.Error())
	}
}
