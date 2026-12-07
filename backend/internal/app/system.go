package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// system answers the probes and the public status line.
type system struct {
	version string
	db      *pgxpool.Pool
	rdb     *redis.Client
}

type status struct {
	Version  string `json:"version"`
	Postgres string `json:"postgres"`
	Redis    string `json:"redis"`
}

func (s status) ok() bool { return s.Postgres == "ok" && s.Redis == "ok" }

func (s system) check(ctx context.Context) status {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return status{Version: s.version, Postgres: up("postgres", s.db.Ping(ctx)), Redis: up("redis", s.rdb.Ping(ctx).Err())}
}

// up is "ok" or "down"; the error itself (hosts, ports) stays in the log, not the public status.
func up(name string, err error) string {
	if err != nil {
		slog.Warn("dependency down", "dep", name, "err", err)
		return "down"
	}
	return "ok"
}

func (s system) Health(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }

func (s system) Ready(w http.ResponseWriter, r *http.Request) {
	if st := s.check(r.Context()); !st.ok() {
		web.JSON(w, http.StatusServiceUnavailable, st)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s system) Status(w http.ResponseWriter, r *http.Request) {
	web.JSON(w, http.StatusOK, s.check(r.Context()))
}
