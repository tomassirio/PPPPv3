package turf

import (
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func ams(y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, zone)
}

func TestTickTimes(t *testing.T) {
	if got := LastTick(ams(2026, 12, 7, 20, 59)); !got.Equal(ams(2026, 12, 6, 21, 0)) {
		t.Errorf("before 21:00 = %v", got)
	}
	if got := LastTick(ams(2026, 12, 7, 21, 0)); !got.Equal(ams(2026, 12, 7, 21, 0)) {
		t.Errorf("at 21:00 = %v", got)
	}
	// Another zone and time of day, over Amsterdam's summer time (28 March 2027 is 23 hours long).
	prevZone, prevH, prevM := zone, tickHour, tickMin
	defer func() { zone, tickHour, tickMin = prevZone, prevH, prevM }()
	if err := SetTick("20:00", "Europe/Amsterdam"); err != nil {
		t.Fatal(err)
	}
	if got := NextTick(ams(2027, 3, 27, 20, 0)); !got.Equal(ams(2027, 3, 28, 20, 0)) || got.Sub(ams(2027, 3, 27, 20, 0)) != 23*time.Hour {
		t.Errorf("over DST = %v", got)
	}
	if SetTick("25:00", "Europe/Amsterdam") == nil || SetTick("20:00", "Nowhere/Land") == nil {
		t.Error("bad settings accepted")
	}
	zone, tickHour, tickMin = prevZone, prevH, prevM
	// 6 Dec 2026 is a Sunday: the week starts at its tick.
	if got := weekStart(ams(2026, 12, 7, 12, 0)); !got.Equal(ams(2026, 12, 6, 21, 0)) {
		t.Errorf("week start = %v", got)
	}
	if got := weekStart(ams(2026, 12, 6, 20, 0)); !got.Equal(ams(2026, 11, 29, 21, 0)) {
		t.Errorf("week start before Sunday's tick = %v", got)
	}
}

func TestRules(t *testing.T) {
	if holder(2, 1, "") != runs.Magma || holder(1, 2, runs.Magma) != runs.Aqua || holder(1, 1, runs.Aqua) != runs.Aqua || holder(0, 0, "") != "" {
		t.Error("holder")
	}
	if home(runs.Magma, false) != 1.15 || home(runs.Aqua, true) != 1.3 || home(runs.Magma, true) != 1 || home(runs.Aqua, false) != 1 {
		t.Error("home")
	}
	if handicap(100, 50) != 0.8 || handicap(50, 100) != 1.25 || handicap(100, 110) != 1.1 || handicap(0, 0) != 1 {
		t.Error("handicap")
	}
	if round1(2*1.15) != 2.3 {
		t.Error("round1")
	}
	for _, c := range []struct {
		e       gen3.Event
		source  string
		base    float64
		toOther bool
	}{
		{gen3.Event{Kind: "catch_any", Data: map[string]any{"n": 3}}, "catch", 3, false},
		{gen3.Event{Kind: "catch_any", Data: map[string]any{"n": 2.0}}, "catch", 2, false}, // over the worker link numbers are float64
		{gen3.Event{Kind: "trainer", Data: map[string]any{"trainer": 7}}, "trainer", 2, false},
		{gen3.Event{Kind: "badge", Data: map[string]any{"badge": 1}}, "badge", 10, false},
		{gen3.Event{Kind: "blackout", Data: map[string]any{}}, "blackout", 1, true},
	} {
		source, base, toOther, ok := worth(c.e)
		if !ok || source != c.source || base != c.base || toOther != c.toOther {
			t.Errorf("worth(%v) = %s %v %v %v", c.e, source, base, toOther, ok)
		}
	}
	if _, _, _, ok := worth(gen3.Event{Kind: "level"}); ok {
		t.Error("level pays")
	}
	if len(zones) != 50 {
		t.Errorf("zones = %d", len(zones))
	}
}
