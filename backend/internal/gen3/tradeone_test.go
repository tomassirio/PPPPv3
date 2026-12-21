package gen3

import (
	"bytes"
	"testing"
)

// TestPatchTradeOneROMs patches each mapped ROM once (each site jumps where it should), refuses an
// already-patched one, and changes nothing but the sites and its own free space.
func TestPatchTradeOneROMs(t *testing.T) {
	for name, raw := range testROMs(t) {
		t.Run(name, func(t *testing.T) {
			rom := append([]byte(nil), raw...)
			err := PatchTradeOne(rom)
			code := string(raw[0xAC:0xB0]) + string(rune('0'+raw[0xBC]))
			if _, mapped := tradeOneSites[code]; !mapped {
				if err != ErrNoTradeOnePatch {
					t.Fatalf("unmapped %s: %v", code, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if PatchTradeOne(rom) == nil {
				t.Fatal("patched twice")
			}
			want := map[uint32][]byte{tradeOneSites[code].at: {0x01, 0x20, 0x70, 0x47}} // R/S: movs r0, #1; bx lr
			if code == "BPEE0" {
				want = map[uint32][]byte{
					0x08079164: {0x00, 0x48, 0x00, 0x47, 0x81, 0xFF, 0xFB, 0x08},             // -> hook 1
					0x0807A70E: {0x01, 0x48, 0x00, 0x47, 0xC0, 0x46, 0xA1, 0xFF, 0xFB, 0x08}, // -> hook 2
				}
			}
			for at, b := range want {
				if got := rom[at-romBase : at-romBase+uint32(len(b))]; !bytes.Equal(got, b) {
					t.Errorf("%#x: %x, want %x", at, got, b)
				}
				copy(rom[at-romBase:], raw[at-romBase:at-romBase+uint32(len(b))])
			}
			copy(rom[freeTradeOne-romBase:freeTradeOneEnd-romBase], raw[freeTradeOne-romBase:])
			if !bytes.Equal(rom, raw) {
				t.Fatal("bytes changed outside the sites and the free space")
			}
		})
	}
}
