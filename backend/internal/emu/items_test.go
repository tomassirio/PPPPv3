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

// TestPCItems puts 3 Great Balls (item 3) into the PC of a game saved in the overworld, lets the game
// run, and reads the PC's item storage back from SaveBlock1 (pret include/global.h: pcItems at 0x498;
// R/S gSaveBlock1 0x02025734, Emerald's through gSaveBlock1Ptr 0x03005D8C): the stack grew by 3 or a
// new slot holds 3, and every slot still looks like an item (id under 377, 1–999 of it). Needs
// "<rom>.sav" next to a ROM in $PPPP_TEST_ROMS; ROMs without one are skipped.
func TestPCItems(t *testing.T) {
	le := binary.LittleEndian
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
			// A through the intro, the title screen and CONTINUE, until the overworld runs.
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
			for range 300 {
				k.RunFrame()
			}
			read := func(addr, n uint32) []byte { return k.Peek(addr, n) }
			pc := func() []byte {
				save1 := uint32(0x02025734)
				if g == gen3.Emerald {
					save1 = le.Uint32(k.Peek(0x03005D8C, 4))
				}
				return k.Peek(save1+0x498, 200)
			}
			had := map[uint16]int{}
			for i := 0; i < 200; i += 4 {
				had[le.Uint16(pc()[i:])] += int(le.Uint16(pc()[i+2:]))
			}
			ws, err := gen3.PCItems(g, read, 3, 3)
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range ws {
				k.Poke(w.Addr, w.Data)
			}
			for range 120 { // the game runs on, and saves nothing over it
				k.RunFrame()
			}
			now := map[uint16]int{}
			b := pc()
			for i := 0; i < 200; i += 4 {
				id, n := le.Uint16(b[i:]), le.Uint16(b[i+2:])
				if id != 0 && (id >= 377 || n == 0 || n > 999) {
					t.Fatalf("slot %d holds item %d ×%d: not the PC's items", i/4, id, n)
				}
				now[id] += int(n)
			}
			if now[3] != had[3]+3 {
				t.Fatalf("Great Balls in the PC: %d, want %d", now[3], had[3]+3)
			}
		})
	}
	if ran == 0 {
		t.Skipf("no saved game next to a ROM; missing: %s", strings.Join(missing, ", "))
	}
}
