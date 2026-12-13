package nuzlocke

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Route 104 is map 0.0 (area 16), Route 102 map 0.1 (area 17).
var world = func() World {
	names := make([]string, 412)
	for sp, n := range map[uint16]string{265: "Wurmple", 288: "Zigzagoon", 289: "Linoone", 277: "Treecko", 290: "Wingull", 380: "Latias"} {
		names[gen3.SpeciesOf(sp)] = n
	}
	areas := make([]string, 20)
	areas[16], areas[17] = "Route 104", "Route 102"
	return World{Areas: gen3.NewAreas([][]uint8{{16, 17}}, areas), Species: names}
}()

const trainer = 0x1234

// mon is a Pokémon of dex caught at met by the player (OT trainer), named after its species.
func mon(pid uint32, dex uint16, met uint8) gen3.Mon {
	return gen3.Mon{Personality: pid, OTID: 0xABCD0000 | trainer, Species: gen3.SpeciesOf(dex), Dex: dex, Level: 5, HP: 20, MaxHP: 20,
		Met: met, MetLevel: 5, Nick: strings.ToUpper(world.dexName(dex))}
}

func wild(dex uint16) gen3.Battle {
	return gen3.Battle{On: true, Wild: true, Mons: []gen3.BattleMon{{Species: gen3.SpeciesOf(277)}, {Foe: true, Species: gen3.SpeciesOf(dex)}}}
}

func snap(num int8, party []gen3.Mon, boxes []gen3.Mon, b gen3.Battle) gen3.Snapshot {
	return gen3.Snapshot{TrainerID: trainer, MapNum: num, Party: party, Boxes: boxes, Battle: b}
}

func own(s gen3.Snapshot, dex ...uint16) gen3.Snapshot {
	for _, d := range dex {
		s.Owned[(d-1)/8] |= 1 << ((d - 1) % 8)
	}
	return s
}

var t0 = time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)

func TestArea(t *testing.T) {
	st := NewState()
	starter := mon(1, 277, 16)
	starter.Nick = "Leafy"
	party := []gen3.Mon{starter}
	r := Step(st, own(snap(0, party, nil, gen3.Battle{}), 277), world, t0)
	if r.Status != (Status{"Route 104", "free", ""}) || len(r.Areas) != 0 {
		t.Fatalf("before: %+v", r)
	}
	// The first wild battle uses the area, whatever happens.
	r = Step(st, own(snap(0, party, nil, wild(265)), 277), world, t0)
	if len(r.Areas) != 1 || r.Areas[0].Species != 265 || r.Status.Kind != "encounter" || r.Status.Species != "Wurmple" {
		t.Fatalf("first battle: %+v", r)
	}
	r = Step(st, own(snap(0, party, nil, wild(288)), 277), world, t0)
	if len(r.Areas) != 0 || r.Status != (Status{"Route 104", "used", "Wurmple"}) {
		t.Fatalf("second battle: %+v", r)
	}
	// Route 102: a shiny is free and uses nothing; a dupe (Treecko's family caught) neither.
	sh := wild(290)
	sh.Mons[1].Shiny = true
	if r = Step(st, own(snap(1, party, nil, sh), 277), world, t0); r.Status.Kind != "shiny" || len(r.Areas) != 0 {
		t.Fatalf("shiny: %+v", r)
	}
	if r = Step(st, own(snap(1, party, nil, wild(277)), 277), world, t0); r.Status.Kind != "dupe" || r.Status.Species != "Treecko" || len(r.Areas) != 0 {
		t.Fatalf("dupe: %+v", r)
	}
	// A legendary: static.
	lg := wild(380)
	lg.Static = true
	if r = Step(st, own(snap(1, party, nil, lg), 277), world, t0); r.Status.Kind != "static" || len(r.Areas) != 0 {
		t.Fatalf("static: %+v", r)
	}
	// Trainer battles never count.
	tb := wild(290)
	tb.Wild = false
	if r = Step(st, own(snap(1, party, nil, tb), 277), world, t0); len(r.Areas) != 0 || r.Status.Kind != "free" {
		t.Fatalf("trainer: %+v", r)
	}
	if r = Step(st, own(snap(1, party, nil, wild(290)), 277), world, t0); len(r.Areas) != 1 || r.Areas[0].ID != 17 {
		t.Fatalf("Route 102 after the dupe: %+v", r)
	}
}

func TestCatches(t *testing.T) {
	st := NewState()
	starter := mon(1, 277, 16)
	starter.Nick = "Leafy"
	party := []gen3.Mon{starter}
	Step(st, snap(0, party, nil, gen3.Battle{}), world, t0) // the baseline
	Step(st, snap(0, party, nil, wild(265)), world, t0)     // Route 104: Wurmple
	// Caught the Wurmple: legal, credited.
	wurmple := mon(2, 265, 16)
	party = append(party, wurmple)
	r := Step(st, snap(0, party, nil, gen3.Battle{}), world, t0)
	if len(r.Graves) != 0 || len(r.Areas) != 1 || *r.Areas[0].Caught != wurmple.Key() {
		t.Fatalf("legal catch: %+v", r)
	}
	// A Zigzagoon caught on Route 104 after: released, the toast says why; it goes into the box.
	Step(st, snap(0, party, nil, wild(288)), world, t0)
	zig := mon(3, 288, 16)
	r = Step(st, snap(0, party, []gen3.Mon{zig}, gen3.Battle{}), world, t0)
	want := "You already had your Route 104 encounter (Wurmple). ZIGZAGOON was released."
	if len(r.Graves) != 1 || r.Graves[0].Cause != "released" || !slices.Equal(r.Toasts, []string{want}) || !slices.Equal(r.Remove, []gen3.Key{zig.Key()}) {
		t.Fatalf("illegal catch: %+v", r)
	}
	// A second Wurmple there: released too (the area's catch is made).
	Step(st, snap(0, party, nil, wild(265)), world, t0)
	if r = Step(st, snap(0, party, []gen3.Mon{mon(4, 265, 16)}, gen3.Battle{}), world, t0); len(r.Graves) != 1 {
		t.Fatalf("second Wurmple: %+v", r)
	}
	// Gifts: no battle against the species (Castform-like), an egg, a hatched one, a prize, a trade, a shiny.
	shiny := mon(10, 288, 16)
	shiny.Shiny = true
	hatched := mon(11, 288, 16)
	hatched.MetLevel = 0
	prize := mon(12, 288, 0xFF)
	trade := mon(13, 288, 16)
	trade.OTID = 0x99
	Step(st, snap(0, party, nil, wild(288)), world, t0)
	r = Step(st, snap(0, party, []gen3.Mon{shiny, hatched, prize, trade}, gen3.Battle{}), world, t0)
	if len(r.Graves) != 0 {
		t.Fatalf("exempt released: %+v", r.Graves)
	}
	Step(st, snap(0, party, nil, wild(265)), world, t0) // the last battle: a Wurmple
	if r = Step(st, snap(0, party, []gen3.Mon{mon(14, 290, 16)}, gen3.Battle{}), world, t0); len(r.Graves) != 0 {
		t.Fatalf("a gift Wingull released: %+v", r.Graves)
	}
	// A catch in an area whose battle was missed: it is that area's encounter.
	Step(st, snap(1, party, nil, gen3.Battle{On: true, Wild: true, Static: true, Mons: wild(290).Mons}), world, t0)
	st.foe.free = false
	r = Step(st, snap(1, party, []gen3.Mon{mon(15, 290, 17)}, gen3.Battle{}), world, t0)
	if len(r.Graves) != 0 || len(r.Areas) != 1 || r.Areas[0].ID != 17 || r.Areas[0].Species != 290 {
		t.Fatalf("missed battle: %+v", r)
	}
}

func TestDeath(t *testing.T) {
	st := NewState()
	a, b := mon(1, 277, 16), mon(2, 265, 16)
	a.Nick = "Leafy"
	Step(st, snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{}), world, t0)
	a.HP = 0
	r := Step(st, snap(0, []gen3.Mon{a, b}, nil, wild(288)), world, t0)
	if len(r.Graves) != 1 || r.Graves[0].Nick != "Leafy" || r.Graves[0].Area != "Route 104" || r.Graves[0].Name != "Treecko" ||
		!slices.Equal(r.Toasts, []string{"Leafy fainted and is gone"}) || !slices.Equal(r.Remove, []gen3.Key{a.Key()}) || r.Over || r.Refill {
		t.Fatalf("death: %+v", r)
	}
	// Healed at a Center, still dead: still removed, never buried twice.
	a.HP = 20
	if r = Step(st, snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{}), world, t0); len(r.Graves) != 0 || len(r.Remove) != 1 {
		t.Fatalf("healed: %+v", r)
	}
	// A link battle's faint is not a death, nor one just after it.
	b.HP = 0
	r = Step(st, snap(0, []gen3.Mon{b}, nil, gen3.Battle{Link: true}), world, t0)
	if r = Step(st, snap(0, []gen3.Mon{b}, nil, gen3.Battle{}), world, t0.Add(10*time.Second)); len(r.Graves) != 0 {
		t.Fatalf("link faint: %+v", r)
	}
	// The party wipe: the last one dies, the box has a living one.
	boxed := mon(3, 290, 17)
	r = Step(st, snap(0, []gen3.Mon{b}, []gen3.Mon{boxed}, gen3.Battle{}), world, t0.Add(time.Minute))
	if len(r.Graves) != 1 || !r.Refill || r.Over {
		t.Fatalf("party wipe: %+v", r)
	}
	// Game over: nobody living anywhere (an egg does not count).
	egg := mon(4, 290, 0)
	egg.Egg = true
	if r = Step(st, snap(0, nil, []gen3.Mon{egg}, gen3.Battle{}), world, t0.Add(time.Minute)); !r.Over || r.Refill {
		t.Fatalf("game over: %+v", r)
	}
	// A new game with no Pokémon yet is no game over.
	if r = Step(NewState(), snap(0, nil, nil, gen3.Battle{}), world, t0); r.Over {
		t.Fatal("game over before the starter")
	}
}

func TestUnnamed(t *testing.T) {
	st := NewState()
	a, b := mon(1, 277, 16), mon(2, 265, 16)
	b.Nick = "Fuzz"
	r := Step(st, snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{}), world, t0)
	if len(r.Unnamed) != 1 || r.Unnamed[0] != (Unnamed{a.Key(), "Treecko", 5}) {
		t.Fatalf("unnamed: %+v", r.Unnamed)
	}
	st.pending[a.Key()] = []byte{1}
	if r = Step(st, snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{}), world, t0); len(r.Unnamed) != 0 || len(r.Names) != 1 {
		t.Fatalf("typed: %+v", r)
	}
	a.Nick = "Leafy"
	if r = Step(st, snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{}), world, t0); len(r.Names) != 0 || len(st.pending) != 0 {
		t.Fatalf("written: %+v", r)
	}
}
