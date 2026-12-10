package gen3

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestBadgeROMs draws the 8 gym badges from every ROM in $PPPP_TEST_ROMS (never committed): each
// 16x16, mostly drawn, all different, the same in every game. Skips without ROMs.
func TestBadgeROMs(t *testing.T) {
	dir := os.Getenv("PPPP_TEST_ROMS")
	paths, _ := filepath.Glob(filepath.Join(dir, "*.gba"))
	if dir == "" || len(paths) == 0 {
		t.Skip("PPPP_TEST_ROMS has no .gba files")
	}
	var first [][]byte
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := Identify(rom); !ok {
			continue
		}
		t.Run(filepath.Base(path), func(t *testing.T) {
			var all [][]byte
			for n := 1; n <= 8; n++ {
				img, ok := Badge(rom, n)
				if !ok || img.Bounds().Dx() != 16 || img.Bounds().Dy() != 16 {
					t.Fatalf("badge %d: %v", n, ok)
				}
				if drawn := 256 - bytes.Count(img.Pix, []byte{0}); drawn < 64 {
					t.Errorf("badge %d: %d pixels drawn", n, drawn)
				}
				for i, o := range all {
					if bytes.Equal(o, img.Pix) {
						t.Errorf("badges %d and %d are the same", i+1, n)
					}
				}
				coloured := false
				for _, i := range img.Pix {
					r, g, b, _ := img.Palette[i].RGBA()
					coloured = coloured || r != g || g != b
				}
				if !coloured {
					t.Errorf("badge %d is not tinted", n)
				}
				all = append(all, img.Pix)
			}
			if first == nil {
				first = all
			} else {
				for i := range all {
					if !bytes.Equal(first[i], all[i]) {
						t.Errorf("badge %d differs between the games", i+1)
					}
				}
			}
		})
	}
	if _, ok := Badge(header("AXVE", 0), 1); ok {
		t.Error("a ROM cut short gave a badge")
	}
	if _, ok := Badge(nil, 1); ok {
		t.Error("no ROM gave a badge")
	}
}
