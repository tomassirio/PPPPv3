package gen3

import (
	"bytes"
	"errors"
	"testing"
)

// The real ROMs are patched in emu/nickname_test.go; here: the encoders, and that an unknown or
// wrong ROM is refused and left alone.
func TestPatchNicknamesRefuses(t *testing.T) {
	if got := thumbBL(0x0802BD58, 0x080744D0); !bytes.Equal(got, []byte{0x48, 0xF0, 0xBA, 0xFB}) { // Ruby 1.2's own bl
		t.Fatalf("bl % X", got)
	}
	if got := thumbB(0x0802BCE4, 0x0802BEDA); got != 0xE0F9 {
		t.Fatalf("b %04X", got)
	}
	if err := PatchNicknames(make([]byte, 0x100)); !errors.Is(err, ErrNoNickPatch) {
		t.Fatalf("unknown ROM: %v", err)
	}
	rom := make([]byte, 16<<20) // Emerald's header, none of its code
	copy(rom[0xAC:], "BPEE")
	orig := bytes.Clone(rom)
	if err := PatchNicknames(rom); err == nil || errors.Is(err, ErrNoNickPatch) {
		t.Fatalf("wrong code: %v", err)
	}
	if !bytes.Equal(rom, orig) {
		t.Fatal("a refused patch changed the ROM")
	}
}
