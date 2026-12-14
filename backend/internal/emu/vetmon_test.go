package emu

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// TestVetMon starts a new game in each ROM of $PPPP_TEST_ROMS (as TestBoxMon), withdraws a veteran's
// Pokémon into the PC (gen3.VetMon) and writes an old Pokédex (gen3.DexImport), lets the game run,
// and reads both back: the Pokémon decrypts with a checksum the game accepts, as converted, with the
// PPPPv1 Ribbon; the Pokédex holds the old species and the National Pokédex is on as the game checks it.
func TestVetMon(t *testing.T) {
	le := binary.LittleEndian
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	ran := 0
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		code := string(rom[0xAC:0xB0])
		g, cb2 := gameOf[code], overworldCB2[fmt.Sprintf("%s%d", code, rom[0xBC])]
		if g == "" || cb2 == 0 {
			continue
		}
		ran++
		t.Run(filepath.Base(path), func(t *testing.T) {
			k, err := New(rom, filepath.Join(t.TempDir(), "game.sav"))
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()
			for f := 0; le.Uint32(k.Peek(mainAt[g]+4, 4))&^1 != cb2; f++ {
				if f == 30000 {
					t.Fatal("no overworld after 30000 frames")
				}
				switch {
				case f%90 < 3:
					k.SetKeys(KeyA)
				case f%270 > 200 && f%270 < 204:
					k.SetKeys(KeyStart)
				default:
					k.SetKeys(0)
				}
				k.RunFrame()
			}
			k.SetKeys(0)
			for range 300 {
				k.RunFrame()
			}
			read := func(addr, n uint32) []byte { return k.Peek(addr, n) }
			pika := gen3.Foreign{Dex: 25, Name: "SPARKY", Level: 30, Exp: 20000, PID: 0x1234ABCD, OTID: 12345, OTName: "AAAA",
				IVs: [6]uint8{31, 30, 21, 11, 15, 15}, EVs: [6]uint8{100, 50, 0, 0, 0, 0}, Moves: [4]uint16{84, 98, 86, 0}, PPUps: [4]uint8{1},
				Item: 13, Friendship: 70, Origin: gen3.OriginKanto, Ribbon: gen3.RibbonV1}
			ws, err := gen3.VetMon(rom, read, pika)
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range ws {
				k.Poke(w.Addr, w.Data)
			}
			caught := make([]byte, 32)
			caught[(152-1)/8] |= 1 << ((152 - 1) % 8) // Chikorita
			dws, err := gen3.DexImport(rom, read, caught, caught)
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range dws { // after: it rewrites the whole Pokédex arrays
				k.Poke(w.Addr, w.Data)
			}
			for range 120 {
				k.RunFrame()
			}
			s, ok := gen3.Read(g, read)
			if !ok || len(s.Boxes) != 1 {
				t.Fatalf("boxes %+v (ok %v)", s.Boxes, ok)
			}
			m := s.Boxes[0]
			if m.Dex != 25 || m.Egg || m.OTID != 12345 || m.Nick != "SPARKY" || m.Met != 0xFF || m.MetLevel != 30 || m.HeldItem != 13 || m.Moves != [4]uint16{84, 98, 86, 0} {
				t.Fatalf("read back %+v", m)
			}
			storage := uint32(0x020300A0)
			if g == gen3.Emerald {
				storage = le.Uint32(k.Peek(0x03005D94, 4))
			}
			b := k.Peek(storage+4+13*30*80, 80) // box 14 slot 1: veterans fill the PC from the end
			pid, otid := le.Uint32(b), le.Uint32(b[4:])
			data := make([]byte, 48)
			var sum uint16
			for i := 0; i < 48; i += 4 {
				le.PutUint32(data[i:], le.Uint32(b[0x20+i:])^pid^otid)
			}
			for i := 0; i < 48; i += 2 {
				sum += le.Uint16(data[i:])
			}
			if sum != le.Uint16(b[0x1C:]) || b[0x13]&1 != 0 {
				t.Fatalf("checksum %04x vs %04x, bad egg %d", le.Uint16(b[0x1C:]), sum, b[0x13]&1)
			}
			misc := data[12*misc3(pid%24):]
			if le.Uint32(misc[8:])&gen3.RibbonV1 == 0 {
				t.Fatalf("ribbons %08x: no PPPPv1 Ribbon", le.Uint32(misc[8:]))
			}
			if !s.NationalDex || s.Owned[(152-1)/8]>>((152-1)%8)&1 == 0 || s.Owned[(25-1)/8]>>((25-1)%8)&1 == 0 {
				t.Fatalf("national %v, Chikorita/Pikachu not owned", s.NationalDex)
			}
		})
	}
	if ran == 0 {
		t.Skip("no Ruby, Sapphire or Emerald in $PPPP_TEST_ROMS")
	}
}

// misc3 is where the misc substructure sits for a personality % 24 (GetSubstruct).
func misc3(o uint32) int {
	return [24]int{3, 2, 3, 2, 1, 1, 3, 2, 3, 2, 1, 1, 3, 2, 3, 2, 1, 1, 0, 0, 0, 0, 0, 0}[o]
}
