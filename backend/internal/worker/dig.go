package worker

import (
	"encoding/binary"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// Dig takes the Pib's player to the Cable Club counter for kind (trade, battle, multi, mix) in the
// Pokémon Center they would wake up in (gen3.CableClubSpot): a teleport warp now, then, once they
// land and stand free, a turn to face the attendant. ErrNotRunning, or ErrNotNow while a script, a
// battle or a menu holds them.
func (f *Fleet) Dig(pib int64, kind string) error {
	var to gen3.Spot
	there := false // already on the tile (a cable plugged again): no warp, only the turn and A
	err := f.give(pib, func(r gen3.ROM, c *console) ([]gen3.Write, error) {
		spot, ok := gen3.CableClubSpot(r.Game, c.peek, kind)
		if !ok {
			return nil, ErrNotNow
		}
		if w, _ := gen3.ReadWhere(r, c.peek); w.Group == spot.Group && w.Num == spot.Num && w.X == spot.X && w.Y == spot.Y {
			to, there = spot, true
			return nil, nil
		}
		ws, ok := gen3.DigWrites(r.Game, c.peek, spot)
		if !ok {
			return nil, ErrNotNow
		}
		to = spot
		return ws, nil
	})
	if err != nil {
		return err
	}
	go f.faceCounter(pib, to, there)
	return nil
}

// faceCounter turns the player up once they stand free on to (the warp lands them facing down), then
// presses A for them: the attendant starts at once. It
// gives up after 30 s (they walked off, or a dialogue never ended), and the player turns themselves.
func (f *Fleet) faceCounter(pib int64, to gen3.Spot, landed bool) {
	for range 120 {
		time.Sleep(250 * time.Millisecond)
		f.mu.Lock()
		c := f.consoles[pib]
		f.mu.Unlock()
		if c == nil {
			return
		}
		r, _ := gen3.Identify(c.cart.ROM)
		var w gen3.Where
		var ok bool
		c.hold(func() { w, ok = gen3.ReadWhere(r, c.peek) })
		if !ok || !w.Free {
			landed = true // the warp runs (or the 2F's own scripts hold them): free next is after it
			continue
		}
		if !landed || w.Group != to.Group || w.Num != to.Num {
			continue // the warp is still to come: the script ended, the fade has not begun
		}
		if w.X != to.X || w.Y != to.Y {
			return // they walked off
		}
		if f.give(pib, func(r gen3.ROM, c *console) ([]gen3.Write, error) {
			ws, ok := gen3.FaceUpWrites(r.Game, c.peek)
			if !ok {
				return nil, ErrNotNow
			}
			return ws, nil
		}) == nil {
			// Then A, so the attendant starts talking: once the turn is done, again if she didn't.
			for range 3 {
				time.Sleep(time.Second)
				c.hold(func() { w, ok = gen3.ReadWhere(r, c.peek) })
				if !ok || !w.Free {
					return
				}
				c.tap(wire.Buttons["a"])
			}
			return
		}
	}
}

// tap presses bit for a few frames on top of whatever the player holds.
func (c *console) tap(bit uint16) {
	c.mu.Lock()
	keys := c.keys | bit
	c.mu.Unlock()
	c.send(wire.Keys, binary.LittleEndian.AppendUint16(nil, keys))
	time.Sleep(100 * time.Millisecond)
	c.mu.Lock()
	keys = c.keys
	c.mu.Unlock()
	c.send(wire.Keys, binary.LittleEndian.AppendUint16(nil, keys))
}
