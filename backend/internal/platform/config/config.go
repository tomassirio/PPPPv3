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
	Addr               string    // PPPP_ADDR, where the HTTP server listens
	DatabaseURL        string    // PPPP_DATABASE_URL, a postgres:// URL
	RedisAddr          string    // PPPP_REDIS_ADDR, host:port
	PublicURL          string    // PPPP_PUBLIC_URL, how browsers reach the site (OAuth redirect, Secure cookies)
	GoogleClientID     string    // PPPP_GOOGLE_CLIENT_ID; empty turns Google sign-in off
	GoogleClientSecret string    // PPPP_GOOGLE_CLIENT_SECRET
	Admins             []string  // PPPP_ADMINS, comma-separated emails made admins at start
	DevLogin           bool      // PPPP_DEV_LOGIN=true: /api/v1/auth/dev signs in as anyone. Never in production.
	DevTools           bool      // PPPP_DEV_TOOLS=true: /api/v1/dev/... (fake ghosts). Never in production.
	DataDir            string    // PPPP_DATA_DIR: ROMs (brain), saves and states (worker)
	WorkerSecret       string    // PPPP_WORKER_SECRET, the workers' key to the brain; empty: the brain runs its own
	TurfTick           string    // PPPP_TURF_TICK, the daily turf tick's time of day (HH:MM)
	TurfTZ             string    // PPPP_TURF_TZ, the time zone it is in
	Seasons            bool      // PPPP_SEASONS=true: the war runs in seasons (4d); false, the old endless weekly war
	SeasonStart        string    // PPPP_SEASON_START, the date (YYYY-MM-DD) whose tick opens Season 1
	SeasonTicks        int       // PPPP_SEASON_TICKS, a season's length in ticks
	SeasonCycle        int       // PPPP_SEASON_CYCLE, seasons per cycle: prizes, then the Grand Champion
	SeasonNewCycle     bool      // PPPP_SEASON_NEW_CYCLE=true: after a Grand Champion, start over at the first prize
	SeasonJackpots     int       // PPPP_SEASON_JACKPOTS (2): zones each new season makes ×10 in the map share; 0 none, at most 5
	TurfWeather        bool      // PPPP_TURF_WEATHER=true: the zone holder's weather in the games (off: only the tint)
	Spy                bool      // PPPP_SPY ("true" default): each tick picks each side's spy target (team watch)
	BrainURL           string    // PPPP_BRAIN_URL, where workers reach the brain (ws://host:port)
	ComingSoon         bool      // PPPP_COMING_SOON=true: the launch gate; only admins get in
	LaunchAt           time.Time // PPPP_LAUNCH_AT (2006-01-02T15:04 in PPPP_TURF_TZ): the gate opens by itself; zero: only the flag decides

	// Chat (social plan 2)
	ChatMaxLen       int           // PPPP_CHAT_MAX_LEN, the longest chat line in runes
	ChatEvery        time.Duration // PPPP_CHAT_EVERY, at most one line per Pib this often
	MassMentionEvery time.Duration // PPPP_MASS_MENTION_EVERY, at most one @team or @all per Pib this often
	ChatRetention    time.Duration // PPPP_CHAT_RETENTION, how long lines are kept; 0 keeps them forever

	// Alerts (social plan 3)
	MailEnabled     bool          // PPPP_MAIL_ENABLED=true mails the alert digests; otherwise they are only logged
	MailHost        string        // PPPP_MAIL_HOST, the SMTP relay (STARTTLS)
	MailPort        string        // PPPP_MAIL_PORT
	MailUsername    string        // PPPP_MAIL_USERNAME, the relay login (not a secret)
	MailPassword    string        // PPPP_MAIL_PASSWORD, a Brevo SMTP key (secret, from ppppv3-backend-env)
	MailFrom        string        // PPPP_MAIL_FROM, "Name <address>"
	MailEvery       time.Duration // PPPP_MAIL_EVERY, at most one digest per Pib this often
	AlertsRetention time.Duration // PPPP_ALERTS_RETENTION, how long alerts are kept; 0 = forever

	// Notes (social plan 4)
	NotesPerPib    int           // PPPP_NOTES_PER_PIB: a Pib's newest notes kept, older ones go
	NotesRetention time.Duration // PPPP_NOTES_RETENTION: a note goes after this long (above 0)

	// Stains and footprints (social plan 5)
	StainsFor     time.Duration // PPPP_STAINS_RETENTION, a bloodstain's life (168h)
	StainsPerPib  int           // PPPP_STAINS_PER_PIB, a Pib's newest kept (10)
	FootprintsFor time.Duration // PPPP_FOOTPRINTS_WINDOW, the turf map's enemy footprints (6h)
	StepsFor      time.Duration // PPPP_STEPS_WINDOW, prints in the game, fading over it (1h)
	StepsPerMap   int           // PPPP_FOOTPRINTS_PER_MAP, a map's newest prints kept (300)
	DarkFor       time.Duration // PPPP_DARK_FOR, how long going dark hides a Pib (1h)
	DarkEvery     time.Duration // PPPP_DARK_EVERY, how often a Pib may go dark (24h)

	WhatNowStuck time.Duration // PPPP_WHATNOW_STUCK: play time on one step before What now? opens for a Rookie (1h)

	EventsKeep time.Duration // PPPP_EVENTS_KEEP: events younger than this stay in Redis; `pppp3 archive` moves whole older days to files (360h)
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
		TurfTick:           env("PPPP_TURF_TICK", "00:00"),
		TurfTZ:             env("PPPP_TURF_TZ", "America/Argentina/Buenos_Aires"),
		Seasons:            env("PPPP_SEASONS", "true") == "true",
		SeasonStart:        env("PPPP_SEASON_START", "2026-12-14"),
		SeasonNewCycle:     os.Getenv("PPPP_SEASON_NEW_CYCLE") == "true",
		TurfWeather:        os.Getenv("PPPP_TURF_WEATHER") == "true",
		Spy:                env("PPPP_SPY", "true") == "true",
		BrainURL:           strings.TrimRight(env("PPPP_BRAIN_URL", "ws://127.0.0.1:8080"), "/"),
		ComingSoon:         os.Getenv("PPPP_COMING_SOON") == "true",
		MailEnabled:        os.Getenv("PPPP_MAIL_ENABLED") == "true",
		MailHost:           env("PPPP_MAIL_HOST", "smtp-relay.brevo.com"),
		MailPort:           env("PPPP_MAIL_PORT", "587"),
		MailUsername:       os.Getenv("PPPP_MAIL_USERNAME"),
		MailPassword:       os.Getenv("PPPP_MAIL_PASSWORD"),
		MailFrom:           env("PPPP_MAIL_FROM", "PPPPv3 <pppp-v3@tomassir.io>"),
	}
	var errs []error
	num := func(key string, fallback int) int {
		n, err := strconv.Atoi(env(key, strconv.Itoa(fallback)))
		if err != nil || n < 1 {
			errs = append(errs, fmt.Errorf("%s: want a whole number of at least 1", key))
		}
		return n
	}
	dur := func(key string, fallback time.Duration) time.Duration {
		d, err := time.ParseDuration(env(key, fallback.String()))
		if err != nil || d < 0 {
			errs = append(errs, fmt.Errorf("%s: want a duration such as 1s, 10m or 4320h", key))
		}
		return d
	}
	c.SeasonTicks = num("PPPP_SEASON_TICKS", 7)
	c.SeasonCycle = num("PPPP_SEASON_CYCLE", 5)
	if n, err := strconv.Atoi(env("PPPP_SEASON_JACKPOTS", "2")); err != nil || n < 0 || n > 5 {
		errs = append(errs, errors.New("PPPP_SEASON_JACKPOTS: want 0 to 5"))
	} else {
		c.SeasonJackpots = n
	}
	c.ChatMaxLen = num("PPPP_CHAT_MAX_LEN", 300)
	c.ChatEvery = dur("PPPP_CHAT_EVERY", time.Second)
	c.MassMentionEvery = dur("PPPP_MASS_MENTION_EVERY", 10*time.Minute)
	c.ChatRetention = dur("PPPP_CHAT_RETENTION", 180*24*time.Hour)
	c.MailEvery = dur("PPPP_MAIL_EVERY", time.Hour)
	c.AlertsRetention = dur("PPPP_ALERTS_RETENTION", 720*time.Hour)
	c.NotesPerPib = num("PPPP_NOTES_PER_PIB", 30)
	if c.NotesRetention = dur("PPPP_NOTES_RETENTION", 1440*time.Hour); c.NotesRetention == 0 {
		errs = append(errs, errors.New("PPPP_NOTES_RETENTION: want a duration above 0 (1440h)"))
	}
	if c.DatabaseURL == "" || c.RedisAddr == "" {
		errs = append(errs, errors.New("PPPP_DATABASE_URL and PPPP_REDIS_ADDR must not be empty"))
	}
	pos := func(key string, fallback time.Duration) time.Duration { // dur, and above 0
		d := dur(key, fallback)
		if d == 0 {
			errs = append(errs, fmt.Errorf("%s: want a duration above 0", key))
		}
		return d
	}
	c.StainsFor = pos("PPPP_STAINS_RETENTION", 168*time.Hour)
	c.StainsPerPib = num("PPPP_STAINS_PER_PIB", 10)
	c.FootprintsFor = pos("PPPP_FOOTPRINTS_WINDOW", 6*time.Hour)
	c.StepsFor = pos("PPPP_STEPS_WINDOW", time.Hour)
	c.StepsPerMap = num("PPPP_FOOTPRINTS_PER_MAP", 300)
	c.DarkFor = pos("PPPP_DARK_FOR", time.Hour)
	c.DarkEvery = pos("PPPP_DARK_EVERY", 24*time.Hour)
	c.WhatNowStuck = pos("PPPP_WHATNOW_STUCK", time.Hour)
	c.EventsKeep = pos("PPPP_EVENTS_KEEP", 360*time.Hour)
	if at := os.Getenv("PPPP_LAUNCH_AT"); at != "" {
		loc, err := time.LoadLocation(c.TurfTZ)
		if err == nil {
			c.LaunchAt, err = time.ParseInLocation("2006-01-02T15:04", at, loc)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("PPPP_LAUNCH_AT: want 2006-01-02T15:04 in PPPP_TURF_TZ: %w", err))
		}
	}
	return c, errors.Join(errs...)
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
