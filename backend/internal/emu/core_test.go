package emu

import (
	"os"
	"path/filepath"
	"testing"
)

// testROMs are the .gba files in $PPPP_TEST_ROMS (never committed); the test skips without them.
func testROMs(t *testing.T) map[string][]byte {
	dir := os.Getenv("PPPP_TEST_ROMS")
	paths, _ := filepath.Glob(filepath.Join(dir, "*.gba"))
	if dir == "" || len(paths) == 0 {
		t.Skip("PPPP_TEST_ROMS has no .gba files")
	}
	roms := map[string][]byte{}
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		roms[filepath.Base(p)] = b
	}
	return roms
}

func TestBootEveryROM(t *testing.T) {
	for name, rom := range testROMs(t) {
		t.Run(name, func(t *testing.T) {
			save := filepath.Join(t.TempDir(), "game.sav")
			k, err := New(rom, save)
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()
			samples := 0
			buf := make([]int16, 2048)
			for f := range 600 {
				if f >= 300 && f < 305 {
					k.SetKeys(KeyStart)
				} else {
					k.SetKeys(0)
				}
				k.RunFrame()
				samples += len(k.Audio(buf))
			}
			colours := map[uint32]bool{}
			for _, p := range k.Pixels() {
				colours[p&0xffffff] = true
			}
			if len(colours) < 2 {
				t.Fatalf("frame 600 is one colour")
			}
			if want := 600 * SampleRate / 60; samples < want*9/10 {
				t.Fatalf("%d audio samples in 600 frames, want about %d", samples, want)
			}
			st := k.State()
			if len(st) == 0 {
				t.Fatal("no state")
			}
			if err := k.LoadState(st); err != nil {
				t.Fatal(err)
			}
			if err := k.LoadState(st[:100]); err == nil {
				t.Fatal("truncated state loaded")
			}
			if got := k.Peek(0x080000A0, 12); string(got) != string(rom[0xA0:0xAC]) {
				t.Fatalf("peek ROM title = %q, want %q", got, rom[0xA0:0xAC])
			}
			k.Poke(0x0203FF00, []byte{1, 2, 3}) // EWRAM no game uses (pret .sym files)
			if got := k.Peek(0x0203FF00, 3); string(got) != "\x01\x02\x03" {
				t.Fatalf("poke then peek = %v", got)
			}
			orig := k.Peek(0x080000A0, 1)[0]
			k.Poke(0x080000A0, []byte{orig ^ 0xFF})
			if got := k.Peek(0x080000A0, 1)[0]; got != orig^0xFF {
				t.Fatalf("poke ROM then peek = %#x, want %#x", got, orig^0xFF)
			}
			k.Poke(0x080000A0, []byte{orig})
		})
	}
}

func TestNewRefusesEmptyROM(t *testing.T) {
	if _, err := New(nil, ""); err == nil {
		t.Fatal("empty ROM booted")
	}
}
