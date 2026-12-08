package emu

import (
	"bytes"
	"image/gif"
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
	// Two writes in one Poke, then a Peek over both.
	poke := []byte{0x00, 0xFF, 0x03, 0x02, 2, 0, 0, 0, 7, 8, 0x10, 0xFF, 0x03, 0x02, 1, 0, 0, 0, 9}
	_ = wire.Write(brain, wire.Poke, poke)
	_ = wire.Write(brain, wire.Peek, []byte{0x00, 0xFF, 0x03, 0x02, 17, 0, 0, 0})
	_ = wire.Write(brain, wire.Peek, []byte{0xA0, 0, 0, 0x08, 12, 0, 0, 0})
	for peeks := 0; peeks < 2; {
		k, p, err := wire.Read(brain)
		if err != nil {
			t.Fatal(err)
		}
		if k != wire.Peeked {
			continue
		}
		peeks++
		if len(p) < 8 {
			t.Fatalf("peeked without the request: %v", p)
		}
		p = p[8:] // the request, echoed
		if peeks == 1 && (len(p) != 17 || p[0] != 7 || p[1] != 8 || p[16] != 9) {
			t.Fatalf("poked then peeked %v", p)
		}
		if peeks == 2 && string(p) != string(rom[0xA0:0xAC]) {
			t.Fatalf("peeked %q", p)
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
	// The last frames as a GIF: 120 frames ran, so 30 are held.
	_ = wire.Write(brain, wire.Replay, nil)
	for {
		k, p, err := wire.Read(brain)
		if err != nil {
			t.Fatal(err)
		}
		if k != wire.Replay {
			continue
		}
		g, err := gif.DecodeAll(bytes.NewReader(p))
		if err != nil {
			t.Fatalf("replay: %v", err)
		}
		if g.Config.Width != Width || g.Config.Height != Height || len(g.Image) == 0 || len(g.Image) > ReplayFrames {
			t.Fatalf("replay %dx%d, %d frames", g.Config.Width, g.Config.Height, len(g.Image))
		}
		break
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
