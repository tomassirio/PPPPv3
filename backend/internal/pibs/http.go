package pibs

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// AdminRoutes serves the access-request queue. Mount it behind auth.Admin.
func AdminRoutes(s *Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/admin/access-requests", func(w http.ResponseWriter, r *http.Request) {
		reqs, err := s.PendingRequests(r.Context())
		if err != nil {
			fail(w, err)
			return
		}
		web.JSON(w, http.StatusOK, reqs)
	})
	mux.HandleFunc("POST /api/v1/admin/access-requests/{email}/approve", func(w http.ResponseWriter, r *http.Request) {
		p, err := s.Approve(r.Context(), r.PathValue("email"))
		if err != nil {
			fail(w, err)
			return
		}
		web.JSON(w, http.StatusOK, p)
	})
	mux.HandleFunc("POST /api/v1/admin/access-requests/{email}/deny", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Deny(r.Context(), r.PathValue("email")); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

func fail(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrNotFound) {
		web.Error(w, http.StatusNotFound, "no such request")
		return
	}
	slog.Error("pibs", "err", err)
	web.Error(w, http.StatusInternalServerError, "something went wrong")
}
