package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
)

// The Nuzlocke catch block (docs/superpowers/specs/2026-12-13-nuzlocke-design.md): in a wild battle
// in an area whose encounter is used, a Poké Ball from the bag is not thrown; the game says "You
// already caught a POKéMON in this area!" the way it says "The BOX is full." and the ball stays in
// the bag. Which areas are used is a bitmap the brain keeps in RAM (CatchBlockWrite); the game only
// reads it.
//
// Every ball (items 1-12) has gItems[i].battleUseFunc = ItemUseInBattle_PokeBall. The patch points
// those twelve at a routine in the ROM's 0xFF tail that tail-calls ItemUseInBattle_PokeBall unless
// the ball must be refused: no trainer and no static flag in gBattleTypeFlags, gMain.savedCallback
// not CB2_EndScriptedWildBattle (Kecleon, the Voltorb balls, Sudowoodo, legendaries), the bit of
// gMapHeader.regionMapSectionId set, gEnemyParty[0] not the area's own encounter (its personality,
// the word after the bitmap) and not shiny. Then it runs the BOX-full branch with our text.
// Addresses from pret's .sym files (pokeemerald.sym, pokeruby_rev2.sym, pokesapphire_rev2.sym);
// ItemUseInBattle_PokeBall is checked by its CRC-32 (which pins the calls it makes, the ones the
// routine repeats), the item slots by the pointer they hold, the free space by being all 0xFF.
// Checked by emu/catchblock_test.go on Emerald, Ruby 1.2 and Sapphire 1.2.
type catchPatch struct {
	items, orig, origCRC uint32 // gItems, ItemUseInBattle_PokeBall and its CRC-32 (origLen bytes)
	origLen              int
	flags, saved         uint32 // gBattleTypeFlags, &gMain.savedCallback
	scripted             uint32 // CB2_EndScriptedWildBattle|1
	mapsec, enemy        uint32 // &gMapHeader.regionMapSectionId, gEnemyParty
	close, display       uint32 // CloseItemMessage|1, DisplayItemMessage|1 (R/S: CleanUpItemMenuMessage, DisplayItemMessageOnField)
	erase                uint32 // R/S: Menu_EraseWindowRect|1
}

var catchPatches = map[string]catchPatch{
	"BPEE0": {0x085839A0, 0x080FE394, 0x038CC249, 0x74, eBattleTypeFlags, eMain + 8, 0x080B0B6D, 0x02037318 + 0x14, 0x02024744,
		0x081ABBBD, 0x081ABB4D, 0},
	"AXVE2": {0x083C5580, 0x080CA264, 0x97E0E1FC, 0x50, rsBattleTypeFlags, rsMain + 8, 0x08081D0D, 0x0202E828 + 0x14, 0x030045C0,
		0x080A5C69, 0x080F90D9, 0x08071EA5},
	"AXPE2": {0x083C55DC, 0x080CA264, 0xF63F1576, 0x50, rsBattleTypeFlags, rsMain + 8, 0x08081D0D, 0x0202E828 + 0x14, 0x030045C0,
		0x080A5C69, 0x080F90D9, 0x08071EA9},
}

// CatchBlockRAM is where the brain's bitmap lives: 32 bytes, bit (id%8) of byte id/8 for region map
// section id, then the personality of the area's own encounter (allowed). EWRAM past every game's
// last variable (pret .sym: Emerald's end at 0x0203CF64, R/S's at 0x0203A3D5; R/S's gSharedMem is
// the first 0x20000): nothing in the games reads or writes it, no save holds it, a save state does.
// It is zero at boot and after a soft reset (no area blocks) until the worker writes it again.
const CatchBlockRAM = 0x0203FE00

// ponytail: a fixed spot in the 0xFF tail, after the nickname patch's (0x08FFF800-0x08FFF893); PR #58's
// sprites take 0x08FFF000-0x08FFF7FF. A third patch wanting free space needs an allocator.
const catchFree = 0x08FFF900

// catchE and catchRS are the routine: the check, then the family's refusal, assembled with llvm-mc
// (-triple=thumbv4t) from (r0 = taskId):
//
//	push {r4, r5, lr}
//	movs r4, r0
//	ldr r3, L_flags
//	ldr r1, [r3]
//	ldr r2, L_mask        @ TRAINER | ROAMER | KYOGRE_GROUDON | LEGENDARY | REGI (0x7408)
//	tst r1, r2
//	bne pass
//	ldr r3, L_saved
//	ldr r1, [r3]
//	ldr r2, L_scripted
//	cmp r1, r2
//	beq pass
//	ldr r3, L_mapsec
//	ldrb r1, [r3]
//	ldr r3, L_used
//	lsrs r2, r1, #3
//	ldrb r2, [r3, r2]
//	movs r0, #7
//	ands r1, r0
//	lsrs r2, r1
//	lsrs r2, r2, #1       @ the area's bit into carry
//	bcc pass
//	ldr r1, L_enemy
//	ldr r2, [r1]          @ personality
//	ldr r0, [r3, #32]     @ the area's own encounter
//	cmp r2, r0
//	beq pass
//	ldr r1, [r1, #4]      @ otId
//	eors r1, r2
//	lsls r2, r1, #16
//	lsrs r2, r2, #16
//	lsrs r1, r1, #16
//	eors r1, r2
//	cmp r1, #8
//	blo pass              @ shiny
//
// Emerald then: movs r0, r4; movs r1, #1; ldr r2, L_text; ldr r3, L_close; ldr r5, L_display; bl call
// (DisplayItemMessage(taskId, FONT_NORMAL, text, CloseItemMessage)). R/S: movs r0, #0; movs r1, #13;
// movs r2, #13; movs r3, #20; ldr r5, L_erase; bl call; movs r0, r4; ldr r1, L_text; ldr r2, L_close;
// movs r3, #1; ldr r5, L_display; bl call (Menu_EraseWindowRect(0, 13, 13, 20);
// DisplayItemMessageOnField(taskId, text, CleanUpItemMenuMessage, 1)). Both end:
//
//	    pop {r4, r5}
//	    pop {r0}
//	    bx r0
//	call: bx r5
//	pass: movs r0, r4
//	    pop {r4, r5}
//	    pop {r3}
//	    mov lr, r3
//	    ldr r3, L_orig        @ tail call ItemUseInBattle_PokeBall
//	    bx r3
//	    .align 2              @ then the words: flags, mask, saved, scripted, mapsec, used, enemy,
//	                          @ orig, text, close, display (, erase)
var (
	catchE = []byte{
		0x30, 0xb5, 0x04, 0x00, 0x18, 0x4b, 0x19, 0x68, 0x18, 0x4a, 0x11, 0x42, 0x26, 0xd1, 0x18, 0x4b,
		0x19, 0x68, 0x18, 0x4a, 0x91, 0x42, 0x21, 0xd0, 0x17, 0x4b, 0x19, 0x78, 0x17, 0x4b, 0xca, 0x08,
		0x9a, 0x5c, 0x07, 0x20, 0x01, 0x40, 0xca, 0x40, 0x52, 0x08, 0x17, 0xd3, 0x14, 0x49, 0x0a, 0x68,
		0x18, 0x6a, 0x82, 0x42, 0x12, 0xd0, 0x49, 0x68, 0x51, 0x40, 0x0a, 0x04, 0x12, 0x0c, 0x09, 0x0c,
		0x51, 0x40, 0x08, 0x29, 0x0a, 0xd3, 0x20, 0x00, 0x01, 0x21, 0x0f, 0x4a, 0x0f, 0x4b, 0x10, 0x4d,
		0x00, 0xf0, 0x03, 0xf8, 0x30, 0xbc, 0x01, 0xbc, 0x00, 0x47, 0x28, 0x47, 0x20, 0x00, 0x30, 0xbc,
		0x08, 0xbc, 0x9e, 0x46, 0x07, 0x4b, 0x18, 0x47,
	}
	catchRS = []byte{
		0x30, 0xb5, 0x04, 0x00, 0x1c, 0x4b, 0x19, 0x68, 0x1c, 0x4a, 0x11, 0x42, 0x2d, 0xd1, 0x1c, 0x4b,
		0x19, 0x68, 0x1c, 0x4a, 0x91, 0x42, 0x28, 0xd0, 0x1b, 0x4b, 0x19, 0x78, 0x1b, 0x4b, 0xca, 0x08,
		0x9a, 0x5c, 0x07, 0x20, 0x01, 0x40, 0xca, 0x40, 0x52, 0x08, 0x1e, 0xd3, 0x18, 0x49, 0x0a, 0x68,
		0x18, 0x6a, 0x82, 0x42, 0x19, 0xd0, 0x49, 0x68, 0x51, 0x40, 0x0a, 0x04, 0x12, 0x0c, 0x09, 0x0c,
		0x51, 0x40, 0x08, 0x29, 0x11, 0xd3, 0x00, 0x20, 0x0d, 0x21, 0x0d, 0x22, 0x14, 0x23, 0x15, 0x4d,
		0x00, 0xf0, 0x0a, 0xf8, 0x20, 0x00, 0x10, 0x49, 0x10, 0x4a, 0x01, 0x23, 0x10, 0x4d, 0x00, 0xf0,
		0x03, 0xf8, 0x30, 0xbc, 0x01, 0xbc, 0x00, 0x47, 0x28, 0x47, 0x20, 0x00, 0x30, 0xbc, 0x08, 0xbc,
		0x9e, 0x46, 0x08, 0x4b, 0x18, 0x47, 0xc0, 0x46,
	}
)

// caughtHere is "You already caught a POKéMON\nin this area!{PAUSE_UNTIL_PRESS}" in the game's
// charset (the BOX-full text ends the same way).
var caughtHere = func() []byte {
	b := encodeGen3Text("You already caught a POKeMON", 28)
	b[24] = 0x1B // é
	b = append(b, 0xFE)
	b = append(b, encodeGen3Text("in this area", 12)...)
	return append(b, 0xAB, 0xFC, 0x09, 0xFF)
}()

// ErrNoCatchPatch: the catch block has no addresses for this ROM (or it is not a known one).
var ErrNoCatchPatch = errors.New("no catch block patch for this ROM revision")

// PatchCatchBlock applies the Nuzlocke catch block to rom in place. Every byte it replaces is
// checked first; on any mismatch it returns an error and rom is left as it was.
func PatchCatchBlock(rom []byte) error {
	if _, ok := Identify(rom); !ok {
		return ErrNoCatchPatch
	}
	p, ok := catchPatches[fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])]
	if !ok {
		return ErrNoCatchPatch
	}
	le := binary.LittleEndian
	out := bytes.Clone(rom)
	at := func(addr uint32, n int) ([]byte, error) {
		o := int(addr) - romBase
		if o < 0 || o+n > len(out) {
			return nil, fmt.Errorf("catch block: 0x%08X is outside the ROM", addr)
		}
		return out[o : o+n], nil
	}
	fn, err := at(p.orig, p.origLen)
	if err != nil {
		return err
	}
	if crc32.ChecksumIEEE(fn) != p.origCRC {
		return fmt.Errorf("catch block: ItemUseInBattle_PokeBall at 0x%08X is not the expected code", p.orig)
	}
	code, words := catchE, []uint32{p.close, p.display}
	if p.erase != 0 {
		code, words = catchRS, []uint32{p.close, p.display, p.erase}
	}
	text := uint32(catchFree)
	routine := text + uint32(len(caughtHere)+3)&^3
	blob := append(append([]byte{}, caughtHere...), bytes.Repeat([]byte{0xFF}, int(routine-text)-len(caughtHere))...) // padding stays free
	blob = append(blob, code...)
	for _, w := range append([]uint32{p.flags, battleTrainer | battleStatic, p.saved, p.scripted, p.mapsec, CatchBlockRAM, p.enemy, p.orig | 1, text}, words...) {
		blob = le.AppendUint32(blob, w)
	}
	free, err := at(catchFree, len(blob))
	if err != nil {
		return err
	}
	if bytes.Count(free, []byte{0xFF}) != len(free) {
		return fmt.Errorf("catch block: 0x%08X is not free", catchFree)
	}
	copy(free, blob)
	for item := uint32(1); item <= 12; item++ { // ITEM_MASTER_BALL .. ITEM_PREMIER_BALL
		slot, err := at(p.items+item*44+36, 4) // struct Item (44 bytes): battleUseFunc at +36
		if err != nil {
			return err
		}
		if got := le.Uint32(slot); got != p.orig|1 {
			return fmt.Errorf("catch block: item %d's battle use is 0x%08X, want 0x%08X", item, got, p.orig|1)
		}
		le.PutUint32(slot, routine|1)
	}
	copy(rom, out)
	return nil
}

// CatchBlockWrite is the write that tells a patched game which areas' encounters are used (region
// map section ids) and which wild Pokémon is the area's own encounter (allow: its personality; 0
// none), so its ball is still thrown.
func CatchBlockWrite(used []uint8, allow uint32) Write {
	b := make([]byte, 36)
	for _, id := range used {
		b[id/8] |= 1 << (id % 8)
	}
	binary.LittleEndian.PutUint32(b[32:], allow)
	return Write{Addr: CatchBlockRAM, Data: b}
}
