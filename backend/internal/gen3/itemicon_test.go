package gen3

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// TestItemIconROMs draws Emerald's item icons from $PPPP_TEST_ROMS (never committed): every named item
// has one with colour in it, and Ruby/Sapphire have none. PPPP_ITEM_ICON_OUT=dir writes Master
// Ball's to look at. Skips without ROMs.
func TestItemIconROMs(t *testing.T) {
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
		r, ok := Identify(rom)
		if !ok {
			continue
		}
		names, _ := ItemNames(rom)
		if r.Game != Emerald {
			if _, ok := ItemIcon(rom, 1); ok {
				t.Errorf("%s: an item icon outside Emerald", filepath.Base(path))
			}
			continue
		}
		for id := range names {
			img, ok := ItemIcon(rom, id)
			if !ok {
				t.Errorf("item %d %q: no icon", id, names[id])
				continue
			}
			lit := 0
			for _, c := range img.Pix {
				if c != 0 {
					lit++
				}
			}
			if lit < 20 {
				t.Errorf("item %d %q: %d pixels", id, names[id], lit)
			}
		}
		if out := os.Getenv("PPPP_ITEM_ICON_OUT"); out != "" {
			img, _ := ItemIcon(rom, 1)
			f, _ := os.Create(filepath.Join(out, "master-ball.png"))
			_ = png.Encode(f, img)
			f.Close()
		}
	}
	if _, ok := ItemIcon(header("BPEE", 0), 1); ok {
		t.Error("a ROM cut short gave an icon")
	}
}
