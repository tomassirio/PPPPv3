package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"maps"
	"slices"
	"strings"
)

// Writes for the Nuzlocke rules (Never Taxi): Pokémon out of the party and the PC boxes, living ones
// from the boxes up into an empty party, and a nickname. Like PCItems and BoxMon they are built from
// a read and applied between two frames while the player is free on the overworld.

// ErrNoMon: no Pokémon with that key in the party or the boxes.
var ErrNoMon = errors.New("no such Pokémon")

// ErrNoLiving: Tidy would leave the party with no living Pokémon (the game cannot run on one).
var ErrNoLiving = errors.New("no living Pokémon left for the party")

const (
	partyLen  = 100 // struct Pokemon
	partyMax  = 6
	mailNone  = 0xFF // MAIL_NONE
	mailCount = 16   // MAIL_COUNT: SaveBlock1 mail[], 0x24 bytes each (R/S 0x2B4C, Emerald 0x2BE0)
	mailLen   = 0x24 // struct Mail
	shedinja  = 303  // internal species: max HP 1
	nickBytes = nameLen
)

// party is where the live party is: gPlayerPartyCount and gPlayerParty (gen3.go).
func party(g Game) (count, at uint32) {
	if g == Emerald {
		return eParty, eParty + ePartySkip
	}
	return rsParty, rsParty + rsPartySkip
}

// storageAt is the PC boxes' first slot: PokemonStorage.boxes, after the u8 currentBox and padding.
func storageAt(g Game, read func(addr, n uint32) []byte) (uint32, bool) {
	if g != Emerald {
		return rsFamily.storage + 4, true
	}
	p := read(eFamily.storage, 4)
	if len(p) != 4 {
		return 0, false
	}
	at := binary.LittleEndian.Uint32(p)
	return at + 4, inEWRAM(at, 4+boxesLen)
}

// Tidy is the write that takes every Pokémon in gone out of the party (the rest shift up, as the
// game's CompactPartySlots leaves it) and the PC boxes (the slot zeroed, as ZeroBoxMonData does), and
// then, when no living Pokémon is left in the party (eggs are not living), moves living ones from
// the boxes into it, box 1 slot 1 first, until it holds six: the party wipe rule. A moved Pokémon
// gets its party half the way the game's BoxMonToMon makes it: level from its experience, stats
// from base stats, IVs, EVs and nature, full HP, no status, no mail. moved is how many came up.
// A party Pokémon taken out that held mail frees its SaveBlock1 mail slot, as ClearMail leaves it.
// Nothing to do: no writes. ErrNoLiving rather than a party with no living Pokémon; ErrNoGame as BoxMon.
func Tidy(rom []byte, read func(addr, n uint32) []byte, gone []Key) (ws []Write, moved int, err error) {
	r, ok := Identify(rom)
	if !ok {
		return nil, 0, ErrNoGame
	}
	countAt, partyAt := party(r.Game)
	storage, ok := storageAt(r.Game, read)
	if !ok {
		return nil, 0, ErrNoGame
	}
	c := read(countAt, 1)
	if len(c) != 1 || c[0] > partyMax {
		return nil, 0, ErrNoGame
	}
	n := int(c[0])
	p := read(partyAt, partyLen*partyMax)
	if len(p) != partyLen*partyMax {
		return nil, 0, ErrNoGame
	}
	p = bytes.Clone(p) // read may hand back memory it reuses
	boxes := read(storage, boxesLen)
	if len(boxes) != boxesLen {
		return nil, 0, ErrNoGame
	}
	boxes = bytes.Clone(boxes)
	key := func(b []byte) Key { le := binary.LittleEndian; return Key{le.Uint32(b), le.Uint32(b[4:])} }

	var kept [][]byte
	var mails []byte // mail slots of the party Pokémon taken out
	living := false
	for i := range n {
		e := p[partyLen*i : partyLen*(i+1)]
		if slices.Contains(gone, key(e)) {
			if e[0x55] < mailCount {
				mails = append(mails, e[0x55])
			}
			continue
		}
		kept = append(kept, e)
		if m, ok := mon(e); ok && !m.Egg {
			living = true
		}
	}
	changedBoxes := map[int]bool{}
	empty := make([]byte, boxMonLen)
	for i := 0; i < boxesLen; i += boxMonLen {
		b := boxes[i : i+boxMonLen]
		if !bytes.Equal(b, empty) && slices.Contains(gone, key(b)) {
			copy(b, empty)
			changedBoxes[i] = true
		}
	}
	for i := 0; !living && len(kept) < partyMax && i < boxesLen; i += boxMonLen {
		b := boxes[i : i+boxMonLen]
		m, ok := box(b)
		if !ok || m.Egg {
			continue
		}
		e, ok := partyMon(r, rom, b)
		if !ok {
			return nil, 0, ErrNoSpecies
		}
		kept = append(kept, e)
		moved++
		copy(b, empty)
		changedBoxes[i] = true
	}
	if moved > 0 {
		living = true
	}
	if len(kept) == n && len(changedBoxes) == 0 {
		return nil, 0, nil
	}
	if len(kept) != n || moved > 0 {
		if !living {
			return nil, 0, ErrNoLiving
		}
		out := make([]byte, partyLen*partyMax)
		for i, e := range kept {
			copy(out[partyLen*i:], e)
		}
		ws = append(ws, Write{partyAt, out}, Write{countAt, []byte{byte(len(kept))}})
	}
	for _, i := range slices.Sorted(maps.Keys(changedBoxes)) {
		ws = append(ws, Write{storage + uint32(i), bytes.Clone(boxes[i : i+boxMonLen])})
	}
	if len(mails) > 0 {
		save1, off := uint32(rsSave1), uint32(0x2B4C)
		if r.Game == Emerald {
			b := read(eSave1, 4)
			if len(b) != 4 {
				return nil, 0, ErrNoGame
			}
			save1, off = binary.LittleEndian.Uint32(b), 0x2BE0
			if !inEWRAM(save1, off+mailCount*mailLen) {
				return nil, 0, ErrNoGame
			}
		}
		empty := bytes.Repeat([]byte{0xFF}, 18+8)     // words (EC_EMPTY_WORD), playerName (EOS)
		empty = append(empty, 0, 0, 0, 0, 1, 0, 0, 0) // trainerId, species 1 (Bulbasaur), itemId 0
		for _, i := range mails {
			ws = append(ws, Write{save1 + off + uint32(i)*mailLen, empty})
		}
	}
	return ws, moved, nil
}

// partyMon is the 100-byte party entry of box Pokémon b (CalculateMonStats, pret src/pokemon.c).
func partyMon(r ROM, rom, b []byte) ([]byte, bool) {
	le := binary.LittleEndian
	pid, otid := le.Uint32(b), le.Uint32(b[4:])
	var data [48]byte
	for i := 0; i < 48; i += 4 {
		le.PutUint32(data[i:], le.Uint32(b[0x20+i:])^pid^otid)
	}
	o := orders[pid%24]
	growth, evs, misc := data[12*o[0]:], data[12*o[2]:], data[12*o[3]:]
	sp, exp, ivs := le.Uint16(growth), le.Uint32(growth[4:]), le.Uint32(misc[4:])
	base, ok := span(rom, r.baseStats+28*uint32(sp), 28)
	if !ok || sp == 0 || sp >= speciesCount {
		return nil, false
	}
	level := uint32(1) // GetLevelFromBoxMonExp
	for level <= maxLevel {
		e, ok := span(rom, r.expTables+4*(uint32(base[19])*(maxLevel+1)+level), 4)
		if !ok {
			return nil, false
		}
		if le.Uint32(e) > exp {
			break
		}
		level++
	}
	level--
	iv := func(s int) uint32 { return ivs >> (5 * s) & 31 }
	stat := func(s int) uint32 { return (2*uint32(base[s])+iv(s)+uint32(evs[s])/4)*level/100 + 5 }
	out := make([]byte, partyLen)
	copy(out, b)
	out[0x54], out[0x55] = byte(level), mailNone
	hp := (2*uint32(base[0])+iv(0)+uint32(evs[0])/4)*level/100 + level + 10
	if sp == shedinja {
		hp = 1
	}
	le.PutUint16(out[0x56:], uint16(hp))
	le.PutUint16(out[0x58:], uint16(hp))
	nature := int(pid % 25) // gNatureStatTable: up nature/5, down nature%5, in the order Atk, Def, Spe, SpA, SpD
	for s := 1; s <= 5; s++ {
		v := stat(s)
		switch {
		case nature/5 == nature%5:
		case s-1 == nature/5:
			v = v * 110 / 100
		case s-1 == nature%5:
			v = v * 90 / 100
		}
		le.PutUint16(out[0x58+2*s:], uint16(v))
	}
	return out, true
}

// Nickname is the write that renames the Pokémon k in the party or the boxes: nick, from
// EncodeName, into its 10 nickname bytes. They are outside the encrypted substructures, so the
// checksum stays. ErrNoMon when no Pokémon has that key, ErrNoGame as BoxMon.
func Nickname(g Game, read func(addr, n uint32) []byte, k Key, nick []byte) ([]Write, error) {
	le := binary.LittleEndian
	countAt, partyAt := party(g)
	storage, ok := storageAt(g, read)
	if !ok {
		return nil, ErrNoGame
	}
	c, p := read(countAt, 1), read(partyAt, partyLen*partyMax)
	if len(c) != 1 || c[0] > partyMax || len(p) != partyLen*partyMax {
		return nil, ErrNoGame
	}
	for i := range int(c[0]) {
		if e := p[partyLen*i:]; (Key{le.Uint32(e), le.Uint32(e[4:])}) == k {
			return []Write{{partyAt + uint32(partyLen*i) + 8, nick}}, nil
		}
	}
	boxes := read(storage, boxesLen)
	if len(boxes) != boxesLen {
		return nil, ErrNoGame
	}
	for i := 0; i < boxesLen; i += boxMonLen {
		b := boxes[i:]
		if (Key{le.Uint32(b), le.Uint32(b[4:])}) == k && !bytes.Equal(b[:boxMonLen], make([]byte, boxMonLen)) {
			return []Write{{storage + uint32(i) + 8, nick}}, nil
		}
	}
	return nil, ErrNoMon
}

// nameEncode is what a typed nickname may hold, in the games' character set (pret charmap.txt).
var nameEncode = func() map[rune]byte {
	m := map[rune]byte{' ': 0x00, '!': 0xAB, '?': 0xAC, '.': 0xAD, '-': 0xAE, '\'': 0xB4, '♂': 0xB5, '♀': 0xB6, ',': 0xB8, '/': 0xBA}
	for i := range 10 {
		m['0'+rune(i)] = 0xA1 + byte(i)
	}
	for i := range 26 {
		m['A'+rune(i)], m['a'+rune(i)] = 0xBB+byte(i), 0xD5+byte(i)
	}
	return m
}()

// EncodeName is a nickname in the games' character set, 10 bytes padded with 0xFF; ok is false for
// an empty name, one over 10 characters or one with a character the naming screen does not offer.
func EncodeName(s string) ([]byte, bool) {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) == 0 || len(r) > nickBytes {
		return nil, false
	}
	out := bytes.Repeat([]byte{0xFF}, nickBytes)
	for i, c := range r {
		b, ok := nameEncode[c]
		if !ok {
			return nil, false
		}
		out[i] = b
	}
	return out, true
}

// Areas are a cartridge's region map sections (the Nuzlocke rules' areas): which one each map
// belongs to (its header's regionMapSectionId), their names (gRegionMapEntries) and the ones with
// wild Pokémon.
type Areas struct {
	of    [][]uint8
	names []string
	wild  []Section
}

// Section is an area with wild Pokémon and its box on the region map grid (gRegionMapEntries' x, y,
// width, height: the cells of hoenn.ts' grid, MapW x MapH).
type Section struct {
	ID   uint8  `json:"id"`
	Name string `json:"name"`
	X    uint8  `json:"x"`
	Y    uint8  `json:"y"`
	W    uint8  `json:"w"`
	H    uint8  `json:"h"`
}

// ReadAreas reads Areas out of rom; ok is false for an unknown revision or a table off the ROM.
func ReadAreas(rom []byte) (Areas, bool) {
	r, ok := Identify(rom)
	if !ok {
		return Areas{}, false
	}
	tab, sections := rsZones, 88
	if r.Game == Emerald {
		tab, sections = eZones, 213
	}
	var a Areas
	for id := range sections {
		nameAt, ok1 := pointer(rom, r.mapSections+8*uint32(id)+4, 0) // struct RegionMapLocation: x, y, width, height, name
		raw, ok2 := from(rom, nameAt)
		if !ok1 || !ok2 {
			return Areas{}, false
		}
		a.names = append(a.names, strings.ReplaceAll(title(name(raw[:min(32, len(raw))])), " Of ", " of "))
	}
	for g, maps := range tab {
		group, ok := pointer(rom, r.mapGroups, g)
		if !ok {
			return Areas{}, false
		}
		row := make([]uint8, len(maps))
		for n := range maps {
			mh, ok1 := pointer(rom, group, n)
			head, ok2 := span(rom, mh, 0x18)
			if !ok1 || !ok2 {
				return Areas{}, false
			}
			row[n] = head[0x14]
		}
		a.of = append(a.of, row)
	}
	seen := map[uint8]bool{}
	for h := 0; ; h++ { // the wild encounter headers: mapGroup, mapNum, ...; 0xFF ends them
		hdr, ok := span(rom, r.wild+uint32(wildHeader*h), 2)
		if !ok {
			return Areas{}, false
		}
		if hdr[0] == 0xFF {
			break
		}
		id, ok := a.Of(int8(hdr[0]), int8(hdr[1]))
		if !ok || seen[id] || int(id) >= sections {
			continue
		}
		seen[id] = true
		box, _ := span(rom, r.mapSections+8*uint32(id), 4)
		a.wild = append(a.wild, Section{ID: id, Name: a.names[id], X: box[0], Y: box[1], W: box[2], H: box[3]})
	}
	slices.SortFunc(a.wild, func(x, y Section) int { return int(x.ID) - int(y.ID) })
	return a, true
}

// Wild is the areas with wild Pokémon, by id.
func (a Areas) Wild() []Section { return a.wild }

// NewAreas is Areas from a table: of[group][num] is the map's area, names[id] the area's name, wild
// the areas with wild Pokémon.
func NewAreas(of [][]uint8, names []string, wild ...Section) Areas {
	return Areas{of: of, names: names, wild: wild}
}

// Of is the area of map group.num; ok is false for a map the table lacks.
func (a Areas) Of(group, num int8) (uint8, bool) {
	if group < 0 || int(group) >= len(a.of) || num < 0 || int(num) >= len(a.of[group]) {
		return 0, false
	}
	return a.of[group][num], true
}

// Name is area id's name ("Route 104", "Petalburg Woods"); "" for none.
func (a Areas) Name(id uint8) string {
	if int(id) >= len(a.names) {
		return ""
	}
	return a.names[id]
}
