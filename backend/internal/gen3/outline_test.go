package gen3

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// grid makes a Walkable from rows of '.' (walkable) and '#' (blocked).
func grid(rows ...string) Walkable {
	m := Walkable{W: len(rows[0]), H: len(rows)}
	for _, r := range rows {
		for _, c := range r {
			m.Ok = append(m.Ok, c == '.')
		}
	}
	return m
}

func TestEdges(t *testing.T) {
	got := Edges(grid(
		"#..#",
		"#..#",
		"####",
	))
	want := []Edge{
		{1, 2, 2, 'u'}, // the floor under the walkable 2x2: walker above
		{1, 0, 2, 'r'}, // left wall: walker right of the line at x=1
		{3, 0, 2, 'l'}, // right wall
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Edges = %v, want %v", got, want)
	}
	// The map's own edge is no border (the top row's walkable tiles touch it), and a run breaks
	// where its side flips.
	got = Edges(grid(
		".#",
		"#.",
	))
	want = []Edge{{0, 1, 1, 'u'}, {1, 1, 1, 'd'}, {1, 0, 1, 'l'}, {1, 1, 1, 'r'}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Edges = %v, want %v", got, want)
	}
	if e := Edges(grid("...", "...")); len(e) != 0 {
		t.Fatalf("an open field has borders: %v", e)
	}
}

// TestReadWalkableROMs reads Route 101 and Petalburg City from every ROM in $PPPP_TEST_ROMS: the
// layout's size, its trees, the path, the ledge row and Petalburg's pond.
func TestReadWalkableROMs(t *testing.T) {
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
			m, ok := ReadWalkable(rom, 0, 16) // MAP_ROUTE101
			if !ok || m.W != 20 || m.H != 20 {
				t.Fatalf("Route 101: ok %v, %dx%d, want 20x20", ok, m.W, m.H)
			}
			row := func(y int) string {
				var b strings.Builder
				for x := range m.W {
					if m.Ok[y*m.W+x] {
						b.WriteByte('.')
					} else {
						b.WriteByte('#')
					}
				}
				return b.String()
			}
			// Row 3: trees, the open field, trees; row 6: the ledge west of the path (pret
			// data/layouts/Route101/map.bin, the same in all three games).
			if row(3) != "##..............####" || !strings.HasPrefix(row(6), "##....#######") {
				t.Fatalf("Route 101 rows 3 and 6:\n%s\n%s", row(3), row(6))
			}
			if !m.Ok[19*m.W+10] { // the path south to Oldale's... north edge of Littleroot
				t.Fatal("Route 101's south exit is blocked")
			}
			pc, ok := ReadWalkable(rom, 0, 0) // MAP_PETALBURG_CITY
			if !ok || pc.Ok[14*pc.W+3] || !pc.Ok[12*pc.W+3] {
				t.Fatalf("Petalburg City: ok %v; the pond (3, 14) must be blocked, the street above it (3, 12) walkable", ok)
			}
			if !pc.Ok[5*pc.W+7] { // the house door north of the pond (MB_ANIMATED_DOOR, collision set)
				t.Fatal("Petalburg's house door is blocked")
			}
		})
	}
	if ran == 0 {
		t.Skip("PPPP_TEST_ROMS has no Gen 3 .gba files")
	}
	if _, ok := ReadWalkable(make([]byte, 0x100), 0, 16); ok {
		t.Fatal("an unknown ROM read")
	}
}
