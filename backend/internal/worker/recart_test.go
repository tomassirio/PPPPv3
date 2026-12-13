package worker

import (
	"bytes"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// TestRecart: a sprite change reaches the running console's live ROM in place, through the admin
// op the brain sends, with no restart: the console's memory then holds a fresh patch's bytes.
func TestRecart(t *testing.T) {
	f, cart := setup(t)
	raw := cart.ROM
	patch := func(id string) Cart {
		c := cart
		c.ROM = bytes.Clone(raw)
		if !gen3.PatchSprite(c.ROM, id) {
			t.Skip("not a supported cartridge")
		}
		return c
	}
	def, maxie := patch(""), patch("maxie")
	v := f.Watch(def)
	waitFor(t, v, wire.Video)
	c := f.consoles[cart.PibID]
	ws := gen3.ROMWrites(def.ROM, maxie.ROM)
	if len(ws) == 0 {
		t.Fatal("Maxie's patch is the default's")
	}
	if ans := f.admin(cart.PibID, AdminAsk{Op: "recart", Cart: &maxie}); ans.Err != "" {
		t.Fatal(ans.Err)
	}
	if f.consoles[cart.PibID] != c {
		t.Fatal("the console was replaced")
	}
	for _, w := range ws {
		if got := c.peek(w.Addr, uint32(len(w.Data))); !bytes.Equal(got, w.Data) {
			t.Fatalf("%#x is % x in the live ROM, want % x", w.Addr, got, w.Data)
		}
	}
	if !bytes.Equal(c.cart.ROM, maxie.ROM) {
		t.Fatal("a restart would not boot Maxie")
	}
}
