package emu

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"image"
	"image/png"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

const (
	Width  = 240
	Height = 160
)

// Encoder turns frames into Video payloads: RGB555 little-endian, XORed with the previous frame
// (mostly zeros), raw-deflated. The first byte says whether it is a key frame (XOR against black);
// then CamLen bytes of the camera the frame shows (frontend/src/lib/screen.ts camOf), then the pixels.
type Encoder struct {
	prev, cur []byte
	cam       []byte // the last frame's camera: a new one is sent even over the same pixels
	buf       bytes.Buffer
	fw        *flate.Writer
}

func NewEncoder() *Encoder {
	fw, _ := flate.NewWriter(nil, flate.BestSpeed)
	return &Encoder{prev: make([]byte, Width*Height*2), cur: make([]byte, Width*Height*2), fw: fw}
}

// CamLen is the camera's size in a Video payload: map group, map number (int8; group -1: no
// camera, off the overworld), x, y, dx, dy (int16 LE), and popup width, height (uint8, GBA px; 0
// when no map name popup shows), a gen3.Camera.
const CamLen = 12

// camBytes is cam as a Video payload carries it.
func camBytes(cam gen3.Camera, ok bool) []byte {
	if !ok {
		cam = gen3.Camera{Group: -1}
	}
	b := []byte{byte(cam.Group), byte(cam.Num)}
	for _, v := range []int16{cam.X, cam.Y, cam.DX, cam.DY} {
		b = binary.LittleEndian.AppendUint16(b, uint16(v))
	}
	return append(b, cam.PopupW, cam.PopupH)
}

// Encode takes mGBA's XBGR8888 pixels and the camera they show (camBytes). It returns nil when
// neither changed and key is false.
func (e *Encoder) Encode(px []uint32, cam []byte, key bool) []byte {
	if key {
		clear(e.prev)
	}
	changed := false
	for i, p := range px {
		r, g, b := p&0xff>>3, p>>8&0xff>>3, p>>16&0xff>>3
		c := uint16(r | g<<5 | b<<10)
		x := c ^ binary.LittleEndian.Uint16(e.prev[2*i:])
		changed = changed || x != 0
		binary.LittleEndian.PutUint16(e.cur[2*i:], x)
		binary.LittleEndian.PutUint16(e.prev[2*i:], c)
	}
	if !changed && !key && bytes.Equal(cam, e.cam) {
		return nil
	}
	e.cam = append(e.cam[:0], cam...)
	e.buf.Reset()
	if key {
		e.buf.WriteByte(1)
	} else {
		e.buf.WriteByte(0)
	}
	e.buf.Write(cam)
	e.fw.Reset(&e.buf)
	_, _ = e.fw.Write(e.cur)
	_ = e.fw.Close()
	return bytes.Clone(e.buf.Bytes())
}

// Still is mGBA's XBGR8888 pixels as a PNG: the last frame watchers see while a console is offline.
func Still(px []uint32) ([]byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, Width, Height))
	for i, p := range px {
		copy(img.Pix[4*i:], []byte{byte(p), byte(p >> 8), byte(p >> 16), 0xff})
	}
	var b bytes.Buffer
	err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&b, img)
	return b.Bytes(), err
}
