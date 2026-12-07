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
		ev = append(ev, Event{"blackout", map[string]any{}}) // where it happened, not the Center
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
