package emu

import (
	"net"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

func TestConsole(t *testing.T) {
	var rom []byte
	for _, b := range testROMs(t) {
		rom = b
		break
	}
	brain, console := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- Run(console) }()
	for _, m := range []wire.Msg{{Kind: wire.Boot, Payload: rom}, {Kind: wire.Path}, {Kind: wire.State}} {
		if err := wire.Write(brain, m.Kind, m.Payload); err != nil {
			t.Fatal(err)
		}
	}
	if k, _, err := wire.Read(brain); err != nil || k != wire.Ready {
		t.Fatalf("ready = %c %v", k, err)
	}
	start := time.Now()
	video, audio := 0, 0
	for audio < 120 {
		k, p, err := wire.Read(brain)
		if err != nil {
			t.Fatal(err)
		}
		switch k {
		case wire.Video:
			if video == 0 && p[0] != 1 {
				t.Fatal("first frame is not a key frame")
			}
			video++
		case wire.Audio:
			audio++
		}
	}
	if took := time.Since(start); took < time.Second*18/10 {
		t.Fatalf("120 frames in %v: not paced", took)
	}
	if video == 0 {
		t.Fatal("no video")
	}
	_ = wire.Write(brain, wire.Peek, []byte{0xA0, 0, 0, 0x08, 12, 0, 0, 0})
	for {
		k, p, err := wire.Read(brain)
		if err != nil {
			t.Fatal(err)
		}
		if k == wire.Peeked {
			if string(p) != string(rom[0xA0:0xAC]) {
				t.Fatalf("peeked %q", p)
			}
			break
		}
	}
	_ = wire.Write(brain, wire.SaveState, nil)
	for {
		k, p, err := wire.Read(brain)
		if err != nil {
			t.Fatal(err)
		}
		if k == wire.State {
			if len(p) == 0 {
				t.Fatal("empty state")
			}
			break
		}
	}
	brain.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("run: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("console did not stop when the socket closed")
	}
}
