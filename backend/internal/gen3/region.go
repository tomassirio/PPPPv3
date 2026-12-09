package gen3

import (
	"encoding/binary"
	"image"
)

// The region map: the picture of Hoenn the Pokénav and the fly map draw. Built in memory only:
// ROM-derived art is never written to disk or committed.

const (
	// MapW and MapH are the map-section grid the games lay over the picture (pret
	// region_map_layout.h): one section a cell, one 8x8 tile of the picture.
	MapW, MapH = 28, 15
	regionSide = 64    // the background is affine: 64x64 one-byte tile numbers, tiles at 8 bits a pixel
	regionPal0 = 0x70  // its colours are loaded from BG colour 112 on (LoadPalette(..., 0x70, ...))
	regionX0   = 1 * 8 // the grid starts a tile in (MAPCURSOR_X_MIN 1) ...
	regionY0   = 2 * 8 // ... and two down (MAPCURSOR_Y_MIN 2)
)

// RegionMap is the region map's picture cut to the map-section grid: MapW·8 x MapH·8 pixels, cell
// (x, y) at (8x, 8y). The three games draw the same one. ok is false for an unknown revision or a
// short ROM.
func RegionMap(rom []byte) (*image.Paletted, bool) {
	r, ok := Identify(rom)
	if !ok {
		return nil, false
	}
	gfxZ, ok1 := from(rom, r.regionGfx)
	mapZ, ok2 := from(rom, r.regionMap)
	pal, ok3 := span(rom, r.regionPal, 64)
	if !ok1 || !ok2 || !ok3 {
		return nil, false
	}
	gfx, ok1 := lz77(gfxZ)
	tiles, ok2 := lz77(mapZ)
	if !ok1 || !ok2 || len(tiles) < regionSide*regionSide {
		return nil, false
	}
	p := append(palette16(pal), palette16(pal[32:])...)  // 32 colours
	p[16] = bgr555(binary.LittleEndian.Uint16(pal[32:])) // palette16 made it transparent; only colour 0 is
	img := image.NewPaletted(image.Rect(0, 0, MapW*8, MapH*8), p)
	for y := range MapH * 8 {
		for x := range MapW * 8 {
			sx, sy := x+regionX0, y+regionY0
			i := int(tiles[sy/8*regionSide+sx/8])*64 + sy%8*8 + sx%8
			if i < len(gfx) && gfx[i] >= regionPal0 && gfx[i] < regionPal0+32 {
				img.SetColorIndex(x, y, gfx[i]-regionPal0)
			} // else colour 0, transparent
		}
	}
	return img, true
}
