package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

// ErrNoLinkSpritePatch: a revision whose link rooms keep the game's Brendan and May (Ruby and
// Sapphire 1.0 and 1.1: their sites are unchecked).
var ErrNoLinkSpritePatch = errors.New("gen3: no link room sprite patch for this revision")

// linkSpriteSites: in CreateLinkPlayerSprite (overworld.c), the graphics id in r0 and the link player
// id in r5, just before CreateObjectGraphicsSprite (Emerald, where every version's branch meets) or
// AddPseudoObjectEvent (R/S): `lsls r0, #24; lsrs r0, #24; ldr r1, =SpriteCB_LinkPlayer; movs r2, #0`.
// Checked on the ROMs.
var linkSpriteSites = map[string]uint32{
	"BPEE0": 0x08087C44,
	"AXVE2": 0x08055EA8,
	"AXPE2": 0x08055EAC,
}

const linkSpriteKeep = 0xFF // a table entry that leaves the game's choice

// PatchLinkSprites makes the link rooms draw each player (yourself included: link rooms draw
// you as a link player too) with the graphics id in a 4-byte table, one per link player id, at
// freeLinkSprites; 0xFF there keeps the game's (the free space's own 0xFF: nothing changes until
// LinkSpriteWrites fills it).
func PatchLinkSprites(rom []byte) error {
	if len(rom) < freeLinkSpritesEnd-romBase {
		return ErrNoLinkSpritePatch
	}
	site, ok := linkSpriteSites[fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])]
	if !ok {
		return ErrNoLinkSpritePatch
	}
	at := int(site - romBase)
	old := rom[at : at+8]
	if !bytes.Equal(old[:4], []byte{0x00, 0x06, 0x00, 0x0E}) || old[5] != 0x49 || !bytes.Equal(old[6:], []byte{0x00, 0x22}) {
		return fmt.Errorf("gen3: link sprite site at %#x is not the game's: %x", site, old)
	}
	lit := int((site+8)&^3) + int(old[4])*4 - romBase // ldr r1, [pc, #imm]: SpriteCB_LinkPlayer | 1
	callback := binary.LittleEndian.Uint32(rom[lit:])
	hook := []byte{
		0x05, 0x49, // ldr r1, =table
		0x49, 0x5D, // ldrb r1, [r1, r5]: this link player's entry
		0xFF, 0x29, // cmp r1, #0xFF
		0x00, 0xD0, // beq keep
		0x08, 0x1C, // adds r0, r1, #0
		0x00, 0x06, // keep: lsls r0, r0, #24 (the site's own four instructions)
		0x00, 0x0E, // lsrs r0, r0, #24
		0x03, 0x49, // ldr r1, =SpriteCB_LinkPlayer
		0x00, 0x22, // movs r2, #0
		0x03, 0x4B, // ldr r3, =back (set again right after it)
		0x18, 0x47, // bx r3
		0xC0, 0x46, // nop: literals aligned
	}
	hook = binary.LittleEndian.AppendUint32(hook, freeLinkSprites)
	hook = binary.LittleEndian.AppendUint32(hook, callback)
	hook = binary.LittleEndian.AppendUint32(hook, (site+8)|1) // `str r2, [sp]`
	copy(rom[freeLinkSprites+0x10-romBase:], hook)
	jump := []byte{0x00, 0x49, 0x08, 0x47} // ldr r1, [pc, #0]; bx r1
	jump = binary.LittleEndian.AppendUint32(jump, (freeLinkSprites+0x10)|1)
	copy(rom[at:], jump)
	return nil
}

// LinkSpriteWrites fill the table PatchLinkSprites reads with each link player's sprite (sprites in
// link player id order, the cable's slots): its overworld graphics in this game. "" (and Brendan or
// May, whose graphics in this ROM are the player's own, patched, and a sprite this game lacks) keep
// the game's choice. Live ROM writes: the
// link room reads them as it draws its players. nil on a ROM without the patch.
func LinkSpriteWrites(rom []byte, sprites []string) []Write {
	at := freeLinkSprites - romBase
	r, ok := Identify(rom)
	site, patched := linkSpriteSites[fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])]
	if !ok || !patched || len(rom) < freeLinkSpritesEnd-romBase || !bytes.Equal(rom[site-romBase:][:4], []byte{0x00, 0x49, 0x08, 0x47}) {
		return nil
	}
	table := bytes.Repeat([]byte{linkSpriteKeep}, 4)
	for i, id := range sprites {
		if s, ok := findSprite(id); ok && i < 4 && s.ow(r.Game) > 0 && s.ow(r.Game) != 89 && s.ow(r.Game) < linkSpriteKeep {
			table[i] = byte(s.ow(r.Game))
		}
	}
	if bytes.Equal(rom[at:at+4], table) {
		return nil
	}
	return []Write{{Addr: freeLinkSprites, Data: table}}
}
