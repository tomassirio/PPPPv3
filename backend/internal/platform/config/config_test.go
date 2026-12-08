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
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "PPPP_DARK_FOR") || !strings.Contains(err.Error(), "PPPP_STAINS_PER_PIB") {
		t.Fatalf("bad values: %v", err)
	}
}
