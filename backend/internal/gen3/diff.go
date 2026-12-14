package gen3

import "slices"

type Event struct {
	// badge, catch, catch_any, trainer, blackout, level, faint, map, battle; for the Score: seen, evolve,
	// hatch, shiny, e4, champion, ribbon, tower, frontier, base, berry
	Kind string         `json:"kind"`
	Data map[string]any `json:"data"`
}

// Diff lists what happened between two good snapshots of the same game.
func Diff(prev, cur Snapshot) []Event {
	var ev []Event
	for i := range 8 {
		if cur.Badges&(1<<i) != 0 && prev.Badges&(1<<i) == 0 {
			ev = append(ev, Event{"badge", map[string]any{"badge": i + 1}})
		}
	}
	for i := range len(cur.Owned) * 8 {
		if cur.Owned[i/8]>>(i%8)&1 == 1 && prev.Owned[i/8]>>(i%8)&1 == 0 {
			ev = append(ev, Event{"catch", map[string]any{"dex": i + 1}})
		}
	}
	for i := range len(cur.Seen) * 8 {
		if cur.Seen[i/8]>>(i%8)&1 == 1 && prev.Seen[i/8]>>(i%8)&1 == 0 {
			ev = append(ev, Event{"seen", map[string]any{"dex": i + 1}})
		}
	}
	before := map[uint32]Mon{}
	for _, m := range prev.Party {
		before[m.Personality] = m
	}
	for _, m := range cur.Party {
		p, ok := before[m.Personality]
		if !ok || m.Egg {
			continue
		}
		if p.Egg {
			ev = append(ev, Event{"hatch", map[string]any{"personality": m.Personality, "dex": m.Dex}})
			continue
		}
		if m.Level > p.Level {
			ev = append(ev, Event{"level", map[string]any{"species": m.Species, "level": m.Level, "from": p.Level, "personality": m.Personality}})
		}
		if m.Species != p.Species {
			ev = append(ev, Event{"evolve", map[string]any{"personality": m.Personality, "dex": m.Dex}})
		}
		for c := range 5 {
			for r := p.Rank(c) + 1; r <= m.Rank(c); r++ {
				ev = append(ev, Event{"ribbon", map[string]any{"personality": m.Personality, "category": c, "rank": r}})
			}
		}
		if m.HP == 0 && p.HP > 0 {
			ev = append(ev, Event{"faint", map[string]any{"species": m.Species}})
		}
	}
	for _, pid := range cur.Shinies {
		if !slices.Contains(prev.Shinies, pid) {
			ev = append(ev, Event{"shiny", map[string]any{"personality": pid}})
		}
	}
	for i := range 4 {
		if cur.EliteFour&^prev.EliteFour&(1<<i) != 0 {
			ev = append(ev, Event{"e4", map[string]any{"member": i + 1}})
		}
	}
	if cur.GameClear && !prev.GameClear {
		ev = append(ev, Event{"champion", map[string]any{}})
	}
	for mode, to := range cur.Tower {
		if to > prev.Tower[mode] {
			ev = append(ev, Event{"tower", map[string]any{"mode": mode, "from": prev.Tower[mode], "to": to}})
		}
	}
	for i := range 14 {
		if cur.Symbols&^prev.Symbols&(1<<i) != 0 {
			ev = append(ev, Event{"frontier", map[string]any{"symbol": i}})
		}
	}
	if cur.SecretBase && !prev.SecretBase {
		ev = append(ev, Event{"base", map[string]any{}})
	}
	// ponytail: an unpicked tree that dies of old age (berries to nothing) reads as a pick.
	for i := range min(len(prev.Berries), len(cur.Berries)) {
		switch {
		case prev.Berries[i] == 0 && cur.Berries[i] == 1:
			ev = append(ev, Event{"berry", map[string]any{"tree": i, "action": "plant"}})
		case prev.Berries[i] == 5 && cur.Berries[i] == 0:
			ev = append(ev, Event{"berry", map[string]any{"tree": i, "action": "pick"}})
		}
	}
	if cur.Captures > prev.Captures {
		ev = append(ev, Event{"catch_any", map[string]any{"n": cur.Captures - prev.Captures}})
	}
	// ponytail: a flag a script clears and sets again (rare) counts as a second win.
	for i := range len(cur.Trainers) * 8 {
		was := i/8 < len(prev.Trainers) && prev.Trainers[i/8]>>(i%8)&1 == 1
		if cur.Trainers[i/8]>>(i%8)&1 == 1 && !was {
			ev = append(ev, Event{"trainer", map[string]any{"trainer": i}})
		}
	}
	if able(prev) && !able(cur) && len(cur.Party) > 0 {
		// Where it happened, not the Center: the read that saw the last faint is still in the battle.
		ev = append(ev, Event{"blackout", map[string]any{"group": cur.MapGroup, "num": cur.MapNum, "x": cur.X, "y": cur.Y}})
	}
	if cur.MapGroup != prev.MapGroup || cur.MapNum != prev.MapNum {
		ev = append(ev, Event{"map", map[string]any{"group": cur.MapGroup, "num": cur.MapNum}})
	}
	return ev
}

// able is whether a party member that is not an egg can still fight. When the last one faints the
// player blacks out: the games have no counter for it.
func able(s Snapshot) bool {
	for _, m := range s.Party {
		if !m.Egg && m.HP > 0 {
			return true
		}
	}
	return false
}

// Tile is where a blackout happened: the map and the tile Diff put in it, as Diff wrote them or as
// JSON brought them back (float64). ok is false for other events and for a blackout without them.
func (e Event) Tile() (group, num int8, x, y int16, ok bool) {
	if e.Kind != "blackout" {
		return 0, 0, 0, 0, false
	}
	var v [4]int64
	for i, k := range []string{"group", "num", "x", "y"} {
		switch n := e.Data[k].(type) {
		case int8:
			v[i] = int64(n)
		case int16:
			v[i] = int64(n)
		case float64:
			v[i] = int64(n)
		default:
			return 0, 0, 0, 0, false
		}
	}
	return int8(v[0]), int8(v[1]), int16(v[2]), int16(v[3]), true
}

// tornAt: more of one event kind in one report (or more catches at once) is a torn memory read.
const tornAt = 10

// Torn says whether a report's events look like a torn memory read: too many of one kind. The one
// rule: the brain's recorder drops such reports before ev:game (but a Pokédex written into the game
// on purpose), and score and turf apply it again to what they are handed outside ev:game.
func Torn(events []Event) bool {
	n := map[string]int{}
	for _, e := range events {
		if n[e.Kind]++; n[e.Kind] > tornAt {
			return true
		}
		if e.Kind == "catch_any" {
			var c float64 // as Diff wrote it, or as JSON brought it back
			switch v := e.Data["n"].(type) {
			case uint32:
				c = float64(v)
			case int:
				c = float64(v)
			case float64:
				c = v
			}
			if c > tornAt {
				return true
			}
		}
	}
	return false
}
