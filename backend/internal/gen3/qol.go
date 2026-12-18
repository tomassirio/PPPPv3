package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

// ErrNoQoLPatch: the QoL patches have no verified addresses for this ROM revision.
var ErrNoQoLPatch = errors.New("no QoL patch for this ROM revision")

// Unused EWRAM scratch address right after CatchBlockRAM (0x0203FE00..0x0203FE23).
// Zeroed on cold boot / soft reset, preserved inside mGBA save states, never written to .sav.
const (
	RepelRAM = 0x0203FE40 // uint16 item ID of last Repel used (0 = unset; falls back to Bag scan)
)

// qolAlloc hands out 4-byte-aligned blocks from freeQoL..freeQoLEnd, checking every byte is 0xFF.
type qolAlloc struct {
	rom []byte
	cur uint32
}

func newQoLAlloc(rom []byte) (*qolAlloc, error) {
	if len(rom) < freeQoLEnd-romBase {
		return nil, errors.New("qol: ROM shorter than freeQoL")
	}
	return &qolAlloc{rom: rom, cur: freeQoL}, nil
}

func (a *qolAlloc) put(data []byte) (uint32, error) {
	addr := (a.cur + 3) &^ 3
	end := addr + uint32(len(data))
	if end > freeQoLEnd {
		return 0, fmt.Errorf("qol: out of free ROM space (need 0x%X > 0x%X)", end, freeQoLEnd)
	}
	off := int(addr - romBase)
	for i := range len(data) {
		if a.rom[off+i] != 0xFF {
			return 0, fmt.Errorf("qol: free space at 0x%08X is not 0xFF (0x%02X)", addr+uint32(i), a.rom[off+i])
		}
	}
	copy(a.rom[off:], data)
	a.cur = end
	return addr, nil
}

// encodeQoLText encodes ASCII + minimal Gen 3 tokens (\n -> 0xFE, ... -> 0xB0, {STR_VAR_2} -> 0xFD 0x03)
// into Gen 3's EOS-terminated charset.
func encodeQoLText(s string) []byte {
	var out []byte
	for i := 0; i < len(s); {
		switch {
		case s[i] == '{' && i+11 <= len(s) && s[i:i+11] == "{STR_VAR_2}":
			out = append(out, 0xFD, 0x03)
			i += 11
		case i+3 <= len(s) && s[i:i+3] == "...":
			out = append(out, 0xB0)
			i += 3
		case s[i] == '\n':
			out = append(out, 0xFE)
			i++
		case s[i] == ' ':
			out = append(out, 0x00)
			i++
		case s[i] >= 'A' && s[i] <= 'Z':
			out = append(out, 0xBB+s[i]-'A')
			i++
		case s[i] >= 'a' && s[i] <= 'z':
			out = append(out, 0xD5+s[i]-'a')
			i++
		case s[i] >= '0' && s[i] <= '9':
			out = append(out, 0xA1+s[i]-'0')
			i++
		case s[i] == '!':
			out = append(out, 0xAB)
			i++
		case s[i] == '?':
			out = append(out, 0xAC)
			i++
		case s[i] == '.':
			out = append(out, 0xAD)
			i++
		case s[i] == '-':
			out = append(out, 0xAE)
			i++
		case s[i] == '\'':
			out = append(out, 0xB4)
			i++
		case s[i] == ',':
			out = append(out, 0xB8)
			i++
		case s[i] == ':':
			out = append(out, 0xF0)
			i++
		default:
			panic(fmt.Sprintf("encodeQoLText: unsupported char %q in %q", s[i], s))
		}
	}
	return append(out, 0xFF)
}

func checkAndWrite(rom []byte, addr uint32, old, rep []byte, what string) error {
	if len(old) != len(rep) {
		return fmt.Errorf("qol %s: length mismatch (%d vs %d)", what, len(old), len(rep))
	}
	off := int(addr - romBase)
	if off < 0 || off+len(old) > len(rom) {
		return fmt.Errorf("qol %s: address 0x%08X out of range", what, addr)
	}
	if !bytes.Equal(rom[off:off+len(old)], old) {
		return fmt.Errorf("qol %s: unexpected bytes at 0x%08X (got %x, want %x)", what, addr, rom[off:off+len(old)], old)
	}
	copy(rom[off:], rep)
	return nil
}

func checkAndWriteU32(rom []byte, addr, old, rep uint32, what string) error {
	var ob, rb [4]byte
	binary.LittleEndian.PutUint32(ob[:], old)
	binary.LittleEndian.PutUint32(rb[:], rep)
	return checkAndWrite(rom, addr, ob[:], rb[:], what)
}

// patchString verifies the string at addr starts with prefix and fits rep before its 0xFF EOS,
// then overwrites it in place (padding remaining bytes up to the old EOS with 0xFF).
func patchString(rom []byte, addr uint32, prefix, rep string, what string) error {
	off := int(addr - romBase)
	if off < 0 || off >= len(rom) {
		return fmt.Errorf("qol %s: string 0x%08X out of range", what, addr)
	}
	want := encodeQoLText(prefix)
	want = want[:len(want)-1] // strip EOS for prefix match
	if off+len(want) > len(rom) || !bytes.Equal(rom[off:off+len(want)], want) {
		return fmt.Errorf("qol %s: string at 0x%08X does not start with %q", what, addr, prefix)
	}
	end := bytes.IndexByte(rom[off:], 0xFF)
	if end < 0 {
		return fmt.Errorf("qol %s: string at 0x%08X has no EOS", what, addr)
	}
	enc := encodeQoLText(rep)
	if len(enc) > end+1 {
		return fmt.Errorf("qol %s: %q (%d B) does not fit in %d B at 0x%08X", what, rep, len(enc), end+1, addr)
	}
	copy(rom[off:], enc)
	for i := len(enc); i <= end; i++ {
		rom[off+i] = 0xFF
	}
	return nil
}

// PatchQoL applies all PPPPv3 in-game QoL patches (docs/superpowers/specs/2026-12-18-qol-design.md)
// to rom in place. Every overwritten byte is verified first, so applying twice or on an unsupported
// revision fails cleanly without corrupting the ROM. Safe to combine in any order with PatchSprite,
// PatchTeamOutfit, PatchRibbons, PatchNicknames and PatchCatchBlock.
func PatchQoL(rom []byte) error {
	if len(rom) < 0xC0 {
		return ErrNoQoLPatch
	}
	code := fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])
	tp, ok := qolTextPatches[code]
	if !ok {
		return ErrNoQoLPatch
	}
	alloc, err := newQoLAlloc(rom)
	if err != nil {
		return err
	}
	if err := patchQoLText(rom, tp); err != nil {
		return err
	}
	if mp, ok := qolMechPatches[code]; ok {
		if err := patchQoLMech(rom, alloc, mp); err != nil {
			return err
		}
	}
	return nil
}
