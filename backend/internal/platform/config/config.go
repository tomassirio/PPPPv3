// Package config reads the process settings from the environment. Settings are flat PPPP_* variables;
// the Helm chart sets them, and a local run takes the defaults (docker-compose.yml's Postgres and Redis).
package config

import (
	"errors"
	"os"
)

type Config struct {
	Addr        string // PPPP_ADDR, where the HTTP server listens
	DatabaseURL string // PPPP_DATABASE_URL, a postgres:// URL
	RedisAddr   string // PPPP_REDIS_ADDR, host:port
}

func FromEnv() (Config, error) {
	c := Config{
		Addr:        env("PPPP_ADDR", ":8080"),
		DatabaseURL: env("PPPP_DATABASE_URL", "postgres://pppp3:pppp3@localhost:5432/pppp3?sslmode=disable"),
		RedisAddr:   env("PPPP_REDIS_ADDR", "localhost:6380"),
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
