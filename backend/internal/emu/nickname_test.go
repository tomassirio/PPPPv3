package emu

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// The naming screen as the test drives it, from pret's .sym files: sNamingScreenTemplates[0] (the
// player's), the player's and the Pokémon's template, the naming screen's main callback, gMain,
// where its data's address is (see gen3.nickPatch) and its state, templateNum, species and text.
var nickTest = map[string]struct {
	slot0, player, mon, mainCB, gMain, data uint32
	state, template, species, text          uint32
	ask                                     uint32 // BattleScript_TryNicknameCaughtMon
}{
	"BPEE0": {0x0858BFD8, 0x0858BFA8, 0x0858BFC0, 0x080E4F58, 0x030022C0, 0x02039F94, 0x1E10, 0x1E2C, 0x1E34, 0x1800, 0x082DBDA5},
	"AXVE2": {0x083CE3B4, 0x083CE390, 0x083CE3A8, 0x080B5AC0, 0x03001770, 0x083CE230, 0x00, 0x01, 0x3E, 0x11, 0x081D9EFB},
	"AXPE2": {0x083CE410, 0x083CE3EC, 0x083CE404, 0x080B5AC0, 0x03001770, 0x083CE28C, 0x00, 0x01, 0x3E, 0x11, 0x081D9E8B},
}

// TestNicknamePatch patches each ROM in $PPPP_TEST_ROMS, checks every changed byte reads back from
// the running core, that a second patch refuses (the originals are checked), then plays a new game
// to Birch's "your name?" screen, made the Pokémon's naming screen (its template, and templateNum
// NICKNAME and a species poked in), and presses END: refused while the name is empty, spaces or the
// species name; taken with another name. With $PPPP_TEST_SHOTS the screen is saved there as a PNG.
// The catch (question and yes/no gone) and gift prompts are checked at byte level only: no
// fixture save reaches them.
func TestNicknamePatch(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	ran := 0
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := gen3.Identify(rom); !ok {
			continue
		}
		code := string(rom[0xAC:0xB0]) + string('0'+rom[0xBC])
		patched := bytes.Clone(rom)
		if err := gen3.PatchNicknames(patched); errors.Is(err, gen3.ErrNoNickPatch) {
			t.Logf("%s: no nickname patch for %s", filepath.Base(path), code)
			continue
		} else if err != nil {
			t.Fatalf("%s: %v", filepath.Base(path), err)
		}
		ran++
		t.Run(filepath.Base(path), func(t *testing.T) {
			if err := gen3.PatchNicknames(bytes.Clone(patched)); err == nil {
				t.Fatal("patching a patched ROM again worked: the originals are not checked")
			}
			nt := nickTest[code]
			le := binary.LittleEndian
			boot := bytes.Clone(patched) // the test's own change: Birch names the player with the Pokémon's screen
			le.PutUint32(boot[nt.slot0-0x08000000:], nt.mon)
			if le.Uint32(rom[nt.slot0-0x08000000:]) != nt.player {
				t.Fatal("sNamingScreenTemplates[0] is not the player's template")
			}
			k, err := New(boot, filepath.Join(t.TempDir(), "game.sav"))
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
			t.Logf("%d bytes changed, all read back", changed)
			// The question is not printed: printstring STRINGID_GIVENICKNAMECAPTURED (0x10 0x010D) is
			// gone, `pause 0` and the waitstate in its place (the same instruction boundaries), and the
			// setbyte and trygivecaughtmonnick follow.
			if o := nt.ask - 0x08000000; !bytes.Equal(rom[o:o+4], []byte{0x10, 0x0D, 0x01, 0x3A}) {
				t.Fatalf("no printstring GIVENICKNAMECAPTURED at 0x%08X", nt.ask)
			}
			if got := k.Peek(nt.ask, 10); !bytes.Equal(got[:5], []byte{0x39, 0x00, 0x00, 0x3A, 0x2E}) || got[9] != 0 {
				t.Fatalf("nickname question reads % X", got)
			}

			u32 := func(a uint32) uint32 { return le.Uint32(k.Peek(a, 4)) }
			onScreen := func() bool { return u32(nt.gMain+4) == nt.mainCB|1 }
			press := func(key uint16) {
				k.SetKeys(key)
				for range 3 {
					k.RunFrame()
				}
				k.SetKeys(0)
				for range 20 {
					k.RunFrame()
				}
			}
			for f := 0; !onScreen(); f++ { // intro, title, new game, Birch's speech, BOY
				if f > 20000 {
					t.Fatal("no naming screen after 20000 frames")
				}
				k.SetKeys([]uint16{KeyA, 0, KeyStart, 0}[f/4%4])
				k.RunFrame()
			}
			k.SetKeys(0)
			data := u32(nt.data)
			for f := 0; k.Peek(data+nt.state, 1)[0] != 2; f++ { // STATE_HANDLE_INPUT
				if f > 600 {
					t.Fatal("naming screen never took input")
				}
				k.RunFrame()
			}
			const treecko = 277
			k.Poke(data+nt.template, []byte{3}) // NAMING_SCREEN_NICKNAME
			k.Poke(data+nt.species, le.AppendUint16(nil, treecko))
			if dir := os.Getenv("PPPP_TEST_SHOTS"); dir != "" {
				png, err := Still(k.Pixels())
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, code+"-naming.png"), png, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			species := []byte{0xCE, 0xCC, 0xBF, 0xBF, 0xBD, 0xC5, 0xC9} // TREECKO
			end := func(text []byte) bool {                             // true: END took the name
				buf := bytes.Repeat([]byte{0xFF}, 16)
				copy(buf, text)
				k.Poke(data+nt.text, buf)
				press(KeyStart)
				press(KeyA)
				for range 60 {
					k.RunFrame()
				}
				return !onScreen() || k.Peek(data+nt.state, 1)[0] != 2
			}
			mixed := []byte{0xCE, 0xE6, 0xD9, 0xD9, 0xD7, 0xDF, 0xE3} // Treecko: case-blind, as the brain
			for _, refused := range [][]byte{nil, {0, 0, 0}, species, mixed} {
				if end(refused) {
					t.Fatalf("END took % X", refused)
				}
			}
			if !end([]byte{0xBB, 0xBC}) { // "AB"
				t.Fatal("END refused AB")
			}
		})
	}
	if ran == 0 {
		t.Skip("no ROM with a nickname patch in $PPPP_TEST_ROMS")
	}
}
