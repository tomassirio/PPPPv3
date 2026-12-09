package gen3

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestRegionMapROMs draws the region map from every ROM in $PPPP_TEST_ROMS (never committed): the
// .sym addresses must land on the real picture. Skips without ROMs.
func TestRegionMapROMs(t *testing.T) {
	dir := os.Getenv("PPPP_TEST_ROMS")
	paths, _ := filepath.Glob(filepath.Join(dir, "*.gba"))
	if dir == "" || len(paths) == 0 {
		t.Skip("PPPP_TEST_ROMS has no .gba files")
	}
	var first []byte
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := Identify(rom); !ok {
			continue
		}
		t.Run(filepath.Base(path), func(t *testing.T) {
			img, ok := RegionMap(rom)
			if !ok || img.Bounds().Dx() != MapW*8 || img.Bounds().Dy() != MapH*8 {
				t.Fatalf("%v %v", ok, img)
			}
			if blank := bytes.Count(img.Pix, []byte{0}); blank > len(img.Pix)/100 {
				t.Errorf("%d of %d pixels transparent: not the map", blank, len(img.Pix))
			}
			used := map[uint8]bool{}
			for _, c := range img.Pix {
				used[c] = true
			}
			if len(used) < 12 {
				t.Errorf("%d colours: not the map", len(used))
			}
			// Sea south of Slateport (cell 14, 12; no section there), land at Rustboro (0, 5).
			sea, land := img.At(14*8+4, 12*8+4), img.At(4, 5*8+1)
			if r, g, b, _ := sea.RGBA(); b <= r || b <= g {
				t.Errorf("south of Slateport is %v, not sea", sea)
			}
			if r, g, b, _ := land.RGBA(); r == g && g == b {
				t.Errorf("Rustboro is %v", land)
			}
			if first == nil {
				first = img.Pix
			} else if !bytes.Equal(first, img.Pix) {
				t.Error("the games draw different maps")
			}
		})
	}
	if _, ok := RegionMap(header("AXVE", 0)); ok {
		t.Error("a ROM cut short gave a map")
	}
}
