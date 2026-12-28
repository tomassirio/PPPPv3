package emu

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Test-only addresses (pret's .sym files): CB2_StartWallClock, which opens the clock, and the task
// that takes input after its fade.
var clockTest = map[string]struct{ start, input uint32 }{
	"AXVE0": {0x0810A8F4, 0x0810AB84}, "AXPE0": {0x0810A8F4, 0x0810AB84},
	"AXVE1": {0x0810A914, 0x0810ABA4}, "AXPE1": {0x0810A914, 0x0810ABA4},
	"AXVE2": {0x0810A914, 0x0810ABA4}, "AXPE2": {0x0810A914, 0x0810ABA4},
	"BPEE0": {0x081349F4, 0x08134CE8},
}

// TestWallClock opens the bedroom's clock on each ROM in $PPPP_TEST_ROMS: it shows the time given,
// not 10:00, the D-pad still moves it, and what is confirmed is what the game keeps. Without a time
// it opens at the game's own 10:00. With $PPPP_TEST_SHOTS each screen is saved there as a PNG.
func TestWallClock(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	ran := 0
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		r, ok := gen3.Identify(rom)
		code := fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])
		ct, known := clockTest[code]
		if !ok || !known {
			continue
		}
		ran++
		for _, c := range []struct {
			h, m int // -1: no time known
			pm   uint16
		}{{0, 7, 0}, {9, 59, 0}, {12, 0, 1}, {21, 34, 1}, {-1, 0, 0}} {
			t.Run(fmt.Sprintf("%s/%02d%02d", code, c.h, c.m), func(t *testing.T) {
				k, err := New(rom, filepath.Join(t.TempDir(), "game.sav"))
				if err != nil {
					t.Fatal(err)
				}
				defer k.Close()
				le := binary.LittleEndian
				var now time.Time
				h, m := c.h, c.m
				if h < 0 {
					h = 10
				} else {
					now = time.Date(2026, 12, 28, h, m, 0, 0, time.UTC)
				}
				frame := func() {
					k.RunFrame()
					for _, w := range gen3.WallClock(r, k.Peek, now) {
						k.Poke(w.Addr, w.Data)
					}
				}
				for range 1200 { // past the boot: the heap, the save blocks and the RTC are up
					frame()
				}
				k.Poke(mainAt[r.Game]+4, le.AppendUint32(nil, ct.start|1))
				k.Poke(mainAt[r.Game]+8, le.AppendUint32(nil, 0x08000001|ct.start)) // where it returns to
				task := func() []byte {                                             // the clock's data[] once it takes input
					for i := range uint32(16) {
						if tk := k.Peek(tasksAt[r.Game]+i*40, 40); le.Uint32(tk) == ct.input|1 && tk[4] == 1 {
							return tk[8:]
						}
					}
					return nil
				}
				for f := 0; task() == nil; f++ {
					if f == 600 {
						t.Fatal("the clock never took input")
					}
					frame()
				}
				for range 60 { // AM/PM slides to its place
					frame()
				}
				want := func(h, m int, pm uint16) {
					t.Helper()
					d := task()
					if d == nil {
						t.Fatal("no clock")
					}
					got := [5]uint16{le.Uint16(d), le.Uint16(d[2:]), le.Uint16(d[4:]), le.Uint16(d[6:]), le.Uint16(d[10:])}
					if w := [5]uint16{uint16(m * 6), uint16(h%12*30 + m/10*5), uint16(h), uint16(m), pm}; got != w {
						t.Fatalf("clock (minute hand, hour hand, hours, minutes, pm) = %v, want %v", got, w)
					}
				}
				want(h, m, c.pm)
				if dir := os.Getenv("PPPP_TEST_SHOTS"); dir != "" {
					png, err := Still(k.Pixels())
					if err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s-clock-%02d%02d.png", code, h, m)), png, 0o644); err != nil {
						t.Fatal(err)
					}
				}
				k.SetKeys(1 << 4) // right: a few minutes on, and it stays there
				for range 8 {
					frame()
				}
				k.SetKeys(0)
				for range 30 {
					frame()
				}
				d := task()
				if d == nil {
					t.Fatal("no clock after the D-pad")
				}
				h2, m2 := int(le.Uint16(d[4:])), int(le.Uint16(d[6:]))
				if moved := (h2*60 + m2 - h*60 - m + 1440) % 1440; moved < 1 || moved > 8 {
					t.Fatalf("right moved it %d minutes, to %02d:%02d", moved, h2, m2)
				}
				press := func() {
					k.SetKeys(KeyA)
					for range 4 {
						frame()
					}
					k.SetKeys(0)
					for range 20 {
						frame()
					}
				}
				press() // "Is this the correct time?"
				k.SetKeys(1 << 6)
				for range 4 {
					frame()
				}
				k.SetKeys(0)
				for range 10 {
					frame()
				}
				press() // YES
				save2 := uint32(0x02024EA4)
				if r.Game == gen3.Emerald {
					save2 = le.Uint32(k.Peek(0x03005D90, 4))
				}
				off := k.Peek(save2+0x98, 5) // localTimeOffset: days s16, hours, minutes, seconds s8
				host := time.Now()           // the cartridge's clock
				kept := ((host.Hour()-int(int8(off[2])))*60 + host.Minute() - int(int8(off[3])) + 2*1440) % 1440
				if d := (kept - h2*60 - m2 + 1440) % 1440; d > 1 && d < 1439 {
					t.Fatalf("the game keeps %02d:%02d, confirmed %02d:%02d", kept/60, kept%60, h2, m2)
				}
			})
		}
	}
	if ran == 0 {
		t.Skip("no known ROM in $PPPP_TEST_ROMS")
	}
}
