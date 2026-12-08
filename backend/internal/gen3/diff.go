package gen3

type Event struct {
	Kind string         `json:"kind"` // badge, catch, catch_any, trainer, blackout, level, faint, map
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
	before := map[uint32]Mon{}
	for _, m := range prev.Party {
		before[m.Personality] = m
	}
	for _, m := range cur.Party {
		p, ok := before[m.Personality]
		if !ok || m.Egg {
			continue
		}
		if m.Level > p.Level {
			ev = append(ev, Event{"level", map[string]any{"species": m.Species, "level": m.Level}})
		}
		if m.HP == 0 && p.HP > 0 {
			ev = append(ev, Event{"faint", map[string]any{"species": m.Species}})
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
