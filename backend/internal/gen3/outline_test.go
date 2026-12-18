package gen3

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestLinkPlace(t *testing.T) {
	// Oldale (20x20) north of Route 101 (20x20); Route 103 (80 wide) north of Oldale, 10 to the left.
	n := Link{Side: North, W: 20, H: 20}
	if x, y := n.At(20, 20); x != 0 || y != -20 {
		t.Fatalf("north at %d,%d", x, y)
	}
	if x, y, w, h := n.Band(); x != 0 || y != 12 || w != 20 || h != 8 {
		t.Fatalf("north band %d,%d %dx%d", x, y, w, h)
	}
	e := Link{Side: East, Offset: -10, W: 80, H: 22}
	if x, y := e.At(20, 20); x != 20 || y != -10 {
		t.Fatalf("east at %d,%d", x, y)
	}
	if x, y, w, h := e.Band(); x != 0 || y != 0 || w != 8 || h != 22 {
		t.Fatalf("east band %d,%d %dx%d", x, y, w, h)
	}
	if x, y, w, h := (Link{Side: West, W: 4, H: 3}).Band(); x != 0 || w != 4 || h != 3 || y != 0 {
		t.Fatalf("a narrow west map's band %d,%d %dx%d", x, y, w, h)
	}
}

func TestOutlinePNG(t *testing.T) {
	o := Outline{W: 32, H: 16, Px: make([]bool, 32*16)}
	o.Px[3*32+20] = true // in the second tile
	img, err := png.Decode(bytes.NewReader(o.PNG(1, 0, 1, 1)))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 16 || img.Bounds().Dy() != 16 {
		t.Fatalf("size %v", img.Bounds())
	}
	if _, _, _, a := img.At(4, 3).RGBA(); a == 0 {
		t.Fatal("the line pixel is transparent")
	}
	if _, _, _, a := img.At(5, 3).RGBA(); a != 0 {
		t.Fatal("a plain pixel is drawn")
	}
}

// TestReadOutlineROMs draws real maps from every ROM in $PPPP_TEST_ROMS (pret data/layouts, the same
// in all three games): lines hug the trees and the closed edges; buildings, tall grass and ledges
// get none; a connected edge none.
func TestReadOutlineROMs(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	ran := 0
	for _, p := range paths {
		rom, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := Identify(rom); !ok {
			continue
		}
		ran++
		t.Run(filepath.Base(p), func(t *testing.T) {
			read := func(num int) Outline {
				o, ok := ReadOutline(rom, 0, num)
				if !ok || o.H < 320 {
					t.Fatalf("map %d: ok %v, %dx%d px", num, ok, o.W, o.H)
				}
				return o
			}
			// any is whether a line pixel lies in pixels x0..x1, y0..y1.
			any := func(o Outline, x0, y0, x1, y1 int) bool {
				for y := y0; y < y1; y++ {
					for x := x0; x < x1; x++ {
						if x >= 0 && y >= 0 && x < o.W && y < o.H && o.Px[y*o.W+x] {
							return true
						}
					}
				}
				return false
			}
			lr := read(9) // MAP_LITTLEROOT_TOWN
			if len(lr.Links) != 1 || lr.Links[0] != (Link{Side: North, Group: 0, Num: 16, W: 20, H: 20}) {
				t.Fatalf("Littleroot's links: %+v", lr.Links)
			}
			switch {
			case !any(lr, 0, 160, 2, 176): // the west edge, row 10: the border's trees beyond
				t.Fatal("no line along Littleroot's west edge")
			case !any(lr, 128, 272, 144, 320): // over the south trees' canopy, column 8
				t.Fatal("no line over Littleroot's south trees")
			case any(lr, 166, 0, 186, 2): // the path north into Route 101, clear of its trees
				t.Fatal("a line across the seam to Route 101")
			case any(lr, 44, 188, 164, 272): // round the lab (tiles 3-9, 12-16)
				t.Fatal("a line round the lab")
			}
			r101 := read(16) // MAP_ROUTE101
			switch {
			case any(r101, 48, 48, 80, 96): // the middle of the tall grass west of the path (3-4, 3-5)
				t.Fatal("a line in Route 101's tall grass")
			case any(r101, 112, 96, 168, 112): // the ledge (7-10, 6), clear of the tree east of it
				t.Fatal("a line along Route 101's ledge")
			}
			if r103 := read(18); r103.W != 1280 || any(r103, 80, 196, 224, 204) { // its long ledge (5-13, 12; 4 is by a tree)
				t.Fatalf("Route 103 (%d px wide): a line along its ledge", r103.W)
			}
			old := read(10) // MAP_OLDALE_TOWN: its west house, tiles 4-7, 4-7
			if any(old, 60, 60, 132, 132) {
				t.Fatal("a line round Oldale's house")
			}
			r102 := read(17) // MAP_ROUTE102: trainers standing directly under trees (tiles (19,4) and (33,14))
			if any(r102, 19*16, 4*16-8, 20*16, 5*16) || any(r102, 33*16, 14*16-8, 34*16, 15*16) {
				t.Fatal("a line crosses over a Route 102 trainer sprite")
			}
		})
	}
	if ran == 0 {
		t.Skip("PPPP_TEST_ROMS has no Gen 3 .gba files")
	}
	if _, ok := ReadOutline(make([]byte, 0x100), 0, 16); ok {
		t.Fatal("an unknown ROM read")
	}
}
