// Package app is the composition root: it builds each role from its config and the domain modules.
// It is the only package that knows every other one; nothing imports it but cmd/pppp3.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/auth"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/postgres"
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
	a := auth.New(auth.NewSessions(rdb, 30*24*time.Hour), pibsSvc, strings.HasPrefix(cfg.PublicURL, "https://"))
	var google *auth.Google
	if cfg.GoogleClientID != "" {
		if google, err = auth.NewGoogle(ctx, cfg.GoogleClientID, cfg.GoogleClientSecret,
			cfg.PublicURL+"/api/v1/auth/google/callback"); err != nil {
			return fmt.Errorf("google: %w", err)
		}
	} else {
		slog.Warn("PPPP_GOOGLE_CLIENT_ID is empty: Google sign-in is off")
	}
	if cfg.DevLogin {
		slog.Warn("PPPP_DEV_LOGIN is on: anyone can sign in as anyone")
	}

	mux := http.NewServeMux()
	auth.Routes{Auth: a, Pibs: pibsSvc, Google: google, DevLogin: cfg.DevLogin}.Register(mux)
	mux.Handle("/api/v1/admin/", a.Admin(pibs.AdminRoutes(pibsSvc)))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if s := check(r.Context(), version, db, rdb); !s.ok() {
			writeJSON(w, http.StatusServiceUnavailable, s)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /api/v1/status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, check(r.Context(), version, db, rdb))
	})
	mux.Handle("GET /metrics", promhttp.Handler()) // scraped in-cluster; nginx does not expose it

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

type status struct {
	Version  string `json:"version"`
	Postgres string `json:"postgres"`
	Redis    string `json:"redis"`
}

func (s status) ok() bool { return s.Postgres == "ok" && s.Redis == "ok" }

func check(ctx context.Context, version string, db *pgxpool.Pool, rdb *redis.Client) status {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return status{Version: version, Postgres: up("postgres", db.Ping(ctx)), Redis: up("redis", rdb.Ping(ctx).Err())}
}

// up is "ok" or "down"; the error itself (hosts, ports) stays in the log, not the public status.
func up(name string, err error) string {
	if err != nil {
		slog.Warn("dependency down", "dep", name, "err", err)
		return "down"
	}
	return "ok"
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
