package gen3

import (
	"encoding/binary"
	"errors"
)

// Battery save layout (pret's save.c): two slots of 14 sectors of 4 KiB, in any order. A sector's
// footer holds its id, a checksum over its data, a signature and the slot's save counter.
const (
	sector       = 0x1000
	sectorsSlot  = 14
	saveSig      = 0x08012025
	sectorFull   = 0xF80 // SaveBlock1's first chunk
	rsSave2Size  = 0x890 // SaveBlock2 (sector 0): R/S
	eSave2Size   = 0xF2C // Emerald
	continueWarp = 1     // SaveBlock2.specialSaveWarpFlags: CONTINUE_GAME_WARP
)

// MoveSave makes CONTINUE start on map group.num at tile x, y: it sets SaveBlock1's location,
// pos and continueGameWarp in the newest slot and the continue-warp flag, so the game warps
// there itself and places the player and the map's objects afresh. Dev only (pppp3 dev-save).
func MoveSave(sav []byte, group, num int8, x, y int16) error {
	le := binary.LittleEndian
	var b1, b2 []byte
	var newest uint32
	for s := range 2 {
		var c1, c2 []byte
		var ctr uint32
		for i := range sectorsSlot {
			off := (s*sectorsSlot + i) * sector
			if off+sector > len(sav) {
				break
			}
			d := sav[off : off+sector]
			if le.Uint32(d[0xFF8:]) != saveSig {
				continue
			}
			switch le.Uint16(d[0xFF4:]) {
			case 0:
				c2 = d
			case 1:
				c1 = d
			}
			ctr = le.Uint32(d[0xFFC:])
		}
		if c1 != nil && c2 != nil && (b1 == nil || ctr > newest) {
			b1, b2, newest = c1, c2, ctr
		}
	}
	if b1 == nil {
		return errors.New("no saved game in this file")
	}
	size2 := eSave2Size
	if checksum(b2[:size2]) != le.Uint16(b2[0xFF6:]) {
		size2 = rsSave2Size
	}
	if checksum(b2[:size2]) != le.Uint16(b2[0xFF6:]) || checksum(b1[:sectorFull]) != le.Uint16(b1[0xFF6:]) {
		return errors.New("bad checksum: not a Ruby, Sapphire or Emerald save")
	}
	le.PutUint16(b1[0:], uint16(x)) // pos
	le.PutUint16(b1[2:], uint16(y))
	for _, at := range []int{0x04, 0x0C} { // location, continueGameWarp
		b1[at], b1[at+1], b1[at+2], b1[at+3] = byte(group), byte(num), 0xFF, 0 // warpId -1: stand on x, y
		le.PutUint16(b1[at+4:], uint16(x))
		le.PutUint16(b1[at+6:], uint16(y))
	}
	b2[9] |= continueWarp
	le.PutUint16(b1[0xFF6:], checksum(b1[:sectorFull]))
	le.PutUint16(b2[0xFF6:], checksum(b2[:size2]))
	return nil
}

// checksum is the games' CalculateChecksum: the u32 sum, its halves added.
func checksum(b []byte) uint16 {
	var sum uint32
	for i := 0; i+4 <= len(b); i += 4 {
		sum += binary.LittleEndian.Uint32(b[i:])
	}
	return uint16(sum>>16 + sum)
}
