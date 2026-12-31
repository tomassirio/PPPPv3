package app

import (
	"net/http"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// gate is the launch gate: while closed, only admins get past the sign-in routes.
type gate struct {
	on  bool             // PPPP_COMING_SOON
	at  time.Time        // PPPP_LAUNCH_AT: open from then; zero, only on decides
	now func() time.Time // nil: time.Now (tests set it)
}

func gateOf(cfg config.Config) gate { return gate{on: cfg.ComingSoon, at: cfg.LaunchAt} }

// closed: the flag is on and the launch time (if any) is still ahead.
func (g gate) closed(now time.Time) bool { return g.on && (g.at.IsZero() || now.Before(g.at)) }

func (g gate) isClosed() bool {
	if g.now == nil {
		return g.closed(time.Now())
	}
	return g.closed(g.now())
}

func (g gate) launchAt() any {
	if g.at.IsZero() {
		return nil
	}
	return g.at
}

// Status is GET /api/v1/gate: {closed, launch_at}, for anyone.
func (g gate) Status(w http.ResponseWriter, _ *http.Request) {
	web.JSON(w, http.StatusOK, map[string]any{"closed": g.isClosed(), "launch_at": g.launchAt()})
}

// guard answers 403 "coming soon" to anyone without admin or alpha access while the gate is closed.
func (g gate) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if g.isClosed() && !canPassGate(r.Context()) {
			web.JSON(w, http.StatusForbidden, map[string]any{"error": "coming soon", "launch_at": g.launchAt()})
			return
		}
		next.ServeHTTP(w, r)
	})
}
