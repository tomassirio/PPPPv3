package gen3

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPatchHMDittoRefuses(t *testing.T) {
	if err := PatchHMDitto(make([]byte, 0x100)); !errors.Is(err, ErrNoHMDittoPatch) {
		t.Fatalf("short/blank ROM: got %v, want ErrNoHMDittoPatch", err)
	}
	rom := make([]byte, freeEnd-romBase)
	copy(rom[0xAC:], "BPEE")
	if err := PatchHMDitto(rom); err == nil || errors.Is(err, ErrNoHMDittoPatch) {
		t.Fatalf("zeroed BPEE0: got %v, want mismatch error", err)
	}
}

func TestPatchHMDittoROMs(t *testing.T) {
	dir := os.Getenv("PPPP_TEST_ROMS")
	paths, _ := filepath.Glob(filepath.Join(dir, "*.gba"))
	if dir == "" || len(paths) == 0 {
		t.Skip("PPPP_TEST_ROMS has no .gba files")
	}
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		rev := string(rom[0xAC:0xB0]) + string('0'+rom[0xBC])
		t.Run(rev, func(t *testing.T) {
			// Verify freeHMDitto region is all 0xFF.
			for addr := uint32(freeHMDitto); addr < freeHMDittoEnd; addr++ {
				if b := rom[addr-romBase]; b != 0xFF {
					t.Fatalf("freeHMDitto at 0x%08X is 0x%02X, want 0xFF", addr, b)
				}
			}

			patched := bytes.Clone(rom)
			if err := PatchHMDitto(patched); err != nil {
				t.Fatalf("PatchHMDitto: %v", err)
			}
			// Double patch must fail.
			if err := PatchHMDitto(bytes.Clone(patched)); err == nil {
				t.Fatalf("double PatchHMDitto succeeded; want error")
			}

			// Must compose cleanly with all other patches.
			all := bytes.Clone(rom)
			for _, p := range []struct {
				name string
				fn   func([]byte) error
			}{
				{"qol", PatchQoL},
				{"ribbons", PatchRibbons},
				{"nicknames", PatchNicknames},
				{"catchblock", PatchCatchBlock},
				{"hmditto", PatchHMDitto},
			} {
				if err := p.fn(all); err != nil {
					t.Fatalf("compose %s: %v", p.name, err)
				}
			}
		})
	}
}
