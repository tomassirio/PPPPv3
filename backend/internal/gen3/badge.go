package gen3

import (
	"image"
	"image/color"
)

// Gym badges as the trainer card draws them: 8 badges of 2x2 tiles (16x16), 4 bits a pixel, one
// 16-colour palette, colour 0 transparent. Built in memory only: ROM-derived art is never written to
// disk or committed.

// badgeArt is each revision's tiles and palette (pret .sym: R/S gBadgesTiles, raw, and
// gBadgesPalette; Emerald sHoennTrainerCardBadges_Gfx, LZ77, and sHoennTrainerCardBadges_Pal).
var badgeArt = map[string][2]uint32{
	"AXVE0": {0x083B5AB8, 0x083B5F2C},
	"AXVE1": {0x083B5AD4, 0x083B5F48},
	"AXVE2": {0x083B5AD4, 0x083B5F48},
	"AXPE0": {0x083B5B10, 0x083B5F84},
	"AXPE1": {0x083B5B30, 0x083B5FA4},
	"AXPE2": {0x083B5B30, 0x083B5FA4},
	"BPEE0": {0x0856F5CC, 0x0856F4EC},
}

const badgeTiles = 8 * 4 * 32 // 8 badges, 4 tiles each, 32 bytes a tile

// badgeTint colours each badge: the card draws all eight in greys, so this is our colour on the
// game's shapes (the badges' familiar colours), multiplied into the greys; the black outline stays.
var badgeTint = [8]color.NRGBA{
	{200, 168, 128, 255}, // Stone: brown-grey
	{240, 144, 88, 255},  // Knuckle: orange
	{248, 208, 96, 255},  // Dynamo: gold
	{248, 104, 56, 255},  // Heat: red-orange
	{232, 96, 112, 255},  // Balance: rose
	{152, 200, 248, 255}, // Feather: sky blue
	{240, 128, 200, 255}, // Mind: pink
	{88, 152, 248, 255},  // Rain: blue
}

// tint multiplies the palette's greys (1–14) by c; transparent 0 and the outline 15 stay.
func tint(p color.Palette, c color.NRGBA) color.Palette {
	for i := 1; i < 15; i++ {
		r, g, b, a := p[i].RGBA()
		p[i] = color.NRGBA{uint8(r >> 8 * uint32(c.R) / 255), uint8(g >> 8 * uint32(c.G) / 255), uint8(b >> 8 * uint32(c.B) / 255), uint8(a >> 8)}
	}
	return p
}

// Badge is gym badge n (1 Stone .. 8 Rain), 16x16. ok is false for n outside 1–8, an unknown
// revision or a short ROM.
func Badge(rom []byte, n int) (*image.Paletted, bool) {
	r, ok := Identify(rom)
	if !ok || n < 1 || n > 8 {
		return nil, false
	}
	at := badgeArt[string(rom[0xAC:0xB0])+string('0'+rom[0xBC])]
	pal, ok1 := span(rom, at[1], 32)
	gfx, ok2 := span(rom, at[0], badgeTiles)
	if r.Game == Emerald {
		z, ok := from(rom, at[0])
		gfx, ok2 = lz77(z)
		ok2 = ok && ok2 && len(gfx) >= badgeTiles
	}
	if !ok1 || !ok2 {
		return nil, false
	}
	img := image.NewPaletted(image.Rect(0, 0, 16, 16), tint(palette16(pal), badgeTint[n-1]))
	for t := range 4 { // the sheet is 16 tiles wide, a badge 2x2 of them: top left, top right, bottom left, bottom right
		tile := gfx[(t/2*16+(n-1)*2+t%2)*32:]
		x0, y0 := t%2*8, t/2*8
		for i, b := range tile[:32] { // 4 bytes a row, the left pixel in the low nibble
			x, y := x0+i%4*2, y0+i/4
			img.SetColorIndex(x, y, b&0x0F)
			img.SetColorIndex(x+1, y, b>>4)
		}
	}
	return img, true
}
