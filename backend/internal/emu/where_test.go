package emu

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// TestWhere reads the player from a real game: standing free in the overworld on the map gen3.Read
// sees, a step moves pos one tile the way it went, the start menu holds the player. It checks
// CB2_Overworld, sLockFieldControls, gPlayerAvatar and SaveBlock1.pos on real ROMs. On every frame
// the camera (gen3.ReadCamera, read before the frame runs, as Run sends it) is where the picture
// scrolled to, pixel for pixel, mid-step too: pos alone leads the picture by up to 15 px. Needs
// "<rom>.sav" (a game saved in the overworld) next to a ROM in $PPPP_TEST_ROMS; others are skipped.
func TestWhere(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	ran := 0
	var missing []string
	for _, path := range paths {
		sav, err := os.ReadFile(strings.TrimSuffix(path, ".gba") + ".sav")
		if err != nil {
			missing = append(missing, strings.TrimSuffix(path, ".gba")+".sav")
			continue
		}
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		r, ok := gen3.Identify(rom)
		if !ok {
			continue
		}
		if em, ok := saveIsEmerald(sav); !ok || em != (r.Game == gen3.Emerald) {
			t.Logf("%s.sav is not a %s save", strings.TrimSuffix(filepath.Base(path), ".gba"), r.Game)
			continue
		}
		ran++
		t.Run(filepath.Base(path), func(t *testing.T) {
			save := filepath.Join(t.TempDir(), "game.sav") // a copy: the original is never written
			if err := os.WriteFile(save, sav, 0o644); err != nil {
				t.Fatal(err)
			}
			k, err := New(rom, save)
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()
			read := func(addr, n uint32) []byte { return k.Peek(addr, n) }
			where := func() gen3.Where {
				w, ok := gen3.ReadWhere(r, read)
				if !ok {
					t.Fatal("no player in memory")
				}
				return w
			}
			// The picture's own scroll, measured from its pixels, against the camera sent with it.
			var (
				measure  bool // after the fade-in: a fade's colours can pass for a scroll
				prev     []uint32
				base     gen3.Camera // the camera the measure started from: its map
				picX     int         // the picture's left edge in map pixels, measured
				picY     int
				checked  int
				posAhead int // frames where pos*16, the old overlay anchor, was off the picture
			)
			frame := func() {
				c, ok := gen3.ReadCamera(r, read)
				k.RunFrame()
				cur := slices.Clone(k.Pixels())
				camX, camY := int(c.X)*16+int(c.DX), int(c.Y)*16+int(c.DY)
				switch {
				case !measure:
				case !ok || prev == nil || c.Group != base.Group || c.Num != base.Num:
					base, picX, picY = c, camX, camY // start measuring again: a new map, or no overworld
				default:
					sx, sy := shiftOf(prev, cur)
					picX, picY = picX+sx, picY+sy
					if camX != picX || camY != picY {
						t.Fatalf("frame %d: the camera says (%d, %d) px, the picture scrolled to (%d, %d) (%+v)", checked, camX, camY, picX, picY, c)
					}
					checked++
					if int(c.X)*16 != picX || int(c.Y)*16 != picY {
						posAhead++
					}
				}
				prev = cur
			}
			hold := func(keys uint16, n int) {
				k.SetKeys(keys)
				for range n {
					frame()
				}
				k.SetKeys(0)
			}
			// A through the intro, the title screen and CONTINUE, until the overworld runs.
			for f := 0; ; f++ {
				if w, ok := gen3.ReadWhere(r, read); ok && w.OW {
					break
				}
				if f == 5000 {
					t.Fatal("no overworld after 5000 frames")
				}
				if f%30 < 3 {
					k.SetKeys(KeyA)
				} else {
					k.SetKeys(0)
				}
				k.RunFrame()
			}
			hold(0, 300) // the map fades in
			measure = true

			w := where()
			s, ok := gen3.Read(r.Game, read)
			if !ok {
				t.Fatal("gen3.Read: not a game (the PC boxes' address?)")
			}
			// The Score's reads on a real game: every held Pokémon has a National number, the party's
			// species are held, the key items are key items.
			for _, m := range s.Party {
				if m.Dex == 0 || !m.Egg && s.Held[(m.Dex-1)/8]>>((m.Dex-1)%8)&1 != 1 {
					t.Fatalf("party %+v not held: %v", m, s.Held)
				}
			}
			for i, st := range s.Berries { // a wrong berryTrees offset reads stages past BERRY_STAGE_BERRIES
				if st > 5 && st != 0x7F {
					t.Fatalf("berry tree %d: stage %d", i, st)
				}
			}
			for _, id := range s.KeyItems {
				if !slices.Contains(gen3.KeyItems(r.Game), id) {
					t.Errorf("key item %d is not on the game's list", id)
				}
			}
			t.Logf("party %d, dex %d seen %d caught, key items %v, HMs %08b, berries planted %d, base %v, tower %v, shinies %d, contest %d, clear %v",
				len(s.Party), s.DexSeen, s.DexOwned, s.KeyItems, s.HMs, len(s.Berries)-bytes.Count(s.Berries, []byte{0}), s.SecretBase, s.Tower, len(s.Shinies), s.Contest, s.GameClear)
			// gPlayerAvatar's gender against SaveBlock2's: a wrong avatar address fails here.
			if !w.OW || !w.Free || w.Group != s.MapGroup || w.Num != s.MapNum || w.Gender != s.Gender {
				t.Fatalf("standing: %+v; gen3.Read says map %d.%d, gender %d", w, s.MapGroup, s.MapNum, s.Gender)
			}
			// The blackout's tile (Snapshot.X, Y) is the same SaveBlock1.pos the position read takes.
			if s.X != w.X || s.Y != w.Y {
				t.Fatalf("gen3.Read's tile (%d, %d), ReadWhere's (%d, %d)", s.X, s.Y, w.X, w.Y)
			}
			t.Logf("standing at (%d, %d) on %s, %s, gender %d", w.X, w.Y, gen3.MapKey(r.Game, w.Group, w.Num), w.Gait, w.Gender)

			moved := false
			for _, d := range []struct {
				key    uint16
				dx, dy int16
			}{{KeyDown, 0, 1}, {KeyUp, 0, -1}, {KeyLeft, -1, 0}, {KeyRight, 1, 0}, {KeyB | KeyLeft, -1, 0}, {KeyB | KeyRight, 1, 0}} {
				before := where()
				hold(d.key, 24) // turn, then a step (16 frames walking)
				hold(0, 30)
				after := where()
				if after.Group != before.Group || after.Num != before.Num {
					break // stepped onto a warp: enough
				}
				dx, dy := after.X-before.X, after.Y-before.Y
				if dx == 0 && dy == 0 {
					continue // a wall, or it only turned
				}
				if (dx == 0) != (d.dx == 0) || (dy == 0) != (d.dy == 0) || dx*d.dx < 0 || dy*d.dy < 0 {
					t.Fatalf("held (%d, %d): pos moved (%d, %d)", d.dx, d.dy, dx, dy)
				}
				if want := map[[2]int16]uint8{{0, 1}: 1, {0, -1}: 2, {-1, 0}: 3, {1, 0}: 4}[[2]int16{d.dx, d.dy}]; after.Facing != want {
					t.Fatalf("held (%d, %d): faces %d, want %d", d.dx, d.dy, after.Facing, want)
				}
				moved = true
			}
			lead := slices.IndexFunc(s.Party, func(m gen3.Mon) bool { return !m.Egg && m.HP > 0 })
			if dex, f, _, ok := gen3.ReadBuddy(r.Game, read); !ok || lead < 0 || dex != s.Party[lead].Dex {
				t.Fatalf("buddy %d, friendship %d, %v; the party is %+v", dex, f, ok, s.Party)
			} else {
				t.Logf("buddy %d, friendship %d", dex, f)
			}
			if !moved {
				t.Fatal("no direction moved the player: saved somewhere walled in?")
			}
			if posAhead == 0 {
				t.Fatalf("pos never left the picture's tile in %d frames: the walk did not scroll?", checked)
			}
			t.Logf("camera on the picture for %d frames; pos alone was off it in %d", checked, posAhead)

			hold(KeyStart, 4)
			hold(0, 60)
			if w := where(); !w.OW || w.Free {
				t.Fatalf("start menu open: %+v", w)
			}
			hold(KeyB, 4)
			hold(0, 30)
		})
	}
	if ran == 0 {
		t.Skipf("no saved game next to a ROM; missing: %s", strings.Join(missing, ", "))
	}
}

// shiftOf is how far the picture scrolled from a to b, in pixels (positive: the camera went right,
// down): the (sx, sy) in -8..8 with b[y][x] == a[y+sy][x+sx] on most pixels, away from the middle
// where the player walks. A tie is no scroll.
func shiftOf(a, b []uint32) (int, int) {
	bad := func(sx, sy int) int {
		n := 0
		for y := 8; y < Height-8; y++ {
			if y > 40 && y < 120 {
				continue
			}
			for x := 8; x < Width-8; x++ {
				if b[y*Width+x] != a[(y+sy)*Width+x+sx] {
					n++
				}
			}
		}
		return n
	}
	best, bx, by := bad(0, 0), 0, 0
	for sy := -8; sy <= 8; sy++ {
		for sx := -8; sx <= 8; sx++ {
			if n := bad(sx, sy); n < best {
				best, bx, by = n, sx, sy
			}
		}
	}
	return bx, by
}
