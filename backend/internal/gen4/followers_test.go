package gen4

import (
	"image"
	"os"
	"path/filepath"
	"testing"
)

func TestFileOf(t *testing.T) {
	for dex, want := range map[int]int{1: 0, 3: 2, 4: 4, 25: 25, 26: 27, 201: 204, 202: 232, 252: 285, 261: 294, 384: 417, 386: 419} {
		if got := fileOf(dex) - first; got != want {
			t.Errorf("dex %d: file %d, want %d", dex, got, want)
		}
	}
}

// Needs the archive the admin page cuts (a followers.narc) in $PPPP_TEST_ROMS.
func TestFollowerROM(t *testing.T) {
	narc, err := os.ReadFile(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "followers.narc"))
	if err != nil {
		t.Skip("no followers.narc in PPPP_TEST_ROMS")
	}
	for dex := 1; dex <= species; dex++ {
		img, ok := Follower(narc, dex)
		if !ok {
			t.Fatalf("dex %d: no sprite", dex)
		}
		for f := range 2 * frames { // someone stands in every cell
			at := image.Pt(f%frames*Cell, f/frames*Cell)
			drawn := false
			for i := range Cell * Cell {
				drawn = drawn || img.ColorIndexAt(at.X+i%Cell, at.Y+i/Cell)%16 != 0
			}
			if !drawn {
				t.Errorf("dex %d: frame %d is empty", dex, f)
			}
		}
	}
	if _, ok := Follower(narc[:5000], 100); ok {
		t.Error("cut short, yet read")
	}
	if _, ok := Follower(nil, 1); ok {
		t.Error("read from nothing")
	}
}
