package gen3

import (
	"bytes"
	"encoding/binary"
	"image"
)

// The Pokémon that walks behind the player: who it is, how it feels, how it sounds, and the emotes over
// its head. The game knows nothing of it: /play draws it over the picture.

// ReadBuddy is the party's first Pokémon that can walk (no egg, not fainted): its National Dex number,
// 0 for none, its friendship, 0 to 255, and whether it is shiny. ok is false when the core gave nothing back.
func ReadBuddy(g Game, read func(addr, n uint32) []byte) (dex uint16, friendship uint8, shiny, ok bool) {
	at, skip := uint32(rsParty), uint32(rsPartySkip)
	if g == Emerald {
		at, skip = eParty, ePartySkip
	}
	b := read(at, skip+6*partyLen)
	if len(b) < int(skip+6*partyLen) {
		return 0, 0, false, false
	}
	for i := range min(int(b[0]), 6) {
		p := b[int(skip)+i*partyLen:][:partyLen]
		m, ok := mon(p)
		if !ok || m.Egg || m.HP == 0 {
			continue
		}
		// The growth substructure's word at 8: PP bonuses, friendship, two unused.
		word := binary.LittleEndian.Uint32(p[0x20+12*orders[m.Personality%24][0]+8:]) ^ m.Personality ^ m.OTID
		return m.Dex, uint8(word >> 8), m.Shiny, true
	}
	return 0, 0, false, true
}

// onFoot: a buddy walks behind you; it stays in its ball on a bike, on the water and under it.
func (g Gait) onFoot() bool { return g == GaitWalk || g == GaitRun }

// WithBuddy is w with the Pokémon walking behind the player; last is the read before, kept when the core
// gives nothing back.
func (w Where) WithBuddy(g Game, last Where, read func(addr, n uint32) []byte) Where {
	if !w.Gait.onFoot() {
		return w
	}
	var ok bool
	if w.Buddy, w.Friendship, w.BuddyShiny, ok = ReadBuddy(g, read); !ok {
		w.Buddy, w.Friendship, w.BuddyShiny = last.Buddy, last.Friendship, last.BuddyShiny
	}
	return w
}

// speciesOf is National Dex number dex's internal species, 0 for none.
func speciesOf(dex uint16) uint16 {
	for s := uint16(1); dex != 0 && s < speciesCount; s++ {
		if NationalDex(s) == dex {
			return s
		}
	}
	return 0
}

// cryIDsHead is how gSpeciesIdToCryId, the cries of internal species 277 on, begins: Treecko's line,
// then Torchic's. The same table in every cartridge.
var cryIDsHead = []byte{273 & 0xFF, 1, 274 & 0xFF, 1, 275 & 0xFF, 1, 270 & 0xFF, 1, 271 & 0xFF, 1, 272 & 0xFF, 1}

// CryOf is National Dex species dex's cry, as CryWAV takes it.
func CryOf(rom []byte, dex uint16) (int, bool) {
	s := int(speciesOf(dex))
	switch {
	case s == 0:
		return 0, false
	case s < 277:
		return s - 1, true
	}
	at := bytes.Index(rom, cryIDsHead)
	if at < 0 || at+2*(s-277)+2 > len(rom) {
		return 0, false
	}
	return int(binary.LittleEndian.Uint16(rom[at+2*(s-277):])), true
}

// Emotes are the three a character has over its head on the map, 16x16 each, side by side: a question
// mark, an exclamation mark, a heart.
//
// ponytail: Emerald's only (sEmotion_*Gfx, gObjectEventPal_Brendan and _Npc1, the palettes the game draws
// them with); pret has no names for Ruby and Sapphire's. picture() tries Emerald first.
func Emotes(rom []byte) (*image.Paletted, bool) {
	r, ok := Identify(rom)
	if !ok || r.Game != Emerald {
		return nil, false
	}
	const exclamation, question, heart, npc1Pal = 0x085505AC, 0x0855062C, 0x085506AC, 0x084AD8B8
	player, ok1 := span(rom, r.brendanPal, 32)
	npc, ok2 := span(rom, npc1Pal, 32)
	if !ok1 || !ok2 {
		return nil, false
	}
	img := image.NewPaletted(image.Rect(0, 0, 48, 16), append(palette16(player), palette16(npc)...))
	for n, e := range [3]struct {
		at   uint32
		bank uint8
	}{{question, 0}, {exclamation, 0}, {heart, 16}} {
		tiles, ok := span(rom, e.at, 4*32)
		if !ok {
			return nil, false
		}
		for i := range 4 * 64 { // 2x2 tiles, 4bpp
			if c := tiles[i/2] >> (4 * (i % 2)) & 15; c != 0 {
				img.SetColorIndex(16*n+i/64%2*8+i%8, i/128*8+i%64/8, e.bank+c)
			}
		}
	}
	return img, true
}
