package guide

import (
	"fmt"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// BattleAdvice is the /ws/live message for a Rookie in a battle: how each of their moves works on
// each foe and, in a wild battle with one foe, whether to catch it. Off ({"t":"battle","on":false})
// clears the panel.
type BattleAdvice struct {
	T      string  `json:"t"`
	On     bool    `json:"on"`
	Foes   []Foe   `json:"foes,omitempty"`   // who the player is fighting
	Mons   []Fight `json:"mons,omitempty"`   // one per player battler
	Double bool    `json:"double,omitempty"` // more than one foe: rows name the foe
	Catch  string  `json:"catch,omitempty"`
}

// Foe is an opponent: its name and its one or two types.
type Foe struct {
	Name  string   `json:"name"`
	Types []string `json:"types"`
}

type Fight struct {
	Name  string `json:"name"`
	Moves []Hit  `json:"moves"`
}

// Hit is one move against one foe: a single battle has one foe, a double up to two.
type Hit struct {
	Move  string  `json:"move"`
	Foe   string  `json:"foe"`
	Type  string  `json:"type"` // the move's type
	Mult  float64 `json:"mult"` // 0, 0.25, 0.5, 1, 2, 4; -1 for a move without power
	Label string  `json:"label"`
	Best  bool    `json:"best,omitempty"` // the hardest hit of this Pokémon's moves (power × mult)
}

// types are the Gen 3 type names by id (9 is the unused ??? type).
var types = [...]string{"Normal", "Fighting", "Flying", "Poison", "Ground", "Rock", "Bug", "Ghost", "Steel", "???",
	"Fire", "Water", "Grass", "Electric", "Psychic", "Ice", "Dragon", "Dark"}

func typeName(t uint8) string {
	if int(t) < len(types) {
		return types[t]
	}
	return ""
}

func foeTypes(m gen3.BattleMon) []string {
	if m.Types[1] == m.Types[0] {
		return []string{typeName(m.Types[0])}
	}
	return []string{typeName(m.Types[0]), typeName(m.Types[1])}
}

// Advice works out the battle advice for b; owned is the Pokédex's owned bits (bit n-1 = national
// dex n), n the run's cartridge names.
func Advice(b gen3.Battle, owned [52]byte, n gen3.Names) BattleAdvice {
	a := BattleAdvice{T: "battle", On: b.On}
	if !b.On {
		return a
	}
	species := func(sp uint16) string {
		if int(sp) < len(n.Species) {
			return n.Species[sp]
		}
		return ""
	}
	var foes []gen3.BattleMon
	for _, m := range b.Mons {
		if m.Foe {
			foes = append(foes, m)
			a.Foes = append(a.Foes, Foe{Name: species(m.Species), Types: foeTypes(m)})
		}
	}
	for _, m := range b.Mons {
		if m.Foe {
			continue
		}
		f := Fight{Name: species(m.Species), Moves: []Hit{}}
		best, bestAt := 0.0, -1
		for _, id := range m.Moves {
			if id == 0 || int(id) >= len(n.Moves) {
				continue
			}
			mv := n.Moves[id]
			for _, foe := range foes {
				h := Hit{Move: mv.Name, Foe: species(foe.Species), Type: typeName(mv.Type), Mult: -1}
				if mv.Power > 0 {
					h.Mult = gen3.Effect(mv.Type, foe.Types)
					if mv.Power == 1 && h.Mult != 0 { // fixed damage (Seismic Toss, Dragon Rage, OHKO): only an immunity counts
						h.Mult = 1
					}
					h.Label = label(h.Mult)
					// ponytail: fixed damage counts as power 1, so it is never the pick next to a real attack.
					if score := float64(mv.Power) * h.Mult; score > best {
						best, bestAt = score, len(f.Moves)
					}
				}
				f.Moves = append(f.Moves, h)
			}
		}
		if bestAt >= 0 {
			f.Moves[bestAt].Best = true
		}
		a.Mons = append(a.Mons, f)
	}
	if b.Wild && len(foes) == 1 {
		if d := gen3.NationalDex(foes[0].Species); d > 0 && owned[(d-1)/8]>>((d-1)%8)&1 == 0 {
			a.Catch = fmt.Sprintf("%s isn't in your Pokédex yet. Weaken it, then throw a Poké Ball.", species(foes[0].Species))
		}
	}
	a.Double = len(foes) > 1
	if len(a.Mons) == 0 && a.Catch == "" { // a Safari battle with nothing to catch: no empty panel
		return BattleAdvice{T: "battle"}
	}
	return a
}

func label(mult float64) string {
	switch {
	case mult == 0:
		return "No effect"
	case mult < 1:
		return "Not very effective"
	case mult == 2:
		return "Super effective ×2"
	case mult == 4:
		return "Super effective ×4"
	}
	return ""
}
