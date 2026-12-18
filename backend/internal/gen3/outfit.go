package gen3

import "encoding/binary"

// Team outfit recoloring for default Brendan & May: recolors only the clothing/trim palette indices
// (10–11 trim, 12–13 main outfit) in overworld, Trainer Card front portrait, and battle back sprite
// while leaving skin (1–4), hair/pants (5–8), silver (9), white (14), and outline (15) untouched.
//
// All new palettes and the relocated sObjectEventSpritePalettes table live in freeSprites after
// PatchSprite's ownEnd (0x08FFF140..0x08FFF3A0 < freeNuzlocke 0x08FFF800), using private palette
// tags (0x11F0/0x11F1) on the player's own avatar graphics infos so the rival and all NPCs keep
// their vanilla colors.
const (
	outfitBrendanOW    = ownEnd               // 32 B: recolored Brendan overworld palette
	outfitMayOW        = outfitBrendanOW + 32 // 32 B: recolored May overworld palette
	outfitBrendanFront = outfitMayOW + 32     // 40 B: LZ77 recolored Brendan Trainer Card palette
	outfitMayFront     = outfitBrendanFront + 40
	outfitBrendanBack  = outfitMayFront + 40 // 40 B: LZ77 recolored Brendan battle back palette
	outfitMayBack      = outfitBrendanBack + 40
	outfitObjPals      = outfitMayBack + 40 // up to 48 × 8 B = 384 B: relocated sObjectEventSpritePalettes
	outfitEnd          = outfitObjPals + 48*8

	outfitBrendanTag uint16 = 0x11F0
	outfitMayTag     uint16 = 0x11F1
)

// Player-only overworld avatar graphics IDs (Normal, Mach Bike, Surfing, Field Move, Acro Bike,
// Underwater, Fishing, Watering). Rival IDs (100–109, 216–217) are intentionally excluded.
var (
	brendanAvatarGfx = []int{0, 1, 2, 3, 63, 137, 191, 193}
	mayAvatarGfx     = []int{89, 90, 91, 92, 93, 138, 192, 194}
)

func packBGR555(r, g, b uint16) uint16 { return (r & 31) | ((g & 31) << 5) | ((b & 31) << 10) }

// outfitColors maps side ("magma" | "aqua") to the 4 BGR555 clothing entries [10, 11, 12, 13]:
// trim highlight, trim shade, main outfit bright, main outfit dark.
var outfitColors = map[string][4]uint16{
	"aqua": {
		packBGR555(19, 29, 31), // 10: ice-cyan trim highlight
		packBGR555(9, 19, 24),  // 11: slate-cyan trim shade
		packBGR555(7, 22, 31),  // 12: bright Team Aqua ocean blue
		packBGR555(2, 12, 23),  // 13: deep Team Aqua sapphire blue
	},
	"magma": {
		packBGR555(31, 24, 11), // 10: molten gold trim highlight
		packBGR555(23, 15, 5),  // 11: ember bronze trim shade
		packBGR555(29, 8, 5),   // 12: bold Team Magma crimson
		packBGR555(19, 3, 3),   // 13: deep volcanic maroon
	},
}

func recolorOutfit(src []byte, side string) ([]byte, bool) {
	cols, ok := outfitColors[side]
	if !ok || len(src) < 32 {
		return nil, false
	}
	out := make([]byte, 32)
	copy(out, src[:32])
	for i, c := range cols {
		binary.LittleEndian.PutUint16(out[(10+i)*2:], c)
	}
	return out, true
}

// PatchTeamOutfit recolors default Brendan/May's clothing (indices 10–13) to side ("magma" or
// "aqua") across overworld sprites, Trainer Card front portrait, and battle back sprite, without
// altering the rival or any NPCs. Run after PatchSprite. For non-default custom sprites or unknown
// sides, it is a no-op and returns true.
func PatchTeamOutfit(rom []byte, sprite, side string) bool {
	if sprite != "" && sprite != "brendan" && sprite != "may" {
		return true
	}
	if _, ok := outfitColors[side]; !ok {
		return true
	}
	r, ok := Identify(rom)
	if !ok || int(outfitEnd-romBase) > len(rom) {
		return false
	}
	le := binary.LittleEndian

	// 1. Overworld: write recolored Brendan & May 32-byte palettes into freeSprites.
	bPalOff, mPalOff := int(r.brendanPal-romBase), int(r.mayPal-romBase)
	if bPalOff < 0 || bPalOff+32 > len(rom) || mPalOff < 0 || mPalOff+32 > len(rom) {
		return false
	}
	bOW, _ := recolorOutfit(rom[bPalOff:bPalOff+32], side)
	mOW, _ := recolorOutfit(rom[mPalOff:mPalOff+32], side)
	copy(rom[int(outfitBrendanOW-romBase):], bOW)
	copy(rom[int(outfitMayOW-romBase):], mOW)

	// Relocate sObjectEventSpritePalettes into freeSprites with the two new player-only tags.
	if !relocateObjPals(rom, r) {
		return false
	}

	// Point the player's avatar graphics infos at the new tags (never rival IDs 100–109).
	setTag := func(gfxID int, tag uint16) {
		if info, ok := objGfxInfo(rom, r, gfxID); ok && info+4 <= len(rom) {
			le.PutUint16(rom[info+2:], tag)
		}
	}
	switch sprite {
	case "brendan":
		for _, g := range brendanAvatarGfx {
			setTag(g, outfitBrendanTag)
		}
		setTag(89, outfitBrendanTag)
	case "may":
		for _, g := range mayAvatarGfx {
			setTag(g, outfitMayTag)
		}
		setTag(0, outfitMayTag)
	default: // "": boy plays Brendan, girl plays May
		for _, g := range brendanAvatarGfx {
			setTag(g, outfitBrendanTag)
		}
		for _, g := range mayAvatarGfx {
			setTag(g, outfitMayTag)
		}
	}

	// 2. Trainer Card front portrait (and Birch intro / Hall of Fame).
	frontIdx := [2]int{0, 1}
	if r.Game == Emerald {
		frontIdx = [2]int{71, 72}
	}
	frontPalTable := int(r.trainerFrontPals - romBase)
	if frontPalTable >= 0 && frontPalTable+(frontIdx[1]+1)*8 <= len(rom) {
		bFront, okB := recolorLZ77Pal(rom, frontPalTable+frontIdx[0]*8, side)
		mFront, okM := recolorLZ77Pal(rom, frontPalTable+frontIdx[1]*8, side)
		if okB && okM {
			copy(rom[int(outfitBrendanFront-romBase):], bFront)
			copy(rom[int(outfitMayFront-romBase):], mFront)
			wantPic := frontIdx
			wantPal := [2]uint32{outfitBrendanFront, outfitMayFront}
			if sprite == "brendan" {
				wantPic = [2]int{frontIdx[0], frontIdx[0]}
				wantPal = [2]uint32{outfitBrendanFront, outfitBrendanFront}
			} else if sprite == "may" {
				wantPic = [2]int{frontIdx[1], frontIdx[1]}
				wantPal = [2]uint32{outfitMayFront, outfitMayFront}
			}
			patchOutfitFront(rom, r, wantPic, wantPal)
		}
	}

	// 3. Battle back sprite (player-only slots 0 and 1).
	backPalTable := int(r.trainerBackPals - romBase)
	if backPalTable >= 0 && backPalTable+16 <= len(rom) {
		bBack, okB := recolorLZ77Pal(rom, backPalTable+0, side)
		mBack, okM := recolorLZ77Pal(rom, backPalTable+8, side)
		if okB && okM {
			copy(rom[int(outfitBrendanBack-romBase):], bBack)
			copy(rom[int(outfitMayBack-romBase):], mBack)
			bPtr, mPtr := uint32(outfitBrendanBack), uint32(outfitMayBack)
			if sprite == "brendan" {
				mPtr = bPtr
			} else if sprite == "may" {
				bPtr = mPtr
			}
			le.PutUint32(rom[backPalTable+0:], bPtr)
			le.PutUint32(rom[backPalTable+8:], mPtr)
		}
	}
	return true
}

func recolorLZ77Pal(rom []byte, tableEntryOff int, side string) ([]byte, bool) {
	palOff, ok := romPtr(rom, tableEntryOff)
	if !ok {
		return nil, false
	}
	raw, ok := lz77(rom[palOff:])
	if !ok || len(raw) < 32 {
		return nil, false
	}
	recolored, ok := recolorOutfit(raw[:32], side)
	if !ok {
		return nil, false
	}
	enc := lz77Literal(recolored)
	if len(enc) != 40 {
		return nil, false
	}
	return enc, true
}

func relocateObjPals(rom []byte, r ROM) bool {
	if r.objPals == 0 {
		return false
	}
	le := binary.LittleEndian
	src := int(r.objPals - romBase)
	if src < 0 || src+8 > len(rom) {
		return false
	}
	// Count null-terminated entries (27 on R/S, 35 on Emerald).
	n := 0
	for n < 45 && src+(n+1)*8 <= len(rom) {
		if le.Uint32(rom[src+n*8:]) == 0 {
			break
		}
		n++
	}
	if n == 0 || n >= 45 {
		return false
	}
	dst := int(outfitObjPals - romBase)
	copy(rom[dst:dst+n*8], rom[src:src+n*8])
	// Append Brendan & May team-outfit entries + null terminator.
	le.PutUint32(rom[dst+n*8:], outfitBrendanOW)
	le.PutUint16(rom[dst+n*8+4:], outfitBrendanTag)
	le.PutUint16(rom[dst+n*8+6:], 0)
	le.PutUint32(rom[dst+(n+1)*8:], outfitMayOW)
	le.PutUint16(rom[dst+(n+1)*8+4:], outfitMayTag)
	le.PutUint16(rom[dst+(n+1)*8+6:], 0)
	le.PutUint32(rom[dst+(n+2)*8:], 0)
	le.PutUint32(rom[dst+(n+2)*8+4:], 0)

	// Repoint every 4-byte-aligned ROM literal pool reference to r.objPals.
	refs := 0
	for off := 0; off+4 <= int(freeRibbons-romBase); off += 4 {
		if le.Uint32(rom[off:]) == r.objPals {
			le.PutUint32(rom[off:], outfitObjPals)
			refs++
		}
	}
	return refs > 0
}

func patchOutfitFront(rom []byte, r ROM, wantPic [2]int, wantPal [2]uint32) {
	le := binary.LittleEndian
	pics := int(r.trainerFrontPics - romBase)
	pals := int(r.trainerFrontPals - romBase)
	if r.facilityClassPics != 0 && r.trainerCardPics != 0 {
		// Emerald: redirect Trainer Card + Birch intro + Hall of Fame to unused FR/LG slots
		// 0x4E / 0x4F (front pics 89 / 90), leaving slots 71/72 untouched for rival & Link PvP.
		cardBase := int(r.trainerCardPics - romBase)
		picBase := int(r.facilityClassPics - romBase)
		if cardBase+6 > len(rom) || picBase+0x50 > len(rom) || pics+91*8 > len(rom) || pals+91*8 > len(rom) {
			return
		}
		rom[cardBase+4] = 0x4E
		rom[cardBase+5] = 0x4F
		rom[picBase+0x4E] = 89
		rom[picBase+0x4F] = 90
		for g, slot := range [2]int{89, 90} {
			copy(rom[pics+slot*8:][:8], rom[pics+wantPic[g]*8:][:8])
			copy(rom[pals+slot*8:][:8], rom[pals+wantPic[g]*8:][:8])
			le.PutUint32(rom[pals+slot*8:], wantPal[g])
		}
		pc := r.playerPics
		patchCode(rom, []codeSite{
			{pc[0], []byte{0x3C, 0x20}, []byte{0x4E, 0x20}},
			{pc[1], []byte{0x3F, 0x20}, []byte{0x4F, 0x20}},
			{pc[2], []byte{0x3C, 0x30}, []byte{0x4E, 0x30}},
			{pc[3], []byte{0x3F, 0x30}, []byte{0x4F, 0x30}},
		})
		return
	}
	if r.trainerCardPool != 0 {
		// R/S: redirect LoadTrainerGfx_TrainerCard's literal pool to private two-entry copies.
		pool := int(r.trainerCardPool - romBase)
		if pool+8 > len(rom) {
			return
		}
		curPics, curPals := le.Uint32(rom[pool:]), le.Uint32(rom[pool+4:])
		if (curPics == r.trainerFrontPics && curPals == r.trainerFrontPals) ||
			(curPics == ownCardPics && curPals == ownCardPals) {
			for g := range 2 {
				copy(rom[int(ownCardPics-romBase)+g*8:][:8], rom[pics+wantPic[g]*8:][:8])
				copy(rom[int(ownCardPals-romBase)+g*8:][:8], rom[pals+wantPic[g]*8:][:8])
				le.PutUint32(rom[int(ownCardPals-romBase)+g*8:], wantPal[g])
			}
			le.PutUint32(rom[pool:], ownCardPics)
			le.PutUint32(rom[pool+4:], ownCardPals)
		}
	}
}
