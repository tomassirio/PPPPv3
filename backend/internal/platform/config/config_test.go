package config

import (
	"strings"
	"testing"
	"time"
)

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
