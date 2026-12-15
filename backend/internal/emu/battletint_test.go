package emu

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// battleCB2 is BattleMainCB2 (pret .sym), test-only: gen3 has its own copy.
var battleCB2 = map[gen3.Game]uint32{gen3.Ruby: 0x0800F808, gen3.Sapphire: 0x0800F808, gen3.Emerald: 0x08038420}

// TestBattleTint walks a game saved on a town or route (needs "<rom>.sav" next to a ROM in
// $PPPP_TEST_ROMS, as TestTurfTint) about at random until a wild battle starts on a town or route,
// then checks the battle tint: Magma's look moves BG palettes 2–4 (the backdrop and platforms)
// toward red in both buffers and on screen, Aqua's toward blue; every other palette (the text box,
// the sprites: HP boxes, Pokémon) stays the game's; a contested zone changes nothing; and once
// the battle is over and the overworld is back the tint is gone. With $PPPP_BATTLE_SHOTS set, each
// look's screen is written there.
func TestBattleTint(t *testing.T) {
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
		code := fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])
		g, cb2 := gameOf[code[:4]], overworldCB2[code]
		if g == "" || cb2 == 0 {
			continue
		}
		ran++
		t.Run(filepath.Base(path), func(t *testing.T) {
			if em, ok := saveIsEmerald(sav); !ok || em != (g == gen3.Emerald) {
				t.Skipf("not a %s save", g)
			}
			save := filepath.Join(t.TempDir(), "game.sav")
			if err := os.WriteFile(save, sav, 0o644); err != nil {
				t.Fatal(err)
			}
			k, err := New(rom, save)
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()
			le := binary.LittleEndian
			cb := func() uint32 { return le.Uint32(k.Peek(mainAt[g]+4, 4)) &^ 1 }
			for f := 0; cb() != cb2; f++ {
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
			// About at random, a step at a time (B for any text), until a battle on a town or route.
			rng := rand.New(rand.NewPCG(7, 3))
			dirs := []uint16{KeyUp, KeyDown, KeyLeft, KeyRight}
			var zone string
			for f := 0; ; f++ {
				if f == 60000 {
					t.Skip("no wild battle on a town or route within 60000 frames of walking")
				}
				if cb() == battleCB2[g] {
					s, _ := gen3.Read(g, k.Peek)
					if z, ok := gen3.ZoneOf(g, s.MapGroup, s.MapNum); ok && s.MapGroup == 0 && s.MapNum < 50 {
						zone = z
						break
					}
				}
				switch {
				case f%20 == 0:
					k.SetKeys(dirs[rng.IntN(4)])
				case f%200 == 199:
					k.SetKeys(KeyB)
				case f%20 == 17:
					k.SetKeys(0)
				}
				k.RunFrame()
			}
			k.SetKeys(0)
			for range 400 { // the battle's intro: the foe slides in, "Wild X appeared!"
				k.RunFrame()
			}
			r, _ := gen3.Identify(rom)
			start := k.State()
			pals := func(addr uint32) []byte { return k.Peek(addr, 0x400) }
			own := pals(unfadedAt[g])
			show := func(looks map[string]string, name string) *gen3.BattleTinter {
				t.Helper()
				if err := k.LoadState(start); err != nil {
					t.Fatal(err)
				}
				var bt gen3.BattleTinter
				for range 10 {
					k.RunFrame()
					for _, x := range bt.Step(r, k.Peek, looks) {
						k.Poke(x.Addr, x.Data)
					}
				}
				if dir := os.Getenv("PPPP_BATTLE_SHOTS"); dir != "" {
					if png, err := Still(k.Pixels()); err == nil {
						_ = os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s-%s-%s.png", g, zone, name)), png, 0o644)
					}
				}
				return &bt
			}
			const lo, hi = 2 * 32, 5 * 32 // BG palettes 2–4
			show(map[string]string{zone: ""}, "contested")
			if !bytes.Equal(pals(unfadedAt[g]), own) {
				t.Fatal("a contested zone changed the battle's palettes")
			}
			for _, c := range []struct {
				look string
				ch   int
			}{{"aqua", 2}, {"magma", 0}} {
				show(map[string]string{zone: c.look}, c.look)
				u := pals(unfadedAt[g])
				if !bytes.Equal(u[:lo], own[:lo]) || !bytes.Equal(u[hi:], own[hi:]) {
					t.Fatalf("%s: a palette besides BG 2–4 changed", c.look)
				}
				moved := 0
				for i := lo; i < hi; i += 2 {
					a, b := le.Uint16(own[i:]), le.Uint16(u[i:])
					if (b>>(5*c.ch))&31 < (a>>(5*c.ch))&31 {
						t.Fatalf("%s: %04x → %04x away from channel %d", c.look, a, b, c.ch)
					}
					if a != b {
						moved++
					}
				}
				if moved < 16 {
					t.Fatalf("%s: only %d colours moved", c.look, moved)
				}
				if !bytes.Equal(k.Peek(fadedAt[g]+lo, hi-lo), u[lo:hi]) || !bytes.Equal(k.Peek(plttRAM+lo, hi-lo), u[lo:hi]) {
					t.Fatalf("%s: Faded or the screen differs from the tinted Unfaded", c.look)
				}
			}
			// Run from the battle: once the overworld is back, nothing of the battle tint is left.
			looks := map[string]string{zone: "magma"}
			bt := show(looks, "magma")
			for f := 0; cb() != cb2; f++ {
				if f == 3000 {
					t.Skip("could not run from the battle in 3000 frames")
				}
				switch f % 60 { // RUN: down, right, A; then A through the texts
				case 0:
					k.SetKeys(KeyDown)
				case 10:
					k.SetKeys(KeyRight)
				case 20, 40:
					k.SetKeys(KeyA)
				case 5, 15, 25, 45:
					k.SetKeys(0)
				}
				k.RunFrame()
				for _, x := range bt.Step(r, k.Peek, looks) {
					k.Poke(x.Addr, x.Data)
				}
			}
			k.SetKeys(0)
			for range 60 {
				k.RunFrame()
				if ws := bt.Step(r, k.Peek, looks); len(ws) != 0 {
					t.Fatalf("in the overworld again: %d battle tint writes", len(ws))
				}
			}
		})
	}
	if ran == 0 {
		t.Skip("no saved game next to a ROM")
	}
}
