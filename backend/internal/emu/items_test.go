package emu

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// TestPCItems starts a new game in each ROM of $PPPP_TEST_ROMS (A and Start through the intro, no
// .sav needed) until the overworld runs in the moving truck, then gives through gen3.PCItems and
// reads the PC's item storage back from SaveBlock1 (pret include/global.h: pcItems at 0x498; R/S
// gSaveBlock1 0x02025734, Emerald's through gSaveBlock1Ptr 0x03005D8C) after the game ran on. A new
// game's PC holds one Potion (13): it proves the address, and takes the top-up and the 999 cap.
func TestPCItems(t *testing.T) {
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
			pc := func() string {
				save1 := uint32(0x02025734)
				if g == gen3.Emerald {
					save1 = le.Uint32(k.Peek(0x03005D8C, 4))
				}
				b := k.Peek(save1+0x498, 16)
				s := ""
				for i := 0; i < len(b); i += 4 {
					s += fmt.Sprintf("%d×%d ", le.Uint16(b[i:]), le.Uint16(b[i+2:]))
				}
				return s
			}
			if got := pc(); got != "13×1 0×0 0×0 0×0 " {
				t.Fatalf("a new game's PC: %s, want one Potion", got)
			}
			read := func(addr, n uint32) []byte { return k.Peek(addr, n) }
			for _, step := range []struct {
				item, qty uint16
				want      string
			}{
				{3, 3, "13×1 3×3 0×0 0×0 "},       // a new slot
				{13, 999, "13×999 3×3 13×1 0×0 "}, // topped up to 999, the rest in a new slot
				{3, 5, "13×999 3×8 13×1 0×0 "},    // a top-up
			} {
				ws, err := gen3.PCItems(g, read, step.item, step.qty)
				if err != nil {
					t.Fatal(err)
				}
				for _, w := range ws {
					k.Poke(w.Addr, w.Data)
				}
				for range 120 { // the game runs on, and writes nothing over it
					k.RunFrame()
				}
				if got := pc(); got != step.want {
					t.Fatalf("+%d×%d: PC %s, want %s", step.qty, step.item, got, step.want)
				}
			}
		})
	}
	if ran == 0 {
		t.Skip("no Ruby, Sapphire or Emerald in $PPPP_TEST_ROMS")
	}
}
