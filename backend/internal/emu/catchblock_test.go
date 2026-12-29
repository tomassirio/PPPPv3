package emu

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Test-only facts (pret's .sym files): CB2_EndWildBattle (a grass battle's gMain.savedCallback),
// gEnemyParty and gMapHeader.regionMapSectionId.
var catchTest = map[string]struct{ endWild, enemy, mapsec uint32 }{
	"BPEE0": {0x080B0AF9, 0x02024744, 0x0203732C},
	"AXVE2": {0x08081CAD, 0x030045C0, 0x0202E83C},
	"AXPE2": {0x08081CAD, 0x030045C0, 0x0202E83C},
}

// TestCatchBlock patches each ROM in $PPPP_TEST_ROMS (nicknames and the catch block, as cartOf),
// checks the patched bytes read back, plays a new game to the overworld, puts five Poké Balls in the
// bag, and starts a wild battle (an injected givemon, setwildbattle, dowildbattle). From a state at
// the battle's first choice, each case sets the RAM, opens the bag, picks the ball and USE: blocked
// keeps the five balls (the game shows "You already caught a POKéMON in this area!"), allowed
// throws one. With $PPPP_TEST_SHOTS the refusal is saved there as a PNG.
func TestCatchBlock(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	ran := 0
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		code := string(rom[0xAC:0xB0])
		rev := fmt.Sprintf("%s%d", code, rom[0xBC])
		g, cb2, ct := gameOf[code], overworldCB2[rev], catchTest[rev]
		if g == "" || ct.enemy == 0 {
			continue
		}
		ran++
		t.Run(filepath.Base(path), func(t *testing.T) {
			le := binary.LittleEndian
			patched := bytes.Clone(rom)
			if err := gen3.PatchNicknames(patched); err != nil {
				t.Fatal(err)
			}
			if err := gen3.PatchCatchBlock(patched); err != nil {
				t.Fatal(err)
			}
			k, err := New(patched, filepath.Join(t.TempDir(), "game.sav"))
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()
			changed := 0
			for i := range rom {
				if rom[i] != patched[i] {
					changed++
					if got := k.Peek(0x08000000+uint32(i), 1)[0]; got != patched[i] {
						t.Fatalf("0x%08X reads 0x%02X, patched 0x%02X", 0x08000000+i, got, patched[i])
					}
				}
			}
			t.Logf("%d bytes changed (both patches), all read back", changed)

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
			press := func(key uint16) {
				k.SetKeys(key)
				run(4)
				k.SetKeys(0)
				run(30)
			}
			k.SetKeys(0)
			run(300)
			read := func(addr, n uint32) []byte { return k.Peek(addr, n) }
			poke := func(ws []gen3.Write) {
				for _, w := range ws {
					k.Poke(w.Addr, w.Data)
				}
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

			var ws []gen3.Write // HealWrites' script place and start; our script instead
			for f := 0; ; f++ {
				var ok bool
				if ws, ok = gen3.HealWrites(g, read); ok {
					break
				}
				if f == 600 {
					shot(t, k, rev+"-busy")
					t.Fatal("the overworld is not idle")
				}
				run(10)
			}
			script := []byte{0x79, 0x15, 0x01, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0} // givemon TREECKO, 5
			script = append(script, 0xB6, 0x20, 0x01, 3, 0, 0)                     // setwildbattle ZIGZAGOON, 3
			ws[0].Data = append(script, 0xB7, 0x6C, 0x02)                          // dowildbattle; release; end
			poke(ws)
			for f := 0; ; f++ {
				if b, ok := gen3.ReadBattle(g, read); ok && b.On {
					break
				}
				if f == 3000 {
					shot(t, k, rev+"-nobattle")
					t.Fatal("no battle choice after 3000 frames")
				}
				if f%60 < 2 { // "Wild ZIGZAGOON appeared!"
					k.SetKeys(KeyA)
				} else {
					k.SetKeys(0)
				}
				k.RunFrame()
			}
			k.SetKeys(0)
			for range 6 { // the battle reads as on from its first message: past it and "Go! TREECKO!"
				press(KeyA)
				run(90)
				press(KeyB) // in case the last A opened FIGHT
			}
			run(30)
			battle := k.State()
			pid := le.Uint32(k.Peek(ct.enemy, 4))
			mapsec := k.Peek(ct.mapsec, 1)[0]

			balls := func() int {
				s, ok := gen3.Read(g, read)
				if !ok {
					t.Fatal("no read")
				}
				return s.Balls
			}
			for _, c := range []struct {
				name    string
				used    bool
				allow   uint32
				shiny   bool
				static  bool
				blocked bool
			}{
				{name: "area used", used: true, blocked: true},
				{name: "area free"},
				{name: "the area's own encounter", used: true, allow: pid},
				{name: "shiny", used: true, shiny: true},
				{name: "static", used: true, static: true},
			} {
				if err := k.LoadState(battle); err != nil {
					t.Fatal(err)
				}
				if !c.static {
					k.Poke(mainAt[g]+8, le.AppendUint32(nil, ct.endWild))
				}
				var used []uint8
				if c.used {
					used = []uint8{mapsec}
				}
				w := gen3.CatchBlockWrite(used, c.allow)
				k.Poke(w.Addr, w.Data)
				if c.shiny { // otId whose halves XOR the personality's to 0
					k.Poke(ct.enemy+4, le.AppendUint32(nil, pid))
				}
				press(KeyRight) // BAG
				press(KeyA)
				run(60)
				press(KeyRight) // the Poké Balls pocket
				run(30)
				press(KeyA) // the ball
				press(KeyA) // USE
				run(60)
				got := balls()
				if c.blocked {
					run(120) // the text printed
					shot(t, k, rev+"-blocked")
				}
				if blocked := got == 5; blocked != c.blocked {
					shot(t, k, rev+"-"+c.name)
					t.Fatalf("%s: %d balls left, blocked %v", c.name, got, blocked)
				}
				if c.blocked { // A closes the message: back in the bag, the ball still there
					press(KeyA)
					run(60)
					if balls() != 5 {
						t.Fatal("the ball went after the message")
					}
				}
			}
		})
	}
	if ran == 0 {
		t.Skip("no Ruby, Sapphire or Emerald in $PPPP_TEST_ROMS")
	}
}

// shot saves the screen to $PPPP_TEST_SHOTS/<name>.png, if set.
func shot(t *testing.T, k *Core, name string) {
	dir := os.Getenv("PPPP_TEST_SHOTS")
	if dir == "" {
		return
	}
	png, err := Still(k.Pixels())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".png"), png, 0o644); err != nil {
		t.Fatal(err)
	}
}
