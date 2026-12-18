package gen3

import (
	"bytes"
	"errors"
	"testing"
)

func TestPatchQoLRefuses(t *testing.T) {
	if err := PatchQoL(make([]byte, 0x40)); !errors.Is(err, ErrNoQoLPatch) {
		t.Fatalf("short ROM: got %v, want ErrNoQoLPatch", err)
	}
	rom := make([]byte, freeEnd-romBase)
	copy(rom[0xAC:], "BPEE")
	rom[0xBC] = 0
	if err := PatchQoL(rom); err == nil || errors.Is(err, ErrNoQoLPatch) {
		t.Fatalf("blank Emerald ROM: got %v, want byte mismatch error", err)
	}
}

func TestPatchQoLROMs(t *testing.T) {
	for name, raw := range testROMs(t) {
		r, _ := Identify(raw)
		t.Run(name, func(t *testing.T) {
			patched := bytes.Clone(raw)
			if err := PatchQoL(patched); err != nil {
				t.Fatalf("PatchQoL: %v", err)
			}
			// Applying a second time must fail loudly (original bytes verified).
			if err := PatchQoL(bytes.Clone(patched)); err == nil {
				t.Fatal("PatchQoL succeeded twice on the same ROM")
			}
			// Composes cleanly with every other ROM patch in both orders.
			for _, order := range []string{"qol-first", "qol-last"} {
				all := bytes.Clone(raw)
				steps := []struct {
					name string
					fn   func() error
				}{
					{"ribbons", func() error { return PatchRibbons(all) }},
					{"sprite", func() error {
						if !PatchSprite(all, SpritesFor(r.Game)[0].ID) {
							return errors.New("PatchSprite refused")
						}
						return nil
					}},
					{"outfit", func() error {
						PatchTeamOutfit(all, SpritesFor(r.Game)[0].ID, "magma")
						return nil
					}},
					{"nicknames", func() error { return PatchNicknames(all) }},
					{"catchblock", func() error { return PatchCatchBlock(all) }},
				}
				qol := struct {
					name string
					fn   func() error
				}{"qol", func() error { return PatchQoL(all) }}
				if order == "qol-first" {
					steps = append([]struct {
						name string
						fn   func() error
					}{qol}, steps...)
				} else {
					steps = append(steps, qol)
				}
				for _, s := range steps {
					if err := s.fn(); err != nil {
						t.Fatalf("%s (%s): %v", order, s.name, err)
					}
				}
			}
		})
	}
}
