package guide

import (
	"strings"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// LearnCard is the /ws/live message for the Move Learning companion card on /play.
// Off ({"t":"learn","on":false}) closes the card and brings BattleFoe or HereCard back.
type LearnCard struct {
	T       string          `json:"t"`
	On      bool            `json:"on"`
	Phase   string          `json:"phase,omitempty"` // "asking" | "choosing"
	Cursor  int             `json:"cursor"`          // 0..3 known move, 4 incoming move, -1 asking
	Mon     *LearnMonInfo   `json:"mon,omitempty"`
	NewMove *LearnMoveInfo  `json:"newMove,omitempty"`
	Moves   []LearnMoveInfo `json:"moves,omitempty"`
}

// LearnMonInfo is the Pokémon learning a move.
type LearnMonInfo struct {
	Dex     int      `json:"dex"`
	Species string   `json:"species"`
	Nick    string   `json:"nick,omitempty"` // omitted when equal (case-insensitively) to Species
	Level   int      `json:"level"`
	Types   []string `json:"types"`
}

// LearnMoveInfo is one move shown on the Move Learning card (either incoming or known).
type LearnMoveInfo struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Category    string `json:"category"` // "physical", "special", "status"
	Power       int    `json:"power"`
	Accuracy    int    `json:"accuracy"`
	PP          int    `json:"pp"`
	MaxPP       int    `json:"maxPp"`
	STAB        bool   `json:"stab,omitempty"`
	Description string `json:"description,omitempty"`
}

// BuildMoveLearn builds a LearnCard from a live gen3.MoveLearn read and cartridge names n.
func BuildMoveLearn(l gen3.MoveLearn, n gen3.Names) LearnCard {
	c := LearnCard{T: "learn", Cursor: -1}
	if !l.On || l.NewMove == 0 || int(l.NewMove) >= len(n.Moves) || l.Mon.Species == 0 || int(l.Mon.Species) >= len(n.Species) {
		return c
	}
	species := n.Species[l.Mon.Species]
	var spTypes [2]uint8
	var typeList []string
	if int(l.Mon.Species) < len(n.Types) {
		spTypes = n.Types[l.Mon.Species]
		typeList = []string{typeName(spTypes[0])}
		if spTypes[1] != spTypes[0] {
			typeList = append(typeList, typeName(spTypes[1]))
		}
	}
	isSTAB := func(mv gen3.Move) bool {
		if mv.Power == 0 || mv.Type == gen3.TypeMystery || len(typeList) == 0 {
			return false
		}
		return mv.Type == spTypes[0] || mv.Type == spTypes[1]
	}

	nick := strings.TrimSpace(l.Mon.Nick)
	if strings.EqualFold(nick, species) {
		nick = ""
	}
	mon := &LearnMonInfo{
		Dex:     int(l.Mon.Dex),
		Species: species,
		Nick:    nick,
		Level:   int(l.Mon.Level),
		Types:   typeList,
	}

	nm := n.Moves[l.NewMove]
	newMove := &LearnMoveInfo{
		ID:          int(l.NewMove),
		Name:        nm.Name,
		Type:        typeName(nm.Type),
		Category:    gen3.MoveCategory(nm.Type, nm.Power),
		Power:       int(nm.Power),
		Accuracy:    int(nm.Accuracy),
		PP:          int(nm.PP),
		MaxPP:       int(nm.PP),
		STAB:        isSTAB(nm),
		Description: nm.Description,
	}

	moves := make([]LearnMoveInfo, 0, 4)
	for j, id := range l.Mon.Moves {
		if id == 0 || int(id) >= len(n.Moves) {
			continue
		}
		mv := n.Moves[id]
		ups := int(l.Mon.PPBonuses >> (2 * j) & 3)
		maxPP := int(mv.PP) + int(mv.PP)*20*ups/100
		moves = append(moves, LearnMoveInfo{
			ID:          int(id),
			Name:        mv.Name,
			Type:        typeName(mv.Type),
			Category:    gen3.MoveCategory(mv.Type, mv.Power),
			Power:       int(mv.Power),
			Accuracy:    int(mv.Accuracy),
			PP:          int(l.Mon.PP[j]),
			MaxPP:       maxPP,
			STAB:        isSTAB(mv),
			Description: mv.Description,
		})
	}

	c.On = true
	c.Phase = l.Phase
	c.Cursor = int(l.Cursor)
	c.Mon = mon
	c.NewMove = newMove
	c.Moves = moves
	return c
}
