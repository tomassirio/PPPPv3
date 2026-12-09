package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// The PC's item storage: SaveBlock1.pcItems, 50 slots of {u16 itemId, u16 quantity} at 0x498 in both
// families (pret include/global.h, pokeruby and pokeemerald; PC_ITEMS_COUNT 50). The quantities are
// plain in all three games: pokeemerald's GetPCItemQuantity returns them as stored, unlike the bag's,
// which are XORed with the encryption key.
const (
	pcItems   = 0x498
	pcSlots   = 50
	pcItemMax = 999 // MAX_PC_ITEM_CAPACITY (pokeemerald); pokeruby's AddPCItem writes the same 999
)

var (
	ErrPCFull = errors.New("PC full, make room")
	ErrNoGame = errors.New("memory holds no game")
)

// PCItems is the write that adds qty of item to the PC's item storage the way the game's own
// AddPCItem does: every stack of item is topped up to 999, and what is left goes into the first
// empty slot. ErrPCFull when that slot is missing (nothing is written, as the game does), ErrNoGame
// when Emerald's SaveBlock1 pointer is not in EWRAM or a read comes back short. Apply it between two
// frames: Emerald moves SaveBlock1 at map loads and battle starts.
func PCItems(g Game, read func(addr, n uint32) []byte, item, qty uint16) ([]Write, error) {
	le := binary.LittleEndian
	save1 := uint32(rsSave1)
	if g == Emerald {
		p := read(eSave1, 4)
		if len(p) != 4 {
			return nil, ErrNoGame
		}
		if save1 = le.Uint32(p); !inEWRAM(save1, save1Len) {
			return nil, ErrNoGame
		}
	}
	b := read(save1+pcItems, 4*pcSlots)
	if len(b) != 4*pcSlots {
		return nil, ErrNoGame
	}
	slots := bytes.Clone(b) // read may hand back memory it reuses
	left := uint32(qty)
	for i := 0; i < pcSlots && left > 0; i++ {
		if le.Uint16(slots[4*i:]) != item {
			continue
		}
		have := uint32(le.Uint16(slots[4*i+2:]))
		add := min(left, pcItemMax-min(have, pcItemMax))
		le.PutUint16(slots[4*i+2:], uint16(have+add))
		left -= add
	}
	if left > 0 {
		i := 0
		for i < pcSlots && le.Uint16(slots[4*i:]) != 0 {
			i++
		}
		if i == pcSlots {
			return nil, ErrPCFull
		}
		le.PutUint16(slots[4*i:], item)
		le.PutUint16(slots[4*i+2:], uint16(left))
	}
	return []Write{{save1 + pcItems, slots}}, nil
}
