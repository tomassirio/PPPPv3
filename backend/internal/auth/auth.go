// Package auth signs Pibs in (Google, or the dev login), keeps their sessions and tells every
// handler who is asking.
package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

const cookieName = "pppp_session"

type Auth struct {
	sessions *Sessions
	pibs     *pibs.Service
	secure   bool // Secure cookies: the public URL is https
}

func New(s *Sessions, p *pibs.Service, secure bool) *Auth { return &Auth{s, p, secure} }

type ctxKey struct{}

// Current is the signed-in Pib of this request, if any.
func Current(ctx context.Context) (pibs.Pib, bool) {
	p, ok := ctx.Value(ctxKey{}).(pibs.Pib)
	return p, ok
}

// Middleware puts the cookie's Pib in the context; a missing or stale cookie just means nobody.
func (a *Auth) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		id, err := a.sessions.Lookup(r.Context(), c.Value)
		if err != nil {
			if !errors.Is(err, ErrNoSession) {
				slog.Warn("session lookup", "err", err)
			}
			next.ServeHTTP(w, r)
			return
		}
		p, err := a.pibs.ByID(r.Context(), id)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, p)))
	})
}

func (a *Auth) Required(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := Current(r.Context()); !ok {
			web.Error(w, http.StatusUnauthorized, "sign in first")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *Auth) Admin(next http.Handler) http.Handler {
	return a.Required(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p, _ := Current(r.Context()); p.Role != pibs.RoleAdmin {
			web.Error(w, http.StatusForbidden, "admins only")
			return
		}
		next.ServeHTTP(w, r)
	}))
}

// SignIn starts a session for the Pib and sets its cookie.
func (a *Auth) SignIn(w http.ResponseWriter, r *http.Request, pibID int64) error {
	token, err := a.sessions.Create(r.Context(), pibID)
	if err != nil {
		return err
	}
	_ = a.pibs.Seen(r.Context(), pibID)
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", HttpOnly: true, Secure: a.secure,
		SameSite: http.SameSiteLaxMode, MaxAge: int(a.sessions.ttl.Seconds()),
	})
	return nil
}
