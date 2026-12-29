package guide

import "github.com/tomassirio/PPPPv3/backend/internal/gen3"

// FoeCard is the /ws/live message for the foe card on /play: every Pib in a wild or trainer battle
// (never a link battle) sees the Pokémon they are fighting. Off ({"t":"foe","on":false}) brings the
// Here card back.
type FoeCard struct {
	T     string    `json:"t"`
	On    bool      `json:"on"`
	Wild  bool      `json:"wild,omitempty"`
	Wally bool      `json:"wally,omitempty"` // his tutorial: he fights, not the Pib
	Foes  []FoeInfo `json:"foes,omitempty"`
	Crit  gen3.Crit `json:"crit,omitzero"` // on a foe or one of the Pib's own
	Out   []uint32  `json:"out,omitempty"` // the personality of each of the Pib's own in the battle
}

// FoeInfo is one foe, or one of the player's own (Own), as the card shows it.
type FoeInfo struct {
	PID        uint32    `json:"personality"`
	Dex        int       `json:"dex"` // national Pokédex number: the sprite and the tier
	Name       string    `json:"name"`
	Gender     string    `json:"gender,omitempty"` // "♂", "♀" or "" (genderless)
	Level      int       `json:"level"`
	Tier       string    `json:"tier,omitempty"` // the Power Rating letter (score's tiers); app fills it
	Types      []string  `json:"types"`
	Shiny      bool      `json:"shiny,omitempty"`
	Item       string    `json:"item,omitempty"`
	HP         int       `json:"hp"`
	MaxHP      int       `json:"maxHp"`
	Status     string    `json:"status,omitempty"` // SLP, PSN, BRN, FRZ, PAR
	Stats      [6]int    `json:"stats"`            // HP, Attack, Defense, Speed, Sp. Atk, Sp. Def
	IVs        [6]int    `json:"ivs"`              // the same order
	IVTotal    int       `json:"ivTotal"`          // of 186
	Stars      int       `json:"stars"`            // 0-3: the IV total at 35, 55, 75 % (PPPPv2's cut)
	Nature     Nature    `json:"nature"`
	Ability    string    `json:"ability"`
	Hidden     Hidden    `json:"hiddenPower"`
	Moves      []FoeMove `json:"moves"`
	Friendship *int      `json:"friendship,omitempty"` // 0-255, the player's own only
	DexBadge   string    `json:"dexBadge,omitempty"`   // wild only: "dupe", "team-new", "new", "caught"
}

// Nature is the personality's nature and the stats it raises and lowers ("" for a neutral one).
type Nature struct {
	Name string `json:"name"`
	Up   string `json:"up,omitempty"`
	Down string `json:"down,omitempty"`
}

// Hidden is Hidden Power's type and power from the IVs.
type Hidden struct {
	Type  string `json:"type"`
	Power int    `json:"power"`
}

// FoeMove is one of the foe's moves: power 0 is a status move, 1 a variable one (the game's own
// marker); accuracy 0 never misses.
type FoeMove struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Category string `json:"category,omitempty"` // "physical", "special", "status"
	Power    int    `json:"power"`
	Accuracy int    `json:"accuracy"`
	PP       int    `json:"pp"`
	MaxPP    int    `json:"maxPp"`
}

// FoeDexBadge returns the wild-encounter Pokédex / Nuzlocke badge for National Dex number dex:
// "dupe" for an active Nuzlocke run that already owns any stage in dex's evolution family,
// "team-new" when nobody on the Pib's side has caught dex yet, "new" when this Pib has not caught
// dex yet, and "caught" otherwise. Returns "" for invalid dex numbers.
func FoeDexBadge(dex uint16, owned [52]byte, sideCaught, nuzlocke bool) string {
	if dex == 0 || dex > 386 {
		return ""
	}
	own := func(d uint16) bool { return owned[(d-1)/8]>>((d-1)%8)&1 == 1 }
	if nuzlocke {
		if fam := gen3.Family(dex); fam != 0 {
			for d := uint16(1); d <= 386; d++ {
				if gen3.Family(d) == fam && own(d) {
					return "dupe"
				}
			}
		}
	}
	if !sideCaught {
		return "team-new"
	}
	if !own(dex) {
		return "new"
	}
	return "caught"
}

// natures by personality % 25 (gNatureNames); nature n raises stat n/5 and lowers n%5 of
// Attack, Defense, Speed, Sp. Atk, Sp. Def (gNatureStatTable), neutral when the two are the same.
var natures = [...]string{"Hardy", "Lonely", "Brave", "Adamant", "Naughty", "Bold", "Docile", "Relaxed", "Impish", "Lax",
	"Timid", "Hasty", "Serious", "Jolly", "Naive", "Modest", "Mild", "Quiet", "Bashful", "Rash",
	"Calm", "Gentle", "Sassy", "Careful", "Quirky"}

var natureStats = [...]string{"Atk", "Def", "Spe", "SpA", "SpD"}

// Foes works out the foe card for b with the cartridge's names n.
func Foes(b gen3.Battle, n gen3.Names) FoeCard {
	c := FoeCard{T: "foe"}
	if !b.On {
		return c
	}
	c.Crit = b.Crit
	for _, m := range b.Mons {
		if m.Foe {
			c.Foes = append(c.Foes, foeInfo(m, n))
		} else {
			c.Out = append(c.Out, m.PID)
		}
	}
	c.On, c.Wild, c.Wally = len(c.Foes) > 0, b.Wild, b.Tutorial
	return c
}

// Own is the player's own party as the same card shows it (gen3.ReadPartyDetails).
func Own(party []gen3.BattleMon, n gen3.Names) []FoeInfo {
	out := make([]FoeInfo, 0, len(party))
	for _, m := range party {
		f, fr := foeInfo(m, n), int(m.Info.Friendship)
		f.Friendship = &fr
		out = append(out, f)
	}
	return out
}

func foeInfo(m gen3.BattleMon, n gen3.Names) FoeInfo {
	at := func(list []string, i int) string {
		if i < len(list) {
			return list[i]
		}
		return ""
	}
	in := m.Info
	f := FoeInfo{PID: m.PID, Dex: int(gen3.NationalDex(m.Species)), Name: at(n.Species, int(m.Species)), Level: int(in.Level),
		Types: foeTypes(m), Shiny: m.Shiny, Item: n.Items[in.Item], HP: int(in.HP), MaxHP: int(in.MaxHP),
		Status: gen3.StatusName(in.Status), Ability: at(n.Abilities, int(in.Ability)), Moves: []FoeMove{}}
	if int(m.Species) < len(n.Gender) {
		switch r := n.Gender[m.Species]; {
		case r == 255:
		case r == 254, r > uint8(m.PID): // GetGenderFromSpeciesAndPersonality
			f.Gender = "♀"
		default:
			f.Gender = "♂"
		}
	}
	f.Stats[0] = int(in.MaxHP)
	var typeBits, powerBits int
	for i := range 6 {
		iv := int(in.IVs >> (5 * i) & 31)
		f.IVs[i], f.IVTotal = iv, f.IVTotal+iv
		typeBits |= iv & 1 << i
		powerBits |= iv >> 1 & 1 << i
		if i > 0 {
			f.Stats[i] = int(in.Stats[i-1])
		}
	}
	switch pct := f.IVTotal * 100 / 186; {
	case pct >= 75:
		f.Stars = 3
	case pct >= 55:
		f.Stars = 2
	case pct >= 35:
		f.Stars = 1
	}
	// Cmd_hiddenpowercalc: 15 × typeBits / 63 + 1, skipping ???; 40 × powerBits / 63 + 30.
	t := uint8(15*typeBits/63 + 1)
	if t >= gen3.TypeMystery {
		t++
	}
	f.Hidden = Hidden{typeName(t), 40*powerBits/63 + 30}
	nat := int(m.PID % 25)
	f.Nature.Name = natures[nat]
	if nat/5 != nat%5 {
		f.Nature.Up, f.Nature.Down = natureStats[nat/5], natureStats[nat%5]
	}
	for j, id := range m.Moves {
		if id == 0 || int(id) >= len(n.Moves) {
			continue
		}
		mv := n.Moves[id]
		ups := int(in.PPBonuses >> (2 * j) & 3)
		f.Moves = append(f.Moves, FoeMove{Name: mv.Name, Type: typeName(mv.Type), Category: gen3.MoveCategory(mv.Type, mv.Power),
			Power: int(mv.Power), Accuracy: int(mv.Accuracy),
			PP: int(in.PP[j]), MaxPP: int(mv.PP) + int(mv.PP)*20*ups/100}) // CalculatePPWithBonus
	}
	return f
}
