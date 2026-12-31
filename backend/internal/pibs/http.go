package pibs

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// AdminHandlers serve the access-request queue. Their URLs and guards are in app/routes.go.
type AdminHandlers struct {
	S     *Service
	PibOf func(context.Context) int64 // the admin (ev:admin's who did it); nil: 0
}

func (h AdminHandlers) ListRequests(w http.ResponseWriter, r *http.Request) {
	reqs, err := h.S.PendingRequests(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, reqs)
}

// Approve and Deny take the request's email from the path value "email".
func (h AdminHandlers) Approve(w http.ResponseWriter, r *http.Request) {
	p, err := h.S.Approve(r.Context(), r.PathValue("email"))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

func (h AdminHandlers) Deny(w http.ResponseWriter, r *http.Request) {
	if err := h.S.Deny(r.Context(), r.PathValue("email")); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func fail(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrNotFound) {
		web.Error(w, http.StatusNotFound, "no such request")
		return
	}
	slog.Error("pibs", "err", err)
	web.Error(w, http.StatusInternalServerError, "something went wrong")
}

// mutes are the admin's presets (PPPPv2's), by the "for" an admin sends; "0" lifts a mute.
var mutes = map[string]time.Duration{"10m": 10 * time.Minute, "1h": time.Hour, "24h": 24 * time.Hour, "0": 0}

// Mute takes {"for": "10m" | "1h" | "24h" | "0"} for the Pib in path value "pib".
func (h AdminHandlers) Mute(w http.ResponseWriter, r *http.Request) {
	var in struct {
		For string `json:"for"`
	}
	id, err := strconv.ParseInt(r.PathValue("pib"), 10, 64)
	if err == nil {
		err = web.Decode(r, &in)
	}
	d, ok := mutes[in.For]
	if err != nil || !ok {
		web.Error(w, http.StatusBadRequest, `mute for "10m", "1h" or "24h"; "0" unmutes`)
		return
	}
	var by int64
	if h.PibOf != nil {
		by = h.PibOf(r.Context())
	}
	p, err := h.S.Mute(r.Context(), by, id, d)
	if errors.Is(err, ErrNotFound) {
		web.Error(w, http.StatusNotFound, "no such Pib")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

// SetEarlyAccess toggles alpha access past the Coming Soon launch gate: {"on": true|false}.
func (h AdminHandlers) SetEarlyAccess(w http.ResponseWriter, r *http.Request) {
	var in struct {
		On bool `json:"on"`
	}
	id, err := strconv.ParseInt(r.PathValue("pib"), 10, 64)
	if err == nil {
		err = web.Decode(r, &in)
	}
	if err != nil {
		web.Error(w, http.StatusBadRequest, `send {"on": true} or {"on": false}`)
		return
	}
	var by int64
	if h.PibOf != nil {
		by = h.PibOf(r.Context())
	}
	p, err := h.S.SetEarlyAccess(r.Context(), by, id, in.On)
	if errors.Is(err, ErrNotFound) {
		web.Error(w, http.StatusNotFound, "no such Pib")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

// Invite pre-creates a Pib by email and optionally grants alpha access: {"email": "...", "earlyAccess": true}.
func (h AdminHandlers) Invite(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email       string `json:"email"`
		EarlyAccess bool   `json:"earlyAccess"`
	}
	if err := web.Decode(r, &in); err != nil {
		web.Error(w, http.StatusBadRequest, "enter an email address")
		return
	}
	var by int64
	if h.PibOf != nil {
		by = h.PibOf(r.Context())
	}
	p, err := h.S.Invite(r.Context(), by, in.Email, in.EarlyAccess)
	if err != nil {
		if err.Error() == "enter an email address" {
			web.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

// Get serves the Pib in the path value "pib" (admin): mode, role, mute.
func (h AdminHandlers) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("pib"), 10, 64)
	if err != nil {
		web.Error(w, http.StatusBadRequest, "bad pib")
		return
	}
	p, err := h.S.ByID(r.Context(), id)
	if errors.Is(err, ErrNotFound) {
		web.Error(w, http.StatusNotFound, "no such Pib")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

// SetMode is an admin's override of the Pib's mode, {"mode": "rookie"}: 400 no mode, 404 no such
// Pib, 409 into USOABDNTT.
func (h AdminHandlers) SetMode(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Mode string `json:"mode"`
	}
	id, err := strconv.ParseInt(r.PathValue("pib"), 10, 64)
	if err == nil {
		err = web.Decode(r, &in)
	}
	if err != nil {
		web.Error(w, http.StatusBadRequest, ErrBadMode.Error())
		return
	}
	var by int64
	if h.PibOf != nil {
		by = h.PibOf(r.Context())
	}
	p, err := h.S.AdminMode(r.Context(), by, id, in.Mode)
	switch {
	case errors.Is(err, ErrBadMode):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		web.Error(w, http.StatusNotFound, "no such Pib")
	case errors.Is(err, ErrIntoNuzlocke):
		web.Error(w, http.StatusConflict, err.Error())
	case err != nil:
		fail(w, err)
	default:
		web.JSON(w, http.StatusOK, p)
	}
}

// Handlers serve the signed-in Pib's own settings. PibOf gives the id of the Pib asking.
type Handlers struct {
	S              *Service
	PibOf          func(context.Context) int64
	ValidateSprite func(ctx context.Context, pib int64, sprite string) error
	OnSprite       func(ctx context.Context, pib int64, sprite string)
	OnAdvice       func(pib int64, on bool) // after battle advice is turned on or off
}

// SetHandle takes {"handle": "JO"}: 400 for a malformed one, 409 for a taken one.
func (h Handlers) SetHandle(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Handle string `json:"handle"`
	}
	if err := web.Decode(r, &in); err != nil {
		web.Error(w, http.StatusBadRequest, ErrBadHandle.Error())
		return
	}
	p, err := h.S.SetHandle(r.Context(), h.PibOf(r.Context()), in.Handle)
	switch {
	case errors.Is(err, ErrBadHandle):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrHandleTaken):
		web.Error(w, http.StatusConflict, err.Error())
	case err != nil:
		fail(w, err)
	default:
		web.JSON(w, http.StatusOK, p)
	}
}

// SetSprite takes {"sprite": "steven"} ("" resets to the default Brendan/May).
func (h Handlers) SetSprite(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Sprite string `json:"sprite"`
	}
	if err := web.Decode(r, &in); err != nil {
		web.Error(w, http.StatusBadRequest, "bad sprite")
		return
	}
	pib := h.PibOf(r.Context())
	if h.ValidateSprite != nil {
		if err := h.ValidateSprite(r.Context(), pib, in.Sprite); err != nil {
			web.Error(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	p, err := h.S.SetSprite(r.Context(), pib, in.Sprite)
	if err != nil {
		fail(w, err)
		return
	}
	if h.OnSprite != nil {
		h.OnSprite(r.Context(), pib, in.Sprite)
	}
	web.JSON(w, http.StatusOK, p)
}

// SetMode takes {"mode": "rookie"}, "experienced" or "nuzlocke": 400 for anything else, 409 going up.
func (h Handlers) SetMode(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Mode string `json:"mode"`
	}
	if err := web.Decode(r, &in); err != nil {
		web.Error(w, http.StatusBadRequest, ErrBadMode.Error())
		return
	}
	p, err := h.S.SetMode(r.Context(), h.PibOf(r.Context()), in.Mode)
	switch {
	case errors.Is(err, ErrBadMode):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrModeUp):
		web.Error(w, http.StatusConflict, err.Error())
	case err != nil:
		fail(w, err)
	default:
		web.JSON(w, http.StatusOK, p)
	}
}

// Tour marks the first day tour seen (done or skipped).
func (h Handlers) Tour(w http.ResponseWriter, r *http.Request) {
	p, err := h.S.Toured(r.Context(), h.PibOf(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

// SetAdvice takes {"on": false} to turn battle advice off, true to turn it back on.
func (h Handlers) SetAdvice(w http.ResponseWriter, r *http.Request) {
	var in struct {
		On bool `json:"on"`
	}
	if err := web.Decode(r, &in); err != nil {
		web.Error(w, http.StatusBadRequest, "bad advice")
		return
	}
	pib := h.PibOf(r.Context())
	p, err := h.S.SetAdvice(r.Context(), pib, in.On)
	if err != nil {
		fail(w, err)
		return
	}
	if h.OnAdvice != nil {
		h.OnAdvice(pib, in.On)
	}
	web.JSON(w, http.StatusOK, p)
}

// SetAvatar takes {"avatar": "mon:<dex>"} (see avatar.go).
func (h Handlers) SetAvatar(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Avatar string `json:"avatar"`
	}
	if err := web.Decode(r, &in); err != nil {
		web.Error(w, http.StatusBadRequest, ErrBadAvatar.Error())
		return
	}
	p, err := h.S.SetAvatar(r.Context(), h.PibOf(r.Context()), in.Avatar)
	switch {
	case errors.Is(err, ErrBadAvatar):
		web.Error(w, http.StatusBadRequest, err.Error())
	case err != nil:
		fail(w, err)
	default:
		web.JSON(w, http.StatusOK, p)
	}
}
