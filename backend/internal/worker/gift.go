package worker

import (
	"bytes"
	"encoding/binary"
	"errors"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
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

// GiftHMDitto puts a Nuzlocke run's Lv. 1 Shiny HM Ditto into PC Box 1 of the Pib's running console
// (gen3.HMDitto), while the player stands free on the overworld: ErrNotRunning, ErrNotNow or
// ErrBoxesFull otherwise. Idempotent if the HM Ditto is already present.
func (f *Fleet) GiftHMDitto(pib int64) error {
	err := f.give(pib, func(_ gen3.ROM, c *console) ([]gen3.Write, error) {
		return gen3.HMDitto(c.cart.ROM, c.peek)
	})
	if err == nil {
		f.reportSoon(pib)
	}
	return err
}

// GiftVet puts a veteran's Pokémon into the first empty slot of the PC boxes of the Pib's running
// console (gen3.VetMon), as GiftMon does: ErrNotRunning, ErrNotNow or ErrBoxesFull otherwise.
func (f *Fleet) GiftVet(pib int64, m gen3.Foreign) error {
	err := f.give(pib, func(_ gen3.ROM, c *console) ([]gen3.Write, error) { return gen3.VetMon(c.cart.ROM, c.peek, m) })
	if err == nil {
		f.reportSoon(pib) // the site sees it in the PC at once
	}
	return err
}

// GiftDex marks a veteran Pokédex seen and caught in the Pib's running console and unlocks the
// National Pokédex (gen3.DexImport), as Gift does: ErrNotRunning or ErrNotNow otherwise.
func (f *Fleet) GiftDex(pib int64, seen, caught []byte) error {
	err := f.give(pib, func(_ gen3.ROM, c *console) ([]gen3.Write, error) {
		return gen3.DexImport(c.cart.ROM, c.peek, seen, caught)
	})
	if err == nil {
		f.reportSoon(pib)
	}
	return err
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
			if errors.Is(werr, ErrPCFull) || errors.Is(werr, ErrBoxesFull) || errors.Is(werr, gen3.ErrNoLiving) {
				err = werr
			}
			return
		}
		if len(ws) > 0 {
			c.poke(ws)
		}
		for _, w := range ws {
			if !bytes.Equal(c.peek(w.Addr, uint32(len(w.Data))), w.Data) {
				return // lost on the way (a console restarting): the next report tries again
			}
		}
		err = nil
	})
	return err
}

// Nuzlocke does the Nuzlocke rules' writes in the Pib's running console, while the player stands free
// on the overworld: every Pokémon in gone out of the party and the boxes and an empty party refilled
// from the boxes (gen3.Tidy).
// moved is how many came up from the boxes. ErrNotRunning or ErrNotNow otherwise.
func (f *Fleet) Nuzlocke(pib int64, gone []gen3.Key) (moved int, err error) {
	err = f.give(pib, func(_ gen3.ROM, c *console) ([]gen3.Write, error) {
		ws, n, err := gen3.Tidy(c.cart.ROM, c.peek, gone)
		moved = n
		return ws, err
	})
	if err != nil {
		moved = 0
	} else {
		f.reportSoon(pib) // the site's party card follows at once
	}
	return moved, err
}

// CatchBlock keeps the Nuzlocke catch block (gen3.CatchBlockWrite: the used areas, the area
// encounter's personality) in the Pib's running console: written now and again at every read, so a
// boot, a resumed state or a soft reset (each puts that RAM back to zero or older) has it within a
// second. A plain RAM write the game only reads when a ball is used, so no hold and no free overworld.
// Kept over the console's restarts on this worker; ErrNotRunning when it runs elsewhere or nowhere.
func (f *Fleet) CatchBlock(pib int64, used []uint8, allow uint32) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	w := gen3.CatchBlockWrite(used, allow)
	c.mu.Lock()
	c.block = &w
	c.mu.Unlock()
	c.poke([]gen3.Write{w})
	return nil
}

// Switch sends the party's Pokémon pid out in the battle of the Pib's running console, by the game's own menus
// (gen3.Switcher, in the console): ErrNotRunning, or ErrNotNow when the player has no such choice right now.
func (f *Fleet) Switch(pib int64, pid uint32) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	c.mu.Lock()
	paused := c.paused
	if !paused {
		c.pressed = time.Now() // it is the player's doing: active, and worth a state
	}
	c.mu.Unlock()
	if paused || !gen3.CanSwitch(c.cart.Game, c.peek, pid) {
		return ErrNotNow
	}
	c.send(wire.Switch, binary.LittleEndian.AppendUint32(nil, pid))
	return nil
}

// reportSoon makes the console's next read report progress whatever changed.
func (f *Fleet) reportSoon(pib int64) {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c != nil {
		c.mu.Lock()
		c.reportNow = true
		c.mu.Unlock()
	}
}
