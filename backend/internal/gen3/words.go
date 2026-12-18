package gen3

import (
	"encoding/binary"
	"strings"
	"unicode"
)

// WordLists are the words a cartridge names, for notes: the 386 Pokémon in National Dex order, the
// items (placeholders skipped) and the 354 moves, title-cased. Read from the ROM at runtime: never
// written to disk or committed.
type WordLists struct {
	Pokemon, Items, Moves []string
	MoveTypes             []string // Moves[i]'s type name (gBattleMoves: struct BattleMove, type at 2)
}

const (
	speciesCount = 412 // NUM_SPECIES: gSpeciesNames rows, SPECIES_NONE first, the 25 unused slots inside
	dexCount     = 386
	speciesLen   = 11
	moveCount    = 355 // MOVES_COUNT, MOVE_NONE first
	moveLen      = 13
	itemSize     = 44 // struct Item, the name first
	itemLen      = 14
)

// Words reads the note words out of rom. ok is false for a revision gen3 does not know or a short ROM.
func Words(rom []byte) (WordLists, bool) {
	r, ok := Identify(rom)
	if !ok {
		return WordLists{}, false
	}
	items := 349 // ITEMS_COUNT: Emerald adds FireRed's key items
	if r.Game == Emerald {
		items = 377
	}
	names, moves, table, dex, bm := r.speciesNames-romBase, r.moveNames-romBase, r.items-romBase, r.dexNums-romBase, r.battleMoves-romBase
	if int(names)+speciesCount*speciesLen > len(rom) || int(moves)+moveCount*moveLen > len(rom) || int(bm)+moveCount*12 > len(rom) ||
		int(table)+items*itemSize > len(rom) || int(dex)+2*(speciesCount-1) > len(rom) {
		return WordLists{}, false
	}
	var w WordLists
	byDex := make([]string, dexCount+1)
	for sp := uint32(1); sp < speciesCount; sp++ {
		n := binary.LittleEndian.Uint16(rom[dex+2*(sp-1):])
		if n >= 1 && n <= dexCount { // the unused slots map past 386
			byDex[n] = title(name(rom[names+sp*speciesLen:][:speciesLen]))
		}
	}
	w.Pokemon = byDex[1:]
	seen := map[string]bool{}
	for i := uint32(1); i < uint32(items); i++ {
		n := title(name(rom[table+i*itemSize:][:itemLen]))
		if n != "" && !strings.Contains(n, "?") && !seen[n] {
			seen[n] = true
			w.Items = append(w.Items, n)
		}
	}
	for i := uint32(1); i < moveCount; i++ {
		w.Moves = append(w.Moves, title(name(rom[moves+i*moveLen:][:moveLen])))
		w.MoveTypes = append(w.MoveTypes, TypeNames[min(int(rom[bm+i*12+2]), len(TypeNames)-1)])
	}
	return w, true
}

// ItemNames is every item's name by id, as Words reads them (the "????????" placeholders left out).
func ItemNames(rom []byte) (map[uint16]string, bool) {
	r, ok := Identify(rom)
	if !ok {
		return nil, false
	}
	items := 349
	if r.Game == Emerald {
		items = 377
	}
	table := r.items - romBase
	if int(table)+items*itemSize > len(rom) {
		return nil, false
	}
	out := map[uint16]string{}
	for i := uint32(1); i < uint32(items); i++ {
		if n := title(name(rom[table+i*itemSize:][:itemLen])); n != "" && !strings.Contains(n, "?") {
			out[uint16(i)] = n
		}
	}
	return out, true
}

// More of the games' character set than text needs, for item and move names (pret charmap.txt).
var nameChars = map[byte]string{
	0x1B: "é", 0xAB: "!", 0xAC: "?", 0xAD: ".", 0xAE: "-", 0xB0: "…", 0xB1: `"`, 0xB2: `"`,
	0xB3: "'", 0xB4: "'", 0xB5: "♂", 0xB6: "♀", 0xB8: ",", 0xBA: "/", 0xF0: ":",
	0xFA: " ", 0xFB: " ", 0xFE: " ",
}

// name decodes a fixed-length name field up to its 0xFF end. A 0xFC control code and its argument
// (R/S map section names break their line with one) read as a space.
func name(b []byte) string {
	var out strings.Builder
	for i := 0; i < len(b); i++ {
		c := b[i]
		if c == 0xFF {
			break
		}
		if c == 0xFC {
			out.WriteString(" ")
			i++
			continue
		}
		if s, ok := nameChars[c]; ok {
			out.WriteString(s)
		} else {
			out.WriteString(text([]byte{c}))
		}
	}
	return strings.Join(strings.Fields(out.String()), " ")
}

// title turns the games' capitals into words: BULBASAUR → Bulbasaur, POKé BALL → Poké Ball,
// DOUBLE-EDGE → Double-Edge, PORYGON2 → Porygon2. Initialisms stay: PP UP → PP Up, TM01, Teachy TV.
func title(s string) string {
	words := strings.Split(s, " ")
	for i, w := range words {
		if keepCaps[strings.TrimRight(w, "0123456789")] {
			continue
		}
		r := []rune(strings.ToLower(w))
		for j := range r {
			if j == 0 || strings.ContainsRune("-.", r[j-1]) {
				r[j] = unicode.ToUpper(r[j])
			}
		}
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}

var keepCaps = map[string]bool{"HP": true, "PP": true, "TM": true, "HM": true, "TV": true, "VS": true}
