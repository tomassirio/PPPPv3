// Package gen4 reads the one thing taken from HeartGold and SoulSilver: the Pokémon that walk behind
// their player, which Ruby, Sapphire and Emerald have no sprites for.
package gen4

import (
	"encoding/binary"
	"image"
	"image/color"
)

// FollowersSHA1 is the sha1 of the games' overworld sprites (the archive at a/0/8/1): the same file in the
// US HeartGold and SoulSilver. The admin page cuts it out of the .nds, which is 128 MB.
const FollowersSHA1 = "6190d96bea106745e0aab9f3011cb78f10d5c646"

const (
	species = 386 // Hoenn's games know no more
	first   = 297 // Bulbasaur's file in the archive; the people come before
	// Cell is a frame's side on a Follower sheet. Most sprites are 32x32: they stand at a cell's bottom middle.
	Cell   = 64
	frames = 8
)

// fileOf is species dex's file. They follow the National Dex, a second one after those with another look
// (the female's, Spiky-eared Pichu's) and 28 of Unown.
//
// ponytail: everyone gets the first look: the male's, Unown A, normal Deoxys.
func fileOf(dex int) int {
	n := first + dex - 1
	for _, d := range []int{3, 25, 154, 172, 202, 208, 214} {
		if dex > d {
			n++
		}
	}
	if dex > 201 {
		n += 27
	}
	return n
}

// Follower is National Dex species dex walking: two steps up, two down, two left, two right in a row, and
// the same shiny below. Colour 0 of each half is transparent.
func Follower(narc []byte, dex int) (img *image.Paletted, ok bool) {
	defer func() { // an offset past the end: not the archive it should be
		if recover() != nil {
			img, ok = nil, false
		}
	}()
	if dex < 1 || dex > species {
		return nil, false
	}
	u16 := func(b []byte, at int) int { return int(binary.LittleEndian.Uint16(b[at:])) }
	u32 := func(b []byte, at int) int { return int(binary.LittleEndian.Uint32(b[at:])) }

	// NARC: a header, the files' starts and ends (BTAF), their names (BTNF), the files (GMIF).
	names := 0x10 + u32(narc, 0x14)
	files := names + u32(narc, names+4) + 8
	entry := 0x1C + 8*fileOf(dex)
	b := narc[files+u32(narc, entry) : files+u32(narc, entry+4)]

	// BTX0 holds a TEX0: a dictionary of textures, one a frame in order, then their pixels, then two palettes.
	tex := b[u32(b, 0x10):]
	if string(b[:4]) != "BTX0" || string(tex[:4]) != "TEX0" {
		return nil, false
	}
	pixels, palettes := tex[u32(tex, 0x14):], tex[u32(tex, 0x38):]
	dict := tex[u16(tex, 0x0E):]
	one := dict[u16(dict, 6)+4:] // the first texture's parameters
	side := 8 << (u16(one, 2) >> 4 & 7)
	if dict[1] != frames || u16(one, 2)>>10&7 != 3 || side > Cell { // 3: 16 colours
		return nil, false
	}

	pal := make(color.Palette, 32)
	for i := range pal {
		if i%16 == 0 {
			pal[i] = color.NRGBA{}
			continue
		}
		c := u16(palettes, 2*i)
		five := func(c int) uint8 { return uint8(c&31<<3 | c&31>>2) }
		pal[i] = color.NRGBA{five(c), five(c >> 5), five(c >> 10), 255}
	}
	img = image.NewPaletted(image.Rect(0, 0, frames*Cell, 2*Cell), pal)
	for i := range frames * side * side {
		c := pixels[i/2] >> (4 * (i % 2)) & 15
		if c == 0 {
			continue
		}
		x := i/(side*side)*Cell + (Cell-side)/2 + i%side
		y := Cell - side + i/side%side
		img.SetColorIndex(x, y, c)
		img.SetColorIndex(x, y+Cell, 16+c)
	}
	return img, true
}
