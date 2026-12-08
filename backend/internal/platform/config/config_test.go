package config

import (
	"strings"
	"testing"
	"time"
)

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
