package gen3

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// TestPatchLinkSpritesROMs patches each mapped ROM once (the site jumps to the hook, which goes back
// with the game's own callback), refuses an already-patched one, changes nothing else, and fills the
// table with this game's graphics ids.
func TestPatchLinkSpritesROMs(t *testing.T) {
	for name, raw := range testROMs(t) {
		t.Run(name, func(t *testing.T) {
			rom := append([]byte(nil), raw...)
			err := PatchLinkSprites(rom)
			code := string(raw[0xAC:0xB0]) + string(rune('0'+raw[0xBC]))
			site, mapped := linkSpriteSites[code]
			if !mapped {
				if err != ErrNoLinkSpritePatch || LinkSpriteWrites(rom, []string{"wally"}) != nil {
					t.Fatalf("unmapped %s: %v", code, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if PatchLinkSprites(rom) == nil {
				t.Fatal("patched twice")
			}
			at := site - romBase
			if got, want := binary.LittleEndian.Uint32(rom[at+4:]), uint32(freeLinkSprites+0x10)|1; got != want {
				t.Errorf("site jumps to %#x, want %#x", got, want)
			}
			lit := (site+8)&^3 + uint32(raw[at+4])*4 - romBase
			hook := freeLinkSprites + 0x2C - romBase // the hook's second and third literals
			if got, want := binary.LittleEndian.Uint32(rom[hook:]), binary.LittleEndian.Uint32(raw[lit:]); got != want {
				t.Errorf("hook's callback %#x, want the site's %#x", got, want)
			}
			if got, want := binary.LittleEndian.Uint32(rom[hook+4:]), (site+8)|1; got != want {
				t.Errorf("hook returns to %#x, want %#x", got, want)
			}

			ws := LinkSpriteWrites(rom, []string{"wally", "", "may", "red"})
			r, _ := Identify(rom)
			want := []byte{135, 0xFF, 0xFF, 230} // Emerald: Red is in the game
			if r.Game != Emerald {
				want[3] = 0xFF // R/S have no Red
			}
			if len(ws) != 1 || ws[0].Addr != freeLinkSprites || !bytes.Equal(ws[0].Data, want) {
				t.Fatalf("writes %+v, want %x", ws, want)
			}

			copy(rom[at:at+8], raw[at:at+8])
			copy(rom[freeLinkSprites-romBase:freeLinkSpritesEnd-romBase], raw[freeLinkSprites-romBase:])
			if !bytes.Equal(rom, raw) {
				t.Fatal("bytes changed outside the site and the free space")
			}
		})
	}
}
