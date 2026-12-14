package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// The patched ROMs run in emu/ribbon_test.go; here: the badge's drawing, a refused patch, and on each
// real ROM that the patch takes, refuses a second time, writes only free space beside its checked
// bytes, keeps every other icon, and composes with the other ROM patches. With $PPPP_TEST_SHOTS the
// badges are saved there 4x, Earth's (PPPPv1) and World's (PPPPv2) palettes side by side.
func TestPatchRibbons(t *testing.T) {
	for _, art := range []struct {
		rows []string
		n    int
	}{{ribbonBadgeSmall, 16}, {ribbonBadgeBig, 32}} {
		if len(art.rows) != art.n {
			t.Fatalf("%d rows, want %d", len(art.rows), art.n)
		}
		for i, row := range art.rows {
			if len(row) != art.n {
				t.Fatalf("row %d is %d wide", i, len(row))
			}
			for j := range row { // the games mirror the left half
				if _, ok := ribbonInk[row[j]]; !ok || row[j] != row[art.n-1-j] {
					t.Fatalf("row %d %q: unknown ink or not symmetric", i, row)
				}
			}
		}
	}
	if got := lz77Literal([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9}); !bytes.Equal(got, []byte{0x10, 9, 0, 0, 0, 1, 2, 3, 4, 5, 6, 7, 8, 0, 9}) {
		t.Fatalf("lz77Literal % X", got)
	}
	if b, ok := lz77(lz77Literal(ribbonText(ribbonLines[1]))); !ok || !bytes.Equal(b, ribbonText(ribbonLines[1])) {
		t.Fatal("lz77Literal does not round-trip")
	}
	if err := PatchRibbons(make([]byte, 0x100)); !errors.Is(err, ErrNoRibbonPatch) {
		t.Fatalf("unknown ROM: %v", err)
	}
	rom := make([]byte, 16<<20)
	copy(rom[0xAC:], "BPEE")
	orig := bytes.Clone(rom)
	if err := PatchRibbons(rom); err == nil || errors.Is(err, ErrNoRibbonPatch) {
		t.Fatalf("wrong code: %v", err)
	}
	if !bytes.Equal(rom, orig) {
		t.Fatal("a refused patch changed the ROM")
	}

	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	shots := os.Getenv("PPPP_TEST_SHOTS")
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		r, known := Identify(rom)
		p, ok := ribbonPatches[fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])]
		if !known || !ok {
			continue
		}
		t.Run(filepath.Base(path), func(t *testing.T) {
			le := binary.LittleEndian
			if bytes.Count(rom[freeRibbons-romBase:freeRibbonsEnd-romBase], []byte{0xFF}) != freeRibbonsEnd-freeRibbons {
				t.Fatal("the ribbons' free space is not 0xFF")
			}
			patched := bytes.Clone(rom)
			if err := PatchRibbons(patched); err != nil {
				t.Fatal(err)
			}
			if err := PatchRibbons(bytes.Clone(patched)); err == nil {
				t.Fatal("patching twice worked: the originals are not checked")
			}
			// Outside free space only the two instructions and the three pointers changed.
			allowed := map[uint32]bool{}
			for _, a := range []uint32{p.site, p.site + 2} {
				allowed[a], allowed[a+1] = true, true
			}
			for _, a := range []uint32{p.lit, p.smallSlot, p.bigSlot} {
				for i := range uint32(4) {
					allowed[a+i] = true
				}
			}
			for i := range rom {
				a := uint32(i + romBase)
				if rom[i] != patched[i] && !allowed[a] && (a < freeRibbons || a >= freeRibbonsEnd) {
					t.Fatalf("0x%08X changed", a)
				}
			}
			// The new sheets are the old ones but icon 11.
			for _, s := range []struct {
				slot, old uint32
				icon      int
			}{{p.smallSlot, p.small, 0x40}, {p.bigSlot, p.big, map[bool]int{true: 0x200, false: 0x100}[r.Game == Emerald]}} {
				was, _ := lz77(rom[s.old-romBase:])
				now, ok := lz77(patched[le.Uint32(patched[s.slot-romBase:])-romBase:])
				if !ok || len(now) != len(was) || len(was) != 12*s.icon {
					t.Fatalf("sheet at 0x%08X: %d bytes, was %d", s.slot, len(now), len(was))
				}
				if !bytes.Equal(now[:11*s.icon], was[:11*s.icon]) || bytes.Equal(now[11*s.icon:], was[11*s.icon:]) {
					t.Fatalf("sheet at 0x%08X: not icon 11 alone changed", s.slot)
				}
			}
			// All four ROM patches on one ROM, ribbons first and last.
			for _, order := range [][]string{{"ribbons", "sprite", "nicknames", "catch"}, {"sprite", "nicknames", "catch", "ribbons"}} {
				all := bytes.Clone(rom)
				for _, step := range order {
					var err error
					switch step {
					case "ribbons":
						err = PatchRibbons(all)
					case "sprite":
						if !PatchSprite(all, SpritesFor(r.Game)[0].ID) {
							err = errors.New("PatchSprite refused")
						}
					case "nicknames":
						err = PatchNicknames(all)
					case "catch":
						err = PatchCatchBlock(all)
					}
					if err != nil {
						t.Fatalf("%v: %s: %v", order, step, err)
					}
				}
			}
			if shots != "" && r.Game == Emerald {
				pals := [2]color.Palette{palette16(rom[0x08623FF8-romBase:]), palette16(rom[0x08624018-romBase:])} // sRibbonIcons1_Pal, 2_Pal
				for _, b := range []struct {
					name string
					art  []string
				}{{"small", ribbonBadgeSmall}, {"big", ribbonBadgeBig}} {
					n := len(b.art)
					img := image.NewNRGBA(image.Rect(0, 0, 4*(2*n+4), 4*n))
					for i, pal := range pals {
						for y := range 4 * n {
							for x := range 4 * n {
								c := pal[ribbonInk[b.art[y/4][x/4]]]
								if ribbonInk[b.art[y/4][x/4]] == 0 {
									c = color.NRGBA{230, 230, 230, 255}
								}
								img.Set(i*4*(n+4)+x, y, c)
							}
						}
					}
					var buf bytes.Buffer
					if err := png.Encode(&buf, img); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(shots, "ribbon-badge-"+b.name+".png"), buf.Bytes(), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		})
	}
}
