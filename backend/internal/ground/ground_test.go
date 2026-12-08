package ground

import (
	"sync"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// outbox records what ground sends, by Pib.
type outbox struct {
	mu  sync.Mutex
	got map[int64][]Here
}

func newOutbox() *outbox { return &outbox{got: map[int64][]Here{}} }

func (o *outbox) send(pib int64, v any) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.got[pib] = append(o.got[pib], v.(Here))
}

func (o *outbox) last(t *testing.T, pib int64) Here {
	t.Helper()
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(o.got[pib]) == 0 {
		t.Fatalf("nothing sent to %d", pib)
	}
	return o.got[pib][len(o.got[pib])-1]
}

func (o *outbox) reset() {
	o.mu.Lock()
	defer o.mu.Unlock()
	clear(o.got)
}

var route101 = gen3.Where{Group: 0, Num: 16, X: 5, Y: 7, OW: true, Free: true, Gait: gen3.GaitWalk}

func TestGhosts(t *testing.T) {
	o := newOutbox()
	s := New(o.send, nil)
	now := time.Now()
	s.move(9, route101, now) // never opened /play: ignored
	if len(o.got) != 0 {
		t.Fatalf("sent %v", o.got)
	}
	s.Playing(1, Who{"ANA", "magma", gen3.Ruby})
	s.Playing(2, Who{"JO", "aqua", gen3.Emerald})
	s.Playing(3, Who{"LU", "aqua", gen3.Sapphire})

	s.move(1, route101, now)
	if h := o.last(t, 1); h.T != "here" || h.Map != "MAP_ROUTE101" || len(h.Pibs) != 0 || h.You != (You{5, 7, true, true}) {
		t.Fatalf("alone: %+v", h)
	}
	jo := route101
	jo.X, jo.Gender = 6, 1
	s.move(2, jo, now) // Emerald's Route 101 is the same map
	if h := o.last(t, 1); len(h.Pibs) != 1 || h.Pibs[0] != (Ghost{2, "JO", "aqua", gen3.Emerald, "may", 6, 7}) {
		t.Fatalf("ANA sees %+v", h.Pibs)
	}
	if h := o.last(t, 2); len(h.Pibs) != 1 || h.Pibs[0] != (Ghost{1, "ANA", "magma", gen3.Ruby, "brendan", 5, 7}) || h.You.X != 6 {
		t.Fatalf("JO gets %+v", h)
	}

	// Route 103 differs between the families: Sapphire's and Emerald's are two maps.
	o.reset()
	s.move(3, gen3.Where{Num: 18, X: 1, Y: 1, OW: true}, now)
	jo.Num = 18
	s.move(2, jo, now)
	if h := o.last(t, 2); h.Map != "MAP_ROUTE103@E" || len(h.Pibs) != 0 {
		t.Fatalf("JO on Emerald's Route 103: %+v", h)
	}
	if h := o.last(t, 3); h.Map != "MAP_ROUTE103" || len(h.Pibs) != 0 {
		t.Fatalf("LU on Sapphire's Route 103: %+v", h)
	}
	if h := o.last(t, 1); len(h.Pibs) != 0 {
		t.Fatalf("JO left Route 101 but ANA still sees %+v", h.Pibs)
	}

	// A link room has no key: nobody there, not even yourself.
	o.reset()
	s.move(3, gen3.Where{Group: 25, Num: 25, OW: true}, now) // Sapphire's Trade Center
	if h := o.last(t, 3); h.Map != "" || len(h.Pibs) != 0 {
		t.Fatalf("link room: %+v", h)
	}

	if h, ok := s.Here(1); !ok || h.Map != "MAP_ROUTE101" || h.You.X != 5 {
		t.Fatalf("Here(1) = %+v %v", h, ok)
	}
	if _, ok := s.Here(99); ok {
		t.Fatal("Here of a Pib with no position")
	}
}

// Move keeps the tile, map and gait before the last change of tile: footprints (plan 5) read it.
func TestPreviousTile(t *testing.T) {
	s := New(newOutbox().send, nil)
	now := time.Now()
	s.Playing(1, Who{"ANA", "magma", gen3.Ruby})
	s.move(1, route101, now)
	held := route101
	held.Free = false
	s.move(1, held, now) // same tile: not a step
	sp := s.at[1]
	if sp.prevKey != "" || sp.prev != (gen3.Where{}) {
		t.Fatalf("no step yet, prev %q %+v", sp.prevKey, sp.prev)
	}
	ran := route101
	ran.X, ran.Gait = 6, gen3.GaitRun
	s.move(1, ran, now)
	if sp.prevKey != "MAP_ROUTE101" || sp.prev.X != 5 || sp.prev.Gait != gen3.GaitWalk || sp.w.Gait != gen3.GaitRun {
		t.Fatalf("after a step: prev %q %+v, now %+v", sp.prevKey, sp.prev, sp.w)
	}
}

func TestStale(t *testing.T) {
	o := newOutbox()
	s := New(o.send, nil)
	now := time.Now()
	s.Playing(1, Who{"ANA", "magma", gen3.Ruby})
	s.Playing(2, Who{"JO", "aqua", gen3.Ruby})
	s.move(1, route101, now.Add(-stale-time.Second)) // no viewer since: off the map
	s.move(2, route101, now)
	o.reset()
	s.sweep(now)
	if h := o.last(t, 2); len(h.Pibs) != 0 {
		t.Fatalf("JO still sees %+v", h.Pibs)
	}
	if h := o.last(t, 1); h.T != "here" || h.Pibs == nil || len(h.Pibs) != 0 {
		t.Fatalf("ANA, dropped, gets %+v", h)
	}
	if _, ok := s.Here(1); ok {
		t.Fatal("ANA still has a position")
	}
}

// The worker's heartbeat (the same Where again) refreshes seen and pushes nothing.
func TestHeartbeat(t *testing.T) {
	o := newOutbox()
	s := New(o.send, nil)
	now := time.Now()
	s.Playing(1, Who{"ANA", "magma", gen3.Ruby})
	s.move(1, route101, now)
	o.reset()
	s.move(1, route101, now.Add(10*time.Second))
	if len(o.got) != 0 {
		t.Fatalf("heartbeat sent %v", o.got)
	}
	if !s.at[1].seen.Equal(now.Add(10 * time.Second)) {
		t.Fatal("heartbeat did not refresh seen")
	}
}
