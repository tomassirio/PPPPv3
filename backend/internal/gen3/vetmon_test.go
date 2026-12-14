package gen3

import (
	"encoding/binary"
	"errors"
	"testing"
)

func TestForeignMon(t *testing.T) {
	le := binary.LittleEndian
	for _, code := range []string{"AXVE0", "BPEE0"} {
		rom, r := fakeROM(t, code)
		le.PutUint32(rom[r.expTables-romBase+4*(3*101+6):], 179) // medium slow, level 6
		rom[r.baseStats-romBase+28*151+23] = 1                   // a second ability for Mew, to see the bit
		f := Foreign{Dex: 151, Name: "MEWé♀", Level: 5, Exp: 150, PID: 0x00ABCDE1, OTID: 12345, OTName: "AAAA", OTFemale: true,
			IVs: [6]uint8{31, 0, 2, 3, 30, 31}, EVs: [6]uint8{255, 1, 2, 3, 4, 245}, Moves: [4]uint16{1, 144, 0, 93}, PPUps: [4]uint8{3, 0, 0, 1},
			Item: 13, Friendship: 70, Pokerus: 0x21, Origin: OriginKanto, Ribbon: RibbonV2}
		b, err := foreignMon(r, rom, f)
		if err != nil {
			t.Fatal(err)
		}
		g, a, m, ok := open(b)
		if !ok {
			t.Fatalf("%s: bad checksum", code)
		}
		if mon, ok := box(b); !ok || mon.Dex != 151 || mon.Egg {
			t.Fatalf("%s: box() reads %+v %v", code, mon, ok)
		}
		if le.Uint16(g) != 151 || le.Uint16(g[2:]) != 13 || le.Uint32(g[4:]) != 150 || g[8] != 3|1<<6 || g[9] != 70 {
			t.Fatalf("%s: growth % x", code, g)
		}
		// Pound 35 PP with 3 ups: 35 + 35*3/5 = 56; Transform 10; none; Water Spout... 93 (25) with one: 30.
		if le.Uint16(a) != 1 || le.Uint16(a[2:]) != 144 || le.Uint16(a[4:]) != 0 || le.Uint16(a[6:]) != 93 || a[8] != 56 || a[9] != 10 || a[10] != 0 || a[11] != 30 {
			t.Fatalf("%s: attacks % x", code, a)
		}
		met := le.Uint16(m[2:])
		if m[0] != 0x21 || m[1] != 0xFF || met&0x7F != 5 || met>>7&15 != OriginKanto || met>>11&15 != 4 || met>>15 != 1 {
			t.Fatalf("%s: misc % x", code, m[:4])
		}
		ivs := le.Uint32(m[4:])
		if ivs != 31|0<<5|2<<10|3<<15|30<<20|31<<25|1<<31 || le.Uint32(m[8:]) != RibbonV2 {
			t.Fatalf("%s: ivs %08x ribbons %08x", code, ivs, le.Uint32(m[8:]))
		}
		if le.Uint32(b[4:]) != 12345 || b[8] != 0xC7 || b[11] != 0x1B || b[12] != 0xB6 || b[13] != 0xFF || b[0x14] != 0xBB || b[0x18] != 0xFF {
			t.Fatalf("%s: header % x", code, b[:0x20])
		}
		f.Exp, f.Name = 900, "" // outside level 5's band; no nickname: the species name
		b, _ = foreignMon(r, rom, f)
		if g, _, _, _ := open(b); le.Uint32(g[4:]) != 135 || b[8] != 0xC7 || b[9] != 0xBF || b[10] != 0xD1 {
			t.Fatalf("%s: exp %d, name % x", code, le.Uint32(g[4:]), b[8:18])
		}
		if _, err := foreignMon(r, rom, Foreign{Dex: 385, Level: 5}); !errors.Is(err, ErrNoSpecies) {
			t.Fatalf("Jirachi is no veteran: %v", err)
		}
	}
}

func TestDexImport(t *testing.T) {
	for _, c := range []struct {
		g    Game
		code string
	}{{Ruby, "AXVE0"}, {Emerald, "BPEE0"}} {
		rom, _ := fakeROM(t, c.code)
		m, _, b2 := game(c.g)
		f, save1, save2, seen1, seen2 := rsFamily, uint32(rsSave1), uint32(rsSave2), uint32(rsSeen1), uint32(rsSeen2)
		if c.g == Emerald {
			f, save1, save2, seen1, seen2 = eFamily, 0x02010000, 0x02020000, eSeen1, eSeen2
		}
		m[save1+seen2] = make([]byte, 52)
		b2[0x28], b2[0x5C] = 0x80, 0                                                     // owned #8 already, nothing seen
		m.read(save1+uint32(f.flags+f.nationalDex/8), 1)[0] &^= 1 << (f.nationalDex % 8) // game() has it unlocked
		seen, caught := make([]byte, 32), make([]byte, 32)
		seen[0], caught[0], caught[31] = 0x03, 0x01, 0x04 // seen #1, #2; caught #1, #251
		ws, err := DexImport(rom, m.read, seen, caught)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range ws {
			copy(m.read(w.Addr, uint32(len(w.Data))), w.Data)
		}
		for name, at := range map[string]uint32{"seen": save2 + 0x5C, "seen1": save1 + seen1, "seen2": save1 + seen2} {
			if v := m.read(at, 32); v[0] != 0x03 || v[31] != 0x04 {
				t.Fatalf("%s %s: % x", c.g, name, v)
			}
		}
		if v := m.read(save2+0x28, 32); v[0] != 0x81 || v[31] != 0x0C { // game() owns #252
			t.Fatalf("%s owned: % x", c.g, v)
		}
		if v := m.read(save2+0x18, 3); v[1] != 1 || v[2] != 0xDA {
			t.Fatalf("%s pokedex mode, magic: % x", c.g, v)
		}
		if v := m.read(save1+uint32(f.flags+f.flagsLen+2*0x46), 2); binary.LittleEndian.Uint16(v) != 0x302 {
			t.Fatalf("%s VAR_NATIONAL_DEX: % x", c.g, v)
		}
		if v := m.read(save1+uint32(f.flags+f.nationalDex/8), 1)[0]; v>>(f.nationalDex%8)&1 != 1 {
			t.Fatalf("%s FLAG_SYS_NATIONAL_DEX not set", c.g)
		}
		if ws, _ := DexImport(rom, m.read, seen, caught); len(ws) != 4 { // unlocked: only the Pokédex again
			t.Fatalf("%s again: %d writes", c.g, len(ws))
		}
	}
}

func TestFreeBack(t *testing.T) {
	const at = 0x02000000
	boxes := make([]byte, boxesLen)
	full := func(box, slot int) { boxes[(box*30+slot)*boxMonLen] = 1 }
	read := func(addr, n uint32) []byte { return boxes[addr-at-4 : addr-at-4+n] }
	b := blocks{storage: at}
	full(0, 0)
	full(13, 0)
	slot := func(back bool) int {
		a, err := b.free(read, back)
		if err != nil {
			t.Fatal(err)
		}
		return int(a-at-4) / boxMonLen
	}
	if s := slot(false); s != 1 {
		t.Errorf("front: slot %d, want box 1 slot 2", s)
	}
	if s := slot(true); s != 13*30+1 {
		t.Errorf("back: slot %d, want box 14 slot 2", s)
	}
	for i := 0; i < 30; i++ {
		full(13, i)
	}
	if s := slot(true); s != 12*30 {
		t.Errorf("back, box 14 full: slot %d, want box 13 slot 1", s)
	}
	for i := range boxes {
		boxes[i] = 1
	}
	if _, err := b.free(read, true); !errors.Is(err, ErrBoxesFull) {
		t.Errorf("all full: %v", err)
	}
}
