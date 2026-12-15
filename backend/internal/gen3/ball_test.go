package gen3

import (
	"encoding/binary"
	"testing"
)

// The ball a Pokémon was caught in comes out of the misc substructure's originsInfo (bits 11-14),
// whatever order the personality puts the substructures in and whatever sits in the bits around it.
func TestBall(t *testing.T) {
	le := binary.LittleEndian
	for _, pid := range []uint32{0, 5, 18, 23, 0xDEADBEEF} {
		for ball := uint16(1); ball <= 12; ball++ {
			var data [48]byte
			o := orders[pid%24]
			le.PutUint16(data[12*o[0]:], 252) // Treecko
			misc := data[12*o[3]:]
			misc[1] = 16                                   // met location
			le.PutUint16(misc[2:], 37|3<<7|ball<<11|1<<15) // Lv 37, Emerald, the ball, female OT
			m, ok := box(seal(pid, 0x1234ABCD, []byte{0xFF}, []byte{0xFF}, data))
			if !ok || m.Ball != uint8(ball) || m.MetLevel != 37 || m.Met != 16 {
				t.Errorf("pid %#x ball %d: got ok %v ball %d met level %d met %d", pid, ball, ok, m.Ball, m.MetLevel, m.Met)
			}
		}
	}
}
