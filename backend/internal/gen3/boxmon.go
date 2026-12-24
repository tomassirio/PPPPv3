package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math/rand/v2"
)

// New Pokémon into the PC boxes (4d: the season prizes), built the way the games' own CreateBoxMon
// and GiveBoxMonInitialMoveset do (pret src/pokemon.c; include/pokemon.h struct BoxPokemon and
// PokemonSubstruct0–3, the same in pokeruby and pokeemerald).

var (
	ErrBoxesFull = errors.New("boxes full, make room")
	ErrNoSpecies = errors.New("no such species in this cartridge")
)

const (
	nameLen     = 10      // POKEMON_NAME_LENGTH: a nickname; gSpeciesNames rows are 11 with the terminator
	english     = 2       // LANGUAGE_ENGLISH: every US cartridge
	hasSpecies  = 1 << 1  // BoxPokemon +0x13: isBadEgg, hasSpecies, isEgg
	fatefulMet  = 0xFF    // METLOC_FATEFUL_ENCOUNTER: "met in a fateful encounter"
	pokeBall    = 4       // ITEM_POKE_BALL
	luxuryBall  = 11      // ITEM_LUXURY_BALL (for Mr. Slave, the Nuzlocke HM Ditto)
	fatefulFlag = 1 << 31 // the ribbons word's top bit (pokeruby eventLegal, pokeemerald modernFatefulEncounter): Mew and Deoxys obey
	maxLevel    = 100

	dexBytes         = 52            // NUM_DEX_FLAG_BYTES
	dexOwned         = 0x28          // SaveBlock2 pokedex.owned (pokedex at 0x18, owned at +0x10)
	dexSeen          = 0x5C          // SaveBlock2 pokedex.seen (+0x44)
	rsSeen1, rsSeen2 = 0x938, 0x3A8C // SaveBlock1 dexSeen2, dexSeen3 (pokeruby)
	eSeen1, eSeen2   = 0x988, 0x3B24 // SaveBlock1 seen1, seen2 (pokeemerald)
)

// origin is each game's VERSION_* (include/constants/global.h): a Pokémon's origin game.
var origin = map[Game]uint16{Sapphire: 1, Ruby: 2, Emerald: 3}

// trainer is the player as a Pokémon's original trainer: SaveBlock2's playerName (7 bytes),
// playerGender and playerTrainerId (trainer id and secret id).
type trainer struct {
	name   [7]byte
	gender byte
	id     uint32
}

// BoxMon is the write that puts a new Pokémon, National Dex number dex at level, into the first empty
// slot of the PC boxes (box 1 slot 1 first) of the game rom runs: a random personality that is not
// shiny, random IVs, the player as its original trainer, a Poké Ball, met in a fateful encounter at
// level in the player's game, its four latest level-up moves; and its species seen and caught in
// the Pokédex. ErrBoxesFull when every slot holds a
// Pokémon, ErrNoGame when memory holds no game (Emerald's pointers not set, a short read) or rom is
// not a known revision, ErrNoSpecies for a dex number the cartridge lacks. Apply it between two
// frames, on the overworld: Emerald moves its blocks at map loads and battle starts.
func BoxMon(rom []byte, read func(addr, n uint32) []byte, dex uint16, level uint8) ([]Write, error) {
	r, ok := Identify(rom)
	if !ok {
		return nil, ErrNoGame
	}
	b, err := blocksOf(r, read)
	if err != nil {
		return nil, err
	}
	slot, err := b.free(read, false)
	if err != nil {
		return nil, err
	}
	pid := rand.Uint32()
	for shiny(b.t.id, pid) {
		pid = rand.Uint32()
	}
	mon, err := newMon(r, rom, dex, level, pid, rand.Uint32(), b.t)
	if err != nil {
		return nil, err
	}
	return b.place(read, slot, dex, mon)
}

// DittoDex is Ditto's National Dex (and internal Gen 3 species) number.
const DittoDex uint16 = 132

// IsHMDitto reports whether m is a Nuzlocke run's Lv. 1 Shiny HM Ditto helper: Shiny Ditto met in
// a fateful encounter at level 1.
func IsHMDitto(m Mon) bool {
	return !m.Egg && m.Dex == DittoDex && m.Shiny && m.Met == fatefulMet && m.MetLevel == 1
}

// HMDitto is the write that puts a Nuzlocke run's Lv. 1 Shiny Ditto (Transform only, fateful
// encounter at level 1, player as OT, Poké Ball) into the first empty slot of PC Box 1 (box 1 slot
// 1 first). It does not mark Ditto seen or caught in the Pokédex. If an HM Ditto is already present
// in the party or PC boxes, it returns nil, nil (idempotent).
func HMDitto(rom []byte, read func(addr, n uint32) []byte) ([]Write, error) {
	r, ok := Identify(rom)
	if !ok {
		return nil, ErrNoGame
	}
	b, err := blocksOf(r, read)
	if err != nil {
		return nil, err
	}
	if hasHMDitto(r.Game, b, read) {
		return nil, nil
	}
	slot, err := b.free(read, false)
	if err != nil {
		return nil, err
	}
	pidLo := rand.Uint32() & 0xFFFF
	pidHi := uint32(uint16(b.t.id>>16) ^ uint16(b.t.id) ^ uint16(pidLo) ^ uint16(rand.IntN(8)))
	pid := (pidHi << 16) | pidLo
	mon, err := newMonBall(r, rom, DittoDex, 1, pid, rand.Uint32(), b.t, luxuryBall)
	if err != nil {
		return nil, err
	}
	copy(mon[8:8+nameLen], encodeQoLText("Mr. Slave"))
	return []Write{{slot, mon}}, nil
}

// hasHMDitto reports whether the live party or PC boxes already contain an HM Ditto.
func hasHMDitto(g Game, b blocks, read func(addr, n uint32) []byte) bool {
	countAt, partyAt := party(g)
	if c := read(countAt, 1); len(c) == 1 && c[0] <= partyMax {
		if p := read(partyAt, partyLen*uint32(c[0])); len(p) == partyLen*int(c[0]) {
			for i := range int(c[0]) {
				if m, ok := mon(p[partyLen*i : partyLen*(i+1)]); ok && IsHMDitto(m) {
					return true
				}
			}
		}
	}
	if boxes := read(b.storage+4, boxesLen); len(boxes) == boxesLen {
		for i := 0; i < boxesLen; i += boxMonLen {
			if m, ok := box(boxes[i : i+boxMonLen]); ok && IsHMDitto(m) {
				return true
			}
		}
	}
	return false
}

// blocks is where a new Pokémon goes in the running game: SaveBlock1 and 2, the PC boxes, the two
// copies of seen in SaveBlock1, and the player as an original trainer.
type blocks struct {
	save1, save2, storage, seen1, seen2 uint32
	f                                   family
	t                                   trainer
}

// blocksOf finds them: ErrNoGame when memory holds no game (Emerald's pointers not set, a short read).
func blocksOf(r ROM, read func(addr, n uint32) []byte) (blocks, error) {
	le := binary.LittleEndian
	b := blocks{rsSave1, rsSave2, rsFamily.storage, rsSeen1, rsSeen2, rsFamily, trainer{}}
	if r.Game == Emerald {
		p, s := read(eSave1, 8), read(eFamily.storage, 4)
		if len(p) != 8 || len(s) != 4 {
			return b, ErrNoGame
		}
		b.save1, b.save2, b.storage, b.seen1, b.seen2, b.f = le.Uint32(p), le.Uint32(p[4:]), le.Uint32(s), eSeen1, eSeen2, eFamily
		if !inEWRAM(b.save1, b.seen2+dexBytes) || !inEWRAM(b.save2, save2Len) || !inEWRAM(b.storage, 4+boxesLen) {
			return b, ErrNoGame
		}
	}
	b2 := read(b.save2, 0x0E)
	if len(b2) != 0x0E {
		return b, ErrNoGame
	}
	copy(b.t.name[:], b2) // decoded before the next read: read may hand back memory it reuses
	b.t.gender, b.t.id = b2[8]&1, le.Uint32(b2[0x0A:])
	return b, nil
}

// free is the address of the first empty slot of the PC boxes, box 1 slot 1 first; back: box 14
// first (slot 1 first within a box), so veterans fill the PC from the end. ErrBoxesFull when every
// slot is taken.
func (b blocks) free(read func(addr, n uint32) []byte, back bool) (uint32, error) {
	boxes := read(b.storage+4, boxesLen)
	if len(boxes) != boxesLen {
		return 0, ErrNoGame
	}
	empty := make([]byte, boxMonLen)
	box := boxesLen / boxCount
	for n := 0; n < boxCount; n++ {
		at := n * box
		if back {
			at = (boxCount - 1 - n) * box
		}
		for i := at; i < at+box; i += boxMonLen {
			if bytes.Equal(boxes[i:i+boxMonLen], empty) { // the games zero a slot a Pokémon leaves (ZeroBoxMonData)
				return b.storage + 4 + uint32(i), nil
			}
		}
	}
	return 0, ErrBoxesFull
}

// place is the writes that put mon, an 80-byte BoxPokemon, at slot (free's) and its species, dex,
// seen and caught.
func (b blocks) place(read func(addr, n uint32) []byte, slot uint32, dex uint16, mon []byte) ([]Write, error) {
	ws := []Write{{slot, mon}}
	// The Pokédex, as GiveMon's caller and the catch do (GetSetPokedexFlag FLAG_SET_SEEN and
	// FLAG_SET_CAUGHT): SaveBlock2's owned and seen, and SaveBlock1's two copies of seen, which the
	// game checks against SaveBlock2's and clears all of when they differ.
	i, bit := uint32(dex-1)/8, byte(1)<<((dex-1)%8)
	for _, at := range []uint32{b.save2 + dexOwned, b.save2 + dexSeen, b.save1 + b.seen1, b.save1 + b.seen2} {
		v := read(at+i, 1)
		if len(v) != 1 {
			return nil, ErrNoGame
		}
		ws = append(ws, Write{at + i, []byte{v[0] | bit}})
	}
	return ws, nil
}

// shiny is the games' rule: trainer id and secret id against the personality's halves.
func shiny(otid, pid uint32) bool {
	return uint16(otid>>16)^uint16(otid)^uint16(pid>>16)^uint16(pid) < 8
}

// newMon is the 80-byte BoxPokemon: the four 12-byte substructures in the order personality % 24
// sets (GetSubstruct), its checksum (the u16 sum of the 48 plain bytes) and then encrypted, every
// u32 XORed with personality ^ otId (EncryptBoxMon). ivs' low 30 bits are the six IVs.
func newMon(r ROM, rom []byte, dex uint16, level uint8, pid, ivs uint32, t trainer) ([]byte, error) {
	return newMonBall(r, rom, dex, level, pid, ivs, t, pokeBall)
}

func newMonBall(r ROM, rom []byte, dex uint16, level uint8, pid, ivs uint32, t trainer, ball uint16) ([]byte, error) {
	le := binary.LittleEndian
	sp := internal(dex)
	if sp == 0 || level < 1 || level > maxLevel {
		return nil, ErrNoSpecies
	}
	// struct BaseStats (28 bytes): friendship at 18, growthRate at 19.
	base, ok1 := span(rom, r.baseStats+28*uint32(sp), 28)
	name, ok2 := span(rom, r.speciesNames+11*uint32(sp), nameLen)
	if !ok1 || !ok2 {
		return nil, ErrNoSpecies
	}
	exp, ok1 := span(rom, r.expTables+4*(uint32(base[19])*(maxLevel+1)+uint32(level)), 4)
	moves, ok2 := learned(r, rom, sp, level)
	if !ok1 || !ok2 {
		return nil, ErrNoSpecies
	}
	var data [48]byte
	o := orders[pid%24]
	growth, attacks, misc := data[12*o[0]:], data[12*o[1]:], data[12*o[3]:] // EVs and condition stay 0
	le.PutUint16(growth, sp)
	copy(growth[4:8], exp)
	growth[9] = base[18]
	for i, m := range moves {
		pp, ok := span(rom, r.battleMoves+12*uint32(m)+4, 1) // struct BattleMove: pp at 4
		if !ok {
			return nil, ErrNoSpecies
		}
		le.PutUint16(attacks[2*i:], m)
		attacks[8+i] = pp[0]
	}
	misc[1] = fatefulMet
	// The summary's memo (pret pokemon_summary_screen.c) only says "fateful encounter" for a Pokémon
	// whose OT is not the player; with the player's own OT, R/S say "obtained in a trade" (a met
	// location past 87) and Emerald "met somewhere at Lv5". Emerald's OT check alone weighs the OT's
	// gender, so there the other gender makes it read "obtained in a fateful encounter at Lv5" while
	// obedience and traded experience (IsOtherTrainer, IsTradedMon: id and name) still see the
	// player's own. R/S check id and name only: anything else there would make it disobey.
	// ponytail: Emerald draws the OT name in the other gender's colour.
	otGender := uint16(t.gender)
	if r.Game == Emerald {
		otGender ^= 1
	}
	le.PutUint16(misc[2:], uint16(level)|origin[r.Game]<<7|ball<<11|otGender<<15)
	le.PutUint32(misc[4:], ivs&(1<<30-1)) // not an egg, the first ability
	le.PutUint32(misc[8:], fatefulFlag)
	return seal(pid, t.id, name, t.name[:], data), nil
}

// seal is the 80-byte BoxPokemon around data, the four substructures in personality % 24's order:
// its checksum (the u16 sum of the 48 plain bytes), then every u32 XORed with personality ^ otId
// (EncryptBoxMon).
func seal(pid, otid uint32, nick, ot []byte, data [48]byte) []byte {
	le := binary.LittleEndian
	var sum uint16
	for i := 0; i < 48; i += 2 {
		sum += le.Uint16(data[i:])
	}
	b := make([]byte, boxMonLen)
	le.PutUint32(b, pid)
	le.PutUint32(b[4:], otid)
	copy(b[8:8+nameLen], nick)
	b[0x12], b[0x13] = english, hasSpecies
	copy(b[0x14:0x1B], ot)
	le.PutUint16(b[0x1C:], sum)
	key := pid ^ otid
	for i := 0; i < 48; i += 4 {
		le.PutUint32(b[0x20+i:], le.Uint32(data[i:])^key)
	}
	return b
}

// learned is the moves internal species sp knows at level, as GiveBoxMonInitialMoveset gives them:
// every level-up move at or below level, in order, a known one skipped, the oldest pushed out past
// four. gLevelUpLearnsets[sp] points to u16s of level << 9 | move, ended by 0xFFFF.
func learned(r ROM, rom []byte, sp uint16, level uint8) ([]uint16, bool) {
	at, ok := pointer(rom, r.learnsets, int(sp))
	if !ok {
		return nil, false
	}
	var moves []uint16
	for i := uint32(0); i < 64; i++ { // no learnset is that long: a bad pointer stops here
		b, ok := span(rom, at+2*i, 2)
		if !ok {
			return nil, false
		}
		v := binary.LittleEndian.Uint16(b)
		if v == 0xFFFF || uint8(v>>9) > level {
			return moves, true
		}
		m := v & 0x1FF
		known := false
		for _, k := range moves {
			known = known || k == m
		}
		if known {
			continue
		}
		if len(moves) == 4 {
			moves = moves[1:]
		}
		moves = append(moves, m)
	}
	return moves, true
}
