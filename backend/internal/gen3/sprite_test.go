package gen3

import (
	"encoding/binary"
	"image/color"
	"testing"
)

// A synthetic Ruby 1.0: a red colour 1 in Brendan's palette, a few pixels set in his frames 0 and 3,
// and one in May's frame 0.
func TestPlayerSheet(t *testing.T) {
	rom := make([]byte, 0x320000) // past Ruby 1.0's May palette (0x0831B7A8)
	copy(rom, header("AXVE", 0))
	r, _ := Identify(rom)
	off := func(a uint32) uint32 { return a - 0x08000000 }
	binary.LittleEndian.PutUint16(rom[off(r.brendanPal)+2:], 0x001F) // colour 1: BGR555 red
	binary.LittleEndian.PutUint16(rom[off(r.brendanPal)+4:], 0x7C00) // colour 2: blue
	rom[off(r.brendanPic)] = 0x10                                    // frame 0, tile 0, row 0: pixel 1 is colour 1
	rom[off(r.brendanPic)+3*256+7*32+31] = 0x02                      // frame 3, tile 7 (bottom right), last row: pixel 6 is colour 2
	rom[off(r.mayPic)] = 0x01                                        // May's frame 0: pixel 0

	img, ok := PlayerSheet(rom, 0)
	if !ok {
		t.Fatal("no sheet")
	}
	if b := img.Bounds(); b.Dx() != 144 || b.Dy() != 32 {
		t.Fatalf("bounds %v", b)
	}
	if img.ColorIndexAt(0, 0) != 0 || img.ColorIndexAt(1, 0) != 1 || img.ColorIndexAt(3*16+8+6, 31) != 2 || img.ColorIndexAt(3*16+8+7, 31) != 0 {
		t.Fatal("pixels not where the tiles put them")
	}
	if img.Palette[1] != (color.NRGBA{255, 0, 0, 255}) || img.Palette[2] != (color.NRGBA{0, 0, 255, 255}) {
		t.Fatalf("palette %v", img.Palette[:3])
	}
	if _, _, _, a := img.Palette[0].RGBA(); a != 0 {
		t.Fatal("colour 0 is not transparent")
	}
	may, _ := PlayerSheet(rom, 1)
	if may.ColorIndexAt(0, 0) != 1 || may.ColorIndexAt(1, 0) != 0 {
		t.Fatal("May's sheet is not May's frames")
	}
	if _, ok := PlayerSheet(header("AXVE", 0), 0); ok {
		t.Fatal("a ROM cut short gave a sheet")
	}
	fr := make([]byte, len(rom)) // full size: only the revision is unknown
	copy(fr, header("BPRE", 0))
	if _, ok := PlayerSheet(fr, 0); ok {
		t.Fatal("FireRed gave a sheet")
	}
}
