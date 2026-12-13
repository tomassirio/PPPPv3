package emu

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// TestBalls starts a new game in each ROM of $PPPP_TEST_ROMS (as TestPCItems: no .sav) and reads the
// bag's ball pocket through gen3.Read: none in a new game; then five Poké Balls written into the
// pocket's first slot (SaveBlock1 bagPocket_PokeBalls, R/S 0x600, Emerald 0x650 with the quantity
// XORed with SaveBlock2's encryptionKey) read back as 5 after the game ran on.
func TestBalls(t *testing.T) {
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
			s, ok := gen3.Read(g, read)
			if !ok || s.Balls != 0 {
				t.Fatalf("a new game: ok %v, %d balls", ok, s.Balls)
			}
			save1, pocket, key := uint32(0x02025734), uint32(0x600), uint16(0)
			if g == gen3.Emerald {
				save1, pocket = le.Uint32(k.Peek(0x03005D8C, 4)), 0x650
				key = le.Uint16(k.Peek(le.Uint32(k.Peek(0x03005D90, 4))+0xAC, 2))
			}
			slot := make([]byte, 4)
			le.PutUint16(slot, 4) // ITEM_POKE_BALL
			le.PutUint16(slot[2:], 5^key)
			k.Poke(save1+pocket, slot)
			for range 120 {
				k.RunFrame()
			}
			if s, ok = gen3.Read(g, read); !ok || s.Balls != 5 {
				t.Fatalf("after five Poké Balls: ok %v, %d balls", ok, s.Balls)
			}
		})
	}
	if ran == 0 {
		t.Skip("no Ruby, Sapphire or Emerald in $PPPP_TEST_ROMS")
	}
}
