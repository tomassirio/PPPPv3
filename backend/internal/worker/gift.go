package worker

import (
	"bytes"
	"errors"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

var (
	// ErrNotNow: the console is paused (nobody watches) or its player is not free on the overworld
	// (a battle, a menu, a script, the PC itself): the gift waits for a later report.
	ErrNotNow    = errors.New("not now: the player is not free on the overworld")
	ErrPCFull    = gen3.ErrPCFull
	ErrBoxesFull = gen3.ErrBoxesFull
)

// Gift puts qty of item into the PC of the Pib's running console (gen3.PCItems), while the player
// stands free on the overworld; ErrNotRunning, ErrNotNow or ErrPCFull otherwise. The item lives in
// RAM until the game saves; the console's states keep it meanwhile.
func (f *Fleet) Gift(pib int64, item, qty uint16) error {
	return f.give(pib, items(item, qty))
}

// GiftMon puts a new Pokémon, National Dex number dex at level, into the first empty slot of the PC
// boxes of the Pib's running console (gen3.BoxMon), the same way: ErrNotRunning, ErrNotNow or
// ErrBoxesFull otherwise.
func (f *Fleet) GiftMon(pib int64, dex uint16, level uint8) error {
	return f.give(pib, mon(dex, level))
}

// build is the writes of one gift, made inside the hold.
type build func(gen3.ROM, *console) ([]gen3.Write, error)

func items(item, qty uint16) build {
	return func(r gen3.ROM, c *console) ([]gen3.Write, error) { return gen3.PCItems(r.Game, c.peek, item, qty) }
}

func mon(dex uint16, level uint8) build {
	return func(_ gen3.ROM, c *console) ([]gen3.Write, error) { return gen3.BoxMon(c.cart.ROM, c.peek, dex, level) }
}

func (f *Fleet) give(pib int64, b build) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	return c.give(b)
}

// give reads, writes and reads the write back in one hold: Emerald moves its blocks at map loads and
// battle starts, and a Poke is not answered, so the read back is the proof it landed.
func (c *console) give(build build) error {
	r, known := gen3.Identify(c.cart.ROM)
	if !known {
		return ErrNotNow
	}
	err := ErrNotNow
	c.hold(func() {
		if w, ok := gen3.ReadWhere(r, c.peek); !ok || !w.Free {
			return
		}
		ws, werr := build(r, c)
		if werr != nil {
			if errors.Is(werr, ErrPCFull) || errors.Is(werr, ErrBoxesFull) || errors.Is(werr, gen3.ErrNoMon) || errors.Is(werr, gen3.ErrNoLiving) {
				err = werr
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

// Named is a nickname for the Pokémon Key, in the games' character set (gen3.EncodeName).
type Named struct {
	Key  gen3.Key
	Name []byte
}

// Nuzlocke does the Nuzlocke rules' writes in the Pib's running console, while the player stands free
// on the overworld: each name (gen3.Nickname; a Pokémon gone already is skipped), then every Pokémon
// in gone out of the party and the boxes and an empty party refilled from the boxes (gen3.Tidy).
// moved is how many came up from the boxes. ErrNotRunning or ErrNotNow otherwise.
func (f *Fleet) Nuzlocke(pib int64, gone []gen3.Key, names []Named) (moved int, err error) {
	for _, n := range names {
		err := f.give(pib, func(r gen3.ROM, c *console) ([]gen3.Write, error) {
			return gen3.Nickname(r.Game, c.peek, n.Key, n.Name)
		})
		if err != nil && !errors.Is(err, gen3.ErrNoMon) {
			return 0, err
		}
	}
	err = f.give(pib, func(_ gen3.ROM, c *console) ([]gen3.Write, error) {
		ws, n, err := gen3.Tidy(c.cart.ROM, c.peek, gone)
		moved = n
		return ws, err
	})
	if err != nil {
		moved = 0
	}
	return moved, err
}
