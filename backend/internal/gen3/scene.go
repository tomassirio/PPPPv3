package gen3

import (
	"encoding/binary"
	"image"
	"image/color"
	"slices"
)

// SceneW and SceneH are a zone's picture: one GBA screen, 15 by 10 of the map's tiles.
const (
	SceneW, SceneH = 240, 160
	sceneCols      = SceneW / 16
	sceneRows      = SceneH / 16

	// SceneMargin is how many tiles of the map's border FullScene draws on each side.
	SceneMargin = 16
)

// SceneLooks are the looks Scenes draws each zone in, in this order: the game's own colours, then
// each side's, tinted as the consoles tint them (tint.go).
var SceneLooks = []string{"", "magma", "aqua"}

// Scenes is a screen of every zone as the game draws its map, from the ROM's layouts and tiles
// (outline.go has the structs): zone Zones[i] in look SceneLooks[j] is picture i*len(SceneLooks)+j.
// Nobody stands there and the tiles that move show their first frame. Built in memory only, like
// RegionMap: ROM-derived art is never written to disk or committed.
func Scenes(rom []byte) ([]*image.Paletted, bool) {
	r, ok := Identify(rom)
	if !ok {
		return nil, false
	}
	outdoors := rsZones[0]
	if r.Game == Emerald {
		outdoors = eZones[0]
	}
	var out []*image.Paletted
	for _, z := range Zones {
		imgs, ok := scene(rom, r, slices.Index(outdoors, z.ID))
		if !ok {
			return nil, false
		}
		out = append(out, imgs...)
	}
	return out, true
}

// FullScene is zone's whole map in every look, with SceneMargin tiles of its border round it, as the game
// draws past an edge: wherever a player stands there is a picture round them. ground is a tile to stand
// on near the middle, in map tiles, for one whose own is not known.
func FullScene(rom []byte, zone string) (imgs []*image.Paletted, ground image.Point, ok bool) {
	r, ok := Identify(rom)
	if !ok {
		return nil, ground, false
	}
	outdoors := rsZones[0]
	if r.Game == Emerald {
		outdoors = eZones[0]
	}
	return sceneSized(rom, r, 0, slices.Index(outdoors, zone), true)
}

// scene draws map group 0, num in every look at 15x10 tiles (240x160).
func scene(rom []byte, r ROM, num int) ([]*image.Paletted, bool) {
	imgs, _, ok := sceneSized(rom, r, 0, num, false)
	return imgs, ok
}

// sceneSized draws map group, num in every look: its liveliest screen, or (full) all of it in its border.
func sceneSized(rom []byte, r ROM, group, num int, full bool) (imgs []*image.Paletted, ground image.Point, ok bool) {
	le := binary.LittleEndian
	if num < 0 {
		return nil, ground, false
	}
	maps, ok1 := pointer(rom, r.mapGroups, group)
	at, ok2 := pointer(rom, maps, num)
	layout, ok3 := pointer(rom, at, 0)
	l, ok4 := span(rom, layout, 0x18)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return nil, ground, false
	}
	w, h := int(int32(le.Uint32(l))), int(int32(le.Uint32(l[4:])))
	if w < sceneCols || h < sceneRows || w > 256 || h > 256 {
		return nil, ground, false
	}
	grid, ok1 := span(rom, le.Uint32(l[0xC:]), 2*w*h)
	set, ok2 := readTiles(rom, l)
	if !ok1 || !ok2 {
		return nil, ground, false
	}
	at0 := func(x, y int) uint16 { return le.Uint16(grid[2*(y*w+x):]) }
	cols, rows := sceneCols, sceneRows
	var x0, y0 int
	var border []byte
	if full {
		if border, ok = span(rom, le.Uint32(l[8:]), 8); !ok {
			return nil, ground, false
		}
		cols, rows, x0, y0 = w+2*SceneMargin, h+2*SceneMargin, -SceneMargin, -SceneMargin
		ground = openGround(at0, w, h)
	} else {
		x0, y0 = liveliest(grid, w, h)
	}
	img := image.NewPaletted(image.Rect(0, 0, cols*16, rows*16), nil)
	for i := range cols * rows {
		tx, ty := i%cols, i/cols
		x, y := x0+tx, y0+ty
		var cell uint16
		if x >= 0 && x < w && y >= 0 && y < h {
			cell = at0(x, y)
		} else { // the border: 2x2 metatiles, over and over
			cell = le.Uint16(border[2*((y&1)*2+x&1):])
		}
		k, id := 0, uint32(cell&gridMetatile)
		if id >= primaryTiles {
			k, id = 1, id-primaryTiles
		}
		m, ok := span(rom, set.metas[k]+16*id, 16)
		if !ok {
			return nil, ground, false
		}
		for j := range 8 { // the bottom layer's four tiles, then the top's over them
			e := le.Uint16(m[2*j:])
			tile, pal := int(e&0x3FF), byte(e>>12)
			for p := range 64 {
				px, py := p%8, p/8
				sx, sy := px, py
				if e&0x400 != 0 {
					sx = 7 - px
				}
				if e&0x800 != 0 {
					sy = 7 - py
				}
				b := 32*tile + 4*sy + sx/2
				if b >= len(set.tiles) {
					continue
				}
				if c := set.tiles[b] >> (4 * (sx % 2)) & 15; c != 0 {
					img.SetColorIndex(16*tx+j%2*8+px, 16*ty+j%4/2*8+py, pal<<4|c)
				}
			}
		}
	}
	for _, look := range SceneLooks {
		pals := make(color.Palette, 0, 256)
		for _, p := range set.pals {
			if look != "" {
				p = blend(p, tintTo[look], tintWeight)
			}
			for c := range 16 {
				pals = append(pals, bgr555(le.Uint16(p[2*c:])))
			}
		}
		imgs = append(imgs, &image.Paletted{Pix: img.Pix, Stride: img.Stride, Rect: img.Rect, Palette: pals})
	}
	return imgs, ground, true
}

// openGround is the tile nearest the middle of a w by h map that one can stand on: no collision (bits
// 10-11 of its cell), at the land's elevation (3, in bits 12-15). The middle itself on a map with none.
func openGround(cell func(x, y int) uint16, w, h int) image.Point {
	mid := image.Pt(w/2, h/2)
	best, far := mid, w*w+h*h
	for y := range h {
		for x := range w {
			d := (x-mid.X)*(x-mid.X) + (y-mid.Y)*(y-mid.Y)
			if c := cell(x, y); c&0xC00 == 0 && c>>12 == 3 && d < far {
				best, far = image.Pt(x, y), d
			}
		}
	}
	return best
}

// liveliest is the corner of the screen of a w by h map with the most different metatiles on it:
// the houses, not the trees round them.
func liveliest(grid []byte, w, h int) (x0, y0 int) {
	best := 0
	for y := range h - sceneRows + 1 {
		for x := range w - sceneCols + 1 {
			var seen [gridMetatile + 1]bool
			n := 0
			for i := range sceneCols * sceneRows {
				id := binary.LittleEndian.Uint16(grid[2*((y+i/sceneCols)*w+x+i%sceneCols):]) & gridMetatile
				if !seen[id] {
					seen[id] = true
					n++
				}
			}
			if n > best {
				x0, y0, best = x, y, n
			}
		}
	}
	return x0, y0
}
