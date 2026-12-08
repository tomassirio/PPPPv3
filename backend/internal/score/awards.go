package score

import (
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Award is a Points row an event earns, before the ledger's caps. (source, ref) is paid once per
// Pib; a first_* source once on the whole server.
type Award struct {
	Source string `json:"source"`
	Ref    int64  `json:"ref"`
	Points int    `json:"points"`
}

var (
	levelPts  = []struct{ at, pts int64 }{{25, 5}, {50, 10}, {75, 25}, {100, 50}}
	ribbonPts = []int{5, 10, 20, 40} // Normal, Super, Hyper, Master
	towerPts  = []struct{ at, pts int64 }{{7, 10}, {21, 30}, {49, 100}}
)

// Awards is what a report's events earn (spec "Points"). cur is the report's snapshot (a repeat
// catch's ref is the capture count it reached); day numbers the turf day (a berry tree pays once a
// day).
func Awards(cur gen3.Snapshot, events []gen3.Event, t *Tiers, day int64) []Award {
	var out []Award
	add := func(source string, ref, pts int64) { out = append(out, Award{source, ref, int(pts)}) }
	// An evolve or hatch sets the Pokédex owned bit too: that species is not a catch. A real first
	// catch also bumps the capture count, so it is not a repeat catch either.
	// ponytail: a trade-in still reads as a catch; no RAM tells it apart.
	bred := map[int64]bool{}
	catches := int64(0)
	for _, e := range events {
		if e.Kind == "evolve" || e.Kind == "hatch" {
			bred[num(e.Data["dex"])] = true
		}
	}
	for _, e := range events {
		if e.Kind == "catch" && !bred[num(e.Data["dex"])] {
			catches++
		}
	}
	for _, e := range events {
		d := func(k string) int64 { return num(e.Data[k]) }
		switch e.Kind {
		case "seen":
			add("seen", d("dex"), int64(t.Of(uint16(d("dex"))).Pts/5))
		case "catch":
			if bred[d("dex")] {
				continue
			}
			dex := uint16(d("dex"))
			pts := int64(t.Of(dex).Pts)
			if t.Legendary(dex) {
				add("catch", int64(dex), 2*pts)
			} else {
				add("catch", int64(dex), pts)
			}
			add("first_catch", int64(dex), pts)
		case "catch_any":
			for i := range d("n") - catches {
				add("catch_any", int64(cur.Captures)-i, 1)
			}
		case "badge":
			add("badge", d("badge"), 50)
			add("first_badge", d("badge"), 100)
		case "e4":
			add("e4", d("member"), 25)
		case "champion":
			add("champion", 0, 200)
			add("first_champion", 0, 300)
		case "trainer":
			add("trainer", d("trainer"), 2)
		case "level":
			for _, l := range levelPts {
				if d("from") < l.at && d("level") >= l.at {
					add("level", d("personality")*1000+l.at, l.pts)
				}
			}
		case "evolve":
			add("evolve", d("personality")*1000+d("dex"), int64(t.Of(uint16(d("dex"))).Pts/5))
		case "hatch":
			add("hatch", d("personality"), 10)
		case "shiny":
			add("shiny", d("personality"), 100)
		case "ribbon":
			if r := d("rank"); r >= 1 && r <= 4 {
				add("ribbon", d("personality")*100+d("category")*10+r, int64(ribbonPts[r-1]))
			}
		case "tower":
			for _, s := range towerPts {
				if d("from") < s.at && d("to") >= s.at {
					add("tower", d("mode")*1000+s.at, s.pts)
				}
			}
		case "frontier":
			pts := int64(50) // silver
			if d("symbol")%2 == 1 {
				pts = 100 // gold
			}
			add("frontier", d("symbol"), pts)
		case "base":
			add("base", 0, 10)
		case "berry":
			if a, _ := e.Data["action"].(string); a == "plant" || a == "pick" {
				add(a, day*1000+d("tree"), 1)
			}
		}
	}
	return out
}

// num reads a number from an event's data as Diff wrote it or as JSON brought it back (float64).
func num(v any) int64 {
	switch n := v.(type) {
	case int:
		return int64(n)
	case int8:
		return int64(n)
	case int16:
		return int64(n)
	case int32:
		return int64(n)
	case int64:
		return n
	case uint8:
		return int64(n)
	case uint16:
		return int64(n)
	case uint32:
		return int64(n)
	case uint64:
		return int64(n)
	case float64:
		return int64(n)
	}
	return 0
}
