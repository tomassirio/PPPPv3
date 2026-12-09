package worker

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// TestGift puts 3 Great Balls into a Ruby 1.0 PC through a fake console on a pipe: written only while
// the player stands free on the overworld, inside one hold (Pause first, Resume last), read back. A
// Pokémon into full boxes is refused the same way (gen3.TestBoxMon and emu.TestBoxMon write them).
func TestGift(t *testing.T) {
	const save1, main, lock = 0x02025734, 0x03001770, 0x030006A4 // gen3's rsSave1, rsMain, rsLock
	rom := make([]byte, 0xC0)
	copy(rom[0xAC:], "AXVE") // Ruby 1.0: CB2_Overworld 0x080543A4
	for _, c := range []struct {
		name   string
		cb2    uint32
		lock   byte
		full   bool
		paused bool
		want   error
		mon    bool
	}{
		{"free on the overworld", 0x080543A4 | 1, 0, false, false, nil, false},
		{"in a battle", 0x08000001, 0, false, false, ErrNotNow, false},
		{"in a script (the PC)", 0x080543A4 | 1, 1, false, false, ErrNotNow, false},
		{"a full PC", 0x080543A4 | 1, 0, true, false, ErrPCFull, false},
		{"nobody watches", 0x080543A4 | 1, 0, false, true, ErrNotNow, false},
		{"a Pokémon, boxes full", 0x080543A4 | 1, 0, true, false, ErrBoxesFull, true},
	} {
		b1 := make([]byte, 0x1AA0)
		if c.full {
			for i := range 50 {
				binary.LittleEndian.PutUint16(b1[0x498+4*i:], uint16(100+i))
				binary.LittleEndian.PutUint16(b1[0x498+4*i+2:], 1)
			}
		}
		boxes := make([]byte, 4+14*30*80) // gPokemonStorage (Ruby 0x020300A0): every slot taken when full
		for i := 4; c.full && i < len(boxes); i += 80 {
			boxes[i] = 1
		}
		regions := []struct {
			base uint32
			b    []byte
		}{{save1, b1}, {main + 4, binary.LittleEndian.AppendUint32(nil, c.cb2)}, {lock, []byte{c.lock}}, {0x020300A0, boxes}}
		read := func(addr, n uint32) []byte {
			for _, m := range regions {
				if addr >= m.base && addr+n <= m.base+uint32(len(m.b)) {
					return m.b[addr-m.base : addr-m.base+n]
				}
			}
			return make([]byte, n)
		}
		ours, theirs := net.Pipe()
		con := &console{cart: Cart{Game: gen3.Ruby, ROM: rom}, conn: ours, paused: c.paused, peeked: make(chan []byte, 1)}
		got := make(chan []wire.Kind)
		go func() { // the console: records kinds, answers Peeks, applies Pokes
			var ks []wire.Kind
			for {
				k, p, err := wire.Read(theirs)
				if err != nil {
					got <- ks
					return
				}
				ks = append(ks, k)
				switch k {
				case wire.Peek:
					con.peeked <- append(bytes.Clone(p), read(binary.LittleEndian.Uint32(p), binary.LittleEndian.Uint32(p[4:]))...)
				case wire.Poke:
					for ; len(p) >= 8; p = p[8+binary.LittleEndian.Uint32(p[4:]):] {
						n := binary.LittleEndian.Uint32(p[4:])
						copy(read(binary.LittleEndian.Uint32(p), n), p[8:8+n])
					}
				}
			}
		}()
		gift := items(3, 3)
		if c.mon {
			gift = mon(151, 5)
		}
		err := con.give(gift)
		ours.Close()
		ks := <-got
		if !errors.Is(err, c.want) || (c.want == nil) != (err == nil) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
		pokes := 0
		for _, k := range ks {
			if k == wire.Poke {
				pokes++
			}
		}
		if wrote := c.want == nil; pokes != map[bool]int{true: 1}[wrote] ||
			wrote != (binary.LittleEndian.Uint16(b1[0x498:]) == 3 && binary.LittleEndian.Uint16(b1[0x49A:]) == 3) {
			t.Errorf("%s: %d pokes, first slot %x", c.name, pokes, b1[0x498:0x49C])
		}
		if !c.paused && (len(ks) < 2 || ks[0] != wire.Pause || ks[len(ks)-1] != wire.Resume) {
			t.Errorf("%s: sent %q, want a hold (Pause first, Resume last)", c.name, ks)
		}
		if c.paused && len(ks) != 0 {
			t.Errorf("%s: sent %q to a paused console", c.name, ks)
		}
	}
}
