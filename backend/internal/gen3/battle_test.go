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
		// A wild single: Mudkip vs Geodude (the foe's details: TestReadBattleFoe).
		b, ok := ReadBattle(g, battleMem(g, true, 0x04, 0, mudkip, geodude).read)
		want := []BattleMon{{Species: 283, Types: [2]uint8{11, 11}, Moves: [4]uint16{33, 55}}, {Foe: true, Species: 74, Types: [2]uint8{5, 4}}}
		if bare := b.Bare(); !ok || !b.On || !b.Wild || len(b.Mons) != 2 || bare.Mons[0] != want[0] || bare.Mons[1] != want[1] || b.Mons[1].Info.HP != 15 {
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
		// The intro: stale until BattleIntroDrawTrainersOrMonsSprites has run, then read (the foe
		// slides in) through TryDoEventsBeforeFirstTurn; after it, mid-turn, the last read again.
		a := map[Game]battleRAM{Ruby: rsBattleRAM, Emerald: eBattleRAM}[g]
		for fn, want := range map[uint32]bool{a.introFilled: false, a.introFilled + 0x40: true, a.introLast: true, a.introLast + 0x10: false} {
			m := battleMem(g, false, 0x04, 0, mudkip, geodude)
			m[a.mainFunc] = binary.LittleEndian.AppendUint32(nil, fn|1)
			if b, ok := ReadBattle(g, m.read); ok != want || ok && !b.On {
				t.Errorf("%s main func %#x = %+v %v, want ok %v", g, fn, b, ok, want)
			}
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
		// Wally's tutorial shows, as no wild battle. Palace, Pyramid, partner and recorded only in Emerald.
		for _, f := range []uint32{0x200, 1 << 17, 1 << 21, 1 << 22, 1 << 24} {
			b, ok := ReadBattle(g, battleMem(g, true, 0x08|f, 0, mudkip, geodude).read)
			if want := g != Emerald || f == 0x200; !ok || b.On != want || b.Tutorial != (f == 0x200) || b.Tutorial && b.Wild {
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

// TestReadBattleFoe lays a foe out as pret's struct BattlePokemon and reads its details back; the
// player's battler keeps none, and Bare drops them for the recorder.
func TestReadBattleFoe(t *testing.T) {
	le := binary.LittleEndian
	for _, g := range []Game{Ruby, Emerald} {
		m := battleMem(g, true, 0x04, 0, [8]uint16{283, 11, 11, 20, 33}, [8]uint16{261, 17, 17, 9, 33, 336})
		foe := m[map[Game]uint32{Ruby: rsBattleRAM.count, Emerald: eBattleRAM.count}[g]][battleMonsAt+battleMonSize:]
		for j, v := range []uint16{8, 7, 9, 6, 5} { // attack, defense, speed, spAttack, spDefense
			le.PutUint16(foe[2+2*j:], v)
		}
		le.PutUint32(foe[0x14:], 21|28<<5|9<<10|28<<15|14<<20|12<<25)
		foe[0x20] = 50                         // Run Away
		copy(foe[0x24:], []byte{30, 40, 0, 0}) // pp
		foe[0x2A] = 3                          // level
		le.PutUint16(foe[0x2C:], 12)           // maxHP
		le.PutUint16(foe[0x2E:], 139)          // item
		foe[0x3B] = 0b0100                     // one PP Up on the second move
		le.PutUint32(foe[0x4C:], 1<<3)         // poisoned
		b, ok := ReadBattle(g, m.read)
		want := FoeInfo{Level: 3, HP: 9, MaxHP: 12, Stats: [5]uint16{8, 7, 9, 6, 5}, IVs: 21 | 28<<5 | 9<<10 | 28<<15 | 14<<20 | 12<<25,
			Ability: 50, PP: [4]uint8{30, 40}, PPBonuses: 4, Item: 139, Status: 8}
		if !ok || len(b.Mons) != 2 || b.Mons[1].Info != want || b.Mons[1].Moves != [4]uint16{33, 336} || b.Mons[0].Info != (FoeInfo{}) {
			t.Fatalf("%s foe = %+v %v", g, b, ok)
		}
		bare := b.Bare()
		if bare.Mons[1].Info != (FoeInfo{}) || bare.Mons[1].Moves != [4]uint16{} || bare.Mons[0].Moves != b.Mons[0].Moves || b.Mons[1].Info != want {
			t.Errorf("%s bare = %+v (from %+v)", g, bare, b)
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
		if n.Species[25] != "Pikachu" || n.Species[411] != "Chimecho" ||
			n.Moves[33].Name != "Tackle" || n.Moves[33].Type != TypeNormal || n.Moves[33].Power != 35 || n.Moves[33].Accuracy != 95 || n.Moves[33].PP != 35 || n.Moves[33].Description == "" ||
			n.Moves[85].Name != "Thunderbolt" || n.Moves[85].Type != TypeElectric || n.Moves[85].Power != 95 || n.Moves[85].Accuracy != 100 || n.Moves[85].PP != 15 || n.Moves[85].Description == "" ||
			n.Moves[129].Accuracy != 0 {
			t.Errorf("%s: names %q %q %+v %+v %+v", path, n.Species[25], n.Species[411], n.Moves[33], n.Moves[85], n.Moves[129])
		}
		if MoveCategory(TypeNormal, 35) != "physical" || MoveCategory(TypeGhost, 80) != "physical" ||
			MoveCategory(TypeDark, 80) != "special" || MoveCategory(TypeElectric, 95) != "special" ||
			MoveCategory(TypeNormal, 0) != "status" || MoveCategory(TypeFighting, 1) != "physical" {
			t.Errorf("MoveCategory mismatch")
		}
		if len(n.Abilities) != 78 || n.Abilities[1] != "Stench" || n.Abilities[50] != "Run Away" || n.Abilities[77] != "Air Lock" {
			t.Errorf("%s: abilities %q", path, n.Abilities)
		}
		if n.Gender[25] != 127 || n.Gender[113] != 254 || n.Gender[81] != 255 || n.Items[13] != "Potion" {
			t.Errorf("%s: gender %d %d %d, item 13 %q", path, n.Gender[25], n.Gender[113], n.Gender[81], n.Items[13])
		}
		if n.Types[25] != [2]uint8{TypeElectric, TypeElectric} || n.Types[285] != [2]uint8{TypeWater, TypeGround} {
			t.Errorf("%s: types pikachu=%v swampert=%v", path, n.Types[25], n.Types[285])
		}
	}
}

// The killing blow never comes back to the player's choice: Follow takes the foe's HP and status from
// the battle as it runs, and leaves a foe it does not know (the trainer's next one) alone.
func TestFollow(t *testing.T) {
	le := binary.LittleEndian
	for _, g := range []Game{Ruby, Emerald} {
		m := battleMem(g, true, 0x04, 0, [8]uint16{283, 11, 11, 20, 33}, [8]uint16{261, 17, 17, 9, 33, 336})
		foe := m[map[Game]uint32{Ruby: rsBattleRAM.count, Emerald: eBattleRAM.count}[g]][battleMonsAt+battleMonSize:]
		le.PutUint16(foe[0x2C:], 12)
		le.PutUint32(foe[0x48:], 77)
		b, ok := ReadBattle(g, m.read)
		if !ok || len(b.Mons) != 2 {
			t.Fatalf("%s: %+v %v", g, b, ok)
		}
		le.PutUint16(foe[0x28:], 0)
		le.PutUint32(foe[0x4C:], 1<<3)
		v, ok := ReadBattleVitals(g, m.read)
		now := b.Follow(v)
		if !ok || len(now.Mons) != 2 || now.Mons[1].Info.HP != 0 || now.Mons[1].Info.Status != 8 || now.Mons[1].Info.MaxHP != 12 {
			t.Fatalf("%s followed: %+v %v", g, now, ok)
		}
		if b.Mons[1].Info.HP != 9 || now.Equal(b) || !now.Bare().Equal(b.Bare()) {
			t.Errorf("%s: Follow changed the read it came from, or what the recorder stores", g)
		}
		le.PutUint32(foe[0x48:], 78) // the next one is out
		le.PutUint16(foe[0x28:], 11)
		if v, _ := ReadBattleVitals(g, m.read); !now.Follow(v).Equal(now) {
			t.Errorf("%s: another foe's HP taken", g)
		}
	}
	if _, ok := ReadBattleVitals(Ruby, memory{}.read); ok {
		t.Error("vitals out of a battle")
	}
}

// A critical hit counts once, when its target loses HP; poison after it, and one older than the
// choice, do not.
func TestFollowCrit(t *testing.T) {
	le := binary.LittleEndian
	for _, g := range []Game{Ruby, Emerald} {
		m := battleMem(g, true, 0x04, 0, [8]uint16{283, 11, 11, 20, 33}, [8]uint16{261, 17, 17, 9, 33, 336})
		at := m[map[Game]uint32{Ruby: rsBattleRAM.count, Emerald: eBattleRAM.count}[g]]
		mine, foe := at[battleMonsAt:], at[battleMonsAt+battleMonSize:]
		le.PutUint32(mine[0x48:], 55)
		le.PutUint32(foe[0x48:], 77)
		at[critAt], at[targetAt] = 2, 1 // last turn's
		b, _ := ReadBattle(g, m.read)
		step := func(mult, target byte, myHP, foeHP uint16, want Crit) {
			t.Helper()
			at[critAt], at[targetAt] = mult, target
			le.PutUint16(mine[0x28:], myHP)
			le.PutUint16(foe[0x28:], foeHP)
			v, _ := ReadBattleVitals(g, m.read)
			if b = b.Follow(v); b.Crit != want {
				t.Fatalf("%s: crit %+v, want %+v", g, b.Crit, want)
			}
		}
		step(2, 1, 20, 8, Crit{})      // poison, on last turn's critical hit
		step(1, 1, 20, 7, Crit{})      // a plain hit
		step(2, 0, 20, 7, Crit{})      // rolled, not landed
		step(2, 0, 12, 7, Crit{55, 1}) // mine takes it
		step(2, 0, 10, 7, Crit{55, 1}) // poison after it
		step(1, 1, 10, 7, Crit{55, 1}) // the next move starts
		step(2, 1, 10, 0, Crit{77, 2}) // and fells the foe
		if bare := b.Bare(); bare.Crit != (Crit{}) {
			t.Errorf("%s: the recorder stores %+v", g, bare.Crit)
		}
	}
}
