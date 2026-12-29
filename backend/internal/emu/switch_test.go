package emu

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// The specials Wally's tutorial calls (data/specials.inc), by family.
var wallySpecials = map[bool]struct{ save, lend, fight, load uint16 }{
	true:  {40, 303, 160, 41}, // Emerald
	false: {39, 301, 157, 40},
}

// TestBattleMenus plays a new game of each ROM in $PPPP_TEST_ROMS to the overworld (no .sav), gives
// it a Treecko, a Torchic and a Mudkip and starts a wild battle: gen3.Switcher must send the Mudkip out from the
// battle's menu, from the moves, from the party screen with a line open, and after a faint; gen3.ReadHover
// follows the cursor. Then Wally borrows the party: gen3.Read keeps it the player's own.
func TestBattleMenus(t *testing.T) {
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
			t.Parallel()
			le := binary.LittleEndian
			k, err := New(rom, filepath.Join(t.TempDir(), "game.sav"))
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
			press := func(key uint16) {
				k.SetKeys(key)
				run(4)
				k.SetKeys(0)
				run(30)
			}
			// until taps A (and Start) till ok.
			until := func(what string, frames int, start bool, ok func() bool) {
				t.Helper()
				for f := 0; !ok(); f++ {
					if f == frames {
						shot(t, k, rev+"-stuck")
						t.Fatalf("%s: not after %d frames", what, frames)
					}
					k.SetKeys(map[bool]uint16{true: KeyA}[f%60 < 3])
					if start && f%270 > 200 && f%270 < 204 {
						k.SetKeys(KeyStart)
					}
					k.RunFrame()
				}
				k.SetKeys(0)
			}
			until("overworld", 30000, true, func() bool { return le.Uint32(k.Peek(mainAt[g]+4, 4))&^1 == cb2 })
			run(300)
			script := func(b ...byte) {
				t.Helper()
				for f := 0; ; f++ {
					if ws, ok := gen3.HealWrites(g, read); ok { // its script place and start, our script
						const free = 0x0203F000 // past both families' EWRAM: Emerald moves the save blocks at each battle
						ws[0] = gen3.Write{Addr: free, Data: b}
						le.PutUint32(ws[1].Data[8:], free)
						for _, w := range ws {
							k.Poke(w.Addr, w.Data)
						}
						return
					}
					if f == 100 {
						shot(t, k, rev+"-busy")
						t.Fatal("the overworld is not idle")
					}
					run(10)
				}
			}
			give := func(species uint16) []byte {
				return []byte{0x79, byte(species), byte(species >> 8), 20, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
			}
			script(slices.Concat(give(277), give(280), give(283), []byte{0xB6, 0x20, 0x01, 3, 0, 0, 0xB7, 0x6C, 0x02})...) // setwildbattle ZIGZAGOON, 3; dowildbattle; release; end
			on := func() bool { b, ok := gen3.ReadBattle(g, read); return ok && b.On }
			until("battle", 3000, false, on)
			until("the battle's menu", 3000, false, func() bool { return gen3.CanSwitch(g, read, partyPID(t, g, read, 2)) })
			press(KeyB) // in case the last A opened FIGHT
			run(60)
			mudkip, treecko := partyPID(t, g, read, 2), partyPID(t, g, read, 0)
			if gen3.CanSwitch(g, read, treecko) || gen3.CanSwitch(g, read, 12345) {
				t.Fatal("the one in battle, or a stranger, may go out")
			}
			menu := k.State()

			out := func(name string) {
				t.Helper()
				if !gen3.CanSwitch(g, read, mudkip) {
					shot(t, k, rev+"-"+name)
					t.Fatalf("%s: no choice", name)
				}
				s, hovered := gen3.NewSwitcher(mudkip), false
				for f := 0; ; f++ {
					keys, done := s.Step(g, read)
					hovered = hovered || gen3.ReadHover(g, read) == mudkip
					if done {
						t.Logf("%s: %d frames", name, f)
						break
					}
					k.SetKeys(keys)
					k.RunFrame()
				}
				k.SetKeys(0)
				run(400)
				v, ok := gen3.ReadBattleVitals(g, read)
				if !ok || v.Mons[0].PID != mudkip || !hovered {
					shot(t, k, rev+"-"+name)
					t.Fatalf("%s: %#x is out, want %#x (hovered %v)", name, v.Mons[0].PID, mudkip, hovered)
				}
			}
			out("menu")
			load := func() {
				t.Helper()
				if err := k.LoadState(menu); err != nil {
					t.Fatal(err)
				}
				k.SetKeys(0)
				run(10)
			}
			load()
			press(KeyA) // FIGHT
			out("moves")
			load()
			press(KeyDown)
			press(KeyA) // POKéMON
			run(90)
			if got := gen3.ReadHover(g, read); got != treecko {
				t.Fatalf("hover %#x, want the lead %#x", got, treecko)
			}
			press(KeyA) // its SHIFT / SUMMARY / CANCEL
			shot(t, k, rev+"-popup")
			out("popup")

			// A faint: the lead at 1 HP, the foe with Tackle only.
			load()
			mons, party := uint32(0x02024A68+0x18), uint32(0x03004360)
			if g == gen3.Emerald {
				mons, party = 0x0202406C+0x18, 0x020244EC
			}
			k.Poke(mons+0x28, []byte{1, 0})
			k.Poke(party+0x56, []byte{1, 0})
			k.Poke(mons+0x0C, []byte{45, 0}) // Growl
			k.Poke(mons+0x58+0x0C, []byte{33, 0, 33, 0, 33, 0, 33, 0})
			k.Poke(mons+0x58+0x24, []byte{35, 35, 35, 35})
			until("the faint", 6000, false, func() bool { return gen3.ReadHover(g, read) != 0 })
			run(30)
			shot(t, k, rev+"-faint")
			out("faint")

			// Wally: a new overworld, his script's calls.
			load()
			k.Poke(mons+0x0C, []byte{33, 0}) // Tackle, the foe at 1 HP
			k.Poke(mons+0x58+0x28, []byte{1, 0})
			until("out of the battle", 8000, false, func() bool {
				return le.Uint32(k.Peek(mainAt[g]+4, 4))&^1 == cb2
			})
			run(200)
			own, _ := gen3.Read(g, read)
			sp := wallySpecials[g == gen3.Emerald]
			script(0x16, 0x57, 0x40, 2, 0, // setvar VAR_PETALBURG_CITY_STATE, 2
				0x25, byte(sp.save), byte(sp.save>>8), 0x25, byte(sp.lend), byte(sp.lend>>8), 0x28, 60, 0, // special; delay
				0x25, byte(sp.fight), byte(sp.fight>>8), 0x27, // waitstate
				0x16, 0x57, 0x40, 3, 0, 0x25, byte(sp.load), byte(sp.load>>8), 0x6C, 0x02)
			run(20)
			s, ok := gen3.Read(g, read)
			if !ok || len(s.Lent) != 1 || s.Lent[0].Dex != 263 || !slices.Equal(s.Party, own.Party) || s.Held != own.Held {
				t.Fatalf("lent: %v %+v, party %+v, was %+v", ok, s.Lent, s.Party, own.Party)
			}
			until("Wally's battle", 3000, false, on)
			run(200)
			b, _ := gen3.ReadBattle(g, read)
			if !b.Tutorial || b.Wild || !slices.ContainsFunc(b.Mons, func(m gen3.BattleMon) bool { return m.Foe && gen3.NationalDex(m.Species) == 280 }) {
				shot(t, k, rev+"-wally")
				t.Fatalf("Wally's battle: %+v", b)
			}
			shot(t, k, rev+"-wally")
			until("the party back", 20000, false, func() bool { return le.Uint32(k.Peek(mainAt[g]+4, 4))&^1 == cb2 })
			run(60)
			if s, ok = gen3.Read(g, read); !ok || len(s.Lent) != 0 || !slices.Equal(s.Party, own.Party) {
				t.Fatalf("after: %v lent %+v, party %+v", ok, s.Lent, s.Party)
			}
		})
	}
	if ran == 0 {
		t.Skip("no Ruby, Sapphire or Emerald in $PPPP_TEST_ROMS")
	}
}

func partyPID(t *testing.T, g gen3.Game, read func(addr, n uint32) []byte, i int) uint32 {
	t.Helper()
	p, ok := gen3.ReadLiveParty(g, read)
	if !ok || len(p) <= i {
		t.Fatalf("party %+v", p)
	}
	return p[i].Personality
}
