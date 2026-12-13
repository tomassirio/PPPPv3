package emu

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// TestNuzlockeWrites starts a new game in each ROM of $PPPP_TEST_ROMS (as TestBoxMon: no .sav), puts
// three Mews into the PC through gen3.BoxMon and then, on the real game, checks the Nuzlocke writes
// read back after the game ran on: gen3.Tidy moves them up into the empty party (the party wipe
// rule) with the stats the game's CalculateMonStats gives (Mew's base stats are all 100, so the
// formula is checked against the IVs read back), gen3.Nickname renames one, and gen3.Tidy takes one
// out of the party (the rest shift up) and one out of the boxes. The overworld keeps running.
func TestNuzlockeWrites(t *testing.T) {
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
				case f%270 > 200 && f%270 < 204:
					k.SetKeys(KeyStart)
				default:
					k.SetKeys(0)
				}
				k.RunFrame()
			}
			k.SetKeys(0)
			run := func(n int) {
				for range n {
					k.RunFrame()
				}
			}
			run(300)
			r, _ := gen3.Identify(rom)
			read := func(addr, n uint32) []byte { return k.Peek(addr, n) }
			poke := func(ws []gen3.Write) {
				for _, w := range ws {
					k.Poke(w.Addr, w.Data)
				}
				run(120)
			}
			for range 4 {
				ws, err := gen3.BoxMon(rom, read, 151, 5)
				if err != nil {
					t.Fatal(err)
				}
				poke(ws)
			}
			s, ok := gen3.Read(g, read)
			if !ok || len(s.Party) != 0 || len(s.Boxes) != 4 {
				t.Fatalf("before: party %d, boxes %d (ok %v)", len(s.Party), len(s.Boxes), ok)
			}
			last := s.Boxes[3].Key()

			// The party wipe: an empty party takes the first living Pokémon from the boxes, up to six.
			ws, moved, err := gen3.Tidy(rom, read, nil)
			if err != nil || moved != 4 {
				t.Fatalf("refill: %d %v", moved, err)
			}
			poke(ws)
			s, _ = gen3.Read(g, read)
			if len(s.Party) != 4 || len(s.Boxes) != 0 {
				t.Fatalf("after the refill: party %d, boxes %d", len(s.Party), len(s.Boxes))
			}
			partyAt := uint32(0x03004360)
			if g == gen3.Emerald {
				partyAt = 0x020244EC
			}
			for i, m := range s.Party {
				e := k.Peek(partyAt+100*uint32(i), 100)
				pid, otid := le.Uint32(e), le.Uint32(e[4:])
				data := make([]byte, 48)
				for j := 0; j < 48; j += 4 {
					le.PutUint32(data[j:], le.Uint32(e[0x20+j:])^pid^otid)
				}
				order := []string{"GAEM", "GAME", "GEAM", "GEMA", "GMAE", "GMEA", "AGEM", "AGME", "AEGM", "AEMG", "AMGE", "AMEG",
					"EGAM", "EGMA", "EAGM", "EAMG", "EMGA", "EMAG", "MGAE", "MGEA", "MAGE", "MAEG", "MEGA", "MEAG"}[pid%24]
				var misc []byte
				for j := range 4 {
					if order[j] == 'M' {
						misc = data[12*j:]
					}
				}
				ivs := le.Uint32(misc[4:])
				hp := (200+ivs&31)*5/100 + 15
				atk := (200+ivs>>5&31)*5/100 + 5 // nature applied below
				if n := pid % 25; n/5 != n%5 && n/5 == 0 {
					atk = atk * 110 / 100
				} else if n/5 != n%5 && n%5 == 0 {
					atk = atk * 90 / 100
				}
				if m.Species != 151 || m.Level != 5 || uint32(m.HP) != hp || uint32(m.MaxHP) != hp || uint32(le.Uint16(e[0x5A:])) != atk || e[0x55] != 0xFF {
					t.Fatalf("party %d: %+v, attack %d; want level 5, HP %d, attack %d", i, m, le.Uint16(e[0x5A:]), hp, atk)
				}
			}

			// A nickname: outside the checksum, so the Pokémon stays good.
			nick, _ := gen3.EncodeName("Pip")
			ws, err = gen3.Nickname(g, read, s.Party[1].Key(), nick)
			if err != nil {
				t.Fatal(err)
			}
			poke(ws)
			s, _ = gen3.Read(g, read)
			if len(s.Party) != 4 || s.Party[1].Nick != "Pip" || s.Party[1].Species != 151 {
				t.Fatalf("after the nickname: %+v", s.Party)
			}

			// A death in the party: the rest shift up. Then one put back into the boxes, and taken out there.
			second := s.Party[1].Key()
			ws, moved, err = gen3.Tidy(rom, read, []gen3.Key{s.Party[0].Key()})
			if err != nil || moved != 0 {
				t.Fatalf("party removal: %d %v", moved, err)
			}
			poke(ws)
			s, _ = gen3.Read(g, read)
			if len(s.Party) != 3 || s.Party[0].Key() != second || s.Party[0].Nick != "Pip" {
				t.Fatalf("after the party removal: %+v", s.Party)
			}
			ws, err = gen3.BoxMon(rom, read, 151, 5)
			if err != nil {
				t.Fatal(err)
			}
			poke(ws)
			s, _ = gen3.Read(g, read)
			if len(s.Boxes) != 1 {
				t.Fatalf("boxes %d", len(s.Boxes))
			}
			ws, _, err = gen3.Tidy(rom, read, []gen3.Key{s.Boxes[0].Key(), last})
			if err != nil {
				t.Fatal(err)
			}
			poke(ws)
			s, _ = gen3.Read(g, read)
			if len(s.Boxes) != 0 || len(s.Party) != 2 {
				t.Fatalf("after the box removal: party %d, boxes %d", len(s.Party), len(s.Boxes))
			}

			// After a live PvP battle: a fainted one is healed by the game's HealPlayerParty.
			k.Poke(partyAt+0x56, []byte{0, 0})
			ws, ok = gen3.HealWrites(g, read)
			if !ok {
				t.Fatal("heal: the overworld is not idle")
			}
			poke(ws)
			if s, _ = gen3.Read(g, read); s.Party[0].HP == 0 || s.Party[0].HP != s.Party[0].MaxHP {
				t.Fatalf("after the heal: %+v", s.Party[0])
			}
			run(600)
			if le.Uint32(k.Peek(mainAt[g]+4, 4))&^1 != cb2 {
				t.Fatal("the overworld stopped")
			}
			if w, ok := gen3.ReadWhere(r, read); !ok || !w.Free {
				t.Fatalf("the player is not free after the heal: %+v", w)
			}
		})
	}
	if ran == 0 {
		t.Skip("no Ruby, Sapphire or Emerald in $PPPP_TEST_ROMS")
	}
}
