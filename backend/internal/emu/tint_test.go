package emu

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Test-only facts (pret's .sym files, include/fieldmap.h): gPlttBufferUnfaded and gPlttBufferFaded,
// and how many BG palettes a map's tilesets fill. gen3 has its own copy; this one checks it from
// the outside, against the GBA's palette RAM.
var (
	unfadedAt = map[gen3.Game]uint32{gen3.Ruby: 0x0202EAC8, gen3.Sapphire: 0x0202EAC8, gen3.Emerald: 0x02037714}
	fadedAt   = map[gen3.Game]uint32{gen3.Ruby: 0x0202EEC8, gen3.Sapphire: 0x0202EEC8, gen3.Emerald: 0x02037B14}
	mapPals   = map[gen3.Game]uint32{gen3.Ruby: 12, gen3.Sapphire: 12, gen3.Emerald: 13}
)

const plttRAM = 0x05000000 // the GBA's palette RAM: TransferPlttBuffer copies gPlttBufferFaded here every VBlank

// TestPaletteBuffers boots every ROM in $PPPP_TEST_ROMS (no save needed) into its intro and checks
// the palette buffers' addresses: the palette RAM shows gPlttBufferFaded, and with no fade running
// it equals gPlttBufferUnfaded.
func TestPaletteBuffers(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	if len(paths) == 0 {
		t.Skip("no ROMs in PPPP_TEST_ROMS")
	}
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		g := gameOf[string(rom[0xAC:0xB0])]
		if g == "" {
			continue
		}
		t.Run(filepath.Base(path), func(t *testing.T) {
			k, err := New(rom, filepath.Join(t.TempDir(), "game.sav"))
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()
			for f := range 3000 {
				k.RunFrame()
				pltt, faded, unfaded := k.Peek(plttRAM, 0x400), k.Peek(fadedAt[g], 0x400), k.Peek(unfadedAt[g], 0x400)
				if f > 60 && bytes.Equal(pltt, faded) && bytes.Equal(faded, unfaded) && bytes.Count(pltt, []byte{0}) < 0x300 {
					return // a colourful, still screen: both buffers found
				}
			}
			t.Fatal("palette RAM never matched gPlttBufferFaded and gPlttBufferUnfaded in 3000 frames")
		})
	}
}

// TestTurfTint tints a game saved on a town or route (needs "<rom>.sav" next to a ROM in
// $PPPP_TEST_ROMS, as TestTurfWeather): Magma's look blends the map's BG tileset palettes toward
// red in both buffers and on screen, Aqua's toward blue, then no look puts the map's own back; the
// sprite palettes and the text window palettes never change. With $PPPP_TINT_SHOTS set, each look's
// screen is written there as a PNG.
func TestTurfTint(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	ran := 0
	for _, path := range paths {
		sav, err := os.ReadFile(strings.TrimSuffix(path, ".gba") + ".sav")
		if err != nil {
			continue
		}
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
			if em, ok := saveIsEmerald(sav); !ok || em != (g == gen3.Emerald) {
				t.Skipf("not a %s save", g)
			}
			save := filepath.Join(t.TempDir(), "game.sav")
			if err := os.WriteFile(save, sav, 0o644); err != nil {
				t.Fatal(err)
			}
			k, err := New(rom, save)
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()
			for f := 0; binary.LittleEndian.Uint32(k.Peek(mainAt[g]+4, 4))&^1 != cb2; f++ {
				if f == 5000 {
					t.Fatal("no overworld after 5000 frames")
				}
				if f%30 < 3 {
					k.SetKeys(KeyA)
				} else {
					k.SetKeys(0)
				}
				k.RunFrame()
			}
			k.SetKeys(0)
			for range 300 {
				k.RunFrame()
			}
			r, _ := gen3.Identify(rom)
			s, ok := gen3.Read(g, k.Peek)
			zone, _ := gen3.ZoneOf(g, s.MapGroup, s.MapNum)
			if !ok || s.MapGroup != 0 || s.MapNum >= 50 || zone == "" {
				t.Skipf("saved on map %d.%d (%q): needs a town or route", s.MapGroup, s.MapNum, zone)
			}
			n := mapPals[g] * 32
			bg := func(addr uint32) []byte { return k.Peek(addr, n) }
			rest := func() []byte { // BG 13–15 (12–15 on R/S) and every OBJ palette, in all three places
				var b []byte
				for _, a := range []uint32{unfadedAt[g], fadedAt[g], plttRAM} {
					b = append(b, k.Peek(a+n, 0x400-n)...)
				}
				return b
			}
			own, others := bg(unfadedAt[g]), rest()
			var tint gen3.Tinter
			play := func(looks map[string]string, frames int) {
				for range frames {
					k.RunFrame()
					for _, x := range tint.Step(r, k.Peek, looks) {
						k.Poke(x.Addr, x.Data)
					}
				}
				if dir := os.Getenv("PPPP_TINT_SHOTS"); dir != "" {
					look := looks[zone]
					if look == "" {
						look = "none"
					}
					if _, held := looks[zone]; held && looks[zone] == "" {
						look = "contested"
					}
					png, err := Still(k.Pixels())
					if err == nil {
						_ = os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s-%s-%s.png", g, zone, look)), png, 0o644)
					}
				}
			}
			// toward says every colour but each palette's first moved toward ch (0 red, 2 blue) or stayed.
			toward := func(got []byte, ch int) {
				t.Helper()
				moved := 0
				for i := 0; i < len(got); i += 2 {
					if i%32 == 0 {
						if got[i] != own[i] || got[i+1] != own[i+1] {
							t.Fatalf("palette %d's colour 0 changed", i/32)
						}
						continue
					}
					a, b := binary.LittleEndian.Uint16(own[i:]), binary.LittleEndian.Uint16(got[i:])
					if (b>>(5*ch))&31 < (a>>(5*ch))&31 {
						t.Fatalf("colour %d: %04x → %04x, away from channel %d", i/2, a, b, ch)
					}
					if a != b {
						moved++
					}
				}
				if moved < len(got)/8 {
					t.Fatalf("only %d colours moved", moved)
				}
			}
			play(map[string]string{zone: ""}, 30) // contested: the map's own
			if !bytes.Equal(bg(unfadedAt[g]), own) {
				t.Fatal("a contested zone changed the palettes")
			}
			for _, c := range []struct {
				look string
				ch   int
			}{{"magma", 0}, {"aqua", 2}} {
				play(map[string]string{zone: c.look}, 60)
				u := bg(unfadedAt[g])
				toward(u, c.ch)
				if !bytes.Equal(bg(fadedAt[g]), u) || !bytes.Equal(bg(plttRAM), u) {
					t.Fatalf("%s: Faded or the screen differs from the tinted Unfaded", c.look)
				}
				if !bytes.Equal(rest(), others) {
					t.Fatalf("%s: a sprite or text window palette changed", c.look)
				}
			}
			// The game loads the map's palettes again (a warp, a battle's end): tinted again.
			k.Poke(unfadedAt[g], own)
			k.Poke(fadedAt[g], own)
			play(map[string]string{zone: "magma"}, 5)
			toward(bg(unfadedAt[g]), 0)
			// The zone's look ends: the map's own colours back.
			play(map[string]string{}, 30)
			if !bytes.Equal(bg(unfadedAt[g]), own) || !bytes.Equal(bg(plttRAM), own) {
				t.Fatal("the map's own palettes did not come back")
			}
			if !bytes.Equal(rest(), others) {
				t.Fatal("a sprite or text window palette changed")
			}
		})
	}
	if ran == 0 {
		t.Skip("no saved game next to a ROM")
	}
}
