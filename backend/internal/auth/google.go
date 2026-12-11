package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// Google is the OIDC sign-in: authorization code with PKCE, a nonce and a verified email.
type Google struct {
	oauth    oauth2.Config
	verifier *oidc.IDTokenVerifier
}

func NewGoogle(ctx context.Context, clientID, secret, redirectURL string) (*Google, error) {
	p, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		return nil, err
	}
	return &Google{
		oauth: oauth2.Config{ClientID: clientID, ClientSecret: secret, RedirectURL: redirectURL,
			Endpoint: p.Endpoint(), Scopes: []string{oidc.ScopeOpenID, "email", "profile"}},
		verifier: p.Verifier(&oidc.Config{ClientID: clientID}),
	}, nil
}

// identity exchanges the code and returns the verified email, display name and profile picture URL.
func (g *Google) identity(ctx context.Context, code, verifier, nonce string) (email, name, picture string, err error) {
	tok, err := g.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return "", "", "", err
	}
	raw, ok := tok.Extra("id_token").(string)
	if !ok {
		return "", "", "", errors.New("no id_token")
	}
	id, err := g.verifier.Verify(ctx, raw)
	if err != nil {
		return "", "", "", err
	}
	if id.Nonce != nonce {
		return "", "", "", errors.New("nonce mismatch")
	}
	var c struct {
		Email    string `json:"email"`
		Verified bool   `json:"email_verified"`
		Name     string `json:"name"`
		Picture  string `json:"picture"`
	}
	if err := id.Claims(&c); err != nil {
		return "", "", "", err
	}
	if !c.Verified || c.Email == "" {
		return "", "", "", errors.New("email not verified")
	}
	if !strings.HasPrefix(c.Picture, "https://") {
		c.Picture = ""
	}
	return c.Email, c.Name, c.Picture, nil
}
