package guide

import (
	"reflect"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

func TestAdvice(t *testing.T) {
	n := gen3.Names{Species: make([]string, 412), Moves: make([]gen3.Move, 355)}
	n.Species[283], n.Species[74], n.Species[41] = "Mudkip", "Geodude", "Zubat"
	n.Moves[33] = gen3.Move{Name: "Tackle", Type: gen3.TypeNormal, Power: 35}
	n.Moves[55] = gen3.Move{Name: "Water Gun", Type: gen3.TypeWater, Power: 40}
	n.Moves[45] = gen3.Move{Name: "Growl", Type: gen3.TypeNormal}
	n.Moves[84] = gen3.Move{Name: "Thundershock", Type: gen3.TypeElectric, Power: 40}
	mudkip := gen3.BattleMon{Species: 283, Types: [2]uint8{gen3.TypeWater, gen3.TypeWater}, Moves: [4]uint16{33, 45, 55}}
	geodude := gen3.BattleMon{Foe: true, Species: 74, Types: [2]uint8{gen3.TypeRock, gen3.TypeGround}}
	zubat := gen3.BattleMon{Foe: true, Species: 41, Types: [2]uint8{gen3.TypePoison, gen3.TypeFlying}}

	a := Advice(gen3.Battle{On: true, Wild: true, Mons: []gen3.BattleMon{mudkip, geodude}}, [52]byte{}, n)
	want := BattleAdvice{T: "battle", On: true, Foes: []Foe{{Name: "Geodude", Types: []string{"Rock", "Ground"}}}, Mons: []Fight{{Name: "Mudkip", Moves: []Hit{
		{Move: "Tackle", Foe: "Geodude", Type: "Normal", Mult: 0.5, Label: "Not very effective"},
		{Move: "Growl", Foe: "Geodude", Type: "Normal", Mult: -1},
		{Move: "Water Gun", Foe: "Geodude", Type: "Water", Mult: 4, Label: "Super effective ×4", Best: true},
	}}}, Catch: "Geodude isn't in your Pokédex yet. Weaken it, then throw a Poké Ball."}
	if !reflect.DeepEqual(a, want) {
		t.Fatalf("wild single\n got %+v\nwant %+v", a, want)
	}
	var owned [52]byte
	owned[73/8] |= 1 << (73 % 8) // #74 Geodude: bit 73
	if a := Advice(gen3.Battle{On: true, Wild: true, Mons: []gen3.BattleMon{mudkip, geodude}}, owned, n); a.Catch != "" {
		t.Errorf("owned Geodude: %q", a.Catch)
	}
	if a := Advice(gen3.Battle{On: true, Mons: []gen3.BattleMon{mudkip, geodude}}, [52]byte{}, n); a.Catch != "" {
		t.Errorf("trainer battle: %q", a.Catch)
	}
	// A double: one hit per move and foe, no catch line; Electric on Ground is no effect.
	pika := gen3.BattleMon{Species: 283, Types: [2]uint8{gen3.TypeElectric, gen3.TypeElectric}, Moves: [4]uint16{84}}
	a = Advice(gen3.Battle{On: true, Wild: true, Mons: []gen3.BattleMon{pika, geodude, zubat}}, [52]byte{}, n)
	hits := a.Mons[0].Moves
	if a.Catch != "" || len(hits) != 2 || hits[0].Label != "No effect" || hits[1] != (Hit{Move: "Thundershock", Foe: "Zubat", Type: "Electric", Mult: 2, Label: "Super effective ×2", Best: true}) {
		t.Errorf("double = %+v", a)
	}
	if !a.Double {
		t.Error("a double has Double set")
	}
	// Two foes of one species are still a double.
	if a := Advice(gen3.Battle{On: true, Wild: true, Mons: []gen3.BattleMon{pika, geodude, geodude}}, [52]byte{}, n); !a.Double {
		t.Error("two Geodudes: not Double")
	}
	// Fixed damage: no effectiveness label except an immunity.
	n.Moves[69] = gen3.Move{Name: "Seismic Toss", Type: gen3.TypeFighting, Power: 1}
	n.Moves[101] = gen3.Move{Name: "Night Shade", Type: gen3.TypeGhost, Power: 1}
	toss := gen3.BattleMon{Species: 283, Moves: [4]uint16{69, 101}}
	normal := gen3.BattleMon{Foe: true, Species: 41, Types: [2]uint8{gen3.TypeNormal, gen3.TypeNormal}}
	hits = Advice(gen3.Battle{On: true, Mons: []gen3.BattleMon{toss, geodude}}, [52]byte{}, n).Mons[0].Moves
	if hits[0].Label != "" || hits[0].Mult != 1 { // Fighting vs Rock/Ground is not Seismic Toss's business
		t.Errorf("Seismic Toss vs Geodude = %+v", hits[0])
	}
	hits = Advice(gen3.Battle{On: true, Mons: []gen3.BattleMon{toss, normal}}, [52]byte{}, n).Mons[0].Moves
	if hits[1].Label != "No effect" {
		t.Errorf("Night Shade vs Normal = %+v", hits[1])
	}
	// A Safari battle with a foe already owned: nothing to show, so off.
	var all [52]byte
	for i := range all {
		all[i] = 0xFF
	}
	if a := Advice(gen3.Battle{On: true, Wild: true, Mons: []gen3.BattleMon{geodude}}, all, n); a.On {
		t.Errorf("safari, owned = %+v", a)
	}
	if off := Advice(gen3.Battle{}, [52]byte{}, n); !reflect.DeepEqual(off, BattleAdvice{T: "battle"}) {
		t.Errorf("off = %+v", off)
	}
}
