package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

// ErrNoHMDittoPatch: the Nuzlocke HM Ditto patch has no verified addresses for this ROM revision.
var ErrNoHMDittoPatch = errors.New("no HM Ditto patch for this ROM revision")

// hmDittoPatch holds the per-revision addresses for the Nuzlocke HM Ditto ROM patch:
//   - Overworld HMs (Cut, Rock Smash, Strength, Surf, Waterfall, Dive) via ScrCmd_checkpartymove
//   - Fly & Flash in the HM Ditto's Party Menu when unlocked (Badge + HM in Bag)
//   - Zero EXP gain in battle (atk23_getexp), Rare Candy (PokemonUseItemEffects), and Day Care (ApplyDaycareExperience)
//
// Every address and original byte sequence is verified against Emerald (BPEE0), Ruby 1.2 (AXVE2),
// and Sapphire 1.2 (AXPE2) in hmditto_test.go and emu/hmditto_test.go.
type hmDittoPatch struct {
	emerald bool // true for Emerald, false for R/S

	// Shared symbols
	getMonData    uint32 // GetMonData | 1
	flagGet       uint32 // FlagGet | 1
	checkBag      uint32 // CheckBagHasItem | 1
	partyCount    uint32 // &gPlayerPartyCount
	party         uint32 // &gPlayerParty
	varResult     uint32 // &gSpecialVar_Result
	var0x8009     uint32 // &gSpecialVar_0x8009 (species returned by checkpartymove)
	flagBadgeBase uint16 // FLAG_BADGE01_GET (0x0867 Emerald, 0x0807 R/S)

	// 1. Overworld HMs: gScriptCmdTable[0x7C] (ScrCmd_checkpartymove)
	cmdTableSlot uint32
	origCmd      uint32

	// 2. Party Menu (Fly & Flash)
	partySite uint32
	partyOld  []byte
	partyRet  uint32 // | 1

	// 3. Battle EXP (atk23_getexp)
	battleSite uint32
	battleOld  []byte
	battleRet  uint32 // | 1

	// 4. Rare Candy (PokemonUseItemEffects)
	candySite uint32
	candyOld  []byte
	candyRet  uint32 // | 1

	// 5. Day Care EXP (ApplyDaycareExperience)
	daycareSite   uint32
	daycareOld    []byte
	daycareRet    uint32 // | 1
	daycareHasCmp bool   // R/S site spans 10 bytes including `cmp r0, #0x64`

	// 6. Summary Screen Trainer Memo (PrintTrainerMemo)
	memoSite       uint32
	memoOld        []byte
	memoRet        uint32 // | 1
	memoPrintFunc  uint32 // Emerald: DynamicPlaceholderTextUtil_ExpandPlaceholders|1; R/S: Menu_PrintText|1
	memoStrVar4    uint32 // &gStringVar4
	memoSummaryPtr uint32 // Emerald: &sMonSummaryScreen (0 on R/S; R/S has mon in r7)
}

var hmDittoPatches = map[string]hmDittoPatch{
	"BPEE0": {
		emerald:       true,
		getMonData:    0x0806A519,
		flagGet:       0x0809D791,
		checkBag:      0x080D6725,
		partyCount:    0x020244E9,
		party:         0x020244EC,
		varResult:     0x020375F0,
		var0x8009:     0x020375E0,
		flagBadgeBase: 0x0867,

		cmdTableSlot: 0x081DB86C,
		origCmd:      0x0809B3DD,

		partySite: 0x081B345C,
		partyOld:  []byte{0x88, 0x19, 0x39, 0x1C, 0x0D, 0x31, 0xB7, 0xF6, 0x59, 0xF8},
		partyRet:  0x081B3467,

		battleSite: 0x0804A5B4,
		battleOld:  []byte{0x09, 0x49, 0x40, 0x18, 0x38, 0x21, 0x1F, 0xF0, 0xAD, 0xFF},
		battleRet:  0x0804A5BF,

		candySite: 0x0806C174,
		candyOld:  []byte{0x38, 0x21, 0x00, 0x22, 0xFE, 0xF7, 0xCE, 0xF9},
		candyRet:  0x0806C17D,

		daycareSite: 0x0806FD18,
		daycareOld:  []byte{0x68, 0x46, 0x38, 0x21, 0xFA, 0xF7, 0xFC, 0xFB},
		daycareRet:  0x0806FD21,

		memoSite:       0x081C3170,
		memoOld:        []byte{0x07, 0x48, 0xEC, 0xF7, 0x59, 0xFD, 0x30, 0x1C},
		memoRet:        0x081C3179,
		memoPrintFunc:  0x081AFC29,
		memoStrVar4:    0x02021FC4,
		memoSummaryPtr: 0x0203CF1C,
	},
	"AXVE2": {
		emerald:       false,
		getMonData:    0x0803CB61,
		flagGet:       0x08069361,
		checkBag:      0x080A92F5,
		partyCount:    0x03004350,
		party:         0x03004360,
		varResult:     0x0202E8DC,
		var0x8009:     0x0202E8CC,
		flagBadgeBase: 0x0807,

		cmdTableSlot: 0x0814B040,
		origCmd:      0x08067701,

		partySite: 0x08089B1C,
		partyOld:  []byte{0x0B, 0x49, 0x40, 0x18, 0x31, 0x1C, 0x0D, 0x31, 0xB3, 0xF7, 0x1C, 0xF8},
		partyRet:  0x08089B29,

		battleSite: 0x080202AC,
		battleOld:  []byte{0x40, 0x18, 0x38, 0x21, 0x1C, 0xF0, 0x56, 0xFC},
		battleRet:  0x080202B5,

		candySite: 0x0803E5F0,
		candyOld:  []byte{0x38, 0x21, 0x00, 0x22, 0xFE, 0xF7, 0xB4, 0xFA},
		candyRet:  0x0803E5F9,

		daycareSite:   0x080415C6,
		daycareOld:    []byte{0x68, 0x46, 0x38, 0x21, 0xFB, 0xF7, 0xC9, 0xFA, 0x64, 0x28},
		daycareRet:    0x080415D1,
		daycareHasCmp: true,

		memoSite:      0x080A0954,
		memoOld:       []byte{0x07, 0x48, 0x49, 0x46, 0x42, 0x46, 0xD1, 0xF7, 0x89, 0xFA},
		memoRet:       0x080A095F,
		memoPrintFunc: 0x08071E71,
		memoStrVar4:   0x020234CC,
	},
	"AXPE2": {
		emerald:       false,
		getMonData:    0x0803CB61,
		flagGet:       0x08069365,
		checkBag:      0x080A92F5,
		partyCount:    0x03004350,
		party:         0x03004360,
		varResult:     0x0202E8DC,
		var0x8009:     0x0202E8CC,
		flagBadgeBase: 0x0807,

		cmdTableSlot: 0x0814B040,
		origCmd:      0x08067705,

		partySite: 0x08089B1C,
		partyOld:  []byte{0x0B, 0x49, 0x40, 0x18, 0x31, 0x1C, 0x0D, 0x31, 0xB3, 0xF7, 0x1C, 0xF8},
		partyRet:  0x08089B29,

		battleSite: 0x080202AC,
		battleOld:  []byte{0x40, 0x18, 0x38, 0x21, 0x1C, 0xF0, 0x56, 0xFC},
		battleRet:  0x080202B5,

		candySite: 0x0803E5F0,
		candyOld:  []byte{0x38, 0x21, 0x00, 0x22, 0xFE, 0xF7, 0xB4, 0xFA},
		candyRet:  0x0803E5F9,

		daycareSite:   0x080415C6,
		daycareOld:    []byte{0x68, 0x46, 0x38, 0x21, 0xFB, 0xF7, 0xC9, 0xFA, 0x64, 0x28},
		daycareRet:    0x080415D1,
		daycareHasCmp: true,

		memoSite:      0x080A0954,
		memoOld:       []byte{0x07, 0x48, 0x49, 0x46, 0x42, 0x46, 0xD1, 0xF7, 0x8B, 0xFA},
		memoRet:       0x080A095F,
		memoPrintFunc: 0x08071E75,
		memoStrVar4:   0x020234CC,
	},
}

// PatchHMDitto applies the Nuzlocke HM Ditto patch to rom in place. Every byte it replaces is
// checked against the expected original first; it composes cleanly in any order with all other
// patches. ErrNoHMDittoPatch for unsupported revisions.
func PatchHMDitto(rom []byte) error {
	if len(rom) < 0xC0 {
		return ErrNoHMDittoPatch
	}
	rev := fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])
	p, ok := hmDittoPatches[rev]
	if !ok {
		return ErrNoHMDittoPatch
	}
	if len(rom) < freeHMDittoEnd-romBase {
		return errors.New("hmditto: ROM shorter than freeHMDitto")
	}

	// Build the entire Thumb blob at freeHMDitto.
	a := newThumbAsm(freeHMDitto)

	// 1. Local trampolines (each 8 bytes, 4-byte aligned): `ldr r3, [pc, #0]; bx r3; .word target`.
	emitTramp := func(name string, target uint32) {
		a.align4()
		a.label(name)
		a.h(0x4B00) // ldr r3, [pc, #0]
		a.h(0x4718) // bx r3
		a.w(target)
	}
	emitTramp("getMonData", p.getMonData)
	emitTramp("flagGet", p.flagGet)
	emitTramp("checkBag", p.checkBag)
	emitTramp("origCmd", p.origCmd)
	emitTramp("memoPrint", p.memoPrintFunc)

	// Custom Trainer Memo string for Mr. Slave.
	a.align4()
	a.label("memoStr")
	if p.emerald {
		// Keep Emerald's "{DYNAMIC 0x00}{DYNAMIC 0x02}{DYNAMIC 0x01}{DYNAMIC 0x05} nature,\n" prefix (red nature highlight).
		a.raw([]byte{0xF7, 0x00, 0xF7, 0x02, 0xF7, 0x01, 0xF7, 0x05, 0x00, 0xE2, 0xD5, 0xE8, 0xE9, 0xE6, 0xD9, 0xB8, 0xFE})
	}
	a.raw(encodeQoLText("Handles unlocked HMs.\nCannot gain EXP or die."))

	// 2. HM lookup table: 8 entries of {u16 move, u16 item, u16 badgeFlag, u16 0}, terminated by 0.
	a.align4()
	a.label("hmTable")
	type hmEntry struct {
		move, item, badgeOff uint16
	}
	hmEntries := []hmEntry{
		{15, 339, 0},  // HM01 Cut (Stone Badge)
		{19, 340, 5},  // HM02 Fly (Feather Badge)
		{57, 341, 4},  // HM03 Surf (Balance Badge)
		{70, 342, 3},  // HM04 Strength (Heat Badge)
		{148, 343, 1}, // HM05 Flash (Knuckle Badge)
		{249, 344, 2}, // HM06 Rock Smash (Dynamo Badge)
		{127, 345, 7}, // HM07 Waterfall (Rain Badge)
		{291, 346, 6}, // HM08 Dive (Mind Badge)
	}
	for _, e := range hmEntries {
		a.h(e.move)
		a.h(e.item)
		a.h(p.flagBadgeBase + e.badgeOff)
		a.h(0)
	}
	a.h(0)
	a.h(0)

	// 3. isHMDitto(r0 = Pokemon*) -> r0 (1 if Shiny Ditto met at 0xFF Lv 1 and not egg, else 0).
	a.align4()
	a.label("isHMDitto")
	a.h(0xB510)                  // push {r4, lr}
	a.h(0x1C04)                  // adds r4, r0, #0 (r4 = mon)
	a.h(0x6820)                  // ldr r0, [r4, #0] (pid)
	a.h(0x6861)                  // ldr r1, [r4, #4] (otId)
	a.h(0x4048)                  // eors r0, r1
	a.h(0x0C01)                  // lsrs r1, r0, #16
	a.h(0x4048)                  // eors r0, r1
	a.h(0x0400)                  // lsls r0, r0, #16
	a.h(0x0C00)                  // lsrs r0, r0, #16
	a.h(0x2808)                  // cmp r0, #8
	a.bcond(0x2, "isHMDitto_no") // bcs (unsigned >= 8)
	// MON_DATA_IS_EGG (0x2D) == 0
	a.h(0x1C20) // movs r0, r4
	a.h(0x212D) // movs r1, #0x2D
	a.h(0x2200) // movs r2, #0
	a.bl("getMonData")
	a.h(0x2800)                  // cmp r0, #0
	a.bcond(0x1, "isHMDitto_no") // bne
	// MON_DATA_SPECIES (0x0B) == 132 (Ditto)
	a.h(0x1C20) // movs r0, r4
	a.h(0x210B) // movs r1, #0x0B
	a.h(0x2200) // movs r2, #0
	a.bl("getMonData")
	a.h(0x2884)                  // cmp r0, #132
	a.bcond(0x1, "isHMDitto_no") // bne
	// MON_DATA_MET_LOCATION (0x23) == 0xFF
	a.h(0x1C20) // movs r0, r4
	a.h(0x2123) // movs r1, #0x23
	a.h(0x2200) // movs r2, #0
	a.bl("getMonData")
	a.h(0x28FF)                  // cmp r0, #0xFF
	a.bcond(0x1, "isHMDitto_no") // bne
	// MON_DATA_MET_LEVEL (0x24) == 1
	a.h(0x1C20) // movs r0, r4
	a.h(0x2124) // movs r1, #0x24
	a.h(0x2200) // movs r2, #0
	a.bl("getMonData")
	a.h(0x2801)                  // cmp r0, #1
	a.bcond(0x1, "isHMDitto_no") // bne
	a.h(0x2001)                  // movs r0, #1
	a.h(0xBD10)                  // pop {r4, pc}
	a.label("isHMDitto_no")
	a.h(0x2000) // movs r0, #0
	a.h(0xBD10) // pop {r4, pc}

	// 4. hookCheckPartyMove(r0 = ScriptContext*): wraps ScrCmd_checkpartymove.
	a.align4()
	a.label("hookCheckPartyMove")
	a.h(0xB570) // push {r4, r5, r6, lr}
	a.h(0x6882) // ldr r2, [r0, #8] (ctx->scriptPtr)
	a.h(0x7814) // ldrb r4, [r2, #0]
	a.h(0x7851) // ldrb r1, [r2, #1]
	a.h(0x0209) // lsls r1, r1, #8
	a.h(0x430C) // orrs r4, r1 (r4 = move u16)
	a.bl("origCmd")
	a.ldrLit(5, p.varResult) // r5 = &gSpecialVar_Result
	a.h(0x8828)              // ldrh r0, [r5, #0]
	a.h(0x2806)              // cmp r0, #6
	a.bcond(0x1, "cpm_done") // bne (a party mon already knows it)
	a.ldrLabel(6, "hmTable") // r6 = hmTable
	a.label("cpm_hmLoop")
	a.h(0x8830)              // ldrh r0, [r6, #0]
	a.h(0x2800)              // cmp r0, #0
	a.bcond(0x0, "cpm_done") // beq (not an HM)
	a.h(0x42A0)              // cmp r0, r4
	a.bcond(0x0, "cpm_hmFound")
	a.h(0x3608) // adds r6, #8
	a.b("cpm_hmLoop")
	a.label("cpm_hmFound")
	a.h(0x88B0) // ldrh r0, [r6, #4] (badgeFlag)
	a.bl("flagGet")
	a.h(0x2800) // cmp r0, #0
	a.bcond(0x0, "cpm_done")
	a.h(0x8870) // ldrh r0, [r6, #2] (hmItem)
	a.h(0x2101) // movs r1, #1
	a.bl("checkBag")
	a.h(0x2800) // cmp r0, #0
	a.bcond(0x0, "cpm_done")
	a.ldrLit(0, p.partyCount)
	a.h(0x7806) // ldrb r6, [r0, #0] (partyCount)
	a.h(0x2400) // movs r4, #0 (slot)
	a.label("cpm_partyLoop")
	a.h(0x42B4)              // cmp r4, r6
	a.bcond(0x2, "cpm_done") // bcs
	a.h(0x2064)              // movs r0, #100
	a.h(0x4360)              // muls r0, r4
	a.ldrLit(1, p.party)     // r1 = gPlayerParty
	a.h(0x1840)              // adds r0, r0, r1
	a.bl("isHMDitto")
	a.h(0x2800) // cmp r0, #0
	a.bcond(0x1, "cpm_dittoFound")
	a.h(0x3401) // adds r4, #1
	a.b("cpm_partyLoop")
	a.label("cpm_dittoFound")
	a.h(0x802C) // strh r4, [r5, #0] (gSpecialVar_Result = slot)
	a.ldrLit(0, p.var0x8009)
	a.h(0x2184) // movs r1, #132 (SPECIES_DITTO)
	a.h(0x8001) // strh r1, [r0, #0]
	a.label("cpm_done")
	a.h(0x2000) // movs r0, #0 (return FALSE)
	a.h(0xBD70) // pop {r4, r5, r6, pc}

	// 5. partyMoveForMon(r0 = mon, r1 = field 13..16) -> r0 (move id).
	a.align4()
	a.label("partyMoveForMon")
	a.h(0xB530) // push {r4, r5, lr}
	a.h(0x1C04) // movs r4, r0
	a.h(0x1C0D) // movs r5, r1
	a.bl("isHMDitto")
	a.h(0x2800) // cmp r0, #0
	a.bcond(0x1, "pm_ditto")
	a.h(0x1C20) // movs r0, r4
	a.h(0x1C29) // movs r1, r5
	a.h(0x2200) // movs r2, #0
	a.bl("getMonData")
	a.h(0xBD30) // pop {r4, r5, pc}
	a.label("pm_ditto")
	a.h(0x2D0D) // cmp r5, #13 (MOVE1 -> Fly)
	a.bcond(0x0, "pm_fly")
	a.h(0x2D0E) // cmp r5, #14 (MOVE2 -> Flash)
	a.bcond(0x0, "pm_flash")
	a.label("pm_zero")
	a.h(0x2000) // movs r0, #0
	a.h(0xBD30) // pop {r4, r5, pc}
	a.label("pm_fly")
	a.ldrLit(0, uint32(p.flagBadgeBase+5)) // Feather Badge
	a.bl("flagGet")
	a.h(0x2800)
	a.bcond(0x0, "pm_zero")
	a.ldrLit(0, 340) // ITEM_HM02
	a.h(0x2101)      // movs r1, #1
	a.bl("checkBag")
	a.h(0x2800)
	a.bcond(0x0, "pm_zero")
	a.h(0x2013) // movs r0, #19 (MOVE_FLY)
	a.h(0xBD30) // pop {r4, r5, pc}
	a.label("pm_flash")
	a.ldrLit(0, uint32(p.flagBadgeBase+1)) // Knuckle Badge
	a.bl("flagGet")
	a.h(0x2800)
	a.bcond(0x0, "pm_zero")
	a.ldrLit(0, 343) // ITEM_HM05
	a.h(0x2101)      // movs r1, #1
	a.bl("checkBag")
	a.h(0x2800)
	a.bcond(0x0, "pm_zero")
	a.h(0x2094) // movs r0, #148 (MOVE_FLASH)
	a.h(0xBD30) // pop {r4, r5, pc}

	// 6. hookPartyMenu: site wrapper preserving outer lr.
	a.align4()
	a.label("hookPartyMenu")
	a.h(0xB500) // push {lr}
	if p.emerald {
		// Entry: r1 = gPlayerParty, r6 = slot*100, r7 = moveIdx
		a.h(0x1988) // adds r0, r1, r6
		a.h(0x1C39) // adds r1, r7, #0
		a.h(0x310D) // adds r1, #0x0D
	} else {
		// Entry: r0 = slot*100, r6 = moveIdx
		a.ldrLit(1, p.party)
		a.h(0x1840) // adds r0, r0, r1
		a.h(0x1C31) // adds r1, r6, #0
		a.h(0x310D) // adds r1, #0x0D
	}
	a.bl("partyMoveForMon")
	a.h(0xBC08) // pop {r3}
	a.h(0x469E) // mov lr, r3
	a.ldrLit(3, p.partyRet)
	a.h(0x4718) // bx r3

	// 7. levelOrMax(r0 = mon) -> r0 (100 if HM Ditto, else GetMonData(mon, MON_DATA_LEVEL, 0)).
	a.align4()
	a.label("levelOrMax")
	a.h(0xB510) // push {r4, lr}
	a.h(0x1C04) // movs r4, r0
	a.bl("isHMDitto")
	a.h(0x2800) // cmp r0, #0
	a.bcond(0x0, "lom_normal")
	a.h(0x2064) // movs r0, #100 (MAX_LEVEL)
	a.h(0xBD10) // pop {r4, pc}
	a.label("lom_normal")
	a.h(0x1C20) // movs r0, r4
	a.h(0x2138) // movs r1, #0x38 (MON_DATA_LEVEL)
	a.h(0x2200) // movs r2, #0
	a.bl("getMonData")
	a.h(0xBD10) // pop {r4, pc}

	// 8. hookBattleExp: wraps atk23_getexp's MON_DATA_LEVEL check.
	a.align4()
	a.label("hookBattleExp")
	a.h(0xB500) // push {lr}
	if p.emerald {
		a.ldrLit(1, p.party)
	}
	a.h(0x1840) // adds r0, r0, r1
	a.bl("levelOrMax")
	a.h(0xBC08) // pop {r3}
	a.h(0x469E) // mov lr, r3
	a.ldrLit(3, p.battleRet)
	a.h(0x4718) // bx r3

	// 9. hookRareCandy: wraps PokemonUseItemEffects' MON_DATA_LEVEL check (r0 = mon).
	a.align4()
	a.label("hookRareCandy")
	a.h(0xB500) // push {lr}
	a.bl("levelOrMax")
	a.h(0xBC08) // pop {r3}
	a.h(0x469E) // mov lr, r3
	a.ldrLit(3, p.candyRet)
	a.h(0x4718) // bx r3

	// 10. hookDaycare: wraps ApplyDaycareExperience's MON_DATA_LEVEL check (sp = &mon BEFORE push!).
	a.align4()
	a.label("hookDaycare")
	a.h(0x4668) // mov r0, sp (MUST precede push {lr})
	a.h(0xB500) // push {lr}
	a.bl("levelOrMax")
	a.h(0xBC08) // pop {r3}
	a.h(0x469E) // mov lr, r3
	if p.daycareHasCmp {
		a.h(0x2864) // cmp r0, #100 (preserved across ldr + bx)
	}
	a.ldrLit(3, p.daycareRet)
	a.h(0x4718) // bx r3

	// 11. hookMemo: replaces Mr. Slave's Trainer Memo on the Pokémon Summary Screen.
	a.align4()
	a.label("hookMemo")
	if p.emerald {
		// Entry: r1 = template string, r6 = heap buffer to pass to Free after ExpandPlaceholders.
		a.h(0xB510) // push {r4, lr}
		a.h(0x1C0C) // movs r4, r1
		a.ldrLit(0, p.memoSummaryPtr)
		a.h(0x6800) // ldr r0, [r0, #0] (sMonSummaryScreen)
		a.h(0x300C) // adds r0, #0x0C (&currentMon)
		a.bl("isHMDitto")
		a.h(0x2800) // cmp r0, #0
		a.bcond(0x0, "memo_e_norm")
		a.ldrLabel(4, "memoStr")
		a.label("memo_e_norm")
		a.ldrLit(0, p.memoStrVar4)
		a.h(0x1C21) // movs r1, r4
		a.bl("memoPrint")
		a.h(0x1C30) // adds r0, r6, #0 (replaced instruction at +6)
		a.h(0xBC10) // pop {r4}
		a.h(0xBC08) // pop {r3}
		a.h(0x469E) // mov lr, r3
		a.ldrLit(3, p.memoRet)
		a.h(0x4718) // bx r3
	} else {
		// Entry: r7 = &currentMon, r9 = x, r8 = y.
		a.h(0xB500) // push {lr}
		a.h(0x1C38) // movs r0, r7
		a.bl("isHMDitto")
		a.h(0x2800)
		a.bcond(0x0, "memo_rs_norm")
		a.ldrLabel(0, "memoStr")
		a.b("memo_rs_call")
		a.label("memo_rs_norm")
		a.ldrLit(0, p.memoStrVar4)
		a.label("memo_rs_call")
		a.h(0x4649) // mov r1, r9
		a.h(0x4642) // mov r2, r8
		a.bl("memoPrint")
		a.h(0xBC08) // pop {r3}
		a.h(0x469E) // mov lr, r3
		a.ldrLit(3, p.memoRet)
		a.h(0x4718) // bx r3
	}

	blob, labels, err := a.finish()
	if err != nil {
		return fmt.Errorf("hmditto assemble: %w", err)
	}
	if freeHMDitto+uint32(len(blob)) > freeHMDittoEnd {
		return fmt.Errorf("hmditto: blob too large (%d > %d)", len(blob), freeHMDittoEnd-freeHMDitto)
	}

	// Verify free space is all 0xFF and every patch site has its expected original bytes before writing.
	freeOff := int(freeHMDitto - romBase)
	for i := range len(blob) {
		if rom[freeOff+i] != 0xFF {
			return fmt.Errorf("hmditto: free space at 0x%08X is not 0xFF (0x%02X)", freeHMDitto+uint32(i), rom[freeOff+i])
		}
	}

	var cmdOld, cmdNew [4]byte
	binary.LittleEndian.PutUint32(cmdOld[:], p.origCmd)
	binary.LittleEndian.PutUint32(cmdNew[:], labels["hookCheckPartyMove"]|1)

	jumpPatch := func(siteLen int, target uint32, leadingNop bool) []byte {
		out := make([]byte, siteLen)
		off := 0
		if leadingNop {
			binary.LittleEndian.PutUint16(out[0:], 0x46C0) // nop
			off = 2
		}
		binary.LittleEndian.PutUint16(out[off:], 0x4B00)   // ldr r3, [pc, #0]
		binary.LittleEndian.PutUint16(out[off+2:], 0x4718) // bx r3
		binary.LittleEndian.PutUint32(out[off+4:], target|1)
		for i := off + 8; i < siteLen; i += 2 {
			binary.LittleEndian.PutUint16(out[i:], 0x46C0) // nop
		}
		return out
	}

	type siteCheck struct {
		addr uint32
		old  []byte
		rep  []byte
		what string
	}
	sites := []siteCheck{
		{p.cmdTableSlot, cmdOld[:], cmdNew[:], "checkpartymove"},
		{p.partySite, p.partyOld, jumpPatch(len(p.partyOld), labels["hookPartyMenu"], false), "partyMenu"},
		{p.battleSite, p.battleOld, jumpPatch(len(p.battleOld), labels["hookBattleExp"], false), "battleExp"},
		{p.candySite, p.candyOld, jumpPatch(len(p.candyOld), labels["hookRareCandy"], false), "rareCandy"},
		{p.daycareSite, p.daycareOld, jumpPatch(len(p.daycareOld), labels["hookDaycare"], p.daycareHasCmp), "daycareExp"},
		{p.memoSite, p.memoOld, jumpPatch(len(p.memoOld), labels["hookMemo"], false), "trainerMemo"},
	}
	for _, s := range sites {
		off := int(s.addr - romBase)
		if off < 0 || off+len(s.old) > len(rom) {
			return fmt.Errorf("hmditto %s: address 0x%08X out of range", s.what, s.addr)
		}
		if !bytes.Equal(rom[off:off+len(s.old)], s.old) {
			return fmt.Errorf("hmditto %s: unexpected bytes at 0x%08X (got %x, want %x)", s.what, s.addr, rom[off:off+len(s.old)], s.old)
		}
	}

	// All checks passed: commit writes.
	copy(rom[freeOff:], blob)
	for _, s := range sites {
		copy(rom[int(s.addr-romBase):], s.rep)
	}
	return nil
}

// thumbAsm is a minimal single-pass Thumb-1 assembler with label fixups and a trailing literal pool.
type thumbAsm struct {
	base   uint32
	buf    []byte
	labels map[string]uint32
	fixups []thumbFixup
	lits   []thumbLit
}

type thumbFixup struct {
	off   int
	kind  string // "b", "bcond", "bl"
	cond  uint8
	label string
}

type thumbLit struct {
	off   int
	reg   uint8
	val   uint32
	label string // if non-empty, resolves to labels[label]
}

func newThumbAsm(base uint32) *thumbAsm {
	return &thumbAsm{base: base, labels: map[string]uint32{}}
}

func (a *thumbAsm) pc() uint32 { return a.base + uint32(len(a.buf)) }

func (a *thumbAsm) align4() {
	if len(a.buf)%2 != 0 {
		a.buf = append(a.buf, 0xFF)
	}
	for len(a.buf)%4 != 0 {
		a.h(0x46C0) // nop
	}
}

func (a *thumbAsm) label(name string) { a.labels[name] = a.pc() }

func (a *thumbAsm) h(v uint16) {
	a.buf = binary.LittleEndian.AppendUint16(a.buf, v)
}

func (a *thumbAsm) w(v uint32) {
	a.buf = binary.LittleEndian.AppendUint32(a.buf, v)
}

func (a *thumbAsm) raw(b []byte) {
	a.buf = append(a.buf, b...)
}

func (a *thumbAsm) b(label string) {
	a.fixups = append(a.fixups, thumbFixup{off: len(a.buf), kind: "b", label: label})
	a.h(0)
}

func (a *thumbAsm) bcond(cond uint8, label string) {
	a.fixups = append(a.fixups, thumbFixup{off: len(a.buf), kind: "bcond", cond: cond, label: label})
	a.h(0)
}

func (a *thumbAsm) bl(label string) {
	a.fixups = append(a.fixups, thumbFixup{off: len(a.buf), kind: "bl", label: label})
	a.h(0)
	a.h(0)
}

func (a *thumbAsm) ldrLit(reg uint8, val uint32) {
	a.lits = append(a.lits, thumbLit{off: len(a.buf), reg: reg, val: val})
	a.h(0)
}

func (a *thumbAsm) ldrLabel(reg uint8, label string) {
	a.lits = append(a.lits, thumbLit{off: len(a.buf), reg: reg, label: label})
	a.h(0)
}

func (a *thumbAsm) finish() ([]byte, map[string]uint32, error) {
	// Emit literal pool at the end (4-byte aligned, deduplicated by value).
	a.align4()
	poolIdx := map[uint32]uint32{}
	for _, l := range a.lits {
		val := l.val
		if l.label != "" {
			var ok bool
			val, ok = a.labels[l.label]
			if !ok {
				return nil, nil, fmt.Errorf("unknown label %q", l.label)
			}
		}
		addr, ok := poolIdx[val]
		if !ok {
			addr = a.pc()
			poolIdx[val] = addr
			a.w(val)
		}
		pcBase := ((a.base + uint32(l.off) + 4) &^ 3)
		diff := int64(addr) - int64(pcBase)
		if diff < 0 || diff%4 != 0 || diff/4 > 255 {
			return nil, nil, fmt.Errorf("ldr literal out of range at +0x%X (diff %d)", l.off, diff)
		}
		insn := uint16(0x4800) | uint16(l.reg)<<8 | uint16(diff/4)
		binary.LittleEndian.PutUint16(a.buf[l.off:], insn)
	}
	for _, f := range a.fixups {
		tgt, ok := a.labels[f.label]
		if !ok {
			return nil, nil, fmt.Errorf("unknown label %q", f.label)
		}
		from := a.base + uint32(f.off)
		switch f.kind {
		case "b":
			diff := int64(tgt) - int64(from+4)
			if diff < -2048 || diff > 2046 || diff%2 != 0 {
				return nil, nil, fmt.Errorf("b %s out of range (%d)", f.label, diff)
			}
			insn := uint16(0xE000) | uint16((diff>>1)&0x7FF)
			binary.LittleEndian.PutUint16(a.buf[f.off:], insn)
		case "bcond":
			diff := int64(tgt) - int64(from+4)
			if diff < -256 || diff > 254 || diff%2 != 0 {
				return nil, nil, fmt.Errorf("bcond %s out of range (%d)", f.label, diff)
			}
			insn := uint16(0xD000) | uint16(f.cond)<<8 | uint16((diff>>1)&0xFF)
			binary.LittleEndian.PutUint16(a.buf[f.off:], insn)
		case "bl":
			copy(a.buf[f.off:], thumbBL(from, tgt))
		}
	}
	return a.buf, a.labels, nil
}
