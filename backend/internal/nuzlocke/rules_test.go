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

// is says whether s is in the area named here, of kind, about species.
func is(s Status, here, kind, species string) bool {
	return s.Here != nil && s.Here.Name == here && s.Kind == kind && s.Species == species
}

// mon is a Pokémon of dex caught at met by the player (OT trainer), named after its species.
func mon(pid uint32, dex uint16, met uint8) gen3.Mon {
	return gen3.Mon{Personality: pid, OTID: 0xABCD0000 | trainer, Species: gen3.SpeciesOf(dex), Dex: dex, Level: 5, HP: 20, MaxHP: 20,
		Met: met, MetLevel: 5, Nick: strings.ToUpper(world.dexName(dex))}
}

func wild(dex uint16) gen3.Battle {
	return gen3.Battle{On: true, Wild: true, Mons: []gen3.BattleMon{{Species: gen3.SpeciesOf(277)}, {Foe: true, Species: gen3.SpeciesOf(dex)}}}
}

func snap(num int8, party []gen3.Mon, boxes []gen3.Mon, b gen3.Battle) gen3.Snapshot {
	return gen3.Snapshot{TrainerID: trainer, MapNum: num, Party: party, Boxes: boxes, Battle: b, Balls: 5}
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
	r := Step(st, own(snap(0, party, nil, gen3.Battle{}), 277), world, t0, false)
	if !is(r.Status, "Route 104", "free", "") || len(r.Areas) != 0 {
		t.Fatalf("before: %+v", r)
	}
	// The first wild battle uses the area, whatever happens.
	r = Step(st, own(snap(0, party, nil, wild(265)), 277), world, t0, false)
	if len(r.Areas) != 1 || r.Areas[0].Species != 265 || r.Status.Kind != "encounter" || r.Status.Species != "Wurmple" {
		t.Fatalf("first battle: %+v", r)
	}
	r = Step(st, own(snap(0, party, nil, wild(288)), 277), world, t0, false)
	if len(r.Areas) != 0 || !is(r.Status, "Route 104", "used", "Wurmple") {
		t.Fatalf("second battle: %+v", r)
	}
	// Route 102: a shiny is free and uses nothing; a dupe (Treecko's family caught) neither.
	sh := wild(290)
	sh.Mons[1].Shiny = true
	if r = Step(st, own(snap(1, party, nil, sh), 277), world, t0, false); r.Status.Kind != "shiny" || len(r.Areas) != 0 {
		t.Fatalf("shiny: %+v", r)
	}
	if r = Step(st, own(snap(1, party, nil, wild(277)), 277), world, t0, false); r.Status.Kind != "dupe" || r.Status.Species != "Treecko" || len(r.Areas) != 0 {
		t.Fatalf("dupe: %+v", r)
	}
	// A legendary: static.
	lg := wild(380)
	lg.Static = true
	if r = Step(st, own(snap(1, party, nil, lg), 277), world, t0, false); r.Status.Kind != "static" || len(r.Areas) != 0 {
		t.Fatalf("static: %+v", r)
	}
	// Trainer battles never count.
	tb := wild(290)
	tb.Wild = false
	if r = Step(st, own(snap(1, party, nil, tb), 277), world, t0, false); len(r.Areas) != 0 || r.Status.Kind != "free" {
		t.Fatalf("trainer: %+v", r)
	}
	if r = Step(st, own(snap(1, party, nil, wild(290)), 277), world, t0, false); len(r.Areas) != 1 || r.Areas[0].ID != 17 {
		t.Fatalf("Route 102 after the dupe: %+v", r)
	}
}

// Encounters count once the run has had a Poké Ball: before, a wild battle uses nothing and says so;
// having had one is for good (Balls), running out later frees nothing.
func TestNoBalls(t *testing.T) {
	st := NewState()
	party := []gen3.Mon{mon(1, 277, 16)}
	s := own(snap(0, party, nil, wild(265)), 277)
	s.Balls = 0
	r := Step(st, s, world, t0, false)
	if len(r.Areas) != 0 || r.Balls || !is(r.Status, "Route 104", "noballs", "") {
		t.Fatalf("no balls: %+v", r)
	}
	s.Battle = gen3.Battle{}
	if r = Step(st, s, world, t0, false); r.Status.Kind != "free" {
		t.Fatalf("after it: %+v", r)
	}
	s.Balls = 3 // bought some
	if r = Step(st, s, world, t0, false); !r.Balls || !st.Balls {
		t.Fatalf("first balls: %+v", r)
	}
	if r = Step(st, s, world, t0, false); r.Balls {
		t.Fatal("balls stored again")
	}
	s.Balls, s.Battle = 0, wild(265) // all thrown: the encounter still counts
	if r = Step(st, s, world, t0, false); len(r.Areas) != 1 || r.Status.Kind != "encounter" {
		t.Fatalf("out of balls later: %+v", r)
	}
}

func TestCatches(t *testing.T) {
	st := NewState()
	starter := mon(1, 277, 16)
	starter.Nick = "Leafy"
	party := []gen3.Mon{starter}
	Step(st, snap(0, party, nil, gen3.Battle{}), world, t0, false) // the baseline
	Step(st, snap(0, party, nil, wild(265)), world, t0, false)     // Route 104: Wurmple
	// Caught the Wurmple: legal, credited.
	wurmple := mon(2, 265, 16)
	party = append(party, wurmple)
	r := Step(st, snap(0, party, nil, gen3.Battle{}), world, t0, false)
	if len(r.Graves) != 0 || len(r.Areas) != 1 || *r.Areas[0].Caught != wurmple.Key() {
		t.Fatalf("legal catch: %+v", r)
	}
	// A Zigzagoon caught on Route 104 after: released, the toast says why; it goes into the box.
	Step(st, snap(0, party, nil, wild(288)), world, t0, false)
	zig := mon(3, 288, 16)
	r = Step(st, snap(0, party, []gen3.Mon{zig}, gen3.Battle{}), world, t0, false)
	want := "You already had your Route 104 encounter (Wurmple). ZIGZAGOON was released."
	if len(r.Graves) != 1 || r.Graves[0].Cause != "released" || !slices.Equal(r.Toasts, []string{want}) || !slices.Equal(r.Remove, []gen3.Key{zig.Key()}) {
		t.Fatalf("illegal catch: %+v", r)
	}
	// A second Wurmple there: released too (the area's catch is made).
	Step(st, snap(0, party, nil, wild(265)), world, t0, false)
	if r = Step(st, snap(0, party, []gen3.Mon{mon(4, 265, 16)}, gen3.Battle{}), world, t0, false); len(r.Graves) != 1 {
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
	Step(st, snap(0, party, nil, wild(288)), world, t0, false)
	r = Step(st, snap(0, party, []gen3.Mon{shiny, hatched, prize, trade}, gen3.Battle{}), world, t0, false)
	if len(r.Graves) != 0 {
		t.Fatalf("exempt released: %+v", r.Graves)
	}
	Step(st, snap(0, party, nil, wild(265)), world, t0, false) // the last battle: a Wurmple
	if r = Step(st, snap(0, party, []gen3.Mon{mon(14, 290, 16)}, gen3.Battle{}), world, t0, false); len(r.Graves) != 0 {
		t.Fatalf("a gift Wingull released: %+v", r.Graves)
	}
	// A catch in an area whose battle was missed: it is that area's encounter.
	Step(st, snap(1, party, nil, gen3.Battle{On: true, Wild: true, Static: true, Mons: wild(290).Mons}), world, t0, false)
	st.foe.free = false
	r = Step(st, snap(1, party, []gen3.Mon{mon(15, 290, 17)}, gen3.Battle{}), world, t0, false)
	if len(r.Graves) != 0 || len(r.Areas) != 1 || r.Areas[0].ID != 17 || r.Areas[0].Species != 290 {
		t.Fatalf("missed battle: %+v", r)
	}
}

func TestDeath(t *testing.T) {
	st := NewState()
	a, b := mon(1, 277, 16), mon(2, 265, 16)
	a.Nick = "Leafy"
	Step(st, snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{}), world, t0, false)
	a.HP = 0
	r := Step(st, snap(0, []gen3.Mon{a, b}, nil, wild(288)), world, t0, false)
	if len(r.Graves) != 1 || r.Graves[0].Nick != "Leafy" || r.Graves[0].Area != "Route 104" || r.Graves[0].Name != "Treecko" ||
		!slices.Equal(r.Toasts, []string{"Leafy fainted and is gone"}) || !slices.Equal(r.Remove, []gen3.Key{a.Key()}) || r.Over || r.Refill {
		t.Fatalf("death: %+v", r)
	}
	// Healed at a Center, still dead: still removed, never buried twice.
	a.HP = 20
	if r = Step(st, snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{}), world, t0, false); len(r.Graves) != 0 || len(r.Remove) != 1 {
		t.Fatalf("healed: %+v", r)
	}
	// A link battle's faint is not a death, nor one just after it: the window starts at the first
	// report out of the battle, however long the battle ran after its last report.
	b.HP = 0
	Step(st, snap(0, []gen3.Mon{b}, nil, gen3.Battle{Link: true}), world, t0, false)
	if r = Step(st, snap(0, []gen3.Mon{b}, nil, gen3.Battle{}), world, t0.Add(5*time.Minute), false); len(r.Graves) != 0 {
		t.Fatalf("link faint: %+v", r)
	}
	// Spared until it is seen with HP again, even after the window.
	if r = Step(st, snap(0, []gen3.Mon{b}, nil, gen3.Battle{}), world, t0.Add(10*time.Minute), false); len(r.Graves) != 0 {
		t.Fatalf("link faint after the window: %+v", r)
	}
	b.HP = 20
	Step(st, snap(0, []gen3.Mon{b}, nil, gen3.Battle{}), world, t0.Add(11*time.Minute), false)
	b.HP = 0
	// The party wipe: the last one dies, the box has a living one.
	boxed := mon(3, 290, 17)
	r = Step(st, snap(0, []gen3.Mon{b}, []gen3.Mon{boxed}, gen3.Battle{}), world, t0.Add(12*time.Minute), false)
	if len(r.Graves) != 1 || !r.Refill || r.Over {
		t.Fatalf("party wipe: %+v", r)
	}
	// Game over: nobody living anywhere (an egg does not count).
	egg := mon(4, 290, 0)
	egg.Egg = true
	// One in the Day Care still lives; then nobody living anywhere (an egg does not count).
	s := snap(0, []gen3.Mon{b}, []gen3.Mon{egg}, gen3.Battle{})
	s.Daycare = []gen3.Mon{mon(5, 288, 16)}
	if r = Step(st, s, world, t0.Add(time.Minute), false); r.Over {
		t.Fatalf("game over with one in the Day Care: %+v", r)
	}
	if r = Step(st, snap(0, []gen3.Mon{b}, []gen3.Mon{egg}, gen3.Battle{}), world, t0.Add(time.Minute), false); !r.Over || r.Refill {
		t.Fatalf("game over: %+v", r)
	}
	// A new game with no Pokémon yet is no game over.
	if r = Step(NewState(), snap(0, nil, nil, gen3.Battle{}), world, t0, false); r.Over {
		t.Fatal("game over before the starter")
	}
}

// TestNoParty: a report with no party (the intro and before the starter, or a saved game's title
// screen: its PC loaded, its party not yet) judges nothing, even with the dead of the run: no game
// over, no party wipe, nothing removed; the catch block stays as it was.
func TestNoParty(t *testing.T) {
	st := NewState()
	a, b := mon(1, 277, 16), mon(2, 265, 16)
	Step(st, snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{}), world, t0, false)
	Step(st, snap(0, []gen3.Mon{a, b}, nil, wild(288)), world, t0, false) // Route 104's encounter
	a.HP = 0
	if r := Step(st, snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{}), world, t0, false); len(r.Graves) != 1 {
		t.Fatalf("death: %+v", r)
	}
	for name, s := range map[string]gen3.Snapshot{
		"intro": {Name: "KENNY"},
		"title": snap(0, nil, []gen3.Mon{a, b}, gen3.Battle{}),
	} {
		r := Step(st, s, world, t0, false)
		if r.Over || r.Refill || len(r.Remove) != 0 || len(r.Graves) != 0 || r.Mons != nil || !slices.Equal(r.Used, []uint8{16}) {
			t.Fatalf("%s: %+v", name, r)
		}
	}
	// Where you are still counts once you are named (before the starter); never in the intro, whose
	// map reads as a real town.
	if r := Step(st, gen3.Snapshot{Name: "KENNY"}, world, t0, false); r.Status.Here != nil {
		t.Errorf("intro has a place: %+v", r.Status.Here)
	}
	named := snap(0, nil, nil, gen3.Battle{})
	named.OTID = 7
	if r := Step(st, named, world, t0, false); r.Status.Here == nil {
		t.Error("a named trainer before the starter has no place")
	}
}

// TestNotReal: faints in an invasion or live PvP battle, or in a Battle Tent or Frontier challenge,
// are never deaths, and the Pokémon seen fainted then are spared until they have HP again.
func TestNotReal(t *testing.T) {
	st := NewState()
	a, b := mon(1, 277, 16), mon(2, 265, 16)
	a.Nick, b.Nick = "Leafy", "Fuzz"
	Step(st, snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{}), world, t0, false)
	// An AI invasion: a trainer battle, no link bit. Both faint: no death, no game over.
	a.HP, b.HP = 0, 0
	tb := wild(288)
	tb.Wild = false
	if r := Step(st, snap(0, []gen3.Mon{a, b}, nil, tb), world, t0, true); len(r.Graves) != 0 || r.Over {
		t.Fatalf("invasion: %+v", r)
	}
	// The invasion is over (live PvP leaves them at 0 HP until healed): still no death.
	if r := Step(st, snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{}), world, t0.Add(time.Minute), false); len(r.Graves) != 0 || r.Over {
		t.Fatalf("after the invasion: %+v", r)
	}
	// Healed; a later faint in a real battle is a death.
	a.HP, b.HP = 20, 20
	Step(st, snap(0, []gen3.Mon{a, b}, nil, gen3.Battle{}), world, t0.Add(2*time.Minute), false)
	a.HP = 0
	if r := Step(st, snap(0, []gen3.Mon{a, b}, nil, tb), world, t0.Add(3*time.Minute), false); len(r.Graves) != 1 {
		t.Fatalf("a real faint after: %+v", r)
	}

	// A Battle Tent (Emerald's Slateport tent, a battle room): the party is rentals; one faints, none
	// is judged, named, removed, and no game over. Back outside, the party is the player's again.
	st = NewState()
	w := world
	w.Game = gen3.Emerald
	b.HP = 20
	Step(st, snap(0, []gen3.Mon{b}, nil, gen3.Battle{}), w, t0, false)
	g, n := tent(t)
	rental := mon(9, 288, 16)
	rental.HP = 0
	s := snap(n, []gen3.Mon{rental}, nil, tb)
	s.MapGroup = g
	if r := Step(st, s, w, t0, false); len(r.Graves) != 0 || r.Over || len(r.Remove) != 0 || r.Refill {
		t.Fatalf("tent: %+v", r)
	}
	if r := Step(st, snap(0, []gen3.Mon{b}, nil, gen3.Battle{}), w, t0.Add(time.Minute), false); len(r.Graves) != 0 || r.Over {
		t.Fatalf("after the tent: %+v", r)
	}
}

// tent is the map of Slateport's Battle Tent battle room in Emerald.
func tent(t *testing.T) (int8, int8) {
	for g := int8(0); g < 40; g++ {
		for n := int8(0); n < 100; n++ {
			if gen3.MapKey(gen3.Emerald, g, n) == "MAP_SLATEPORT_CITY_BATTLE_TENT_BATTLE_ROOM" {
				return g, n
			}
		}
	}
	t.Fatal("no Slateport Battle Tent")
	return 0, 0
}

// TestMons: a report's living Pokémon, where they are, and the shinies the player caught.
func TestMons(t *testing.T) {
	st := NewState()
	a, b, c, d := mon(1, 277, 16), mon(2, 288, 17), mon(3, 265, 16), mon(4, 290, 16)
	a.Nick, b.Shiny, c.HP, d.Nick = "Leafy", true, 0, "Gull"
	s := snap(0, []gen3.Mon{a, c}, []gen3.Mon{b}, gen3.Battle{})
	s.Daycare = []gen3.Mon{d}
	Step(st, s, world, t0, false) // the first report: c faints in the next one
	r := Step(st, s, world, t0, false)
	want := []Mon{
		{Key: a.Key(), Nick: "Leafy", Dex: 277, Area: 16, Where: "party"},
		{Key: b.Key(), Nick: "ZIGZAGOON", Dex: 288, Area: 17, Shiny: true, Where: "pc"},
		{Key: d.Key(), Nick: "Gull", Dex: 290, Area: 16, Where: "daycare"},
	}
	if !slices.Equal(r.Mons, want) {
		t.Fatalf("mons: %+v", r.Mons)
	}
}

// TestMap: every area with wild Pokémon with its encounter: caught (the nickname, dead or alive),
// got away, not met yet; shiny catches marked; an encounter off the wild list still shows.
func TestMap(t *testing.T) {
	w := world
	names := make([]string, 30)
	names[16], names[17], names[18], names[25] = "Route 104", "Route 102", "Route 103", "Littleroot Town"
	w.Areas = gen3.NewAreas([][]uint8{{16, 17}}, names, gen3.Section{ID: 16, Name: "Route 104", Y: 7, H: 3, W: 1}, gen3.Section{ID: 17, Name: "Route 102"}, gen3.Section{ID: 18, Name: "Route 103"})
	alive, dead := gen3.Key{PID: 1}, gen3.Key{PID: 2}
	areas := []Area{{ID: 16, Species: 265, Caught: &alive}, {ID: 17, Species: 288}, {ID: 25, Species: 290, Caught: &dead}}
	graves := []Grave{{Key: dead, Nick: "Gull"}}
	mons := []Mon{{Key: alive, Nick: "Wiggles", Dex: 266}, {Key: gen3.Key{PID: 3}, Nick: "Shine", Dex: 277, Area: 18, Shiny: true}}
	got := Map(w, areas, graves, mons)
	want := []AreaRow{
		{Section: gen3.Section{ID: 16, Name: "Route 104", Y: 7, H: 3, W: 1}, Species: 265, SpeciesName: "Wurmple", Caught: true, Nick: "Wiggles"},
		{Section: gen3.Section{ID: 17, Name: "Route 102"}, Species: 288, SpeciesName: "Zigzagoon"},
		{Section: gen3.Section{ID: 18, Name: "Route 103"}, Shinies: []Shiny{{Dex: 277, Name: "Treecko", Nick: "Shine"}}},
		{Section: gen3.Section{ID: 25, Name: "Littleroot Town"}, Species: 290, SpeciesName: "Wingull", Caught: true, Nick: "Gull", Dead: true},
	}
	if len(got) != len(want) {
		t.Fatalf("map: %+v", got)
	}
	for i := range want {
		if g := got[i]; g.Section != want[i].Section || g.Species != want[i].Species || g.SpeciesName != want[i].SpeciesName ||
			g.Caught != want[i].Caught || g.Nick != want[i].Nick || g.Dead != want[i].Dead || !slices.Equal(g.Shinies, want[i].Shinies) {
			t.Errorf("row %d: %+v, want %+v", i, g, want[i])
		}
	}
}

// The catch block's bitmap: an area is in Used once its encounter is recorded, never for a dupe,
// shiny or static; Allow is the encounter's own wild Pokémon while its battle is on.
func TestCatchBlock(t *testing.T) {
	st := NewState()
	party := []gen3.Mon{mon(1, 277, 16)}
	b := wild(265)
	b.Mons[1].PID = 0xBEEF
	r := Step(st, own(snap(0, party, nil, gen3.Battle{}), 277), world, t0, false)
	if len(r.Used) != 0 || r.Allow != 0 {
		t.Fatalf("before: %+v", r)
	}
	if r = Step(st, own(snap(0, party, nil, b), 277), world, t0, false); !slices.Equal(r.Used, []uint8{16}) || r.Allow != 0xBEEF {
		t.Fatalf("the encounter: used %v, allow %X", r.Used, r.Allow)
	}
	o := wild(288) // fled; another species there: blocked, not allowed
	o.Mons[1].PID = 0xF00D
	if r = Step(st, own(snap(0, party, nil, o), 277), world, t0, false); !slices.Equal(r.Used, []uint8{16}) || r.Allow != 0xBEEF {
		t.Fatalf("second battle: used %v, allow %X", r.Used, r.Allow)
	}
	// Route 102: a dupe, a shiny and a static leave it out.
	d := wild(277)
	d.Mons[1].PID = 1
	sh := wild(290)
	sh.Mons[1].Shiny, sh.Mons[1].PID = true, 2
	lg := wild(380)
	lg.Static, lg.Mons[1].PID = true, 3
	for _, x := range []gen3.Battle{d, sh, lg} {
		if r = Step(st, own(snap(1, party, nil, x), 277), world, t0, false); !slices.Equal(r.Used, []uint8{16}) || r.Allow != 0xBEEF {
			t.Fatalf("%+v: used %v, allow %X", x, r.Used, r.Allow)
		}
	}
	w := wild(290)
	w.Mons[1].PID = 4
	if r = Step(st, own(snap(1, party, nil, w), 277), world, t0, false); !slices.Equal(r.Used, []uint8{16, 17}) || r.Allow != 4 {
		t.Fatalf("Route 102's encounter: used %v, allow %X", r.Used, r.Allow)
	}
}

func TestHMDitto(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	w := World{Game: gen3.Emerald}
	st := NewState()

	hmDitto := func(hp uint16) gen3.Mon {
		return gen3.Mon{
			Personality: 1, OTID: 1, Dex: gen3.DittoDex, Species: gen3.DittoDex,
			Nick: "DITTO", Level: 1, HP: hp, MaxHP: 12,
			Shiny: true, Met: 0xFF, MetLevel: 1,
		}
	}
	starter := func(hp uint16) gen3.Mon {
		return gen3.Mon{
			Personality: 2, OTID: 1, Dex: 258, Species: 258,
			Nick: "KIP", Level: 5, HP: hp, MaxHP: 20,
			Met: 16, MetLevel: 5,
		}
	}

	// Even before picking a starter (once named: OTID != 0), GiveDitto is requested.
	res := Step(st, gen3.Snapshot{OTID: 1, TrainerID: 1}, w, now, false)
	if !res.GiveDitto {
		t.Fatalf("expected GiveDitto=true once named even before starter")
	}

	// First report with a party still asks to deliver HM Ditto if not yet seen.
	res = Step(st, gen3.Snapshot{OTID: 1, TrainerID: 1, Party: []gen3.Mon{starter(20)}}, w, now, false)
	if !res.GiveDitto {
		t.Fatalf("expected GiveDitto=true before HM Ditto is seen")
	}

	// Once HM Ditto appears in PC Box 1, GiveDitto turns off and stays off.
	res = Step(st, gen3.Snapshot{OTID: 1, TrainerID: 1, Party: []gen3.Mon{starter(20)}, Boxes: []gen3.Mon{hmDitto(12)}}, w, now, false)
	if res.GiveDitto || !st.Ditto {
		t.Fatalf("expected GiveDitto=false and st.Ditto=true once seen (got %v, %v)", res.GiveDitto, st.Ditto)
	}

	// HM Ditto is no living Pokémon of the run, wherever it is: the page's alive count leaves it out.
	for where, sn := range map[string]gen3.Snapshot{
		"party":   {Party: []gen3.Mon{starter(20), hmDitto(12)}},
		"pc":      {Party: []gen3.Mon{starter(20)}, Boxes: []gen3.Mon{hmDitto(12)}},
		"daycare": {Party: []gen3.Mon{starter(20)}, Daycare: []gen3.Mon{hmDitto(12)}},
	} {
		sn.OTID, sn.TrainerID = 1, 1
		if res = Step(st, sn, w, now, false); len(res.Mons) != 1 || res.Mons[0].Nick != "KIP" {
			t.Fatalf("HM Ditto in the %s counts as living: %+v", where, res.Mons)
		}
	}

	// HM Ditto fainting in battle is exempt from death (no grave, no toast, no removal).
	res = Step(st, gen3.Snapshot{OTID: 1, TrainerID: 1, Party: []gen3.Mon{starter(20), hmDitto(0)}}, w, now, false)
	if len(res.Graves) != 0 || len(res.Remove) != 0 || len(res.Toasts) != 0 {
		t.Fatalf("HM Ditto faint should be exempt from death: graves=%v remove=%v toasts=%v", res.Graves, res.Remove, res.Toasts)
	}

	// If all real Pokémon die and only the immortal HM Ditto remains, Game Over still triggers!
	res = Step(st, gen3.Snapshot{OTID: 1, TrainerID: 1, Party: []gen3.Mon{starter(0), hmDitto(12)}}, w, now, false)
	if len(res.Graves) != 1 || !res.Over {
		t.Fatalf("expected starter death + Game Over when only HM Ditto remains: graves=%d over=%v", len(res.Graves), res.Over)
	}
}
