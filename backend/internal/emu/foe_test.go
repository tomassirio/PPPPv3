package emu

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// TestBattleFoe reads foes from real battles. Wild: the save is moved into Route 101's tall grass
// (pret data/layouts/Route101/map.bin: metatile 0x0D at x 11-16, y 10-12) and the player walks left
// and right until a battle reaches the choosing point; the foe must look like a Route 101 Pokémon
// (Wurmple, Poochyena, Zigzagoon: Lv 2-3) with a sane battle_struct. Trainer (Emerald): the save is
// moved below Youngster Calvin on Route 102 (data/maps/Route102/map.json: (33, 14), facing down,
// sight 3) with his flag cleared (TRAINER_FLAGS_START 0x500 + TRAINER_CALVIN_1 318 in
// SaveBlock1.flags, +0x1270), and steps up into his sight. Needs "<rom>.sav" next to a ROM in
// $PPPP_TEST_ROMS; others are skipped. PPPP_FOE_SHOTS=<dir> writes each screen and battle as JSON.
func TestBattleFoe(t *testing.T) {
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
		code := string(rom[0xAC:0xB0])
		g, cb2 := gameOf[code], overworldCB2[fmt.Sprintf("%s%d", code, rom[0xBC])]
		if g == "" || cb2 == 0 {
			continue
		}
		if em, ok := saveIsEmerald(sav); !ok || em != (g == gen3.Emerald) {
			continue
		}
		ran++
		n, ok := gen3.ReadNames(rom)
		if !ok {
			t.Fatal("no names")
		}
		t.Run(filepath.Base(path)+"/wild", func(t *testing.T) {
			b := foeBattle(t, rom, sav, g, cb2, [4]int16{0, 16, 13, 11}, nil, func(f int) uint16 {
				return map[bool]uint16{true: KeyLeft, false: KeyRight}[f/32%2 == 0]
			})
			foe := checkFoe(t, b, n)
			if dex := gen3.NationalDex(foe.Species); !b.Wild || dex != 265 && dex != 261 && dex != 263 || foe.Info.Level > 3 {
				t.Fatalf("%+v (dex %d) is no Route 101 Pokémon", foe, dex)
			}
		})
		if g != gen3.Emerald {
			continue // ponytail: Calvin's flag address is Emerald's; the wild battle covers R/S's reads
		}
		t.Run(filepath.Base(path)+"/trainer", func(t *testing.T) {
			b := foeBattle(t, rom, sav, g, cb2, [4]int16{0, 17, 33, 17}, func(k *Core) {
				sb1 := binary.LittleEndian.Uint32(k.Peek(0x03005D8C, 4))
				at := sb1 + 0x1270 + (0x500+318)/8
				k.Poke(at, []byte{k.Peek(at, 1)[0] &^ (1 << ((0x500 + 318) % 8))})
			}, func(int) uint16 { return KeyUp })
			if foe := checkFoe(t, b, n); b.Wild || foe.Info.Level < 2 {
				t.Fatalf("trainer battle %+v", b)
			}
		})
	}
	if ran == 0 {
		t.Skip("no ROM in $PPPP_TEST_ROMS with a <rom>.sav of its game")
	}
}

// foeBattle continues sav moved to at (group, num, x, y), runs prep once in the overworld, then
// holds walk(frame) while the overworld runs and taps A through dialogue and the battle's opening
// until ReadBattle sees a battle at the choosing point.
func foeBattle(t *testing.T, rom, sav []byte, g gen3.Game, cb2 uint32, at [4]int16, prep func(*Core), walk func(int) uint16) gen3.Battle {
	t.Helper()
	sav = slices.Clone(sav)
	if err := gen3.MoveSave(sav, int8(at[0]), int8(at[1]), at[2], at[3]); err != nil {
		t.Fatal(err)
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
	read := func(addr, n uint32) []byte { return k.Peek(addr, n) }
	overworld := func() bool { return binary.LittleEndian.Uint32(k.Peek(mainAt[g]+4, 4))&^1 == cb2 }
	for f := 0; !overworld(); f++ {
		if f == 5000 {
			t.Fatal("no overworld after 5000 frames")
		}
		k.SetKeys(map[bool]uint16{true: KeyA}[f%30 < 3])
		k.RunFrame()
	}
	k.SetKeys(0)
	for range 120 { // the map fades in
		k.RunFrame()
	}
	if prep != nil {
		prep(k)
	}
	inBattleAt := mainAt[g] + 0x43D // gMain.inBattle (bit 1): R/S +0x43D, Emerald +0x439
	if g == gen3.Emerald {
		inBattleAt = mainAt[g] + 0x439
	}
	for f := 0; ; f++ {
		if f == 20000 {
			t.Fatal("no battle after 20000 frames")
		}
		switch inBattle := k.Peek(inBattleAt, 1)[0]&2 != 0; {
		case !inBattle && f < 2000 && f%120 < 100:
			k.SetKeys(walk(f))
		default: // a trainer's lines, then the battle's opening
			k.SetKeys(map[bool]uint16{true: KeyA}[f%40 < 2])
		}
		k.RunFrame()
		if b, ok := gen3.ReadBattle(g, read); ok && b.On {
			k.SetKeys(0)
			if dir := os.Getenv("PPPP_FOE_SHOTS"); dir != "" {
				for range 30 {
					k.RunFrame()
				}
				kind := map[bool]string{true: "wild", false: "trainer"}[b.Wild]
				if pic, err := Still(k.Pixels()); err == nil {
					_ = os.WriteFile(filepath.Join(dir, fmt.Sprintf("battle-%s-%s.png", g, kind)), pic, 0o644)
				}
				j, _ := json.Marshal(b)
				_ = os.WriteFile(filepath.Join(dir, fmt.Sprintf("battle-%s-%s.json", g, kind)), j, 0o644)
			}
			foeFalls(t, k, g, b, inBattleAt)
			return b
		}
	}
}

// foeFalls attacks with the first move, made Tackle (A through every menu and text), until the battle's first foe is down: followed
// outside the choosing point, its HP must be seen at 0 while the battle is still on, never rising.
func foeFalls(t *testing.T, k *Core, g gen3.Game, b gen3.Battle, inBattleAt uint32) {
	t.Helper()
	i := slices.IndexFunc(b.Mons, func(m gen3.BattleMon) bool { return m.Foe })
	if i < 0 {
		t.Fatalf("battle %+v: no foe", b)
	}
	mine := uint32(0x02024A68 + 0x18) // gBattleMons[0]: moves +0x0C, PP +0x24
	if g == gen3.Emerald {
		mine = 0x0202406C + 0x18
	}
	t.Logf("first move %d", b.Mons[0].Moves[0])
	k.Poke(mine+0x0C, []byte{33, 0})
	k.Poke(mine+0x24, []byte{35})
	hps := []uint16{b.Mons[i].Info.HP}
	for f := 0; f < 20000 && k.Peek(inBattleAt, 1)[0]&2 != 0; f++ {
		k.SetKeys(map[bool]uint16{true: KeyA}[f%40 < 2])
		k.RunFrame()
		if v, ok := gen3.ReadBattleVitals(g, k.Peek); ok && f%15 == 0 { // the worker's 250 ms
			b = b.Follow(v)
			if hp := b.Mons[i].Info.HP; hp != hps[len(hps)-1] {
				hps = append(hps, hp)
			}
			if b.Mons[i].Info.HP == 0 {
				t.Logf("the foe's HP: %v", hps)
				if !slices.IsSortedFunc(hps, func(a, b uint16) int { return int(b) - int(a) }) {
					t.Errorf("the foe's HP rose: %v", hps)
				}
				return
			}
		}
	}
	t.Errorf("the battle ended with the foe's HP never at 0: %v", hps)
}

// checkFoe finds the first foe and checks its battle_struct against the cartridge: stats, HP, moves
// with their PP, an ability, IVs with the egg bit clear.
func checkFoe(t *testing.T, b gen3.Battle, n gen3.Names) gen3.BattleMon {
	t.Helper()
	i := slices.IndexFunc(b.Mons, func(m gen3.BattleMon) bool { return m.Foe })
	if i < 0 {
		t.Fatalf("battle %+v: no foe", b)
	}
	foe := b.Mons[i]
	in := foe.Info
	if in.Level == 0 || in.HP == 0 || in.HP > in.MaxHP || in.IVs>>30&1 != 0 || in.Status != 0 || foe.Moves[0] == 0 {
		t.Fatalf("foe %+v", foe)
	}
	for j, s := range in.Stats {
		if s == 0 || s > 5*uint16(in.Level)+20 {
			t.Errorf("stat %d = %d at Lv %d", j, s, in.Level)
		}
	}
	for j, m := range foe.Moves {
		if m != 0 && (int(m) >= len(n.Moves) || in.PP[j] == 0 || in.PP[j] > n.Moves[m].PP) {
			t.Errorf("move %d: %d with %d PP", j, m, in.PP[j])
		}
	}
	if in.Ability == 0 || int(in.Ability) >= len(n.Abilities) {
		t.Errorf("ability %d", in.Ability)
	}
	t.Logf("%s (Lv %d) %+v, moves %v, ability %s", n.Species[foe.Species], in.Level, in, foe.Moves, n.Abilities[in.Ability])
	return foe
}
