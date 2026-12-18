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

// Handlers are the sign-in endpoints. Their URLs and guards are in app/routes.go.
type Handlers struct {
	Auth     *Auth
	Pibs     *pibs.Service
	Google   *Google // nil: Google sign-in is off (no client configured)
	DevLogin bool
	Closed   func() bool // the launch gate is closed: only admins get a session (nil: open)
}

// gated: the launch gate keeps this Pib out, so no session is made.
func (rt Handlers) gated(admin bool) bool { return !admin && rt.Closed != nil && rt.Closed() }

// flowCookie carries state|nonce|PKCE verifier for the 10 minutes a Google sign-in may take.
const flowCookie = "pppp_oauth"

func random() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// GoogleStart sends the browser to Google; GoogleCallback finishes the sign-in.
func (rt Handlers) GoogleStart(w http.ResponseWriter, r *http.Request) {
	if rt.Google == nil {
		web.Error(w, http.StatusServiceUnavailable, "Google sign-in is not configured")
		return
	}
	state, nonce, verifier := random(), random(), oauth2.GenerateVerifier()
	http.SetCookie(w, &http.Cookie{Name: flowCookie, Value: state + "|" + nonce + "|" + verifier,
		Path: "/", HttpOnly: true, Secure: rt.Auth.secure, SameSite: http.SameSiteLaxMode, MaxAge: 600})
	http.Redirect(w, r, rt.Google.oauth.AuthCodeURL(state, oauth2.SetAuthURLParam("nonce", nonce),
		oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("prompt", "select_account")), http.StatusFound)
}

func (rt Handlers) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	var parts []string
	if c, err := r.Cookie(flowCookie); err == nil {
		parts = strings.Split(c.Value, "|")
	}
	if rt.Google == nil || len(parts) != 3 || r.URL.Query().Get("state") != parts[0] {
		web.Error(w, http.StatusBadRequest, "sign-in expired, try again")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: flowCookie, Path: "/", MaxAge: -1})
	email, name, picture, err := rt.Google.identity(r.Context(), r.URL.Query().Get("code"), parts[2], parts[1])
	if err != nil {
		slog.Warn("google sign-in", "err", err)
		web.Error(w, http.StatusUnauthorized, "Google sign-in failed")
		return
	}
	rt.signInEmail(w, r, email, name, picture)
}

// signInEmail lets a known Pib in; anyone else leaves an access request and waits on /pending.
func (rt Handlers) signInEmail(w http.ResponseWriter, r *http.Request, email, name, picture string) {
	p, err := rt.Pibs.ByEmail(r.Context(), email)
	if errors.Is(err, pibs.ErrNotFound) {
		if err := rt.Pibs.RequestAccess(r.Context(), email, name, picture); err != nil {
			slog.Error("access request", "err", err)
		}
		http.Redirect(w, r, "/pending", http.StatusFound)
		return
	}
	if err == nil && picture != "" && p.Avatar == "" && p.Picture != picture { // a Spinda's Picture is its drawing
		if err := rt.Pibs.SetPicture(r.Context(), p.ID, picture); err != nil {
			slog.Warn("profile picture not saved", "pib", p.ID, "err", err)
		}
	}
	if err == nil && p.Origin == pibs.OriginDev {
		if err := rt.Pibs.SetOrigin(r.Context(), p.ID, pibs.OriginGoogle); err != nil {
			slog.Warn("origin upgrade not saved", "pib", p.ID, "err", err)
		}
	}
	if err == nil && rt.gated(p.Role == pibs.RoleAdmin) {
		http.Redirect(w, r, "/", http.StatusFound) // signed straight out: the Coming soon page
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

// Options tells the sign-in page which ways in exist here.
func (rt Handlers) Options(w http.ResponseWriter, _ *http.Request) {
	web.JSON(w, http.StatusOK, map[string]bool{"google": rt.Google != nil, "dev": rt.DevLogin})
}

// Dev signs in as any email, creating the Pib; admin=true makes it an admin. Only with
// PPPP_DEV_LOGIN=true, which already lets anyone be anyone: never on a reachable host.
func (rt Handlers) Dev(w http.ResponseWriter, r *http.Request) {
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
	admin := r.URL.Query().Get("admin") == "true"
	if err == nil && admin {
		err = rt.Pibs.SeedAdmins(r.Context(), []string{email})
	}
	if err == nil && rt.gated(admin || p.Role == pibs.RoleAdmin) {
		http.Redirect(w, r, "/", http.StatusFound)
		return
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

func (rt Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		_ = rt.Auth.sessions.Delete(r.Context(), c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/", MaxAge: -1})
	w.WriteHeader(http.StatusNoContent)
}

// Me is the signed-in Pib (behind Auth.Required).
func (rt Handlers) Me(w http.ResponseWriter, r *http.Request) {
	p, _ := Current(r.Context())
	web.JSON(w, http.StatusOK, p)
}
