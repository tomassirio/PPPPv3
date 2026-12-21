package gen3

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func testROMs(t *testing.T) map[string][]byte {
	t.Helper()
	dir := os.Getenv("PPPP_TEST_ROMS")
	paths, _ := filepath.Glob(filepath.Join(dir, "*.gba"))
	out := map[string][]byte{}
	for _, p := range paths {
		rom, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := Identify(rom); ok {
			out[filepath.Base(p)] = rom
		}
	}
	if len(out) == 0 {
		t.Skip("PPPP_TEST_ROMS has no supported .gba files")
	}
	return out
}

// TestFreeSpaceROMs: every free region is unused (0xFF) in every cartridge, and PatchSprite stays in
// its own.
func TestFreeSpaceROMs(t *testing.T) {
	if ownEnd > freeNuzlocke {
		t.Fatalf("PatchSprite's copies end at %#x, past its region", ownEnd)
	}
	for name, rom := range testROMs(t) {
		if len(rom) < freeEnd-romBase {
			t.Fatalf("%s: %d bytes, free space is past the end", name, len(rom))
		}
		for a := freeLinkSprites; a < freeEnd; a++ {
			if rom[a-romBase] != 0xFF {
				t.Fatalf("%s: %#x is %#02x, not free", name, a, rom[a-romBase])
			}
		}
	}
}

// TestPatchSpriteOnlyPlayerROMs patches every sprite and checks (a) the player's references resolve
// to it and (b) nothing else changed: every byte outside the player's own fields and PatchSprite's
// free space (and its few code immediates) is the unpatched ROM's, so the rival's graphics infos,
// their pic tables and frames, palettes and trainer front pics are byte-identical (checked by name
// too).
func TestPatchSpriteOnlyPlayerROMs(t *testing.T) {
	for name, raw := range testROMs(t) {
		r, _ := Identify(raw)
		t.Run(name, func(t *testing.T) {
			u32 := func(rom []byte, off int) int { return int(binary.LittleEndian.Uint32(rom[off:])) - romBase }
			info := func(rom []byte, gfx int) int { o, _ := objGfxInfo(rom, r, gfx); return o }
			// No graphics id but the player's own points at the player's infos.
			numGfx := 218
			if r.Game == Emerald {
				numGfx = 239
			}
			for gfx := range numGfx {
				if p := info(raw, gfx); gfx != 0 && gfx != 89 && (p == info(raw, 0) || p == info(raw, 89)) {
					t.Fatalf("graphics id %d shares a player's graphics info", gfx)
				}
			}
			for _, id := range append([]string{""}, spriteIDs(r.Game)...) {
				rom := bytes.Clone(raw)
				if !PatchSprite(rom, id) {
					t.Fatalf("PatchSprite(%q) failed", id)
				}
				spec := spriteSpec{owEm: -1, owRS: -1, frontEm: -1, frontRS: -1, backEm: -1, backRS: -1}
				if id != "" {
					spec, _ = findSprite(id)
				}

				// (a) The player resolves to the sprite.
				for g, gfx := range []int{0, 89} {
					src := spec.ow(r.Game)
					if src < 0 {
						src = gfx
					}
					dst, si := info(rom, gfx), info(raw, src)
					if !bytes.Equal(rom[dst+2:dst+6], raw[si+2:si+6]) {
						t.Errorf("%q: gfx %d palette tags not the sprite's", id, gfx)
					}
					imgs, srcImgs := u32(rom, dst+0x1C), u32(raw, si+0x1C)
					if imgs != []int{ownBrendan, ownMay}[g]-romBase {
						t.Fatalf("%q: gfx %d pic table at %#x, not its own copy", id, gfx, imgs+romBase)
					}
					run := srcImgs + 9*8
					if src != 0 && src != 89 {
						run = srcImgs
					}
					if !bytes.Equal(rom[imgs:imgs+9*8], raw[srcImgs:srcImgs+9*8]) || !bytes.Equal(rom[imgs+9*8:imgs+18*8], raw[run:run+9*8]) {
						t.Errorf("%q: gfx %d frames are not the sprite's", id, gfx)
					}
				}
				front, back := spec.front(r.Game), spec.back(r.Game)
				pics, pals := int(r.trainerFrontPics-romBase), int(r.trainerFrontPals-romBase)
				for g := range 2 {
					switch {
					case front < 0:
					case r.Game == Emerald:
						if rom[int(r.facilityClassPics-romBase)+int(rom[int(r.trainerCardPics-romBase)+4+g])] != byte(front) {
							t.Errorf("%q: Emerald Trainer Card %d not the sprite's", id, g)
						}
					default:
						pool := int(r.trainerCardPool - romBase)
						if u32(rom, u32(rom, pool)+g*8) != u32(raw, pics+front*8) || u32(rom, u32(rom, pool+4)+g*8) != u32(raw, pals+front*8) {
							t.Errorf("%q: R/S Trainer Card %d not the sprite's", id, g)
						}
					}
					bp := int(r.trainerBackPics - romBase)
					if back >= 0 && u32(rom, bp+g*8) != u32(raw, bp+back*8) {
						t.Errorf("%q: back pic %d not the sprite's", id, g)
					}
				}

				// Birch's intro and the Hall of Fame load the sprite's pic (Emerald: via the card's slots).
				if front >= 0 {
					want := map[uint32][]byte{
						r.playerPics[0]: {byte(front), 0x20}, r.playerPics[1]: {byte(front), 0x20},
						r.playerPics[2]: {byte(front), 0x20, 0, 0},
					}
					if r.Game == Emerald {
						want = map[uint32][]byte{
							r.playerPics[0]: {0x4E, 0x20}, r.playerPics[1]: {0x4F, 0x20},
							r.playerPics[2]: {0x4E, 0x30}, r.playerPics[3]: {0x4F, 0x30},
						}
					}
					for a, b := range want {
						if o := int(a) - romBase; !bytes.Equal(rom[o:o+len(b)], b) {
							t.Errorf("%q: player pic code at %#x is % x, want % x", id, a, rom[o:o+len(b)], b)
						}
					}
				}

				// (b) Only the player's own bytes changed.
				var own [][2]int
				for _, gfx := range []int{0, 89} {
					i := info(raw, gfx)
					own = append(own, [2]int{i + 2, i + 6}, [2]int{i + 0x1C, i + 0x20})
				}
				own = append(own, [2]int{freeSprites - romBase, ownEnd - romBase}, [2]int{int(r.namingIcon[0]) - romBase, int(r.namingIcon[0]) - romBase + 4})
				if front >= 0 && r.Game == Emerald {
					c, p := int(r.trainerCardPics-romBase), int(r.facilityClassPics-romBase)
					own = append(own, [2]int{c + 4, c + 6}, [2]int{p + 0x4E, p + 0x50})
				}
				if front >= 0 && r.trainerCardPool != 0 {
					own = append(own, [2]int{int(r.trainerCardPool - romBase), int(r.trainerCardPool-romBase) + 8})
				}
				for i, a := range r.playerPics {
					n := 2 // a Thumb immediate; R/S's Hall of Fame site is two instructions
					if i == 2 && r.Game != Emerald {
						n = 4
					}
					if front >= 0 && a != 0 {
						own = append(own, [2]int{int(a) - romBase, int(a) - romBase + n})
					}
				}
				if back >= 0 { // the battle back pics are the player's (and a link partner's), never the rival's
					for _, tb := range [][2]uint32{{r.trainerBackPics, 8}, {r.trainerBackPals, 8}, {r.trainerBackCoords, 4}, {r.trainerBackTemplates, 24}, {r.trainerBackAnims, 4}} {
						if tb[0] != 0 {
							own = append(own, [2]int{int(tb[0] - romBase), int(tb[0]-romBase) + 2*int(tb[1])})
						}
					}
				}
			diff:
				for a := range raw {
					if raw[a] == rom[a] {
						continue
					}
					for _, o := range own {
						if a >= o[0] && a < o[1] {
							continue diff
						}
					}
					t.Fatalf("%q: byte %#x changed outside the player's own", id, a+romBase)
				}
				// The rival by name: graphics infos, pic tables, frames, palettes, front pics.
				for _, gfx := range []int{100, 105} {
					i := info(rom, gfx)
					if i != info(raw, gfx) || !bytes.Equal(rom[i:i+0x24], raw[i:i+0x24]) {
						t.Fatalf("%q: rival gfx %d info changed", id, gfx)
					}
					imgs := u32(rom, i+0x1C)
					for f := range 18 {
						fr := u32(rom, imgs+f*8)
						if !bytes.Equal(rom[imgs+f*8:imgs+f*8+8], raw[imgs+f*8:imgs+f*8+8]) || !bytes.Equal(rom[fr:fr+frameBytes], raw[fr:fr+frameBytes]) {
							t.Fatalf("%q: rival gfx %d frame %d changed", id, gfx, f)
						}
					}
					tag := binary.LittleEndian.Uint16(rom[i+2:])
					if p, ok := objPalette(rom, r, tag); !ok || !bytes.Equal(rom[p:p+32], raw[p:p+32]) {
						t.Fatalf("%q: rival gfx %d palette changed", id, gfx)
					}
				}
				rival := []int{0, 1} // R/S TRAINER_PIC_BRENDAN, _MAY
				if r.Game == Emerald {
					rival = []int{71, 72}
				}
				coords := int(r.trainerFrontCoords - romBase)
				for _, p := range rival {
					if !bytes.Equal(rom[pics+p*8:pics+p*8+8], raw[pics+p*8:pics+p*8+8]) || !bytes.Equal(rom[pals+p*8:pals+p*8+8], raw[pals+p*8:pals+p*8+8]) || !bytes.Equal(rom[coords+p*4:coords+p*4+4], raw[coords+p*4:coords+p*4+4]) {
						t.Fatalf("%q: rival trainer pic %d changed", id, p)
					}
				}
			}
		})
	}
}

// TestNamingIconROMs: the naming screen's player icon calls GetRivalAvatarGraphicsIdByStateIdAndGender,
// whose table's normal row is the rival's {100, 105}; PatchSprite points it at its twin,
// GetPlayerAvatarGraphicsIdByStateIdAndGender (same code, the player's table: {0, 89}), for every sprite.
func TestNamingIconROMs(t *testing.T) {
	for name, raw := range testROMs(t) {
		r, _ := Identify(raw)
		site, rival, player := r.namingIcon[0], r.namingIcon[1], r.namingIcon[2]
		at := func(rom []byte, a uint32, n int) []byte { return rom[a-romBase:][:n] }
		if !bytes.Equal(at(raw, site, 4), thumbBL(site, rival)) {
			t.Fatalf("%s: %#x is % x, not a BL to %#x", name, site, at(raw, site, 4), rival)
		}
		for fn, want := range map[uint32][2]byte{rival: {100, 105}, player: {0, 89}} {
			if !bytes.Equal(at(raw, fn, 0x14), at(raw, rival, 0x14)) {
				t.Fatalf("%s: %#x is not the rival function's twin", name, fn)
			}
			table := binary.LittleEndian.Uint32(at(raw, fn+0x14, 4))
			if got := at(raw, table, 2); got[0] != want[0] || got[1] != want[1] {
				t.Fatalf("%s: %#x's table starts % x, want % x", name, fn, got, want)
			}
		}
		for _, id := range append([]string{""}, spriteIDs(r.Game)...) {
			rom := bytes.Clone(raw)
			PatchSprite(rom, id)
			if !bytes.Equal(at(rom, site, 4), thumbBL(site, player)) {
				t.Fatalf("%s %q: naming icon is % x", name, id, at(rom, site, 4))
			}
		}
	}
}

func spriteIDs(g Game) []string {
	var ids []string
	for _, c := range SpritesFor(g) {
		ids = append(ids, c.ID)
	}
	return ids
}
