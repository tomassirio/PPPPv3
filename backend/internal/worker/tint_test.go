package worker

import (
	"net"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// TestSetLooksReachesConsoles: the brain's zone looks go on to every running console, which tints
// its game from them (gen3.Tinter).
func TestSetLooksReachesConsoles(t *testing.T) {
	f := New(t.TempDir(), "")
	ours, theirs := net.Pipe()
	defer ours.Close()
	f.consoles[1] = &console{f: f, conn: ours}
	go f.SetLooks(map[string]string{"route-104": "magma"})
	k, p, err := wire.Read(theirs)
	if err != nil || k != wire.Looks || string(p) != `{"route-104":"magma"}` {
		t.Fatalf("console got %c %s %v, want the looks", k, p, err)
	}
	if got := f.looksNow(); got["route-104"] != "magma" {
		t.Fatalf("looks kept %v", got)
	}
}
