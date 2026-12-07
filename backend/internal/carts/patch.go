package carts

import (
	"bytes"
	"errors"
	"fmt"
)

// BytePatch replaces Old with New at Offset. Old is checked first, so a patch made for another
// revision fails loudly instead of corrupting the game.
type BytePatch struct {
	Offset   int
	Old, New []byte
}

// Patch is one change to a ROM, for the ROM whose sha1 is SHA1: an IPS file, byte patches, or both
// (IPS first).
type Patch struct {
	Name, SHA1 string
	Bytes      []BytePatch
	IPS        []byte
}

// Patches is the registry Load applies from. Empty until a feature brings its patch.
var Patches []Patch

// Apply returns a patched copy of rom; rom itself is left alone.
func Apply(rom []byte, p Patch) ([]byte, error) {
	out := bytes.Clone(rom)
	if p.IPS != nil {
		var err error
		if out, err = applyIPS(out, p.IPS); err != nil {
			return nil, fmt.Errorf("patch %s: %w", p.Name, err)
		}
	}
	for _, b := range p.Bytes {
		end := b.Offset + len(b.Old)
		if len(b.Old) != len(b.New) || b.Offset < 0 || end > len(out) {
			return nil, fmt.Errorf("patch %s: bad byte patch at 0x%X", p.Name, b.Offset)
		}
		if !bytes.Equal(out[b.Offset:end], b.Old) {
			return nil, fmt.Errorf("patch %s: bytes at 0x%X are not what it expects (wrong revision?)", p.Name, b.Offset)
		}
		copy(out[b.Offset:], b.New)
	}
	return out, nil
}

var errShort = errors.New("ips: cut short")

// applyIPS applies an IPS patch: "PATCH", then records (3-byte offset, 2-byte size, data; size 0 =
// RLE: 2-byte count, 1 byte), then "EOF". A record past the end grows the ROM.
func applyIPS(rom, ips []byte) ([]byte, error) {
	if !bytes.HasPrefix(ips, []byte("PATCH")) {
		return nil, errors.New("ips: no PATCH header")
	}
	i := 5
	take := func(n int) ([]byte, error) {
		if i+n > len(ips) {
			return nil, errShort
		}
		b := ips[i : i+n]
		i += n
		return b, nil
	}
	for {
		head, err := take(3)
		if err != nil {
			return nil, err
		}
		if string(head) == "EOF" {
			return rom, nil
		}
		off := int(head[0])<<16 | int(head[1])<<8 | int(head[2])
		sz, err := take(2)
		if err != nil {
			return nil, err
		}
		var data []byte
		if n := int(sz[0])<<8 | int(sz[1]); n > 0 {
			if data, err = take(n); err != nil {
				return nil, err
			}
		} else {
			rle, err := take(3)
			if err != nil {
				return nil, err
			}
			data = bytes.Repeat(rle[2:3], int(rle[0])<<8|int(rle[1]))
		}
		if need := off + len(data); need > len(rom) {
			rom = append(rom, make([]byte, need-len(rom))...)
		}
		copy(rom[off:], data)
	}
}
