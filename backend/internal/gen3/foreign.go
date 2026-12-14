package gen3

// Veterans (docs/superpowers/specs/2026-12-14-veterans-design.md): Pokémon and Pokédexes from the
// Gen 1 and Gen 2 games of PPPPv1 and PPPPv2, brought into a Gen 3 game.

// Foreign is a Pokémon from an older game as Gen 3 will hold it: gen12 converts the old save's
// Pokémon into one, VetMon writes it into the PC boxes. Everything here is decided at import, so
// every player who takes the same Pokémon gets the same one.
type Foreign struct {
	Dex        uint16    `json:"dex"`  // National Dex number, 1-251
	Name       string    `json:"name"` // the nickname as text; the species name when never nicknamed
	Level      uint8     `json:"level"`
	Exp        uint32    `json:"exp"`  // the old game's; VetMon keeps it inside Level's band of the Gen 3 table
	PID        uint32    `json:"pid"`  // personality: shininess, gender and Unown's letter as the old game had them
	OTID       uint32    `json:"otid"` // the old trainer id; secret id (the high half) 0
	OTName     string    `json:"ot"`
	OTFemale   bool      `json:"otFemale,omitempty"`
	IVs        [6]uint8  `json:"ivs"`   // 0-31: HP, Attack, Defense, Speed, Sp. Atk, Sp. Def
	EVs        [6]uint8  `json:"evs"`   // same order, 510 at most in all
	Moves      [4]uint16 `json:"moves"` // move ids (Gen 1-2 ids are Gen 3's); 0 none
	PPUps      [4]uint8  `json:"ppUps"`
	Item       uint16    `json:"item"` // Gen 3 item id; 0 none
	Friendship uint8     `json:"friendship"`
	Pokerus    uint8     `json:"pokerus,omitempty"`
	Origin     uint8     `json:"origin"` // VERSION_*: Gen 3 has none for Gen 1-2 (OriginKanto)
	Ribbon     uint32    `json:"ribbon"` // RibbonV1 or RibbonV2
}

const (
	// The ribbons word's event ribbons no v3 Pokémon can earn (pokeemerald PokemonSubstruct3
	// earthRibbon and worldRibbon, pokeruby giftRibbon6 and 7), renamed by PatchRibbons.
	RibbonV1 = 1 << 25 // Earth Ribbon: the PPPPv1 Ribbon
	RibbonV2 = 1 << 26 // World Ribbon: the PPPPv2 Ribbon

	// OriginKanto is VERSION_FIRE_RED. Gen 3 has no origin for the Game Boy games; FireRed, the
	// remake of Red, is the closest value the games know (they show it as a non-Hoenn game).
	OriginKanto = 4
)
