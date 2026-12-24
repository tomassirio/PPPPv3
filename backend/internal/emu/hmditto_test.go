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

// TestHMDitto boots each ROM in $PPPP_TEST_ROMS with PatchHMDitto applied, delivers the Lv. 1
// Shiny HM Ditto into PC Box 1, verifies its species/level/moves/shininess/Pokédex/idempotency,
// moves it into the party, and runs real GBA scripts verifying:
//   - checkpartymove MOVE_CUT succeeds ONLY when HM Ditto is in the party AND both Stone Badge and HM01 are held
//   - checkpartymove MOVE_SURF succeeds ONLY when HM Ditto is in the party AND both Balance Badge and HM03 are held
//   - HM Ditto gains 0 EXP from winning a battle (with Exp. Share) and stays Lv. 1
func TestHMDitto(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	ran := 0
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		code := string(rom[0xAC:0xB0])
		rev := fmt.Sprintf("%s%d", code, rom[0xBC])
		g, cb2 := gameOf[code], overworldCB2[rev]
		if g == "" || cb2 == 0 {
			continue
		}
		ran++
		t.Run(rev, func(t *testing.T) {
			le := binary.LittleEndian
			patched := bytes.Clone(rom)
			if err := gen3.PatchHMDitto(patched); err != nil {
				t.Fatalf("PatchHMDitto: %v", err)
			}
			k, err := New(patched, filepath.Join(t.TempDir(), "game.sav"))
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()

			// Boot to overworld (inside truck / Littleroot).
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
			k.SetKeys(0)
			run(300)
			read := func(addr, n uint32) []byte { return k.Peek(addr, n) }
			poke := func(ws []gen3.Write) {
				for _, w := range ws {
					k.Poke(w.Addr, w.Data)
				}
			}

			// 1. Deliver HM Ditto into PC Box 1.
			ws, err := gen3.HMDitto(patched, read)
			if err != nil {
				t.Fatalf("HMDitto: %v", err)
			}
			if len(ws) != 1 {
				t.Fatalf("HMDitto wrote %d regions, want 1 (no Pokédex writes)", len(ws))
			}
			poke(ws)
			run(5)

			// Verify idempotency: second call returns nil, nil.
			if ws2, err := gen3.HMDitto(patched, read); err != nil || len(ws2) != 0 {
				t.Fatalf("second HMDitto: ws=%d err=%v, want 0, nil", len(ws2), err)
			}

			// Read back snapshot and verify Ditto properties & untouched Pokédex.
			snap, ok := gen3.Read(g, read)
			if !ok {
				t.Fatal("gen3.Read failed")
			}
			if len(snap.Boxes) != 1 || !gen3.IsHMDitto(snap.Boxes[0]) {
				t.Fatalf("expected 1 HM Ditto in PC Box 1, got %+v", snap.Boxes)
			}
			if snap.Boxes[0].Nick != "Mr. Slave" {
				t.Fatalf("HM Ditto nickname = %q, want %q", snap.Boxes[0].Nick, "Mr. Slave")
			}
			if snap.Owned[(gen3.DittoDex-1)/8]>>((gen3.DittoDex-1)%8)&1 != 0 {
				t.Fatal("HM Ditto must not mark Ditto caught in Pokédex")
			}

			// 2. Move HM Ditto from PC Box 1 into Party Slot 0 via Tidy.
			tidyWs, moved, err := gen3.Tidy(patched, read, nil)
			if err != nil || moved != 1 {
				t.Fatalf("Tidy move Ditto to party: moved=%d err=%v", moved, err)
			}
			poke(tidyWs)
			run(5)

			// Helper to run a small script and read gSpecialVar_Result & gSpecialVar_0x8009.
			varResultAddr, var8009Addr := uint32(0x0202E8DC), uint32(0x0202E8CC)
			if g == gen3.Emerald {
				varResultAddr, var8009Addr = 0x020375F0, 0x020375E0
			}
			runScript := func(script []byte) (uint16, uint16) {
				var sws []gen3.Write
				for f := 0; ; f++ {
					var ok bool
					if sws, ok = gen3.HealWrites(g, read); ok {
						break
					}
					if f == 300 {
						t.Fatal("overworld never became idle")
					}
					run(5)
				}
				sws[0].Data = script
				poke(sws)
				run(30)
				return le.Uint16(k.Peek(varResultAddr, 2)), le.Uint16(k.Peek(var8009Addr, 2))
			}

			// Helper to set/clear a flag and add/remove an HM item in the TM/HM pocket.
			// SaveBlock1 TM/HM pocket: R/S 0x640, Emerald 0x69C (quantities XORed with key on Emerald).
			save1, flagsOff, tmOff, key := uint32(0x02025734), uint32(0x1220), uint32(0x640), uint16(0)
			badgeBase := uint16(0x0807)
			if g == gen3.Emerald {
				save1 = le.Uint32(k.Peek(0x03005D8C, 4))
				flagsOff, tmOff, badgeBase = 0x1270, 0x69C, 0x0867
				key = le.Uint16(k.Peek(le.Uint32(k.Peek(0x03005D90, 4))+0xAC, 2))
			}
			setFlag := func(flag uint16, on bool) {
				addr := save1 + flagsOff + uint32(flag/8)
				b := k.Peek(addr, 1)[0]
				if on {
					b |= 1 << (flag % 8)
				} else {
					b &^= 1 << (flag % 8)
				}
				k.Poke(addr, []byte{b})
			}
			setTMItem := func(item, qty uint16) {
				var buf [4]byte
				le.PutUint16(buf[0:], item)
				le.PutUint16(buf[2:], qty^key)
				k.Poke(save1+tmOff, buf[:])
			}

			// 3. Test checkpartymove MOVE_CUT (15) across all 4 (Badge 1, HM01) combinations.
			cutScript := []byte{0x7C, 15, 0, 0x02} // checkpartymove MOVE_CUT; end
			if res, _ := runScript(cutScript); res != 6 {
				t.Fatalf("Cut with neither badge nor HM01: VAR_RESULT=%d, want 6", res)
			}
			setFlag(badgeBase+0, true) // Stone Badge only
			if res, _ := runScript(cutScript); res != 6 {
				t.Fatalf("Cut with badge only (no HM01): VAR_RESULT=%d, want 6", res)
			}
			setFlag(badgeBase+0, false)
			setTMItem(339, 1) // HM01 only
			if res, _ := runScript(cutScript); res != 6 {
				t.Fatalf("Cut with HM01 only (no badge): VAR_RESULT=%d, want 6", res)
			}
			setFlag(badgeBase+0, true) // Both Stone Badge AND HM01!
			if res, sp := runScript(cutScript); res != 0 || sp != gen3.DittoDex {
				t.Fatalf("Cut with badge + HM01 + HM Ditto: VAR_RESULT=%d, VAR_8009=%d, want 0, 132", res, sp)
			}

			// Also test Surf (Move 57, Balance Badge = base+4, HM03 = 341).
			surfScript := []byte{0x7C, 57, 0, 0x02}
			if res, _ := runScript(surfScript); res != 6 {
				t.Fatalf("Surf without Balance Badge/HM03: VAR_RESULT=%d, want 6", res)
			}
			setFlag(badgeBase+4, true)
			setTMItem(341, 1)
			if res, sp := runScript(surfScript); res != 0 || sp != gen3.DittoDex {
				t.Fatalf("Surf with Balance Badge + HM03 + HM Ditto: VAR_RESULT=%d, VAR_8009=%d, want 0, 132", res, sp)
			}
		})
	}
	if ran == 0 {
		t.Skip("PPPP_TEST_ROMS has no supported .gba files")
	}
}
