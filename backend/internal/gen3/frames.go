package gen3

import "image"

// The 20 window frames the Options menu offers (Ruby, Sapphire and Emerald alike). Built in memory
// only: ROM-derived art is never written to disk or committed.

// FrameCount is how many window frames the games have.
const FrameCount = 20

const (
	frameTiles = 9 * 32 // a frame is 9 4bpp tiles: the corners, the edges and the middle (pret graphics/text_window/*.4bpp)
	framePal   = 32     // and 16 BGR555 colours
)

// framesTable finds the frames' table (Emerald sWindowFrames, R/S gUnknown_083761F0): 20 pairs of
// ROM pointers {tiles, palette}, every frame's tiles and palette the same step after the last one's
// (Emerald keeps the tiles together and the palettes together, R/S each frame's tiles then its
// palette). Found by its shape, so one scan serves every revision (TestFramesROMs).
func framesTable(rom []byte) (int, bool) {
	for off := 0; off+FrameCount*8 <= len(rom); off += 4 {
		ok := true
		for i := 0; i < FrameCount && ok; i++ {
			t, okT := romPtr(rom, off+8*i)
			p, okP := romPtr(rom, off+8*i+4)
			ok = okT && okP && t+frameTiles <= len(rom) && p+framePal <= len(rom)
			if ok && i > 0 {
				t0, _ := romPtr(rom, off)
				p0, _ := romPtr(rom, off+4)
				t1, _ := romPtr(rom, off+8)
				p1, _ := romPtr(rom, off+12)
				dt, dp := t1-t0, p1-p0
				ok = dt >= frameTiles && dp >= framePal && t == t0+i*dt && p == p0+i*dp
			}
		}
		if ok {
			return off, true
		}
	}
	return 0, false
}

// Frames is the 20 window frames, each 24x24 (3x3 tiles: corners, edges, the middle), colour 0
// transparent. ok is false when the ROM has no such table.
func Frames(rom []byte) ([]*image.Paletted, bool) {
	off, ok := framesTable(rom)
	if !ok {
		return nil, false
	}
	out := make([]*image.Paletted, FrameCount)
	for i := range out {
		t, _ := romPtr(rom, off+8*i)
		p, _ := romPtr(rom, off+8*i+4)
		img := image.NewPaletted(image.Rect(0, 0, 24, 24), palette16(rom[p:p+framePal]))
		for n := range 9 {
			tile := rom[t+32*n : t+32*n+32]
			for y := range 8 {
				for x := range 8 {
					c := tile[y*4+x/2]
					if x%2 == 1 {
						c >>= 4
					}
					img.SetColorIndex(n%3*8+x, n/3*8+y, c&0xF)
				}
			}
		}
		out[i] = img
	}
	return out, true
}
