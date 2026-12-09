package worker

import (
	"bytes"
	"errors"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

var (
	// ErrNotNow: the console is paused (nobody watches) or its player is not free on the overworld
	// (a battle, a menu, a script, the PC itself): the gift waits for a later report.
	ErrNotNow = errors.New("not now: the player is not free on the overworld")
	ErrPCFull = gen3.ErrPCFull
)

// Gift puts qty of item into the PC of the Pib's running console (gen3.PCItems), while the player
// stands free on the overworld; ErrNotRunning, ErrNotNow or ErrPCFull otherwise. The item lives in
// RAM until the game saves; the console's states keep it meanwhile.
func (f *Fleet) Gift(pib int64, item, qty uint16) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	return c.gift(item, qty)
}

// gift reads, writes and reads the write back in one hold: Emerald moves SaveBlock1 at map loads and
// battle starts, and a Poke is not answered, so the read back is the proof it landed.
func (c *console) gift(item, qty uint16) error {
	r, known := gen3.Identify(c.cart.ROM)
	if !known {
		return ErrNotNow
	}
	err := ErrNotNow
	c.hold(func() {
		if w, ok := gen3.ReadWhere(r, c.peek); !ok || !w.Free {
			return
		}
		ws, werr := gen3.PCItems(r.Game, c.peek, item, qty)
		if werr != nil {
			if errors.Is(werr, ErrPCFull) {
				err = ErrPCFull
			}
			return
		}
		c.poke(ws)
		for _, w := range ws {
			if !bytes.Equal(c.peek(w.Addr, uint32(len(w.Data))), w.Data) {
				return // lost on the way (a console restarting): the next report tries again
			}
		}
		err = nil
	})
	return err
}
