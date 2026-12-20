package turf

import (
	"fmt"
	"math"
	"time"
	_ "time/tzdata" // the brain's image has no zoneinfo

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// The rules' numbers: the game uses these, and the rules page shows them (Rules).
const (
	presenceCap   = 30.0 // base points of presence a Pib earns in one zone a day; nothing else is capped
	decay         = 0.85 // each zone's points at every tick
	presenceEvery = 5 * time.Minute
	presenceGap   = time.Minute // the most one report adds to a run's active time
	presenceBase  = 0.5         // presence pays this × the party's top level ÷ presenceLevel
	presenceLevel = 25

	baseCatch, baseTrainer, baseBadge, baseBlackout = 1.0, 2.0, 10.0, 1.0
	baseInvasion, baseGhost                         = 10.0, 5.0 // a live invasion won, an AI ghost's
	ownTeam, otherTeam                              = 0.1, 2.0  // Emerald: a trainer of your own team (sparring), of the other's

	landMagma, seaAqua       = 1.15, 1.3 // home ground
	handicapMin, handicapMax = 0.8, 1.25
	contestedLo, contestedHi = 0.45, 0.55 // a zone's share in this band: contested
	activeDays, activeWindow = 3, 7       // an active Pib earned points on 3 of the last 7 days
)

// The daily tick: tickHour:tickMin in zone. Set once at start by SetTick (PPPP_TURF_TICK, PPPP_TURF_TZ);
// the defaults are 21:00 America/Argentina/Buenos_Aires.
// ponytail: package-level, not safe to change while a Service runs; make it a Service field if it must.
var (
	zone              *time.Location
	tickHour, tickMin int
)

func init() {
	if err := SetTick("21:00", "America/Argentina/Buenos_Aires"); err != nil {
		panic(err)
	}
}

// SetTick sets the tick's time of day ("15:04") and time zone (an IANA name).
func SetTick(hhmm, tz string) error {
	t, err := time.Parse("15:04", hhmm)
	if err != nil {
		return fmt.Errorf("PPPP_TURF_TICK %q: want HH:MM", hhmm)
	}
	l, err := time.LoadLocation(tz)
	if err != nil {
		return fmt.Errorf("PPPP_TURF_TZ: %w", err)
	}
	zone, tickHour, tickMin = l, t.Hour(), t.Minute()
	return nil
}

// Zone is the time zone the tick and its days are in.
func Zone() string { return zone.String() }

// zones is gen3.Zones by id.
var zones = func() map[string]gen3.Zone {
	m := map[string]gen3.Zone{}
	for _, z := range gen3.Zones {
		m[z.ID] = z
	}
	return m
}()

func tickAt(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, tickHour, tickMin, 0, 0, zone)
}

// LastTick is the latest tick at or before now.
func LastTick(now time.Time) time.Time {
	y, m, d := now.In(zone).Date()
	if t := tickAt(y, m, d); !t.After(now) {
		return t
	}
	return tickAt(y, m, d-1)
}

// NextTick is the tick the day after t's.
func NextTick(t time.Time) time.Time {
	y, m, d := t.In(zone).Date()
	return tickAt(y, m, d+1)
}

// WeekStart is the last Sunday tick at or before now: the week runs Sunday tick to Sunday tick. With
// seasons on, it is the tick that opened the season running ("this season"), once Season 1 has.
func WeekStart(now time.Time) time.Time {
	if _, from, _ := seasonAt(now); seasons.on && !from.After(now) {
		return from
	}
	t := LastTick(now)
	for t.In(zone).Weekday() != time.Sunday {
		y, m, d := t.In(zone).Date()
		t = tickAt(y, m, d-1)
	}
	return t
}

// holder is who holds a zone after a tick. 55%+ holds and 45–55% goes to the side with more
// points, so: more points holds, a tie keeps the holder ("" = nobody, until someone scores).
func holder(magma, aqua float64, prev runs.Side) runs.Side {
	switch {
	case magma > aqua:
		return runs.Magma
	case aqua > magma:
		return runs.Aqua
	}
	return prev
}

// home is the home-ground bonus: Magma on land, Aqua on sea.
func home(side runs.Side, sea bool) float64 {
	switch {
	case side == runs.Magma && !sea:
		return landMagma
	case side == runs.Aqua && sea:
		return seaAqua
	}
	return 1
}

// handicap is what a side's points are multiplied by: the weaker side's count more.
func handicap(mine, theirs float64) float64 {
	return min(max(max(theirs, 1)/max(mine, 1), handicapMin), handicapMax)
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }

// weather is the turf map's mark for a zone's look: Magma's drought sun, Aqua's rain; none where
// the game's own story weather stays.
func weather(zone, look string) string {
	switch {
	case gen3.StoryWeather(zone):
		return ""
	case look == string(runs.Magma):
		return "sun"
	case look == string(runs.Aqua):
		return "rain"
	}
	return ""
}

func other(s runs.Side) runs.Side {
	if s == runs.Magma {
		return runs.Aqua
	}
	return runs.Magma
}

// worth is what an event pays a Pib of side playing g: its ledger source, base points, and whether
// they go to the other side.
func worth(e gen3.Event, g gen3.Game, side runs.Side) (source string, base float64, toOther bool, ok bool) {
	switch e.Kind {
	case "catch_any":
		return "catch", baseCatch * num(e.Data["n"]), false, true
	case "trainer":
		switch gen3.TeamTrainer(g, int(num(e.Data["trainer"]))) {
		case "":
			return "trainer", baseTrainer, false, true
		case string(side):
			return "trainer", baseTrainer * ownTeam, false, true
		}
		return "trainer", baseTrainer * otherTeam, false, true
	case "badge":
		return "badge", baseBadge, false, true
	case "blackout":
		return "blackout", baseBlackout, true, true
	}
	return "", 0, false, false
}

// num reads an event number: Go ints in the brain's own worker, float64 after the worker link's JSON.
func num(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case uint32:
		return float64(n)
	case uint8:
		return float64(n)
	}
	return 0
}
