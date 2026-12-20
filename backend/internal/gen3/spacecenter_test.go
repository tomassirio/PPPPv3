package gen3

import (
	"bytes"
	"errors"
	"testing"
)

func TestPatchSpaceCenter(t *testing.T) {
	if err := PatchSpaceCenter(make([]byte, freeEnd-romBase)); !errors.Is(err, ErrNoSpaceCenterPatch) {
		t.Fatalf("blank ROM: %v", err)
	}
	for name, raw := range testROMs(t) {
		rom := bytes.Clone(raw)
		err := PatchSpaceCenter(rom)
		if r, _ := Identify(raw); r.Game != Emerald {
			if !errors.Is(err, ErrNoSpaceCenterPatch) {
				t.Errorf("%s: %v", name, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := rom[spaceCenterAt-romBase : spaceCenterAt-romBase+6]; !bytes.Equal(got, []byte{0x04, 0xC0, 0xFF, 0xFB, 0x08, 0x00}) {
			t.Errorf("%s: call is % x", name, got)
		}
		if got := rom[freeSpaceCenter-romBase : freeSpaceCenter-romBase+len(spaceCenterSub)]; !bytes.Equal(got, spaceCenterSub) {
			t.Errorf("%s: script is % x", name, got)
		}
		if PatchSpaceCenter(rom) == nil {
			t.Errorf("%s: patched twice", name)
		}
		// With every other patch, both sides' dialogue included.
		for _, side := range []string{"aqua", "magma"} {
			all := bytes.Clone(raw)
			for _, p := range []func([]byte) error{PatchRibbons, PatchQoL, PatchNicknames, PatchCatchBlock, PatchSpaceCenter,
				func(r []byte) error { return PatchTeamDialogues(r, side) }} {
				if err := p(all); err != nil {
					t.Fatalf("%s %s: %v", name, side, err)
				}
			}
		}
	}
}
