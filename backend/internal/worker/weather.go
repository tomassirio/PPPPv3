package worker

import (
	"encoding/binary"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// wrote is the turf weather a console last wrote, and on which map; the zero value is none.
type wrote struct {
	group, num int8
	w          uint8
}

// turfWant is the weather to write on the map s stands on, if any: turf weather (gen3.TurfWeather)
// where the saved weather is the map's own sunny or the turf weather we wrote there. Any other
// weather is the game's (a script, Emerald's post-game abnormal weather) and stays.
func turfWant(g gen3.Game, s gen3.Snapshot, looks map[string]string, mine wrote) (uint8, bool) {
	w, ok := gen3.TurfWeather(g, s.MapGroup, s.MapNum, looks)
	if !ok || s.Weather == w {
		return 0, false
	}
	if s.Weather != gen3.WeatherSunny && mine != (wrote{s.MapGroup, s.MapNum, s.Weather}) {
		return 0, false
	}
	return w, true
}

// turfWeather writes turf weather on the map s stands on when it is due, and says what it wrote
// (mine unchanged if nothing). The check on s is cheap; only a due write pauses the console, reads
// the game again and writes, all with no frame in between: Emerald moves SaveBlock1 at every battle
// start and map load, and the Pib may warp meanwhile.
//
// ponytail: the saved weather is SaveBlock1's, so an in-game save keeps the turf weather in the
// .sav until the next write (or the next map load) puts the map's own back.
// ponytail: battles start from the drawing state we write, so a held zone's battles open in rain or
// harsh sun (accepted). Put currWeather back to the map's own while gMain.inBattle if that must stop.
// ponytail: a write cannot play SetNextWeather's rain-stop sound: a tick that flips the zone the Pib
// stands in away from rain may leave the rain loop playing until the next map change.
// ponytail: mine lives in watchGame: a new worker forgets it, and a turf weather left in a state
// stays (not sunny, not ours) until the Pib changes map.
// ponytail: mine survives map changes, so Emerald's post-game abnormal drought (Routes 114, 115,
// 116, 118) on a map where we last wrote drought is taken for ours, and a later flip overwrites it.
// Rare and cosmetic; resetting mine on a map change fixes it, but then flips apply only on re-entry.
func (c *console) turfWeather(s gen3.Snapshot, looks map[string]string, mine wrote) wrote {
	g := c.cart.Game
	if _, due := turfWant(g, s, looks, mine); !due {
		return mine
	}
	c.hold(func() { // paused (nobody watches): the first read after Watch writes it
		s, ok := gen3.Read(g, c.peek)
		if !ok {
			return
		}
		w, due := turfWant(g, s, looks, mine)
		if !due {
			return
		}
		ws, ok := gen3.SetWeather(g, c.peek, w)
		if !ok {
			return // the game is changing weather itself: the next read tries again
		}
		c.poke(ws) // not answered: a lost one shows at the next read and is written again
		mine = wrote{s.MapGroup, s.MapNum, w}
	})
	return mine
}

// hold runs fn with the console paused, so fn's reads and writes see no frame in between, then
// resumes it; false, fn not run, while the console is paused (nobody watches) or down. One hold at
// a time (hmu): turf weather and gifts.
func (c *console) hold(fn func()) bool {
	c.hmu.Lock()
	defer c.hmu.Unlock()
	c.mu.Lock()
	if c.paused || c.conn == nil {
		c.mu.Unlock()
		return false
	}
	c.holding = true
	c.mu.Unlock()
	c.send(wire.Pause, nil) // the console answers Peeks in order, after it, with no frame run
	defer c.unhold()
	fn()
	return true
}

// poke sends writes as one Poke: the console applies them together, between two frames.
func (c *console) poke(ws []gen3.Write) {
	var p []byte
	for _, x := range ws {
		p = binary.LittleEndian.AppendUint32(p, x.Addr)
		p = binary.LittleEndian.AppendUint32(p, uint32(len(x.Data)))
		p = append(p, x.Data...)
	}
	c.send(wire.Poke, p)
}

// unhold ends a hold's pause: Resume, unless the lifecycle paused the console meanwhile. Sent
// under c.mu so a lifecycle Pause cannot land before it; the console runs no frame while paused, so
// it sends nothing that could block this write.
func (c *console) unhold() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.holding = false
	if !c.paused {
		c.sendLocked(wire.Resume, nil)
	}
}
