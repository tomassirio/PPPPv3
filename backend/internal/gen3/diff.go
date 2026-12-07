package gen3

type Event struct {
	Kind string         `json:"kind"` // badge, catch, level, faint, map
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
	if cur.MapGroup != prev.MapGroup || cur.MapNum != prev.MapNum {
		ev = append(ev, Event{"map", map[string]any{"group": cur.MapGroup, "num": cur.MapNum}})
	}
	return ev
}
