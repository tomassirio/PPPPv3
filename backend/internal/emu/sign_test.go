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

// windowPal says addr is in BG palettes 13–15 of gPlttBufferUnfaded or Faded: the sign writes
// nothing else.
func windowPal(g gen3.Game, addr uint32) bool {
	for _, b := range []uint32{unfadedAt[g], fadedAt[g]} {
		if addr >= b+13*32 && addr < b+16*32 {
			return true
		}
	}
	return false
}

// TestZoneSign stains the map name popup of a game saved on a town or route (needs "<rom>.sav"
// next to a ROM in $PPPP_TEST_ROMS, as TestTurfTint; continuing a game shows the popup): Magma's
// look moves the sign's palette toward red, Aqua's toward blue, on screen, the letters' colours and
// the map's palettes untouched; a contested zone leaves the sign as the game draws it; once the
// popup is gone the game's colours come back. With $PPPP_SIGN_SHOTS set, each look's screen is
// written there as v2-<game>-<zone>-<look>.png.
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
			if cam, ok := gen3.ReadCamera(r, k.Peek); !ok || cam.PopupW == 0 || cam.PopupH == 0 {
				t.Fatalf("camera while popup is on screen: %+v (ok=%v)", cam, ok)
			}
			s, ok := gen3.Read(g, k.Peek)
			zone, _ := gen3.ZoneOf(g, s.MapGroup, s.MapNum)
			if !ok || s.MapGroup != 0 || s.MapNum >= 50 || zone == "" {
				t.Skipf("saved on map %d.%d (%q): needs a town or route", s.MapGroup, s.MapNum, zone)
			}
			start, windows := k.State(), k.Peek(unfadedAt[g]+13*32, 3*32) // BG 13–15: the windows' palettes
			// sign is the screen's sign area (the top 96×40) and BG 13–15 after a few frames of looks.
			show := func(looks map[string]string, name string) (*gen3.Signer, []uint32, []byte) {
				t.Helper()
				if err := k.LoadState(start); err != nil {
					t.Fatal(err)
				}
				var sign gen3.Signer
				var tint gen3.Tinter
				for range 10 {
					k.RunFrame()
					ws := sign.Step(r, k.Peek, looks)
					for _, x := range ws {
						if !windowPal(g, x.Addr) {
							t.Fatalf("%s: a sign write outside the window palettes: %08x", name, x.Addr)
						}
					}
					for _, x := range append(tint.Step(r, k.Peek, looks), ws...) {
						k.Poke(x.Addr, x.Data)
					}
				}
				if dir := os.Getenv("PPPP_SIGN_SHOTS"); dir != "" {
					if png, err := Still(k.Pixels()); err == nil {
						_ = os.WriteFile(filepath.Join(dir, fmt.Sprintf("v2-%s-%s-%s.png", g, zone, name)), png, 0o644)
					}
				}
				area := make([]uint32, 0, 96*40)
				for y := range 40 {
					area = append(area, k.Pixels()[y*Width:y*Width+96]...)
				}
				if pltt := k.Peek(plttRAM+13*32, 3*32); string(pltt) != string(k.Peek(unfadedAt[g]+13*32, 3*32)) {
					t.Fatalf("%s: the screen's window palettes differ from Unfaded", name)
				}
				return &sign, area, k.Peek(unfadedAt[g]+13*32, 3*32)
			}
			_, plain, pals := show(map[string]string{zone: ""}, "contested")
			if string(pals) != string(windows) {
				t.Fatal("a contested zone changed the sign")
			}
			// stained: the letters' colours (2 and 3) and colour 0 of each window palette kept, most
			// others moved toward ch (0 red, 2 blue), and the sign's pixels changed on screen.
			stained := func(name string, area []uint32, pals []byte, ch int) {
				t.Helper()
				moved := 0
				for i := 0; i < len(pals); i += 2 {
					a, b := binary.LittleEndian.Uint16(windows[i:]), binary.LittleEndian.Uint16(pals[i:])
					if c := i % 32 / 2; c == 0 || (g == gen3.Emerald && i/32 == 1 && (c == 2 || c == 3)) {
						if a != b {
							t.Fatalf("%s: palette %d colour %d changed (the letters' or the backdrop)", name, 13+i/32, c)
						}
						continue
					}
					if a != b {
						moved++
						if (b>>(5*ch))&31 < (a>>(5*ch))&31 {
							t.Fatalf("%s: colour %04x → %04x away from channel %d", name, a, b, ch)
						}
					}
				}
				changed := 0
				for i := range area {
					if area[i] != plain[i] {
						changed++
					}
				}
				if moved < 8 || changed < 500 {
					t.Fatalf("%s: %d colours moved, %d sign pixels changed", name, moved, changed)
				}
			}
			_, area, pals := show(map[string]string{zone: "aqua"}, "aqua")
			stained("aqua", area, pals, 2)
			sign, area, pals := show(map[string]string{zone: "magma"}, "magma")
			stained("magma", area, pals, 0)
			// The popup slides away: the game's colours back.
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
			if got := k.Peek(unfadedAt[g]+13*32, 3*32); string(got) != string(windows) {
				t.Fatalf("the windows' palettes did not come back:\n% x\n% x", got, windows)
			}
			if cam, ok := gen3.ReadCamera(r, k.Peek); !ok || cam.PopupW != 0 || cam.PopupH != 0 {
				t.Fatalf("camera after popup went away: %+v (ok=%v)", cam, ok)
			}
		})
	}
	if ran == 0 {
		t.Skip("no saved game next to a ROM")
	}
}
