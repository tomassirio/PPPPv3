package gen3

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLZ77(t *testing.T) {
	// "AB" as literals, then a back reference of 4 bytes, 2 back: ABABAB.
	if got, ok := lz77([]byte{0x10, 6, 0, 0, 0x20, 'A', 'B', 0x10, 0x01}); !ok || string(got) != "ABABAB" {
		t.Errorf("got %q %v", got, ok)
	}
	for _, bad := range [][]byte{{0x11, 6, 0, 0}, {0x10, 6, 0, 0, 0x20, 'A'}, {0x10, 6, 0, 0, 0x80, 0x10, 0x05}} {
		if _, ok := lz77(bad); ok {
			t.Errorf("%x decompressed", bad)
		}
	}
}

func TestInternal(t *testing.T) {
	for dex := uint16(1); dex <= 386; dex++ {
		if NationalDex(internal(dex)) != dex {
			t.Fatalf("dex %d: internal %d", dex, internal(dex))
		}
	}
	if internal(252) != 277 || internal(358) != 411 || internal(0) != 0 || internal(387) != 0 {
		t.Error("internal")
	}
}

// TestPokedexROMs reads front sprites and wild slots from every ROM in $PPPP_TEST_ROMS (never
// committed): the .sym addresses must land on the real tables. Skips without ROMs.
func TestPokedexROMs(t *testing.T) {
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
			var pix [][]byte
			for _, dex := range []uint16{1, 25, 386} {
				img, ok := FrontSprite(rom, dex)
				if !ok || img.Bounds().Dx() != 64 || img.Bounds().Dy() != 64 {
					t.Fatalf("dex %d: %v", dex, ok)
				}
				drawn := len(img.Pix) - bytes.Count(img.Pix, []byte{0})
				if drawn < 200 || drawn > 3000 { // a Pokémon fills about 700–1500 of 4096
					t.Errorf("dex %d: %d pixels drawn: not a front sprite", dex, drawn)
				}
				colours := map[any]bool{}
				for _, c := range img.Palette[1:] {
					colours[c] = true
				}
				if len(colours) < 6 {
					t.Errorf("dex %d: %d distinct colours: not a palette", dex, len(colours))
				}
				pix = append(pix, img.Pix)
			}
			if bytes.Equal(pix[0], pix[1]) {
				t.Error("Bulbasaur and Pikachu are the same sprite")
			}
			if _, ok := FrontSprite(rom, 0); ok {
				t.Error("species 0 has a sprite")
			}

			slots, ok := Wild(rom)
			if !ok {
				t.Fatal("no wild slots")
			}
			has := func(dex uint16) bool { return slices.ContainsFunc(slots, func(s Slot) bool { return s.Dex == dex }) }
			if !slices.Contains(slots, Slot{Dex: 265, Place: "Route 101", Method: "Grass", Min: 2, Max: 3, Rate: 45}) {
				t.Error("no Wurmple on Route 101 (Grass, Lv 2–3, 45%)")
			}
			if !slices.Contains(slots, Slot{Dex: 349, Place: "Route 119", Method: "Feebas tiles", Min: 20, Max: 25, Rate: 50}) {
				t.Error("no Feebas")
			}
			if zangoose, seviper := has(335), has(336); zangoose != (r.Game == Ruby) || seviper == (r.Game == Ruby) {
				t.Errorf("%s: Zangoose %v, Seviper %v", r.Game, zangoose, seviper)
			}
			species := map[uint16]bool{}
			for _, s := range slots {
				species[s.Dex] = true
				if s.Rate < 1 || s.Rate > 100 || s.Min < 2 || s.Min > s.Max || s.Max > 100 ||
					s.Place == "" || strings.ContainsAny(s.Place, "?") || strings.Contains(s.Place, "  ") {
					t.Errorf("slot %+v", s)
				}
			}
			if len(species) < 100 {
				t.Errorf("%d species wild", len(species))
			}
		})
	}
	if _, ok := Wild(header("AXVE", 0)); ok {
		t.Error("a ROM cut short gave wild slots")
	}
	if _, ok := FrontSprite(header("AXVE", 0), 25); ok {
		t.Error("a ROM cut short gave a sprite")
	}
}
