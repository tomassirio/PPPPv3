package gen3

import (
	"bytes"
	"encoding/binary"
)

// The turf tint (docs/superpowers/specs/2026-12-15-turf-tint-design.md): a held zone's towns and
// routes drawn 20% toward its holder's colour, in the game's own palette buffers, BG tileset slots
// only. gPlttBufferUnfaded / gPlttBufferFaded from pret's .sym files (pokeruby.sym,
// pokeruby_rev1.sym, pokeruby_rev2.sym, pokesapphire*.sym likewise: every R/S revision agrees;
// pokeemerald.sym). The map's tileset palettes are BG 0..NUM_PALS_TOTAL-1 (include/fieldmap.h: 12 on
// R/S, 13 on Emerald; src/fieldmap.c LoadTilesetPalette): BG 13–15 (dialogue frame, text windows) and
// the OBJ palettes (256 colours on) are never touched.
const (
	rsUnfaded, rsFaded = 0x0202EAC8, 0x0202EEC8
	eUnfaded, eFaded   = 0x02037714, 0x02037B14
	rsTilesetPals      = 12
	eTilesetPals       = 13
	palBytes           = 32 // 16 colours, BGR555
)

// tintTo is each look's colour (R, G, B, 0–31) and tintWeight how much of it goes in (1/5: 20%).
var tintTo = map[string][3]int{"magma": {31, 4, 2}, "aqua": {2, 10, 31}}

const tintWeight = 5

// Tinter keeps one console's tint between frames: per BG palette, the game's own colours (base) and
// what Step wrote over them (out), and for which look. The zero value tints nothing yet.
type Tinter struct {
	pals [eTilesetPals]tintSlot
}

// tintSlot is one palette's tint: the game's own colours (base), what was written (out), for which look.
type tintSlot struct {
	look      string // "" when the slot is not ours
	base, out [palBytes]byte
}

// Step is the writes that keep the palettes tinted for looks (zone id → "magma"/"aqua") where the
// game stands now, read through read; run it between two frames. Only while the overworld runs on a
// town or route (map group 0, maps 0–49) of a zone with a look are the slots blended; elsewhere
// (indoors, caves, underwater, maps of no zone) the game loads its own palettes, and a slot still
// holding ours (a connection to a map with no look over the same tilesets) gets its base back.
// Battles and full-screen menus are never touched: callback2 is not CB2_Overworld there.
func (t *Tinter) Step(r ROM, read func(addr, n uint32) []byte, looks map[string]string) []Write {
	if len(looks) == 0 && !t.holds() { // nothing to tint, nothing to put back: no reads either
		return nil
	}
	le := binary.LittleEndian
	save1, main, unfaded, faded, n := uint32(rsSave1), uint32(rsMain), uint32(rsUnfaded), uint32(rsFaded), rsTilesetPals
	if r.Game == Emerald {
		p := read(eSave1, 4)
		if len(p) != 4 {
			return nil
		}
		save1, main, unfaded, faded, n = le.Uint32(p), eMain, eUnfaded, eFaded, eTilesetPals
		if !inEWRAM(save1, 8) {
			return nil
		}
	}
	if b := read(main+4, 4); len(b) != 4 || le.Uint32(b)&^1 != r.overworld {
		return nil
	}
	m := read(save1+4, 2)
	if len(m) != 2 {
		return nil
	}
	look := LookAt(r.Game, int8(m[0]), int8(m[1]), looks)
	u, f := read(unfaded, uint32(n*palBytes)), read(faded, uint32(n*palBytes))
	if len(u) != n*palBytes || len(f) != n*palBytes {
		return nil
	}
	return paint(t.pals[:n], look, tintWeight, unfaded, faded, u, f)
}

// paint is the writes that leave slots (consecutive palettes from unfaded / faded, whose colours
// now are u / f) blended 1/weight toward look's colour, or back to the game's own with look "".
// A slot whose colours are not what was written last holds the game's own, just loaded.
func paint(slots []tintSlot, look string, weight int, unfaded, faded uint32, u, f []byte) []Write {
	var ws []Write
	for i := range slots {
		p := &slots[i]
		cu, cf := u[i*palBytes:(i+1)*palBytes], f[i*palBytes:(i+1)*palBytes]
		mine := p.look != "" && bytes.Equal(cu, p.out[:])
		if mine && p.look == look {
			continue
		}
		if !mine { // the game's own colours, just loaded
			if look == "" {
				p.look = ""
				continue
			}
			copy(p.base[:], cu)
		}
		next := p.base
		if look != "" {
			next = blend(p.base, tintTo[look], weight)
		}
		at := uint32(i * palBytes)
		ws = append(ws, Write{unfaded + at, next[:]})
		if bytes.Equal(cf, cu) { // no fade or weather colour map at work: Faded shows Unfaded as is
			ws = append(ws, Write{faded + at, next[:]})
		}
		p.look, p.out = look, next
	}
	return ws
}

// LookAt is the look ("magma" or "aqua") map group, num shows under looks (zone id → look): only
// a town or route (map group 0, maps 0–49) of a zone with a look; "" anywhere else. The tint and the
// turf borders (outline.go) both follow it.
func LookAt(g Game, group, num int8, looks map[string]string) string {
	if group != 0 || num < 0 || num >= outdoorMaps {
		return ""
	}
	zone, ok := ZoneOf(g, group, num)
	if _, has := tintTo[looks[zone]]; !ok || !has {
		return ""
	}
	return looks[zone]
}

// holds says whether any slot may still hold our colours.
func (t *Tinter) holds() bool { return holding(t.pals[:]) }

func holding(slots []tintSlot) bool {
	for i := range slots {
		if slots[i].look != "" {
			return true
		}
	}
	return false
}

// blend moves every colour of a palette but the first (transparent; palette 0's is the backdrop)
// 1/weight of the way to to.
func blend(pal [palBytes]byte, to [3]int, weight int) [palBytes]byte {
	out := pal
	for c := 2; c < palBytes; c += 2 {
		v := int(binary.LittleEndian.Uint16(pal[c:]))
		ch := [3]int{v & 31, v >> 5 & 31, v >> 10 & 31}
		for k := range ch {
			ch[k] += (to[k] - ch[k]) / weight
		}
		binary.LittleEndian.PutUint16(out[c:], uint16(ch[0]|ch[1]<<5|ch[2]<<10))
	}
	return out
}
