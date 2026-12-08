// Package config reads the process settings from the environment. Settings are flat PPPP_* variables;
// the Helm chart sets them, and a local run takes the defaults (docker-compose.yml's Postgres and Redis).
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	Addr               string   // PPPP_ADDR, where the HTTP server listens
	DatabaseURL        string   // PPPP_DATABASE_URL, a postgres:// URL
	RedisAddr          string   // PPPP_REDIS_ADDR, host:port
	PublicURL          string   // PPPP_PUBLIC_URL, how browsers reach the site (OAuth redirect, Secure cookies)
	GoogleClientID     string   // PPPP_GOOGLE_CLIENT_ID; empty turns Google sign-in off
	GoogleClientSecret string   // PPPP_GOOGLE_CLIENT_SECRET
	Admins             []string // PPPP_ADMINS, comma-separated emails made admins at start
	DevLogin           bool     // PPPP_DEV_LOGIN=true: /api/v1/auth/dev signs in as anyone. Never in production.
	DevTools           bool     // PPPP_DEV_TOOLS=true: /api/v1/dev/... (fake ghosts). Never in production.
	DataDir            string   // PPPP_DATA_DIR: ROMs (brain), saves and states (worker)
	WorkerSecret       string   // PPPP_WORKER_SECRET, the workers' key to the brain; empty: the brain runs its own
	TurfTick           string   // PPPP_TURF_TICK, the daily turf tick's time of day (HH:MM)
	TurfTZ             string   // PPPP_TURF_TZ, the time zone it is in
	BrainURL           string   // PPPP_BRAIN_URL, where workers reach the brain (ws://host:port)

	MailEnabled     bool          // PPPP_MAIL_ENABLED=true mails the alert digests; otherwise they are only logged
	MailHost        string        // PPPP_MAIL_HOST, the SMTP relay (STARTTLS)
	MailPort        string        // PPPP_MAIL_PORT
	MailUsername    string        // PPPP_MAIL_USERNAME, the relay login (not a secret)
	MailPassword    string        // PPPP_MAIL_PASSWORD, a Brevo SMTP key (secret, from ppppv3-backend-env)
	MailFrom        string        // PPPP_MAIL_FROM, "Name <address>"
	MailEvery       time.Duration // PPPP_MAIL_EVERY, at most one digest per Pib this often
	AlertsRetention time.Duration // PPPP_ALERTS_RETENTION, how long alerts are kept; 0 = forever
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
		MailEnabled:        os.Getenv("PPPP_MAIL_ENABLED") == "true",
		MailHost:           env("PPPP_MAIL_HOST", "smtp-relay.brevo.com"),
		MailPort:           env("PPPP_MAIL_PORT", "587"),
		MailUsername:       os.Getenv("PPPP_MAIL_USERNAME"),
		MailPassword:       os.Getenv("PPPP_MAIL_PASSWORD"),
		MailFrom:           env("PPPP_MAIL_FROM", "PPPPv3 <pppp-v3@tomassir.io>"),
	}
	if c.DatabaseURL == "" || c.RedisAddr == "" {
		return c, errors.New("PPPP_DATABASE_URL and PPPP_REDIS_ADDR must not be empty")
	}
	var err error
	if c.MailEvery, err = duration("PPPP_MAIL_EVERY", "1h"); err != nil {
		return c, err
	}
	if c.AlertsRetention, err = duration("PPPP_ALERTS_RETENTION", "720h"); err != nil {
		return c, err
	}
	return c, nil
}

// duration reads a Go duration (time.ParseDuration: 90s, 10m, 720h).
func duration(key, fallback string) (time.Duration, error) {
	d, err := time.ParseDuration(env(key, fallback))
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return d, nil
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
