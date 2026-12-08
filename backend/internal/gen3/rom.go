package gen3

import "fmt"

// ROM is what gen3 knows of one cartridge revision. Identify finds it by the GBA header (game code
// at 0xAC, version at 0xBC), so a patched ROM (carts.Patches) is known as its revision.
//
// Addresses from pret's .sym files only (symbols branch: pokeruby.sym, pokeruby_rev1.sym, which is
// also rev2's, pokesapphire.sym, pokesapphire_rev1.sym, likewise, and pokeemerald.sym). Checked on
// real ROMs by the ROM tests: gen3/rom_test.go (sprites), emu/where_test.go (CB2_Overworld).
type ROM struct {
	Game      Game
	overworld uint32 // CB2_Overworld: gMain.callback2 holds it, Thumb bit set, while the overworld runs
	// The player's walking frames (gObjectEventPic_BrendanNormal, gObjectEventPic_MayNormal) and their
	// palettes (R/S gObjectEventPalette8 and 17, Emerald gObjectEventPal_Brendan and _May).
	brendanPic, brendanPal, mayPic, mayPal uint32
}

var roms = map[string]ROM{
	"AXVE0": {Ruby, 0x080543A4, 0x0830FD48, 0x08310F48, 0x0831A5A8, 0x0831B7A8},
	"AXVE1": {Ruby, 0x080543C4, 0x0830FD60, 0x08310F60, 0x0831A5C0, 0x0831B7C0},
	// ponytail: the rev2 rows (AXVE2, AXPE2) reuse pret's rev1 symbols. The sprite cut passes on
	// Ruby and Sapphire 1.2 (TestPlayerSheetROMs); the overworld callback is unverified until the emu
	// Where test runs on a 1.2 save.
	"AXVE2": {Ruby, 0x080543C4, 0x0830FD60, 0x08310F60, 0x0831A5C0, 0x0831B7C0},
	"AXPE0": {Sapphire, 0x080543A8, 0x0830FCD8, 0x08310ED8, 0x0831A538, 0x0831B738},
	"AXPE1": {Sapphire, 0x080543C8, 0x0830FCF0, 0x08310EF0, 0x0831A550, 0x0831B750},
	"AXPE2": {Sapphire, 0x080543C8, 0x0830FCF0, 0x08310EF0, 0x0831A550, 0x0831B750},
	"BPEE0": {Emerald, 0x08085E5C, 0x084975F8, 0x084987F8, 0x084A3078, 0x084A4278},
}

// Identify tells which revision rom is; ok is false for anything but the US Ruby, Sapphire and
// Emerald revisions carts.Known lists.
func Identify(rom []byte) (ROM, bool) {
	if len(rom) < 0xC0 {
		return ROM{}, false
	}
	r, ok := roms[fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])]
	return r, ok
}
