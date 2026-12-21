package worker

import (
	"encoding/binary"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// brand is the Link Club the attendant welcomes players to.
const brand = "PPPPv3"

// Dig takes the Pib's player to the Cable Club counter for kind (trade, battle, multi, mix) in the
// Pokémon Center they would wake up in (gen3.CableClubSpot): a teleport warp now, then, once they
// land and stand free, a turn to face the attendant. ErrNotRunning, or ErrNotNow while a script, a
// battle or a menu holds them.
func (f *Fleet) Dig(pib int64, kind string, sprites []string) error {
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
	f.linkSprites(pib, sprites)
	go f.faceCounter(pib, to, kind, there)
	return nil
}

// faceCounter, once the player stands free on to (the warp lands them facing down), turns them to
// the attendant, who welcomes them and takes them straight to kind's save and link (gen3.TalkWrites:
// no menus), and answers what the game still asks. It gives up after 30 s (they walked off, or a dialogue
// never ended): the player talks to her themselves.
func (f *Fleet) faceCounter(pib int64, to gen3.Spot, kind string, landed bool) {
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
		w, ok = gen3.ReadWhere(r, c.peek) // never c.hold: the cable is in, and a paused console stalls it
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
			ws, ok := gen3.TalkWrites(c.cart.ROM, c.peek, kind, brand)
			if !ok {
				return nil, ErrNotNow
			}
			return ws, nil
		}) != nil {
			continue
		}
		// Her welcome, the game's own save ("Would you like to save the game?") and the leader's "A
		// Button: Confirm" all take A: press it while she holds them at the counter, until the link
		// room's warp takes them (or a free player means it ended: a cancel, an error).
		for range 90 {
			time.Sleep(time.Second)
			if w, ok = gen3.ReadWhere(r, c.peek); !ok || w.Free {
				return
			}
			if w.Group != to.Group || w.Num != to.Num {
				if kind == "trade" {
					c.healOnReturn(r, to)
				}
				return
			}
			c.tap(wire.Buttons["a"])
		}
		return
	}
}

// healOnReturn heals the party once the player is back on the 2F from the Trade Center: a 1-for-1
// trade may have brought a fainted Pokémon as their only one. It peeks without holding while the
// link runs (a paused console stalls the cable) and gives up after an hour.
func (c *console) healOnReturn(r gen3.ROM, to gen3.Spot) {
	for range 3600 {
		time.Sleep(time.Second)
		select {
		case <-c.stop:
			return
		default:
		}
		w, ok := gen3.ReadWhere(r, c.peek)
		if !ok || !w.Free || w.Group != to.Group || w.Num != to.Num {
			continue
		}
		c.hold(func() {
			if ws, ok := gen3.HealWrites(r.Game, c.peek); ok {
				c.poke(ws)
			}
		})
		return
	}
}

// linkSprites writes every player's sprite into the link room's table (gen3.LinkSpriteWrites) in
// the live ROM and in the console's copy, which a crash restart boots.
func (f *Fleet) linkSprites(pib int64, sprites []string) {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return
	}
	ws := gen3.LinkSpriteWrites(c.cart.ROM, sprites)
	for _, w := range ws {
		copy(c.cart.ROM[w.Addr-0x08000000:], w.Data) // ponytail: in place and unlocked, as Recart
	}
	c.poke(ws)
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
