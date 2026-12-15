package gen3

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// TestTinterGuards runs Tinter.Step on Ruby memory: tinted only in the overworld on a town or route
// of a zone with a look; Faded left to the game while a fade runs; the map's own back on leaving.
func TestTinterGuards(t *testing.T) {
	r := roms["AXVE2"]
	ewram, iwram := make([]byte, 0x40000), make([]byte, 0x8000)
	region := func(addr uint32) ([]byte, uint32) {
		if addr >= 0x03000000 {
			return iwram, addr - 0x03000000
		}
		return ewram, addr - 0x02000000
	}
	put := func(addr uint32, b []byte) { m, o := region(addr); copy(m[o:], b) }
	read := func(addr, n uint32) []byte { m, o := region(addr); return append([]byte(nil), m[o:o+n]...) }
	pals := bytes.Repeat([]byte{0x10, 0x42}, rsTilesetPals*16) // every colour RGB(16, 16, 16)
	put(rsUnfaded, pals)
	put(rsFaded, pals)
	cb := func(v uint32) { put(rsMain+4, binary.LittleEndian.AppendUint32(nil, v)) }
	at := func(group, num byte) { put(rsSave1+4, []byte{group, num}) }
	apply := func(ws []Write) {
		for _, w := range ws {
			put(w.Addr, w.Data)
		}
	}
	magma := map[string]string{"littleroot": "magma"} // Ruby map 0.9
	var tn Tinter

	cb(r.overworld | 1)
	at(1, 0) // indoors (a Littleroot house)
	if ws := tn.Step(r, read, magma); len(ws) != 0 {
		t.Fatalf("indoors: %d writes", len(ws))
	}
	at(0, 9)
	cb(0x08001235) // a battle or a menu
	if ws := tn.Step(r, read, magma); len(ws) != 0 {
		t.Fatalf("not the overworld: %d writes", len(ws))
	}
	cb(r.overworld | 1)
	ws := tn.Step(r, read, magma)
	if len(ws) != 2*rsTilesetPals {
		t.Fatalf("Littleroot held by Magma: %d writes, want Unfaded and Faded of %d palettes", len(ws), rsTilesetPals)
	}
	apply(ws)
	u := read(rsUnfaded, 32)
	if !bytes.Equal(u[:2], pals[:2]) || binary.LittleEndian.Uint16(u[2:])&31 != 16+(31-16)/5 {
		t.Fatalf("tinted palette 0: % x", u[:4])
	}
	if ws := tn.Step(r, read, magma); len(ws) != 0 {
		t.Fatalf("tinted already: %d writes", len(ws))
	}
	// The game reloads the palettes while a fade runs (Faded differs): Unfaded only.
	put(rsUnfaded, pals)
	put(rsFaded, make([]byte, len(pals)))
	if ws := tn.Step(r, read, magma); len(ws) != rsTilesetPals {
		t.Fatalf("mid-fade: %d writes, want Unfaded's %d", len(ws), rsTilesetPals)
	} else {
		apply(ws)
	}
	put(rsFaded, read(rsUnfaded, uint32(len(pals))))
	// Out onto a route nobody holds over the same tilesets: the map's own colours back, both buffers.
	at(0, 16) // Route 101
	apply(tn.Step(r, read, magma))
	if !bytes.Equal(read(rsUnfaded, uint32(len(pals))), pals) || !bytes.Equal(read(rsFaded, uint32(len(pals))), pals) {
		t.Fatal("the map's own palettes did not come back")
	}
	if tn.holds() {
		t.Fatal("still holds a slot after putting them back")
	}
	if ws := tn.Step(r, read, nil); ws != nil {
		t.Fatal("no looks and nothing held: Step reads and writes nothing")
	}
}
