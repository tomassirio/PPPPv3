package gen3

import "encoding/binary"

// The turf borders (docs/superpowers/specs/2026-12-15-turf-borders-design.md): where a land walker
// may stand on a map, from the ROM's map layout, and the edges between those tiles and the rest.
//
// pret (pokeruby, pokeemerald include/global.fieldmap.h, include/fieldmap.h):
//   - struct MapHeader: mapLayout at +0x00, connections at +0x0C (gMapGroups[group][num]).
//   - struct MapLayout: width (s32) +0x00, height (s32) +0x04, border +0x08, map +0x0C,
//     primaryTileset +0x10, secondaryTileset +0x14.
//   - struct MapConnections: count (s32) +0x00, connections +0x04; struct MapConnection (12 bytes):
//     direction (u8) +0x00, offset (s32, tiles along the edge) +0x04, mapGroup +0x08, mapNum +0x09.
//     CONNECTION_SOUTH 1, NORTH 2, WEST 3, EAST 4 (5, 6: dive and emerge).
//   - The map: one u16 per tile, MAPGRID_METATILE_ID_MASK 0x03FF, MAPGRID_COLLISION_MASK 0x0C00
//     (non-zero: impassable), MAPGRID_ELEVATION_MASK 0xF000.
//   - struct Tileset: metatiles at +0x0C, metatileAttributes at +0x10 in all three (the callback
//     after it: a Thumb pointer, odd, as the ROM test sees). Ids below NUM_METATILES_IN_PRIMARY (512)
//     are the primary tileset's, the rest the secondary's.
//   - A metatile is 8 tile entries (u16, tile id 0x03FF): 4 bottom, 4 top. Its attribute's low byte
//     is the behavior, bits 12-13 the layer type: METATILE_LAYER_TYPE_COVERED (1) draws both layers
//     under the player (tall grass); NORMAL (0) and SPLIT (2) draw the top one over them.
const (
	gridMetatile  = 0x03FF
	gridCollision = 0x0C00
	primaryTiles  = 512
	layerCovered  = 1
)

// Metatile behaviors (include/constants/metatile_behaviors.h, the same numbers in all three games).
// water keeps a walker off a tile with no collision bit: the waters
// MetatileBehavior_IsSurfableWaterOrUnderwater accepts (the elevation mismatch is what stops a walker
// there). passable tiles carry the collision bit yet are no border: the ledges (MB_JUMP_EAST..
// MB_JUMP_SOUTHWEST 0x38–0x3F: a walker hops them, and a line along every ledge only cluttered the
// routes). Doors stay blocked, so a building is outlined whole.
var (
	water = map[byte]bool{
		0x10: true, 0x11: true, 0x12: true, 0x13: true, 0x14: true, 0x15: true, // pond, interior deep, deep, waterfall, Sootopolis deep, ocean
		0x19: true, 0x22: true, 0x2A: true, // no surfacing, seaweed, seaweed no surfacing
		0x50: true, 0x51: true, 0x52: true, 0x53: true, // currents
	}
	passable = map[byte]bool{
		0x38: true, 0x39: true, 0x3A: true, 0x3B: true, 0x3C: true, 0x3D: true, 0x3E: true, 0x3F: true,
	}
)

// The map's sides, as Walkable.Open indexes them.
const (
	north = iota
	south
	west
	east
)

// Walkable is a map's tiles, row by row: true where a land walker may stand. Open says, per side,
// which stretch of the map's edge goes on into a connected map (north, south, west, east; the first two W entries, the
// others H); the rest of the edge meets the map's border blocks, which nobody walks on.
type Walkable struct {
	W, H int
	Ok   []bool
	Open [4][]bool
}

// at is whether a walker may stand on tile x, y: outside the map, on a connected stretch of its edge
// only (where the next map carries on), never past a corner.
func (m Walkable) at(x, y int) bool {
	in := func(i, n int) bool { return i >= 0 && i < n }
	edge := func(side, i int) bool { return i < len(m.Open[side]) && m.Open[side][i] }
	switch {
	case in(x, m.W) && in(y, m.H):
		return m.Ok[y*m.W+x]
	case in(x, m.W) && y == -1:
		return edge(north, x)
	case in(x, m.W) && y == m.H:
		return edge(south, x)
	case in(y, m.H) && x == -1:
		return edge(west, y)
	case in(y, m.H) && x == m.W:
		return edge(east, y)
	}
	return false
}

// ReadWalkable reads map group, num's layout and connections from the ROM. ok is false for an
// unknown revision or a layout that points off the ROM.
func ReadWalkable(rom []byte, group, num int) (Walkable, bool) {
	r, ok := Identify(rom)
	if !ok || group < 0 || num < 0 {
		return Walkable{}, false
	}
	le := binary.LittleEndian
	header := func(group, num int) ([]byte, []byte, bool) { // the map header and its layout
		g, ok1 := pointer(rom, r.mapGroups, group)
		at, ok2 := pointer(rom, g, num)
		h, ok3 := span(rom, at, 0x10)
		if !ok1 || !ok2 || !ok3 {
			return nil, nil, false
		}
		l, ok := span(rom, le.Uint32(h), 0x18)
		return h, l, ok
	}
	hdr, l, ok := header(group, num)
	if !ok {
		return Walkable{}, false
	}
	w, h := int(int32(le.Uint32(l))), int(int32(le.Uint32(l[4:])))
	if w <= 0 || h <= 0 || w > 256 || h > 256 {
		return Walkable{}, false
	}
	grid, ok1 := span(rom, le.Uint32(l[0xC:]), 2*w*h)
	var attrs, tiles [2]uint32
	for i, ts := range []uint32{le.Uint32(l[0x10:]), le.Uint32(l[0x14:])} {
		a, ok1 := pointer(rom, ts+0x10, 0)
		t, ok2 := pointer(rom, ts+0x0C, 0)
		if !ok1 || !ok2 {
			return Walkable{}, false
		}
		attrs[i], tiles[i] = a, t
	}
	if !ok1 {
		return Walkable{}, false
	}
	out := Walkable{W: w, H: h, Ok: make([]bool, w*h)}
	for i := range out.Ok {
		v := le.Uint16(grid[2*i:])
		id, k := uint32(v&gridMetatile), 0
		if id >= primaryTiles {
			id, k = id-primaryTiles, 1
		}
		a, ok1 := span(rom, attrs[k]+2*id, 2)
		mt, ok2 := span(rom, tiles[k]+16*id, 16)
		if !ok1 || !ok2 {
			return Walkable{}, false
		}
		// A tile whose top layer is drawn over the player (a roof's back rows, a tree's canopy) counts
		// as blocked: the building or tree is outlined round all of it, as it looks.
		over := false
		for j := 4; j < 8 && le.Uint16(a)>>12&3 != layerCovered; j++ {
			over = over || le.Uint16(mt[2*j:])&gridMetatile != 0
		}
		out.Ok[i] = passable[a[0]] || v&gridCollision == 0 && !water[a[0]] && !over
	}
	out.Open = [4][]bool{make([]bool, w), make([]bool, w), make([]bool, h), make([]bool, h)}
	p := le.Uint32(hdr[0xC:])
	if p == 0 {
		return out, true
	}
	cs, ok := span(rom, p, 8)
	if !ok {
		return Walkable{}, false
	}
	n := int(int32(le.Uint32(cs)))
	if n < 0 || n > 16 {
		return Walkable{}, false
	}
	list, ok := span(rom, le.Uint32(cs[4:]), 12*n)
	if !ok {
		return Walkable{}, false
	}
	sides := map[byte]int{1: south, 2: north, 3: west, 4: east}
	for i := range n {
		c := list[12*i:]
		s, ok := sides[c[0]]
		if !ok {
			continue // dive, emerge
		}
		_, cl, ok := header(int(c[8]), int(c[9]))
		if !ok {
			return Walkable{}, false
		}
		length := int(int32(le.Uint32(cl))) // the connected map's width along north and south
		if s == west || s == east {
			length = int(int32(le.Uint32(cl[4:])))
		}
		for j, off := 0, int(int32(le.Uint32(c[4:]))); j < length; j++ {
			if k := off + j; k >= 0 && k < len(out.Open[s]) {
				out.Open[s][k] = true
			}
		}
	}
	return out, true
}

// Edge is one straight run of border, in tiles: from tile (X, Y) N tiles long. Side says where the
// walkable tile is: 'u' or 'd' (a horizontal run on the line above row Y: the walker's row is Y-1,
// up, or Y, down) and 'l' or 'r' (a vertical run on the line left of column X: the walker's column
// is X-1, left, or X, right). Ext says which ends turn an inner corner (bit 0 the start, bit 1 the
// end): the line there reaches one pixel further, so it meets the run around the corner instead of
// leaving a diagonal gap.
type Edge struct {
	X, Y, N int
	Side    byte
	Ext     byte
}

// Edges is every border between a walkable tile of the map and a tile nobody walks on, merged into
// runs. Past the map's edge, a connected stretch counts as walkable (no line at the seam) and the
// rest as blocked (the border blocks drawn beyond it).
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
	in := func(x, y int) bool { return x >= 0 && y >= 0 && x < m.W && y < m.H }
	// side is the walkable side of the line between tiles a and b, 0 when there is no border: only a
	// tile of the map gets one.
	side := func(ax, ay, bx, by int, first, second byte) byte {
		a, b := m.at(ax, ay), m.at(bx, by)
		switch {
		case a == b:
			return 0
		case a && in(ax, ay):
			return first
		case b && in(bx, by):
			return second
		}
		return 0
	}
	for y := 0; y <= m.H; y++ { // horizontal lines, row by row
		for x := range m.W {
			if s := side(x, y-1, x, y, 'u', 'd'); s != 0 {
				run(Edge{X: x, Y: y, N: 1, Side: s}, true)
			}
		}
	}
	for x := 0; x <= m.W; x++ { // vertical lines, column by column
		for y := range m.H {
			if s := side(x-1, y, x, y, 'l', 'r'); s != 0 {
				run(Edge{X: x, Y: y, N: 1, Side: s}, false)
			}
		}
	}
	// An end turns an inner corner when both tiles just past it, the walker's and the blocked one's,
	// are walkable: the border goes on around the corner, on the line across.
	for i := range out {
		e := &out[i]
		horizontal := e.Side == 'u' || e.Side == 'd'
		walk, block, start := e.Y, e.Y-1, e.X // the walker's row or column, the other, where the run starts
		switch e.Side {
		case 'u':
			walk, block = e.Y-1, e.Y
		case 'l':
			walk, block, start = e.X-1, e.X, e.Y
		case 'r':
			walk, block, start = e.X, e.X-1, e.Y
		}
		turns := func(at int) bool {
			if horizontal {
				return m.at(at, walk) && m.at(at, block)
			}
			return m.at(walk, at) && m.at(block, at)
		}
		if turns(start - 1) {
			e.Ext |= 1
		}
		if turns(start + e.N) {
			e.Ext |= 2
		}
	}
	return out
}
