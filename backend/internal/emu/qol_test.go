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

// TestQoLPatches composes PatchQoL with every other ROM patch (Sprite, TeamOutfit, Ribbons,
// Nicknames, CatchBlock) on each ROM in $PPPP_TEST_ROMS, boots mGBA to the overworld, and
// exercises three live in-game QoL features end-to-end:
//  1. Gen 5-style Repel Reuse (step expires VAR_REPEL_STEP_COUNT -> custom script prompts
//     "REPEL wore off. Use SUPER REPEL?" -> pressing A consumes 1 Super Repel and sets 200 steps).
//  2. Mach <-> Acro Bike Swap on R while riding outdoors in Littleroot Town (updates avatar flags,
//     registeredItem and Bag Key Items slot back and forth).
//  3. Live Move Learning detection (gen3.ReadMoveLearn reads a real game-created party Pokémon).
func TestQoLPatches(t *testing.T) {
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
		patched := bytes.Clone(rom)
		gen3.PatchSprite(patched, "")
		gen3.PatchTeamOutfit(patched, "", "magma")
		if err := gen3.PatchRibbons(patched); err != nil {
			t.Fatalf("%s PatchRibbons: %v", rev, err)
		}
		if err := gen3.PatchQoL(patched); err != nil {
			t.Fatalf("%s PatchQoL: %v", rev, err)
		}
		if err := gen3.PatchNicknames(patched); err != nil {
			t.Fatalf("%s PatchNicknames: %v", rev, err)
		}
		if err := gen3.PatchCatchBlock(patched); err != nil {
			t.Fatalf("%s PatchCatchBlock: %v", rev, err)
		}
		ran++

		t.Run(filepath.Base(path), func(t *testing.T) {
			le := binary.LittleEndian
			k, err := New(patched, filepath.Join(t.TempDir(), "game.sav"))
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()

			// Verify every patched byte reads back cleanly from the running core.
			for i := range rom {
				if rom[i] != patched[i] {
					if got := k.Peek(0x08000000+uint32(i), 1)[0]; got != patched[i] {
						t.Fatalf("0x%08X reads 0x%02X, patched 0x%02X", 0x08000000+i, got, patched[i])
					}
				}
			}

			// Boot a new game into the overworld.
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
			press := func(key uint16, wait int) {
				k.SetKeys(key)
				run(4)
				k.SetKeys(0)
				run(wait)
			}
			k.SetKeys(0)
			run(300)
			read := func(addr, n uint32) []byte { return k.Peek(addr, n) }

			idle := func(label string) []gen3.Write {
				for f := 0; ; f++ {
					if ws, ok := gen3.HealWrites(g, read); ok {
						return ws
					}
					if f == 600 {
						t.Fatalf("the overworld is not idle at %s (cb2=0x%08X)", label, le.Uint32(k.Peek(mainAt[g]+4, 4)))
					}
					run(10)
				}
			}
			runScript := func(label string, script []byte) {
				ws := idle(label + "-pre")
				ws[0].Data = script
				for _, w := range ws {
					k.Poke(w.Addr, w.Data)
				}
				run(40)
				idle(label + "-post")
			}
			save1Addr := func() uint32 {
				if g == gen3.Emerald {
					return le.Uint32(k.Peek(0x03005D8C, 4))
				}
				return 0x02025734
			}
			avatarAddr := uint32(0x0202E858)
			regItemOff := uint32(0x496)
			repelVarOff := uint32(0x1340 + 0x21*2)
			if g == gen3.Emerald {
				avatarAddr = 0x02037590
				repelVarOff = 0x139C + 0x21*2
			}

			// Warp outdoors to Littleroot Town (0, 9) at (10, 10) where bike & walking are open,
			// and give 2 Super Repels (0x0053), 1 Mach Bike (0x0103), and a Lv 12 Mudkip (283).
			var setup []byte
			setup = append(setup, 0x44) // additem ITEM_SUPER_REPEL, 2
			setup = le.AppendUint16(setup, 0x0053)
			setup = le.AppendUint16(setup, 2)
			setup = append(setup, 0x44) // additem ITEM_MACH_BIKE, 1
			setup = le.AppendUint16(setup, 0x0103)
			setup = le.AppendUint16(setup, 1)
			setup = append(setup, 0x79) // givemon SPECIES_MUDKIP (283), Lv 12, item 0
			setup = le.AppendUint16(setup, 283)
			setup = append(setup, 12)
			setup = le.AppendUint16(setup, 0)
			setup = append(setup, 0, 0, 0, 0, 0, 0, 0, 0, 0)
			setup = append(setup, 0x39, 0, 9, 0xFF) // warp MAP_LITTLEROOT_TOWN (0, 9), warpId 0xFF, x=10, y=10
			setup = le.AppendUint16(setup, 10)
			setup = le.AppendUint16(setup, 10)
			setup = append(setup, 0x27, 0x02) // waitstate; end
			ws := idle("setup-pre")
			ws[0].Data = setup
			for _, w := range ws {
				k.Poke(w.Addr, w.Data)
			}
			run(180)
			idle("setup-post")

			// --- 1. Bike Swap on R while riding ---
			// Register Mach Bike and press Select to mount via the real key-item handler.
			s1 := save1Addr()
			k.Poke(s1+regItemOff, le.AppendUint16(nil, 0x0103))
			press(KeySelect, 45)
			flags := k.Peek(avatarAddr, 1)[0]
			if flags&0x02 == 0 {
				t.Fatalf("%s: failed to mount Mach Bike via Select (avatar flags=0x%02X)", rev, flags)
			}

			// Press R -> swap to Acro Bike in place.
			press(KeyR, 30)
			flags = k.Peek(avatarAddr, 1)[0]
			reg := le.Uint16(k.Peek(s1+regItemOff, 2))
			if flags&0x04 == 0 || flags&0x02 != 0 || reg != 0x0110 {
				t.Fatalf("%s: R swap Mach->Acro failed: flags=0x%02X reg=0x%04X", rev, flags, reg)
			}

			// Press R again -> swap back to Mach Bike (verifies overworld stayed unlocked after 1st swap!).
			press(KeyR, 30)
			flags = k.Peek(avatarAddr, 1)[0]
			reg = le.Uint16(k.Peek(s1+regItemOff, 2))
			if flags&0x02 == 0 || flags&0x04 != 0 || reg != 0x0103 {
				t.Fatalf("%s: R swap Acro->Mach failed: flags=0x%02X reg=0x%04X", rev, flags, reg)
			}

			// Dismount via Select before Repel test.
			press(KeySelect, 45)

			// --- 2. Gen 5-Style Repel Reuse ---
			// Set last Repel in RepelRAM to Super Repel (0x0053) and VAR_REPEL_STEP_COUNT = 1.
			k.Poke(gen3.RepelRAM, le.AppendUint16(nil, 0x0053))
			var setRepel []byte
			setRepel = append(setRepel, 0x16) // setvar VAR_REPEL_STEP_COUNT (0x4021), 1
			setRepel = le.AppendUint16(setRepel, 0x4021)
			setRepel = le.AppendUint16(setRepel, 1)
			setRepel = append(setRepel, 0x6C, 0x02) // release; end
			runScript("set-repel", setRepel)

			// Take one step left to decrement VAR_REPEL_STEP_COUNT 1 -> 0 and trigger EventScript_RepelWoreOff.
			k.SetKeys(KeyLeft)
			run(20)
			k.SetKeys(0)
			// Wait for "REPEL wore off.\nUse SUPER REPEL?" to finish printing at default text speed, then confirm Yes.
			run(120)
			press(KeyA, 60)
			press(KeyA, 60)
			idle("after-repel")

			s1 = save1Addr()
			steps := le.Uint16(k.Peek(s1+repelVarOff, 2))
			if steps != 200 {
				t.Fatalf("%s: Repel reuse did not set Super Repel steps=200 (got %d)", rev, steps)
			}

			// --- 3. ReadMoveLearn against real game-created Mudkip in mGBA RAM ---
			if ml, ok := gen3.ReadMoveLearn(g, read); !ok || ml.On {
				t.Fatalf("%s: overworld ReadMoveLearn = %+v, ok=%v", rev, ml, ok)
			}
			if g == gen3.Emerald {
				const sumPtr uint32 = 0x02038000
				hdr := make([]byte, 12)
				hdr[0] = 3                // SUMMARY_MODE_SELECT_MOVE
				hdr[2] = 0                // slot 0 (Mudkip)
				le.PutUint16(hdr[8:], 55) // Water Gun
				hdr[10] = 1
				k.Poke(0x0203CF1C, le.AppendUint32(nil, sumPtr))
				k.Poke(sumPtr+0x40BC, hdr)
				k.Poke(mainAt[g]+4, le.AppendUint32(nil, 0x081BFAB5))
			} else {
				sum := make([]byte, 0x80)
				sum[0x08] = 2 // PSS_MODE_SELECT_MOVE
				sum[0x09] = 0 // slot 0 (Mudkip)
				sum[0x79] = 1
				le.PutUint16(sum[0x7C:], 55) // Water Gun
				k.Poke(0x02018000, sum)
				k.Poke(mainAt[g]+4, le.AppendUint32(nil, 0x0809D865))
			}
			ml, ok := gen3.ReadMoveLearn(g, read)
			if !ok || !ml.On || ml.Phase != "choosing" || ml.NewMove != 55 || ml.Cursor != 1 || ml.Mon.Dex != 258 || ml.Mon.Level != 12 {
				t.Fatalf("%s: ReadMoveLearn on real Mudkip = %+v, ok=%v", rev, ml, ok)
			}
		})
	}
	if ran == 0 {
		t.Skip("no ROM with QoL patch in $PPPP_TEST_ROMS")
	}
}
