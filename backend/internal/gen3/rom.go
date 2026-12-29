package gen3

import "fmt"

// ROM is what gen3 knows of one cartridge revision. Identify finds it by the GBA header (game code
// at 0xAC, version at 0xBC), so a patched ROM (carts.Patches) is known as its revision.
//
// Addresses from pret's .sym files only (symbols branch: pokeruby.sym, pokeruby_rev1.sym, which is
// also rev2's, pokesapphire.sym, pokesapphire_rev1.sym, likewise, and pokeemerald.sym). Checked on
// real ROMs by the ROM tests: gen3/rom_test.go (sprites), gen3/words_test.go (note words),
// emu/where_test.go (CB2_Overworld), gen3/dex_test.go (base stats), gen3/pokedex_test.go (front
// sprites, wild slots), gen3/region_test.go (the region map), gen3/sprites_rival_test.go (the R/S
// Trainer Card pool and the naming screen's icon, Ruby and Sapphire 1.2 only), emu/playerpic_test.go
// (Birch's intro pic), emu/livesprite_test.go (a sprite change in a running intro).
type ROM struct {
	Game      Game
	overworld uint32 // CB2_Overworld: gMain.callback2 holds it, Thumb bit set, while the overworld runs
	// The player's walking frames (gObjectEventPic_BrendanNormal, gObjectEventPic_MayNormal) and their
	// palettes (R/S gObjectEventPalette8 and 17, Emerald gObjectEventPal_Brendan and _May).
	brendanPic, brendanPal, mayPic, mayPal uint32
	// Note words (words.go): gSpeciesNames, gMoveNames, gItems and the species-to-National-Dex table
	// (Emerald sSpeciesToNationalPokedexNum, R/S gSpeciesToNationalPokedexNum).
	speciesNames, moveNames, items, dexNums uint32
	// Base stats, 28 bytes per internal species (R/S gBaseStats, Emerald gSpeciesInfo): dex.go.
	baseStats uint32
	// The Pokédex (pokedex.go): gMonFrontPicTable, gMonPaletteTable, gWildMonHeaders, gMapGroups
	// and gRegionMapEntries (the map sections' names).
	frontPics, palettes, wild, mapGroups, mapSections uint32
	// The region map's background (region.go): R/S sRegionMapBkgnd_Pal, _ImageLZ, _TilemapLZ;
	// Emerald sRegionMapBg_Pal, _GfxLZ, _TilemapLZ.
	regionPal, regionGfx, regionMap uint32
	// New Pokémon (boxmon.go): gExperienceTables, gLevelUpLearnsets and gBattleMoves.
	expTables, learnsets, battleMoves uint32
	// Custom character sprites (sprites.go): overworld gfx & palettes, Trainer Card front pics,
	// and battle back pics (trainerBackTemplates & trainerBackAnims are Emerald-only; 0 on R/S).
	objGfxPtrs, objPals                                    uint32
	trainerFrontPics, trainerFrontPals, trainerFrontCoords uint32
	trainerBackPics, trainerBackPals, trainerBackCoords    uint32
	trainerBackTemplates, trainerBackAnims                 uint32
	facilityClassPics                                      uint32 // Emerald gFacilityClassToPicIndex
	trainerCardPics                                        uint32 // Emerald sTrainerPicFacilityClass
	// R/S LoadTrainerGfx_TrainerCard's literal pool (function + 0x30): &gTrainerFrontPicTable, then
	// &gTrainerFrontPicPaletteTable. 0 on Emerald.
	trainerCardPool uint32
	// The player's own trainer front pic in code (sprites.go playerPicSites): Thumb immediates in
	// AddBirchSpeechObjects (Brendan, May) and the Hall of Fame (R/S HallOfFame_LoadTrainerPic's
	// trainerPicID; Emerald PlayerGenderToFrontTrainerPicId_Debug's Brendan, May). Found on the
	// Ruby, Sapphire 1.2 and Emerald ROMs; R/S 1.0's Hall of Fame site is pret's .sym only.
	playerPics [4]uint32
	// The naming screen's player icon (Emerald NamingScreen_CreatePlayerIcon, R/S sub_80B6E68): its BL
	// to GetRivalAvatarGraphicsIdByStateIdAndGender, that function and GetPlayerAvatarGraphicsIdByStateIdAndGender.
	// Found on the Ruby, Sapphire 1.2 and Emerald ROMs; the 1.0 rows are pret's .sym only.
	namingIcon [3]uint32
	// The party menu's icons (icon.go): gMonIconTable; gMonIconPaletteIndices follows it. And
	// gMonIconPalettes, three of them.
	monIcons, monIconPals uint32
}

// Free ROM space: 0xFF in every supported cartridge (TestFreeSpaceROMs), unused by the game. Each
// patch owns one region; take a new one below the last instead of growing into a neighbour.
const (
	freeHMDitto        = 0x08FBFB40 // ..0x08FBFF3F: PatchHMDitto's hooks and table (hmditto.go)
	freeHMDittoEnd     = 0x08FBFF40
	freeLinkSprites    = 0x08FBFF40 // ..0x08FBFF7F: PatchLinkSprites' table and hook (linksprites.go)
	freeLinkSpritesEnd = 0x08FBFF80
	freeTradeOne       = 0x08FBFF80 // ..0x08FBFFBF: PatchTradeOne's hooks (tradeone.go)
	freeTradeOneEnd    = 0x08FBFFC0
	freeSpaceCenter    = 0x08FBFFC0 // ..0x08FBFFFF: PatchSpaceCenter's script (spacecenter.go)
	freeSpaceCenterEnd = 0x08FC0000
	freeDialogue       = 0x08FC0000 // ..0x08FF7FFF: PatchTeamDialogues relocated strings (dialogue.go)
	freeDialogueEnd    = 0x08FF8000
	freeQoL            = 0x08FF8000 // ..0x08FFBFFF: PatchQoL's hooks, scripts and strings (qol*.go)
	freeQoLEnd         = 0x08FFC000
	freeRibbons        = 0x08FFC000 // ..0x08FFEFFF: PatchRibbons' hook, text and icons (ribbon.go)
	freeRibbonsEnd     = 0x08FFF000
	freeSprites        = 0x08FFF000 // ..0x08FFF7FF: PatchSprite's player copies (sprites.go)
	freeNuzlocke       = 0x08FFF800 // ..end: the Nuzlocke nickname patch (feat/nuzlocke)
	freeEnd            = 0x09000000
)

// The note-word columns are checked on Emerald and on Ruby and Sapphire 1.2 (gen3/words_test.go);
// the 1.0 and 1.1 rows only against pret's .sym.
var roms = map[string]ROM{
	"AXVE0": {Ruby, 0x080543A4, 0x0830FD48, 0x08310F48, 0x0831A5A8, 0x0831B7A8,
		0x081F716C, 0x081F8320, 0x083C5564, 0x081FC516, 0x081FEC18,
		0x081E8354, 0x081EA5B4, 0x0839D454, 0x08308588, 0x083E73C4,
		0x083E5D60, 0x083E5DA0, 0x083E6B04,
		0x081FDF78, 0x08207BC8, 0x081FB12C,
		0x0836DC58, 0x0837377C,
		0x081EC53C, 0x081EC7D4, 0x081EC3F0,
		0x081ECAE4, 0x081ECAFC, 0x081ECAD8,
		0, 0, 0, 0, 0x08085A8C,
		[4]uint32{0x0800B35C, 0x0800B39A, 0x081437B6, 0},
		[3]uint32{0x080B6E76, 0x0805983C, 0x08059854}, 0x083BBD20, 0x08E966D8},
	"AXVE1": {Ruby, 0x080543C4, 0x0830FD60, 0x08310F60, 0x0831A5C0, 0x0831B7C0,
		0x081F7184, 0x081F8338, 0x083C5580, 0x081FC52E, 0x081FEC30,
		0x081E836C, 0x081EA5CC, 0x0839D46C, 0x083085A0, 0x083E73E0,
		0x083E5D7C, 0x083E5DBC, 0x083E6B20,
		0x081FDF90, 0x08207BE0, 0x081FB144,
		0x0836DC70, 0x08373794,
		0x081EC554, 0x081EC7EC, 0x081EC408,
		0x081ECAFC, 0x081ECB14, 0x081ECAF0,
		0, 0, 0, 0, 0x08085AAC,
		[4]uint32{0x0800B35C, 0x0800B39A, 0x081437D6, 0},
		[3]uint32{0x080B6E96, 0x0805985C, 0x08059874}, 0x083BBD3C, 0x08E966D8},
	// ponytail: the rev2 rows (AXVE2, AXPE2) reuse pret's rev1 symbols. The sprite cut passes on
	// Ruby and Sapphire 1.2 (TestPlayerSheetROMs); the overworld callback is unverified until the emu
	// Where test runs on a 1.2 save.
	"AXVE2": {Ruby, 0x080543C4, 0x0830FD60, 0x08310F60, 0x0831A5C0, 0x0831B7C0,
		0x081F7184, 0x081F8338, 0x083C5580, 0x081FC52E, 0x081FEC30,
		0x081E836C, 0x081EA5CC, 0x0839D46C, 0x083085A0, 0x083E73E0,
		0x083E5D7C, 0x083E5DBC, 0x083E6B20,
		0x081FDF90, 0x08207BE0, 0x081FB144,
		0x0836DC70, 0x08373794,
		0x081EC554, 0x081EC7EC, 0x081EC408,
		0x081ECAFC, 0x081ECB14, 0x081ECAF0,
		0, 0, 0, 0, 0x08085AAC,
		[4]uint32{0x0800B35C, 0x0800B39A, 0x081437D6, 0},
		[3]uint32{0x080B6E96, 0x0805985C, 0x08059874}, 0x083BBD3C, 0x08E966D8},
	"AXPE0": {Sapphire, 0x080543A8, 0x0830FCD8, 0x08310ED8, 0x0831A538, 0x0831B738,
		0x081F70FC, 0x081F82B0, 0x083C55BC, 0x081FC4A6, 0x081FEBA8,
		0x081E82E4, 0x081EA544, 0x0839D29C, 0x08308518, 0x083E741C,
		0x083E5DB8, 0x083E5DF8, 0x083E6B5C,
		0x081FDF08, 0x08207B58, 0x081FB0BC,
		0x0836DBE8, 0x0837370C,
		0x081EC4CC, 0x081EC764, 0x081EC380,
		0x081ECA74, 0x081ECA8C, 0x081ECA68,
		0, 0, 0, 0, 0x08085A8C,
		[4]uint32{0x0800B35C, 0x0800B39A, 0x081437B6, 0},
		[3]uint32{0x080B6E76, 0x08059840, 0x08059858}, 0x083BBD78, 0x08E966D8},
	"AXPE1": {Sapphire, 0x080543C8, 0x0830FCF0, 0x08310EF0, 0x0831A550, 0x0831B750,
		0x081F7114, 0x081F82C8, 0x083C55DC, 0x081FC4BE, 0x081FEBC0,
		0x081E82FC, 0x081EA55C, 0x0839D2B4, 0x08308530, 0x083E743C,
		0x083E5DD8, 0x083E5E18, 0x083E6B7C,
		0x081FDF20, 0x08207B70, 0x081FB0D4,
		0x0836DC00, 0x08373724,
		0x081EC4E4, 0x081EC77C, 0x081EC398,
		0x081ECA8C, 0x081ECAA4, 0x081ECA80,
		0, 0, 0, 0, 0x08085AAC,
		[4]uint32{0x0800B35C, 0x0800B39A, 0x081437D6, 0},
		[3]uint32{0x080B6E96, 0x08059860, 0x08059878}, 0x083BBD98, 0x08E966D8},
	"AXPE2": {Sapphire, 0x080543C8, 0x0830FCF0, 0x08310EF0, 0x0831A550, 0x0831B750,
		0x081F7114, 0x081F82C8, 0x083C55DC, 0x081FC4BE, 0x081FEBC0,
		0x081E82FC, 0x081EA55C, 0x0839D2B4, 0x08308530, 0x083E743C,
		0x083E5DD8, 0x083E5E18, 0x083E6B7C,
		0x081FDF20, 0x08207B70, 0x081FB0D4,
		0x0836DC00, 0x08373724,
		0x081EC4E4, 0x081EC77C, 0x081EC398,
		0x081ECA8C, 0x081ECAA4, 0x081ECA80,
		0, 0, 0, 0, 0x08085AAC,
		[4]uint32{0x0800B35C, 0x0800B39A, 0x081437D6, 0},
		[3]uint32{0x080B6E96, 0x08059860, 0x08059878}, 0x083BBD98, 0x08E966D8},
	"BPEE0": {Emerald, 0x08085E5C, 0x084975F8, 0x084987F8, 0x084A3078, 0x084A4278,
		0x083185C8, 0x0831977C, 0x085839A0, 0x0831DC82, 0x083203CC,
		0x0830A18C, 0x08303678, 0x08552D48, 0x08486578, 0x085A147C,
		0x0859F73C, 0x0859F77C, 0x085A04E0,
		0x0831F72C, 0x0832937C, 0x0831C898,
		0x08505620, 0x0850BBC8,
		0x08305654, 0x0830593C, 0x083054E0,
		0x08305D4C, 0x08305D8C, 0x08305D2C,
		0x08329DF8, 0x08305D0C, 0x0831F578, 0x0856FB20, 0,
		[4]uint32{0x080319B8, 0x080319F8, 0x0818D99E, 0x0818D990},
		[3]uint32{0x080E4394, 0x0808BD3C, 0x0808BD54}, 0x0857BCA8, 0x08DDE1F8},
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
