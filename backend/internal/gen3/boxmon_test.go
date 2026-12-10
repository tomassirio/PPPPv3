package gen3

import (
	"encoding/binary"
	"errors"
	"testing"
)

// fakeROM is a cartridge of revision code (e.g. "AXVE0") holding only what BoxMon reads, for Mew
// (Pound at 1, Transform at 10) and Jirachi (internal 409: six moves by level 5, one twice).
func fakeROM(t *testing.T, code string) ([]byte, ROM) {
	t.Helper()
	le := binary.LittleEndian
	r := roms[code]
	rom := make([]byte, r.learnsets-romBase+4*speciesCount+0x100)
	copy(rom[0xAC:], code[:4])
	rom[0xBC] = code[4] - '0'
	at := func(p uint32) []byte { return rom[p-romBase:] }
	free := r.learnsets + 4*speciesCount // learnsets go after the pointer table
	for _, m := range []struct {
		sp         uint16
		name       []byte
		growth     byte
		friendship byte
		learnset   []uint16
	}{
		{151, []byte{0xC7, 0xBF, 0xD1, 0xFF}, 3, 100, []uint16{1<<9 | 1, 10<<9 | 144, 0xFFFF}}, // MEW: medium slow
		{409, []byte{0xC4, 0xC3, 0xCC, 0xBB, 0xBD, 0xC2, 0xC3, 0xFF}, 5, 100, []uint16{1<<9 | 273, 1<<9 | 93, 1<<9 | 273, // JIRACHI: slow
			2<<9 | 156, 3<<9 | 129, 4<<9 | 270, 5<<9 | 94, 6<<9 | 248, 0xFFFF}},
	} {
		copy(at(r.speciesNames+11*uint32(m.sp)), m.name)
		at(r.baseStats + 28*uint32(m.sp))[18] = m.friendship
		at(r.baseStats + 28*uint32(m.sp))[19] = m.growth
		le.PutUint32(at(r.learnsets+4*uint32(m.sp)), free)
		for i, v := range m.learnset {
			le.PutUint16(at(free+2*uint32(i)), v)
		}
		free += 2 * uint32(len(m.learnset))
	}
	le.PutUint32(at(r.expTables+4*(3*101+5)), 135) // medium slow, level 5
	le.PutUint32(at(r.expTables+4*(5*101+5)), 156) // slow, level 5
	for move, pp := range map[uint16]byte{1: 35, 93: 25, 94: 10, 129: 20, 144: 10, 156: 10, 270: 20, 273: 10} {
		at(r.battleMoves + 12*uint32(move))[4] = pp
	}
	return rom, r
}

// open decrypts an 80-byte BoxPokemon the game's way: its four substructures in GetSubstruct's
// order (written out here from pret, not from orders), and whether its checksum holds.
func open(b []byte) (growth, attacks, misc []byte, sumOK bool) {
	le := binary.LittleEndian
	pid, key := le.Uint32(b), le.Uint32(b)^le.Uint32(b[4:])
	data := make([]byte, 48)
	var sum uint16
	for i := 0; i < 48; i += 4 {
		le.PutUint32(data[i:], le.Uint32(b[0x20+i:])^key)
	}
	for i := 0; i < 48; i += 2 {
		sum += le.Uint16(data[i:])
	}
	order := []string{"GAEM", "GAME", "GEAM", "GEMA", "GMAE", "GMEA", "AGEM", "AGME", "AEGM", "AEMG", "AMGE", "AMEG",
		"EGAM", "EGMA", "EAGM", "EAMG", "EMGA", "EMAG", "MGAE", "MGEA", "MAGE", "MAEG", "MEGA", "MEAG"}[pid%24]
	part := func(c byte) []byte {
		for i := range 4 {
			if order[i] == c {
				return data[12*i : 12*i+12]
			}
		}
		return nil
	}
	return part('G'), part('A'), part('M'), sum == le.Uint16(b[0x1C:])
}

func TestNewMon(t *testing.T) {
	le := binary.LittleEndian
	for _, code := range []string{"AXVE0", "AXPE1", "BPEE0"} {
		rom, r := fakeROM(t, code)
		tr := trainer{name: [7]byte{0xC7, 0xBB, 0xD3, 0xFF, 0, 0, 0}, gender: 1, id: 0x0001E240}
		for o := range uint32(24) { // every substructure order
			pid := 0x1000*24 + o
			b, err := newMon(r, rom, 151, 5, pid, 0x3FFFFFFF, tr)
			if err != nil {
				t.Fatalf("%s: %v", code, err)
			}
			g, a, m, ok := open(b)
			if !ok {
				t.Fatalf("%s order %d: bad checksum", code, o)
			}
			if mon, ok := box(b); !ok || mon.Species != 151 || mon.Dex != 151 || mon.Egg || mon.Shiny {
				t.Fatalf("%s order %d: box() reads %+v, %v", code, o, mon, ok)
			}
			if sp, exp, fr := le.Uint16(g), le.Uint32(g[4:]), g[9]; sp != 151 || exp != 135 || fr != 100 {
				t.Fatalf("%s order %d: growth %d %d %d", code, o, sp, exp, fr)
			}
			if mv, pp := le.Uint16(a), a[8]; mv != 1 || pp != 35 || le.Uint16(a[2:]) != 0 {
				t.Fatalf("%s order %d: moves % x", code, o, a)
			}
			met, otGender := le.Uint16(m[2:]), uint16(1) // the player's (tr.gender)
			if r.Game == Emerald {
				otGender = 0 // the other: Emerald's summary then says "fateful encounter"
			}
			if m[1] != 0xFF || met&0x7F != 5 || met>>7&0xF != uint16(origin[r.Game]) || met>>11&0xF != 4 || met>>15 != otGender {
				t.Fatalf("%s order %d: met % x", code, o, m[:4])
			}
			if le.Uint32(m[4:]) != 0x3FFFFFFF || le.Uint32(m[8:]) != 1<<31 {
				t.Fatalf("%s order %d: IVs %x, ribbons %x", code, o, le.Uint32(m[4:]), le.Uint32(m[8:]))
			}
			if le.Uint32(b[4:]) != tr.id || string(b[0x14:0x1B]) != string(tr.name[:]) || b[0x12] != 2 || b[0x13] != 2 || b[8] != 0xC7 {
				t.Fatalf("%s order %d: header % x", code, o, b[:0x20])
			}
		}
		// Jirachi (Dex 385, internal 409) at 5: the last four of its moves, a known one skipped.
		b, err := newMon(r, rom, 385, 5, 7, 0, tr)
		if err != nil {
			t.Fatal(err)
		}
		g, a, _, _ := open(b)
		if le.Uint16(g) != 409 || le.Uint32(g[4:]) != 156 {
			t.Fatalf("%s: Jirachi growth % x", code, g)
		}
		if got := [4]uint16{le.Uint16(a), le.Uint16(a[2:]), le.Uint16(a[4:]), le.Uint16(a[6:])}; got != [4]uint16{156, 129, 270, 94} {
			t.Fatalf("%s: Jirachi moves %v", code, got)
		}
		if _, err := newMon(r, rom, 0, 5, 7, 0, tr); !errors.Is(err, ErrNoSpecies) {
			t.Fatalf("dex 0: %v", err)
		}
	}
}

func TestBoxMon(t *testing.T) {
	le := binary.LittleEndian
	for _, c := range []struct {
		g    Game
		code string
	}{{Ruby, "AXVE0"}, {Emerald, "BPEE0"}} {
		rom, _ := fakeROM(t, c.code)
		m, _, b2 := game(c.g)
		le.PutUint32(b2[0x0A:], 0x0001E240)
		storage := uint32(rsFamily.storage)
		if c.g == Emerald {
			storage = 0x02030000
		}
		boxes := m.read(storage+4, boxesLen)
		save1, save2, seen1, seen2 := uint32(rsSave1), uint32(rsSave2), uint32(0x938), uint32(0x3A8C)
		if c.g == Emerald {
			save1, save2, seen1, seen2 = 0x02010000, 0x02020000, 0x988, 0x3B24
		}
		m[save1+seen2] = make([]byte, 52) // past what game() lays out
		b2[0x28+18] = 0x01                // owned #145: Mew's byte keeps its other bits
		// game() holds Treecko in slot 0, an egg in 31, Mewtwo in 50: Mew goes to 1, then 2, ...
		for i := 1; i <= 40; i++ {
			ws, err := BoxMon(rom, m.read, 151, 5)
			if err != nil {
				t.Fatalf("%s mon %d: %v", c.g, i, err)
			}
			if len(ws) != 5 {
				t.Fatalf("%s: %d writes", c.g, len(ws))
			}
			for _, w := range ws {
				copy(m.read(w.Addr, uint32(len(w.Data))), w.Data)
			}
		}
		// Mew (151) is bit 6 of byte 18 in the Pokédex: owned and seen in SaveBlock2, seen in
		// SaveBlock1's two copies (pret GetSetPokedexFlag).
		for name, at := range map[string]uint32{"owned": save2 + 0x28, "seen": save2 + 0x5C, "seen1": save1 + seen1, "seen2": save1 + seen2} {
			want := byte(1 << 6)
			if name == "owned" {
				want |= 0x01
			}
			if got := m.read(at+18, 1)[0]; got != want {
				t.Fatalf("%s %s byte 18: %08b, want %08b", c.g, name, got, want)
			}
		}
		for slot, want := range map[int]uint16{0: 277, 1: 151, 30: 151, 31: 280, 32: 151, 41: 151, 42: 0, 50: 150} {
			mon, ok := box(boxes[slot*boxMonLen : (slot+1)*boxMonLen])
			if !ok && want != 0 || ok && mon.Species != want || want == 151 && mon.Shiny {
				t.Fatalf("%s slot %d: %+v %v, want species %d", c.g, slot, mon, ok, want)
			}
			if want == 151 && le.Uint32(boxes[slot*boxMonLen+4:]) != 0x0001E240 {
				t.Fatalf("%s slot %d: OT id %x", c.g, slot, le.Uint32(boxes[slot*boxMonLen+4:]))
			}
		}
		for i := range boxes { // every slot taken
			if boxes[i] == 0 && i%boxMonLen == 0 {
				boxes[i] = 1
			}
		}
		if _, err := BoxMon(rom, m.read, 151, 5); !errors.Is(err, ErrBoxesFull) {
			t.Fatalf("%s full boxes: %v", c.g, err)
		}
	}
	rom, _ := fakeROM(t, "BPEE0")
	if _, err := BoxMon(rom, memory{}.read, 151, 5); !errors.Is(err, ErrNoGame) {
		t.Fatalf("no pointers: %v", err)
	}
}
