package gen3

import "encoding/binary"

// orders[personality % 24] gives where each substructure (Growth, Attacks, EVs, Misc) sits.
var orders = func() (o [24][4]int) {
	for i, s := range []string{
		"GAEM", "GAME", "GEAM", "GEMA", "GMAE", "GMEA", "AGEM", "AGME", "AEGM", "AEMG", "AMGE", "AMEG",
		"EGAM", "EGMA", "EAGM", "EAMG", "EMGA", "EMAG", "MGAE", "MGEA", "MAGE", "MAEG", "MEGA", "MEAG",
	} {
		for pos, c := range s {
			o[i][map[rune]int{'G': 0, 'A': 1, 'E': 2, 'M': 3}[c]] = pos
		}
	}
	return
}()

// boxMonLen is a BoxPokemon: a party entry's first 80 bytes, the whole of a PC box slot.
const boxMonLen = 80

// box decodes a BoxPokemon (pret include/pokemon.h); ok is false for an empty slot or a failed
// checksum. Level, HP and max HP live after it, in a party entry only.
func box(b []byte) (Mon, bool) {
	le := binary.LittleEndian
	pid, otid := le.Uint32(b), le.Uint32(b[4:])
	key := pid ^ otid
	var data [48]byte
	sum := uint16(0)
	for i := 0; i < 48; i += 4 {
		le.PutUint32(data[i:], le.Uint32(b[0x20+i:])^key)
	}
	for i := 0; i < 48; i += 2 {
		sum += le.Uint16(data[i:])
	}
	if sum != le.Uint16(b[0x1C:]) {
		return Mon{}, false
	}
	o := orders[pid%24]
	growth, attacks, misc := data[12*o[0]:], data[12*o[1]:], data[12*o[3]:]
	m := Mon{
		Personality: pid,
		Species:     le.Uint16(growth),
		HeldItem:    le.Uint16(growth[2:]),
		Moves: [4]uint16{
			le.Uint16(attacks[0:]),
			le.Uint16(attacks[2:]),
			le.Uint16(attacks[4:]),
			le.Uint16(attacks[6:]),
		},
		Egg: le.Uint32(misc[4:])>>30&1 == 1,
		// The shiny rule: trainer id and secret id against the personality's halves.
		Shiny:    uint16(otid>>16)^uint16(otid)^uint16(pid>>16)^uint16(pid) < 8,
		Ribbons:  uint16(le.Uint32(misc[8:]) & 0x7FFF), // the five contest ranks, the misc substructure's ribbons
		OTID:     otid,
		Nick:     name(b[8 : 8+nameLen]), // outside the encrypted substructures
		Met:      misc[1],
		MetLevel: misc[2] & 0x7F,
		Ball:     uint8(le.Uint16(misc[2:]) >> 11 & 0xF), // originsInfo: metLevel 7 bits, metGame 4, pokeball 4, otGender 1
	}
	if m.Species == 0 {
		return Mon{}, false
	}
	m.Dex = NationalDex(m.Species)
	return m, true
}

// mon decodes one 100-byte party entry; ok is false for an empty slot or a failed checksum.
func mon(b []byte) (Mon, bool) {
	m, ok := box(b[:boxMonLen])
	if !ok {
		return Mon{}, false
	}
	le := binary.LittleEndian
	m.Status = StatusName(le.Uint32(b[0x50:]))
	m.Level, m.HP, m.MaxHP = b[0x54], le.Uint16(b[0x56:]), le.Uint16(b[0x58:])
	return m, true
}

// StatusName is status1 as the battle box shows it (include/constants/battle.h STATUS1_*).
func StatusName(s uint32) string {
	switch {
	case s&7 != 0:
		return "SLP"
	case s&(1<<3|1<<7) != 0: // poison, toxic
		return "PSN"
	case s&(1<<4) != 0:
		return "BRN"
	case s&(1<<5) != 0:
		return "FRZ"
	case s&(1<<6) != 0:
		return "PAR"
	}
	return ""
}
