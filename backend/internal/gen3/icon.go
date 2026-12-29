package gen3

import (
	"image"
	"image/color"
	"slices"
)

// MonIcon is National Dex species dex's party menu icon: its two frames, 32x32 each, side by side, colour
// 0 transparent. ok is false for no such species or an unknown revision. In memory only, like the sprites.
func MonIcon(rom []byte, dex uint16) (*image.Paletted, bool) {
	const species = 440 // the length of gMonIconTable, whose palette numbers come right after it
	r, ok := Identify(rom)
	if !ok || dex < 1 {
		return nil, false
	}
	internal := uint32(0)
	for s := uint16(1); s < species; s++ {
		if NationalDex(s) == dex {
			internal = uint32(s)
			break
		}
	}
	if internal == 0 {
		return nil, false
	}
	at, ok1 := pointer(rom, r.monIcons, int(internal))
	n, ok2 := span(rom, r.monIcons+4*species+internal, 1)
	if !ok1 || !ok2 {
		return nil, false
	}
	tiles, ok1 := span(rom, at, 2*16*32) // 4bpp, 4x4 tiles a frame
	pal, ok2 := span(rom, r.monIconPals+32*uint32(n[0]), 32)
	if !ok1 || !ok2 {
		return nil, false
	}
	img := image.NewPaletted(image.Rect(0, 0, 64, 32), palette16(pal))
	for i := range 2 * 16 * 64 {
		tile, p := i/64, i%64
		img.SetColorIndex(tile/16*32+tile%4*8+p%8, tile%16/4*8+p/8, tiles[i/2]>>(4*(i%2))&15)
	}
	return img, true
}

// Gravestone is one of Mt. Pyre's, 16x16, cut out of the grass it stands on.
func Gravestone(rom []byte) (*image.Paletted, bool) {
	const group, num, x, y = 24, 22, 13, 33 // the summit, a stone in the front row with bare grass to its right
	r, ok := Identify(rom)
	if !ok {
		return nil, false
	}
	imgs, _, ok := sceneSized(rom, r, group, num, true)
	at := image.Pt((x+SceneMargin)*16, (y+SceneMargin)*16)
	if !ok || !at.Add(image.Pt(32, 16)).In(imgs[0].Rect) {
		return nil, false
	}
	pal := slices.Clone(imgs[0].Palette)
	pal[0] = color.NRGBA{}
	out := image.NewPaletted(image.Rect(0, 0, 16, 16), pal)
	grass := map[uint8]bool{}
	for i := range 256 {
		grass[imgs[0].ColorIndexAt(at.X+16+i%16, at.Y+i/16)] = true
	}
	for i := range 256 {
		if c := imgs[0].ColorIndexAt(at.X+i%16, at.Y+i/16); !grass[c] {
			out.Pix[i] = c
		}
	}
	return out, true
}
