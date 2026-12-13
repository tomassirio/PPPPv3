package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
)

// The Nuzlocke nickname patch (docs/superpowers/specs/2026-12-13-nuzlocke-design.md): a caught or
// gifted Pokémon goes straight to the naming screen, whose title reads "Name your POKéMON!" and
// whose END does nothing while the name is empty or the species name.
//
// Addresses from pret's .sym files (pokeemerald.sym, pokeruby_rev1.sym and pokesapphire_rev1.sym,
// which match the 1.2 ROMs at every address below) and disassembly of the real ROMs. Nothing
// ROM-derived is kept here: the original code that is overwritten is checked by its CRC-32, a
// pointer by the symbol it must hold, free space by being all 0xFF. Checked by
// emu/nickname_test.go on Emerald, Ruby 1.2 and Sapphire 1.2; other revisions are not patched.
type nickPatch struct {
	// Cmd_trygivecaughtmonnick (R/S atkF3): its case 0 (draws the yes/no), the CRC-32 of the 20
	// bytes there, the function's epilogue, BeginFastPaletteFade, gBattleCommunication.
	case0, case0CRC, epilogue, fade, battleComm uint32
	// BattleScript_TryNicknameCaughtMon: `printstring STRINGID_GIVENICKNAMECAPTURED; waitstate`
	// (4 bytes, CRC-32 askCRC), then the setbyte and trygivecaughtmonnick.
	ask uint32
	// &sKeyboardKeyHandlers[KEY_ROLE_OK] and KeyboardKeyHandler_OK it holds.
	okSlot, okHandler uint32
	// Where the naming screen's data is: Emerald &sNamingScreen (EWRAM), R/S &namingScreenDataPtr
	// (ROM); both hold its address. Then templateNum, textBuffer and the species in it.
	data, offTemplate, offText, offSpecies uint32
	// &sMonNamingScreenTemplate.title and the string it holds (gText_PkmnsNickname).
	titleSlot, title uint32
	// Emerald: &sDrawTextEntryBoxFuncs[NAMING_SCREEN_CAUGHT_MON] (and _NICKNAME after it), which
	// hold DrawMonTextEntryBox ("SPECIES" + title); DrawNormalTextEntryBox prints the title alone.
	drawSlots, drawMon, drawNormal uint32
	// Gift prompts, `msgbox <text>, MSGBOX_YESNO`, and how many scripts use each text.
	gifts []gift
}

type gift struct {
	text uint32
	n    int
}

var nickPatches = map[string]nickPatch{
	"BPEE0": {0x08056C2C, 0xAAA17031, 0x08056E62, 0x080A2390, 0x02024332, 0x082DBDA5,
		0x0858BF18 + 12, 0x080E45A4,
		0x02039F94, 0x1E2C, 0x1800, 0x1E34,
		0x0858BFC0 + 8, 0x085EEAD3,
		0x0858BF58 + 8, 0x080E48E8, 0x080E4894,
		[]gift{{0x08273374, 14}, {0x081FA8B1, 1}}}, // gText_NicknameThisPokemon, Birch's WhyNotGiveNicknameToMon
	"AXVE2": {0x0802BCD0, 0x4C019D5C, 0x0802BEDA, 0x080744D0, 0x02024D1E, 0x081D9EFB,
		0x083CE25C + 12, 0x080B61B4,
		0x083CE230, 0x01, 0x11, 0x3E,
		0x083CE3A8 + 8, 0x0842C9E6,
		0, 0, 0,
		[]gift{{0x081A1122, 3}, {0x08173F18, 1}}}, // gText_NicknameReceivedPokemon, Birch's
	"AXPE2": {0x0802BCD0, 0x4C019D5C, 0x0802BEDA, 0x080744D4, 0x02024D1E, 0x081D9E8B,
		0x083CE2B8 + 12, 0x080B61B4,
		0x083CE28C, 0x01, 0x11, 0x3E,
		0x083CE404 + 8, 0x0842CA46,
		0, 0, 0,
		[]gift{{0x081A10B2, 3}, {0x08173EA8, 1}}},
}

// askCRC is the CRC-32 of the nickname question's 4 script bytes, the same in all three games.
const askCRC = 0xA692F323

// ponytail: one fixed spot in the 0xFF tail of every 16 MB ROM (checked free before writing); a
// second ROM patch wanting free space needs an allocator.
const nickFree = 0x08FFF800

// nameYourMon is "Name your POKéMON!" in the game's charset, EOS-terminated.
var nameYourMon = []byte{0xC8, 0xD5, 0xE1, 0xD9, 0x00, 0xED, 0xE3, 0xE9, 0xE6, 0x00,
	0xCA, 0xC9, 0xC5, 0x1B, 0xC7, 0xC9, 0xC8, 0xAB, 0xFF}

// endCheck replaces KeyboardKeyHandler_OK (r0 = input) and calls it unless A is pressed on a
// Pokémon naming screen whose name is empty or the species name, case-blind (a typed a-z, 0xD5-0xEE,
// is folded to A-Z, 0xBB-0xD4, before the compare; species names are upper case), as the brain's
// check (nuzlocke.Step, Service.Name). Assembled with llvm-mc (-triple=thumbv4t) from:
//
//	    push {r4, r5, lr}
//	    cmp r0, #5            @ INPUT_A_BUTTON
//	    bne pass
//	    ldr r3, lit_data
//	    ldr r3, [r3]          @ the naming screen's data
//	    ldr r1, lit_template
//	    ldrb r1, [r3, r1]
//	    subs r1, #2           @ NAMING_SCREEN_CAUGHT_MON or _NICKNAME
//	    cmp r1, #1
//	    bhi pass
//	    ldr r1, lit_text
//	    adds r1, r3, r1       @ textBuffer
//	    movs r2, #0
//	empty: ldrb r4, [r1, r2]  @ only spaces and EOS in the 10 chars: empty
//	    cmp r4, #0
//	    beq next
//	    cmp r4, #0xFF
//	    bne named
//	next: adds r2, #1
//	    cmp r2, #10
//	    blo empty
//	    b refuse
//	named: ldr r2, lit_species
//	    ldrh r2, [r3, r2]
//	    movs r4, #11
//	    muls r2, r4, r2
//	    ldr r4, lit_names
//	    adds r2, r2, r4       @ gSpeciesNames[species]
//	    movs r3, #0
//	same: ldrb r4, [r1, r3]
//	    movs r5, r4
//	    subs r5, #0xD5
//	    cmp r5, #25
//	    bhi upper             @ not a-z
//	    subs r4, #0x1A        @ a-z to A-Z
//	upper: ldrb r5, [r2, r3]
//	    cmp r4, r5
//	    bne pass
//	    cmp r4, #0xFF
//	    beq refuse
//	    adds r3, #1
//	    cmp r3, #11
//	    blo same
//	refuse: movs r0, #0       @ FALSE: stay on the screen
//	    pop {r4, r5}
//	    pop {r1}
//	    bx r1
//	pass: pop {r4, r5}
//	    pop {r3}
//	    mov lr, r3
//	    ldr r3, lit_ok        @ tail call KeyboardKeyHandler_OK
//	    bx r3
//	    .align 2              @ (already aligned) then six words: data, template, text, species, names, ok|1
var endCheck = []byte{
	0x30, 0xB5, 0x05, 0x28, 0x2B, 0xD1, 0x18, 0x4B, 0x1B, 0x68, 0x18, 0x49, 0x59, 0x5C, 0x02, 0x39,
	0x01, 0x29, 0x24, 0xD8, 0x16, 0x49, 0x59, 0x18, 0x00, 0x22, 0x8C, 0x5C, 0x00, 0x2C, 0x01, 0xD0,
	0xFF, 0x2C, 0x03, 0xD1, 0x01, 0x32, 0x0A, 0x2A, 0xF7, 0xD3, 0x14, 0xE0, 0x11, 0x4A, 0x9A, 0x5A,
	0x0B, 0x24, 0x62, 0x43, 0x10, 0x4C, 0x12, 0x19, 0x00, 0x23, 0xCC, 0x5C, 0x25, 0x00, 0xD5, 0x3D,
	0x19, 0x2D, 0x00, 0xD8, 0x1A, 0x3C, 0xD5, 0x5C, 0xAC, 0x42, 0x08, 0xD1, 0xFF, 0x2C, 0x02, 0xD0,
	0x01, 0x33, 0x0B, 0x2B, 0xF1, 0xD3, 0x00, 0x20, 0x30, 0xBC, 0x02, 0xBC, 0x08, 0x47, 0x30, 0xBC,
	0x08, 0xBC, 0x9E, 0x46, 0x05, 0x4B, 0x18, 0x47,
}

// ErrNoNickPatch: the nickname patch has no addresses for this ROM (or it is not a known one).
var ErrNoNickPatch = errors.New("no nickname patch for this ROM revision")

// PatchNicknames applies the Nuzlocke nickname patch to rom in place. Every byte it replaces is
// checked first; on any mismatch it returns an error and rom is left as it was.
func PatchNicknames(rom []byte) error {
	r, ok := Identify(rom)
	if !ok {
		return ErrNoNickPatch
	}
	p, ok := nickPatches[fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])]
	if !ok {
		return ErrNoNickPatch
	}
	out := bytes.Clone(rom)
	le := binary.LittleEndian
	at := func(addr uint32, n int) ([]byte, error) {
		o := int(addr) - romBase
		if o < 0 || o+n > len(out) {
			return nil, fmt.Errorf("nickname patch: 0x%08X is outside the ROM", addr)
		}
		return out[o : o+n], nil
	}
	swap := func(slot, old, new uint32) error { // a pointer in ROM, from old to new
		b, err := at(slot, 4)
		if err != nil {
			return err
		}
		if got := le.Uint32(b); got != old {
			return fmt.Errorf("nickname patch: 0x%08X holds 0x%08X, want 0x%08X", slot, got, old)
		}
		le.PutUint32(b, new)
		return nil
	}

	// 1. After a catch: case 0 does what YES does in case 1 (state 2, fade out), so case 2 opens the
	// naming screen. ldr r1,[pc,#12]; movs r0,#2; strb r0,[r1]; movs r0,#3; bl fade; b epilogue;
	// nop; .word gBattleCommunication.
	c0, err := at(p.case0, 20)
	if err != nil {
		return err
	}
	if crc32.ChecksumIEEE(c0) != p.case0CRC {
		return fmt.Errorf("nickname patch: trygivecaughtmonnick at 0x%08X is not the expected code", p.case0)
	}
	code := []byte{0x03, 0x49, 0x02, 0x20, 0x08, 0x70, 0x03, 0x20}
	code = append(code, thumbBL(p.case0+8, p.fade)...)
	code = le.AppendUint16(code, thumbB(p.case0+12, p.epilogue))
	code = append(code, 0xC0, 0x46)
	copy(c0, le.AppendUint32(code, p.battleComm))

	// The question itself: `printstring STRINGID_GIVENICKNAMECAPTURED; waitstate` (10 0D 01 3A)
	// becomes `pause 0; waitstate` (39 00 00 3A), so nothing is printed before the fade. Same length
	// and the same instruction boundaries (+0 and +3), so a save state taken on either ROM inside
	// these bytes resumes on an instruction on the other.
	ask, err := at(p.ask, 4)
	if err != nil {
		return err
	}
	if crc32.ChecksumIEEE(ask) != askCRC {
		return fmt.Errorf("nickname patch: the nickname question at 0x%08X is not the expected script", p.ask)
	}
	copy(ask, []byte{0x39, 0x00, 0x00, 0x3A})

	// 2. Gift prompts: `loadword 0, text; callstd MSGBOX_YESNO` becomes `setvar VAR_RESULT, YES`
	// and three nops, so the script takes its YES branch to the naming screen.
	for _, g := range p.gifts {
		old := append(append([]byte{0x0F, 0x00}, le.AppendUint32(nil, g.text)...), 0x09, 0x05)
		if n := bytes.Count(out, old); n != g.n {
			return fmt.Errorf("nickname patch: %d prompts with text 0x%08X, want %d", n, g.text, g.n)
		}
		for i := bytes.Index(out, old); i >= 0; i = bytes.Index(out, old) {
			copy(out[i:], []byte{0x16, 0x0D, 0x80, 0x01, 0x00, 0x00, 0x00, 0x00})
		}
	}

	// 3. The title and END's check in free space: the string, then the routine, then its words.
	routine := nickFree + uint32(len(nameYourMon)+3)&^3
	free, err := at(nickFree, int(routine-nickFree)+len(endCheck)+6*4)
	if err != nil {
		return err
	}
	if bytes.Count(free, []byte{0xFF}) != len(free) {
		return fmt.Errorf("nickname patch: 0x%08X is not free", nickFree)
	}
	copy(free, nameYourMon)
	words := append([]byte{}, endCheck...)
	for _, w := range []uint32{p.data, p.offTemplate, p.offText, p.offSpecies, r.speciesNames, p.okHandler | 1} {
		words = le.AppendUint32(words, w)
	}
	copy(free[routine-nickFree:], words)
	if err := swap(p.okSlot, p.okHandler|1, routine|1); err != nil {
		return err
	}
	if err := swap(p.titleSlot, p.title, nickFree); err != nil {
		return err
	}
	if p.drawSlots != 0 {
		for i := uint32(0); i < 2; i++ {
			if err := swap(p.drawSlots+4*i, p.drawMon|1, p.drawNormal|1); err != nil {
				return err
			}
		}
	}
	copy(rom, out)
	return nil
}

// thumbBL encodes `bl to` placed at from.
func thumbBL(from, to uint32) []byte {
	off := int32(to) - int32(from+4)
	return []byte{byte(off >> 12), 0xF0 | byte(off>>20)&7, byte(off >> 1), 0xF8 | byte(off>>9)&7}
}

// thumbB encodes `b to` placed at from (±2 KiB).
func thumbB(from, to uint32) uint16 {
	return 0xE000 | uint16((int32(to)-int32(from+4))>>1)&0x7FF
}
