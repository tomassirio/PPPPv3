package emu

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// The naming screen while it runs (pret .sym): Emerald CB2_NamingScreen, R/S 1.1/1.2 sub_80B5AA0.
var namingScreen = map[gen3.Game][2]uint32{ // gMain.callback2's address, the naming screen's callback
	gen3.Emerald:  {0x030022C4, 0x080E4F58},
	gen3.Ruby:     {0x03001774, 0x080B5AC0},
	gen3.Sapphire: {0x03001774, 0x080B5AC0},
}

func patched(t *testing.T, raw []byte, id string) []byte {
	t.Helper()
	rom := bytes.Clone(raw)
	if !gen3.PatchSprite(rom, id) {
		t.Fatalf("PatchSprite(%q) failed", id)
	}
	return rom
}

func liveROMs(t *testing.T) map[string][]byte {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	out := map[string][]byte{}
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if r, ok := gen3.Identify(raw); ok && (r.Game == gen3.Emerald || raw[0xBC] > 0) {
			out[filepath.Base(path)] = raw
		}
	}
	if len(out) == 0 {
		t.Skip("PPPP_TEST_ROMS has no Emerald or R/S 1.1+ .gba files")
	}
	return out
}

// TestLiveSpriteSwitch: a ROM switched in place, Maxie → Archie → default, the way a sprite change
// reaches a running console (gen3.ROMWrites, Poke), is byte for byte a fresh patch for each.
func TestLiveSpriteSwitch(t *testing.T) {
	for name, raw := range liveROMs(t) {
		t.Run(name, func(t *testing.T) {
			k, err := New(patched(t, raw, "maxie"), filepath.Join(t.TempDir(), "game.sav"))
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()
			live := patched(t, raw, "maxie")
			for _, id := range []string{"archie", ""} {
				fresh := patched(t, raw, id)
				for _, w := range gen3.ROMWrites(live, fresh) {
					k.Poke(w.Addr, w.Data)
				}
				live = fresh
				k.RunFrame()
				if !bytes.Equal(k.Peek(0x08000000, uint32(len(raw))), fresh) {
					t.Fatalf("switched to %q in place: the live ROM is not a fresh patch", id)
				}
			}
		})
	}
}

// TestLiveSpriteIntro starts a new game three times, pressing A alike: a on the default sprite, c
// on Maxie, and b on the default until Birch has shown his trainer pics, then switched to Maxie in
// place. The naming screen (its player icon) and Birch's pics after it must then be b's = c's, not a's.
// $PPPP_PIC_SHOTS, if set, gets the screenshots.
func TestLiveSpriteIntro(t *testing.T) {
	for name, raw := range liveROMs(t) {
		t.Run(name, func(t *testing.T) {
			r, _ := gen3.Identify(raw)
			def, maxie := patched(t, raw, ""), patched(t, raw, "maxie")
			boot := func(rom []byte) *Core {
				k, err := New(bytes.Clone(rom), filepath.Join(t.TempDir(), "game.sav"))
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(k.Close)
				return k
			}
			a, b, c := boot(def), boot(def), boot(maxie)
			differ := func(x, y *Core) int {
				n := 0
				for i, p := range x.Pixels() {
					if p != y.Pixels()[i] {
						n++
					}
				}
				return n
			}
			shot := func(label string, k *Core) {
				if dir := os.Getenv("PPPP_PIC_SHOTS"); dir != "" {
					png, _ := Still(k.Pixels())
					_ = os.WriteFile(filepath.Join(dir, name+"-"+label+".png"), png, 0o644)
				}
			}
			ns := namingScreen[r.Game]
			naming := func(k *Core) bool { return binary.LittleEndian.Uint32(k.Peek(ns[0], 4))&^1 == ns[1] }
			switched, named, left := -1, -1, false
			for f := range 12000 {
				keys := uint16(0)
				if f%16 < 2 {
					keys = KeyA
				}
				for _, k := range []*Core{a, b, c} {
					k.SetKeys(keys)
					k.RunFrame()
				}
				if f%16 != 15 { // compare once A is up again: the picture is settled
					continue
				}
				switch {
				case switched < 0:
					if differ(a, c) > 0 { // Birch shows the pics: switch b, mid-intro
						if differ(a, b) != 0 {
							t.Fatalf("frame %d: b is not a before the switch", f)
						}
						shot("1-before-switch", b)
						for _, w := range gen3.ROMWrites(def, maxie) {
							b.Poke(w.Addr, w.Data)
						}
						switched = f
						t.Logf("frame %d: switched to Maxie in place", f)
					}
				case named < 0:
					if n := differ(b, c); n != 0 && naming(b) {
						shot("2-naming-b", b)
						shot("2-naming-c", c)
						t.Fatalf("frame %d: the naming screen differs from a fresh Maxie's in %d pixels", f, n)
					}
					if naming(b) && naming(c) && differ(a, b) > 0 { // the icon is up (after the fade)
						shot("2-naming-default", a)
						shot("2-naming-switched", b)
						named = f
						t.Logf("frame %d: the naming screen shows Maxie's icon", f)
					}
					if seen := naming(b); seen && f > switched+2000 {
						shot("2-naming-default", a)
						shot("2-naming-switched", b)
						t.Fatalf("frame %d: the naming screen still shows the default icon", f)
					}
				case !left:
					left = !naming(b) && !naming(c)
				default:
					if n := differ(b, c); n != 0 {
						t.Fatalf("frame %d: after the naming screen b differs from a fresh Maxie's in %d pixels", f, n)
					}
					if differ(a, b) > 200 { // Birch's pic again, the new one
						shot("3-after-default", a)
						shot("3-after-switched", b)
						t.Logf("frame %d: Birch shows Maxie's pic after the naming screen", f)
						return
					}
				}
			}
			t.Fatalf("not done: switched %d, naming %d, left %v", switched, named, left)
		})
	}
}
