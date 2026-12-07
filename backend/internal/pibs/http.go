package pibs

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// AdminHandlers serve the access-request queue. Their URLs and guards are in app/routes.go.
type AdminHandlers struct{ S *Service }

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
