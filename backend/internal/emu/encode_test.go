package emu

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"io"
	"testing"
)

// decoder is the browser's job (frontend/src/lib/screen.ts); this twin checks the format.
type decoder struct{ screen []byte }

func (d *decoder) apply(t *testing.T, msg []byte) {
	if msg[0] == 1 {
		clear(d.screen)
	}
	raw, err := io.ReadAll(flate.NewReader(bytes.NewReader(msg[1:])))
	if err != nil {
		t.Fatal(err)
	}
	for i := range d.screen {
		d.screen[i] ^= raw[i]
	}
}

func TestEncoder(t *testing.T) {
	e := NewEncoder()
	d := decoder{screen: make([]byte, Width*Height*2)}
	px := make([]uint32, Width*Height)
	for i := range px {
		px[i] = uint32(i) * 2654435761 // noise
	}
	d.apply(t, e.Encode(px, true))
	if msg := e.Encode(px, false); msg != nil {
		t.Fatalf("unchanged frame sent %d bytes", len(msg))
	}
	px[100] = 0x00f800f8 // red 31 (as 0xf8), blue 31
	msg := e.Encode(px, false)
	if len(msg) > 200 { // deflate needs ~120 bytes for 76.8 KB of zeros
		t.Fatalf("one pixel cost %d bytes", len(msg))
	}
	d.apply(t, msg)
	if got := binary.LittleEndian.Uint16(d.screen[200:]); got != 31|31<<10 {
		t.Fatalf("pixel 100 = %#x", got)
	}
	d.apply(t, e.Encode(px, true)) // a key frame alone rebuilds the screen
	if got := binary.LittleEndian.Uint16(d.screen[200:]); got != 31|31<<10 {
		t.Fatalf("after key frame pixel 100 = %#x", got)
	}
}
