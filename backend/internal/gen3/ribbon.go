package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
)

// The veterans' ribbons (docs/superpowers/specs/2026-12-14-veterans-design.md): the two event
// ribbons no v3 Pokémon can earn, Earth (RibbonV1) and World (RibbonV2), become the PPPPv1 and
// PPPPv2 Ribbons in the PokéNav's ribbon views (Gen 3's only ribbon page): a name and a line each
// when the ribbon is opened, and our own badge, small in the list and big when opened.
//
// Both ribbons sit in the gift ribbon row, whose text comes from the save's giftRibbons (none on our
// saves: nothing is printed). Two instructions of the printing function become `ldr rX, [pc, lit];
// bx rX` with lit, a literal of the same function, pointed at a hook in free space: Earth and World
// print their pair from our table, every other ribbon goes back where it went (the hook redoes what
// the two instructions and the literal did). Earth and World share one icon (RIBBONGFX_GIFT_3, R/S
// icon 11), Earth in palette 1, World in palette 2, and nothing else uses it: the icon blobs are
// copied to free space with that icon redrawn. The badge's numeral is drawn in two colour indices,
// 11 for "I" and 15 for "II": 11 is black in palette 2 and 15 in palette 1, the face's own black,
// so one drawing shows I on Earth and II on World. The games mirror the small icons (and R/S the
// big ones) from their left half, so the badge is left-right symmetric: roman numerals.
//
// Addresses from pret's .sym files (pokeemerald.sym, pokeruby_rev2.sym, pokesapphire_rev2.sym) and
// disassembly of the ROMs. The printing function is checked by its CRC-32 (it pins the code the
// hook jumps back into and the registers it uses), every pointer by the symbol it must hold, free
// space by being all 0xFF. Checked by emu/ribbon_test.go on Emerald, Ruby 1.2 and Sapphire 1.2.
type ribbonPatch struct {
	fn     uint32 // Emerald PrintRibbonNameAndDescription, R/S sub_80F1494
	fnLen  int
	fnCRC  uint32
	site   uint32 // Emerald `cmp r5, #24; bhi gift`, R/S the gift path's `ldr r0, =gSaveBlock1; ldrh r1, [r5]`
	lit    uint32 // the literal the new ldr reads: Emerald &gRibbonDescriptionPointers, R/S &gSaveBlock1
	litOld uint32
	// Where the hook goes back into fn (Thumb bit set). Emerald: the normal path after its table
	// load, the gift path, the gift path's print loop. R/S: after the two replaced instructions, the
	// shared print.
	back []uint32
	// The slots holding the icon blobs' pointers (Emerald: LoopedTask_OpenRibbonsSummaryMenu's
	// literal and sSpriteSheet_RibbonIconsBig.data; R/S: the two LZ77Uncomp calls' literals) and the
	// blobs (Emerald sRibbonIconsSmall_Gfx, sRibbonIconsBig_Gfx; R/S gUnknown_083E040C, _083E3D00).
	smallSlot, small, bigSlot, big uint32
}

var ribbonPatches = map[string]ribbonPatch{
	"BPEE0": {0x081D0EFC, 0xD0, 0xD6B02A98, 0x081D0F1E, 0x081D0F5C, 0x086239AC,
		[]uint32{0x081D0F29, 0x081D0F61, 0x081D0F79},
		0x081D0B64, 0x086240B8, 0x08624C78, 0x08624280},
	"AXVE2": {0x080F14B4, 0x114, 0xF8D55494, 0x080F1536, 0x080F1584, 0x02025734,
		[]uint32{0x080F153B, 0x080F154F},
		0x080F11AC, 0x083E0428, 0x080F377C, 0x083E3D1C},
	"AXPE2": {0x080F14B4, 0x114, 0x463080B4, 0x080F1536, 0x080F1584, 0x02025734,
		[]uint32{0x080F153B, 0x080F154F},
		0x080F11AC, 0x083E0484, 0x080F377C, 0x083E3D78},
}

// The hooks, assembled with llvm-mc (-triple=thumbv4t). Emerald, from PrintRibbonNameAndDescription
// with r5 = ribbon id (its literal's own words follow: desc, normal, gift, table, loop):
//
//	    cmp r5, #24           @ a normal ribbon: what the replaced code did
//	    bhi notnormal
//	    lsls r1, r5, #3
//	    ldr r0, L_desc        @ gRibbonDescriptionPointers
//	    adds r6, r1, r0
//	    ldr r0, L_normal
//	    bx r0
//	notnormal:
//	    cmp r5, #30           @ EARTH_RIBBON
//	    bhs ours
//	    ldr r0, L_gift        @ Marine .. National: the save's gift ribbons
//	    bx r0
//	ours:
//	    subs r5, #30          @ our table's row
//	    movs r4, #0
//	    ldr r0, L_table
//	    mov r8, r0            @ the gift path's print loop reads table r8, row r5, line r4
//	    ldr r0, L_loop
//	    bx r0
//
// R/S, from sub_80F1494's gift path with r0 = ribbon id, also in gUnknown_020388B4 (r5); words:
// save, back, table, print:
//
//	    cmp r0, #30
//	    bhs ours
//	    ldr r0, L_save        @ the replaced code: gSaveBlock1, then the id
//	    ldrh r1, [r5]
//	    ldr r2, L_back
//	    bx r2
//	ours:
//	    subs r0, #30
//	    strh r0, [r5]         @ the row the print reads
//	    ldr r4, L_table       @ ... from table r4
//	    ldr r0, L_print
//	    bx r0
var (
	ribbonHookE = []byte{
		0x18, 0x2d, 0x04, 0xd8, 0xe9, 0x00, 0x07, 0x48, 0x0e, 0x18, 0x07, 0x48, 0x00, 0x47, 0x1e, 0x2d,
		0x01, 0xd2, 0x06, 0x48, 0x00, 0x47, 0x1e, 0x3d, 0x00, 0x24, 0x05, 0x48, 0x80, 0x46, 0x05, 0x48,
		0x00, 0x47, 0xc0, 0x46,
	}
	ribbonHookRS = []byte{
		0x1e, 0x28, 0x03, 0xd2, 0x04, 0x48, 0x29, 0x88, 0x04, 0x4a, 0x10, 0x47, 0x1e, 0x38, 0x28, 0x80,
		0x03, 0x4c, 0x04, 0x48, 0x00, 0x47, 0xc0, 0x46,
	}
)

// The ribbons' two lines (PokéNav text, 128 pixels wide), Earth's then World's.
var ribbonLines = [4]string{
	"PPPPv1 RIBBON", "Shared from AAAA's RED.",
	"PPPPv2 RIBBON", "PPPPv2's JOHTO veteran.",
}

// ribbonBadgeSmall and ribbonBadgeBig are the badge, drawn for us: palette indices '.' 0 (clear),
// 'k' 1 outline, 'y' 5, 'o' 6, 'd' 7 the gold rim, 'r' 8 and 'R' 9 the ribbon (red on Earth's
// palette, blue on World's), '#' 12 the black face, '1' 11 the I, '2' 15 the II.
var (
	ribbonBadgeSmall = []string{
		".....kkkkkk.....",
		"...kkyyyyyykk...",
		"..kyyd####dyyk..",
		"..kyd######dyk..",
		".kyd#221122#dyk.",
		".kyd#221122#dyk.",
		".kod#221122#dok.",
		".kod#221122#dok.",
		"..kod######dok..",
		"..kkood##dookk..",
		"..kRkkooookkRk..",
		".kRrk.kkkk.krRk.",
		".kRrk......krRk.",
		"kRrk........krRk",
		"kRrk........krRk",
		"kkk..........kkk",
	}
	ribbonBadgeBig = []string{
		".............kkkkkk.............",
		"...........kkyyyyyykk...........",
		".........kkyyyyyyyyyykk.........",
		"........kyyyyyddddyyyyyk........",
		".......kyyyddd####dddyyyk.......",
		"......kyyydd########ddyyyk......",
		"......kyyd############dyyk......",
		".....kyydd222#1111#222ddyyk.....",
		".....kyyd#222#1111#222#dyyk.....",
		"....kyyyd#222#1111#222#dyyyk....",
		"....kyyd##222#1111#222##dyyk....",
		"....kyyd##222#1111#222##dyyk....",
		"....kood##222#1111#222##dook....",
		"....kood##222#1111#222##dook....",
		"....koood#222#1111#222#doook....",
		".....kood#222#1111#222#dook.....",
		".....koodd222#1111#222ddook.....",
		"......kood############dook......",
		"......kooodd########ddoook......",
		".......koooddd####dddoook.......",
		".......kkoooooddddoooookk.......",
		"......kRRkkooooooooookkRRk......",
		"......kRRrrkkooooookkrrRRk......",
		".....kRRrrrk.kkkkkk.krrrRRk.....",
		".....kRRrrrk........krrrRRk.....",
		"....kRRrrrk..........krrrRRk....",
		"....kRRrrrk..........krrrRRk....",
		"...kRRrrrk............krrrRRk...",
		"...kRRrrrk............krrrRRk...",
		"..kRRrrrk..............krrrRRk..",
		"..kRk.krk..............krk.kRk..",
		"..kk...kk..............kk...kk..",
	}
	ribbonInk = map[byte]byte{'.': 0, 'k': 1, 'y': 5, 'o': 6, 'd': 7, 'r': 8, 'R': 9, '1': 11, '#': 12, '2': 15}
)

// ribbonIcon is where Earth and World's icon sits in the icon sheets, and the sheets' sizes.
const (
	ribbonIcon     = 11
	ribbonSmallLen = 12 * 0x40  // 12 icons, 8x16: the left half
	ribbonBigLenE  = 12 * 0x200 // Emerald: 12 icons, 32x32
	ribbonBigLenRS = 12 * 0x100 // R/S: 12 icons, 16x32: the left half
)

// ErrNoRibbonPatch: the ribbon patch has no addresses for this ROM (or it is not a known one).
var ErrNoRibbonPatch = errors.New("no ribbon patch for this ROM revision")

// PatchRibbons applies the veterans' ribbons to rom in place. Every byte it replaces is checked
// first; on any mismatch it returns an error and rom is left as it was. It shares nothing with
// PatchSprite, PatchNicknames and PatchCatchBlock: any order.
func PatchRibbons(rom []byte) error {
	r, ok := Identify(rom)
	if !ok {
		return ErrNoRibbonPatch
	}
	p, ok := ribbonPatches[fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])]
	if !ok {
		return ErrNoRibbonPatch
	}
	le := binary.LittleEndian
	out := bytes.Clone(rom)
	at := func(addr uint32, n int) ([]byte, error) {
		o := int(addr) - romBase
		if o < 0 || o+n > len(out) {
			return nil, fmt.Errorf("ribbon patch: 0x%08X is outside the ROM", addr)
		}
		return out[o : o+n], nil
	}
	swap := func(slot, old, new uint32) error {
		b, err := at(slot, 4)
		if err != nil {
			return err
		}
		if got := le.Uint32(b); got != old {
			return fmt.Errorf("ribbon patch: 0x%08X holds 0x%08X, want 0x%08X", slot, got, old)
		}
		le.PutUint32(b, new)
		return nil
	}
	fn, err := at(p.fn, p.fnLen)
	if err != nil {
		return err
	}
	if crc32.ChecksumIEEE(fn) != p.fnCRC {
		return fmt.Errorf("ribbon patch: the ribbon text function at 0x%08X is not the expected code", p.fn)
	}
	icons := func(slot, blob uint32, n int, draw func(sheet []byte)) ([]byte, error) {
		b, err := at(slot, 4)
		if err != nil {
			return nil, err
		}
		if got := le.Uint32(b); got != blob {
			return nil, fmt.Errorf("ribbon patch: 0x%08X holds 0x%08X, want 0x%08X", slot, got, blob)
		}
		src, err := at(blob, 4)
		if err != nil {
			return nil, err
		}
		sheet, ok := lz77(out[int(blob)-romBase:])
		if !ok || len(sheet) != n || src[0] != 0x10 {
			return nil, fmt.Errorf("ribbon patch: the icons at 0x%08X are not %d bytes of LZ77", blob, n)
		}
		draw(sheet)
		return lz77Literal(sheet), nil
	}
	small, err := icons(p.smallSlot, p.small, ribbonSmallLen, func(s []byte) {
		copy(s[ribbonIcon*0x40:], tiles4bpp(ribbonBadgeSmall, 8))
	})
	if err != nil {
		return err
	}
	bigLen, bigW := ribbonBigLenRS, 16
	if r.Game == Emerald {
		bigLen, bigW = ribbonBigLenE, 32
	}
	big, err := icons(p.bigSlot, p.big, bigLen, func(s []byte) {
		copy(s[ribbonIcon*bigLen/12:], tiles4bpp(ribbonBadgeBig, bigW))
	})
	if err != nil {
		return err
	}

	// Free space: the hook and its words, our table, its strings, the two icon blobs.
	hook, site := ribbonHookRS, []byte{0x13, 0x49, 0x08, 0x47} // ldr r1, [pc, #76]; bx r1
	if r.Game == Emerald {
		hook, site = ribbonHookE, []byte{0x0F, 0x48, 0x00, 0x47} // ldr r0, [pc, #60]; bx r0
	}
	table := uint32(freeRibbons + len(hook) + 4*(len(p.back)+2)) // after the hook's words
	text := table + 4*uint32(len(ribbonLines))
	var strs []byte
	var ptrs []uint32
	for _, s := range ribbonLines {
		ptrs = append(ptrs, text+uint32(len(strs)))
		strs = append(strs, ribbonText(s)...)
	}
	words := []uint32{p.litOld, p.back[0], table, p.back[1]} // R/S: save, back, table, print
	if r.Game == Emerald {
		words = []uint32{p.litOld, p.back[0], p.back[1], table, p.back[2]} // desc, normal, gift, table, loop
	}
	blob := append([]byte{}, hook...)
	for _, w := range append(words, ptrs...) {
		blob = le.AppendUint32(blob, w)
	}
	blob = append(blob, strs...)
	pad := func() {
		for len(blob)%4 != 0 {
			blob = append(blob, 0xFF) // stays free
		}
	}
	pad()
	smallAt := uint32(freeRibbons + len(blob))
	blob = append(blob, small...)
	pad()
	bigAt := uint32(freeRibbons + len(blob))
	blob = append(blob, big...)
	if freeRibbons+len(blob) > freeRibbonsEnd {
		return fmt.Errorf("ribbon patch: %d bytes do not fit at 0x%08X", len(blob), freeRibbons)
	}
	free, err := at(freeRibbons, len(blob))
	if err != nil {
		return err
	}
	if bytes.Count(free, []byte{0xFF}) != len(free) {
		return fmt.Errorf("ribbon patch: 0x%08X is not free", freeRibbons)
	}
	copy(free, blob)

	copy(fn[p.site-p.fn:], site)
	for _, s := range []struct{ slot, old, new uint32 }{
		{p.lit, p.litOld, freeRibbons | 1},
		{p.smallSlot, p.small, smallAt},
		{p.bigSlot, p.big, bigAt},
	} {
		if err := swap(s.slot, s.old, s.new); err != nil {
			return err
		}
	}
	copy(rom, out)
	return nil
}

// tiles4bpp cuts the left w pixels of art into 4bpp tiles, left to right then top to bottom.
func tiles4bpp(art []string, w int) []byte {
	var out []byte
	for ty := 0; ty < len(art); ty += 8 {
		for tx := 0; tx < w; tx += 8 {
			for y := ty; y < ty+8; y++ {
				for x := tx; x < tx+8; x += 2 {
					out = append(out, ribbonInk[art[y][x]]|ribbonInk[art[y][x+1]]<<4)
				}
			}
		}
	}
	return out
}

// lz77Literal is b as an LZ77 stream (the BIOS's type 0x10) of literals only: valid, never smaller.
func lz77Literal(b []byte) []byte {
	out := []byte{0x10, byte(len(b)), byte(len(b) >> 8), byte(len(b) >> 16)}
	for i := 0; i < len(b); i += 8 {
		out = append(append(out, 0), b[i:min(i+8, len(b))]...)
	}
	return out
}

// ribbonText is s in the game's charset, EOS-terminated: letters, digits, space and ' , . only.
func ribbonText(s string) []byte {
	out := encodeGen3Text(s, len(s))
	for i, c := range []byte(s) {
		switch c {
		case '\'':
			out[i] = 0xB4
		case ',':
			out[i] = 0xB8
		case '.':
			out[i] = 0xAD
		}
	}
	return append(out, 0xFF)
}

// RibbonBadge is the PPPPv1 (v1) or PPPPv2 (v2) Ribbon's big badge as the site shows it, 32x32, in
// our own colours (the game paints it with its palettes): v1 a red ribbon and I, v2 a blue one and II.
func RibbonBadge(v2 bool) *image.Paletted {
	ribbon, shade := color.RGBA{0xE0, 0x48, 0x48, 0xFF}, color.RGBA{0xA8, 0x28, 0x28, 0xFF}
	face, light := color.RGBA{0x28, 0x28, 0x30, 0xFF}, color.RGBA{0xF8, 0xF8, 0xF0, 0xFF}
	one, two := light, face // the numeral's strokes: I on v1, II on v2 (see ribbonBadgeSmall)
	if v2 {
		ribbon, shade = color.RGBA{0x48, 0x90, 0xF8, 0xFF}, color.RGBA{0x28, 0x58, 0xB8, 0xFF}
		one, two = face, light
	}
	pal := color.Palette{color.Transparent, color.RGBA{0x18, 0x18, 0x18, 0xFF}, color.RGBA{0xF8, 0xD8, 0x70, 0xFF},
		color.RGBA{0xD8, 0xA0, 0x38, 0xFF}, color.RGBA{0xA8, 0x70, 0x20, 0xFF}, ribbon, shade, one, face, two}
	at := map[byte]uint8{'.': 0, 'k': 1, 'y': 2, 'o': 3, 'd': 4, 'r': 5, 'R': 6, '1': 7, '#': 8, '2': 9}
	img := image.NewPaletted(image.Rect(0, 0, 32, 32), pal)
	for y, row := range ribbonBadgeBig {
		for x := range len(row) {
			img.SetColorIndex(x, y, at[row[x]])
		}
	}
	return img
}
