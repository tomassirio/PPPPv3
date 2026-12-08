package gen3

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestNationalDex(t *testing.T) {
	for sp, want := range map[uint16]uint16{0: 0, 1: 1, 251: 251, 252: 0, 276: 0, 277: 252, 280: 255, 286: 261, 411: 358, 412: 0} {
		if got := NationalDex(sp); got != want {
			t.Errorf("NationalDex(%d) = %d, want %d", sp, got, want)
		}
	}
	got := map[uint16]bool{}
	for sp := uint16(277); sp <= 411; sp++ {
		got[NationalDex(sp)] = true
	}
	for n := uint16(252); n <= 386; n++ {
		if !got[n] {
			t.Fatalf("no internal species is #%d", n)
		}
	}
	if HoennDex[0] != 252 || HoennDex[25] != 277 || HoennDex[200] != 385 || HoennDex[201] != 386 {
		t.Fatalf("HoennDex = %v", HoennDex)
	}
	if len(KeyItems(Ruby)) != 26 || len(KeyItems(Emerald)) != 28 || !slices.Contains(KeyItems(Emerald), 375) {
		t.Fatalf("key items: R %v, E %v", KeyItems(Ruby), KeyItems(Emerald))
	}
}

// TestDexROMs checks the static tables and the base stats against every ROM in $PPPP_TEST_ROMS
// (never committed): the ROM's species-to-National table, each key item in the ROM's key pocket
// (struct Item, 44 bytes, pocket at 0x1A, POCKET_KEY_ITEMS = 5), and known base-stat totals.
func TestDexROMs(t *testing.T) {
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
			for sp := uint16(1); sp < speciesCount; sp++ {
				own := binary.LittleEndian.Uint16(rom[r.dexNums-romBase+2*uint32(sp-1):])
				if own > dexCount {
					own = 0 // the unused slots
				}
				if NationalDex(sp) != own {
					t.Errorf("species %d: ours #%d, the ROM's #%d", sp, NationalDex(sp), own)
				}
			}
			for _, id := range KeyItems(r.Game) {
				if pocket := rom[r.items-romBase+uint32(id)*itemSize+0x1A]; pocket != 5 {
					t.Errorf("item %d: pocket %d, not key items", id, pocket)
				}
			}
			bst, ok := BaseTotals(rom)
			if !ok {
				t.Fatal("no base totals")
			}
			for dex, want := range map[int]int{1: 318, 150: 680, 289: 670, 292: 236, 384: 680, 386: 600} {
				if bst[dex] != want {
					t.Errorf("#%d: total %d, want %d", dex, bst[dex], want)
				}
			}
			for dex := 1; dex <= 386; dex++ {
				if bst[dex] < 150 || bst[dex] > 720 {
					t.Errorf("#%d: total %d", dex, bst[dex])
				}
			}
		})
	}
	if _, ok := BaseTotals(header("BPEE", 0)); ok {
		t.Error("a ROM cut short gave base totals")
	}
}
