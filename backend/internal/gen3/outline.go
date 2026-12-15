package gen3

import "encoding/binary"

// The turf borders (docs/superpowers/specs/2026-12-15-turf-borders-design.md): where a land walker
// may stand on a map, from the ROM's map layout, and the edges between those tiles and the rest.
//
// pret (pokeruby, pokeemerald include/global.fieldmap.h, include/fieldmap.h):
//   - struct MapHeader: mapLayout at +0x00 (gMapGroups[group][num]).
//   - struct MapLayout: width (s32) +0x00, height (s32) +0x04, border +0x08, map +0x0C,
//     primaryTileset +0x10, secondaryTileset +0x14.
//   - The map: one u16 per tile, MAPGRID_METATILE_ID_MASK 0x03FF, MAPGRID_COLLISION_MASK 0x0C00
//     (non-zero: impassable), MAPGRID_ELEVATION_MASK 0xF000.
//   - struct Tileset: metatileAttributes at +0x10 in all three (the callback after it: a Thumb
//     pointer, odd, as the ROM test sees). A metatile's behavior is its attribute's low byte; ids below
//     NUM_METATILES_IN_PRIMARY (512) are the primary tileset's, the rest the secondary's.
const (
	gridMetatile  = 0x03FF
	gridCollision = 0x0C00
	primaryTiles  = 512
)

// Metatile behaviors (include/constants/metatile_behaviors.h, the same numbers in all three games).
// water keeps a walker off a tile with no collision bit: the waters
// MetatileBehavior_IsSurfableWaterOrUnderwater accepts (the elevation mismatch is what stops a walker
// there). Ledges (MB_JUMP_*) carry the collision bit themselves. doors carry it too, yet the player
// walks into them (TryDoorWarp): MB_NON_ANIMATED_DOOR 0x60, MB_ANIMATED_DOOR 0x69.
var (
	water = map[byte]bool{
		0x10: true, 0x11: true, 0x12: true, 0x13: true, 0x14: true, 0x15: true, // pond, interior deep, deep, waterfall, Sootopolis deep, ocean
		0x19: true, 0x22: true, 0x2A: true, // no surfacing, seaweed, seaweed no surfacing
		0x50: true, 0x51: true, 0x52: true, 0x53: true, // currents
	}
	doors = map[byte]bool{0x60: true, 0x69: true}
)

// Walkable is a map's tiles, row by row: true where a land walker may stand.
type Walkable struct {
	W, H int
	Ok   []bool
}

func (m Walkable) at(x, y int) (ok, in bool) {
	if x < 0 || y < 0 || x >= m.W || y >= m.H {
		return false, false
	}
	return m.Ok[y*m.W+x], true
}

// ReadWalkable reads map group, num's layout from the ROM. ok is false for an unknown revision or a
// layout that points off the ROM.
func ReadWalkable(rom []byte, group, num int) (Walkable, bool) {
	r, ok := Identify(rom)
	if !ok || group < 0 || num < 0 {
		return Walkable{}, false
	}
	le := binary.LittleEndian
	g, ok1 := pointer(rom, r.mapGroups, group)
	hdr, ok2 := pointer(rom, g, num)
	lay, ok3 := pointer(rom, hdr, 0)
	l, ok4 := span(rom, lay, 0x18)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return Walkable{}, false
	}
	w, h := int(int32(le.Uint32(l))), int(int32(le.Uint32(l[4:])))
	if w <= 0 || h <= 0 || w > 256 || h > 256 {
		return Walkable{}, false
	}
	grid, ok1 := span(rom, le.Uint32(l[0xC:]), 2*w*h)
	var attrs [2]uint32
	for i, ts := range []uint32{le.Uint32(l[0x10:]), le.Uint32(l[0x14:])} {
		p, ok := pointer(rom, ts+0x10, 0)
		if !ok {
			return Walkable{}, false
		}
		attrs[i] = p
	}
	if !ok1 {
		return Walkable{}, false
	}
	out := Walkable{W: w, H: h, Ok: make([]bool, w*h)}
	for i := range out.Ok {
		v := le.Uint16(grid[2*i:])
		id, set := uint32(v&gridMetatile), attrs[0]
		if id >= primaryTiles {
			id, set = id-primaryTiles, attrs[1]
		}
		a, ok := span(rom, set+2*id, 2)
		if !ok {
			return Walkable{}, false
		}
		out.Ok[i] = doors[a[0]] || v&gridCollision == 0 && !water[a[0]]
	}
	return out, true
}

// Edge is one straight run of border, in tiles: from tile (X, Y) N tiles long. Side says where the
// walkable tile is: 'u' or 'd' (a horizontal run on the line above row Y: the walker's row is Y-1,
// up, or Y, down) and 'l' or 'r' (a vertical run on the line left of column X: the walker's column
// is X-1, left, or X, right).
type Edge struct {
	X, Y, N int
	Side    byte
}

// Edges is every border between a walkable tile and a blocked one, merged into runs. Tiles outside
// the map count as neither: a connection to the next map draws no line at the seam.
func Edges(m Walkable) []Edge {
	var out []Edge
	// run extends the last edge when e continues it, else starts a new one.
	run := func(e Edge, horizontal bool) {
		if n := len(out); n > 0 {
			p := &out[n-1]
			if p.Side == e.Side && ((horizontal && p.Y == e.Y && p.X+p.N == e.X) || (!horizontal && p.X == e.X && p.Y+p.N == e.Y)) {
				p.N++
				return
			}
		}
		out = append(out, e)
	}
	// side is the walkable side of the line between tiles a and b, 0 when there is no border.
	side := func(ax, ay, bx, by int, first, second byte) byte {
		a, ina := m.at(ax, ay)
		b, inb := m.at(bx, by)
		switch {
		case !ina || !inb || a == b:
			return 0
		case a:
			return first
		}
		return second
	}
	for y := 1; y < m.H; y++ { // horizontal lines, row by row
		for x := range m.W {
			if s := side(x, y-1, x, y, 'u', 'd'); s != 0 {
				run(Edge{x, y, 1, s}, true)
			}
		}
	}
	for x := 1; x < m.W; x++ { // vertical lines, column by column
		for y := range m.H {
			if s := side(x-1, y, x, y, 'l', 'r'); s != 0 {
				run(Edge{x, y, 1, s}, false)
			}
		}
	}
	return out
}
