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

// scene draws map group 0, num in every look.
func scene(rom []byte, r ROM, num int) ([]*image.Paletted, bool) {
	le := binary.LittleEndian
	if num < 0 {
		return nil, false
	}
	group, ok1 := pointer(rom, r.mapGroups, 0)
	at, ok2 := pointer(rom, group, num)
	layout, ok3 := pointer(rom, at, 0)
	l, ok4 := span(rom, layout, 0x18)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return nil, false
	}
	w, h := int(int32(le.Uint32(l))), int(int32(le.Uint32(l[4:])))
	if w < sceneCols || h < sceneRows || w > 256 || h > 256 {
		return nil, false
	}
	grid, ok1 := span(rom, le.Uint32(l[0xC:]), 2*w*h)
	set, ok2 := readTiles(rom, l)
	if !ok1 || !ok2 {
		return nil, false
	}
	x0, y0 := liveliest(grid, w, h)
	img := image.NewPaletted(image.Rect(0, 0, SceneW, SceneH), nil)
	for i := range sceneCols * sceneRows {
		tx, ty := i%sceneCols, i/sceneCols
		k, id := 0, uint32(le.Uint16(grid[2*((y0+ty)*w+x0+tx):])&gridMetatile)
		if id >= primaryTiles {
			k, id = 1, id-primaryTiles
		}
		m, ok := span(rom, set.metas[k]+16*id, 16)
		if !ok {
			return nil, false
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
	var imgs []*image.Paletted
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
	return imgs, true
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
