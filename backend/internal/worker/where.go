package worker

import (
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

const (
	whereEvery = 250 * time.Millisecond // a walking step takes ~267 ms: about one read a tile
	whereBeat  = 10 * time.Second       // sent anyway this often: the brain drops a Pib after 30 s of nothing
)

// whereState is what watchWhere keeps between reads.
type whereState struct {
	last gen3.Where
	at   time.Time // when last was sent
	seen bool      // the overworld ran since the console came up: before it, memory holds no player
}

// watchWhere reads where the player stands every whereEvery while someone watches, for the ghosts
// on other Pibs' screens (Fleet.OnWhere). A revision gen3 does not know sends nothing.
//
// ponytail: four or five Peeks every 250 ms per watched console, sharing pmu with watchGame; measure
// on a Pi (plan Task 15) before raising the rate.
func (c *console) watchWhere() {
	r, known := gen3.Identify(c.cart.ROM)
	if !known {
		return
	}
	tick := time.NewTicker(whereEvery)
	defer tick.Stop()
	var st whereState
	for {
		select {
		case <-c.stop:
			return
		case <-tick.C:
		}
		if c.f.OnWhere == nil {
			continue
		}
		c.mu.Lock()
		up, watched := c.conn != nil, len(c.viewers) > 0
		c.mu.Unlock()
		if !up {
			st = whereState{} // a restarted console boots again: wait for its overworld
			continue
		}
		if watched {
			c.reportWhere(r, &st)
		}
	}
}

// reportWhere reads once and reports a change, or the same again after whereBeat.
func (c *console) reportWhere(r gen3.ROM, st *whereState) {
	w, ok := gen3.ReadWhere(r, c.peek)
	if !ok {
		return
	}
	st.seen = st.seen || w.OW
	if !st.seen || (w == st.last && time.Since(st.at) < whereBeat) {
		return
	}
	c.f.OnWhere(c.cart.PibID, c.cart.RunID, w)
	st.last, st.at = w, time.Now()
}
