// Package gen3 reads Pokémon Ruby, Sapphire and Emerald (US) from their RAM: trainer, badges,
// Pokédex, play time, location and party. Pure Go: the caller supplies the memory.
// Addresses and offsets are pret's (pokeruby, pokeemerald).
package gen3

import (
	"bytes"
	"encoding/binary"
	"math/bits"
	"slices"
	"strings"
)

type Game string

const (
	Ruby     Game = "ruby"
	Sapphire Game = "sapphire"
	Emerald  Game = "emerald"
)

type Mon struct {
	Personality uint32    `json:"personality"`
	Species     uint16    `json:"species"` // internal index, not the national dex number
	Dex         uint16    `json:"dex"`     // National Dex number (NationalDex(Species)); 0 for none
	Level       uint8     `json:"level"`
	HP          uint16    `json:"hp"`
	MaxHP       uint16    `json:"maxHp"`
	Status      string    `json:"status,omitempty"` // StatusName: SLP, PSN, BRN, FRZ, PAR; "" for none
	Egg         bool      `json:"egg"`
	Shiny       bool      `json:"shiny,omitempty"`
	Ribbons     uint16    `json:"ribbons,omitempty"` // contest ranks, 3 bits each: Cool, Beauty, Cute, Smart, Tough
	HeldItem    uint16    `json:"heldItem,omitempty"`
	Moves       [4]uint16 `json:"moves,omitempty"`
	OTID        uint32    `json:"otid,omitempty"`     // original trainer: trainer id (low half) and secret id
	Nick        string    `json:"nick,omitempty"`     // the nickname as the game shows it (the species name when none was given)
	Met         uint8     `json:"met,omitempty"`      // metLocation: the map section it was caught or hatched in; 0xFF a fateful encounter
	MetLevel    uint8     `json:"metLevel,omitempty"` // 0: hatched from an egg
	Ball        uint8     `json:"ball,omitempty"`     // the ball it was caught in: its item id, ITEM_MASTER_BALL (1) .. ITEM_PREMIER_BALL (12)
}

// Key is what tells one Pokémon from every other: personality and original trainer.
type Key struct {
	PID  uint32 `json:"personality"`
	OTID uint32 `json:"otid"`
}

func (m Mon) Key() Key { return Key{m.Personality, m.OTID} }

// Rank is the Pokémon's contest rank in category c (0 Cool .. 4 Tough): 0 none, 1 Normal .. 4
// Master. A rank of n is n ribbons.
func (m Mon) Rank(c int) int { return int(m.Ribbons >> (3 * c) & 7) }

type Snapshot struct {
	Name        string
	Gender      uint8 // SaveBlock2.playerGender: 0 Brendan, 1 May
	TrainerID   uint16
	OTID        uint32 // SaveBlock2 playerTrainerId whole: TrainerID, then the secret id (a Pokémon's OTID when the player caught it); 0 until the intro ends
	Badges      uint8  // bit n-1 = badge n
	MapGroup    int8
	MapNum      int8
	X, Y        int16 // SaveBlock1.pos: the player's tile (a battle leaves it where the battle was)
	DexSeen     int
	DexOwned    int
	Owned       [52]byte // bit n-1 = national dex n
	Seen        [52]byte // bit n-1 = national dex n
	PlayHours   uint16
	PlayMinutes uint8
	PlaySeconds uint8
	Party       []Mon
	Lent        []Mon    // what the party holds on screen while Wally borrows it (lent): Party is still the player's own
	Captures    uint32   // the game's own counter: every catch, not only new species
	TopLevel    uint8    // highest level in the party, eggs excluded
	Trainers    []byte   // bit n = trainer n beaten (flag 0x500+n)
	Flags       []byte   // SaveBlock1's flags bitfield (story flags, for What now?): bit n = flag n
	Vars        []uint16 // SaveBlock1's vars: Vars[i] = VAR 0x4000+i
	Weather     uint8    // SaveBlock1's weather: the map's own, or turf weather once written

	GameClear   bool      // FLAG_SYS_GAME_CLEAR: entered the Hall of Fame
	NationalDex bool      // FLAG_SYS_NATIONAL_DEX
	EliteFour   uint8     // bit n: Elite Four member n+1 beaten (Sidney, Phoebe, Glacia, Drake) since the last reset
	Symbols     uint16    // Emerald: bit 2i silver, 2i+1 gold of facility i (Tower, Dome, Palace, Arena, Factory, Pike, Pyramid)
	KeyItems    []uint16  // item ids in the bag's key items pocket
	Balls       int       // Poké Balls of any kind in the bag's ball pocket (the Nuzlocke's encounters count once there are)
	HMs         uint8     // bit n: HM0(n+1) in the TM case
	Tower       [2]uint16 // record Battle Tower streaks: level 50, open level (Emerald: the best of its battle modes)
	SecretBase  bool      // the player has a secret base
	Berries     []byte    // each of the 128 berry trees' stage (0 none, 1 planted .. 5 berries)
	Held        [52]byte  // bit n-1 = national dex n is in the party or a PC box (eggs and HM Ditto excluded)
	Shinies     []uint32  // personalities of the shiny Pokémon in the party and PC boxes (eggs and HM Ditto excluded)
	Contest     int       // contest ribbons over the party and PC boxes
	Battle      Battle    // the worker's ReadBattle, not Read's: the battle on screen
	Boxes       []Mon     // the PC boxes' Pokémon, box 1 slot 1 first (no level, HP: a box keeps none)
	Daycare     []Mon     // the Day Care's Pokémon (SaveBlock1 daycare), as Boxes
}

const (
	rsSave1 = 0x02025734
	rsSave2 = 0x02024EA4
	eSave1  = 0x03005D8C // pointers: the blocks move
	eSave2  = 0x03005D90
	// The live party: gPlayerPartyCount (u8), then gPlayerParty[6] (100 bytes each). SaveBlock1's
	// playerParty is only a copy SavePlayerParty makes when the game saves (src/load_save.c).
	// Addresses from pret's symbols branch: pokeruby.sym, pokeruby_rev1/2.sym, pokesapphire*.sym
	// (all revisions agree) and pokeemerald.sym.
	rsParty, rsPartySkip = 0x03004350, 0x10 // IWRAM; gPlayerParty at 0x03004360
	eParty, ePartySkip   = 0x020244E9, 3    // EWRAM; gPlayerParty at 0x020244EC

	ewram    = 0x02000000
	ewramEnd = 0x02040000

	save1Len = 0x1AA0 // through the player's own secret base (Emerald 0x1A9C)
	save2Len = 0xD00  // through Emerald's Battle Tower record streaks (0xCF0 + 16); R/S end earlier

	savedParty   = 0x234 // SaveBlock1.playerPartyCount (u8), then playerParty at +4
	statCaptures = 11    // GAME_STAT_POKEMON_CAPTURES
	trainerFlags = 0x500 // TRAINER_FLAGS_START: trainer n is flag 0x500+n
	symbolFlags  = 0x8C4 // Emerald FLAG_SYS_TOWER_SILVER; gold next, then the other six facilities
	hm01         = 339   // ITEM_HM01: the eight HMs in a row
	ballFirst    = 1     // ITEM_MASTER_BALL .. ITEM_PREMIER_BALL: every ball
	ballLast     = 12
	treeLen      = 8 // struct BerryTree: stage is the low 7 bits of byte 1
	boxCount     = 14
	boxesLen     = 14 * 30 * boxMonLen // PokemonStorage.boxes, at +4 (after currentBox)
)

// family is where a game family keeps what Read takes: SaveBlock1 and SaveBlock2 offsets and flag
// numbers (pret include/global.h, include/constants/flags.h of pokeruby and pokeemerald), and the
// PC boxes (pokeruby.sym gPokemonStorage, every R/S revision; pokeemerald.sym gPokemonStoragePtr,
// a pointer: the block moves).
type family struct {
	flags, flagsLen, stats, trainers       int // SaveBlock1 flags and gameStats; trainer flag bytes; flags bytes (vars, 256 u16, follow)
	firstBadge, gameClear, nationalDex, e4 int // FLAG_BADGE01_GET, FLAG_SYS_GAME_CLEAR, FLAG_SYS_NATIONAL_DEX, FLAG_DEFEATED_ELITE_4_SIDNEY
	keyItems, keySlots, tmhm, trees        int // SaveBlock1 bagPocket_KeyItems and its slots, bagPocket_TMHM, berryTrees
	ownBase, tower                         int // SaveBlock1 secretBases[0].secretBaseId; SaveBlock2 record streaks
	daycare, daycareStep                   int // SaveBlock1 daycare: its first BoxPokemon and the distance to the second
	storage                                uint32
}

var (
	rsFamily = family{flags: 0x1220, flagsLen: 0x120, stats: 0x1540, trainers: 87, // 693 trainers
		firstBadge: 0x807, gameClear: 0x804, nationalDex: 0x836, e4: 0x4DD,
		keyItems: 0x5B0, keySlots: 20, tmhm: 0x640, trees: 0x1608,
		ownBase: 0x1A08, tower: 0x560, daycare: 0x2F9C, daycareStep: boxMonLen, storage: 0x020300A0} // battleTower (0xA8) + recordWinStreaks (0x4B8)
	eFamily = family{flags: 0x1270, flagsLen: 0x12C, stats: 0x159C, trainers: 108, // MAX_TRAINERS_COUNT 864
		firstBadge: 0x867, gameClear: 0x864, nationalDex: 0x896, e4: 0x4FB,
		keyItems: 0x5D8, keySlots: 30, tmhm: 0x690, trees: 0x169C,
		ownBase: 0x1A9C, tower: 0xCF0, daycare: 0x3030, daycareStep: 0x8C, storage: 0x03005D94} // DaycareMon: BoxPokemon, mail, steps // frontier.towerRecordWinStreaks[4][2]
)

// lent says whether the party is Wally's now, and gives the player's own. In his tutorial the Petalburg City script
// saves the party to SaveBlock1, puts a Lv 7 Zigzagoon over its first Pokémon and loads it all back once he
// caught the Ralts; VAR_PETALBURG_CITY_STATE is 2 throughout. To any rule that Zigzagoon is a catch out of nowhere.
func lent(s Snapshot, b1 []byte) ([]Mon, bool) {
	const petalburgState, zigzagoon, level = 0x57, 263, 7
	if s.Vars[petalburgState] != 2 || len(s.Party) == 0 || s.Party[0].Dex != zigzagoon || s.Party[0].Level != level {
		return nil, false
	}
	n, own := int(b1[savedParty]), []Mon{}
	for i := range min(n, 6) {
		if m, ok := mon(b1[savedParty+4+i*partyLen:][:partyLen]); ok {
			own = append(own, m)
		}
	}
	return own, len(own) == len(s.Party) && own[0].Key() != s.Party[0].Key()
}

// Read takes a snapshot through read(addr, n). ok is false when memory does not hold a game in
// progress (boot, title screen, intro), so callers never diff garbage.
func Read(g Game, read func(addr, n uint32) []byte) (s Snapshot, ok bool) {
	le := binary.LittleEndian
	f, a1, a2 := rsFamily, uint32(rsSave1), uint32(rsSave2)
	if g == Emerald {
		p := read(eSave1, 8)
		if len(p) != 8 {
			return s, false
		}
		f, a1, a2 = eFamily, le.Uint32(p), le.Uint32(p[4:])
		if !inEWRAM(a1, save1Len) || !inEWRAM(a2, save2Len) {
			return s, false
		}
	}
	b1, b2 := read(a1, save1Len), read(a2, save2Len)
	if len(b1) != save1Len || len(b2) != save2Len {
		return s, false
	}
	flag := func(n int) bool { return b1[f.flags+n/8]>>(n%8)&1 == 1 }

	s.Name = strings.TrimSpace(text(b2[:7]))
	s.Gender = b2[8]
	s.TrainerID = le.Uint16(b2[0x0A:])
	s.OTID = le.Uint32(b2[0x0A:])
	s.PlayHours = le.Uint16(b2[0x0E:])
	s.PlayMinutes, s.PlaySeconds = b2[0x10], b2[0x11]
	copy(s.Owned[:], b2[0x28:])
	copy(s.Seen[:], b2[0x5C:])
	s.DexOwned = count(s.Owned[:])
	s.DexSeen = count(s.Seen[:])
	s.X, s.Y = int16(le.Uint16(b1)), int16(le.Uint16(b1[2:]))
	s.MapGroup, s.MapNum = int8(b1[4]), int8(b1[5])
	s.Weather = b1[savedWeather]
	for i := range 8 {
		if flag(f.firstBadge + i) {
			s.Badges |= 1 << i
		}
	}
	var key uint32
	if g == Emerald {
		key = le.Uint32(b2[0xAC:])
	}
	s.Captures = le.Uint32(b1[f.stats+4*statCaptures:]) ^ key
	t := f.flags + trainerFlags/8
	s.Trainers = bytes.Clone(b1[t : t+f.trainers]) // read may hand back memory it reuses
	s.Flags = bytes.Clone(b1[f.flags : f.flags+f.flagsLen])
	s.Vars = make([]uint16, 256)
	for i := range s.Vars {
		s.Vars[i] = le.Uint16(b1[f.flags+f.flagsLen+2*i:])
	}
	s.GameClear, s.NationalDex = flag(f.gameClear), flag(f.nationalDex)
	for i := range 4 {
		if flag(f.e4 + i) {
			s.EliteFour |= 1 << i
		}
	}
	balls := f.keyItems + 4*f.keySlots // bagPocket_PokeBalls: 16 slots after the key items; Emerald XORs quantities with the key's low half
	for i := range 16 {
		if id := le.Uint16(b1[balls+4*i:]); id >= ballFirst && id <= ballLast {
			s.Balls += int(le.Uint16(b1[balls+4*i+2:]) ^ uint16(key))
		}
	}
	for i := range f.keySlots {
		if id := le.Uint16(b1[f.keyItems+4*i:]); id != 0 {
			s.KeyItems = append(s.KeyItems, id)
		}
	}
	for i := range 64 {
		if id := le.Uint16(b1[f.tmhm+4*i:]); id >= hm01 && id < hm01+8 {
			s.HMs |= 1 << (id - hm01)
		}
	}
	s.Berries = make([]byte, 128)
	for i := range s.Berries {
		s.Berries[i] = b1[f.trees+treeLen*i+1] & 0x7F
	}
	s.SecretBase = b1[f.ownBase] != 0
	if g == Emerald {
		for i := range 14 {
			if flag(symbolFlags + i) {
				s.Symbols |= 1 << i
			}
		}
		for battle := range 4 { // towerRecordWinStreaks[battle mode][level mode]
			for lvl := range 2 {
				s.Tower[lvl] = max(s.Tower[lvl], le.Uint16(b2[f.tower+4*battle+2*lvl:]))
			}
		}
	} else {
		s.Tower = [2]uint16{le.Uint16(b2[f.tower:]), le.Uint16(b2[f.tower+2:])}
	}

	at, skip := uint32(rsParty), uint32(rsPartySkip)
	if g == Emerald {
		at, skip = eParty, ePartySkip
	}
	p := read(at, skip+600)
	if len(p) != int(skip+600) {
		return Snapshot{}, false
	}
	n := p[0]
	if n > 6 || s.Name == "" || s.PlayMinutes > 59 || s.PlaySeconds > 59 {
		return Snapshot{}, false
	}
	for i := range int(n) {
		if m, ok := mon(p[skip+100*uint32(i) : skip+100*uint32(i+1)]); ok {
			s.Party = append(s.Party, m)
		}
	}
	if own, ok := lent(s, b1); ok {
		s.Party, s.Lent = own, s.Party[:1:1]
	}
	for _, m := range s.Party {
		if !m.Egg && m.Level > s.TopLevel {
			s.TopLevel = m.Level
		}
	}

	storage := f.storage
	if g == Emerald {
		ptr := read(storage, 4)
		if len(ptr) != 4 {
			return Snapshot{}, false
		}
		if storage = le.Uint32(ptr); !inEWRAM(storage, 4+boxesLen) {
			return Snapshot{}, false
		}
	}
	boxes := read(storage+4, boxesLen)
	if len(boxes) != boxesLen {
		return Snapshot{}, false
	}
	dc := read(a1+uint32(f.daycare), uint32(f.daycareStep+boxMonLen))
	if len(dc) != f.daycareStep+boxMonLen || g == Emerald && !inEWRAM(a1, uint32(f.daycare+f.daycareStep+boxMonLen)) {
		return Snapshot{}, false
	}
	for _, at := range []int{0, f.daycareStep} {
		if m, ok := box(dc[at : at+boxMonLen]); ok {
			s.Daycare = append(s.Daycare, m)
		}
	}
	held := slices.Clone(s.Party)
	for i := 0; i < boxesLen; i += boxMonLen {
		if m, ok := box(boxes[i : i+boxMonLen]); ok {
			held = append(held, m)
			s.Boxes = append(s.Boxes, m)
		}
	}
	for _, m := range held {
		if m.Egg || m.Dex == 0 || IsHMDitto(m) {
			continue
		}
		s.Held[(m.Dex-1)/8] |= 1 << ((m.Dex - 1) % 8)
		if m.Shiny {
			s.Shinies = append(s.Shinies, m.Personality)
		}
		for c := range 5 {
			s.Contest += m.Rank(c)
		}
	}
	return s, true
}

func inEWRAM(addr, n uint32) bool { return addr >= ewram && addr+n <= ewramEnd }

func count(b []byte) int {
	n := 0
	for _, x := range b {
		n += bits.OnesCount8(x)
	}
	return n
}

// text decodes the games' character set, enough for names: letters, digits, space.
func text(b []byte) string {
	var out []byte
	for _, c := range b {
		switch {
		case c == 0xFF:
			return string(out)
		case c == 0x00:
			out = append(out, ' ')
		case c >= 0xA1 && c <= 0xAA:
			out = append(out, '0'+c-0xA1)
		case c >= 0xBB && c <= 0xD4:
			out = append(out, 'A'+c-0xBB)
		case c >= 0xD5 && c <= 0xEE:
			out = append(out, 'a'+c-0xD5)
		default:
			out = append(out, '?')
		}
	}
	return string(out)
}
