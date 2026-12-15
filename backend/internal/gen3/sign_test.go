package gen3

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// TestSignerRuby runs Signer.Step on Ruby memory with a popup laid out as Menu_DrawStdWindowFrame
// and MenuPrint_Centered leave it (frame in palette 14, text tiles in 15, the name in colour 2):
// the name's pixels move to a colour the window does not use, set to Magma's; nothing for a
// contested zone or once the popup's task ends, when the colour goes back. (The real-ROM check is
// emu's TestZoneSign, on Emerald saves.)
func TestSignerRuby(t *testing.T) {
	le := binary.LittleEndian
	r := roms["AXVE2"]
	mem := map[uint32][]byte{0x02000000: make([]byte, 0x40000), 0x03000000: make([]byte, 0x8000), 0x04000000: make([]byte, 0x400), 0x06000000: make([]byte, 0x10000)}
	region := func(addr uint32) ([]byte, uint32) { base := addr &^ 0xFFFFFF; return mem[base], addr - base }
	put := func(addr uint32, b []byte) { m, o := region(addr); copy(m[o:], b) }
	read := func(addr, n uint32) []byte { m, o := region(addr); return append([]byte(nil), m[o:o+n]...) }
	apply := func(ws []Write) {
		for _, w := range ws {
			put(w.Addr, w.Data)
		}
	}
	put(rsMain+4, le.AppendUint32(nil, r.overworld|1))
	put(rsSave1+4, []byte{0, 9}) // Littleroot
	text := bytes.Repeat([]byte{0x16, 0x41}, 16*16)
	put(rsUnfaded, text)
	put(rsFaded, text)
	// BG0: characters at 0x06008000 (block 2), the tilemap at 0x0600F800 (block 31).
	put(bg0cnt, le.AppendUint16(nil, 2<<2|31<<8))
	const char, screen = 0x06008000, 0x0600F800
	for y := range 4 {
		for x := range 14 {
			tile, pal := uint16(1), uint16(14) // the frame's one tile
			if x >= 1 && x <= 12 && y >= 1 && y <= 2 {
				tile, pal = uint16(16+(y-1)*12+x-1), 15
			}
			put(screen+uint32(y*32+x)*2, le.AppendUint16(nil, tile|pal<<12))
		}
	}
	put(char+32, bytes.Repeat([]byte{0xFE}, 32)) // the frame: colours 14 and 15, of palette 14
	white, named := bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x11, 0x23, 0x32, 0x11}, 8)
	for i := range 24 {
		put(char+uint32(16+i)*32, white)
	}
	put(char+uint32(16+3)*32, named) // a letter's tile: colours 2 and 3
	task := func(state int16) {
		b := le.AppendUint32(nil, popupTask[r.overworld]|1)
		b = append(b, 1, 0, 0, 0)
		put(rsTasks+3*taskSize, le.AppendUint16(b, uint16(state)))
	}
	task(1)
	var s Signer
	// A popup task whose window is not put yet (or erased): BG0's blank tile everywhere, which the
	// rest of BG0 shares. Never touched (it once painted the whole map).
	saved := read(screen, 4*64)
	put(screen, make([]byte, 4*64))
	if ws := s.Step(r, read, map[string]string{"littleroot": "magma"}); len(ws) != 0 {
		t.Fatalf("no window yet: %d writes", len(ws))
	}
	put(screen, saved)
	if ws := s.Step(r, read, map[string]string{"littleroot": ""}); len(ws) != 0 {
		t.Fatalf("contested: %d writes", len(ws))
	}
	ws := s.Step(r, read, map[string]string{"littleroot": "magma"})
	apply(ws)
	got := read(char+uint32(16+3)*32, 4)
	if !bytes.Equal(got, []byte{0x11, 0xF3, 0x3F, 0x11}) {
		t.Fatalf("the name's pixels: % x, want colour 2 as 15", got)
	}
	slot := uint32(15*palBytes + 15*2)
	if c := le.Uint16(read(rsUnfaded+slot, 2)); c != signColour("magma") || le.Uint16(read(rsFaded+slot, 2)) != c {
		t.Fatalf("palette 15 colour 15 = %04x", c)
	}
	if ws := s.Step(r, read, map[string]string{"littleroot": "magma"}); len(ws) != 0 {
		t.Fatalf("coloured already: %d writes", len(ws))
	}
	task(4) // gone
	put(rsTasks+3*taskSize+4, []byte{0})
	apply(s.Step(r, read, map[string]string{"littleroot": "magma"}))
	if c := le.Uint16(read(rsUnfaded+slot, 2)); c != 0x4116 {
		t.Fatalf("after the popup: %04x, want the game's 4116 back", c)
	}
	if ws := s.Step(r, read, nil); len(ws) != 0 {
		t.Fatalf("nothing to do: %d writes", len(ws))
	}
}
