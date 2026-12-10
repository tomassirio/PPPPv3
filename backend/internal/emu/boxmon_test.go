package emu

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// TestBoxMon starts a new game in each ROM of $PPPP_TEST_ROMS (as TestPCItems: no .sav needed),
// puts a Mew at level 5 into the PC through gen3.BoxMon, lets the game run, and reads box 1 slot 1
// back the game's way (pret include/pokemon.h, src/pokemon.c; R/S gPokemonStorage 0x020300A0,
// Emerald's through gPokemonStoragePtr 0x03005D94, the boxes after the u8 currentBox at +4;
// SaveBlock2 R/S 0x02024EA4, Emerald's through gSaveBlock2Ptr 0x03005D90): decrypted with
// personality ^ otId, the substructures in GetSubstruct's order, the checksum the u16 sum of the 48
// plain bytes. A new game's boxes are empty, so the Mew is the first slot.
func TestBoxMon(t *testing.T) {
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
				case f%270 > 200 && f%270 < 204: // the name screen: Start goes to OK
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
			ws, err := gen3.BoxMon(rom, read, 151, 5)
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range ws {
				k.Poke(w.Addr, w.Data)
			}
			for range 120 { // the game runs on, and writes nothing over it
				k.RunFrame()
			}

			storage, save2 := uint32(0x020300A0), uint32(0x02024EA4)
			if g == gen3.Emerald {
				storage, save2 = le.Uint32(k.Peek(0x03005D94, 4)), le.Uint32(k.Peek(0x03005D90, 4))
			}
			b := k.Peek(storage+4, 80) // box 1, slot 1
			pid, otid := le.Uint32(b), le.Uint32(b[4:])
			data := make([]byte, 48)
			var sum uint16
			for i := 0; i < 48; i += 4 {
				le.PutUint32(data[i:], le.Uint32(b[0x20+i:])^pid^otid)
			}
			for i := 0; i < 48; i += 2 {
				sum += le.Uint16(data[i:])
			}
			if sum != le.Uint16(b[0x1C:]) {
				t.Fatalf("checksum %04x, the game computes %04x: a Bad Egg", le.Uint16(b[0x1C:]), sum)
			}
			order := []string{"GAEM", "GAME", "GEAM", "GEMA", "GMAE", "GMEA", "AGEM", "AGME", "AEGM", "AEMG", "AMGE", "AMEG",
				"EGAM", "EGMA", "EAGM", "EAMG", "EMGA", "EMAG", "MGAE", "MGEA", "MAGE", "MAEG", "MEGA", "MEAG"}[pid%24]
			part := map[byte][]byte{}
			for i := range 4 {
				part[order[i]] = data[12*i : 12*i+12]
			}
			growth, attacks, misc := part['G'], part['A'], part['M']
			if sp := le.Uint16(growth); sp != 151 {
				t.Fatalf("species %d, want Mew (151)", sp)
			}
			// Mew grows Medium Slow: level 5 is 135 points, level 6 is 179 (pret gExperienceTables).
			if exp := le.Uint32(growth[4:]); exp != 135 {
				t.Fatalf("experience %d, want 135 (level 5)", exp)
			}
			if move, pp := le.Uint16(attacks), attacks[8]; move != 1 || pp != 35 {
				t.Fatalf("first move %d (%d PP), want Pound (1, 35 PP)", move, pp)
			}
			s2 := k.Peek(save2, 0x0E)
			if otid != le.Uint32(s2[0x0A:]) || string(b[0x14:0x1B]) != string(s2[:7]) {
				t.Fatalf("OT %08x % x, the player is %08x % x", otid, b[0x14:0x1B], le.Uint32(s2[0x0A:]), s2[:7])
			}
			met := le.Uint16(misc[2:])
			if b[0x13]&2 == 0 || met&0x7F != 5 || misc[1] != 0xFF || le.Uint32(misc[8:])>>31 != 1 {
				t.Fatalf("hasSpecies %x, met level %d at %x, fateful %d", b[0x13]&2, met&0x7F, misc[1], le.Uint32(misc[8:])>>31)
			}
			// The summary's OT check (DoesMonOTMatchOwner) weighs the gender in Emerald only: there it
			// differs, for "obtained in a fateful encounter"; R/S keep the player's.
			if same := byte(met>>15) == s2[8]&1; same == (g == gen3.Emerald) {
				t.Fatalf("OT gender %d, the player's %d", met>>15, s2[8]&1)
			}
			s, ok := gen3.Read(g, read)
			if !ok || s.Held[150/8]&(1<<(150%8)) == 0 {
				t.Fatalf("gen3.Read does not see a Mew held (ok %v)", ok)
			}
			// The Pokédex knows it: owned and seen in SaveBlock2, and SaveBlock1's two copies of seen
			// (R/S dexSeen2 0x938, dexSeen3 0x3A8C; Emerald seen1 0x988, seen2 0x3B24).
			save1, seen1, seen2 := uint32(0x02025734), uint32(0x938), uint32(0x3A8C)
			if g == gen3.Emerald {
				save1, seen1, seen2 = le.Uint32(k.Peek(0x03005D8C, 4)), 0x988, 0x3B24
			}
			if s.Owned[18]&(1<<6) == 0 || s.Seen[18]&(1<<6) == 0 || k.Peek(save1+seen1+18, 1)[0]&(1<<6) == 0 || k.Peek(save1+seen2+18, 1)[0]&(1<<6) == 0 {
				t.Fatalf("Mew not in the Pokédex: owned %08b seen %08b seen1 %08b seen2 %08b",
					s.Owned[18], s.Seen[18], k.Peek(save1+seen1+18, 1)[0], k.Peek(save1+seen2+18, 1)[0])
			}
		})
	}
	if ran == 0 {
		t.Skip("no Ruby, Sapphire or Emerald in $PPPP_TEST_ROMS")
	}
}
