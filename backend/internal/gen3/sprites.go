package gen3

import (
	"bytes"
	"encoding/binary"
	"image"
)

// SpriteChoice is a selectable character sprite exposed to the web UI.
type SpriteChoice struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

type spriteSpec struct {
	id, name, cat  string
	owEm, owRS     int // OBJ_EVENT_GFX_* (-1 = not in that game)
	frontEm        int // Emerald TRAINER_PIC_* (-1 = none)
	frontRS        int // Ruby/Sapphire TRAINER_PIC_* (-1 = none)
	backEm, backRS int // TRAINER_BACK_PIC_* (-1 = keep player's boy/girl battle back sprite)
}

// spriteCatalog lists Gen 3 characters that have a true 16x32 9-frame walking animation,
// a Trainer Card front portrait, and (where present in the ROM) a battle back sprite.
var spriteCatalog = []spriteSpec{
	// Heroes & Rivals
	{"brendan", "Brendan", "Heroes", 0, 0, 71, 0, 0, 0},
	{"may", "May", "Heroes", 89, 89, 72, 1, 1, 1},
	{"rs_brendan", "RS Brendan", "Heroes", 235, -1, 91, -1, 4, -1},
	{"rs_may", "RS May", "Heroes", 236, -1, 92, -1, 5, -1},
	{"wally", "Wally", "Heroes", 135, 135, 70, 17, 6, 2},
	{"steven", "Steven", "Heroes", 134, 134, 81, 29, 7, -1},
	{"red", "Red", "Heroes", 230, -1, 89, -1, 2, -1},
	{"leaf", "Leaf", "Heroes", 231, -1, 90, -1, 3, -1},
	// Leaders & Frontier Brains (only those with full 9-frame walk animations)
	{"norman", "Norman", "Leaders & Brains", 129, 129, 44, 75, -1, -1},
	{"wallace", "Wallace", "Leaders & Brains", 133, 133, 54, 78, -1, -1},
	{"juan", "Juan", "Leaders & Brains", 218, -1, 47, -1, -1, -1},
	{"anabel", "Anabel", "Leaders & Brains", 70, -1, 82, -1, -1, -1},
	{"tucker", "Tucker", "Leaders & Brains", 71, -1, 83, -1, -1, -1},
	{"spenser", "Spenser", "Leaders & Brains", 73, -1, 84, -1, -1, -1},
	{"greta", "Greta", "Leaders & Brains", 72, -1, 85, -1, -1, -1},
	{"noland", "Noland", "Leaders & Brains", 74, -1, 86, -1, -1, -1},
	{"lucy", "Lucy", "Leaders & Brains", 75, -1, 87, -1, -1, -1},
	{"brandon", "Brandon", "Leaders & Brains", 234, -1, 88, -1, -1, -1},
	// Evil Teams
	{"maxie", "Maxie", "Evil Teams", 196, 196, 76, 30, -1, -1},
	{"archie", "Archie", "Evil Teams", 195, 195, 13, 70, -1, -1},
	{"magma_m", "Magma Grunt ♂", "Evil Teams", 119, 119, 8, 22, -1, -1},
	{"magma_f", "Magma Grunt ♀", "Evil Teams", 120, 120, 26, 23, -1, -1},
	{"aqua_m", "Aqua Grunt ♂", "Evil Teams", 117, 117, 1, 9, -1, -1},
	{"aqua_f", "Aqua Grunt ♀", "Evil Teams", 118, 118, 6, 18, -1, -1},
	// Trainers
	{"youngster", "Youngster", "Trainers", 35, 35, 53, 3, -1, -1},
	{"lass", "Lass", "Trainers", 47, 47, 77, 2, -1, -1},
	{"bug_catcher", "Bug Catcher", "Trainers", 36, 36, 73, 12, -1, -1},
	{"camper", "Camper", "Trainers", 31, 31, 29, 59, -1, -1},
	{"picnicker", "Picnicker", "Trainers", 32, 32, 30, 60, -1, -1},
	{"hiker", "Hiker", "Trainers", 55, 55, 0, 4, -1, -1},
	{"hex_maniac", "Hex Maniac", "Trainers", 40, 40, 14, 20, -1, -1},
	{"gentleman", "Gentleman", "Trainers", 48, 48, 35, 28, -1, -1},
	{"fisherman", "Fisherman", "Trainers", 50, 50, 55, 6, -1, -1},
	{"sailor", "Sailor", "Trainers", 49, 49, 68, 46, -1, -1},
	{"beauty", "Beauty", "Trainers", 45, 45, 22, 5, -1, -1},
	{"psychic", "Psychic", "Trainers", 37, 37, 33, 61, -1, -1},
	{"black_belt", "Black Belt", "Trainers", 44, 44, 11, 16, -1, -1},
	{"school_kid", "School Kid", "Trainers", 38, 38, 48, 13, -1, -1},
	{"maniac", "PokéManiac", "Trainers", 39, 39, 25, 57, -1, -1},
	{"swimmer_m", "Swimmer ♂", "Trainers", 42, 42, 7, 35, -1, -1},
	{"swimmer_f", "Swimmer ♀", "Trainers", 43, 43, 66, 11, -1, -1},
	{"triathlete_m", "Triathlete ♂", "Trainers", 51, 51, 58, 32, -1, -1},
	{"triathlete_f", "Triathlete ♀", "Trainers", 52, 52, 59, 31, -1, -1},
	{"rich_boy", "Rich Boy", "Trainers", 15, 15, 23, 14, -1, -1},
	{"expert_m", "Expert ♂", "Trainers", 21, 21, 9, 37, -1, -1},
	{"expert_f", "Expert ♀", "Trainers", 22, 22, 24, 38, -1, -1},
	{"pokefan_m", "Pokéfan ♂", "Trainers", 25, 25, 51, 64, -1, -1},
	{"pokefan_f", "Pokéfan ♀", "Trainers", 18, 18, 52, 36, -1, -1},
}

func (s spriteSpec) ow(g Game) int {
	if g == Emerald {
		return s.owEm
	}
	return s.owRS
}

func (s spriteSpec) front(g Game) int {
	if g == Emerald {
		return s.frontEm
	}
	return s.frontRS
}

func (s spriteSpec) back(g Game) int {
	if g == Emerald {
		return s.backEm
	}
	return s.backRS
}

func findSprite(id string) (spriteSpec, bool) {
	for _, s := range spriteCatalog {
		if s.id == id {
			return s, true
		}
	}
	return spriteSpec{}, false
}

// SpritesFor returns the selectable character sprites available in game.
func SpritesFor(game Game) []SpriteChoice {
	out := make([]SpriteChoice, 0, len(spriteCatalog))
	for _, s := range spriteCatalog {
		if s.ow(game) < 0 {
			continue
		}
		out = append(out, SpriteChoice{ID: s.id, Name: s.name, Category: s.cat})
	}
	return out
}

// ValidSprite reports whether id is selectable in game ("" is always valid: default Brendan/May).
func ValidSprite(game Game, id string) bool {
	if id == "" {
		return true
	}
	s, ok := findSprite(id)
	return ok && s.ow(game) >= 0
}

func romPtr(rom []byte, off int) (int, bool) {
	if off < 0 || off+4 > len(rom) {
		return 0, false
	}
	p := binary.LittleEndian.Uint32(rom[off:])
	if p < romBase || int(p-romBase) >= len(rom) {
		return 0, false
	}
	return int(p - romBase), true
}

func objGfxInfo(rom []byte, r ROM, gfxID int) (int, bool) {
	if r.objGfxPtrs == 0 || gfxID < 0 {
		return 0, false
	}
	return romPtr(rom, int(r.objGfxPtrs-romBase)+gfxID*4)
}

func objPalette(rom []byte, r ROM, tag uint16) (int, bool) {
	if r.objPals == 0 {
		return 0, false
	}
	off := int(r.objPals - romBase)
	for i := 0; i < 64 && off+i*8+8 <= len(rom); i++ {
		e := off + i*8
		t := binary.LittleEndian.Uint16(rom[e+4:])
		if t == 0xFFFF {
			break
		}
		if t == tag {
			return romPtr(rom, e)
		}
	}
	return 0, false
}

// SpriteSheet cuts a character's 9 walking frames (16x32 each, in a row) out of rom using
// gObjectEventGraphicsInfoPointers and sObjectEventSpritePalettes. Built in memory only.
func SpriteSheet(rom []byte, id string) (*image.Paletted, bool) {
	r, ok := Identify(rom)
	if !ok {
		return nil, false
	}
	spec, ok := findSprite(id)
	if !ok {
		return nil, false
	}
	gfxID := spec.ow(r.Game)
	if gfxID < 0 {
		return nil, false
	}
	info, ok := objGfxInfo(rom, r, gfxID)
	if !ok || info+0x24 > len(rom) {
		return nil, false
	}
	palTag := binary.LittleEndian.Uint16(rom[info+0x02:])
	palOff, ok := objPalette(rom, r, palTag)
	if !ok || palOff+32 > len(rom) {
		return nil, false
	}
	imgsOff, ok := romPtr(rom, info+0x1C)
	if !ok || imgsOff+walkFrames*8 > len(rom) {
		return nil, false
	}
	img := image.NewPaletted(image.Rect(0, 0, walkFrames*16, 32), palette16(rom[palOff:]))
	for f := range walkFrames {
		frameOff, ok := romPtr(rom, imgsOff+f*8)
		if !ok || frameOff+frameBytes > len(rom) {
			return nil, false
		}
		for t := range 8 {
			tile := rom[frameOff+t*32:]
			x0, y0 := f*16+t%2*8, t/2*8
			for i := range 32 {
				x, y := x0+i%4*2, y0+i/4
				img.SetColorIndex(x, y, tile[i]&0x0F)
				img.SetColorIndex(x+1, y, tile[i]>>4)
			}
		}
	}
	return img, true
}

// The player's own copies in free space. The rival's graphics infos (OBJ_EVENT_GFX_RIVAL_BRENDAN_NORMAL,
// _MAY_NORMAL) share the player's pic tables, and R/S rival battles read gTrainerFrontPicTable[0/1]:
// PatchSprite never writes those, it points the player's own references at these copies.
const (
	ownBrendan  = freeSprites         // 18 SpriteFrameImages for gfx 0: walk 0..8, run 9..17
	ownMay      = freeSprites + 0x90  // the same for gfx 89
	ownCardPics = freeSprites + 0x120 // R/S Trainer Card: gTrainerFrontPicTable[0..1]
	ownCardPals = freeSprites + 0x130 // R/S Trainer Card: gTrainerFrontPicPaletteTable[0..1]
	ownEnd      = freeSprites + 0x140
)

// PatchSprite patches rom in place so the player, and only the player, uses sprite id for:
//  1. Overworld walking & running (gObjectEventGraphicsInfo_BrendanNormal & _MayNormal: their
//     palette tags, and their pic tables repointed to copies in free space), and the naming screen's
//     player icon,
//  2. The trainer front pic: Trainer Card, Birch's intro (boy/girl and "are you ready?") and the
//     Hall of Fame; both genders show the sprite's pic. Emerald's PlayerGenderToFrontTrainerPicId
//     is left alone: it also draws link opponents (PvPOpponentSpriteWrites),
//  3. Battle back sprite (whenever the ROM has a matching back sprite for id; otherwise the
//     gender's own Brendan/May back pic stays).
//
// id "" (default Brendan/May) still repoints 1 to copies of the originals: a state taken with a
// custom sprite holds the copy's address in the player's sprite and must find frames there.
// Code changes are a few same-size immediates (playerPics), nothing moves, so existing save
// states stay compatible.
func PatchSprite(rom []byte, id string) bool {
	r, ok := Identify(rom)
	if !ok || int(ownEnd-romBase) > len(rom) {
		return false
	}
	spec := spriteSpec{owEm: -1, owRS: -1, frontEm: -1, frontRS: -1, backEm: -1, backRS: -1}
	if id != "" {
		if spec, ok = findSprite(id); !ok || spec.ow(r.Game) < 0 {
			return false
		}
	}

	// 1. Overworld walking + running, for both player slots (Brendan=0, May=89).
	for _, slot := range []struct {
		gfx int
		own uint32
	}{{0, ownBrendan}, {89, ownMay}} {
		dstInfo, ok := objGfxInfo(rom, r, slot.gfx)
		if !ok || dstInfo+0x24 > len(rom) {
			return false
		}
		srcGfx := spec.ow(r.Game)
		if srcGfx < 0 {
			srcGfx = slot.gfx
		}
		srcInfo, ok := objGfxInfo(rom, r, srcGfx)
		if !ok || srcInfo+0x24 > len(rom) {
			return false
		}
		srcImgs, ok := romPtr(rom, srcInfo+0x1C)
		if !ok || srcImgs+walkFrames*2*8 > len(rom) {
			return false
		}
		run := srcImgs + walkFrames*8 // a player's own running frames
		if srcGfx != 0 && srcGfx != 89 {
			run = srcImgs // an NPC has none: walk frames again, so Running Shoes never crash
		}
		own := int(slot.own - romBase)
		copy(rom[own:own+walkFrames*8], rom[srcImgs:srcImgs+walkFrames*8])
		copy(rom[own+walkFrames*8:own+walkFrames*2*8], rom[run:run+walkFrames*8])
		// Copy paletteTag (Emerald +0x02..+0x04; R/S paletteTag1+paletteTag2 +0x02..+0x06).
		copy(rom[dstInfo+0x02:dstInfo+0x06], rom[srcInfo+0x02:srcInfo+0x06])
		binary.LittleEndian.PutUint32(rom[dstInfo+0x1C:], slot.own)
	}
	// The naming screen's player icon asks for the rival's graphics id (same look, unpatched): ask for
	// the player's instead. The rival's own callers (link players) keep theirs.
	if n := r.namingIcon; n[0] != 0 {
		patchCode(rom, []codeSite{{n[0], thumbBL(n[0], n[1]), thumbBL(n[0], n[2])}})
	}
	// 2. GBA Trainer Card front portrait.
	if front := spec.front(r.Game); front >= 0 {
		if r.facilityClassPics != 0 && r.trainerCardPics != 0 {
			// Emerald's Trainer Card reads sTrainerPicFacilityClass[CARD_TYPE_EMERALD][gender],
			// while Link PvP opponents read gFacilityClassToPicIndex[60/63] directly via
			// PlayerGenderToFrontTrainerPicId. Redirect the Trainer Card to the unused FR/LG
			// facility slots (78/79) so Trainer Card portraits and PvP opponent sprites are
			// completely independent.
			cardBase := int(r.trainerCardPics - romBase)
			picBase := int(r.facilityClassPics - romBase)
			if cardBase+6 <= len(rom) && picBase+80 <= len(rom) {
				rom[cardBase+4] = 0x4E // FACILITY_CLASS_RED
				rom[cardBase+5] = 0x4F // FACILITY_CLASS_LEAF
				rom[picBase+0x4E] = byte(front)
				rom[picBase+0x4F] = byte(front)
				// Birch's intro and the Hall of Fame read the same slots instead of 60/63.
				pc := r.playerPics
				patchCode(rom, []codeSite{
					{pc[0], []byte{0x3C, 0x20}, []byte{0x4E, 0x20}}, // movs r0, #FACILITY_CLASS_BRENDAN
					{pc[1], []byte{0x3F, 0x20}, []byte{0x4F, 0x20}}, // movs r0, #FACILITY_CLASS_MAY
					{pc[2], []byte{0x3C, 0x30}, []byte{0x4E, 0x30}}, // adds r0, #FACILITY_CLASS_BRENDAN
					{pc[3], []byte{0x3F, 0x30}, []byte{0x4F, 0x30}}, // adds r0, #FACILITY_CLASS_MAY
				})
			}
		} else if r.trainerCardPool != 0 {
			// R/S: the Trainer Card reads gTrainerFrontPicTable[gender].data and the palette's
			// through LoadTrainerGfx_TrainerCard's literal pool; rival battles read the same
			// entries 0/1. Point that pool at private two-entry copies.
			pool := int(r.trainerCardPool - romBase)
			pics := int(r.trainerFrontPics - romBase)
			pals := int(r.trainerFrontPals - romBase)
			if binary.LittleEndian.Uint32(rom[pool:]) == r.trainerFrontPics &&
				binary.LittleEndian.Uint32(rom[pool+4:]) == r.trainerFrontPals {
				for g := range 2 {
					copy(rom[int(ownCardPics-romBase)+g*8:][:8], rom[pics+front*8:][:8])
					copy(rom[int(ownCardPals-romBase)+g*8:][:8], rom[pals+front*8:][:8])
				}
				binary.LittleEndian.PutUint32(rom[pool:], ownCardPics)
				binary.LittleEndian.PutUint32(rom[pool+4:], ownCardPals)
			}
			// Birch's intro and the Hall of Fame load gTrainerFrontPicTable[gender] by code: load
			// the sprite's pic there instead. The rival's battles never run this code.
			f, pc := byte(front), r.playerPics
			patchCode(rom, []codeSite{
				{pc[0], []byte{0x00, 0x20}, []byte{f, 0x20}},                   // movs r0, #0 (Brendan)
				{pc[1], []byte{0x01, 0x20}, []byte{f, 0x20}},                   // movs r0, #1 (May)
				{pc[2], []byte{0x00, 0x04, 0x00, 0x0C}, []byte{f, 0x20, 0, 0}}, // u16 trainerPicID = gender → movs r0, #front
			})
		}
	}

	// 3. Battle back sprite (only when the ROM has one for this character).
	if back := spec.back(r.Game); back >= 0 {
		pics := int(r.trainerBackPics - romBase)
		pals := int(r.trainerBackPals - romBase)
		coords := int(r.trainerBackCoords - romBase)
		for _, dst := range [2]int{0, 1} {
			copy(rom[pics+dst*8:pics+dst*8+6], rom[pics+back*8:pics+back*8+6])
			copy(rom[pals+dst*8:pals+dst*8+4], rom[pals+back*8:pals+back*8+4])
			copy(rom[coords+dst*4:coords+dst*4+4], rom[coords+back*4:coords+back*4+4])
			if r.trainerBackTemplates != 0 {
				tmpl := int(r.trainerBackTemplates - romBase)
				copy(rom[tmpl+dst*24:tmpl+dst*24+24], rom[tmpl+back*24:tmpl+back*24+24])
			}
			if r.trainerBackAnims != 0 {
				anims := int(r.trainerBackAnims - romBase)
				copy(rom[anims+dst*4:anims+dst*4+4], rom[anims+back*4:anims+back*4+4])
			}
		}
	}
	return true
}

// codeSite is a few bytes of code: written only while they still hold orig, so a wrong address
// (an unchecked revision) leaves the code alone instead of breaking it.
type codeSite struct {
	addr      uint32
	orig, new []byte
}

// thumbBL is the Thumb BL at from that calls to.
func thumbBL(from, to uint32) []byte {
	off := (to - from - 4) >> 1
	return []byte{byte(off >> 11), 0xF0 | byte(off>>19)&0x07, byte(off), 0xF8 | byte(off>>8)&0x07}
}

func patchCode(rom []byte, sites []codeSite) {
	for _, s := range sites {
		o := int(s.addr) - romBase
		if s.addr != 0 && o >= 0 && o+len(s.orig) <= len(rom) && bytes.Equal(rom[o:o+len(s.orig)], s.orig) {
			copy(rom[o:], s.new)
		}
	}
}

// PvPOpponentSpriteWrites returns the live ROM writes that set the Link PvP opponent's front
// trainer pic on Emerald (gFacilityClassToPicIndex[60/63]) to foeSprite, or restore default
// Brendan (71) / May (72) when foeSprite is empty or has no front pic.
func PvPOpponentSpriteWrites(r ROM, foeSprite string) []Write {
	if r.facilityClassPics == 0 {
		return nil
	}
	malePic, femalePic := byte(71), byte(72)
	if foeSprite != "" {
		if spec, ok := findSprite(foeSprite); ok {
			if front := spec.front(r.Game); front >= 0 {
				malePic, femalePic = byte(front), byte(front)
			}
		}
	}
	return []Write{
		{Addr: r.facilityClassPics + 0x3C, Data: []byte{malePic}},
		{Addr: r.facilityClassPics + 0x3F, Data: []byte{femalePic}},
	}
}

// ROMWrites is the writes that turn the live ROM old into new (same size): each run of differing
// bytes, at its ROM address. A running game then reads new: a sprite change without a restart.
func ROMWrites(old, new []byte) []Write {
	var ws []Write
	for i := 0; i < len(old) && i < len(new); i++ {
		if old[i] == new[i] {
			continue
		}
		j := i
		for j < len(old) && j < len(new) && old[j] != new[j] {
			j++
		}
		ws = append(ws, Write{Addr: romBase + uint32(i), Data: new[i:j]})
		i = j
	}
	return ws
}
