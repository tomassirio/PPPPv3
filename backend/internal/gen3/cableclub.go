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

// clubScripts are where each revision's Cable Club scripts pick up after the attendant's menus
// (pret's .sym files, symbols branch; the bytes checked on the ROMs). Emerald's labels each set
// VAR_0x8004 and go on to the save and the link; Ruby and Sapphire's battle path calls its mode
// menu 16 bytes into 1A3EF2, so it resumes 21 bytes in, after the call, with VAR_0x8004 set here.
type clubScripts struct {
	trade, battle, multi, mix uint32
	save                      uint32 // R/S: Common_EventScript_SaveGame, called before the battle path resumes
	str2, str3                uint32 // gStringVar2 (the welcome) and gStringVar3 (the script)
}

var clubs = map[string]clubScripts{
	// CableClub_EventScript_TradeCenter past its party check (copyvar, call
	// CheckPartyTradeRequirements, compare, goto_if: +21; PatchTradeOne lets one Pokémon trade),
	// _SingleBattleMode, _MultiBattleMode, _RecordCorner.
	"BPEE0": {0x082770B2 + 21, 0x08276F23, 0x08276F55, 0x082771DB, 0, 0x02021DC4, 0x02021EC4},
	// OldaleTown_PokemonCenter_2F_EventScript_1A40FA (after the trade yes/no) past its party check
	// (call 1A41BB, compare, goto_if: +16), 1A3EF2+21, none, 1A4229.
	"AXVE0": {0x081A40FA + 16, 0x081A3EF2 + 21, 0, 0x081A4229, 0x0819F806, 0x020232CC, 0x020233CC},
	"AXVE1": {0x081A411A + 16, 0x081A3F12 + 21, 0, 0x081A4249, 0x0819F826, 0x020232CC, 0x020233CC},
	"AXVE2": {0x081A411A + 16, 0x081A3F12 + 21, 0, 0x081A4249, 0x0819F826, 0x020232CC, 0x020233CC},
	"AXPE0": {0x081A408A + 16, 0x081A3E82 + 21, 0, 0x081A41B9, 0x0819F796, 0x020232CC, 0x020233CC},
	"AXPE1": {0x081A40AA + 16, 0x081A3EA2 + 21, 0, 0x081A41D9, 0x0819F7B6, 0x020232CC, 0x020233CC},
	"AXPE2": {0x081A40AA + 16, 0x081A3EA2 + 21, 0, 0x081A41D9, 0x0819F7B6, 0x020232CC, 0x020233CC},
}

// attendant is the local id of kind's attendant (her index in the 2F's object events, plus one):
// Emerald's Direct Corner is the third; Ruby and Sapphire's Colosseum, Trade Center and Record
// Corner the first, second and third.
func attendant(g Game, kind string) byte {
	switch {
	case g == Emerald || kind == "mix":
		return 3
	case kind == "trade":
		return 2
	}
	return 1
}

// TalkWrites turn the player up to kind's attendant, show "Welcome to the <brand> Link Club!" and
// go straight into her own script past its menus: the game's save and link for the mode the
// Cable Club dialog picked. ok false when the game is not idle on the overworld, or the ROM
// revision has no addresses here.
func TalkWrites(rom []byte, read func(addr, n uint32) []byte, kind, brand string) ([]Write, bool) {
	r, known := Identify(rom)
	if !known {
		return nil, false
	}
	club, ok := clubs[string(rom[0xAC:0xB0])+string(rune('0'+rom[0xBC]))]
	if !ok {
		return nil, false
	}
	to := map[string]uint32{"trade": club.trade, "battle": club.battle, "multi": club.multi, "mix": club.mix}[kind]
	if to == 0 {
		return nil, false
	}
	rec, start, ok := scriptStart(r.Game, read)
	if !ok {
		return nil, false
	}
	le := binary.LittleEndian
	line := func(s string) []byte { return encodeGen3Text(s, len(s)) }
	text := append(line("Welcome to the "+brand), 0xFE)
	text = append(append(text, line("Link Club")...), 0xAB, 0xFF) // "!", then the end

	id := attendant(r.Game, kind)
	s := []byte{0x4F, 0xFF, 0, 0, 0, 0, 0}                          // applymovement PLAYER, [face_up] (at the end)
	s = append(s, 0x51, 0, 0)                                       // waitmovement 0
	s = append(s, 0x16, 0x0F, 0x80, id, 0, 0x16, 0x07, 0x80, id, 0) // VAR_LAST_TALKED, VAR_0x8007: her
	s = le.AppendUint32(append(s, 0x67), club.str2)                 // message: the welcome
	s = append(s, 0x66, 0x28, 30, 0)                                // waitmessage; delay 30
	trampoline := le.AppendUint32([]byte{0x05}, club.str3)          // the record: goto the script
	if r.Game != Emerald && kind == "battle" {
		// R/S battle: the save is called, and returns to a script; its texts may reuse the string
		// buffers, so that part waits in the record: call SaveGame; setvar VAR_0x8004, 1 (single);
		// goto past the mode menu.
		s = le.AppendUint32(append(s, 0x05), rec+invasionScriptInRecord+5)
		trampoline = le.AppendUint32(append(trampoline, 0x04), club.save)
		trampoline = append(trampoline, 0x16, 0x04, 0x80, 1, 0)
		trampoline = le.AppendUint32(append(trampoline, 0x05), to)
	} else {
		s = le.AppendUint32(append(s, 0x05), to)
	}
	le.PutUint32(s[3:], club.str3+uint32(len(s)))
	s = append(s, 0x01, 0xFE) // face_up, step_end
	return append([]Write{
		{Addr: club.str2, Data: text},
		{Addr: club.str3, Data: s},
		{Addr: rec + invasionScriptInRecord, Data: trampoline},
	}, start...), true
}
