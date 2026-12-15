package gen3

import (
	"os"
	"path/filepath"
	"testing"
)

// TestFramesROMs cuts the 20 window frames from every ROM in $PPPP_TEST_ROMS (never committed): the
// table's shape must be found, and each frame must be a frame (two colours at least, a paper middle).
// Skips without ROMs.
func TestFramesROMs(t *testing.T) {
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
		if _, ok := Identify(rom); !ok {
			continue
		}
		t.Run(filepath.Base(path), func(t *testing.T) {
			fs, ok := Frames(rom)
			if !ok || len(fs) != FrameCount {
				t.Fatalf("no frames: %v", ok)
			}
			for i, f := range fs {
				used := map[uint8]bool{}
				for _, c := range f.Pix {
					used[c] = true
				}
				if len(used) < 2 || f.Pix[12*24+12] == 0 { // the middle is the window's paper
					t.Errorf("frame %d: %d colours, middle %d: not a frame", i+1, len(used), f.Pix[12*24+12])
				}
			}
		})
	}
}
