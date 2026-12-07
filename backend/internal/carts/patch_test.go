package carts

import (
	"bytes"
	"testing"
)

func TestBytePatchChecksOldBytes(t *testing.T) {
	rom := []byte{0, 1, 2, 3}
	out, err := Apply(rom, Patch{Name: "ok", Bytes: []BytePatch{{Offset: 1, Old: []byte{1, 2}, New: []byte{9, 9}}}})
	if err != nil || !bytes.Equal(out, []byte{0, 9, 9, 3}) || rom[1] != 1 {
		t.Fatalf("apply = %v %v (rom %v)", out, err, rom)
	}
	if _, err := Apply(rom, Patch{Name: "wrong", Bytes: []BytePatch{{Offset: 1, Old: []byte{7}, New: []byte{9}}}}); err == nil {
		t.Fatal("patch for another revision applied")
	}
	if _, err := Apply(rom, Patch{Name: "past end", Bytes: []BytePatch{{Offset: 3, Old: []byte{3, 0}, New: []byte{9, 9}}}}); err == nil {
		t.Fatal("patch past the end applied")
	}
}

func TestIPS(t *testing.T) {
	ips := []byte("PATCH")
	ips = append(ips, 0, 0, 1, 0, 2, 0xAA, 0xBB) // offset 1: AA BB
	ips = append(ips, 0, 0, 5, 0, 0, 0, 3, 0xCC) // offset 5: RLE CC x3 (grows the ROM)
	ips = append(ips, []byte("EOF")...)
	out, err := Apply(make([]byte, 6), Patch{Name: "ips", IPS: ips})
	if err != nil || !bytes.Equal(out, []byte{0, 0xAA, 0xBB, 0, 0, 0xCC, 0xCC, 0xCC}) {
		t.Fatalf("ips = %x %v", out, err)
	}
	if _, err := Apply(make([]byte, 6), Patch{Name: "bad", IPS: []byte("NOPE")}); err == nil {
		t.Fatal("bad header accepted")
	}
	if _, err := Apply(make([]byte, 6), Patch{Name: "cut", IPS: []byte("PATCH\x00\x00\x01\x00\x05\xAA")}); err == nil {
		t.Fatal("truncated record accepted")
	}
}
