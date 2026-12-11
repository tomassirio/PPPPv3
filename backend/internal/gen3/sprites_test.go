package gen3_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

func TestSpritesROMs(t *testing.T) {
	dir := os.Getenv("PPPP_TEST_ROMS")
	if dir == "" {
		t.Skip("set PPPP_TEST_ROMS to a directory of .gba files")
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*.gba"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatalf("no .gba files in %s", dir)
	}
	tested := 0
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		r, ok := gen3.Identify(raw)
		if !ok {
			continue
		}
		tested++
		choices := gen3.SpritesFor(r.Game)
		if len(choices) < 25 {
			t.Fatalf("%s (%s): only %d sprite choices", p, r.Game, len(choices))
		}
		for _, ch := range choices {
			img, ok := gen3.SpriteSheet(raw, ch.ID)
			if !ok {
				t.Fatalf("%s: SpriteSheet(%q) failed", p, ch.ID)
			}
			if img.Bounds().Dx() != 9*16 || img.Bounds().Dy() != 32 {
				t.Fatalf("%s: SpriteSheet(%q) bounds = %v", p, ch.ID, img.Bounds())
			}
			nonZero := 0
			for _, px := range img.Pix {
				if px != 0 {
					nonZero++
				}
			}
			if nonZero < 500 {
				t.Errorf("%s: SpriteSheet(%q) looks empty (%d non-transparent pixels)", p, ch.ID, nonZero)
			}
			// Verify real walking animation: frame 3 (walk down) must differ from frame 0 (stand down).
			walkDiff := false
			for y := range 32 {
				for x := range 16 {
					if img.ColorIndexAt(x, y) != img.ColorIndexAt(3*16+x, y) {
						walkDiff = true
						break
					}
				}
				if walkDiff {
					break
				}
			}
			if !walkDiff {
				t.Errorf("%s: SpriteSheet(%q) has no walk animation (frame 3 == frame 0)", p, ch.ID)
			}

			patched := bytes.Clone(raw)
			if !gen3.PatchSprite(patched, ch.ID) {
				t.Fatalf("%s: PatchSprite(%q) returned false", p, ch.ID)
			}
			// After patching, Brendan's overworld sheet must match the chosen sprite's sheet.
			after, ok := gen3.SpriteSheet(patched, "brendan")
			if !ok {
				t.Fatalf("%s: SpriteSheet(brendan) after PatchSprite(%q) failed", p, ch.ID)
			}
			if !bytes.Equal(after.Pix, img.Pix) {
				t.Errorf("%s: PatchSprite(%q) did not update Brendan overworld pixels", p, ch.ID)
			}
			// On Emerald, PatchSprite must redirect the Trainer Card via sTrainerPicFacilityClass
			// to the unused FR/LG slots (0x4E/0x4F) without modifying gFacilityClassToPicIndex[60/63]
			// or gTrainerFrontPicTable[71/72] (both used by Link PvP opponents).
			if r.Game == gen3.Emerald {
				const romBase = 0x08000000
				frontTable := 0x08305654 - romBase
				if !bytes.Equal(patched[frontTable+71*8:frontTable+73*8], raw[frontTable+71*8:frontTable+73*8]) {
					t.Errorf("%s: PatchSprite(%q) modified Emerald gTrainerFrontPicTable[71/72]", p, ch.ID)
				}
				facTable := 0x0831F578 - romBase
				if patched[facTable+60] != raw[facTable+60] || patched[facTable+63] != raw[facTable+63] {
					t.Errorf("%s: PatchSprite(%q) modified Emerald gFacilityClassToPicIndex[60/63] (breaks Link PvP opponent sprite)", p, ch.ID)
				}
				ws := gen3.PvPOpponentSpriteWrites(r, ch.ID)
				if len(ws) != 2 || ws[0].Addr != 0x0831F578+0x3C || ws[1].Addr != 0x0831F578+0x3F {
					t.Errorf("%s: PvPOpponentSpriteWrites(%q) = %+v", p, ch.ID, ws)
				}
			}
		}
	}
	if tested == 0 {
		t.Skip("no known Gen 3 ROMs in PPPP_TEST_ROMS")
	}
}
