package gen3

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestLiveliest(t *testing.T) {
	const w, h = 40, 30
	grid := make([]byte, 2*w*h)
	for i := range 9 { // a house at 20..22, 15..17
		binary.LittleEndian.PutUint16(grid[2*((15+i/3)*w+20+i%3):], uint16(i+1))
	}
	x, y := liveliest(grid, w, h)
	if x > 20 || x+sceneCols < 23 || y > 15 || y+sceneRows < 18 {
		t.Errorf("the screen at %d, %d misses the house", x, y)
	}
}

// TestScenesROMs draws every zone from every ROM in $PPPP_TEST_ROMS; PPPP_SCENE_SHOTS=<dir> writes
// them out to look at. Skips without ROMs.
func TestScenesROMs(t *testing.T) {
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
		t.Run(filepath.Base(path), func(t *testing.T) {
			imgs, ok := Scenes(rom)
			if !ok || len(imgs) != len(Zones)*len(SceneLooks) {
				t.Fatalf("%v, %d pictures", ok, len(imgs))
			}
			mean := func(i int) (sum [3]int) {
				for _, c := range imgs[i].Pix {
					r, g, b, _ := imgs[i].Palette[c].RGBA()
					sum[0], sum[1], sum[2] = sum[0]+int(r>>8), sum[1]+int(g>>8), sum[2]+int(b>>8)
				}
				return sum
			}
			for i, z := range Zones {
				used := map[uint8]bool{}
				for _, c := range imgs[3*i].Pix {
					used[c] = true
				}
				if len(used) < 8 {
					t.Errorf("%s: %d colours, not a place", z.ID, len(used))
				}
				own, magma, aqua := mean(3*i), mean(3*i+1), mean(3*i+2)
				if magma[0] <= own[0] || magma[2] >= own[2] || aqua[2] <= own[2] || aqua[0] >= own[0] {
					t.Errorf("%s: %v, Magma %v, Aqua %v: not tinted", z.ID, own, magma, aqua)
				}
				if out := os.Getenv("PPPP_SCENE_SHOTS"); out != "" && r.Game == Emerald {
					for j, look := range SceneLooks {
						var b bytes.Buffer
						_ = png.Encode(&b, imgs[3*i+j])
						if err := os.WriteFile(filepath.Join(out, z.ID+"_"+look+".png"), b.Bytes(), 0o600); err != nil {
							t.Fatal(err)
						}
					}
				}
			}
		})
	}
	if _, ok := Scenes(header("AXVE", 0)); ok {
		t.Error("a ROM cut short gave pictures")
	}
}
