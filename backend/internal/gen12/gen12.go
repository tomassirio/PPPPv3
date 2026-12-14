// Package gen12 reads Game Boy Pokémon saves (Red, Gold, Silver, Crystal: PPPPv1 and PPPPv2) and
// converts their Pokémon into gen3.Foreign for the Veterans import
// (docs/superpowers/specs/2026-12-14-veterans-design.md). Offsets follow pret pokered, pokegold and
// pokecrystal (ram/sram.asm, ram/wram.asm, macros/ram.asm), US versions.
package gen12

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
)

const (
	sramSize = 0x8000 // 4 banks of 8 KiB; an emulator may append an RTC footer, ignored
	nameLen  = 11     // NAME_LENGTH, MON_NAME_LENGTH: 10 characters and the terminator
	egg      = 0xFD   // EGG in Gen 2 species lists (constants/pokemon_constants.asm)
)

var (
	ErrChecksum = errors.New("save checksum does not hold")
	ErrNoSave   = errors.New("the game was never saved")
)

// Save is what an old save holds for Veterans.
type Save struct {
	Game      string // "red", "gold", "silver", "crystal"
	Trainer   string
	TrainerID uint16
	Female    bool     // Crystal only: wPlayerGender bit 0
	Seen      [32]byte // Pokédex flags, bit n-1 = National Dex n (Red: 1-151)
	Caught    [32]byte
	Badges    uint16 // bit n-1 = badge n: Red's 8; Gold/Silver/Crystal Johto's 8, then Kanto's 8
	Minutes   int    // play time
	Mons      []Mon
}

// Mon is one Pokémon of the save, as the old game keeps it (macros/ram.asm box_struct).
type Mon struct {
	Box  int // 0 the party, else the PC box 1-12 (Red) or 1-14 (Gold/Silver/Crystal)
	Slot int // 1-based

	Dex        uint16 // National Dex number
	Nickname   string
	OTName     string
	OTID       uint16
	OTFemale   bool // Crystal's caught data; false elsewhere
	Level      uint8
	Exp        uint32
	DVs        uint16    // as stored: Attack, Defense, Speed, Special nibbles, high to low
	StatExp    [5]uint16 // HP, Attack, Defense, Speed, Special
	Moves      [4]uint8
	PPUps      [4]uint8
	Item       uint8 // Gen 2 item id; Gen 1's byte there is the catch rate, so 0
	Friendship uint8 // Gen 2; an egg's hatch cycles
	Pokerus    uint8
	IsEgg      bool
}

// layout is where a game keeps what Save reads. Bank 0 offsets are the SRAM's; the PC banks are
// bank 2 and 3 (0x4000, 0x6000), boxes back to back.
type layout struct {
	sumFrom, sumTo, sumAt int // the main checksum: over [sumFrom, sumTo), stored at sumAt
	name, id, curBox      int
	caught, seen, dexLen  int
	party, box            int // wPartyCount, sBox (the current box)
	boxes, boxSize        int
	perBox                int // MONS_PER_BOX
	badges, hours         int // wObtainedBadges or wJohtoBadges (wKantoBadges next); the play time's hours (minutes 2 on)
	monSize, partySize    int // BOXMON_STRUCT_LENGTH, PARTYMON_STRUCT_LENGTH
}

// Red: pokered ram/sram.asm sGameData (sPlayerName at 0x2598) to sMainDataCheckSum, wram.asm.
var red = layout{
	sumFrom: 0x2598, sumTo: 0x3523, sumAt: 0x3523,
	name: 0x2598, id: 0x2605, curBox: 0x284C,
	caught: 0x25A3, seen: 0x25B6, dexLen: 19,
	party: 0x2F2C, box: 0x30C0, boxes: 12, boxSize: 0x462,
	perBox: 20, monSize: 33, partySize: 44,
	badges: 0x2602, hours: 0x2CED, // wPlayTimeHours (1 byte), wPlayTimeMaxed, wPlayTimeMinutes
}

// Gold/Silver: pokegold sGameData (0x2009) to sChecksum.
var gs = layout{
	sumFrom: 0x2009, sumTo: 0x2D69, sumAt: 0x2D69,
	name: 0x200B, id: 0x2009, curBox: 0x2724,
	caught: 0x2A4C, seen: 0x2A6C, dexLen: 32,
	party: 0x288A, box: 0x2D6C, boxes: 14, boxSize: 0x450, // box: curbox and 2 bytes padding
	perBox: 20, monSize: 32, partySize: 48,
	badges: 0x23E4, hours: 0x2053, // wGameTimeHours (2 bytes, big-endian), then wGameTimeMinutes
}

// Crystal: pokecrystal sGameData (0x2009) to sGameDataEnd; then ds $18a and sChecksum.
var crystal = layout{
	sumFrom: 0x2009, sumTo: 0x2B83, sumAt: 0x2D0D,
	name: 0x200B, id: 0x2009, curBox: 0x2700,
	caught: 0x2A27, seen: 0x2A47, dexLen: 32,
	party: 0x2865, box: 0x2D10, boxes: 14, boxSize: 0x450,
	perBox: 20, monSize: 32, partySize: 48,
	badges: 0x23E5, hours: 0x2052,
}

const crystalGender = 0x3E3D // sCrystalData: wPlayerGender

// ReadRed reads a Pokémon Red or Blue (US) save.
func ReadRed(sav []byte) (Save, error) {
	if len(sav) < sramSize {
		return Save{}, fmt.Errorf("red save: %d bytes, want %d", len(sav), sramSize)
	}
	l := red
	var sum byte
	for _, b := range sav[l.sumFrom:l.sumTo] {
		sum += b
	}
	if ^sum != sav[l.sumAt] { // pokered engine/menus/save.asm SAVCheckSum: the complement of the sum
		return Save{}, fmt.Errorf("red save: %w", ErrChecksum)
	}
	s := header(sav, l, "red")
	cur := int(sav[l.curBox]&0x7F) + 1 // BOX_NUM_MASK; bit 7 BIT_HAS_CHANGED_BOXES
	s.Mons = list(sav, l, l.party, 6, l.partySize, 0, false)
	for n := 1; n <= l.boxes; n++ {
		at := l.box
		if n != cur {
			if sav[l.curBox]&0x80 == 0 {
				continue // the PC banks were never written: only the current box exists
			}
			at = boxAt(l, n)
		}
		s.Mons = append(s.Mons, list(sav, l, at, l.perBox, l.monSize, n, false)...)
	}
	return s, nil
}

// ReadGSC reads a Gold, Silver or Crystal (US) save; game is "gold", "silver" or "crystal".
func ReadGSC(sav []byte, game string) (Save, error) {
	l := gs
	switch game {
	case "crystal":
		l = crystal
	case "gold", "silver":
	default:
		return Save{}, fmt.Errorf("unknown game %q", game)
	}
	if len(sav) < sramSize {
		return Save{}, fmt.Errorf("%s save: %d bytes, want %d", game, len(sav), sramSize)
	}
	if sav[l.sumFrom-1] != 99 || sav[l.sumAt+2] != 127 { // sCheckValue1, sCheckValue2 (SAVE_CHECK_VALUE_1, _2)
		return Save{}, fmt.Errorf("%s save: %w", game, ErrNoSave)
	}
	var sum uint16
	for _, b := range sav[l.sumFrom:l.sumTo] {
		sum += uint16(b)
	}
	if sum != binary.LittleEndian.Uint16(sav[l.sumAt:]) { // engine/menus/save.asm Checksum: 16-bit sum
		return Save{}, fmt.Errorf("%s save: %w", game, ErrChecksum)
	}
	s := header(sav, l, game)
	if game == "crystal" {
		s.Female = sav[crystalGender]&1 == 1
	}
	cur := int(sav[l.curBox]) + 1 // wCurBox, 0-based
	s.Mons = list(sav, l, l.party, 6, l.partySize, 0, game == "crystal")
	for n := 1; n <= l.boxes; n++ {
		at := l.box
		if n != cur {
			at = boxAt(l, n)
		}
		s.Mons = append(s.Mons, list(sav, l, at, l.perBox, l.monSize, n, game == "crystal")...)
	}
	return s, nil
}

func header(sav []byte, l layout, game string) Save {
	s := Save{Game: game, Trainer: Text(sav[l.name : l.name+nameLen]), TrainerID: binary.BigEndian.Uint16(sav[l.id:])}
	copy(s.Caught[:], sav[l.caught:l.caught+l.dexLen])
	copy(s.Seen[:], sav[l.seen:l.seen+l.dexLen])
	if game == "red" {
		s.Badges, s.Minutes = uint16(sav[l.badges]), int(sav[l.hours])*60+int(sav[l.hours+2])
	} else {
		s.Badges = binary.LittleEndian.Uint16(sav[l.badges:]) // Johto low, Kanto high
		s.Minutes = int(binary.BigEndian.Uint16(sav[l.hours:]))*60 + int(sav[l.hours+2])
	}
	return s
}

// boxAt is box n's copy in the PC banks: Red 6 a bank, Gold/Silver/Crystal 7.
func boxAt(l layout, n int) int {
	per := 0x2000 / l.boxSize
	return 0x4000 + (n-1)/per*0x2000 + (n-1)%per*l.boxSize
}

// list reads a party or box: count, species list (cap+1 with its 0xFF end), cap structs, cap OT
// names, cap nicknames. A count past cap is a box the game never wrote: empty.
func list(sav []byte, l layout, at, cap, size, box int, crystal bool) []Mon {
	n := int(sav[at])
	if n > cap {
		return nil
	}
	species := at + 1
	structs := species + cap + 1
	ots := structs + cap*size
	nicks := ots + cap*nameLen
	be := binary.BigEndian
	var out []Mon
	for i := range n {
		b := sav[structs+i*size : structs+(i+1)*size]
		m := Mon{
			Box: box, Slot: i + 1,
			Nickname: Text(sav[nicks+i*nameLen : nicks+(i+1)*nameLen]),
			OTName:   Text(sav[ots+i*nameLen : ots+(i+1)*nameLen]),
		}
		if l.monSize == 33 { // Gen 1 box_struct (pokered macros/ram.asm)
			m.Dex = uint16(dexOf(b[0]))
			m.Level = b[3]
			if size == l.partySize {
				m.Level = b[33] // the party's own level; the box byte may lag
			}
			copy(m.Moves[:], b[8:12])
			m.OTID = be.Uint16(b[12:])
			m.Exp = uint32(b[14])<<16 | uint32(b[15])<<8 | uint32(b[16])
			for k := range 5 {
				m.StatExp[k] = be.Uint16(b[17+2*k:])
			}
			m.DVs = be.Uint16(b[27:])
			for k := range 4 {
				m.PPUps[k] = b[29+k] >> 6
			}
			m.Friendship = 70 // no friendship in Gen 1: BASE_HAPPINESS, what Gen 2 gives a traded one
		} else { // Gen 2 box_struct
			m.Dex = uint16(b[0])
			m.Item = b[1]
			copy(m.Moves[:], b[2:6])
			m.OTID = be.Uint16(b[6:])
			m.Exp = uint32(b[8])<<16 | uint32(b[9])<<8 | uint32(b[10])
			for k := range 5 {
				m.StatExp[k] = be.Uint16(b[11+2*k:])
			}
			m.DVs = be.Uint16(b[21:])
			for k := range 4 {
				m.PPUps[k] = b[23+k] >> 6
			}
			m.Friendship, m.Pokerus = b[27], b[28]
			m.OTFemale = crystal && b[30]&0x80 != 0 // CAUGHT_GENDER_MASK
			m.Level = b[31]
			m.IsEgg = sav[species+i] == egg
		}
		out = append(out, m)
	}
	return out
}

// dexOf turns Gen 1's internal species index into the National Dex number; 0 for MissingNo.
func dexOf(internal byte) uint8 {
	if internal == 0 || int(internal) > len(redDex) {
		return 0
	}
	return redDex[internal-1]
}

// redDex is pokered data/pokemon/dex_order.asm PokedexOrder: internal index 1-190 → National Dex.
var redDex = [...]uint8{
	112, 115, 32, 35, 21, 100, 34, 80, 2, 103, 108, 102, 88, 94, 29, 31,
	104, 111, 131, 59, 151, 130, 90, 72, 92, 123, 120, 9, 127, 114, 0, 0,
	58, 95, 22, 16, 79, 64, 75, 113, 67, 122, 106, 107, 24, 47, 54, 96,
	76, 0, 126, 0, 125, 82, 109, 0, 56, 86, 50, 128, 0, 0, 0, 83,
	48, 149, 0, 0, 0, 84, 60, 124, 146, 144, 145, 132, 52, 98, 0, 0,
	0, 37, 38, 25, 26, 0, 0, 147, 148, 140, 141, 116, 117, 0, 0, 27,
	28, 138, 139, 39, 40, 133, 136, 135, 134, 66, 41, 23, 46, 61, 62, 13,
	14, 15, 0, 85, 57, 51, 49, 87, 0, 0, 10, 11, 12, 68, 0, 55,
	97, 42, 150, 143, 129, 0, 0, 89, 0, 99, 91, 0, 101, 36, 110, 53,
	105, 0, 93, 63, 65, 17, 18, 121, 1, 3, 73, 0, 118, 119, 0, 0,
	0, 0, 77, 78, 19, 20, 33, 30, 74, 137, 142, 0, 81, 0, 0, 4,
	7, 5, 8, 6, 0, 0, 0, 0, 43, 44, 45, 69, 70, 71,
}

// Text decodes Gen 1/2 text (pokecrystal constants/charmap.asm, pokered's where it differs) up to
// the "@" terminator ($50). Characters with no text form are dropped.
func Text(b []byte) string {
	var s strings.Builder
	for _, c := range b {
		if c == 0x50 {
			break
		}
		switch {
		case c >= 0x80 && c <= 0x99:
			s.WriteByte('A' + c - 0x80)
		case c >= 0xA0 && c <= 0xB9:
			s.WriteByte('a' + c - 0xA0)
		case c >= 0xF6:
			s.WriteByte('0' + c - 0xF6)
		default:
			s.WriteString(glyphs[c])
		}
	}
	return s.String()
}

var glyphs = map[byte]string{
	0x7F: " ", 0x9A: "(", 0x9B: ")", 0x9C: ":", 0x9D: ";", 0x9E: "[", 0x9F: "]",
	0xC0: "Ä", 0xC1: "Ö", 0xC2: "Ü", 0xC3: "ä", 0xC4: "ö", 0xC5: "ü",
	0xD0: "'d", 0xD1: "'l", 0xD2: "'m", 0xD3: "'r", 0xD4: "'s", 0xD5: "'t", 0xD6: "'v",
	0xE0: "'", 0xE1: "PK", 0xE2: "MN", 0xE3: "-", 0xE4: "'r", 0xE5: "'m", // E4/E5: pokered
	0xE6: "?", 0xE7: "!", 0xE8: ".", 0xE9: "&", 0xEA: "é", 0xEF: "♂",
	0xF0: "¥", 0xF1: "×", 0xF2: ".", 0xF3: "/", 0xF4: ",", 0xF5: "♀",
}
