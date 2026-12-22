package gen3

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// TestFramesROMs cuts the 20 window frames from every ROM in $PPPP_TEST_ROMS (never committed): the
// table's shape must be found, and each frame must be a frame (two colours at least)
// around nothing (the paper is cleared), with some of its drawing left on every side.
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
				if len(used) < 2 || f.Pix[12*24+12] != 0 {
					t.Errorf("frame %d: %d colours, middle %d: not a hollow frame", i+1, len(used), f.Pix[12*24+12])
				}
				var top, left, right, bottom bool
				for d := range 8 {
					top, left = top || f.ColorIndexAt(12, d) != 0, left || f.ColorIndexAt(d, 12) != 0
					bottom, right = bottom || f.ColorIndexAt(12, 23-d) != 0, right || f.ColorIndexAt(23-d, 12) != 0
				}
				if !top || !left || !right || !bottom {
					t.Errorf("frame %d: a side was cleared away", i+1)
				}
				if dir := os.Getenv("PPPP_FRAME_SHOTS"); dir != "" {
					var b bytes.Buffer
					_ = png.Encode(&b, f)
					_ = os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s-%02d.png", filepath.Base(path), i+1)), b.Bytes(), 0o644)
				}
			}
		})
	}
}
