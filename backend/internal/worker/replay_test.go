package worker

import (
	"bytes"
	"net"
	"testing"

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
