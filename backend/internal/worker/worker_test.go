package worker

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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
	waitFor(t, v, wire.Restarting)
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
	if !c.active() {
		t.Fatal("a key was just pressed: not active")
	}
	c.mu.Lock()
	c.pressed = time.Now().Add(-activeFor)
	c.mu.Unlock()
	if c.active() {
		t.Fatal("no key for 5 minutes: still active")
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

func TestPauseAndPark(t *testing.T) {
	pauseAfter, parkAfter, lifeEvery = 300*time.Millisecond, 2*time.Second, 100*time.Millisecond
	t.Cleanup(func() { pauseAfter, parkAfter, lifeEvery = 2*time.Minute, time.Hour, 10*time.Second })
	f, cart := setup(t)
	defer f.Stop(context.Background())
	v := f.Watch(cart)
	waitFor(t, v, wire.Video)
	c := f.consoles[cart.PibID]
	v.Close()

	time.Sleep(time.Second)
	c.mu.Lock()
	paused := c.paused
	c.mu.Unlock()
	if !paused {
		t.Fatal("not paused with nobody watching")
	}
	v = f.Watch(cart) // resumes
	waitFor(t, v, wire.Video)
	v.Close()

	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		f.mu.Lock()
		_, there := f.consoles[cart.PibID]
		f.mu.Unlock()
		if !there {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("not parked")
		}
	}
	if len(c.stateFiles()) == 0 {
		t.Fatal("parked without a state")
	}
	v = f.Watch(cart) // boots again, from the parked state
	waitFor(t, v, wire.Video)
}

func TestAdmin(t *testing.T) {
	f, cart := setup(t)
	defer f.Stop(context.Background())
	if err := f.Restart(cart.PibID); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("restart of nothing: %v", err)
	}
	v := f.Watch(cart)
	waitFor(t, v, wire.Video)
	if l := f.List(); len(l) != 1 || l[0].State != "running" || l[0].Viewers != 1 || l[0].RunID != cart.RunID || l[0].Since.IsZero() {
		t.Fatalf("list = %+v", l)
	}
	if err := f.Restart(cart.PibID); err != nil {
		t.Fatal(err)
	}
	waitFor(t, v, wire.Restarting)
	waitFor(t, v, wire.Video)
	if l := f.List(); l[0].Crashes != 0 { // an admin's restart is not a crash
		t.Fatalf("crashes = %d", l[0].Crashes)
	}

	c := f.consoles[cart.PibID]
	c.snapshot()
	time.Sleep(2 * time.Millisecond)
	c.snapshot()
	snaps := f.Snapshots(cart.PibID, cart.RunID)
	if len(snaps) != 2 || snaps[0].Stamp <= snaps[1].Stamp || snaps[1].Size <= 40 {
		t.Fatalf("snapshots = %+v", snaps)
	}
	if err := f.Restore(cart.PibID, cart.RunID, 1); !errors.Is(err, ErrNoSnapshot) {
		t.Fatalf("restore of nothing: %v", err)
	}
	if err := f.Restore(cart.PibID, cart.RunID, snaps[1].Stamp); err != nil {
		t.Fatal(err)
	}
	for range v.C { // dropped
	}
	if v.reason == "" {
		t.Fatal("dropped without a reason for the player")
	}
	if len(f.List()) != 0 {
		t.Fatal("console still listed after restore")
	}
	after := f.Snapshots(cart.PibID, cart.RunID)
	if len(after) != 4 { // + the state it was in, + the copy
		t.Fatalf("snapshots after = %+v", after)
	}
	want, _ := os.ReadFile(filepath.Join(c.stateDir(), strconv.FormatInt(snaps[1].Stamp, 10)+".state"))
	got, _ := os.ReadFile(c.stateFiles()[0])
	if !bytes.Equal(got, want) {
		t.Fatal("newest state is not the restored one")
	}
	v = f.Watch(cart) // boots from it
	waitFor(t, v, wire.Video)
}

func TestEnd(t *testing.T) {
	f, cart := setup(t)
	defer f.Stop(context.Background())
	f.End(cart.PibID, "nothing running") // a no-op
	v := f.Watch(cart)
	waitFor(t, v, wire.Video)
	f.End(cart.PibID, "You switched cartridge")
	for range v.C { // dropped
	}
	if v.reason != "You switched cartridge" {
		t.Fatalf("reason = %q", v.reason)
	}
	if len(f.List()) != 0 {
		t.Fatal("console still listed after end")
	}
	if len(f.Snapshots(cart.PibID, cart.RunID)) == 0 {
		t.Fatal("no state written on end")
	}
	other := cart
	other.RunID = 8 // the run switched to boots, not the old one
	v = f.Watch(other)
	waitFor(t, v, wire.Video)
	if l := f.List(); len(l) != 1 || l[0].RunID != 8 {
		t.Fatalf("list = %+v", l)
	}
}

func TestWatchOtherRun(t *testing.T) {
	f, cart := setup(t)
	defer f.Stop(context.Background())
	a := f.Watch(cart)
	waitFor(t, a, wire.Video)
	other := cart
	other.RunID = 8 // a switch whose End failed: Watch must not reuse run 7's console
	b := f.Watch(other)
	waitFor(t, b, wire.Video)
	for range a.C { // dropped
	}
	if l := f.List(); len(l) != 1 || l[0].RunID != 8 {
		t.Fatalf("list = %+v", l)
	}
}
