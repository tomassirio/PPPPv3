package auth

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"golang.org/x/oauth2"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

type Routes struct {
	Auth     *Auth
	Pibs     *pibs.Service
	Google   *Google // nil: Google sign-in is off (no client configured)
	DevLogin bool
}

// flowCookie carries state|nonce|PKCE verifier for the 10 minutes a Google sign-in may take.
const flowCookie = "pppp_oauth"

func (rt Routes) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/auth/google", rt.google)
	mux.HandleFunc("GET /api/v1/auth/google/callback", rt.callback)
	mux.HandleFunc("GET /api/v1/auth/dev", rt.dev)
	mux.HandleFunc("GET /api/v1/auth/options", rt.options)
	mux.HandleFunc("POST /api/v1/auth/logout", rt.logout)
	mux.Handle("GET /api/v1/me", rt.Auth.Required(http.HandlerFunc(rt.me)))
}

func random() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func (rt Routes) google(w http.ResponseWriter, r *http.Request) {
	if rt.Google == nil {
		web.Error(w, http.StatusServiceUnavailable, "Google sign-in is not configured")
		return
	}
	state, nonce, verifier := random(), random(), oauth2.GenerateVerifier()
	http.SetCookie(w, &http.Cookie{Name: flowCookie, Value: state + "|" + nonce + "|" + verifier,
		Path: "/api/v1/auth/", HttpOnly: true, Secure: rt.Auth.secure, SameSite: http.SameSiteLaxMode, MaxAge: 600})
	http.Redirect(w, r, rt.Google.oauth.AuthCodeURL(state, oauth2.SetAuthURLParam("nonce", nonce),
		oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("prompt", "select_account")), http.StatusFound)
}

func (rt Routes) callback(w http.ResponseWriter, r *http.Request) {
	var parts []string
	if c, err := r.Cookie(flowCookie); err == nil {
		parts = strings.Split(c.Value, "|")
	}
	if rt.Google == nil || len(parts) != 3 || r.URL.Query().Get("state") != parts[0] {
		web.Error(w, http.StatusBadRequest, "sign-in expired, try again")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: flowCookie, Path: "/api/v1/auth/", MaxAge: -1})
	email, name, err := rt.Google.identity(r.Context(), r.URL.Query().Get("code"), parts[2], parts[1])
	if err != nil {
		slog.Warn("google sign-in", "err", err)
		web.Error(w, http.StatusUnauthorized, "Google sign-in failed")
		return
	}
	rt.signInEmail(w, r, email, name)
}

// signInEmail lets a known Pib in; anyone else leaves an access request and waits on /pending.
func (rt Routes) signInEmail(w http.ResponseWriter, r *http.Request, email, name string) {
	p, err := rt.Pibs.ByEmail(r.Context(), email)
	if errors.Is(err, pibs.ErrNotFound) {
		if err := rt.Pibs.RequestAccess(r.Context(), email, name); err != nil {
			slog.Error("access request", "err", err)
		}
		http.Redirect(w, r, "/pending", http.StatusFound)
		return
	}
	if err == nil {
		err = rt.Auth.SignIn(w, r, p.ID)
	}
	if err != nil {
		slog.Error("sign in", "err", err)
		web.Error(w, http.StatusInternalServerError, "sign-in failed")
		return
	}
	http.Redirect(w, r, "/", http.StatusFound)
}

// options tells the sign-in page which ways in exist here.
func (rt Routes) options(w http.ResponseWriter, _ *http.Request) {
	web.JSON(w, http.StatusOK, map[string]bool{"google": rt.Google != nil, "dev": rt.DevLogin})
}

// dev signs in as any email, creating the Pib; admin=true makes it an admin. Only with
// PPPP_DEV_LOGIN=true, which already lets anyone be anyone: never on a reachable host.
func (rt Routes) dev(w http.ResponseWriter, r *http.Request) {
	if !rt.DevLogin {
		http.NotFound(w, r)
		return
	}
	email := strings.TrimSpace(r.URL.Query().Get("email"))
	if !strings.Contains(email, "@") {
		web.Error(w, http.StatusBadRequest, "use ?email=someone@example.com")
		return
	}
	name, _, _ := strings.Cut(email, "@")
	p, err := rt.Pibs.Ensure(r.Context(), email, name)
	if err == nil && r.URL.Query().Get("admin") == "true" {
		err = rt.Pibs.SeedAdmins(r.Context(), []string{email})
	}
	if err == nil {
		err = rt.Auth.SignIn(w, r, p.ID)
	}
	if err != nil {
		slog.Error("dev login", "err", err)
		web.Error(w, http.StatusInternalServerError, "sign-in failed")
		return
	}
	http.Redirect(w, r, "/", http.StatusFound)
}

func (rt Routes) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		_ = rt.Auth.sessions.Delete(r.Context(), c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/", MaxAge: -1})
	w.WriteHeader(http.StatusNoContent)
}

func (rt Routes) me(w http.ResponseWriter, r *http.Request) {
	p, _ := Current(r.Context())
	web.JSON(w, http.StatusOK, p)
}
