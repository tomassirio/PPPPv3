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

// mon decodes one 100-byte party entry; ok is false for an empty slot or a failed checksum.
func mon(b []byte) (Mon, bool) {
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
	growth, misc := data[12*o[0]:], data[12*o[3]:]
	m := Mon{
		Personality: pid,
		Species:     le.Uint16(growth),
		Level:       b[0x54],
		HP:          le.Uint16(b[0x56:]),
		MaxHP:       le.Uint16(b[0x58:]),
		Egg:         le.Uint32(misc[4:])>>30&1 == 1,
	}
	if m.Species == 0 {
		return Mon{}, false
	}
	return m, true
}
