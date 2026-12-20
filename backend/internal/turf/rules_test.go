package turf

import (
	"slices"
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
	if got := WeekStart(ams(2026, 12, 7, 12, 0)); !got.Equal(ams(2026, 12, 6, 21, 0)) {
		t.Errorf("week start = %v", got)
	}
	if got := WeekStart(ams(2026, 12, 6, 20, 0)); !got.Equal(ams(2026, 11, 29, 21, 0)) {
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
		source, base, toOther, ok := worth(c.e, gen3.Ruby, runs.Magma)
		if !ok || source != c.source || base != c.base || toOther != c.toOther {
			t.Errorf("worth(%v) = %s %v %v %v", c.e, source, base, toOther, ok)
		}
	}
	// Emerald's teams: Archie (34) is sparring for an Aqua Pib, an enemy for a Magma one; Ruby pays flat.
	archie := gen3.Event{Kind: "trainer", Data: map[string]any{"trainer": 34}}
	for _, c := range []struct {
		g    gen3.Game
		side runs.Side
		base float64
	}{{gen3.Emerald, runs.Aqua, 0.2}, {gen3.Emerald, runs.Magma, 4}, {gen3.Ruby, runs.Aqua, 2}} {
		if _, base, _, _ := worth(archie, c.g, c.side); base != c.base {
			t.Errorf("Archie in %s for %s = %v, want %v", c.g, c.side, base, c.base)
		}
	}
	if _, _, _, ok := worth(gen3.Event{Kind: "level"}, gen3.Emerald, runs.Aqua); ok {
		t.Error("level pays")
	}
	if len(zones) != 50 {
		t.Errorf("zones = %d", len(zones))
	}
}

func TestSeasonMaths(t *testing.T) {
	prevZone, prevH, prevM := zone, tickHour, tickMin
	defer func() {
		zone, tickHour, tickMin = prevZone, prevH, prevM
		if err := SetSeasons(false, "2026-12-14", 7, 5, false); err != nil {
			t.Fatal(err)
		}
	}()
	if err := SetTick("00:00", "America/Argentina/Buenos_Aires"); err != nil {
		t.Fatal(err)
	}
	day := func(m time.Month, d int) time.Time { return tickAt(2026, m, d) }
	// Off: no season, no reset, the Sunday week.
	if n, _, _ := seasonAt(day(12, 20)); n != 0 || resets(day(12, 14)) || !WeekStart(day(12, 16)).Equal(day(12, 13)) {
		t.Fatalf("seasons off: season %d, reset %v, week %v", n, resets(day(12, 14)), WeekStart(day(12, 16)))
	}
	if SetSeasons(true, "14/12/2026", 7, 5, false) == nil || SetSeasons(true, "2026-12-14", 0, 5, false) == nil {
		t.Fatal("bad season settings accepted")
	}
	if err := SetSeasons(true, "2026-12-14", 7, 5, false); err != nil {
		t.Fatal(err)
	}
	// 14 Dec 2026 is a Monday: its 00:00 tick opens Season 1 (and empties the map), the next
	// Monday's closes it and opens Season 2.
	for _, c := range []struct {
		tick          time.Time
		resets        bool
		closes        int
		running       int
		from, to, wks time.Time
	}{
		{day(12, 13), false, 0, 1, day(12, 14), day(12, 21), day(12, 13)}, // before Season 1: the Sunday week
		{day(12, 14), true, 0, 1, day(12, 14), day(12, 21), day(12, 14)},
		{day(12, 20), false, 0, 1, day(12, 14), day(12, 21), day(12, 14)},
		{day(12, 21), true, 1, 2, day(12, 21), day(12, 28), day(12, 21)},
		{day(12, 28), true, 2, 3, day(12, 28), tickAt(2027, 1, 4), day(12, 28)},
	} {
		n, from, to := seasonAt(c.tick.Add(time.Hour))
		if resets(c.tick) != c.resets || closes(c.tick) != c.closes || n != c.running || !from.Equal(c.from) || !to.Equal(c.to) ||
			!WeekStart(c.tick.Add(time.Hour)).Equal(c.wks) {
			t.Errorf("%v: resets %v, closes %d, season %d %v–%v, week from %v", c.tick, resets(c.tick), closes(c.tick), n, from, to, WeekStart(c.tick.Add(time.Hour)))
		}
	}
	// Cycles of 5: Season 5 is the Grand Champion's; Season 6 pays nothing unless a new cycle starts.
	if c, p := cycleOf(5); c != 1 || p != 5 {
		t.Errorf("season 5: cycle %d pos %d", c, p)
	}
	if c, p := cycleOf(6); c != 2 || p != 1 || prized(6) || !prized(5) {
		t.Errorf("season 6: cycle %d pos %d prized %v", c, p, prized(6))
	}
	if err := SetSeasons(true, "2026-12-14", 7, 5, true); err != nil || !prized(6) {
		t.Errorf("new cycle: season 6 prized %v %v", prized(6), err)
	}
}

func TestMapShare(t *testing.T) {
	if mapWeight != 82 {
		t.Fatalf("the map weighs %d, want 82", mapWeight)
	}
	n := map[int]int{}
	for _, z := range gen3.Zones {
		n[weight(z.ID)]++
	}
	if n[5] != 2 || n[3] != 7 || n[2] != 10 || n[1] != 31 {
		t.Fatalf("zones by weight: %v", n)
	}
	z := map[string]*tally{"sootopolis": {holder: runs.Aqua}, "route-101": {holder: runs.Magma}, "rustboro": {holder: runs.Magma}, "route-102": {}}
	if sh := mapShares(weighed(z, nil), nil); sh[runs.Magma] != 0.049 || sh[runs.Aqua] != 0.061 {
		t.Fatalf("shares = %v", sh)
	}
	// Sootopolis (5) and Route 101 (1) ×10: 82 - 5 - 1 + 20 = 96; Magma 10 + 3, Aqua 10.
	jp := []string{"sootopolis", "route-101"}
	if w := totalWeight(jp); w != 96 {
		t.Fatalf("the map with two ×10 zones weighs %d, want 96", w)
	}
	if sh := mapShares(weighed(z, jp), jp); sh[runs.Magma] != 0.135 || sh[runs.Aqua] != 0.104 {
		t.Fatalf("shares with ×10 zones = %v", sh)
	}
}

func TestPickJackpots(t *testing.T) {
	defer func(n int) { jackpotCount = n }(jackpotCount)
	reached := map[string]bool{"littleroot": true, "oldale": true, "route-101": true, "route-102": true, "route-103": false}
	a, b := pickJackpots(3, reached), pickJackpots(3, reached)
	if len(a) != 2 || !slices.Equal(a, b) {
		t.Fatalf("season 3's picks %v then %v: want the same 2", a, b)
	}
	for _, z := range a {
		if !reached[z] {
			t.Fatalf("%s picked: not reached by half the active Pibs", z)
		}
	}
	seen := map[string]bool{}
	for n := 1; n <= 20; n++ {
		for _, z := range pickJackpots(n, reached) {
			seen[z] = true
		}
	}
	if len(seen) < 3 {
		t.Fatalf("20 seasons pick only %v", seen)
	}
	// Too few reached: every zone without story weather.
	for n := 1; n <= 30; n++ {
		for _, z := range pickJackpots(n, map[string]bool{"littleroot": true}) {
			if gen3.StoryWeather(z) {
				t.Fatalf("season %d picked %s, a story-weather zone", n, z)
			}
		}
	}
	jackpotCount = 0
	if p := pickJackpots(1, reached); len(p) != 0 {
		t.Fatalf("PPPP_SEASON_JACKPOTS=0 picks %v", p)
	}
}

func TestAtCount(t *testing.T) {
	side := func(c Count) runs.Side {
		if c.Holder == nil {
			return ""
		}
		return runs.Side(*c.Holder)
	}
	for _, c := range []struct {
		name      string
		last, now tally
		m, a      float64
		holder    runs.Side
	}{
		{"day 1: tonight's points alone", tally{}, tally{3, 2, ""}, 3, 2, runs.Magma},
		{"nothing anywhere: nobody's", tally{}, tally{}, 0, 0, ""},
		{"the old lead decays, tonight's does not", tally{100, 0, runs.Magma}, tally{100, 90, runs.Magma}, 85, 90, runs.Aqua},
		{"a tie keeps the holder", tally{20, 0, runs.Aqua}, tally{20, 17, runs.Aqua}, 17, 17, runs.Aqua},
	} {
		got := atCount(c.last, c.now)
		if got.Magma != c.m || got.Aqua != c.a || side(got) != c.holder {
			t.Errorf("%s: %+v (%s), want %v/%v %s", c.name, got, side(got), c.m, c.a, c.holder)
		}
	}
}

func TestStreak(t *testing.T) {
	m, a := runs.Magma, runs.Aqua
	for _, c := range []struct {
		holders []runs.Side
		want    int
	}{
		{nil, 0},
		{[]runs.Side{""}, 0},
		{[]runs.Side{m, m, a, m}, 2},
		{[]runs.Side{a, a, a}, 3},
		{[]runs.Side{m, "", m}, 1},
	} {
		if got := streak(c.holders); got != c.want {
			t.Errorf("streak(%v) = %d, want %d", c.holders, got, c.want)
		}
	}
}
