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
	s.Playing(1, Who{Handle: "ANA", Side: "magma", Game: gen3.Ruby})
	s.Playing(2, Who{Handle: "JO", Side: "aqua", Game: gen3.Emerald})
	s.Playing(3, Who{Handle: "LU", Side: "aqua", Game: gen3.Sapphire})

	s.move(1, route101, now)
	if h := o.last(t, 1); h.T != "here" || h.Map != "MAP_ROUTE101" || len(h.Pibs) != 0 || h.You != (You{X: 5, Y: 7, OW: true, Free: true, Group: 0, Num: 16, Game: gen3.Ruby, Sprite: "brendan"}) {
		t.Fatalf("alone: %+v", h)
	}
	jo := route101
	jo.X, jo.Gender = 6, 1
	s.move(2, jo, now) // Emerald's Route 101 is the same map
	if h := o.last(t, 1); len(h.Pibs) != 1 || h.Pibs[0] != (Ghost{Pib: 2, Handle: "JO", Side: "aqua", Game: gen3.Emerald, Gender: "may", X: 6, Y: 7, Free: true}) {
		t.Fatalf("ANA sees %+v", h.Pibs)
	}
	if h := o.last(t, 2); len(h.Pibs) != 1 || h.Pibs[0] != (Ghost{Pib: 1, Handle: "ANA", Side: "magma", Game: gen3.Ruby, Gender: "brendan", X: 5, Y: 7, Free: true}) || h.You.X != 6 {
		t.Fatalf("JO gets %+v", h)
	}
	s.SetSprite(2, "steven")
	if h := o.last(t, 1); len(h.Pibs) != 1 || h.Pibs[0].Sprite != "steven" {
		t.Fatalf("SetSprite did not push to ANA: %+v", h.Pibs)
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
	s.Playing(1, Who{Handle: "ANA", Side: "magma", Game: gen3.Ruby})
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
	s.Playing(1, Who{Handle: "ANA", Side: "magma", Game: gen3.Ruby})
	s.Playing(2, Who{Handle: "JO", Side: "aqua", Game: gen3.Ruby})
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
	s.Playing(1, Who{Handle: "ANA", Side: "magma", Game: gen3.Ruby})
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

func TestOnEnter(t *testing.T) {
	s := New(func(int64, any) {}, nil)
	got := make(chan string, 8)
	s.OnEnter(func(pib int64, key string) { got <- key })
	next := func() string {
		select {
		case k := <-got:
			return k
		case <-time.After(200 * time.Millisecond):
			return "nothing"
		}
	}
	now := time.Now()
	s.Playing(1, Who{Handle: "ANA", Side: "magma", Game: gen3.Ruby})
	s.move(1, route101, now)
	if k := next(); k != "MAP_ROUTE101" {
		t.Fatalf("first position: %s", k)
	}
	step := route101
	step.X++
	s.move(1, step, now)
	if k := next(); k != "nothing" {
		t.Fatalf("a step on the same map: %s", k)
	}
	s.Playing(1, Who{Handle: "ANA", Side: "aqua", Game: gen3.Ruby})
	if k := next(); k != "MAP_ROUTE101" {
		t.Fatalf("a new side: %s", k)
	}
	s.move(1, gen3.Where{Num: 17, OW: true}, now) // Route 102
	if k := next(); k != "MAP_ROUTE102" {
		t.Fatalf("a new map: %s", k)
	}
	s.Entered(1, "")
	if k := next(); k != "nothing" {
		t.Fatalf("a map with no key: %s", k)
	}
}

func TestStanding(t *testing.T) {
	s := New(func(int64, any) {}, nil)
	now := time.Now()
	if _, ok := s.Standing(1); ok {
		t.Fatal("standing before any position")
	}
	ana := Who{Handle: "ANA", Side: "magma", Game: gen3.Ruby}
	s.Playing(1, ana)
	s.move(1, route101, now)
	if sp, ok := s.Standing(1); !ok || sp != (Spot{Map: "MAP_ROUTE101", Group: 0, Num: 16, X: 5, Y: 7, Who: ana}) {
		t.Fatalf("free on Route 101: %+v %v", sp, ok)
	}
	if w, ok := s.WhoIs(1); !ok || w != ana {
		t.Fatalf("who: %+v", w)
	}
	if on := s.On("MAP_ROUTE101"); len(on) != 1 || on[1] != ana {
		t.Fatalf("on Route 101: %v", on)
	}
	for _, w := range []gen3.Where{
		{Num: 16, X: 5, Y: 7, OW: true},               // a text box: not free
		{Num: 16, X: 5, Y: 7, Free: true},             // a battle: not the overworld
		{Group: 99, X: 5, Y: 7, OW: true, Free: true}, // a map with no key
	} {
		s.move(1, w, now)
		if _, ok := s.Standing(1); ok {
			t.Errorf("standing at %+v", w)
		}
	}
	if on := s.On(""); len(on) != 0 {
		t.Fatalf("on no map: %v", on)
	}
}

// A ghost's Pokémon is on the tile they stepped off; not out before a step, after a warp or on a new map.
func TestBuddy(t *testing.T) {
	o := newOutbox()
	s := New(o.send, nil)
	now := time.Now()
	s.Playing(1, Who{Handle: "ANA", Side: "magma", Game: gen3.Ruby})
	s.Playing(2, Who{Handle: "JO", Side: "aqua", Game: gen3.Ruby})
	s.move(1, route101, now)
	jo := route101
	jo.Buddy, jo.Friendship, jo.Facing = 258, 90, 4
	for i, c := range []struct {
		dx, dy int16
		num    int8
		buddy  uint16
		want   *Buddy
	}{
		{0, 0, 16, 258, nil},
		{1, 0, 16, 258, &Buddy{258, false, 5, 7}},
		{0, 2, 16, 258, &Buddy{258, false, 6, 8}}, // two tiles in a read: right behind
		{0, 0, 16, 0, nil},                        // on a bike
		{0, 0, 16, 258, &Buddy{258, false, 6, 8}},
		{9, 9, 16, 258, nil}, // a warp
		{0, 1, 17, 258, nil}, // a new map
	} {
		jo.X, jo.Y, jo.Num, jo.Buddy = jo.X+c.dx, jo.Y+c.dy, c.num, c.buddy
		here := route101
		here.Num = c.num
		s.move(1, here, now)
		s.move(2, jo, now)
		got := o.last(t, 1).Pibs[0].Buddy
		if (got == nil) != (c.want == nil) || got != nil && *got != *c.want {
			t.Fatalf("step %d: %+v, want %+v", i, got, c.want)
		}
	}
	if you := o.last(t, 2).You; you.Buddy != 258 || you.Friendship != 90 || you.Facing != 4 {
		t.Fatalf("you: %+v", you)
	}
}
