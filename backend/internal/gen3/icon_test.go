package gen3

import (
	"image"
	"os"
	"path/filepath"
	"testing"
)

// TestIconROMs cuts icons and the gravestone from every ROM in $PPPP_TEST_ROMS; skips without ROMs.
func TestIconROMs(t *testing.T) {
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
			stone, ok := Gravestone(rom)
			if n := drawn(stone); !ok || n < 60 || n > 230 {
				t.Errorf("the gravestone: %v, %d pixels", ok, n)
			}
			for _, dex := range []uint16{1, 25, 263, 278, 386} {
				icon, ok := MonIcon(rom, dex)
				if n := drawn(icon); !ok || n < 200 || n > 1500 {
					t.Errorf("icon %d: %v, %d pixels", dex, ok, n)
				}
			}
			if _, ok := MonIcon(rom, 387); ok {
				t.Error("species 387 has an icon")
			}
		})
	}
	if _, ok := Gravestone(header("AXVE", 0)); ok {
		t.Error("a ROM cut short gave a gravestone")
	}
}

// drawn is how many pixels of img are not transparent.
func drawn(img *image.Paletted) (n int) {
	if img == nil {
		return 0
	}
	for _, c := range img.Pix {
		if c != 0 {
			n++
		}
	}
	return n
}
