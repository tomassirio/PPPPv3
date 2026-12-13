package emu

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// TestPlayerPicIntro starts a new game twice, on the unpatched ROM and on one patched with Maxie,
// pressing A on both alike: they run frame for frame the same until Birch shows the player's
// trainer pic, which then must differ where the pic is (and only there). $PPPP_PIC_SHOTS, if set,
// gets both screenshots.
func TestPlayerPicIntro(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	ran := 0
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := gen3.Identify(raw); !ok {
			continue
		}
		ran++
		t.Run(filepath.Base(path), func(t *testing.T) {
			patched := bytes.Clone(raw)
			if !gen3.PatchSprite(patched, "maxie") {
				t.Fatal("PatchSprite failed")
			}
			boot := func(rom []byte) *Core {
				k, err := New(rom, filepath.Join(t.TempDir(), "game.sav"))
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(k.Close)
				return k
			}
			a, b := boot(raw), boot(patched)
			for f := range 8000 {
				keys := uint16(0)
				if f%16 < 2 {
					keys = KeyA
				}
				a.SetKeys(keys)
				b.SetKeys(keys)
				a.RunFrame()
				b.RunFrame()
				if f%16 != 15 { // compare once A is up again: the picture is settled
					continue
				}
				var in, out int // differing pixels above the text box (the pic slides in there) and in it
				for i, p := range a.Pixels() {
					if p == b.Pixels()[i] {
						continue
					}
					if i/240 < 100 {
						in++
					} else {
						out++
					}
				}
				if in+out == 0 {
					continue
				}
				if dir := os.Getenv("PPPP_PIC_SHOTS"); dir != "" {
					for name, k := range map[string]*Core{"default": a, "maxie": b} {
						png, _ := Still(k.Pixels())
						_ = os.WriteFile(filepath.Join(dir, filepath.Base(path)+"-"+name+".png"), png, 0o644)
					}
				}
				if in < 200 || out > 0 {
					t.Fatalf("frame %d: %d pixels differ on the trainer pic, %d elsewhere", f, in, out)
				}
				t.Logf("frame %d: the player's trainer pic differs (%d pixels)", f, in)
				return
			}
			t.Fatal("the patched game never drew anything different")
		})
	}
	if ran == 0 {
		t.Skip("PPPP_TEST_ROMS has no supported .gba files")
	}
}
