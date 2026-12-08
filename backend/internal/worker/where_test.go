package worker

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// TestReportWhere drives reportWhere against a fake Ruby 1.0 console on a pipe that answers Peeks.
func TestReportWhere(t *testing.T) {
	const save1, gMain, lock = 0x02025734, 0x03001770, 0x030006A4 // gen3's rsSave1, rsMain, rsLock
	b1 := []byte{5, 0, 9, 0, 0, 16, 0, 0}                         // (5, 9) on map 0.16, Route 101
	cb2 := binary.LittleEndian.AppendUint32(nil, 0x080543A4|1)    // Ruby 1.0's CB2_Overworld, Thumb bit
	mem := map[uint32][]byte{save1: b1, gMain + 4: cb2, lock: {0}}
	read := func(addr, n uint32) []byte {
		for base, b := range mem {
			if addr >= base && addr+n <= base+uint32(len(b)) {
				return b[addr-base : addr-base+n]
			}
		}
		return make([]byte, n)
	}
	var got []gen3.Where
	f := &Fleet{OnWhere: func(pib, run int64, w gen3.Where) {
		if pib != 3 || run != 7 {
			t.Errorf("pib %d run %d", pib, run)
		}
		got = append(got, w)
	}}
	ours, theirs := net.Pipe()
	defer ours.Close()
	con := &console{f: f, cart: Cart{PibID: 3, RunID: 7}, conn: ours, peeked: make(chan []byte, 1)}
	go func() { // the console: answers Peeks
		for {
			k, p, err := wire.Read(theirs)
			if err != nil {
				return
			}
			if k == wire.Peek {
				con.peeked <- bytes.Clone(read(binary.LittleEndian.Uint32(p), binary.LittleEndian.Uint32(p[4:])))
			}
		}
	}()
	rom := make([]byte, 0xC0)
	copy(rom[0xAC:], "AXVE")
	r, ok := gen3.Identify(rom)
	if !ok {
		t.Fatal("Ruby 1.0 header not identified")
	}

	var st whereState
	con.reportWhere(r, &st) // standing on Route 101: sent
	con.reportWhere(r, &st) // nothing changed: not sent
	b1[0] = 6               // a step east
	con.reportWhere(r, &st)
	st.at = time.Now().Add(-whereBeat)
	con.reportWhere(r, &st) // the same, 10 s on: sent again
	if len(got) != 3 || got[0].X != 5 || got[0].Y != 9 || got[0].Num != 16 || !got[0].Free || got[1].X != 6 || got[2] != got[1] {
		t.Fatalf("reports %+v", got)
	}

	// Before the overworld first runs (boot, title screen) memory holds no player: nothing is sent.
	got, st = nil, whereState{}
	binary.LittleEndian.PutUint32(cb2, 0x08000001)
	con.reportWhere(r, &st)
	if len(got) != 0 {
		t.Fatalf("sent before the overworld: %+v", got)
	}
	// Once it ran, a battle still reports: the ghost stays on its tile, the Pib's own overlay hides.
	binary.LittleEndian.PutUint32(cb2, 0x080543A4|1)
	con.reportWhere(r, &st)
	binary.LittleEndian.PutUint32(cb2, 0x08000001)
	con.reportWhere(r, &st)
	if len(got) != 2 || !got[0].OW || got[1].OW {
		t.Fatalf("reports %+v", got)
	}
}
