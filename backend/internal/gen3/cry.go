package gen3

import (
	"bytes"
	"encoding/binary"
)

// The legendaries on the boxes, in the cartridges' cry table (the same order in Ruby, Sapphire and Emerald).
const (
	CryGroudon  = 369
	CryKyogre   = 370
	CryRayquaza = 371
)

const (
	CryCount     = 388 // entries of gCryTable
	cryEntrySize = 12  // ToneData: type, key, length, pan, *wave, attack, decay, sustain, release
	cryBlock     = 33  // bytes of 64 samples: one whole, then 63 four-bit steps
)

var (
	cryHead  = []byte{0x20, 60, 0, 0} // a compressed wave, played as recorded on middle C
	cryTail  = []byte{0xFF, 0, 0xFF, 0}
	crySteps = [16]int8{0, 1, 4, 9, 16, 25, 36, 49, -64, -49, -36, -25, -16, -9, -4, -1}
)

// cryTable finds gCryTable, the one long run of cry entries.
func cryTable(rom []byte) (int, bool) {
	is := func(at int) bool {
		return at+cryEntrySize <= len(rom) && bytes.Equal(rom[at:at+4], cryHead) && bytes.Equal(rom[at+8:at+12], cryTail)
	}
	for at := 0; at+CryCount*cryEntrySize <= len(rom); at += 4 {
		n := 0
		for n < CryCount && is(at+n*cryEntrySize) {
			n++
		}
		if n == CryCount {
			return at, true
		}
	}
	return 0, false
}

// CryWAV is a Pokémon's cry as the cartridge has it: a 16-bit mono WAV.
func CryWAV(rom []byte, cry int) ([]byte, bool) {
	table, ok := cryTable(rom)
	if !ok || cry < 0 || cry >= CryCount {
		return nil, false
	}
	// WaveData: type (1: compressed), rate * 1024, loop start, sample count - 1, the samples
	wave := int64(binary.LittleEndian.Uint32(rom[table+cry*cryEntrySize+4:])) - romBase
	if wave < 0 || wave+16 > int64(len(rom)) || binary.LittleEndian.Uint16(rom[wave:]) != 1 {
		return nil, false
	}
	rate := binary.LittleEndian.Uint32(rom[wave+4:]) / 1024
	size := int64(binary.LittleEndian.Uint32(rom[wave+12:]))
	data := rom[wave+16:]
	if rate == 0 || (size+63)/64*cryBlock > int64(len(data)) {
		return nil, false
	}

	pcm := make([]byte, 0, size*2)
	put := func(s int8) {
		if int64(len(pcm)) < size*2 {
			pcm = binary.LittleEndian.AppendUint16(pcm, uint16(int16(s)<<8))
		}
	}
	for ; int64(len(pcm)) < size*2; data = data[cryBlock:] {
		s := int8(data[0])
		put(s)
		for i, b := range data[1:cryBlock] {
			if i > 0 { // the first step's high half is unused
				s += crySteps[b>>4]
				put(s)
			}
			s += crySteps[b&15]
			put(s)
		}
	}

	le := binary.LittleEndian
	out := append(make([]byte, 0, 44+len(pcm)), "RIFF"...)
	out = le.AppendUint32(out, uint32(36+len(pcm)))
	out = append(out, "WAVEfmt "...)
	out = le.AppendUint32(out, 16)
	out = le.AppendUint16(out, 1) // PCM
	out = le.AppendUint16(out, 1) // mono
	out = le.AppendUint32(out, rate)
	out = le.AppendUint32(out, rate*2)
	out = le.AppendUint16(out, 2)
	out = le.AppendUint16(out, 16)
	out = append(out, "data"...)
	out = le.AppendUint32(out, uint32(len(pcm)))
	return append(out, pcm...), true
}
