package gen3

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"testing"
)

// TestPlayerSheetROMs cuts both sheets from every ROM in $PPPP_TEST_ROMS (never committed): the
// .sym addresses must land on real frames. Skips without ROMs.
func TestPlayerSheetROMs(t *testing.T) {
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
			t.Logf("%s: not a supported revision", filepath.Base(path))
			continue
		}
		t.Run(filepath.Base(path), func(t *testing.T) {
			var sheets [2]*image.Paletted
			for gender := range uint8(2) {
				img, ok := PlayerSheet(rom, gender)
				if !ok || img.Bounds().Dx() != 144 || img.Bounds().Dy() != 32 {
					t.Fatalf("gender %d: %v", gender, ok)
				}
				for f := range 9 {
					drawn := 0
					for y := range 32 {
						for x := range 16 {
							if img.ColorIndexAt(f*16+x, y) != 0 {
								drawn++
							}
						}
					}
					if drawn < 40 || drawn > 400 { // a trainer fills about 150 of 512
						t.Errorf("gender %d frame %d: %d pixels drawn: not a trainer frame", gender, f, drawn)
					}
				}
				colours := map[any]bool{}
				for _, c := range img.Palette[1:] {
					colours[c] = true
				}
				if len(colours) < 6 {
					t.Errorf("gender %d: %d distinct colours: not a palette", gender, len(colours))
				}
				sheets[gender] = img
			}
			if bytes.Equal(sheets[0].Pix, sheets[1].Pix) {
				t.Error("Brendan and May are the same frames")
			}
		})
	}
}
