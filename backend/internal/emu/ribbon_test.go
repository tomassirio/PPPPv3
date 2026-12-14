package emu

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// ribbonFlags are the flags the PokéNav's RIBBONS needs, as `setflag` script commands (pret
// include/constants/flags.h): FLAG_SYS_POKENAV_GET, FLAG_SYS_RIBBON_GET and, Emerald only,
// FLAG_ADDED_MATCH_CALL_TO_POKENAV (its main menu shows RIBBONS only after MATCH CALL).
var ribbonFlags = map[gen3.Game][]uint16{
	gen3.Ruby: {0x802, 0x83B}, gen3.Sapphire: {0x802, 0x83B}, gen3.Emerald: {0x862, 0x89B, 0x130},
}

// ribbonPal is the ribbon icons' first two palettes (pret .sym: Emerald sRibbonIcons1_Pal, R/S
// gUnknown_083E3C60): Earth's, then World's.
var ribbonPal = map[string]uint32{"BPEE0": 0x08623FF8, "AXVE2": 0x083E3C7C, "AXPE2": 0x083E3CD8}

// TestRibbonPatch patches each ROM in $PPPP_TEST_ROMS with PatchRibbons, checks the patched bytes
// read back, plays a new game to the overworld, puts a veteran with both ribbons into the PC
// (gen3.VetMon, as the brain does), and opens POKéNAV → RIBBONS → the Pokémon → each ribbon. The
// list shows both badges (the I in Earth's palette, the II in World's); opening each shows its big
// badge and prints two lines, different for the two (unpatched, the gift row prints nothing). With
// $PPPP_TEST_SHOTS the list and both opened ribbons are saved there as PNGs.
func TestRibbonPatch(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	ran := 0
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		code := string(rom[0xAC:0xB0])
		rev := fmt.Sprintf("%s%d", code, rom[0xBC])
		g, cb2 := gameOf[code], overworldCB2[rev]
		patched := bytes.Clone(rom)
		if g == "" || gen3.PatchRibbons(patched) != nil {
			continue
		}
		ran++
		t.Run(filepath.Base(path), func(t *testing.T) {
			le := binary.LittleEndian
			k, err := New(patched, filepath.Join(t.TempDir(), "game.sav"))
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()
			for i := range rom {
				if rom[i] != patched[i] {
					if got := k.Peek(0x08000000+uint32(i), 1)[0]; got != patched[i] {
						t.Fatalf("0x%08X reads 0x%02X, patched 0x%02X", 0x08000000+i, got, patched[i])
					}
				}
			}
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
			run := func(n int) {
				for range n {
					k.RunFrame()
				}
			}
			press := func(key uint16, wait int) {
				k.SetKeys(key)
				run(4)
				k.SetKeys(0)
				run(wait)
			}
			k.SetKeys(0)
			run(300)
			read := func(addr, n uint32) []byte { return k.Peek(addr, n) }
			idle := func() []gen3.Write {
				for f := 0; ; f++ {
					if ws, ok := gen3.HealWrites(g, read); ok {
						return ws
					}
					if f == 600 {
						shot(t, k, rev+"-ribbon-busy")
						t.Fatal("the overworld is not idle")
					}
					run(10)
				}
			}
			ws := idle()
			var script []byte
			for _, f := range ribbonFlags[g] {
				script = le.AppendUint16(append(script, 0x29), f) // setflag
			}
			ws[0].Data = append(script, 0x6C, 0x02) // release; end
			for _, w := range ws {
				k.Poke(w.Addr, w.Data)
			}
			run(60)
			idle()
			vet, err := gen3.VetMon(patched, read, gen3.Foreign{Dex: 25, Name: "SPARKY", Level: 30, Exp: 27000,
				PID: 0x12345678, OTID: 12345, OTName: "AAAA", Moves: [4]uint16{84}, Friendship: 70,
				Origin: gen3.OriginKanto, Ribbon: gen3.RibbonV1 | gen3.RibbonV2})
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range vet {
				k.Poke(w.Addr, w.Data)
			}
			run(30)

			press(KeyStart, 40) // the start menu: BAG, POKéNAV, ...
			press(KeyDown, 20)
			press(KeyA, 240) // POKéNAV opens on its main menu
			for range 3 {    // MAP, CONDITION, (Emerald MATCH CALL, R/S TRAINER'S EYES), RIBBONS
				press(KeyDown, 20)
			}
			shot(t, k, rev+"-ribbon-menu")
			press(KeyA, 180) // the Pokémon with ribbons
			shot(t, k, rev+"-ribbon-mons")
			// The I and II: colour 11 of Earth's palette, 15 of World's (each black in the other).
			pal := ribbonPal[rev]
			ink := func(c uint16) uint32 {
				five := func(v uint16) uint32 { v &= 31; return uint32(v<<3 | v>>2) }
				return five(c) | five(c>>5)<<8 | five(c>>10)<<16
			}
			one, two := ink(le.Uint16(rom[pal-0x08000000+2*11:])), ink(le.Uint16(rom[pal-0x08000000+32+2*15:]))
			count := func(want uint32) (n int) {
				for _, p := range k.Pixels() {
					if p&0xFFFFFF == want {
						n++
					}
				}
				return
			}
			// The text window (tiles 12-27, rows 13-16 on both games).
			text := func() []uint32 {
				var b []uint32
				for y := 104; y < 136; y++ {
					b = append(b, k.Pixels()[y*Width+96:y*Width+224]...)
				}
				return b
			}
			press(KeyA, 180) // its ribbons
			shot(t, k, rev+"-ribbon-list")
			if n1, n2 := count(one), count(two); n1 != 8 || n2 != 8 { // the small badge's I and II: 8 pixels each
				t.Fatalf("ribbon list: %d pixels of the I, %d of the II; want 8 and 8", n1, n2)
			}
			count0 := text()
			press(KeyA, 90) // the first gift ribbon: Earth
			shot(t, k, rev+"-ribbon-earth")
			if n1, n2 := count(one), count(two); n1 != 14 || n2 != 8 { // the big I's 14 lit pixels (over its small one), World's small II
				t.Fatalf("Earth opened: %d pixels of the I, %d of the II", n1, n2)
			}
			earth := text()
			press(KeyRight, 90) // World
			shot(t, k, rev+"-ribbon-world")
			if n1, n2 := count(one), count(two); n1 != 8 || n2 != 12 { // the big II's 12 (over its small one), Earth's small I
				t.Fatalf("World opened: %d pixels of the I, %d of the II", n1, n2)
			}
			world := text()
			if slices.Equal(earth, world) || slices.Equal(earth, count0) || slices.Equal(world, count0) {
				t.Fatal("the opened ribbons print the same text, or the count's")
			}
		})
	}
	if ran == 0 {
		t.Skip("no ROM with a ribbon patch in $PPPP_TEST_ROMS")
	}
}
