package gen3

import "encoding/binary"

// The battle tint (docs/superpowers/specs/2026-12-15-battle-tint-design.md): a battle that starts on
// a town or route of a held, uncontested zone (the overworld tint's rule: the map the player stood
// on, which gSaveBlock1's location keeps through the battle) has its backdrop blended toward the
// holder's colour. pret src/battle_bg.c (DrawMainBattleBackground, both families) loads the
// battle environment's palette, backdrop and the platforms under the Pokémon, into BG palettes
// 2–4 (LoadCompressedPalette(..., BG_PLTT_ID(2), 3 * PLTT_SIZE_4BPP); pokeruby 0x20, 0x60); the
// text box is palette 0–1 and the HP boxes, Pokémon and trainers are sprites, so none of those
// change.
//
// The battle scene: gMain.callback2 is BattleMainCB2 (pret .sym: every R/S revision 0x0800F808,
// Emerald 0x08038420); not CB2_InitBattle's transition. Link battles, the Battle Tower and the
// Frontier, recorded battles, the Trainer Hill and secret bases never: their gBattleTypeFlags bits.
const (
	battleTintFirst = 2 // BG palettes 2–4
	battleTintPals  = 3
	battleTintW     = 4 // 1/4: 25%, a little more than the overworld's 20% over the plainer backdrop
	// BATTLE_TYPE_LINK, BATTLE_TOWER, then Emerald's DOME..PYRAMID, TOWER_LINK_MULTI, RECORDED,
	// RECORDED_LINK, TRAINER_HILL, SECRET_BASE (R/S's flags are a u16: the high bits mean nothing).
	noBattleTint = 1<<1 | 1<<8 | 0x3F<<16 | 1<<23 | 1<<24 | 1<<25 | 1<<26 | 1<<27
)

var battleMainCB2 = map[Game]uint32{Ruby: 0x0800F808, Sapphire: 0x0800F808, Emerald: 0x08038420}

// BattleTinter keeps one console's battle tint between frames. The zero value tints nothing yet.
type BattleTinter struct {
	pals [battleTintPals]tintSlot
}

// Step is the writes that keep a battle's backdrop tinted for looks (zone id → "magma"/"aqua");
// run it between two frames. Out of a battle scene a slot still holding ours gets its base back
// (the overworld loads its own palettes over them anyway).
func (t *BattleTinter) Step(r ROM, read func(addr, n uint32) []byte, looks map[string]string) []Write {
	if len(looks) == 0 && !holding(t.pals[:]) {
		return nil
	}
	le := binary.LittleEndian
	save1, main, flagsAt, flagsLen, unfaded, faded := uint32(rsSave1), uint32(rsMain), uint32(rsBattleTypeFlags), uint32(2), uint32(rsUnfaded), uint32(rsFaded)
	if r.Game == Emerald {
		p := read(eSave1, 4)
		if len(p) != 4 {
			return nil
		}
		save1, main, flagsAt, flagsLen, unfaded, faded = le.Uint32(p), eMain, eBattleTypeFlags, 4, eUnfaded, eFaded
		if !inEWRAM(save1, 8) {
			return nil
		}
	}
	look := ""
	cb, m, fl := read(main+4, 4), read(save1+4, 2), read(flagsAt, flagsLen)
	if len(cb) != 4 || len(m) != 2 || len(fl) != int(flagsLen) {
		return nil
	}
	flags := uint32(le.Uint16(fl))
	if flagsLen == 4 {
		flags = le.Uint32(fl)
	}
	if le.Uint32(cb)&^1 == battleMainCB2[r.Game] && flags&noBattleTint == 0 {
		if group, num := int8(m[0]), int8(m[1]); group == 0 && num >= 0 && num < outdoorMaps {
			if zone, ok := ZoneOf(r.Game, group, num); ok {
				if _, ok := tintTo[looks[zone]]; ok {
					look = looks[zone]
				}
			}
		}
	}
	at, n := uint32(battleTintFirst*palBytes), uint32(battleTintPals*palBytes)
	u, f := read(unfaded+at, n), read(faded+at, n)
	if len(u) != int(n) || len(f) != int(n) {
		return nil
	}
	return paint(t.pals[:], look, battleTintW, unfaded+at, faded+at, u, f)
}
