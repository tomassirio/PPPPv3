package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The routine itself runs in emu/catchblock_test.go; here: the bitmap write, a refused patch, and on
// each real ROM that the functions the routine calls are the ones ItemUseInBattle_PokeBall calls
// for "The BOX is full." (its bl targets and literal pool), and the patch's checks.
func TestCatchBlock(t *testing.T) {
	w := CatchBlockWrite([]uint8{0, 9, 255}, 0xCAFEBABE)
	if w.Addr != CatchBlockRAM || len(w.Data) != 36 || w.Data[0] != 1 || w.Data[1] != 2 || w.Data[31] != 0x80 ||
		binary.LittleEndian.Uint32(w.Data[32:]) != 0xCAFEBABE {
		t.Fatalf("write %+v", w)
	}
	if err := PatchCatchBlock(make([]byte, 0x100)); !errors.Is(err, ErrNoCatchPatch) {
		t.Fatalf("unknown ROM: %v", err)
	}
	rom := make([]byte, 16<<20)
	copy(rom[0xAC:], "BPEE")
	orig := bytes.Clone(rom)
	if err := PatchCatchBlock(rom); err == nil || errors.Is(err, ErrNoCatchPatch) {
		t.Fatalf("wrong code: %v", err)
	}
	if !bytes.Equal(rom, orig) {
		t.Fatal("a refused patch changed the ROM")
	}

	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		p, ok := catchPatches[fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])]
		if _, known := Identify(rom); !known || !ok {
			continue
		}
		le := binary.LittleEndian
		fn := rom[p.orig-romBase:][:p.origLen]
		var calls, words []uint32
		for i := 0; i+4 <= len(fn); i += 2 {
			hi, lo := le.Uint16(fn[i:]), le.Uint16(fn[i+2:])
			if hi&0xF800 == 0xF000 && lo&0xF800 == 0xF800 {
				off := int32(hi&0x7FF)<<21>>9 | int32(lo&0x7FF)<<1
				calls = append(calls, uint32(int32(p.orig)+int32(i)+4+off)|1)
			}
		}
		for i := 0; i+4 <= len(fn); i += 4 { // the literal pools among the code
			words = append(words, le.Uint32(fn[i:]))
		}
		if !slices.Contains(calls, p.display) || !slices.Contains(words, p.close) || p.erase != 0 && !slices.Contains(calls, p.erase) {
			t.Fatalf("%s: calls %X, words %X", filepath.Base(path), calls, words)
		}
		patched := bytes.Clone(rom)
		if err := PatchNicknames(patched); err != nil {
			t.Fatal(err)
		}
		if err := PatchCatchBlock(patched); err != nil {
			t.Fatalf("%s: %v", filepath.Base(path), err)
		}
		if err := PatchCatchBlock(bytes.Clone(patched)); err == nil {
			t.Fatal("patching twice worked: the originals are not checked")
		}
	}
}
