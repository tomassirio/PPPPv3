package worker

import (
	"bytes"
	"net"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// replay asks a watched console on a pipe for its GIF and hands it on with the Pib.
func TestReplay(t *testing.T) {
	ours, theirs := net.Pipe()
	defer ours.Close()
	var got [][]byte
	f := &Fleet{OnReplay: func(pib int64, gif []byte) {
		if pib != 3 {
			t.Errorf("pib %d", pib)
		}
		got = append(got, gif)
	}}
	con := &console{f: f, cart: Cart{PibID: 3, RunID: 7}, conn: ours, replays: make(chan []byte, 1),
		viewers: map[*Viewer]bool{}, stop: make(chan struct{})}
	asks := 0
	go func() {
		for {
			k, _, err := wire.Read(theirs)
			if err != nil {
				return
			}
			if k == wire.Replay {
				asks++
				if asks == 1 {
					con.replays <- []byte("GIF89a")
				} else {
					con.replays <- nil // the console had none to give
				}
			}
		}
	}()
	con.replay() // nobody watches: not asked
	con.viewers[&Viewer{}] = true
	con.replay()
	con.replay()
	if asks != 2 || len(got) != 1 || !bytes.Equal(got[0], []byte("GIF89a")) {
		t.Fatalf("asked %d times, got %q", asks, got)
	}
	if !blackedOut([]gen3.Event{{Kind: "map"}, {Kind: "blackout"}}) || blackedOut([]gen3.Event{{Kind: "faint"}}) {
		t.Fatal("blackedOut")
	}
}

// The last viewer leaving asks the console for its screen (the watchers' offline tile); one of two does not.
func TestStillOnLastViewer(t *testing.T) {
	ours, theirs := net.Pipe()
	defer ours.Close()
	con := &console{f: &Fleet{}, cart: Cart{PibID: 3, RunID: 7}, conn: ours, viewers: map[*Viewer]bool{}, stop: make(chan struct{})}
	a, b := &Viewer{ch: make(chan wire.Msg), c: con}, &Viewer{ch: make(chan wire.Msg), c: con}
	con.viewers[a], con.viewers[b] = true, true
	asks := make(chan wire.Kind, 2)
	go func() {
		for {
			k, _, err := wire.Read(theirs)
			if err != nil {
				return
			}
			asks <- k
		}
	}()
	a.Close()
	b.Close()
	select {
	case k := <-asks:
		if k != wire.Still {
			t.Fatalf("asked %c", k)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no still asked")
	}
	select {
	case k := <-asks:
		t.Fatalf("asked again: %c", k)
	case <-time.After(100 * time.Millisecond):
	}
}
