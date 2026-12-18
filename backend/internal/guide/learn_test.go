package guide

import (
	"slices"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

func TestBuildMoveLearn(t *testing.T) {
	names := gen3.Names{
		Species: make([]string, 300),
		Types:   make([][2]uint8, 300),
		Moves:   make([]gen3.Move, 360),
	}
	names.Species[285] = "Swampert"
	names.Types[285] = [2]uint8{gen3.TypeWater, gen3.TypeGround}
	names.Moves[33] = gen3.Move{Name: "Tackle", Type: gen3.TypeNormal, Power: 35, Accuracy: 95, PP: 35, Description: "A full-body charge attack."}
	names.Moves[45] = gen3.Move{Name: "Growl", Type: gen3.TypeNormal, Power: 0, Accuracy: 100, PP: 40, Description: "Reduces the foe's ATTACK."}
	names.Moves[55] = gen3.Move{Name: "Water Gun", Type: gen3.TypeWater, Power: 40, Accuracy: 100, PP: 25, Description: "Squirts water to attack the foe."}
	names.Moves[341] = gen3.Move{Name: "Mud Shot", Type: gen3.TypeGround, Power: 55, Accuracy: 95, PP: 15, Description: "Hurls mud at the foe and reduces SPEED."}
	names.Moves[89] = gen3.Move{Name: "Earthquake", Type: gen3.TypeGround, Power: 100, Accuracy: 100, PP: 10, Description: "A powerful quake, but has no effect on flying foes."}

	// Off state returns On: false
	if c := BuildMoveLearn(gen3.MoveLearn{}, names); c.On || c.T != "learn" {
		t.Fatalf("off = %+v", c)
	}

	// Choosing with custom nick, dual type, PP Up on slot 2
	ml := gen3.MoveLearn{
		On:      true,
		Phase:   "choosing",
		NewMove: 89,
		Cursor:  3,
		Mon: gen3.LearnMon{
			Species:   285,
			Dex:       260,
			Nick:      "SWAMPY",
			Level:     42,
			Moves:     [4]uint16{33, 45, 55, 341},
			PP:        [4]uint8{30, 40, 28, 12},
			PPBonuses: 0b010000, // 1 PP Up on slot 2 (Water Gun: 25 -> 30)
		},
	}
	c := BuildMoveLearn(ml, names)
	if !c.On || c.Phase != "choosing" || c.Cursor != 3 {
		t.Fatalf("header = %+v", c)
	}
	if c.Mon == nil || c.Mon.Species != "Swampert" || c.Mon.Nick != "SWAMPY" || c.Mon.Level != 42 || !slices.Equal(c.Mon.Types, []string{"Water", "Ground"}) {
		t.Fatalf("mon = %+v", c.Mon)
	}
	if c.NewMove == nil || c.NewMove.Name != "Earthquake" || c.NewMove.Category != "physical" || !c.NewMove.STAB || c.NewMove.Power != 100 || c.NewMove.MaxPP != 10 {
		t.Fatalf("newMove = %+v", c.NewMove)
	}
	if len(c.Moves) != 4 {
		t.Fatalf("moves len = %d", len(c.Moves))
	}
	// Tackle: physical, no STAB
	if c.Moves[0].Category != "physical" || c.Moves[0].STAB {
		t.Errorf("tackle = %+v", c.Moves[0])
	}
	// Growl: status, never STAB
	if c.Moves[1].Category != "status" || c.Moves[1].STAB {
		t.Errorf("growl = %+v", c.Moves[1])
	}
	// Water Gun: special, STAB, 1 PP Up -> MaxPP 30
	if c.Moves[2].Category != "special" || !c.Moves[2].STAB || c.Moves[2].PP != 28 || c.Moves[2].MaxPP != 30 {
		t.Errorf("water gun = %+v", c.Moves[2])
	}
	// Mud Shot: physical (Ground in Gen 3), STAB
	if c.Moves[3].Category != "physical" || !c.Moves[3].STAB {
		t.Errorf("mud shot = %+v", c.Moves[3])
	}

	// Un-nicknamed (ALL CAPS species name) omits Nick
	ml.Mon.Nick = "SWAMPERT"
	c = BuildMoveLearn(ml, names)
	if c.Mon.Nick != "" {
		t.Errorf("un-nicknamed nick = %q, want empty", c.Mon.Nick)
	}
}
