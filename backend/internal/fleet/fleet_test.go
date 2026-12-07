package fleet

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// setup builds pppp3 (the console role) and loads a ROM from $PPPP_TEST_ROMS; skips without one.
func setup(t *testing.T) (*Fleet, Cart) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	if os.Getenv("PPPP_TEST_ROMS") == "" || len(paths) == 0 {
		t.Skip("PPPP_TEST_ROMS has no .gba files")
	}
	rom, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "pppp3")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/pppp3").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	sum := sha1.Sum(rom)
	return New(t.TempDir(), bin), Cart{RunID: 7, PibID: 3, ROM: rom, SHA1: hex.EncodeToString(sum[:])}
}

func waitFor(t *testing.T, v *Viewer, k wire.Kind) wire.Msg {
	t.Helper()
	deadline := time.After(20 * time.Second)
	for {
		select {
		case m, ok := <-v.C:
			if !ok {
				t.Fatalf("viewer dropped waiting for %c", k)
			}
			if m.Kind == k {
				return m
			}
		case <-deadline:
			t.Fatalf("no %c", k)
		}
	}
}

func TestCrashRestartAndStates(t *testing.T) {
	f, cart := setup(t)
	v := f.Watch(cart)
	if m := waitFor(t, v, wire.Video); m.Payload[0] != 1 {
		t.Fatal("first frame is not a key frame")
	}
	c := f.consoles[cart.PibID]
	c.mu.Lock()
	_ = c.proc.Kill()
	c.mu.Unlock()
	waitFor(t, v, Restarting)
	waitFor(t, v, wire.Video)

	f.Stop(context.Background())
	files := c.stateFiles()
	if len(files) != 1 {
		t.Fatalf("states = %v", files)
	}
	b, _ := os.ReadFile(files[0])
	if string(b[:40]) != cart.SHA1 {
		t.Fatal("state does not start with the cartridge sha1")
	}
	if c.newestState() == nil {
		t.Fatal("own state not loadable")
	}
	other := &console{f: f, cart: cart}
	other.cart.SHA1 = "0000000000000000000000000000000000000000"
	if other.newestState() != nil {
		t.Fatal("state of another cartridge loaded")
	}
	if _, err := os.Stat(c.savePath()); err != nil {
		t.Fatalf("no .sav: %v", err)
	}
}

func TestPressAndPrune(t *testing.T) {
	f, cart := setup(t)
	v := f.Watch(cart)
	waitFor(t, v, wire.Video)
	v.Press("start", true)
	v.Press("a", true)
	v.Press("start", false)
	v.Press("nope", true)
	c := f.consoles[cart.PibID]
	if c.keys != wire.Buttons["a"] {
		t.Fatalf("keys = %b", c.keys)
	}
	for range keepStates + 2 {
		if err := c.writeState([]byte("x")); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Millisecond) // distinct stamps
	}
	if n := len(c.stateFiles()); n != keepStates {
		t.Fatalf("%d states kept, want %d", n, keepStates)
	}
	v.Close()
	f.Stop(context.Background())
}
