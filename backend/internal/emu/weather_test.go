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

// Test-only facts (pret's .sym files): CB2_Overworld per game code and revision, gMain (callback2
// at +4) and gWeather (currWeather at +0x6D0, nextWeather after it). gen3 has its own copy of
// gWeather; this one checks it from the outside.
var (
	overworldCB2 = map[string]uint32{
		"AXVE0": 0x080543A4, "AXVE1": 0x080543C4, "AXVE2": 0x080543C4, // Ruby
		"AXPE0": 0x080543A8, "AXPE1": 0x080543C8, "AXPE2": 0x080543C8, // Sapphire
		"BPEE0": 0x08085E5C, // Emerald
	}
	gameOf    = map[string]gen3.Game{"AXVE": gen3.Ruby, "AXPE": gen3.Sapphire, "BPEE": gen3.Emerald}
	mainAt    = map[gen3.Game]uint32{gen3.Ruby: 0x03001770, gen3.Sapphire: 0x03001770, gen3.Emerald: 0x030022C0}
	weatherAt = map[gen3.Game]uint32{gen3.Ruby: 0x0202F7E8, gen3.Sapphire: 0x0202F7E8, gen3.Emerald: 0x02038454}
)

// saveIsEmerald reads the game code of the newest valid save section (offset 0xAC of section 0).
func saveIsEmerald(sav []byte) (emerald, ok bool) {
	var newest uint32
	for off := 0; off+0x1000 <= min(len(sav), 28*0x1000); off += 0x1000 {
		sec := sav[off : off+0x1000]
		if binary.LittleEndian.Uint32(sec[0xFF8:]) != 0x08012025 || binary.LittleEndian.Uint16(sec[0xFF4:]) != 0 {
			continue
		}
		if i := binary.LittleEndian.Uint32(sec[0xFFC:]); !ok || i > newest {
			newest, ok, emerald = i, true, binary.LittleEndian.Uint32(sec[0xAC:]) > 1
		}
	}
	return
}

// TestTurfWeather writes turf weather into a game saved on a town or route and checks that the
// game's own weather task takes it: drawing state and saved weather become rain, then drought, then
// sunny again. Needs "<rom>.sav" next to a ROM in $PPPP_TEST_ROMS; ROMs without one are skipped.
func TestTurfWeather(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	ran := 0
	var missing []string
	for _, path := range paths {
		sav, err := os.ReadFile(strings.TrimSuffix(path, ".gba") + ".sav")
		if err != nil {
			missing = append(missing, strings.TrimSuffix(path, ".gba")+".sav")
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
				t.Skipf("%s.sav is not a %s save", strings.TrimSuffix(filepath.Base(path), ".gba"), g)
			}
			save := filepath.Join(t.TempDir(), "game.sav") // a copy: the original is never written
			if err := os.WriteFile(save, sav, 0o644); err != nil {
				t.Fatal(err)
			}
			k, err := New(rom, save)
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()
			frames := func(n int) {
				for range n {
					k.RunFrame()
				}
			}
			// A through the intro, the title screen and CONTINUE, until the overworld runs.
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
			frames(300) // the map fades in and its weather starts

			read := func(addr, n uint32) []byte { return k.Peek(addr, n) }
			s, ok := gen3.Read(g, read)
			zone, _ := gen3.ZoneOf(g, s.MapGroup, s.MapNum)
			if _, outdoor := gen3.TurfWeather(g, s.MapGroup, s.MapNum, nil); !ok || !outdoor || s.Weather != gen3.WeatherSunny {
				t.Skipf("saved on map %d.%d (%q), weather %d: needs a town or route without story weather", s.MapGroup, s.MapNum, zone, s.Weather)
			}
			for _, look := range []string{"aqua", "magma", ""} {
				w, _ := gen3.TurfWeather(g, s.MapGroup, s.MapNum, map[string]string{zone: look})
				writes, ok := gen3.SetWeather(g, read, w)
				if !ok {
					t.Fatalf("%q: the game is changing weather on its own", look)
				}
				for _, x := range writes {
					k.Poke(x.Addr, x.Data)
				}
				frames(600) // rain's drops take a while to leave
				d := k.Peek(weatherAt[g]+0x6D0, 2)
				now, _ := gen3.Read(g, read)
				if d[0] != w || d[1] != w || now.Weather != w {
					t.Fatalf("%q: currWeather %d, nextWeather %d, saved %d; want %d", look, d[0], d[1], now.Weather, w)
				}
			}
		})
	}
	if ran == 0 {
		t.Skipf("no saved game next to a ROM; missing: %s", strings.Join(missing, ", "))
	}
}
