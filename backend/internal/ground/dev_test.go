package ground

import (
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

func TestBots(t *testing.T) {
	o := newOutbox()
	s := New(o.send, nil)
	s.Playing(1, Who{Handle: "ANA", Side: "magma", Game: gen3.Ruby})
	s.move(1, route101, time.Now())
	if _, err := s.AddBot(Bot{Game: "gold", Gender: "may", Side: "aqua"}); err == nil {
		t.Fatal("a bot of no Gen 3 game")
	}
	if _, err := s.AddBot(Bot{Game: gen3.Ruby, Gender: "may", Side: "aqua", Gait: "fly"}); err == nil {
		t.Fatal("a bot with no such gait")
	}
	id, err := s.AddBot(Bot{Game: gen3.Emerald, Gender: "may", Side: "aqua", Num: 16, X: 6, Y: 7, Walk: true})
	if err != nil || id >= 0 {
		t.Fatalf("AddBot = %d, %v", id, err)
	}
	want := Ghost{Pib: id, Handle: "emerald walk", Side: "aqua", Game: gen3.Emerald, Gender: "may", X: 6, Y: 7, Free: true}
	if h := o.last(t, 1); len(h.Pibs) != 1 || h.Pibs[0] != want {
		t.Fatalf("ANA sees %+v, want %+v", h.Pibs, want)
	}
	time.Sleep(600 * time.Millisecond) // one walk step
	if h := o.last(t, 1); len(h.Pibs) != 1 || h.Pibs[0].X != 7 || h.Pibs[0].Y != 7 {
		t.Fatalf("after a step ANA sees %+v", h.Pibs)
	}
	s.ClearBots()
	if h := o.last(t, 1); len(h.Pibs) != 0 {
		t.Fatalf("cleared, ANA still sees %+v", h.Pibs)
	}
	time.Sleep(600 * time.Millisecond)
	if h := o.last(t, 1); len(h.Pibs) != 0 {
		t.Fatalf("a cleared bot came back: %+v", h.Pibs)
	}
}
