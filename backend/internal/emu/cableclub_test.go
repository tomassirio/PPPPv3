package emu

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// TestCableClubDig digs a saved game (a "<rom>.sav" next to a ROM in $PPPP_TEST_ROMS) to the Cable
// Club counter: it lands on the 2F of a Pokémon Center, facing the attendant, and A starts her script.
// PPPP_DIG_SHOTS=<dir> writes the screen after the landing and after A.
func TestCableClubDig(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	ran := 0
	for _, path := range paths {
		sav, err := os.ReadFile(strings.TrimSuffix(path, ".gba") + ".sav")
		if err != nil {
			continue
		}
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		r, ok := gen3.Identify(rom)
		if em, sok := saveIsEmerald(sav); !ok || !sok || em != (r.Game == gen3.Emerald) {
			continue
		}
		for _, kind := range []string{"trade", "battle", "multi", "mix"} {
			if kind == "multi" && r.Game != gen3.Emerald {
				continue
			}
			ran++
			t.Run(filepath.Base(path)+"/"+kind, func(t *testing.T) {
				save := filepath.Join(t.TempDir(), "game.sav") // a copy: the original is never written
				if err := os.WriteFile(save, sav, 0o644); err != nil {
					t.Fatal(err)
				}
				k, err := New(rom, save)
				if err != nil {
					t.Fatal(err)
				}
				defer k.Close()
				read := func(addr, n uint32) []byte { return k.Peek(addr, n) }
				run := func(n int) {
					for range n {
						k.RunFrame()
					}
				}
				for f := 0; ; f++ { // A through the intro, the title screen and CONTINUE
					if w, ok := gen3.ReadWhere(r, read); ok && w.OW {
						break
					}
					if f == 5000 {
						t.Fatal("no overworld after 5000 frames")
					}
					k.SetKeys(map[bool]uint16{true: KeyA}[f%30 < 3])
					k.RunFrame()
				}
				k.SetKeys(0)
				run(300)
				shot := func(name string) {
					if dir := os.Getenv("PPPP_DIG_SHOTS"); dir != "" {
						b, _ := Still(k.Pixels())
						os.WriteFile(filepath.Join(dir, string(r.Game)+"-"+kind+"-"+name+".png"), b, 0o644)
					}
				}

				to, ok := gen3.CableClubSpot(r.Game, read, kind)
				if !ok {
					t.Fatal("no Cable Club spot")
				}
				ws, ok := gen3.DigWrites(r.Game, read, to)
				if !ok {
					t.Fatalf("not free to dig: %+v", must(gen3.ReadWhere(r, read)))
				}
				for _, w := range ws {
					k.Poke(w.Addr, w.Data)
				}
				landed := false
				for range 600 {
					k.RunFrame()
					if w, ok := gen3.ReadWhere(r, read); ok && w.Free && w.Group == to.Group && w.Num == to.Num {
						landed = true
						break
					}
				}
				w, _ := gen3.ReadWhere(r, read)
				if !landed || w.X != to.X || w.Y != to.Y {
					t.Fatalf("after the dig: %+v on %s, want %s (%d, %d)", w, gen3.MapKey(r.Game, w.Group, w.Num), gen3.MapKey(r.Game, to.Group, to.Num), to.X, to.Y)
				}
				// A first visit to a 2F starts the game's own greeting (TEALA, Emerald): B through it.
				for f := 0; ; f++ {
					run(10)
					if w, _ := gen3.ReadWhere(r, read); w.Free {
						break
					}
					if f == 300 {
						t.Fatal("still held 3000 frames after landing")
					}
					k.SetKeys(map[bool]uint16{true: KeyB}[f%2 == 0])
				}
				k.SetKeys(0)
				run(30)
				t.Logf("free again at %+v", must(gen3.ReadWhere(r, read)))
				shot("free")
				ws, ok = gen3.TalkWrites(rom, read, kind, "PPPPv3")
				if !ok {
					t.Fatal("not free to talk")
				}
				for _, w := range ws {
					k.Poke(w.Addr, w.Data)
				}
				run(110)
				shot("welcome")
				if w, _ := gen3.ReadWhere(r, read); w.Free || w.X != to.X || w.Y != to.Y {
					t.Fatalf("after the welcome: %+v", w)
				}
				for range 20 { // A through the save, as the worker does; with no cable it waits on
					run(20) //     "Please wait" or "Awaiting linkup" for good
					k.SetKeys(KeyA)
					run(4)
					k.SetKeys(0)
				}
				run(60)
				shot("after")
				if w, _ := gen3.ReadWhere(r, read); w.Free || w.X != to.X || w.Y != to.Y {
					t.Fatalf("after the save: %+v, not waiting for the link", w)
				}
				t.Logf("%s: landed on %s (%d, %d), welcomed", kind, gen3.MapKey(r.Game, to.Group, to.Num), to.X, to.Y)
			})
		}
	}
	if ran == 0 {
		t.Skip("no saved game next to a ROM")
	}
}

func must[T any](v T, _ bool) T { return v }
