package alerts

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Handlers serve the bell and the email toggle. Their URLs and guards are in app/routes.go; PibOf
// gives the id of the Pib making the request.
type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64
}

// List serves ?before=<id>: a page of the Pib's alerts, newest first, with the unread count.
func (h Handlers) List(w http.ResponseWriter, r *http.Request) {
	var before int64
	if b := r.URL.Query().Get("before"); b != "" {
		var err error
		if before, err = strconv.ParseInt(b, 10, 64); err != nil {
			web.Error(w, http.StatusBadRequest, "before is an alert id")
			return
		}
	}
	p, err := h.S.List(r.Context(), h.PibOf(r.Context()), before)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

// Read takes {"upTo": id}: every alert up to it is read.
func (h Handlers) Read(w http.ResponseWriter, r *http.Request) {
	var b struct {
		UpTo int64 `json:"upTo"`
	}
	if err := web.Decode(r, &b); err != nil {
		web.Error(w, http.StatusBadRequest, "send {\"upTo\": id}")
		return
	}
	if err := h.S.Read(r.Context(), h.PibOf(r.Context()), b.UpTo); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// EmailAlerts takes {"on": bool}: the Pib's email digest of unread alerts.
func (h Handlers) EmailAlerts(w http.ResponseWriter, r *http.Request) {
	var b struct {
		On *bool `json:"on"`
	}
	if err := web.Decode(r, &b); err != nil || b.On == nil {
		web.Error(w, http.StatusBadRequest, "send {\"on\": true or false}")
		return
	}
	if err := h.S.pibs.SetEmailAlerts(r.Context(), h.PibOf(r.Context()), *b.On); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// AlertsOff takes {"off": ["flip", "mention"]}: the kinds (Toggles) the Pib turns off; the rest on.
func (h Handlers) AlertsOff(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Off []string `json:"off"`
	}
	err := web.Decode(r, &b)
	for _, k := range b.Off {
		if !slices.Contains(Toggles, Kind(k)) {
			err = errors.New("no such kind")
		}
	}
	if err != nil {
		web.Error(w, http.StatusBadRequest, `send {"off": [kinds]}: dm, mention, flip, stain, achievement, help, mentor`)
		return
	}
	p, err := h.S.pibs.SetAlertsOff(r.Context(), h.PibOf(r.Context()), b.Off)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

func fail(w http.ResponseWriter, err error) {
	if errors.Is(err, pibs.ErrNotFound) {
		web.Error(w, http.StatusNotFound, "no such pib")
		return
	}
	slog.Error("alerts", "err", err)
	web.Error(w, http.StatusInternalServerError, "something went wrong")
}
