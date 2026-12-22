package gen3

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
)

// The turf borders (docs/superpowers/specs/2026-12-15-turf-borders-design.md): a line round the
// trees of a map and along its closed edges, drawn from the ROM's map layout and tile art.
//
// pret (pokeruby, pokeemerald include/global.fieldmap.h, include/fieldmap.h):
//   - struct MapHeader: mapLayout at +0x00, connections at +0x0C (gMapGroups[group][num]).
//   - struct MapLayout: width (s32) +0x00, height (s32) +0x04, border +0x08, map +0x0C,
//     primaryTileset +0x10, secondaryTileset +0x14.
//   - struct MapConnections: count (s32) +0x00, connections +0x04; struct MapConnection (12 bytes):
//     direction (u8) +0x00, offset (s32, tiles along the edge) +0x04, mapGroup +0x08, mapNum +0x09.
//     CONNECTION_SOUTH 1, NORTH 2, WEST 3, EAST 4 (5, 6: dive and emerge).
//   - The map: one u16 per tile, MAPGRID_METATILE_ID_MASK 0x03FF, MAPGRID_COLLISION_MASK 0x0C00
//     (non-zero: impassable).
//   - struct Tileset: isCompressed +0x00, tiles +0x04 (4bpp, LZ77 when compressed), palettes +0x08
//     (16 of 16 BGR555 colours), metatiles +0x0C, metatileAttributes +0x10, in all three games.
//     Metatile ids below NUM_METATILES_IN_PRIMARY (512) are the primary tileset's; its tiles are
//     the first 512 (NUM_TILES_IN_PRIMARY), its palettes 0-5 (NUM_PALS_IN_PRIMARY), the secondary's
//     the rest.
//   - A metatile is 8 tile entries (tile 0x03FF, h-flip 0x0400, v-flip 0x0800, palette 0xF000):
//     4 bottom, 4 top, each 2x2 in reading order. Its attribute's low byte is the behavior, bits
//     12-13 the layer type: METATILE_LAYER_TYPE_COVERED (1) draws both layers under the player.
const (
	gridMetatile  = 0x03FF
	gridCollision = 0x0C00
	primaryTiles  = 512
	primaryPals   = 6
	layerCovered  = 1
	// Thick is the line's width in game pixels; Reach how far past a map's edge its neighbours are
	// cut, in tiles (the game draws 7 beyond the camera's centre column, fewer up and down).
	Thick = 2
	Reach = 8
)

// Metatile behaviors (include/constants/metatile_behaviors.h, the same numbers in all three games).
// water keeps a walker off a tile with no collision bit: the waters
// MetatileBehavior_IsSurfableWaterOrUnderwater accepts. ledges (MB_JUMP_EAST..MB_JUMP_SOUTHWEST)
// carry the collision bit yet a walker hops them.
var (
	water = map[byte]bool{
		0x10: true, 0x11: true, 0x12: true, 0x13: true, 0x14: true, 0x15: true, // pond, interior deep, deep, waterfall, Sootopolis deep, ocean
		0x19: true, 0x22: true, 0x2A: true, // no surfacing, seaweed, seaweed no surfacing
		0x50: true, 0x51: true, 0x52: true, 0x53: true, // currents
	}
	ledges = map[byte]bool{0x38: true, 0x39: true, 0x3A: true, 0x3B: true, 0x3C: true, 0x3D: true, 0x3E: true, 0x3F: true}
)

// The map's sides, as Link.Side names them.
const (
	North = iota
	South
	West
	East
)

// Outline is a map's turf border as a picture, W x H game pixels (16 a tile): Px is true where the
// line is. Links are the maps its edges carry on into.
type Outline struct {
	W, H  int
	Px    []bool
	Links []Link
}

// Link is a connection: the map that goes on past Side, Offset tiles along it, and its size in tiles.
type Link struct {
	Side, Offset int
	Group, Num   int
	W, H         int
}

// At is where the linked map's top left tile falls in the tiles of the map it links from, w x h.
func (l Link) At(w, h int) (x, y int) {
	switch l.Side {
	case North:
		return l.Offset, -l.H
	case South:
		return l.Offset, h
	case West:
		return -l.W, l.Offset
	}
	return w, l.Offset
}

// Band is the part of the linked map within Reach tiles of the seam: x, y, w, h in its tiles.
func (l Link) Band() (x, y, w, h int) {
	x, y, w, h = 0, 0, l.W, l.H
	switch l.Side {
	case North:
		y = max(0, l.H-Reach)
	case South:
		h = min(l.H, Reach)
	case West:
		x = max(0, l.W-Reach)
	case East:
		w = min(l.W, Reach)
	}
	return x, y, w - x, h - y
}

// art is a metatile drawn: its 16x16 colours, which come from a top layer drawn over the player
// (any: over), its behavior.
type art struct {
	px   [256]color.RGBA
	top  [256]bool
	over bool
	beh  byte
}

// tileset is what a map layout draws with: its two tilesets' tiles and palettes side by side, and
// where each one's metatiles and attributes are (primary, secondary).
type tileset struct {
	tiles        []byte
	pals         [16][palBytes]byte
	metas, attrs [2]uint32
}

// readTiles is the tilesets of the MapLayout l.
func readTiles(rom, l []byte) (tileset, bool) {
	le := binary.LittleEndian
	var s tileset
	for i, ts := range []uint32{le.Uint32(l[0x10:]), le.Uint32(l[0x14:])} {
		t, ok := span(rom, ts, 0x14)
		if !ok {
			return s, false
		}
		var raw []byte
		if t[0] != 0 {
			src, ok1 := from(rom, le.Uint32(t[4:]))
			raw, ok = lz77(src)
			ok = ok && ok1
		} else {
			raw, ok = span(rom, le.Uint32(t[4:]), 32*primaryTiles)
		}
		pp, ok2 := span(rom, le.Uint32(t[8:]), 16*palBytes)
		if !ok || !ok2 {
			return s, false
		}
		if i == 0 { // the primary's tiles fill their 512, short or long
			full := make([]byte, 32*primaryTiles)
			copy(full, raw)
			raw = full
		}
		s.tiles = append(s.tiles, raw...)
		lo, hi := 0, primaryPals
		if i == 1 {
			lo, hi = primaryPals, 16
		}
		for p := lo; p < hi; p++ {
			copy(s.pals[p][:], pp[palBytes*p:])
		}
		s.metas[i], s.attrs[i] = le.Uint32(t[0xC:]), le.Uint32(t[0x10:])
	}
	return s, true
}

// ReadOutline draws map group, num's border from the ROM. ok is false for an unknown revision or
// data that points off the ROM.
//
// Only trees and the map's closed edges get a line (the user: not round buildings, signs, fences,
// rocks or tall grass). A tree is a metatile a walker can't stand on, or whose top layer is drawn
// over them (a canopy), with mostly green art apart from the ground's colours (the commonest
// metatile walked on); its solid pixels are those not in the ground's colours, so the line follows
// the round canopy, not the tile grid. The line is the walkable pixels within Thick of a tree pixel
// or of an edge with no connection beyond it.
func ReadOutline(rom []byte, group, num int) (Outline, bool) {
	r, ok := Identify(rom)
	if !ok || group < 0 || num < 0 {
		return Outline{}, false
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
		return Outline{}, false
	}
	w, h := int(int32(le.Uint32(l))), int(int32(le.Uint32(l[4:])))
	if w <= 0 || h <= 0 || w > 256 || h > 256 {
		return Outline{}, false
	}
	grid, ok := span(rom, le.Uint32(l[0xC:]), 2*w*h)
	if !ok {
		return Outline{}, false
	}
	set, ok := readTiles(rom, l)
	if !ok {
		return Outline{}, false
	}
	tiles, metas, attrs := set.tiles, set.metas, set.attrs
	var pals [16][16]color.RGBA
	for p := range pals {
		for c := range 16 {
			v := le.Uint16(set.pals[p][2*c:])
			pals[p][c] = color.RGBA{uint8(v&31) << 3, uint8(v>>5&31) << 3, uint8(v>>10&31) << 3, 255}
		}
	}
	cache := map[uint16]*art{}
	meta := func(id uint16) (*art, bool) {
		if a, ok := cache[id]; ok {
			return a, true
		}
		k, i := 0, uint32(id)
		if i >= primaryTiles {
			k, i = 1, i-primaryTiles
		}
		m, ok1 := span(rom, metas[k]+16*i, 16)
		at, ok2 := span(rom, attrs[k]+2*i, 2)
		if !ok1 || !ok2 {
			return nil, false
		}
		a := &art{beh: at[0]}
		covered := le.Uint16(at)>>12&3 == layerCovered
		for j := range 8 {
			e := le.Uint16(m[2*j:])
			tile, pal := int(e&0x3FF), int(e>>12)
			ox, oy := j%2*8, j%4/2*8
			for py := range 8 {
				for px := range 8 {
					sx, sy := px, py
					if e&0x400 != 0 {
						sx = 7 - px
					}
					if e&0x800 != 0 {
						sy = 7 - py
					}
					c := byte(0)
					if b := 32*tile + 4*sy + sx/2; b < len(tiles) {
						c = tiles[b] >> (4 * (sx % 2)) & 15
					}
					if j >= 4 && c == 0 {
						continue // the top layer's transparent pixels
					}
					a.px[(oy+py)*16+ox+px] = pals[pal][c]
					if j >= 4 && !covered {
						a.over, a.top[(oy+py)*16+ox+px] = true, true
					}
				}
			}
		}
		cache[id] = a
		return a, true
	}
	// Where a walker may stand, and the ground: the commonest metatile stood on with nothing over it.
	stand := make([]bool, w*h)
	arts := make([]*art, w*h)
	count := map[uint16]int{}
	groundID, best := uint16(0), 0
	for i := range stand {
		v := le.Uint16(grid[2*i:])
		id := v & gridMetatile
		a, ok := meta(id)
		if !ok {
			return Outline{}, false
		}
		arts[i] = a
		stand[i] = ledges[a.beh] || v&gridCollision == 0 && !water[a.beh]
		if stand[i] && !a.over {
			count[id]++
			if n := count[id]; n > best || n == best && id < groundID {
				groundID, best = id, n
			}
		}
	}
	ground := map[color.RGBA]bool{}
	if best > 0 {
		for _, c := range cache[groundID].px {
			ground[c] = true
		}
	}
	// Trees: on a tile nobody stands on, its pixels that aren't ground; on one under a canopy, the
	// canopy's (the top layer's: the ground beneath may be tall grass, whose colours aren't ground).
	W, H := 16*w, 16*h
	solid := make([]bool, W*H)
	for i, a := range arts {
		if stand[i] && !a.over {
			continue
		}
		var part [256]bool
		green, other := 0, 0
		for p, c := range a.px {
			part[p] = !stand[i] && !ground[c] || stand[i] && a.top[p]
			switch {
			case !part[p]:
			case int(c.G) >= int(c.R)+24 && int(c.G) >= int(c.B)+24:
				green++
			default:
				other++
			}
		}
		if green < 16 || green < other {
			continue // a building, sign, fence or rock: no line
		}
		x0, y0 := 16*(i%w), 16*(i/w)
		for p, on := range part {
			if on {
				solid[(y0+p/16)*W+x0+p%16] = true
			}
		}
	}
	// The connections, and which stretch of each edge they open.
	out := Outline{W: W, H: H, Px: make([]bool, W*H)}
	open := [4][]bool{make([]bool, w), make([]bool, w), make([]bool, h), make([]bool, h)}
	if p := le.Uint32(hdr[0xC:]); p != 0 {
		cs, ok := span(rom, p, 8)
		if !ok {
			return Outline{}, false
		}
		n := int(int32(le.Uint32(cs)))
		if n < 0 || n > 16 {
			return Outline{}, false
		}
		list, ok := span(rom, le.Uint32(cs[4:]), 12*n)
		if !ok {
			return Outline{}, false
		}
		sides := map[byte]int{1: South, 2: North, 3: West, 4: East}
		for i := range n {
			c := list[12*i:]
			s, ok := sides[c[0]]
			if !ok {
				continue // dive, emerge
			}
			_, cl, ok := header(int(c[8]), int(c[9]))
			if !ok {
				return Outline{}, false
			}
			k := Link{Side: s, Offset: int(int32(le.Uint32(c[4:]))), Group: int(c[8]), Num: int(c[9]),
				W: int(int32(le.Uint32(cl))), H: int(int32(le.Uint32(cl[4:])))}
			out.Links = append(out.Links, k)
			length := k.W
			if s == West || s == East {
				length = k.H
			}
			for j := range length {
				if t := k.Offset + j; t >= 0 && t < len(open[s]) {
					open[s][t] = true
				}
			}
		}
	}
	// hard is whether pixel x, y stops the eye: a tree's, or past an edge with no map beyond.
	hard := func(x, y int) bool {
		switch {
		case x >= 0 && y >= 0 && x < W && y < H:
			return solid[y*W+x]
		case x >= 0 && x < W && y < 0:
			return !open[North][x/16]
		case x >= 0 && x < W && y >= H:
			return !open[South][x/16]
		case y >= 0 && y < H && x < 0:
			return !open[West][y/16]
		case y >= 0 && y < H && x >= W:
			return !open[East][y/16]
		}
		return true
	}
	for y := range H {
		for x := range W {
			if !stand[y/16*w+x/16] || solid[y*W+x] {
				continue
			}
		near:
			for dy := -Thick; dy <= Thick; dy++ {
				for dx := -Thick; dx <= Thick; dx++ {
					if hard(x+dx, y+dy) {
						out.Px[y*W+x] = true
						break near
					}
				}
			}
		}
	}
	// Clear border pixels over trainers and permanent NPCs so lines never cut across their heads.
	// struct MapEvents (+0x00 objectEventCount, +0x04 objectEvents); ObjectEventTemplate is 24 B
	// (+0x01 graphicsId, +0x04 x s16, +0x06 y s16, +0x0C trainerType u16, +0x14 flagId u16).
	if ep := le.Uint32(hdr[4:]); ep != 0 {
		if ev, ok := span(rom, ep, 8); ok {
			if n := int(ev[0]); n > 0 && n <= 64 {
				if objs, ok := span(rom, le.Uint32(ev[4:]), 24*n); ok {
					for i := range n {
						o := objs[24*i:]
						gfx := o[1]
						// Skip small/removable field objects (Item Ball, Berry Tree, Cut Tree, Smash Rock, Strength Boulder).
						if gfx == 59 || gfx == 60 || gfx == 82 || gfx == 86 || gfx == 87 {
							continue
						}
						if le.Uint16(o[12:]) == 0 && le.Uint16(o[20:]) != 0 {
							continue // temporary story NPC: keep map border intact once gone
						}
						ox, oy := int(int16(le.Uint16(o[4:]))), int(int16(le.Uint16(o[6:])))
						for py := max(0, oy*16-8); py < min(H, oy*16+16); py++ {
							for px := max(0, ox*16); px < min(W, ox*16+16); px++ {
								out.Px[py*W+px] = false
							}
						}
					}
				}
			}
		}
	}
	return out, true
}

// PNG is the part x, y, w, h (in tiles) of the outline as a 1-bit PNG: white where the line is,
// transparent elsewhere. The browser tints it.
func (o Outline) PNG(x, y, w, h int) []byte {
	img := image.NewPaletted(image.Rect(0, 0, 16*w, 16*h), color.Palette{color.Transparent, color.White})
	for py := range 16 * h {
		for px := range 16 * w {
			if sx, sy := 16*x+px, 16*y+py; sx < o.W && sy < o.H && o.Px[sy*o.W+sx] {
				img.Pix[py*img.Stride+px] = 1
			}
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img) // a bytes.Buffer never fails
	return b.Bytes()
}
