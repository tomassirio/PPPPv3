package emu

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
)

const (
	Width  = 240
	Height = 160
)

// Encoder turns frames into Video payloads: RGB555 little-endian, XORed with the previous frame
// (mostly zeros), raw-deflated. The first byte says whether it is a key frame (XOR against black).
type Encoder struct {
	prev, cur []byte
	buf       bytes.Buffer
	fw        *flate.Writer
}

func NewEncoder() *Encoder {
	fw, _ := flate.NewWriter(nil, flate.BestSpeed)
	return &Encoder{prev: make([]byte, Width*Height*2), cur: make([]byte, Width*Height*2), fw: fw}
}

// Encode takes mGBA's XBGR8888 pixels. It returns nil when nothing changed and key is false.
func (e *Encoder) Encode(px []uint32, key bool) []byte {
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
	if !changed && !key {
		return nil
	}
	e.buf.Reset()
	if key {
		e.buf.WriteByte(1)
	} else {
		e.buf.WriteByte(0)
	}
	e.fw.Reset(&e.buf)
	_, _ = e.fw.Write(e.cur)
	_ = e.fw.Close()
	return bytes.Clone(e.buf.Bytes())
}
