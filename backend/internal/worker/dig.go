package worker

import (
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Dig takes the Pib's player to the Cable Club counter for kind (trade, battle, multi, mix) in the
// Pokémon Center they would wake up in (gen3.CableClubSpot): a teleport warp now, then, once they
// land and stand free, a turn to face the attendant. ErrNotRunning, or ErrNotNow while a script, a
// battle or a menu holds them.
func (f *Fleet) Dig(pib int64, kind string) error {
	var to gen3.Spot
	err := f.give(pib, func(r gen3.ROM, c *console) ([]gen3.Write, error) {
		spot, ok := gen3.CableClubSpot(r.Game, c.peek, kind)
		if !ok {
			return nil, ErrNotNow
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
	go f.faceCounter(pib, to)
	return nil
}

// faceCounter turns the player up once they stand free on to: the warp lands them facing down. It
// gives up after 30 s (they walked off, or a dialogue never ended), and the player turns themselves.
func (f *Fleet) faceCounter(pib int64, to gen3.Spot) {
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
		if !ok || !w.Free || w.Group != to.Group || w.Num != to.Num {
			continue // still spinning, or the 2F's own scripts hold them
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
			return
		}
	}
}
