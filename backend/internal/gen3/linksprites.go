package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

// ErrNoLinkSpritePatch: only Emerald's link rooms draw each Pib in their own sprite; Ruby and
// Sapphire keep the game's Brendan and May.
var ErrNoLinkSpritePatch = errors.New("gen3: no link room sprite patch for this revision")

// Emerald's CreateLinkPlayerSprite (overworld.c), where every game version's branch meets with the
// graphics id in r0 and the link player id in r5, just before CreateObjectGraphicsSprite: `lsls r0,
// #24; lsrs r0, #24; ldr r1, =SpriteCB_LinkPlayer; movs r2, #0`.
const (
	linkSpriteSite = 0x08087C44
	linkSpriteBack = 0x08087C4C // `str r2, [sp]`
	linkSpriteCB   = 0x08087C8D // SpriteCB_LinkPlayer | 1, the site's literal
	linkSpriteKeep = 0xFF       // a table entry that leaves the game's choice
)

var linkSpriteOld = []byte{0x00, 0x06, 0x00, 0x0E, 0x0E, 0x49, 0x00, 0x22}

// PatchLinkSprites makes Emerald's link rooms draw each player (yourself included: link rooms draw
// you as a link player too) with the graphics id in a 4-byte table, one per link player id, at
// freeLinkSprites; 0xFF there keeps the game's (the free space's own 0xFF: nothing changes until
// LinkSpriteWrites fills it).
func PatchLinkSprites(rom []byte) error {
	if len(rom) < freeLinkSpritesEnd-romBase || fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC]) != "BPEE0" {
		return ErrNoLinkSpritePatch
	}
	at := linkSpriteSite - romBase
	if !bytes.Equal(rom[at:at+len(linkSpriteOld)], linkSpriteOld) {
		return fmt.Errorf("gen3: link sprite site at %#x is not the game's: %x", linkSpriteSite, rom[at:at+len(linkSpriteOld)])
	}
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
	hook = binary.LittleEndian.AppendUint32(hook, linkSpriteCB)
	hook = binary.LittleEndian.AppendUint32(hook, linkSpriteBack|1)
	copy(rom[freeLinkSprites+0x10-romBase:], hook)
	site := []byte{0x00, 0x49, 0x08, 0x47} // ldr r1, [pc, #0]; bx r1
	site = binary.LittleEndian.AppendUint32(site, (freeLinkSprites+0x10)|1)
	copy(rom[at:], site)
	return nil
}

// LinkSpriteWrites fill the table PatchLinkSprites reads with each link player's sprite (sprites in
// link player id order, the cable's slots): its overworld graphics. "" (and Brendan or May, whose
// graphics in this ROM are the player's own, patched) keep the game's choice. Live ROM writes: the
// link room reads them as it draws its players. nil on a ROM without the patch.
func LinkSpriteWrites(rom []byte, sprites []string) []Write {
	at := freeLinkSprites - romBase
	if len(rom) < freeLinkSpritesEnd-romBase || !bytes.Equal(rom[linkSpriteSite-romBase:][:4], []byte{0x00, 0x49, 0x08, 0x47}) {
		return nil
	}
	table := bytes.Repeat([]byte{linkSpriteKeep}, 4)
	for i, id := range sprites {
		if s, ok := findSprite(id); ok && i < 4 && s.owEm > 0 && s.owEm != 89 && s.owEm < linkSpriteKeep {
			table[i] = byte(s.owEm)
		}
	}
	if bytes.Equal(rom[at:at+4], table) {
		return nil
	}
	return []Write{{Addr: freeLinkSprites, Data: table}}
}
