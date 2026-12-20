package gen3

import (
	"encoding/binary"
	"strings"
)

// Spot is a tile on a map: where a Cable Club dig lands.
type Spot struct {
	Group, Num int8
	X, Y       int16
}

// counterX is the column of the attendant that serves kind on a Pokémon Center's 2F (pret's
// OldaleTown_PokemonCenter_2F map.json, the same in every Center): Emerald serves trade, battles and
// records at one counter (the Direct Corner, x 10); Ruby and Sapphire have one per room (Colosseum 4,
// Trade Center 7, Record Corner 10). The player talks to them across the counter, two tiles below.
func counterX(g Game, kind string) int16 {
	if g == Emerald {
		return 10
	}
	switch kind {
	case "trade":
		return 7
	case "mix":
		return 10
	}
	return 4
}

const counterY = 4

// CableClubSpot is the tile facing kind's attendant in the Pokémon Center the player would wake up
// in after a blackout (SaveBlock1.lastHealLocation, the town outside it): the one they stand in, if
// they are in a Center already; Oldale Town's when they have healed at none yet (home).
func CableClubSpot(g Game, read func(addr, n uint32) []byte, kind string) (Spot, bool) {
	save1, ok := save1Of(g, read)
	if !ok {
		return Spot{}, false
	}
	b := read(save1, 0x24)
	if len(b) != 0x24 {
		return Spot{}, false
	}
	town := ""
	here := MapKey(g, int8(b[4]), int8(b[5])) // SaveBlock1.location
	if i := strings.Index(here, "_POKEMON_CENTER_"); i > 0 {
		town = here[:i]
	} else {
		town = strings.TrimSuffix(MapKey(g, int8(b[0x1C]), int8(b[0x1D])), "@E") // lastHealLocation
	}
	group, num, ok := mapOf(g, town+"_POKEMON_CENTER_2F")
	if !ok {
		if group, num, ok = mapOf(g, "MAP_OLDALE_TOWN_POKEMON_CENTER_2F"); !ok {
			return Spot{}, false
		}
	}
	return Spot{group, num, counterX(g, kind), counterY}, true
}

// mapOf is MapKey backwards: key's group and number, with or without Emerald's "@E".
func mapOf(g Game, key string) (int8, int8, bool) {
	tab := rsMapKeys
	if g == Emerald {
		tab = eMapKeys
	}
	for gi, row := range tab {
		for ni, k := range row {
			if strings.TrimSuffix(k, "@E") == key {
				return int8(gi), int8(ni), true
			}
		}
	}
	return 0, 0, false
}

func save1Of(g Game, read func(addr, n uint32) []byte) (uint32, bool) {
	if g != Emerald {
		return rsSave1, true
	}
	p := read(eSave1, 4)
	if len(p) != 4 {
		return 0, false
	}
	a := binary.LittleEndian.Uint32(p)
	return a, inEWRAM(a, save1Len)
}

// DigWrites run `[setvar …;] warpteleport to; end` on the overworld: the player spins out and lands on to
// (Teleport's warp, the closest the field has to a dig that takes you somewhere chosen). No
// waitstate: nothing wakes it after the map loads, and a context left waiting refuses the next
// script. ok false when the game is not idle on the overworld.
func DigWrites(g Game, read func(addr, n uint32) []byte, to Spot) ([]Write, bool) {
	recAddr, start, ok := scriptStart(g, read)
	if !ok {
		return nil, false
	}
	var s []byte
	if g == Emerald {
		// setvar VAR_CABLE_CLUB_TUTORIAL_STATE, 2: the 2F's frame script greets a first visit with the
		// Wireless Club tutorial, whose walk_up, walk_up (made for the stairs) would walk the player
		// through the attendant.
		s = []byte{0x16, 0xCD, 0x40, 2, 0}
	}
	s = append(s, 0x3D, byte(to.Group), byte(to.Num), 0xFF, 0, 0, 0, 0, 0x02)
	binary.LittleEndian.PutUint16(s[len(s)-5:], uint16(to.X))
	binary.LittleEndian.PutUint16(s[len(s)-3:], uint16(to.Y))
	return append([]Write{{Addr: recAddr + invasionScriptInRecord, Data: s}}, start...), true
}

// FaceUpWrites turn the player to face up (the attendant, after a dig) with
// `applymovement PLAYER, [face_up, step_end]; waitmovement 0; release; end`.
func FaceUpWrites(g Game, read func(addr, n uint32) []byte) ([]Write, bool) {
	recAddr, start, ok := scriptStart(g, read)
	if !ok {
		return nil, false
	}
	at := recAddr + invasionScriptInRecord
	s := []byte{0x4F, 0xFF, 0, 0, 0, 0, 0, 0x51, 0, 0, 0x6C, 0x02, 0x01, 0xFE}
	binary.LittleEndian.PutUint32(s[3:], at+12)
	return append([]Write{{Addr: at, Data: s}}, start...), true
}
