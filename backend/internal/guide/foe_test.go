package guide

import (
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

func TestFoes(t *testing.T) {
	n := gen3.Names{Species: make([]string, 412), Moves: make([]gen3.Move, 355), Gender: make([]uint8, 412),
		Items: map[uint16]string{139: "Oran Berry"}, Abilities: make([]string, 78)}
	n.Species[286], n.Gender[286] = "Poochyena", 127
	n.Abilities[50] = "Run Away"
	n.Moves[33] = gen3.Move{Name: "Tackle", Type: gen3.TypeNormal, Power: 35, Accuracy: 95, PP: 35}
	n.Moves[336] = gen3.Move{Name: "Howl", Type: gen3.TypeNormal, PP: 40}
	poochyena := gen3.BattleMon{Foe: true, Species: 286, Types: [2]uint8{gen3.TypeDark, gen3.TypeDark}, Moves: [4]uint16{33, 336},
		PID: 13 + 25*8, // Jolly; low byte 213 ≥ 127: male
		Info: gen3.FoeInfo{Level: 3, HP: 9, MaxHP: 12, Stats: [5]uint16{8, 7, 9, 6, 5},
			IVs: 21 | 28<<5 | 9<<10 | 28<<15 | 14<<20 | 12<<25, Ability: 50, PP: [4]uint8{30, 40}, PPBonuses: 0b0100, Item: 139, Status: 1 << 7}}
	mine := gen3.BattleMon{Species: 283, Moves: [4]uint16{33}, PID: 77}
	c := Foes(gen3.Battle{On: true, Wild: true, Mons: []gen3.BattleMon{mine, poochyena}}, n)
	if !c.On || !c.Wild || len(c.Foes) != 1 || len(c.Out) != 1 || c.Out[0] != 77 {
		t.Fatalf("card = %+v", c)
	}
	f := c.Foes[0]
	// IVs 21 28 9 28 14 12 = 112 of 186: 60 %, two stars. Hidden Power: type bits 1,0,1,0,0,0 = 5
	// → 15×5/63+1 = 2 (Flying); power bits 0,0,0,0,1,0 = 16 → 40×16/63+30 = 40.
	if f.Dex != 261 || f.Name != "Poochyena" || f.Gender != "♂" || f.Level != 3 || f.Types[0] != "Dark" || len(f.Types) != 1 ||
		f.Item != "Oran Berry" || f.HP != 9 || f.MaxHP != 12 || f.Status != "PSN" || f.Stats != [6]int{12, 8, 7, 9, 6, 5} ||
		f.IVs != [6]int{21, 28, 9, 28, 14, 12} || f.IVTotal != 112 || f.Stars != 2 || f.Ability != "Run Away" ||
		f.Nature != (Nature{"Jolly", "Spe", "SpA"}) || f.Hidden != (Hidden{"Flying", 40}) {
		t.Errorf("foe = %+v", f)
	}
	want := []FoeMove{{"Tackle", "Normal", "physical", 35, 95, 30, 35}, {"Howl", "Normal", "status", 0, 0, 40, 48}}
	if len(f.Moves) != 2 || f.Moves[0] != want[0] || f.Moves[1] != want[1] {
		t.Errorf("moves = %+v", f.Moves)
	}
	// A neutral nature, a female, all IVs 31 (Hidden Power Dark 70), and a double's two foes.
	poochyena.PID, poochyena.Info.IVs, poochyena.Info.Status = 6, 1<<30-1, 0
	c = Foes(gen3.Battle{On: true, Mons: []gen3.BattleMon{poochyena, poochyena}}, n)
	if f := c.Foes[0]; len(c.Foes) != 2 || c.Wild || f.Gender != "♀" || f.Nature != (Nature{Name: "Docile"}) || f.Stars != 3 ||
		f.Hidden != (Hidden{"Dark", 70}) || f.Status != "" {
		t.Errorf("double = %+v", c)
	}
	if c := Foes(gen3.Battle{}, n); c.On || c.T != "foe" {
		t.Errorf("off = %+v", c)
	}
}

func TestFoeDexBadge(t *testing.T) {
	var owned [52]byte
	// Own Pikachu (25) — same family as Pichu (172) and Raichu (26).
	owned[(25-1)/8] |= 1 << ((25 - 1) % 8)
	if got := FoeDexBadge(26, owned, false, true); got != "dupe" {
		t.Errorf("nuzlocke dupe = %q, want dupe", got)
	}
	if got := FoeDexBadge(26, owned, false, false); got != "team-new" {
		t.Errorf("team-new = %q, want team-new", got)
	}
	if got := FoeDexBadge(26, owned, true, false); got != "new" {
		t.Errorf("new = %q, want new", got)
	}
	if got := FoeDexBadge(25, owned, true, false); got != "caught" {
		t.Errorf("caught = %q, want caught", got)
	}
	if got := FoeDexBadge(0, owned, false, false); got != "" {
		t.Errorf("invalid = %q, want empty", got)
	}
}
