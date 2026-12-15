package gen3

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// TestBattleTinterGuards runs BattleTinter.Step on Ruby memory: BG palettes 2–4 tinted only in the
// battle scene of a battle that started on a town or route with a look, never a link or Battle
// Tower battle; nothing else touched; the base back once the battle scene ends.
func TestBattleTinterGuards(t *testing.T) {
	le := binary.LittleEndian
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
	apply := func(ws []Write) {
		for _, w := range ws {
			put(w.Addr, w.Data)
		}
	}
	pals := bytes.Repeat([]byte{0x10, 0x42}, 256) // every BG colour RGB(16, 16, 16)
	put(rsUnfaded, pals)
	put(rsFaded, pals)
	cb := func(v uint32) { put(rsMain+4, le.AppendUint32(nil, v)) }
	flags := func(v uint16) { put(rsBattleTypeFlags, le.AppendUint16(nil, v)) }
	at := func(group, num byte) { put(rsSave1+4, []byte{group, num}) }
	magma := map[string]string{"route-101": "magma"} // Ruby map 0.16
	var bt BattleTinter

	at(0, 16)
	cb(0x08001235) // the transition, a menu, the overworld
	if ws := bt.Step(r, read, magma); len(ws) != 0 {
		t.Fatalf("not the battle scene: %d writes", len(ws))
	}
	cb(battleMainCB2[Ruby] | 1)
	for _, f := range []uint16{1 << 1, 1 << 8} { // link, Battle Tower
		flags(f)
		if ws := bt.Step(r, read, magma); len(ws) != 0 {
			t.Fatalf("flags %#x: %d writes", f, len(ws))
		}
	}
	flags(0)
	at(1, 0) // a battle that started indoors
	if ws := bt.Step(r, read, magma); len(ws) != 0 {
		t.Fatalf("indoors: %d writes", len(ws))
	}
	at(0, 16)
	ws := bt.Step(r, read, magma)
	if len(ws) != 2*battleTintPals {
		t.Fatalf("Route 101 held by Magma: %d writes, want Unfaded and Faded of 3 palettes", len(ws))
	}
	apply(ws)
	u := read(rsUnfaded, 0x200)
	if !bytes.Equal(u[:2*palBytes], pals[:2*palBytes]) || !bytes.Equal(u[5*palBytes:], pals[5*palBytes:0x200]) {
		t.Fatal("a palette besides BG 2–4 changed")
	}
	if c := le.Uint16(u[2*palBytes+2:]); c&31 != 16+(31-16)/battleTintW {
		t.Fatalf("palette 2 colour 1: %04x", c)
	}
	if ws := bt.Step(r, read, magma); len(ws) != 0 {
		t.Fatalf("tinted already: %d writes", len(ws))
	}
	cb(0x08001235) // the battle ends
	apply(bt.Step(r, read, magma))
	if !bytes.Equal(read(rsUnfaded, 0x200), pals[:0x200]) {
		t.Fatal("the battle's own colours not back")
	}
}
