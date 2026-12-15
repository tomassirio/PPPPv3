package gen3

import (
	"bytes"
	"encoding/binary"
	"slices"
	"testing"
)

// TestSignerRuby runs Signer.Step on Ruby memory with a popup laid out as Menu_DrawStdWindowFrame
// and MenuPrint_Centered leave it (frame tiles in palette 14, text tiles in 15): the frame's
// palette stained but colour 0, the text's but 0 and the letters' 2 and 3, in both buffers;
// nothing for a contested zone, a window not put yet, or while another window shares the palette;
// the game's colours back once the popup's task ends. (The real-ROM check is emu's TestZoneSign,
// on Emerald saves.)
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
	put(rsSave1+4, []byte{0, 9})                    // Littleroot
	grey := bytes.Repeat([]byte{0x10, 0x42}, 16*16) // every colour RGB(16, 16, 16)
	put(rsUnfaded, grey)
	put(rsFaded, grey)
	put(bg0cnt, le.AppendUint16(nil, 2<<2|31<<8)) // BG0's tilemap at 0x0600F800 (block 31)
	const screen = 0x0600F800
	for y := range 4 {
		for x := range 14 {
			tile, pal := uint16(1), uint16(14) // the frame
			if x >= 1 && x <= 12 && y >= 1 && y <= 2 {
				tile, pal = uint16(16+(y-1)*12+x-1), 15
			}
			put(screen+uint32(y*32+x)*2, le.AppendUint16(nil, tile|pal<<12))
		}
	}
	task := func(active byte) {
		b := le.AppendUint32(nil, popupTask[r.overworld]|1)
		b = append(b, active, 0, 0, 0)
		put(rsTasks+3*taskSize, le.AppendUint16(b, 1)) // state 1: on screen
	}
	pal := func(n uint32) []byte { return read(rsUnfaded+n*palBytes, palBytes) }
	magma := map[string]string{"littleroot": "magma"}
	task(1)
	var s Signer
	if ws := s.Step(r, read, map[string]string{"littleroot": ""}); len(ws) != 0 {
		t.Fatalf("contested: %d writes", len(ws))
	}
	window := read(screen, 4*64)
	put(screen, make([]byte, 4*64)) // the task runs, its window not put yet: BG0's blank tile
	if ws := s.Step(r, read, magma); len(ws) != 0 {
		t.Fatalf("no window yet: %d writes", len(ws))
	}
	put(screen, window)
	apply(s.Step(r, read, magma))
	for _, c := range []struct {
		n    uint32
		keep []int
	}{{14, []int{0}}, {15, []int{0, textFg, textShadow}}} {
		p := pal(c.n)
		for i := range 16 {
			kept := bytes.Equal(p[i*2:i*2+2], grey[:2])
			if want := slices.Contains(c.keep, i); kept != want {
				t.Fatalf("palette %d colour %d: % x (kept %v)", c.n, i, p[i*2:i*2+2], kept)
			}
		}
		if c := le.Uint16(p[2:]); c&31 <= 16 || c>>10&31 >= 16 {
			t.Fatalf("not toward red: %04x", c)
		}
		if !bytes.Equal(read(rsFaded+c.n*palBytes, palBytes), p) {
			t.Fatalf("palette %d: Faded differs", c.n)
		}
	}
	if ws := s.Step(r, read, magma); len(ws) != 0 {
		t.Fatalf("stained already: %d writes", len(ws))
	}
	// Another window in palette 15 (a dialogue box) comes up: the game's colours back meanwhile.
	put(screen+(10*32+20)*2, le.AppendUint16(nil, 300|15<<12))
	apply(s.Step(r, read, magma))
	if !bytes.Equal(pal(14), grey[:palBytes]) || !bytes.Equal(pal(15), grey[:palBytes]) {
		t.Fatal("another window shares the palette: not put back")
	}
	put(screen+(10*32+20)*2, []byte{0, 0})
	apply(s.Step(r, read, magma))
	task(0) // the popup's task ends
	apply(s.Step(r, read, magma))
	if !bytes.Equal(pal(14), grey[:palBytes]) || !bytes.Equal(read(rsFaded+15*palBytes, palBytes), grey[:palBytes]) {
		t.Fatal("after the popup: the game's colours not back")
	}
	if ws := s.Step(r, read, nil); len(ws) != 0 {
		t.Fatalf("nothing to do: %d writes", len(ws))
	}
}
