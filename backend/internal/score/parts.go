package score

import (
	"math/bits"
	"slices"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Tier is a species' rank and what it is worth: v2's Power Rating (PowerRating.java), over the 386.
type Tier struct {
	Letter string `json:"tier"`
	Pts    int    `json:"-"`
}

var tierPts = map[string]int{"S+": 100, "M": 100, "S": 85, "A": 70, "B": 45, "C": 30, "D": 20, "E": 10, "F": 5}

var (
	titans    = []uint16{150, 249, 250, 382, 383, 384}                          // S+: Mewtwo, Lugia, Ho-Oh, Kyogre, Groudon, Rayquaza
	mythicals = []uint16{151, 251, 385, 386}                                    // M: Mew, Celebi, Jirachi, Deoxys
	legends   = []uint16{144, 145, 146, 243, 244, 245, 377, 378, 379, 380, 381} // S: the birds, the beasts, the Regis, Latias, Latios
)

// adjusted moves the few species whose base-stat total misjudges them in play.
var adjusted = map[uint16]string{
	289: "B", // Slaking: 670, but Truant has it act every other turn
	184: "B", // Azumarill: 420, but Huge Power doubles its Attack
	308: "B", // Medicham: 410, but Pure Power doubles its Attack
	292: "C", // Shedinja: 236, but Wonder Guard walls whatever cannot hit it super effectively
}

// Tiers is each National Dex species' tier, by dex number (0 unused).
type Tiers [387]Tier

// NewTiers ranks species by their base-stat totals (gen3.BaseTotals, index = dex). A total of 0 (no
// cartridge read yet) counts F; the legends are theirs whatever the totals.
func NewTiers(bst [387]int) Tiers {
	var t Tiers
	for dex := uint16(1); dex <= 386; dex++ {
		b := bst[dex]
		l := "F"
		switch {
		case slices.Contains(titans, dex):
			l = "S+"
		case slices.Contains(mythicals, dex):
			l = "M"
		case slices.Contains(legends, dex):
			l = "S"
		case adjusted[dex] != "":
			l = adjusted[dex]
		case b >= 525:
			l = "A"
		case b >= 480:
			l = "B"
		case b >= 420:
			l = "C"
		case b >= 340:
			l = "D"
		case b >= 300:
			l = "E"
		}
		t[dex] = Tier{l, tierPts[l]}
	}
	return t
}

// Of is dex's tier; an unknown species is F.
func (t *Tiers) Of(dex uint16) Tier {
	if dex == 0 || dex > 386 {
		return Tier{"F", 5}
	}
	return t[dex]
}

// Legendary is S+, M or S.
func (t *Tiers) Legendary(dex uint16) bool {
	l := t.Of(dex).Letter
	return l == "S+" || l == "M" || l == "S"
}

// Parts is a Trainer Score, part by part (spec "Trainer Score"); each is kept at its best.
type Parts struct {
	Story    int `json:"story"`    // 200
	Pokedex  int `json:"pokedex"`  // 400
	Team     int `json:"team"`     // 150
	KeyItems int `json:"keyItems"` // 100
	Side     int `json:"side"`     // 100
	Rarities int `json:"rarities"` // 50
}

func (p Parts) Total() int { return p.Story + p.Pokedex + p.Team + p.KeyItems + p.Side + p.Rarities }

// Best is each part at the better of p and q.
func (p Parts) Best(q Parts) Parts {
	return Parts{max(p.Story, q.Story), max(p.Pokedex, q.Pokedex), max(p.Team, q.Team),
		max(p.KeyItems, q.KeyItems), max(p.Side, q.Side), max(p.Rarities, q.Rarities)}
}

func has(set [52]byte, dex uint16) bool { return dex >= 1 && set[(dex-1)/8]>>((dex-1)%8)&1 == 1 }

// Of is the Score's parts as one read of a game of g shows them; planted: the Pib ever planted a
// berry (the ledger knows, the game does not). Integer maths, each part rounded down (v2).
func Of(s gen3.Snapshot, g gen3.Game, t *Tiers, planted bool) Parts {
	var p Parts
	p.Story = 15 * bits.OnesCount8(s.Badges)
	if s.GameClear {
		p.Story += 50
	}
	if s.NationalDex {
		p.Story += 30
	}

	// Pokédex: each Hoenn species weighs its tier; caught counts 9, seen (caught included) 1.
	num, den := 0, 0
	for _, d := range gen3.HoennDex {
		pts := t.Of(d).Pts
		if t.Of(d).Letter != "M" {
			den += 10 * pts
		}
		if has(s.Owned, d) {
			num += 9 * pts
		}
		if has(s.Seen, d) || has(s.Owned, d) {
			num += pts
		}
	}
	p.Pokedex = min(400, 400*num/den)

	// Team: the party's best six by tier × level, against six level-100 Titans.
	var team []int
	for _, m := range s.Party {
		if !m.Egg {
			team = append(team, t.Of(m.Dex).Pts*int(m.Level))
		}
	}
	slices.SortFunc(team, func(a, b int) int { return b - a })
	sum := 0
	for _, v := range team[:min(6, len(team))] {
		sum += v
	}
	p.Team = min(150, sum*150/60_000)

	list := gen3.KeyItems(g)
	held := map[uint16]bool{}
	for _, id := range s.KeyItems {
		if slices.Contains(list, id) {
			held[id] = true
		}
	}
	p.KeyItems = 6 * bits.OnesCount8(s.HMs)
	if len(list) > 0 {
		p.KeyItems += 52 * len(held) / len(list)
	}

	tower := 0
	switch best := max(s.Tower[0], s.Tower[1]); {
	case best >= 49:
		tower = 30
	case best >= 21:
		tower = 20
	case best >= 7:
		tower = 10
	}
	if g == gen3.Emerald { // the Frontier counts through the same slot
		tower = max(tower, min(30, 10*bits.OnesCount16(s.Symbols)))
	}
	p.Side = min(50, 2*s.Contest) + tower
	if s.SecretBase {
		p.Side += 10
	}
	if planted {
		p.Side += 10
	}

	legendary := 0
	for d := uint16(1); d <= 386; d++ {
		if has(s.Held, d) && t.Legendary(d) {
			legendary++
		}
	}
	p.Rarities = min(30, 10*len(s.Shinies)) + min(20, 2*legendary)
	return p
}

// FullDex is the Hoenn Dex caught as the game's diploma counts it: its 200 species, Jirachi and
// Deoxys not needed.
func FullDex(s gen3.Snapshot) bool {
	for _, d := range gen3.HoennDex[:200] {
		if !has(s.Owned, d) {
			return false
		}
	}
	return true
}

var titles = []struct {
	floor        int
	name, grade  string
	hof, fullDex bool
}{
	{920, "Pokémon Master", "S+", true, true},
	{800, "Sky Pillar Legend", "S", true, false},
	{600, "Champion", "A", true, false},
	{450, "Elite Four", "B", false, false},
	{300, "Gym Leader", "C", false, false},
	{200, "Ace Trainer", "D", false, false},
	{100, "Bug Catcher", "E", false, false},
	{0, "Youngster", "F", false, false},
}

// Title is the highest title a total reaches whose requirements are met: Champion and above need
// the Hall of Fame, Pokémon Master the Hoenn Dex too.
func Title(total int, hof, fullDex bool) (name, grade string) {
	for _, t := range titles {
		if total >= t.floor && (hof || !t.hof) && (fullDex || !t.fullDex) {
			return t.name, t.grade
		}
	}
	return "Youngster", "F"
}
