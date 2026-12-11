package emu

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// TestCableAttachAndStep verifies that AttachCable, Step, and Detach work cleanly on a real GBA ROM
// without stalling or crashing, and that frames advance normally.
func TestCableAttachAndStep(t *testing.T) {
	dir := os.Getenv("PPPP_TEST_ROMS")
	if dir == "" {
		t.Skip("PPPP_TEST_ROMS not set")
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "*.gba"))
	if len(matches) == 0 {
		t.Skip("no .gba ROMs in PPPP_TEST_ROMS")
	}
	rom, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	k, err := New(rom, "")
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()

	cb, err := k.AttachCable(0, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer cb.Detach()

	frames := 0
	for steps := 0; steps < 50000 && frames < 10; steps++ {
		switch cb.Step(DefaultSliceCycles) {
		case CableFrame:
			frames++
		case CableStalled:
			cb.Complete([4]uint16{cb.PendingSend(), 0xFFFF, 0xFFFF, 0xFFFF})
		}
	}
	if frames < 10 {
		t.Fatalf("got %d frames, want 10", frames)
	}
}

// TestCableFourPlayerSIORelay builds a minimal valid GBA ROM that runs SIO_MULTI transfers
// (Master writes 0x1111, Slaves 1..3 write 0x2222, 0x3333, 0x4444) across 4 independent goroutines
// communicating ONLY via channels (simulating 4 consoles on 4 different Kubernetes worker pods
// relayed through the brain).
func TestCableFourPlayerSIORelay(t *testing.T) {
	const (
		regSIOMULTI0  = 0x04000120
		regSIOCNT     = 0x04000128
		regSIOMLT_SND = 0x0400012A
		regRCNT       = 0x04000134
		outAddr       = 0x02000100 // EWRAM where each GBA stores the 4 received words
	)

	// Build a minimal 4-player GBA ROM (ARM mode at 0x08000000):
	// Each GBA:
	//   1. Sets RCNT = 0 (normal/multi SIO mode)
	//   2. Sets SIOCNT = 0x2003 (SIO_MULTI, 115200 bps, no IRQ needed for polling)
	//   3. Reads its own ID from (SIOCNT >> 4) & 3
	//   4. Computes sendWord = 0x1111 * (id + 1), writes it to SIOMLT_SEND
	//   5. If id == 0 (Master): waits ~200 loops, sets SIOCNT |= 0x80 (Start/Busy), waits until Busy clears
	//   6. All 4 GBAs continuously copy SIOMULTI0..3 (8 bytes) into EWRAM 0x02000100!
	rom := buildSIOTestROM()

	type xferReq struct {
		seq  uint32
		word uint16
	}
	type xferRep struct {
		slot int
		seq  uint32
		word uint16
	}
	type xferDone struct {
		seq   uint32
		words [4]uint16
	}

	const nPlayers = 4
	masterToHub := make(chan xferReq, 8)
	hubToSlave := make([]chan xferReq, nPlayers)
	slaveToHub := make(chan xferRep, 16)
	hubToAll := make([]chan xferDone, nPlayers)
	for i := 0; i < nPlayers; i++ {
		hubToSlave[i] = make(chan xferReq, 8)
		hubToAll[i] = make(chan xferDone, 8)
	}

	// Simulated Brain Link Hub (pure message relay, 1ms simulated network latency).
	stopHub := make(chan struct{})
	go func() {
		for {
			select {
			case <-stopHub:
				return
			case req := <-masterToHub:
				var words [4]uint16
				words[0] = req.word
				for s := 1; s < nPlayers; s++ {
					hubToSlave[s] <- req
				}
				for got := 1; got < nPlayers; got++ {
					select {
					case <-stopHub:
						return
					case rep := <-slaveToHub:
						words[rep.slot] = rep.word
					}
				}
				time.Sleep(time.Millisecond) // simulated cross-pod RTT
				done := xferDone{seq: req.seq, words: words}
				for i := 0; i < nPlayers; i++ {
					hubToAll[i] <- done
				}
			}
		}
	}()

	var wg sync.WaitGroup
	var mu sync.Mutex
	results := make([][4]uint16, nPlayers)
	ready := make([]bool, nPlayers)
	doneCh := make(chan struct{})
	var closeOnce sync.Once
	want := [4]uint16{0x1111, 0x2222, 0x3333, 0x4444}

	for slot := 0; slot < nPlayers; slot++ {
		wg.Add(1)
		go func(slot int) {
			defer wg.Done()
			k, err := New(rom, "")
			if err != nil {
				t.Errorf("slot %d New: %v", slot, err)
				return
			}
			defer k.Close()
			cb, err := k.AttachCable(slot, nPlayers)
			if err != nil {
				t.Errorf("slot %d AttachCable: %v", slot, err)
				return
			}
			defer cb.Detach()

			var seq uint32
			for step := 0; step < 5000; step++ {
				select {
				case <-doneCh:
					return
				default:
				}
				if slot > 0 {
					select {
					case req := <-hubToSlave[slot]:
						slaveToHub <- xferRep{slot: slot, seq: req.seq, word: cb.SlaveSend()}
						select {
						case done := <-hubToAll[slot]:
							cb.Complete(done.words)
						case <-doneCh:
							return
						}
					default:
					}
				}
				st := cb.Step(DefaultSliceCycles)
				if st == CableStalled && slot == 0 {
					seq++
					select {
					case masterToHub <- xferReq{seq: seq, word: cb.PendingSend()}:
					case <-doneCh:
						return
					}
					select {
					case done := <-hubToAll[0]:
						cb.Complete(done.words)
					case <-doneCh:
						return
					}
				}
				mem := k.Peek(outAddr, 8)
				var got [4]uint16
				for i := 0; i < 4; i++ {
					got[i] = uint16(mem[i*2]) | uint16(mem[i*2+1])<<8
				}
				mu.Lock()
				results[slot] = got
				if got == want {
					ready[slot] = true
					all := true
					for _, ok := range ready {
						if !ok {
							all = false
						}
					}
					if all {
						closeOnce.Do(func() { close(doneCh) })
					}
				}
				mu.Unlock()
			}
		}(slot)
	}

	wg.Wait()
	close(stopHub)

	for slot := 0; slot < nPlayers; slot++ {
		if results[slot] != want {
			t.Errorf("slot %d got SIOMULTI = %#x, want %#x", slot, results[slot], want)
		}
	}
}

// buildSIOTestROM creates a tiny valid GBA ROM (ARM entry at 0x08000000 -> branch to 0x080000C0).
func buildSIOTestROM() []byte {
	rom := make([]byte, 0x1000)
	put32 := func(off int, v uint32) {
		rom[off] = byte(v)
		rom[off+1] = byte(v >> 8)
		rom[off+2] = byte(v >> 16)
		rom[off+3] = byte(v >> 24)
	}
	// Nintendo logo bytes (0x04..0x9F) not strictly checked by mGBA, but valid header checksum is nice.
	// Entry at 0x00: B 0x080000C0 -> offset = (0xC0 - 0x08) >> 2 = 0x2E -> 0xEA00002E
	put32(0x00, 0xEA00002E)
	// Fixed header byte 0xB2 = 0x96
	rom[0xB2] = 0x96
	// Header checksum at 0xBD
	var chk byte
	for i := 0xA0; i <= 0xBC; i++ {
		chk -= rom[i]
	}
	rom[0xBD] = chk - 0x19

	// ARM code at 0xC0:
	// r0 = 0x04000100 (IO base + 0x100)
	// r1 = 0x02000100 (EWRAM output)
	// r2 = scratch
	// r3 = id (0..3)
	pc := 0xC0
	emit := func(insn uint32) {
		put32(pc, insn)
		pc += 4
	}
	emit(0xE3A00404) // mov r0, #0x04000000
	emit(0xE2800C01) // add r0, r0, #0x100  (r0 = 0x04000100)
	emit(0xE3A01402) // mov r1, #0x02000000
	emit(0xE2811C01) // add r1, r1, #0x100  (r1 = 0x02000100)

	// RCNT (r0 + 0x34) = 0
	emit(0xE3A02000) // mov r2, #0
	emit(0xE1C023B4) // strh r2, [r0, #0x34]

	// SIOCNT (r0 + 0x28) = 0x2003 (SIO_MULTI | 115200bps)
	emit(0xE3A02B08) // mov r2, #0x2000
	emit(0xE2822003) // add r2, r2, #3
	emit(0xE1C022B8) // strh r2, [r0, #0x28]

	// Read SIOCNT back -> id = (siocnt >> 4) & 3
	emit(0xE1D032B8) // ldrh r3, [r0, #0x28]
	emit(0xE1A03223) // lsr r3, r3, #4
	emit(0xE2033003) // and r3, r3, #3

	// sendWord = 0x1111 * (id + 1): start with r4 = 0x1111, add id times
	emit(0xE3A04C11) // mov r4, #0x1100
	emit(0xE2844011) // add r4, r4, #0x11   (r4 = 0x1111)
	emit(0xE2835001) // add r5, r3, #1      (r5 = id + 1)
	emit(0xE0060594) // mul r6, r4, r5      (r6 = 0x1111 * (id + 1))

	// Write SIOMLT_SEND (r0 + 0x2A) = r6
	emit(0xE1C062BA) // strh r6, [r0, #0x2A]

	// Loop:
	loopPC := pc
	// If id == 0 (Master): trigger SIOCNT = 0x2083 (Busy=1)
	emit(0xE3530000) // cmp r3, #0
	emit(0x1A000002) // bne copy_loop (skip 3 instructions)
	emit(0xE3A02B08) // mov r2, #0x2000
	emit(0xE2822083) // add r2, r2, #0x83
	emit(0xE1C022B8) // strh r2, [r0, #0x28]

	// copy_loop: copy SIOMULTI0..3 (8 bytes at r0+0x20) to [r1]
	emit(0xE5907020) // ldr r7, [r0, #0x20]
	emit(0xE5817000) // str r7, [r1, #0]
	emit(0xE5907024) // ldr r7, [r0, #0x24]
	emit(0xE5817004) // str r7, [r1, #4]

	// Small delay loop (r8 = 512)
	emit(0xE3A08C02) // mov r8, #0x200
	emit(0xE2588001) // subs r8, r8, #1
	emit(0x1AFFFFFD) // bne -1 (back to subs)

	// Branch back to loopPC
	off := (loopPC - (pc + 8)) >> 2
	emit(0xEA000000 | (uint32(off) & 0x00FFFFFF))
	return rom
}
