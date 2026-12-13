package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func apply(m memory, ws []Write) {
	for _, w := range ws {
		copy(m.read(w.Addr, uint32(len(w.Data))), w.Data)
	}
}

func TestTidy(t *testing.T) {
	le := binary.LittleEndian
	for _, c := range []struct {
		g    Game
		code string
	}{{Ruby, "AXVE0"}, {Emerald, "BPEE0"}} {
		rom, r := fakeROM(t, c.code)
		// Mewtwo (150): base stats 106/110/90/130/154/90, growth 0; level n at n³ points.
		copy(rom[r.baseStats+28*150-romBase:], []byte{106, 110, 90, 130, 154, 90})
		for l := uint32(2); l <= 100; l++ {
			le.PutUint32(rom[r.expTables+4*l-romBase:], l*l*l)
		}
		treecko, mewtwo := Key{0x12345678, 0xCAFEBABE}, Key{0x55, 0x99}
		m, _, _ := game(c.g)
		storage, _ := storageAt(c.g, m.read)
		copy(m.read(storage+31*boxMonLen, boxMonLen), encodeBox(0x77, 0x88, 280, true, 0)) // the egg's own key (game() gives it the Treecko's)
		// Nothing gone and a living Pokémon in the party: nothing to write.
		if ws, n, err := Tidy(rom, m.read, nil); err != nil || len(ws) != 0 || n != 0 {
			t.Fatalf("%s nothing: %v %d %v", c.g, ws, n, err)
		}
		// Treecko dies: the egg is left, not living: the box's Treecko and Mewtwo come up (the egg in 31 stays).
		ws, n, err := Tidy(rom, m.read, []Key{treecko})
		if err != nil || n != 2 {
			t.Fatalf("%s wipe: %d %v", c.g, n, err)
		}
		apply(m, ws)
		s, ok := Read(c.g, m.read)
		if !ok || len(s.Party) != 3 || !s.Party[0].Egg || s.Party[1].Species != 277 || s.Party[2].Species != 150 {
			t.Fatalf("%s party after the wipe: %+v %v", c.g, s.Party, ok)
		}
		// Level 1 at 0 points; Timid (85 % 25 = 10): Speed up, Attack down.
		mt := s.Party[2]
		if mt.Level != 1 || mt.HP != 13 || mt.MaxHP != 13 {
			t.Fatalf("%s Mewtwo level %d HP %d/%d", c.g, mt.Level, mt.HP, mt.MaxHP)
		}
		_, at := party(c.g)
		e := m.read(at+2*partyLen, partyLen)
		if atk, spe, mail := le.Uint16(e[0x5A:]), le.Uint16(e[0x5E:]), e[0x55]; atk != 6 || spe != 7 || mail != 0xFF {
			t.Fatalf("%s Mewtwo attack %d speed %d mail %x", c.g, atk, spe, mail)
		}
		if len(s.Boxes) != 1 || !s.Boxes[0].Egg {
			t.Fatalf("%s boxes after the wipe: %+v", c.g, s.Boxes)
		}
		// Mewtwo dies in the party: it goes, the rest shift up; Treecko lives, so nothing comes up.
		ws, n, _ = Tidy(rom, m.read, []Key{mewtwo})
		apply(m, ws)
		if s, _ = Read(c.g, m.read); n != 0 || len(s.Party) != 2 || s.Party[1].Species != 277 {
			t.Fatalf("%s after Mewtwo: %+v", c.g, s.Party)
		}
		// The last living one cannot go: never a party without one.
		if ws, _, err := Tidy(rom, m.read, []Key{s.Party[1].Key()}); !errors.Is(err, ErrNoLiving) || ws != nil {
			t.Fatalf("%s no living left: %v %v", c.g, ws, err)
		}
		// A dead one in the boxes is zeroed there.
		egg := s.Boxes[0].Key()
		ws, _, _ = Tidy(rom, m.read, []Key{egg})
		apply(m, ws)
		if s, _ = Read(c.g, m.read); len(s.Boxes) != 0 || len(s.Party) != 2 {
			t.Fatalf("%s egg from the box: %+v %+v", c.g, s.Party, s.Boxes)
		}
	}
	// Mail: a party Pokémon that goes frees its SaveBlock1 mail slot.
	for _, c := range []struct {
		g    Game
		code string
		mail uint32
	}{{Ruby, "AXVE0", rsSave1 + 0x2B4C}, {Emerald, "BPEE0", 0x02010000 + 0x2BE0}} {
		rom, _ := fakeROM(t, c.code)
		m, _, _ := game(c.g)
		m[c.mail] = bytes.Repeat([]byte{0x11}, 16*0x24)
		_, at := party(c.g)
		m.read(at, partyLen)[0x55] = 3 // the Treecko holds mail 3
		ws, _, err := Tidy(rom, m.read, []Key{{0x12345678, 0xCAFEBABE}})
		if err != nil {
			t.Fatalf("%s mail: %v", c.g, err)
		}
		apply(m, ws)
		slot := m.read(c.mail+3*0x24, 0x24)
		if slot[0] != 0xFF || slot[25] != 0xFF || slot[26] != 0 || slot[30] != 1 || slot[32] != 0 || m.read(c.mail+2*0x24, 1)[0] != 0x11 {
			t.Fatalf("%s mail slot after: % x", c.g, slot)
		}
	}
	rom, _ := fakeROM(t, "BPEE0")
	if _, _, err := Tidy(rom, memory{}.read, nil); !errors.Is(err, ErrNoGame) {
		t.Fatalf("no pointers: %v", err)
	}
}

func TestNickname(t *testing.T) {
	for _, g := range []Game{Ruby, Emerald} {
		m, _, _ := game(g)
		nick, ok := EncodeName("Sir Pip")
		if !ok {
			t.Fatal("Sir Pip not encoded")
		}
		for _, k := range []Key{{0x12345678, 0xCAFEBABE}, {0x55, 0x99}} { // the party's Treecko, the box's Mewtwo
			ws, err := Nickname(g, m.read, k, nick)
			if err != nil {
				t.Fatalf("%s %v: %v", g, k, err)
			}
			apply(m, ws)
		}
		s, _ := Read(g, m.read)
		if s.Party[0].Nick != "Sir Pip" || s.Boxes[2].Nick != "Sir Pip" || s.Party[0].Species != 277 {
			t.Fatalf("%s nicknames %q %q (checksum kept: %d)", g, s.Party[0].Nick, s.Boxes[2].Nick, s.Party[0].Species)
		}
		if _, err := Nickname(g, m.read, Key{1, 2}, nick); !errors.Is(err, ErrNoMon) {
			t.Fatalf("%s unknown: %v", g, err)
		}
	}
}

func TestEncodeName(t *testing.T) {
	b, ok := EncodeName("Mr. Pip-2")
	want := []byte{0xC7, 0xE6, 0xAD, 0x00, 0xCA, 0xDD, 0xE4, 0xAE, 0xA3, 0xFF}
	if !ok || !bytes.Equal(b, want) {
		t.Fatalf("Mr. Pip-2 = % x %v", b, ok)
	}
	if name(b) != "Mr. Pip-2" {
		t.Fatalf("decoded %q", name(b))
	}
	for _, bad := range []string{"", "   ", "ElevenChars", "Pip😀"} {
		if _, ok := EncodeName(bad); ok {
			t.Errorf("%q encoded", bad)
		}
	}
}

func TestFamily(t *testing.T) {
	for dex, want := range map[uint16]uint16{26: 172, 184: 298, 268: 265, 266: 265, 202: 360, 384: 384, 6: 4, 0: 0, 400: 0} {
		if got := Family(dex); got != want {
			t.Errorf("Family(%d) = %d, want %d", dex, got, want)
		}
	}
}

// TestAreasROMs reads the map sections from every ROM in $PPPP_TEST_ROMS: Petalburg City and Route
// 104 (group 0), Petalburg Woods (the dungeons' group 24, map 11 in both families).
func TestAreasROMs(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	ran := 0
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := Identify(rom); !ok {
			continue
		}
		ran++
		a, ok := ReadAreas(rom)
		if !ok {
			t.Fatalf("%s: no areas", filepath.Base(path))
		}
		for m, want := range map[[2]int8]string{{0, 0}: "Petalburg City", {0, 19}: "Route 104", {24, 11}: "Petalburg Woods"} {
			id, ok := a.Of(m[0], m[1])
			if got := a.Name(id); !ok || got != want {
				t.Errorf("%s map %v: area %d %q, want %q", filepath.Base(path), m, id, got, want)
			}
		}
		if _, ok := a.Of(99, 0); ok {
			t.Error("group 99 has an area")
		}
		// The areas with wild Pokémon, and where the region map puts them (gRegionMapEntries: the
		// cells of the frontend's hoenn.ts grid).
		wild := map[string]Section{}
		for _, s := range a.Wild() {
			wild[s.Name] = s
		}
		if s := wild["Route 104"]; s.X != 0 || s.Y != 7 || s.W != 1 || s.H != 3 {
			t.Errorf("%s Route 104: %+v", filepath.Base(path), s)
		}
		if _, ok := wild["Petalburg Woods"]; !ok || len(wild) < 50 {
			t.Errorf("%s: %d wild areas, Petalburg Woods %v", filepath.Base(path), len(wild), ok)
		}
		if _, ok := wild["Littleroot Town"]; ok {
			t.Errorf("%s: Littleroot Town has wild Pokémon", filepath.Base(path))
		}
	}
	if ran == 0 {
		t.Skip("PPPP_TEST_ROMS has no Ruby, Sapphire or Emerald")
	}
}
