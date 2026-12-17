package emu

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"image/png"
	"io"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// decoder is the browser's job (frontend/src/lib/screen.ts); this twin checks the format.
type decoder struct{ screen []byte }

func (d *decoder) apply(t *testing.T, msg []byte) {
	if msg[0] == 1 {
		clear(d.screen)
	}
	raw, err := io.ReadAll(flate.NewReader(bytes.NewReader(msg[1+CamLen:])))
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
	cam := camBytes(gen3.Camera{Group: 0, Num: 9, X: 12, Y: -1, DX: -15, DY: 3, PopupW: 96, PopupH: 40}, true)
	d.apply(t, e.Encode(px, cam, true))
	if msg := e.Encode(px, cam, false); msg != nil {
		t.Fatalf("unchanged frame sent %d bytes", len(msg))
	}
	moved := camBytes(gen3.Camera{Group: 0, Num: 9, X: 12, Y: -1, DX: -14, DY: 3, PopupW: 96, PopupH: 38}, true)
	if msg := e.Encode(px, moved, false); msg == nil || !bytes.Equal(msg[1:1+CamLen], moved) {
		t.Fatalf("a camera move over the same pixels sent %v", msg)
	}
	if want := []byte{0, 9, 12, 0, 0xFF, 0xFF, 0xF2, 0xFF, 3, 0, 96, 38}; !bytes.Equal(moved, want) {
		t.Fatalf("camera bytes % x, want % x", moved, want)
	}
	if none := camBytes(gen3.Camera{X: 5}, false); none[0] != 0xFF || len(none) != CamLen {
		t.Fatalf("no camera: % x", none)
	}
	px[100] = 0x00f800f8 // red 31 (as 0xf8), blue 31
	msg := e.Encode(px, moved, false)
	if len(msg) > 200 { // deflate needs ~120 bytes for 76.8 KB of zeros
		t.Fatalf("one pixel cost %d bytes", len(msg))
	}
	d.apply(t, msg)
	if got := binary.LittleEndian.Uint16(d.screen[200:]); got != 31|31<<10 {
		t.Fatalf("pixel 100 = %#x", got)
	}
	d.apply(t, e.Encode(px, moved, true)) // a key frame alone rebuilds the screen
	if got := binary.LittleEndian.Uint16(d.screen[200:]); got != 31|31<<10 {
		t.Fatalf("after key frame pixel 100 = %#x", got)
	}
}

// Still is the screen as a PNG, for the offline tile: the same colours the frames carry.
func TestStill(t *testing.T) {
	px := make([]uint32, Width*Height)
	px[Width+2] = 0x00ff8000 // XBGR: blue ff, green 80, red 00
	b, err := Still(px)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil || img.Bounds().Dx() != Width || img.Bounds().Dy() != Height {
		t.Fatalf("png %v %v", img.Bounds(), err)
	}
	if r, g, bl, _ := img.At(2, 1).RGBA(); r>>8 != 0 || g>>8 != 0x80 || bl>>8 != 0xff {
		t.Fatalf("pixel %x %x %x", r>>8, g>>8, bl>>8)
	}
}
