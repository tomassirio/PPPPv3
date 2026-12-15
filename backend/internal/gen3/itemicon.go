package gen3

import "image"

// itemIconTable is Emerald's gItemIconTable (pret pokeemerald.sym; src/data/item_icon_table.h): per
// item id two pointers, the icon's LZ77 4bpp tiles then its LZ77 palette. Ruby and Sapphire draw no
// item icons, so they have no row.
var itemIconTable = map[string]uint32{"BPEE0": 0x08614410}

// ItemIcon is item id's bag icon, 24x24 (3x3 tiles, row by row), colour 0 transparent. ok is false
// on Ruby and Sapphire, for an id past the table or a short ROM.
func ItemIcon(rom []byte, id uint16) (*image.Paletted, bool) {
	if len(rom) < 0xBD {
		return nil, false
	}
	table, ok := itemIconTable[string(rom[0xAC:0xB0])+string('0'+rom[0xBC])]
	if !ok || id > 377 { // ITEMS_COUNT; the row after it is the bag's return arrow
		return nil, false
	}
	picAt, ok1 := pointer(rom, table, 2*int(id))
	palAt, ok2 := pointer(rom, table, 2*int(id)+1)
	picZ, ok3 := from(rom, picAt)
	palZ, ok4 := from(rom, palAt)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return nil, false
	}
	pic, ok1 := lz77(picZ)
	pal, ok2 := lz77(palZ)
	if !ok1 || !ok2 || len(pic) < 9*32 || len(pal) < 32 {
		return nil, false
	}
	img := image.NewPaletted(image.Rect(0, 0, 24, 24), palette16(pal))
	for t := range 9 {
		x0, y0 := t%3*8, t/3*8
		for i, b := range pic[t*32 : t*32+32] { // 4 bytes a row, the left pixel in the low nibble
			x, y := x0+i%4*2, y0+i/4
			img.SetColorIndex(x, y, b&0x0F)
			img.SetColorIndex(x+1, y, b>>4)
		}
	}
	return img, true
}
