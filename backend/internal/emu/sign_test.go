package emu

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Test-only facts (pret's .sym files): gTasks and the popup's task function by revision, so the
// test sees the popup from the outside.
var (
	tasksAt   = map[gen3.Game]uint32{gen3.Ruby: 0x03004B20, gen3.Sapphire: 0x03004B20, gen3.Emerald: 0x03005E00}
	popupFunc = map[string]uint32{"AXVE0": 0x080A2FF4, "AXPE0": 0x080A2FF4, "AXVE1": 0x080A3014, "AXPE1": 0x080A3014, "AXVE2": 0x080A3014, "AXPE2": 0x080A3014, "BPEE0": 0x080D487C}
)

// TestZoneSign colours the map name popup of a game saved on a town or route (needs "<rom>.sav"
// next to a ROM in $PPPP_TEST_ROMS, as TestTurfTint; continuing a game shows the popup): Magma's
// look draws the name and, on Emerald, a second line in red, Aqua's in blue, on screen; a
// contested zone leaves the sign as the game draws it; once the popup is gone the colour taken
// goes back. With $PPPP_SIGN_SHOTS set, each look's screen is written there as a PNG.
func TestZoneSign(t *testing.T) {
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
		code := fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])
		g, cb2 := gameOf[code[:4]], overworldCB2[code]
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
			le := binary.LittleEndian
			popup := func() int16 { // the popup task's state, -1 with none
				for i := range uint32(16) {
					tk := k.Peek(tasksAt[g]+i*40, 40)
					if le.Uint32(tk)&^1 == popupFunc[code] && tk[4] == 1 {
						return int16(le.Uint16(tk[8:]))
					}
				}
				return -1
			}
			for f := 0; le.Uint32(k.Peek(mainAt[g]+4, 4))&^1 != cb2; f++ {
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
			for f := 0; popup() != 1; f++ { // fully on screen
				if f == 600 {
					t.Skip("no map name popup after continuing")
				}
				k.RunFrame()
			}
			r, _ := gen3.Identify(rom)
			s, ok := gen3.Read(g, k.Peek)
			zone, _ := gen3.ZoneOf(g, s.MapGroup, s.MapNum)
			if !ok || s.MapGroup != 0 || s.MapNum >= 50 || zone == "" {
				t.Skipf("saved on map %d.%d (%q): needs a town or route", s.MapGroup, s.MapNum, zone)
			}
			start, windows := k.State(), k.Peek(unfadedAt[g]+13*32, 3*32) // BG 13–15: the windows' palettes
			// sided counts the pixels of the sign's area (the top 96×40) drawn in a look's colour.
			sided := func(c [3]int) int {
				n := 0
				px := k.Pixels()
				for y := range 40 {
					for x := range 96 {
						p := px[y*Width+x]
						if int(p&0xFF)>>3 == c[0] && int(p>>8&0xFF)>>3 == c[1] && int(p>>16&0xFF)>>3 == c[2] {
							n++
						}
					}
				}
				return n
			}
			red, blue := [3]int{31, 7, 4}, [3]int{6, 16, 31}
			show := func(looks map[string]string, name string) (*gen3.Signer, map[string]int) {
				t.Helper()
				if err := k.LoadState(start); err != nil {
					t.Fatal(err)
				}
				var sign gen3.Signer
				var tint gen3.Tinter
				for range 10 {
					k.RunFrame()
					for _, x := range append(tint.Step(r, k.Peek, looks), sign.Step(r, k.Peek, looks)...) {
						k.Poke(x.Addr, x.Data)
					}
				}
				if dir := os.Getenv("PPPP_SIGN_SHOTS"); dir != "" {
					if png, err := Still(k.Pixels()); err == nil {
						_ = os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s-%s-%s.png", g, zone, name)), png, 0o644)
					}
				}
				return &sign, map[string]int{"red": sided(red), "blue": sided(blue)}
			}
			if _, n := show(map[string]string{zone: ""}, "contested"); n["red"]+n["blue"] != 0 {
				t.Fatalf("a contested zone coloured the sign: %v", n)
			}
			least := 40 // the name alone: a few dozen pixels; Emerald's second line adds as many
			if g == gen3.Emerald {
				least = 100
			}
			if _, n := show(map[string]string{zone: "aqua"}, "aqua"); n["blue"] < least || n["red"] != 0 {
				t.Fatalf("aqua: %v pixels", n)
			}
			sign, n := show(map[string]string{zone: "magma"}, "magma")
			if n["red"] < least || n["blue"] != 0 {
				t.Fatalf("magma: %v pixels", n)
			}
			// The popup slides away: the colour taken goes back in the palette.
			looks := map[string]string{zone: "magma"}
			for f := 0; popup() != -1; f++ {
				if f == 600 {
					t.Fatal("the popup never went away")
				}
				k.RunFrame()
				for _, x := range sign.Step(r, k.Peek, looks) {
					k.Poke(x.Addr, x.Data)
				}
			}
			for range 2 {
				k.RunFrame()
				for _, x := range sign.Step(r, k.Peek, looks) {
					k.Poke(x.Addr, x.Data)
				}
			}
			if n := sided(red); n != 0 {
				t.Fatalf("%d red pixels left after the popup", n)
			}
			if got := k.Peek(unfadedAt[g]+13*32, 3*32); string(got) != string(windows) {
				t.Fatalf("the windows' palettes did not come back:\n% x\n% x", got, windows)
			}
		})
	}
	if ran == 0 {
		t.Skip("no saved game next to a ROM")
	}
}
