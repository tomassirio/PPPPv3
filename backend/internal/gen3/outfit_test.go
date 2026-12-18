package gen3

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestTeamOutfitFreeSpace(t *testing.T) {
	if outfitEnd > freeNuzlocke {
		t.Fatalf("PatchTeamOutfit ends at %#x, past freeNuzlocke (%#x)", outfitEnd, freeNuzlocke)
	}
}

func TestTeamOutfitROMs(t *testing.T) {
	le := binary.LittleEndian
	for name, raw := range testROMs(t) {
		r, _ := Identify(raw)
		t.Run(name, func(t *testing.T) {
			for _, side := range []string{"aqua", "magma"} {
				rom := bytes.Clone(raw)
				if !PatchSprite(rom, "") {
					t.Fatal("PatchSprite failed")
				}
				if !PatchTeamOutfit(rom, "", side) {
					t.Fatalf("PatchTeamOutfit(%s) failed", side)
				}

				// 1. Original Brendan & May palettes in ROM are untouched (rival/NPCs stay vanilla).
				bOrigOff, mOrigOff := int(r.brendanPal-romBase), int(r.mayPal-romBase)
				if !bytes.Equal(rom[bOrigOff:bOrigOff+32], raw[bOrigOff:bOrigOff+32]) {
					t.Errorf("%s: original brendanPal modified", side)
				}
				if !bytes.Equal(rom[mOrigOff:mOrigOff+32], raw[mOrigOff:mOrigOff+32]) {
					t.Errorf("%s: original mayPal modified", side)
				}

				// 2. Player avatar gfx IDs carry private tags; rival IDs keep vanilla 0x1100 / 0x1110.
				for _, g := range brendanAvatarGfx {
					info, _ := objGfxInfo(rom, r, g)
					if got := le.Uint16(rom[info+2:]); got != outfitBrendanTag {
						t.Errorf("%s: brendan gfx %d tag = %#x, want %#x", side, g, got, outfitBrendanTag)
					}
				}
				for _, g := range mayAvatarGfx {
					info, _ := objGfxInfo(rom, r, g)
					if got := le.Uint16(rom[info+2:]); got != outfitMayTag {
						t.Errorf("%s: may gfx %d tag = %#x, want %#x", side, g, got, outfitMayTag)
					}
				}
				for _, g := range []int{100, 101, 102, 103, 104} {
					info, _ := objGfxInfo(rom, r, g)
					if got := le.Uint16(rom[info+2:]); got != 0x1100 {
						t.Errorf("%s: rival brendan gfx %d tag = %#x, want 0x1100", side, g, got)
					}
				}
				for _, g := range []int{105, 106, 107, 108, 109} {
					info, _ := objGfxInfo(rom, r, g)
					if got := le.Uint16(rom[info+2:]); got != 0x1110 {
						t.Errorf("%s: rival may gfx %d tag = %#x, want 0x1110", side, g, got)
					}
				}

				// 3. Recolored overworld palettes change ONLY clothing indices 10..13; skin/hair/outline unchanged.
				for _, tc := range []struct {
					who        string
					orig, next int
				}{
					{"brendan", bOrigOff, int(outfitBrendanOW - romBase)},
					{"may", mOrigOff, int(outfitMayOW - romBase)},
				} {
					if !bytes.Equal(rom[tc.next:tc.next+20], raw[tc.orig:tc.orig+20]) ||
						!bytes.Equal(rom[tc.next+28:tc.next+32], raw[tc.orig+28:tc.orig+32]) {
						t.Errorf("%s %s: non-clothing palette indices changed", side, tc.who)
					}
					for i, want := range outfitColors[side] {
						if got := le.Uint16(rom[tc.next+(10+i)*2:]); got != want {
							t.Errorf("%s %s: index %d = %#x, want %#x", side, tc.who, 10+i, got, want)
						}
					}
				}

				// 4. Trainer Card & Battle Back LZ77 palettes decode cleanly with recolored indices 10..13.
				for _, addr := range []uint32{outfitBrendanFront, outfitMayFront, outfitBrendanBack, outfitMayBack} {
					dec, ok := lz77(rom[int(addr-romBase):])
					if !ok || len(dec) != 32 {
						t.Fatalf("%s: LZ77 palette at %#x failed to decode", side, addr)
					}
					for i, want := range outfitColors[side] {
						if got := le.Uint16(dec[(10+i)*2:]); got != want {
							t.Errorf("%s: LZ77 %#x index %d = %#x, want %#x", side, addr, 10+i, got, want)
						}
					}
				}

				// 5. SpriteSheet resolves the recolored palette cleanly.
				if _, ok := SpriteSheet(rom, "brendan"); !ok {
					t.Errorf("%s: SpriteSheet(brendan) failed on patched ROM", side)
				}
				if _, ok := SpriteSheet(rom, "may"); !ok {
					t.Errorf("%s: SpriteSheet(may) failed on patched ROM", side)
				}
			}

			// 6. Custom non-default sprites are untouched by PatchTeamOutfit.
			rom := bytes.Clone(raw)
			PatchSprite(rom, "steven")
			before := bytes.Clone(rom)
			if !PatchTeamOutfit(rom, "steven", "aqua") {
				t.Fatal("PatchTeamOutfit(steven) returned false")
			}
			if !bytes.Equal(rom, before) {
				t.Error("PatchTeamOutfit modified ROM for custom sprite steven")
			}
		})
	}
}
