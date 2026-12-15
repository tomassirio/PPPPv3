package gen3

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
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
	m := grid(
		"#..#",
		"#..#",
		"####",
	)
	want := []Edge{
		{1, 0, 2, 'd', 0}, // the map's top edge meets its border blocks: a line
		{1, 2, 2, 'u', 0}, // the floor under the walkable 2x2: walker above
		{1, 0, 2, 'r', 0}, // left wall: walker right of the line at x=1
		{3, 0, 2, 'l', 0}, // right wall
	}
	if got := Edges(m); !reflect.DeepEqual(got, want) {
		t.Fatalf("Edges = %v, want %v", got, want)
	}
	// A connection north over the walkable stretch: no line at the seam.
	m.Open[north] = []bool{false, true, true, false}
	if got := Edges(m); !reflect.DeepEqual(got, want[1:]) {
		t.Fatalf("connected north: %v, want %v", got, want[1:])
	}
	// A blocked tile in an open field: four runs, each end turning an inner corner (the line reaches
	// round it), and a run breaks where its side flips.
	open := grid(
		"...",
		".#.",
		"...",
	)
	for s := range open.Open {
		open.Open[s] = []bool{true, true, true}
	}
	want = []Edge{{1, 1, 1, 'u', 3}, {1, 2, 1, 'd', 3}, {1, 1, 1, 'l', 3}, {2, 1, 1, 'r', 3}}
	if got := Edges(open); !reflect.DeepEqual(got, want) {
		t.Fatalf("Edges = %v, want %v", got, want)
	}
	for s := range open.Open {
		open.Open[s] = []bool{true, true, true}
	}
	open.Ok = []bool{true, true, true, true, true, true, true, true, true}
	if e := Edges(open); len(e) != 0 {
		t.Fatalf("an open field has borders: %v", e)
	}
}

// TestReadWalkableROMs reads Route 101 and Petalburg City from every ROM in $PPPP_TEST_ROMS: the
// layout's size, its trees, the path, the ledge row (no line), Petalburg's pond, Oldale's house outlined whole
// (roof and door), and
// Littleroot's edges (lines where the border's trees are, none toward Route 101).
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
			// Row 3: trees, the open field, trees; row 6: the ledge west of the path (7-10), hopped, so
			// no border, then the canopy of the trees below (11-14), outlined with them (pret
			// data/layouts/Route101/map.bin, the same in all three games).
			if row(3) != "##..............####" || row(6) != "##....#....####....." {
				t.Fatalf("Route 101 rows 3 and 6:\n%s\n%s", row(3), row(6))
			}
			for _, e := range Edges(m) {
				if (e.Side == 'u' || e.Side == 'd') && (e.Y == 6 || e.Y == 7) && e.X < 11 && e.X+e.N > 7 {
					t.Fatalf("a line along Route 101's ledge: %+v", e)
				}
			}
			if !m.Ok[19*m.W+10] { // the path south to Oldale's... north edge of Littleroot
				t.Fatal("Route 101's south exit is blocked")
			}
			pc, ok := ReadWalkable(rom, 0, 0) // MAP_PETALBURG_CITY
			if !ok || pc.Ok[14*pc.W+3] || !pc.Ok[12*pc.W+3] {
				t.Fatalf("Petalburg City: ok %v; the pond (3, 14) must be blocked, the street above it (3, 12) walkable", ok)
			}
			// Oldale's west house (4-7, 4-7): its roof's back row is walkable but drawn over the player,
			// and its door is walked into; both count as blocked, so one line runs round all of it.
			od, ok := ReadWalkable(rom, 0, 10) // MAP_OLDALE_TOWN
			if !ok {
				t.Fatal("Oldale does not read")
			}
			for y := 4; y <= 7; y++ {
				for x := 4; x <= 7; x++ {
					if od.Ok[y*od.W+x] {
						t.Fatalf("Oldale's house has a walkable tile at %d,%d", x, y)
					}
				}
			}
			if !slices.ContainsFunc(Edges(od), func(e Edge) bool { return e.X == 4 && e.Y == 4 && e.N == 4 && e.Side == 'u' }) {
				t.Fatalf("no straight line over Oldale's house roof: %v", Edges(od))
			}
			// Route 103's long ledge (4-13, 12; pret data/layouts/Route103): walkable, no line along it.
			r3, ok := ReadWalkable(rom, 0, 18) // MAP_ROUTE103
			if !ok {
				t.Fatal("Route 103 does not read")
			}
			for x := 4; x <= 13; x++ {
				if !r3.Ok[12*r3.W+x] {
					t.Fatalf("Route 103's ledge is blocked at %d,12", x)
				}
			}
			for _, e := range Edges(r3) {
				if (e.Side == 'u' || e.Side == 'd') && (e.Y == 12 || e.Y == 13) && e.X <= 13 && e.X+e.N > 4 {
					t.Fatalf("a line along Route 103's ledge: %+v", e)
				}
			}
			// Littleroot: the walkable ground on its west and south edges meets the border's trees (a
			// line), its north edge goes on into Route 101 (none).
			lr, ok := ReadWalkable(rom, 0, 9) // MAP_LITTLEROOT_TOWN
			if !ok || lr.W != 20 || lr.H != 20 {
				t.Fatalf("Littleroot: ok %v, %dx%d", ok, lr.W, lr.H)
			}
			var west, south, north bool
			for _, e := range Edges(lr) {
				west = west || e.X == 0 && e.Side == 'r'
				south = south || e.Y >= lr.H-1 && e.Side == 'u' // the trees' canopy fills the last row
				north = north || e.Y == 0 && e.Side == 'd'
			}
			if !west || !south || north {
				t.Fatalf("Littleroot's edges: west %v, south %v (want lines), north %v (want none)", west, south, north)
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
