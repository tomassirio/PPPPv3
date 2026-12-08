package worker

import (
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// replayWait is how long a console has to build a GIF (a few hundred ms on a Pi).
const replayWait = 10 * time.Second

// blackedOut is whether a report's events hold a blackout.
func blackedOut(ev []gen3.Event) bool {
	for _, e := range ev {
		if e.Kind == "blackout" {
			return true
		}
	}
	return false
}

// replay asks the console for its last 5 s as a GIF and hands it to Fleet.OnReplay. Only while
// watched (spec: no viewer, no GIF); nothing on a timeout or an empty answer. One at a time.
func (c *console) replay() {
	c.mu.Lock()
	watched := len(c.viewers) > 0
	c.mu.Unlock()
	if c.f.OnReplay == nil || !watched {
		return
	}
	c.rmu.Lock()
	defer c.rmu.Unlock()
	select { // a late answer to an earlier ask is stale
	case <-c.replays:
	default:
	}
	c.send(wire.Replay, nil)
	select {
	case b := <-c.replays:
		if len(b) > 0 {
			c.f.OnReplay(c.cart.PibID, b)
		}
	case <-time.After(replayWait):
	case <-c.stop:
	}
}
