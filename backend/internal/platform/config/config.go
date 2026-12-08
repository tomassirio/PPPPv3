// Package config reads the process settings from the environment. Settings are flat PPPP_* variables;
// the Helm chart sets them, and a local run takes the defaults (docker-compose.yml's Postgres and Redis).
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr               string        // PPPP_ADDR, where the HTTP server listens
	DatabaseURL        string        // PPPP_DATABASE_URL, a postgres:// URL
	RedisAddr          string        // PPPP_REDIS_ADDR, host:port
	PublicURL          string        // PPPP_PUBLIC_URL, how browsers reach the site (OAuth redirect, Secure cookies)
	GoogleClientID     string        // PPPP_GOOGLE_CLIENT_ID; empty turns Google sign-in off
	GoogleClientSecret string        // PPPP_GOOGLE_CLIENT_SECRET
	Admins             []string      // PPPP_ADMINS, comma-separated emails made admins at start
	DevLogin           bool          // PPPP_DEV_LOGIN=true: /api/v1/auth/dev signs in as anyone. Never in production.
	DevTools           bool          // PPPP_DEV_TOOLS=true: /api/v1/dev/... (fake ghosts). Never in production.
	DataDir            string        // PPPP_DATA_DIR: ROMs (brain), saves and states (worker)
	WorkerSecret       string        // PPPP_WORKER_SECRET, the workers' key to the brain; empty: the brain runs its own
	TurfTick           string        // PPPP_TURF_TICK, the daily turf tick's time of day (HH:MM)
	TurfTZ             string        // PPPP_TURF_TZ, the time zone it is in
	BrainURL           string        // PPPP_BRAIN_URL, where workers reach the brain (ws://host:port)
	NotesPerPib        int           // PPPP_NOTES_PER_PIB: a Pib's newest notes kept, older ones go
	NotesRetention     time.Duration // PPPP_NOTES_RETENTION: a note goes after this long
}

func FromEnv() (Config, error) {
	c := Config{
		Addr:               env("PPPP_ADDR", ":8080"),
		DatabaseURL:        env("PPPP_DATABASE_URL", "postgres://pppp3:pppp3@localhost:5432/pppp3?sslmode=disable"),
		RedisAddr:          env("PPPP_REDIS_ADDR", "localhost:6380"),
		PublicURL:          strings.TrimRight(env("PPPP_PUBLIC_URL", "http://127.0.0.1:5173"), "/"),
		GoogleClientID:     os.Getenv("PPPP_GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("PPPP_GOOGLE_CLIENT_SECRET"),
		Admins:             strings.Split(os.Getenv("PPPP_ADMINS"), ","),
		DevLogin:           os.Getenv("PPPP_DEV_LOGIN") == "true",
		DevTools:           os.Getenv("PPPP_DEV_TOOLS") == "true",
		DataDir:            env("PPPP_DATA_DIR", "data"),
		WorkerSecret:       os.Getenv("PPPP_WORKER_SECRET"),
		TurfTick:           env("PPPP_TURF_TICK", "21:00"),
		TurfTZ:             env("PPPP_TURF_TZ", "America/Argentina/Buenos_Aires"),
		BrainURL:           strings.TrimRight(env("PPPP_BRAIN_URL", "ws://127.0.0.1:8080"), "/"),
	}
	if n, err := strconv.Atoi(env("PPPP_NOTES_PER_PIB", "30")); err != nil || n < 1 {
		return c, fmt.Errorf("PPPP_NOTES_PER_PIB: want a whole number above 0, got %q", os.Getenv("PPPP_NOTES_PER_PIB"))
	} else {
		c.NotesPerPib = n
	}
	if d, err := time.ParseDuration(env("PPPP_NOTES_RETENTION", "1440h")); err != nil || d <= 0 {
		return c, fmt.Errorf("PPPP_NOTES_RETENTION: want a duration above 0 (1440h), got %q", os.Getenv("PPPP_NOTES_RETENTION"))
	} else {
		c.NotesRetention = d
	}
	if c.DatabaseURL == "" || c.RedisAddr == "" {
		return c, errors.New("PPPP_DATABASE_URL and PPPP_REDIS_ADDR must not be empty")
	}
	return c, nil
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
