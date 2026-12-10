package config

import (
	"strings"
	"testing"
	"time"
)

func TestMarkSettings(t *testing.T) {
	c, err := FromEnv()
	if err != nil || c.StainsFor != 168*time.Hour || c.StainsPerPib != 10 || c.FootprintsFor != 6*time.Hour ||
		c.StepsFor != time.Hour || c.StepsPerMap != 300 || c.DarkFor != time.Hour || c.DarkEvery != 24*time.Hour {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	t.Setenv("PPPP_STEPS_WINDOW", "90m")
	t.Setenv("PPPP_FOOTPRINTS_PER_MAP", "50")
	if c, err := FromEnv(); err != nil || c.StepsFor != 90*time.Minute || c.StepsPerMap != 50 {
		t.Fatalf("set: %v %d %v", c.StepsFor, c.StepsPerMap, err)
	}
	t.Setenv("PPPP_DARK_FOR", "an hour")
	t.Setenv("PPPP_STAINS_PER_PIB", "0")
	t.Setenv("PPPP_STAINS_RETENTION", "0")
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "PPPP_DARK_FOR") || !strings.Contains(err.Error(), "PPPP_STAINS_PER_PIB") ||
		!strings.Contains(err.Error(), "PPPP_STAINS_RETENTION") {
		t.Fatalf("bad values: %v", err)
	}
}

func TestChatSettings(t *testing.T) {
	c, err := FromEnv()
	if err != nil || c.ChatMaxLen != 300 || c.ChatEvery != time.Second || c.MassMentionEvery != 10*time.Minute || c.ChatRetention != 4320*time.Hour {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	t.Setenv("PPPP_CHAT_RETENTION", "0")
	t.Setenv("PPPP_CHAT_MAX_LEN", "120")
	if c, err := FromEnv(); err != nil || c.ChatRetention != 0 || c.ChatMaxLen != 120 {
		t.Fatalf("set: %+v %v", c, err)
	}
	t.Setenv("PPPP_CHAT_EVERY", "soon")
	t.Setenv("PPPP_CHAT_MAX_LEN", "0")
	_, err = FromEnv()
	if err == nil || !strings.Contains(err.Error(), "PPPP_CHAT_EVERY") || !strings.Contains(err.Error(), "PPPP_CHAT_MAX_LEN") {
		t.Fatalf("bad values: %v", err)
	}
}

func TestDurations(t *testing.T) {
	c, err := FromEnv()
	if err != nil || c.MailEvery != time.Hour || c.AlertsRetention != 720*time.Hour || c.MailEnabled {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	t.Setenv("PPPP_MAIL_EVERY", "30m")
	t.Setenv("PPPP_ALERTS_RETENTION", "0")
	if c, err := FromEnv(); err != nil || c.MailEvery != 30*time.Minute || c.AlertsRetention != 0 {
		t.Fatalf("set: %v %v %v", c.MailEvery, c.AlertsRetention, err)
	}
	t.Setenv("PPPP_MAIL_EVERY", "hourly")
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "PPPP_MAIL_EVERY") {
		t.Fatalf("bad duration: %v", err)
	}
}

func TestSeasonSettings(t *testing.T) {
	c, err := FromEnv()
	if err != nil || c.TurfTick != "00:00" || !c.Seasons || c.SeasonStart != "2026-12-14" || c.SeasonTicks != 7 || c.SeasonCycle != 5 || c.SeasonNewCycle {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	t.Setenv("PPPP_SEASONS", "false")
	t.Setenv("PPPP_SEASON_NEW_CYCLE", "true")
	t.Setenv("PPPP_SEASON_CYCLE", "3")
	if c, err := FromEnv(); err != nil || c.Seasons || !c.SeasonNewCycle || c.SeasonCycle != 3 {
		t.Fatalf("set: %+v %v", c, err)
	}
	if !c.Spy {
		t.Fatal("the spy is on by default")
	}
	t.Setenv("PPPP_SPY", "false")
	if c, _ := FromEnv(); c.Spy {
		t.Fatal("PPPP_SPY=false left it on")
	}
	t.Setenv("PPPP_SEASON_TICKS", "0")
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "PPPP_SEASON_TICKS") {
		t.Fatalf("bad ticks: %v", err)
	}
}

func TestGateSettings(t *testing.T) {
	c, err := FromEnv()
	if err != nil || c.ComingSoon || !c.LaunchAt.IsZero() {
		t.Fatalf("defaults: %v %v %v", c.ComingSoon, c.LaunchAt, err)
	}
	t.Setenv("PPPP_COMING_SOON", "true")
	t.Setenv("PPPP_LAUNCH_AT", "2026-12-20T18:30")
	c, err = FromEnv()
	want := time.Date(2026, 12, 20, 21, 30, 0, 0, time.UTC) // Buenos Aires is UTC-3
	if err != nil || !c.ComingSoon || !c.LaunchAt.Equal(want) {
		t.Fatalf("set: %v %v %v", c.ComingSoon, c.LaunchAt, err)
	}
	t.Setenv("PPPP_LAUNCH_AT", "next friday")
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "PPPP_LAUNCH_AT") {
		t.Fatalf("bad launch: %v", err)
	}
}
