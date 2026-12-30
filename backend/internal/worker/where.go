package worker

import (
	"slices"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

const (
	whereEvery = 250 * time.Millisecond // a walking step takes ~267 ms: about one read a tile
	whereBeat  = 10 * time.Second       // sent anyway this often: the brain drops a Pib after 30 s of nothing
)

// whereState is what watchWhere keeps between reads.
type whereState struct {
	last  gen3.Where
	at    time.Time // when last was sent
	seen  bool      // the overworld ran since the console came up: before it, memory holds no player
	learn gen3.MoveLearn
	party []gen3.Mon
	foes  gen3.BattleVitals
}

// watchWhere reads where the player stands every whereEvery while someone watches, for the ghosts
// on other Pibs' screens (Fleet.OnWhere), live move-learning prompts (Fleet.OnLearn), the party and
// the battle's HP. A
// revision gen3 does not know sends nothing.
//
// ponytail: six to eight Peeks every 250 ms per watched console, sharing pmu with watchGame; measure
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
		if c.f.OnWhere == nil && c.f.OnLearn == nil {
			continue
		}
		c.mu.Lock()
		up, watched := c.conn != nil, len(c.viewers) > 0
		c.mu.Unlock()
		if !up {
			if st.learn.On && c.f.OnLearn != nil {
				c.f.OnLearn(c.cart.PibID, c.cart.RunID, gen3.MoveLearn{})
			}
			st = whereState{} // a restarted console boots again: wait for its overworld
			continue
		}
		if watched {
			c.watchVitals(r, &st)
			if c.f.OnWhere != nil {
				c.reportWhere(r, &st)
			}
			if c.f.OnLearn != nil {
				c.reportLearn(r, &st)
			}
		}
	}
}

// watchVitals wakes watchGame when the party or a battler's HP or status changed since the last look (a
// hit, a heal, a faint), so the player's page shows it within whereEvery, not readEvery.
func (c *console) watchVitals(r gen3.ROM, st *whereState) {
	party, ok := gen3.ReadLiveParty(r.Game, c.peek)
	if !ok {
		return
	}
	foes, _ := gen3.ReadBattleVitals(r.Game, c.peek)
	if slices.Equal(party, st.party) && foes == st.foes {
		return
	}
	first := st.party == nil
	st.party, st.foes = party, foes
	if first {
		return // watchGame's own baseline
	}
	select {
	case c.wake <- struct{}{}:
	default: // already woken
	}
}

// reportWhere reads once and reports a change, or the same again after whereBeat.
func (c *console) reportWhere(r gen3.ROM, st *whereState) {
	w, ok := gen3.ReadWhere(r, c.peek)
	if !ok {
		return
	}
	st.seen = st.seen || w.OW
	w = w.WithBuddy(r.Game, st.last, c.peek)
	if !st.seen || (w == st.last && time.Since(st.at) < whereBeat) {
		return
	}
	c.f.OnWhere(c.cart.PibID, c.cart.RunID, w)
	st.last, st.at = w, time.Now()
}

// reportLearn reads the live move-learning screen and reports changes (including On: false).
func (c *console) reportLearn(r gen3.ROM, st *whereState) {
	ml, ok := gen3.ReadMoveLearn(r.Game, c.peek)
	if !ok || ml == st.learn {
		return
	}
	st.learn = ml
	c.f.OnLearn(c.cart.PibID, c.cart.RunID, ml)
}
