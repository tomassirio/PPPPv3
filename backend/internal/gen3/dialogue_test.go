package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

func TestPatchTeamDialoguesRefuses(t *testing.T) {
	rom := make([]byte, freeEnd-romBase)
	copy(rom[0xAC:], "AXVE")
	rom[0xBC] = 2
	if err := PatchTeamDialogues(rom, "magma"); !errors.Is(err, ErrNoDialoguePatch) {
		t.Fatalf("Ruby for Magma: got %v, want ErrNoDialoguePatch", err)
	}
	if err := PatchTeamDialogues(rom, "aqua"); err == nil || errors.Is(err, ErrNoDialoguePatch) {
		t.Fatalf("blank Ruby ROM: got %v, want a prefix mismatch", err)
	}
}

// TestPatchTeamDialoguesROMs: every side's table applies to its real cartridge, alone and with every
// other patch in either order, and each rewritten line reads back where the scripts point.
func TestPatchTeamDialoguesROMs(t *testing.T) {
	sides := map[string][]string{"AXVE2": {"aqua"}, "AXPE2": {"magma"}, "BPEE0": {"aqua", "magma"}}
	for name, raw := range testROMs(t) {
		r, _ := Identify(raw)
		rev := string(raw[0xAC:0xB0]) + string('0'+raw[0xBC])
		for _, side := range sides[rev] {
			t.Run(name+"/"+side, func(t *testing.T) {
				key := rev
				if rev == "BPEE0" {
					key += ":" + side
				}
				if len(dialogueTables[key]) == 0 {
					t.Skip("no table for " + key)
				}
				rom := bytes.Clone(raw)
				if err := PatchTeamDialogues(rom, side); err != nil {
					t.Fatal(err)
				}
				for _, e := range dialogueTables[key] {
					at, _ := parseHexU32(e.Addr)
					for _, ref := range e.Refs { // a relocated line: every pointer moved with it
						ra, _ := parseHexU32(ref)
						at = binary.LittleEndian.Uint32(rom[ra-romBase:])
					}
					want, _ := encodeDialogueText(wrapDialogue(e.Text, dialogueLineMax))
					if got := rom[at-romBase : int(at-romBase)+len(want)]; !bytes.Equal(got, want) {
						t.Fatalf("%s: reads back %x, want %x", e.Addr, got, want)
					}
				}
				if err := PatchTeamDialogues(rom, side); err == nil {
					t.Fatal("patched twice")
				}
				for _, first := range []bool{true, false} {
					all := bytes.Clone(raw)
					if first {
						if err := PatchTeamDialogues(all, side); err != nil {
							t.Fatal(err)
						}
					}
					PatchSprite(all, SpritesFor(r.Game)[0].ID)
					PatchTeamOutfit(all, SpritesFor(r.Game)[0].ID, side)
					for _, p := range []func([]byte) error{PatchRibbons, PatchQoL, PatchNicknames, PatchCatchBlock} {
						if err := p(all); err != nil {
							t.Fatalf("dialogue first %v: %v", first, err)
						}
					}
					if !first {
						if err := PatchTeamDialogues(all, side); err != nil {
							t.Fatalf("dialogue last: %v", err)
						}
					}
				}
			})
		}
	}
}
