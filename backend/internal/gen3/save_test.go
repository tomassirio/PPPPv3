package gen3

import (
	"encoding/binary"
	"testing"
)

func TestMoveSave(t *testing.T) {
	le := binary.LittleEndian
	sav := make([]byte, 0x20000)
	for i := range sav {
		sav[i] = 0xFF // erased flash
	}
	// Two slots, sectors rotated as the games do; slot B (counter 7) is the newest.
	put := func(slot, at int, id uint16, ctr uint32, size int) []byte {
		d := sav[(slot*sectorsSlot+at)*sector:][:sector]
		clear(d[:0xFF4])
		d[size-1] = byte(id + 1) // something in the data
		le.PutUint16(d[0xFF4:], id)
		le.PutUint16(d[0xFF6:], checksum(d[:size]))
		le.PutUint32(d[0xFF8:], saveSig)
		le.PutUint32(d[0xFFC:], ctr)
		return d
	}
	oldB1, _ := put(0, 3, 1, 6, sectorFull), put(0, 2, 0, 6, rsSave2Size)
	b1, b2 := put(1, 5, 1, 7, sectorFull), put(1, 4, 0, 7, rsSave2Size)
	before := string(oldB1)

	if err := MoveSave(sav, 0, 9, 10, 8); err != nil {
		t.Fatal(err)
	}
	if string(oldB1) != before {
		t.Fatal("the older slot changed")
	}
	if b1[0x0C] != 0 || b1[0x0D] != 9 || int8(b1[0x0E]) != -1 || le.Uint16(b1[0x10:]) != 10 || le.Uint16(b1[0x12:]) != 8 ||
		le.Uint16(b1[0:]) != 10 || b1[0x05] != 9 || b2[9]&continueWarp == 0 {
		t.Fatalf("not moved: % x, flags %x", b1[:0x14], b2[9])
	}
	if checksum(b1[:sectorFull]) != le.Uint16(b1[0xFF6:]) || checksum(b2[:rsSave2Size]) != le.Uint16(b2[0xFF6:]) {
		t.Fatal("checksums not fixed")
	}

	b2[0x10]++ // a corrupt SaveBlock2
	if MoveSave(sav, 0, 9, 10, 8) == nil {
		t.Fatal("moved a corrupt save")
	}
	if MoveSave(make([]byte, 0x20000), 0, 9, 10, 8) == nil {
		t.Fatal("moved a blank file")
	}
}
