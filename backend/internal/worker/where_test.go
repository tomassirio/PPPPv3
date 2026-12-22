package worker

import (
	"bytes"
	"encoding/binary"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// rubyConsole is Pib 3's console (run 7) for a Ruby 1.0 cart, on a pipe whose far end answers Peeks
// from mem. Hold mu to change mem while the console runs.
func rubyConsole(t *testing.T, f *Fleet, mem map[uint32][]byte, mu *sync.Mutex) (*console, *atomic.Int32) {
	read := func(addr, n uint32) []byte {
		mu.Lock()
		defer mu.Unlock()
		for base, b := range mem {
			if addr >= base && addr+n <= base+uint32(len(b)) {
				return bytes.Clone(b[addr-base : addr-base+n])
			}
		}
		return make([]byte, n)
	}
	rom := make([]byte, 0xC0)
	copy(rom[0xAC:], "AXVE")
	ours, theirs := net.Pipe()
	t.Cleanup(func() { ours.Close() })
	con := &console{f: f, cart: Cart{PibID: 3, RunID: 7, ROM: rom}, conn: ours, peeked: make(chan []byte, 1),
		viewers: map[*Viewer]bool{}, stop: make(chan struct{})}
	var peeks atomic.Int32
	go func() {
		for {
			k, p, err := wire.Read(theirs)
			if err != nil {
				return
			}
			if k == wire.Peek {
				peeks.Add(1)
				con.peeked <- append(bytes.Clone(p), read(binary.LittleEndian.Uint32(p), binary.LittleEndian.Uint32(p[4:]))...)
			}
		}
	}()
	return con, &peeks
}

const save1, gMain, lock = 0x02025734, 0x03001770, 0x030006A4 // gen3's rsSave1, rsMain, rsLock

// TestReportWhere drives reportWhere against a fake Ruby 1.0 console on a pipe that answers Peeks.
func TestReportWhere(t *testing.T) {
	b1 := []byte{5, 0, 9, 0, 0, 16, 0, 0}                      // (5, 9) on map 0.16, Route 101
	cb2 := binary.LittleEndian.AppendUint32(nil, 0x080543A4|1) // Ruby 1.0's CB2_Overworld, Thumb bit
	mem := map[uint32][]byte{save1: b1, gMain + 4: cb2, lock: {0}}
	var got []gen3.Where
	f := &Fleet{OnWhere: func(pib, run int64, w gen3.Where) {
		if pib != 3 || run != 7 {
			t.Errorf("pib %d run %d", pib, run)
		}
		got = append(got, w)
	}}
	con, _ := rubyConsole(t, f, mem, &sync.Mutex{})
	r, ok := gen3.Identify(con.cart.ROM)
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

// watchWhere peeks only while someone watches, and after a restart waits for the overworld again.
func TestWatchWhere(t *testing.T) {
	var mu sync.Mutex
	cb2 := binary.LittleEndian.AppendUint32(nil, 0x080543A4|1)
	mem := map[uint32][]byte{save1: {5, 0, 9, 0, 0, 16, 0, 0}, gMain + 4: cb2, lock: {0}}
	var sent atomic.Int32
	con, peeks := rubyConsole(t, &Fleet{OnWhere: func(int64, int64, gen3.Where) { sent.Add(1) }}, mem, &mu)
	go con.watchWhere()
	defer close(con.stop)
	set := func(f func()) {
		con.mu.Lock()
		defer con.mu.Unlock()
		f()
	}
	ticks := func(n int) { time.Sleep(time.Duration(n)*whereEvery + whereEvery/2) }

	ticks(2)
	if n := peeks.Load(); n != 0 {
		t.Fatalf("%d peeks with nobody watching", n)
	}
	set(func() { con.viewers[&Viewer{}] = true })
	ticks(2)
	if sent.Load() == 0 {
		t.Fatal("watched, nothing sent")
	}

	conn := con.conn
	set(func() { con.conn = nil }) // restarting
	ticks(2)
	mu.Lock()
	binary.LittleEndian.PutUint32(cb2, 0x08000001) // booting again: not the overworld yet
	mu.Unlock()
	before := sent.Load()
	set(func() { con.conn = conn })
	ticks(2)
	if n := sent.Load(); n != before {
		t.Fatalf("%d sent before the restarted console reached the overworld", n-before)
	}
}

// A late answer to an earlier Peek is skipped, not taken for this one.
func TestPeekSkipsStale(t *testing.T) {
	ours, theirs := net.Pipe()
	defer ours.Close()
	con := &console{conn: ours, peeked: make(chan []byte, 1)}
	go func() {
		k, p, err := wire.Read(theirs)
		if err != nil || k != wire.Peek {
			return
		}
		con.peeked <- []byte{0xEE, 0, 0, 0, 4, 0, 0, 0, 9, 9, 9, 9} // a stale answer for another address
		con.peeked <- append(bytes.Clone(p), 1, 2, 3, 4)
	}()
	if got := con.peek(0x02000000, 4); !bytes.Equal(got, []byte{1, 2, 3, 4}) {
		t.Fatalf("peeked %v", got)
	}
	con.conn = nil
	start := time.Now()
	if got := con.peek(0x02000000, 4); got != nil || time.Since(start) > time.Second {
		t.Fatalf("down console: %v after %v", got, time.Since(start))
	}
}

// TestWatchVitals: a changed party (a hit, a status) or foe wakes watchGame; the first look and no change do not.
func TestWatchVitals(t *testing.T) {
	const at, skip = 0x03004350, 0x10                    // gen3's rsParty, rsPartySkip
	const inBattle, battlers = gMain + 0x43D, 0x02024A68 // gen3's rsBattleRAM
	battle, foe := []byte{0}, make([]byte, 0x1A6)
	foe[0] = 1
	le := binary.LittleEndian
	party := make([]byte, skip+6*100)
	party[0] = 1
	mon := party[skip:]
	le.PutUint16(mon[0x1C:], 277) // personality and trainer 0: nothing encrypted, the species first and the only sum
	le.PutUint16(mon[0x20:], 277)
	le.PutUint16(mon[0x56:], 20)
	con, _ := rubyConsole(t, &Fleet{}, map[uint32][]byte{at: party, inBattle: battle, battlers: foe}, &sync.Mutex{})
	con.wake = make(chan struct{}, 1)
	r, _ := gen3.Identify(con.cart.ROM)
	var st whereState
	woken := func() bool {
		con.watchVitals(r, &st)
		select {
		case <-con.wake:
			return true
		default:
			return false
		}
	}
	if woken() || len(st.party) != 1 {
		t.Fatalf("the first look woke it, or read no party: %+v", st.party)
	}
	if woken() {
		t.Fatal("woken with nothing changed")
	}
	le.PutUint16(mon[0x56:], 11)
	if !woken() {
		t.Fatal("a hit did not wake it")
	}
	le.PutUint32(mon[0x50:], 1<<3)
	if !woken() || st.party[0].Status != "PSN" {
		t.Fatalf("poison did not wake it: %+v", st.party)
	}
	battle[0] = 2
	foe[0x18+0x28] = 7 // the battler's HP
	if !woken() {
		t.Fatal("a battle did not wake it")
	}
	foe[0x18+0x28] = 0
	if !woken() || woken() {
		t.Fatal("the last hit did not wake it, or woke it twice")
	}
}
