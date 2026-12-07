// Package app is the composition root: it builds each role from its config and the domain modules.
// It is the only package that knows every other one; nothing imports it but cmd/pppp3.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/auth"
	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/postgres"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/migrations"
)

// RunBrain serves the web side until ctx ends.
func RunBrain(ctx context.Context, cfg config.Config, version string) error {
	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	defer db.Close()
	if err := postgres.Migrate(ctx, db, migrations.FS); err != nil {
		return err
	}
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer rdb.Close()

	pibsSvc := pibs.New(db)
	if err := pibsSvc.SeedAdmins(ctx, cfg.Admins); err != nil {
		return fmt.Errorf("seed admins: %w", err)
	}
	cartsSvc, err := carts.New(db, cfg.DataDir)
	if err != nil {
		return err
	}
	a := auth.New(auth.NewSessions(rdb, 30*24*time.Hour), pibsSvc, strings.HasPrefix(cfg.PublicURL, "https://"))
	var google *auth.Google
	if cfg.GoogleClientID != "" {
		if google, err = auth.NewGoogle(ctx, cfg.GoogleClientID, cfg.GoogleClientSecret,
			cfg.PublicURL+googleCallback); err != nil {
			return fmt.Errorf("google: %w", err)
		}
	} else {
		slog.Warn("PPPP_GOOGLE_CLIENT_ID is empty: Google sign-in is off")
	}
	if cfg.DevLogin {
		slog.Warn("PPPP_DEV_LOGIN is on: anyone can sign in as anyone")
	}

	mux := routes(handlers{
		auth:   a,
		signIn: auth.Handlers{Auth: a, Pibs: pibsSvc, Google: google, DevLogin: cfg.DevLogin},
		pibs:   pibs.AdminHandlers{S: pibsSvc},
		carts:  carts.Handlers{S: cartsSvc},
		runs: runs.Handlers{S: runs.New(db, cartsSvc), PibOf: func(ctx context.Context) int64 {
			p, _ := auth.Current(ctx) // behind auth.Required: always there
			return p.ID
		}},
		system: system{version: version, db: db, rdb: rdb},
	})

	// Cross-site requests that change things are refused (Sec-Fetch-Site / Origin): the CSRF guard.
	handler := http.NewCrossOriginProtection().Handler(a.Middleware(mux))
	srv := &http.Server{Addr: cfg.Addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	slog.Info("brain listening", "addr", cfg.Addr, "version", version)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
