package ground

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// next is the next part c gets, or fails after a second.
func next(t *testing.T, c <-chan any) any {
	t.Helper()
	select {
	case v := <-c:
		return v
	case <-time.After(time.Second):
		t.Fatal("no part")
		return nil
	}
}

// TestWatchParts: a spectator gets the watched Pib's "here" at once and every part ground sends
// them after, shared with the Pib's own tabs; a spy's copy of the notes leaves out the team notes.
func TestWatchParts(t *testing.T) {
	o := newOutbox()
	s := New(func(pib int64, v any) {
		if h, ok := v.(Here); ok {
			o.send(pib, h)
		}
	}, nil)
	var entered atomic.Int32
	s.OnEnter(func(int64, string) { entered.Add(1) })
	s.Playing(1, Who{Handle: "ANA", Side: "magma", Game: gen3.Emerald})
	s.Playing(2, Who{Handle: "JO", Side: "aqua", Game: gen3.Emerald})
	now := time.Now()
	s.move(1, route101, now)

	mate, stopMate := s.Watch(1, false)
	spy, stopSpy := s.Watch(1, true)
	for _, c := range []<-chan any{mate, spy} {
		if h, ok := next(t, c).(Here); !ok || h.Map != "MAP_ROUTE101" || h.You.X != 5 {
			t.Fatalf("first part: %+v", h)
		}
	}
	jo := route101
	jo.X = 7
	s.move(2, jo, now) // JO walks onto ANA's map: ANA's here (and her spectators') shows the ghost
	h := next(t, mate).(Here)
	if len(h.Pibs) != 1 || h.Pibs[0].Handle != "JO" {
		t.Fatalf("spectator's here: %+v", h)
	}
	if mine := o.last(t, 1); len(mine.Pibs) != 1 {
		t.Fatalf("the Pib's own here: %+v", mine)
	}
	next(t, spy)

	s.send(1, NotesHere{T: "ground", Map: "MAP_ROUTE101", Notes: []Note{{ID: 1, Scope: "public"}, {ID: 2, Scope: "team", Side: "magma"}}})
	if n := next(t, mate).(NotesHere); len(n.Notes) != 2 {
		t.Fatalf("a teammate's notes: %+v", n)
	}
	if n := next(t, spy).(NotesHere); len(n.Notes) != 1 || n.Notes[0].ID != 1 {
		t.Fatalf("a spy's notes: %+v", n)
	}
	s.send(2, NotesHere{T: "ground"}) // another Pib's parts never reach ANA's spectators
	stopMate()
	stopSpy()
	s.send(1, NotesHere{T: "ground"}) // stopped: nothing queued, nothing blocks
	select {
	case v := <-mate:
		t.Fatalf("after stop: %+v", v)
	case v := <-spy:
		t.Fatalf("after stop: %+v", v)
	default:
	}
	time.Sleep(10 * time.Millisecond) // Watch's OnEnter runs in its own goroutine
	if entered.Load() < 3 {           // the first move, then once per Watch
		t.Fatalf("Watch did not send the map's parts again: %d", entered.Load())
	}
}
