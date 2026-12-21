package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

// ErrNoTradeOnePatch: the ROM revision has no 1-for-1 trade patch here (only Emerald and Ruby and
// Sapphire 1.2 are mapped); its trade screen keeps the game's own rule.
var ErrNoTradeOnePatch = errors.New("gen3: no 1-for-1 trade patch for this revision")

// tradeOneSites are where the trade screen refuses to give away the player's last Pokémon (pret:
// Emerald trade.c CheckValidityOfTradeMons' last `if (hasLiveMon)`, once both picked; R/S
// sub_80499F0, on picking TRADE), with the original bytes. Found on the Emerald, Ruby 1.2 and
// Sapphire 1.2 ROMs.
var tradeOneSites = map[string]struct {
	at  uint32
	old []byte
}{
	// cmp r5, #0; beq; movs r5, #1; adds r0, r5, #0
	"BPEE0": {0x08079164, []byte{0x00, 0x2D, 0x00, 0xD0, 0x01, 0x25, 0x28, 0x1C}},
	// push {r4, r5, lr}; adds r5, r0, #0
	"AXVE2": {0x08049A10, []byte{0x30, 0xB5, 0x05, 0x1C}},
	"AXPE2": {0x08049A10, []byte{0x30, 0xB5, 0x05, 0x1C}},
}

// PatchTradeOne lets a Pib trade their only Pokémon (the Cable Club's welcome script skips the
// counter's two-Pokémon check; this is the trade screen's). They always get one back.
//
// Emerald still refuses when what comes back is an Egg (nothing left to fight with): the check
// runs once both picked, with r5 the player's other healthy Pokémon and r7 the partner's
// (gEnemyParty[i]), so a hook returns BOTH_MONS_VALID unless r5 is 0 and that Pokémon's isEgg bit
// (BoxPokemon +0x13, bit 2) is set, PLAYER_MON_INVALID ("you won't have any to battle") then. A BL
// can't reach the free space, so the site loads the hook's address and the hook ends with the
// function's own epilogue.
//
// ponytail: Ruby and Sapphire count before the partner picks, so there the rule just goes: one for
// an Egg is allowed. Eggs trade there before the National Dex too; check the party after a trade if
// it shows.
func PatchTradeOne(rom []byte) error {
	if len(rom) < freeTradeOneEnd-romBase {
		return ErrNoTradeOnePatch
	}
	code := fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])
	s, ok := tradeOneSites[code]
	if !ok {
		return ErrNoTradeOnePatch
	}
	at := int(s.at - romBase)
	if !bytes.Equal(rom[at:at+len(s.old)], s.old) {
		return fmt.Errorf("gen3: trade check at %#x is not the game's: %x", s.at, rom[at:at+len(s.old)])
	}
	if code != "BPEE0" {
		copy(rom[at:], []byte{0x01, 0x20, 0x70, 0x47}) // movs r0, #1; bx lr
		return nil
	}
	hook := []byte{
		0x01, 0x20, // movs r0, #1 (BOTH_MONS_VALID)
		0x00, 0x2D, // cmp r5, #0
		0x03, 0xD1, // bne done
		0xF9, 0x7C, // ldrb r1, [r7, #0x13]
		0x49, 0x07, // lsls r1, r1, #29: isEgg to the sign bit
		0x00, 0xD5, // bpl done
		0x00, 0x20, // movs r0, #0 (PLAYER_MON_INVALID)
		0xF0, 0xBC, // done: pop {r4-r7}
		0x02, 0xBC, // pop {r1}
		0x08, 0x47, // bx r1
	}
	copy(rom[freeTradeOne-romBase:], hook)
	site := []byte{0x00, 0x48, 0x00, 0x47} // ldr r0, [pc, #0]; bx r0
	site = binary.LittleEndian.AppendUint32(site, freeTradeOne|1)
	copy(rom[at:], site)

	// Emerald also refuses on picking TRADE: CanTradeSelectedMon returns CAN_TRADE_MON (0) only if
	// another non-Egg Pokémon stays (r2), else CANT_TRADE_LAST_MON (1). The hook lets the only
	// Pokémon of a one-Pokémon party (r7 = partyCount) go too; a Pokémon and Eggs keeps the
	// refusal, so nobody is left with only an Egg.
	const pick, back = 0x0807A70E, 0x0807A718 // `cmp r2, #0` .. the epilogue
	old := []byte{0x00, 0x2A, 0x01, 0xD1, 0x01, 0x20, 0x00, 0xE0, 0x00, 0x20}
	if !bytes.Equal(rom[pick-romBase:back-romBase], old) {
		return fmt.Errorf("gen3: trade pick check at %#x is not the game's: %x", pick, rom[pick-romBase:back-romBase])
	}
	hook2 := []byte{
		0x00, 0x20, // movs r0, #0 (CAN_TRADE_MON)
		0x00, 0x2A, // cmp r2, #0
		0x02, 0xD1, // bne back
		0x01, 0x2F, // cmp r7, #1
		0x00, 0xD0, // beq back
		0x01, 0x20, // movs r0, #1 (CANT_TRADE_LAST_MON)
		0x00, 0x49, // back: ldr r1, [pc, #0]
		0x08, 0x47, // bx r1
	}
	hook2 = binary.LittleEndian.AppendUint32(hook2, back|1)
	copy(rom[freeTradeOne+0x20-romBase:], hook2)
	site = []byte{0x01, 0x48, 0x00, 0x47, 0xC0, 0x46} // ldr r0, [pc, #4]; bx r0; nop
	site = binary.LittleEndian.AppendUint32(site, (freeTradeOne+0x20)|1)
	copy(rom[pick-romBase:], site)
	return nil
}
