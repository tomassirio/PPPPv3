package gen3

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// battleMem is a battle in RAM: mons[i] = {species, type1, type2, hp, moves...} for battler i.
func battleMem(g Game, choosing bool, flags uint32, absent byte, mons ...[8]uint16) memory {
	a := rsBattleRAM
	if g == Emerald {
		a = eBattleRAM
	}
	le := binary.LittleEndian
	fn := a.choosing | 1
	if !choosing {
		fn = 0x08000001
	}
	b := make([]byte, battlersLen)
	b[0] = byte(len(mons))
	for i, m := range mons {
		b[positionsAt+i] = byte(i) // non-link: position = battler id, odd = foe
		at := b[battleMonsAt+i*battleMonSize:]
		le.PutUint16(at, m[0])
		at[0x21], at[0x22] = byte(m[1]), byte(m[2])
		le.PutUint16(at[0x28:], m[3])
		le.PutUint32(at[0x54:], 0x12345678) // otId: personality 0 is then not shiny
		for j := range 4 {
			le.PutUint16(at[0x0C+2*j:], m[4+j])
		}
	}
	b[absentAt] = absent
	return memory{
		a.inBattle:  {0x02},
		a.mainFunc:  le.AppendUint32(nil, fn),
		a.typeFlags: le.AppendUint32(nil, flags),
		a.count:     b,
		map[Game]uint32{Ruby: rsMain, Emerald: eMain}[g] + 8: le.AppendUint32(nil, 0x08000001), // gMain.savedCallback
	}
}

func TestReadBattle(t *testing.T) {
	water, rock, ground, grass := uint16(TypeWater), uint16(TypeRock), uint16(TypeGround), uint16(TypeGrass)
	mudkip := [8]uint16{283, water, water, 20, 33, 55, 0, 0} // Tackle, Water Gun
	geodude := [8]uint16{74, rock, ground, 15, 33, 111, 0, 0}
	for _, g := range []Game{Ruby, Emerald} {
		// A wild single: Mudkip vs Geodude; the foe's moves are not ours to show.
		b, ok := ReadBattle(g, battleMem(g, true, 0x04, 0, mudkip, geodude).read)
		want := []BattleMon{{Species: 283, Types: [2]uint8{11, 11}, Moves: [4]uint16{33, 55}}, {Foe: true, Species: 74, Types: [2]uint8{5, 4}}}
		if !ok || !b.On || !b.Wild || len(b.Mons) != 2 || b.Mons[0] != want[0] || b.Mons[1] != want[1] {
			t.Fatalf("%s wild single = %+v %v", g, b, ok)
		}
		// A trainer double: battler 2 absent, battler 3 fainted.
		lotad := [8]uint16{295, water, grass, 0, 71, 0, 0, 0}
		b, ok = ReadBattle(g, battleMem(g, true, 0x08|0x01, 1<<2, mudkip, geodude, mudkip, lotad).read)
		if !ok || !b.On || b.Wild || len(b.Mons) != 2 {
			t.Fatalf("%s trainer double = %+v %v", g, b, ok)
		}
		// Before the choosing point: stale data, keep the last read.
		if _, ok := ReadBattle(g, battleMem(g, false, 0x04, 0, mudkip, geodude).read); ok {
			t.Errorf("%s: read before the player chooses", g)
		}
		// A link battle: off.
		if b, ok := ReadBattle(g, battleMem(g, true, 0x02|0x08, 0, mudkip, geodude).read); !ok || b.On || !b.Link {
			t.Errorf("%s link = %+v %v", g, b, ok)
		}
		// A legendary: a static encounter. A shiny foe: personality against otId under 8.
		m := battleMem(g, true, 0x2000, 0, mudkip, geodude)
		foe := m[map[Game]uint32{Ruby: rsBattleRAM.count, Emerald: eBattleRAM.count}[g]][battleMonsAt+battleMonSize:]
		le := binary.LittleEndian
		le.PutUint32(foe[0x48:], 0x12345678^0x00030000)
		if b, ok := ReadBattle(g, m.read); !ok || !b.Static || !b.Mons[1].Shiny || b.Mons[0].Shiny {
			t.Errorf("%s legendary shiny = %+v %v", g, b, ok)
		}
		// Birch's first battle is not a wild encounter; a scripted wild battle (Kecleon, the
		// Electrode balls, Sudowoodo: no flag, CB2_EndScriptedWildBattle) is static.
		if b, ok := ReadBattle(g, battleMem(g, true, 0x10, 0, mudkip, geodude).read); !ok || !b.On || b.Wild {
			t.Errorf("%s first battle = %+v %v", g, b, ok)
		}
		for _, cb := range map[Game][]uint32{Ruby: {0x08081CED, 0x08081D0D}, Emerald: {0x080B0B6D}}[g] {
			m := battleMem(g, true, 0, 0, mudkip, geodude)
			m[map[Game]uint32{Ruby: rsMain, Emerald: eMain}[g]+8] = le.AppendUint32(nil, cb)
			if b, ok := ReadBattle(g, m.read); !ok || !b.Wild || !b.Static {
				t.Errorf("%s scripted wild %#x = %+v %v", g, cb, b, ok)
			}
		}
		// Wally's tutorial is off in both families; Palace, Pyramid, partner and recorded only in Emerald.
		for _, f := range []uint32{0x200, 1 << 17, 1 << 21, 1 << 22, 1 << 24} {
			b, ok := ReadBattle(g, battleMem(g, true, 0x08|f, 0, mudkip, geodude).read)
			if want := g != Emerald && f != 0x200; !ok || b.On != want {
				t.Errorf("%s flags %#x = %+v %v", g, f, b, ok)
			}
		}
		// Safari: the player's battler is empty.
		empty := [8]uint16{}
		if b, ok := ReadBattle(g, battleMem(g, true, 0x80|0x04, 0, empty, geodude).read); !ok || len(b.Mons) != 1 || !b.Mons[0].Foe {
			t.Errorf("%s safari = %+v %v", g, b, ok)
		}
		// Out of a battle.
		if b, ok := ReadBattle(g, memory{}.read); !ok || b.On {
			t.Errorf("%s overworld = %+v %v", g, b, ok)
		}
	}
}

func TestEffect(t *testing.T) {
	for _, c := range []struct {
		attack uint8
		defend [2]uint8
		want   float64
	}{
		{TypeWater, [2]uint8{TypeRock, TypeGround}, 4},
		{TypeElectric, [2]uint8{TypeGround, TypeGround}, 0},
		{TypeNormal, [2]uint8{TypeGhost, TypeGhost}, 0},
		{TypeFighting, [2]uint8{TypeGhost, TypeDark}, 0},
		{TypeFire, [2]uint8{TypeWater, TypeDragon}, 0.25},
		{TypeFire, [2]uint8{TypeGrass, TypeGrass}, 2}, // a mono-type counts once
		{TypeNormal, [2]uint8{TypeWater, TypeWater}, 1},
		{TypeMystery, [2]uint8{TypeWater, TypeWater}, 1},
	} {
		if got := Effect(c.attack, c.defend); got != c.want {
			t.Errorf("Effect(%d, %v) = %v, want %v", c.attack, c.defend, got, c.want)
		}
	}
}

func TestDiffBattleIsNoEvent(t *testing.T) {
	cur := Snapshot{Battle: Battle{On: true, Wild: true, Mons: []BattleMon{{Species: 74, Foe: true}}}}
	if ev := Diff(Snapshot{}, cur); len(ev) != 0 { // the worker reports a battle change itself: nothing stored
		t.Fatalf("battle on gave %v", ev)
	}
}

// TestBattleROMs checks the chart against each ROM's gTypeEffectiveness (pret .sym, the rev 1/2
// and Emerald rows; the test ROMs are Rev 2) and the battle names. Skips without ROMs.
func TestBattleROMs(t *testing.T) {
	dir := os.Getenv("PPPP_TEST_ROMS")
	paths, _ := filepath.Glob(filepath.Join(dir, "*.gba"))
	if dir == "" || len(paths) == 0 {
		t.Skip("PPPP_TEST_ROMS has no .gba files")
	}
	table := map[string]uint32{"AXVE1": 0x081F9738, "AXVE2": 0x081F9738, "AXPE1": 0x081F96C8, "AXPE2": 0x081F96C8, "BPEE0": 0x0831ACE8}
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		r, ok := Identify(rom)
		if !ok {
			continue
		}
		if at, ok := table[string(rom[0xAC:0xB0])+string('0'+rom[0xBC])]; ok {
			got := rom[at-romBase:][:3*len(chart)+3] // the chart, the Foresight separator between
			var want []byte
			for i, c := range chart {
				if i == len(chart)-2 {
					want = append(want, 0xFE, 0xFE, 0)
				}
				want = append(want, c[:]...)
			}
			if string(got) != string(want) {
				t.Errorf("%s: chart differs from the ROM's\n got %v\nwant %v", path, got, want)
			}
		}
		n, ok := ReadNames(rom)
		if !ok {
			t.Fatalf("%s (%s): no names", path, r.Game)
		}
		if n.Species[25] != "Pikachu" || n.Species[411] != "Chimecho" || n.Moves[33].Name != "Tackle" ||
			n.Moves[85] != (Move{"Thunderbolt", TypeElectric, 95}) || n.Moves[33].Power != 35 {
			t.Errorf("%s: names %q %q %+v %+v", path, n.Species[25], n.Species[411], n.Moves[33], n.Moves[85])
		}
	}
}
