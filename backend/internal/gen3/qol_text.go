package gen3

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// qolTextPatch holds all per-revision addresses for Phase 2's in-game text, script, and HM QoL
// patches. Every address is verified against the real Emerald (BPEE0), Ruby 1.2 (AXVE2), and
// Sapphire 1.2 (AXPE2) ROMs in qol_test.go.
type qolTextPatch struct {
	// 1. Short Nurse (EventScript_PkmnCenterNurse)
	nurseAsk      uint32   // "Hello, and welcome to..." -> "Heal?"
	nurseGoldAsk  uint32   // Emerald Gold Card repeat prompt -> "Heal?" (0 on R/S)
	nurseTake     []uint32 // "Okay, I'll take your..." -> "Healing..."
	nurseSkipWait []uint32 // `message <wait>; waitmessage` (6 B) -> NOP x 6
	nurseCloseBye []uint32 // `message <bye>; [waitmessage;] return` -> `closemessage; release; end` + NOPs
	nurseByeHasWM bool     // R/S has 7 B (includes 0x66 waitmessage); Emerald has 6 B

	// 2. Short Save (src/start_menu.c)
	saveAsk       uint32 // "Would you like to save the game?" -> "Save?"
	saveIng       uint32 // "SAVING...\nDON'T TURN OFF THE POWER." -> "Saving..."
	saveOverLit   uint32 // literal holding SaveConfirmOverwriteDefaultNoCallback|1
	saveOverOld   uint32 // expected old literal value
	saveStartAddr uint32 // replacement: SaveStartSavingCallback|1

	// 3. Short PC (data/scripts/pc.inc & ShowPokemonStorageSystemPC)
	pcBootMsg    uint32 // `msgbox gText_BootUpPC, MSGBOX_DEFAULT` (8 B) -> NOP x 8
	pcPlayerMsg  uint32 // `msgbox gText_AccessedPlayersPC, MSGBOX_DEFAULT` (8 B) -> NOP x 8
	pcSomeoneBeg uint32 // 2x `checkflag; call_if` + `msgbox gText_StorageSystemOpened` (24 B) -> NOP x 24
	pcCursorInit uint32 // `movs r0,#0; strh r0,[r1,#8]; strh r0,[r1,#0xa]` -> `movs r0,#2; strh r0,[r1,#0xa]; nop`

	// 4. Short Poké Mart (src/shop.c & Mart clerk scripts)
	martWelcome  uint32 // "Welcome!\pHow may I serve you?" -> "Shop?"
	martAnything uint32 // "Is there anything else I can help..." -> "Shop?"
	martByeStr   uint32 // "Please come again!" (every `0F 00 <ptr> 09 04` ref becomes `closemessage` + 7 NOPs)
	martByeCount int    // expected number of refs

	// 5. Short HMs (data/scripts/field_move_scripts.inc)
	hmPrompts [7]uint32 // cut, smash, strength, surf, waterfall, dive down, dive up
	hmUsed    [7]uint32 // 8-byte `0F 00 <used> 09 04` (or `09 03` for R/S strength) -> `closemessage` + 7 NOPs

	// 6. Forgettable HMs (Summary screen + Battle level-up + Evolution)
	hmForgetSum    uint32 // `bne cant_forget` (2 B) -> `nop` (00 00)
	hmForgetSumOld [2]byte
	hmForgetBeq    []hmBeqPatch // `beq allow` (2 B: xx d0) -> `b allow` (xx e0)

	// 7. Short Cable Club Receptionists (data/scripts/cable_club.inc)
	cableClub []ccString
}

type hmBeqPatch struct {
	addr uint32
	old  [2]byte
}

type ccString struct {
	addr   uint32
	prefix string
	rep    string
}

var qolTextPatches = map[string]qolTextPatch{
	"BPEE0": {
		nurseAsk:      0x082726EB,
		nurseGoldAsk:  0x08272982,
		nurseTake:     []uint32{0x08272768, 0x082729C0},
		nurseSkipWait: []uint32{0x082719ED, 0x08271A03},
		nurseCloseBye: []uint32{0x08271954, 0x082719FD, 0x08271A13, 0x08271A3D},
		nurseByeHasWM: false,

		saveAsk:       0x082C87B4,
		saveIng:       0x082C8810,
		saveOverLit:   0x080A0154,
		saveOverOld:   0x080A017D,
		saveStartAddr: 0x080A0235,

		pcBootMsg:    0x08271D9E,
		pcPlayerMsg:  0x08271DFC,
		pcSomeoneBeg: 0x08271E11,
		pcCursorInit: 0x080C7590,

		martWelcome:  0x08272A21,
		martAnything: 0x085E959B,
		martByeStr:   0x08272A3F,
		martByeCount: 37,

		hmPrompts: [7]uint32{0x0829072E, 0x0829083A, 0x0829092C, 0x08272FD6, 0x08290AC3, 0x08290BE8, 0x08290C6E},
		hmUsed:    [7]uint32{0x082906F2, 0x082907DD, 0x0829090B, 0x08271ECA, 0x08290A73, 0x08290B3D, 0x08290B88},

		hmForgetSum:    0x081C1830,
		hmForgetSumOld: [2]byte{0x1A, 0xD1},
		hmForgetBeq: []hmBeqPatch{
			{0x0804E24C, [2]byte{0x12, 0xD0}}, // Cmd_handlelearnnewmove
			{0x0813EFDE, [2]byte{0x19, 0xD0}}, // Evolution scene 1
			{0x0813FB02, [2]byte{0x1B, 0xD0}}, // Evolution scene 2
		},

		cableClub: []ccString{
			{0x08279013, "Welcome to the", "Welcome to PPPPv3\nCABLE CLUB! Room?"},
			{0x0827940D, "Welcome to the", "Welcome to PPPPv3\nUNION ROOM. Enter?"},
		},
	},
	"AXVE2": {
		nurseAsk:      0x081A0A9D,
		nurseTake:     []uint32{0x081A1265},
		nurseSkipWait: []uint32{0x0819FDD0},
		nurseCloseBye: []uint32{0x0819FDE0, 0x0819FDE7},
		nurseByeHasWM: true,

		saveAsk:       0x081C6C9D,
		saveIng:       0x081C6CF9,
		saveOverLit:   0x08071848,
		saveOverOld:   0x08071871,
		saveStartAddr: 0x08071909,

		pcBootMsg:    0x081A0035,
		pcPlayerMsg:  0x081A0093,
		pcSomeoneBeg: 0x081A00A8,
		pcCursorInit: 0x08096138,

		martWelcome:  0x081A0C04,
		martAnything: 0x0840EE4C,
		martByeStr:   0x081A0C22,
		martByeCount: 35,

		hmPrompts: [7]uint32{0x081B0E55, 0x081B0F61, 0x081B1053, 0x081A1364, 0x081B11EA, 0x081B1319, 0x081B13A4},
		hmUsed:    [7]uint32{0x081B0E19, 0x081B0F04, 0x081B1032, 0x081A0161, 0x081B119A, 0x081B1264, 0x081B12AD},

		hmForgetSum:    0x0809E3BE,
		hmForgetSumOld: [2]byte{0x11, 0xD1},
		hmForgetBeq: []hmBeqPatch{
			{0x08023CF4, [2]byte{0x14, 0xD0}}, // Cmd_handlelearnnewmove
			{0x08112E02, [2]byte{0x1F, 0xD0}}, // Evolution scene 1
			{0x08113946, [2]byte{0x23, 0xD0}}, // Evolution scene 2
		},

		cableClub: []ccString{
			{0x081A4530, "Welcome to the", "Welcome to PPPPv3\nBATTLE CENTER. Enter?"},
			{0x081A459E, "Welcome to the", "Welcome to PPPPv3\nTRADE CENTER. Enter?"},
			{0x081A461E, "Welcome to the", "Welcome to PPPPv3\nRECORD CORNER. Enter?"},
		},
	},
	"AXPE2": {
		nurseAsk:      0x081A0A2D,
		nurseTake:     []uint32{0x081A11F5},
		nurseSkipWait: []uint32{0x0819FD60},
		nurseCloseBye: []uint32{0x0819FD70, 0x0819FD77},
		nurseByeHasWM: true,

		saveAsk:       0x081C6C2D,
		saveIng:       0x081C6C89,
		saveOverLit:   0x0807184C,
		saveOverOld:   0x08071875,
		saveStartAddr: 0x0807190D,

		pcBootMsg:    0x0819FFC5,
		pcPlayerMsg:  0x081A0023,
		pcSomeoneBeg: 0x081A0038,
		pcCursorInit: 0x08096138,

		martWelcome:  0x081A0B94,
		martAnything: 0x0840EEAC,
		martByeStr:   0x081A0BB2,
		martByeCount: 35,

		hmPrompts: [7]uint32{0x081B0DE5, 0x081B0EF1, 0x081B0FE3, 0x081A12F4, 0x081B117A, 0x081B12A9, 0x081B1334},
		hmUsed:    [7]uint32{0x081B0DA9, 0x081B0E94, 0x081B0FC2, 0x081A00F1, 0x081B112A, 0x081B11F4, 0x081B123D},

		hmForgetSum:    0x0809E3BE,
		hmForgetSumOld: [2]byte{0x11, 0xD1},
		hmForgetBeq: []hmBeqPatch{
			{0x08023CF4, [2]byte{0x14, 0xD0}},
			{0x08112E02, [2]byte{0x1F, 0xD0}},
			{0x08113946, [2]byte{0x23, 0xD0}},
		},

		cableClub: []ccString{
			{0x081A44C0, "Welcome to the", "Welcome to PPPPv3\nBATTLE CENTER. Enter?"},
			{0x081A452E, "Welcome to the", "Welcome to PPPPv3\nTRADE CENTER. Enter?"},
			{0x081A45AE, "Welcome to the", "Welcome to PPPPv3\nRECORD CORNER. Enter?"},
		},
	},
}

var hmShortLabels = [7]struct{ prefix, rep string }{
	{"This tree looks", "Cut?"},
	{"This rock appears", "Rock Smash?"},
	{"It's a big boulder", "Strength?"},
	{"The water is dyed", "Surf?"},
	{"It's a large waterfall", "Waterfall?"},
	{"The sea is deep here.", "Dive?"},
	{"Light is filtering", "Surface?"},
}

func patchQoLText(rom []byte, p qolTextPatch) error {
	// 1. Short Nurse
	if err := patchString(rom, p.nurseAsk, "Hello, and welcome", "Heal?", "nurseAsk"); err != nil {
		return err
	}
	if p.nurseGoldAsk != 0 {
		if err := patchString(rom, p.nurseGoldAsk, "I'm delighted", "Heal?", "nurseGoldAsk"); err != nil {
			return err
		}
	}
	for _, a := range p.nurseTake {
		if err := patchString(rom, a, "Okay, I'll take", "Healing...", "nurseTake"); err != nil {
			return err
		}
	}
	for _, a := range p.nurseSkipWait {
		off := int(a - romBase)
		if rom[off] != 0x67 || rom[off+5] != 0x66 {
			return fmt.Errorf("qol nurseSkipWait: unexpected bytes at 0x%08X", a)
		}
		copy(rom[off:off+6], make([]byte, 6)) // 6 NOPs
	}
	for _, a := range p.nurseCloseBye {
		off := int(a - romBase)
		if p.nurseByeHasWM {
			if rom[off] != 0x67 || rom[off+5] != 0x66 || rom[off+6] != 0x03 {
				return fmt.Errorf("qol nurseCloseBye: unexpected bytes at 0x%08X", a)
			}
			// closemessage; release; end; nop x 4
			copy(rom[off:off+7], []byte{0x68, 0x6C, 0x02, 0x00, 0x00, 0x00, 0x00})
		} else {
			if rom[off] != 0x67 || rom[off+5] != 0x03 {
				return fmt.Errorf("qol nurseCloseBye: unexpected bytes at 0x%08X", a)
			}
			// closemessage; release; end; nop x 3
			copy(rom[off:off+6], []byte{0x68, 0x6C, 0x02, 0x00, 0x00, 0x00})
		}
	}

	// 2. Short Save
	if err := patchString(rom, p.saveAsk, "Would you like to save", "Save?", "saveAsk"); err != nil {
		return err
	}
	if err := patchString(rom, p.saveIng, "SAVING", "Saving...", "saveIng"); err != nil {
		return err
	}
	if err := checkAndWriteU32(rom, p.saveOverLit, p.saveOverOld, p.saveStartAddr, "saveOverwriteSkip"); err != nil {
		return err
	}

	// 3. Short PC (skip boot/accessed/opened boxes + default cursor to MOVE POKéMON = 2)
	for _, a := range []uint32{p.pcBootMsg, p.pcPlayerMsg} {
		off := int(a - romBase)
		if rom[off] != 0x0F || rom[off+1] != 0x00 || rom[off+6] != 0x09 || rom[off+7] != 0x04 {
			return fmt.Errorf("qol pcMsg: unexpected msgbox at 0x%08X", a)
		}
		copy(rom[off:off+8], make([]byte, 8)) // 8 NOPs
	}
	{
		off := int(p.pcSomeoneBeg - romBase)
		// checkflag(3) + call_if(6) + checkflag(3) + call_if(6) + msgbox(8) = 26 bytes
		if rom[off] != 0x2B || rom[off+3] != 0x07 || rom[off+9] != 0x2B || rom[off+12] != 0x07 ||
			rom[off+18] != 0x0F || rom[off+19] != 0x00 || rom[off+24] != 0x09 || rom[off+25] != 0x04 {
			return fmt.Errorf("qol pcSomeoneBeg: unexpected script at 0x%08X", p.pcSomeoneBeg)
		}
		copy(rom[off:off+26], make([]byte, 26)) // 26 NOPs
	}
	if err := checkAndWrite(rom, p.pcCursorInit,
		[]byte{0x00, 0x20, 0x08, 0x81, 0x48, 0x81}, // movs r0,#0; strh r0,[r1,#8]; strh r0,[r1,#0xa]
		[]byte{0x02, 0x20, 0x48, 0x81, 0x00, 0x00}, // movs r0,#2; strh r0,[r1,#0xa]; nop (CreateTask zeroes data[0])
		"pcCursorInit"); err != nil {
		return err
	}

	// 4. Short Poké Mart
	if err := patchString(rom, p.martWelcome, "Welcome!", "Shop?", "martWelcome"); err != nil {
		return err
	}
	if err := patchString(rom, p.martAnything, "Is there anything else", "Shop?", "martAnything"); err != nil {
		return err
	}
	{
		var pat [8]byte
		pat[0], pat[1] = 0x0F, 0x00
		binary.LittleEndian.PutUint32(pat[2:6], p.martByeStr)
		pat[6], pat[7] = 0x09, 0x04
		found := 0
		for pos := 0; ; {
			idx := bytes.Index(rom[pos:], pat[:])
			if idx < 0 {
				break
			}
			at := pos + idx
			copy(rom[at:at+8], []byte{0x68, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}) // closemessage + 7 NOPs
			found++
			pos = at + 8
		}
		if found != p.martByeCount {
			return fmt.Errorf("qol martBye: patched %d refs, want %d", found, p.martByeCount)
		}
	}

	// 5. Short HMs
	for i, a := range p.hmPrompts {
		lbl := hmShortLabels[i]
		if err := patchString(rom, a, lbl.prefix, lbl.rep, fmt.Sprintf("hmPrompt[%d]", i)); err != nil {
			return err
		}
	}
	for i, a := range p.hmUsed {
		off := int(a - romBase)
		if rom[off] != 0x0F || rom[off+1] != 0x00 || rom[off+6] != 0x09 || (rom[off+7] != 0x04 && rom[off+7] != 0x03) {
			return fmt.Errorf("qol hmUsed[%d]: unexpected msgbox at 0x%08X", i, a)
		}
		// closemessage + 7 NOPs: closes the Yes/No box and runs the field effect immediately.
		copy(rom[off:off+8], []byte{0x68, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})
	}

	// 6. Forgettable HMs
	if err := checkAndWrite(rom, p.hmForgetSum, p.hmForgetSumOld[:], []byte{0x00, 0x00}, "hmForgetSummary"); err != nil {
		return err
	}
	for i, b := range p.hmForgetBeq {
		rep := [2]byte{b.old[0], 0xE0} // beq -> unconditional b
		if err := checkAndWrite(rom, b.addr, b.old[:], rep[:], fmt.Sprintf("hmForgetBeq[%d]", i)); err != nil {
			return err
		}
	}

	// 7. Short Cable Club Receptionists
	for i, c := range p.cableClub {
		if err := patchString(rom, c.addr, c.prefix, c.rep, fmt.Sprintf("cableClub[%d]", i)); err != nil {
			return err
		}
	}
	return nil
}
