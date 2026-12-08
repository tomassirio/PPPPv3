package gen3

import (
	"encoding/binary"
	"image"
	"image/color"
)

const (
	romBase    = 0x08000000
	frameBytes = 256 // 16x32 at 4 bits a pixel: 2x4 tiles of 8x8, row-major
	walkFrames = 9   // standing down, up, left; then two walk frames each for down, up, left
)

// PlayerSheet cuts the player's walking frames (gender 0 Brendan, 1 May) out of the ROM: 9 frames
// of 16x32 in a row, in the game's own palette, colour 0 transparent. Right is left mirrored, as the
// game does: the drawer flips it. ok is false for a revision gen3 does not know or a short ROM.
// Built in memory only: ROM-derived art is never written to disk or committed.
func PlayerSheet(rom []byte, gender uint8) (*image.Paletted, bool) {
	r, ok := Identify(rom)
	if !ok {
		return nil, false
	}
	pic, pal := r.brendanPic-romBase, r.brendanPal-romBase
	if gender == 1 {
		pic, pal = r.mayPic-romBase, r.mayPal-romBase
	}
	if int(pic)+walkFrames*frameBytes > len(rom) || int(pal)+32 > len(rom) {
		return nil, false
	}
	five := func(c uint16) uint8 { v := uint8(c & 31); return v<<3 | v>>2 }
	p := make(color.Palette, 16)
	p[0] = color.NRGBA{}
	for i := 1; i < 16; i++ {
		c := binary.LittleEndian.Uint16(rom[pal+uint32(2*i):])
		p[i] = color.NRGBA{five(c), five(c >> 5), five(c >> 10), 255}
	}
	img := image.NewPaletted(image.Rect(0, 0, walkFrames*16, 32), p)
	for f := range walkFrames {
		for t := range 8 {
			tile := rom[pic+uint32(f*frameBytes+t*32):]
			x0, y0 := f*16+t%2*8, t/2*8
			for i := range 32 { // 4 bytes a row, the left pixel in the low nibble
				x, y := x0+i%4*2, y0+i/4
				img.SetColorIndex(x, y, tile[i]&0x0F)
				img.SetColorIndex(x+1, y, tile[i]>>4)
			}
		}
	}
	return img, true
}
