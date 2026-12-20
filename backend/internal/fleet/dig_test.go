package fleet

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/worker"
)

// TestCableClubDigEndToEnd plugs a cable between two Pibs playing the same saved Emerald game (an
// Emerald "<rom>.sav" next to a ROM in $PPPP_TEST_ROMS) on real worker processes, first both on one
// worker, then one on each, and digs both to the trade counter: each lands on the 2F of a Pokémon
// Center facing the attendant, who starts talking by herself.
func TestCableClubDigEndToEnd(t *testing.T) {
	var rom, sav []byte
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	for _, p := range paths {
		s, err := os.ReadFile(strings.TrimSuffix(p, ".gba") + ".sav")
		if err != nil {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if r, ok := gen3.Identify(b); ok && r.Game == gen3.Emerald {
			rom, sav = b, s
		}
	}
	if rom == nil {
		t.Skip("no Emerald ROM with a .sav next to it in PPPP_TEST_ROMS")
	}
	bin := filepath.Join(t.TempDir(), "pppp3")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/pppp3").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	for _, workers := range []int{1, 2} {
		t.Run(map[int]string{1: "one worker", 2: "two workers"}[workers], func(t *testing.T) {
			digBoth(t, bin, rom, sav, workers)
		})
	}
}

func digBoth(t *testing.T, bin string, rom, sav []byte, workers int) {
	f, url, _ := setup(t)
	pibs := []int64{3, 5}
	var mu sync.Mutex
	at := map[int64]gen3.Where{}
	f.OnWhere = func(pib int64, w gen3.Where) {
		mu.Lock()
		at[pib] = w
		mu.Unlock()
	}
	where := func(pib int64) gen3.Where {
		mu.Lock()
		defer mu.Unlock()
		return at[pib]
	}
	for i := range workers {
		data := t.TempDir()
		for _, p := range pibs { // every worker could get either Pib
			dir := filepath.Join(data, "saves", strconv.FormatInt(p, 10))
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "7.sav"), sav, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		w := worker.New(data, bin)
		ctx, stop := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() { w.Link(ctx, url+"/worker", "s3cret"); close(done) }()
		t.Cleanup(func() { stop(); <-done })
		for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
			f.mu.Lock()
			n := len(f.links)
			f.mu.Unlock()
			if n == i+1 {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("worker %d never linked", i+1)
			}
		}
	}

	viewers := map[int64]*Viewer{}
	for _, p := range pibs {
		v, err := f.Watch(Cart{RunID: 7, PibID: p, Game: gen3.Emerald, ROM: rom, SHA1: "sha"})
		if err != nil {
			t.Fatal(err)
		}
		viewers[p] = v
		go func() {
			for range v.C { // frames and sound: nobody looks
			}
		}()
		t.Cleanup(v.Close)
	}
	f.mu.Lock()
	apart := f.consoles[3].l != f.consoles[5].l
	f.mu.Unlock()
	if apart != (workers == 2) {
		t.Fatalf("%d workers, consoles on different ones: %v", workers, apart)
	}

	// A through the title screen and CONTINUE until both stand free in the overworld.
	waitFor(t, 60*time.Second, "both in the overworld", func() bool {
		ready := true
		for _, p := range pibs {
			if !where(p).Free {
				ready = false
				viewers[p].Press("a", true)
				time.Sleep(60 * time.Millisecond)
				viewers[p].Press("a", false)
			}
		}
		return ready
	})
	time.Sleep(2 * time.Second)
	start := where(3)

	if _, err := f.LinkStart(pibs); err != nil {
		t.Fatal(err)
	}
	for _, p := range pibs {
		waitFor(t, 10*time.Second, "dig accepted", func() bool {
			err := f.Dig(p, "trade")
			if err != nil && !errors.Is(err, worker.ErrNotNow) {
				t.Fatalf("dig %d: %v", p, err)
			}
			return err == nil
		})
	}
	for _, p := range pibs {
		waitFor(t, 30*time.Second, "landing at the counter", func() bool {
			w := where(p)
			return w.Free && strings.HasPrefix(gen3.MapKey(gen3.Emerald, w.Group, w.Num), "MAP_OLDALE_TOWN_POKEMON_CENTER_2F") && w.X == 10 && w.Y == 4
		})
	}
	for _, p := range pibs { // the worker turns them and presses A: nobody else does
		waitFor(t, 10*time.Second, "the attendant talking", func() bool { return !where(p).Free })
		t.Logf("pib %d: %s (%d, %d) -> %s (10, 4), talking to the attendant", p,
			gen3.MapKey(gen3.Emerald, start.Group, start.Num), start.X, start.Y, gen3.MapKey(gen3.Emerald, where(p).Group, where(p).Num))
	}

	// B out of her lines, plug again while standing at the counter: no warp, and she talks again.
	for _, p := range pibs {
		waitFor(t, 30*time.Second, "free again", func() bool {
			viewers[p].Press("b", true)
			time.Sleep(60 * time.Millisecond)
			viewers[p].Press("b", false)
			return where(p).Free
		})
	}
	time.Sleep(2 * time.Second)
	for _, p := range pibs {
		if err := f.Dig(p, "trade"); err != nil {
			t.Fatalf("dig again %d: %v", p, err)
		}
	}
	for _, p := range pibs {
		waitFor(t, 10*time.Second, "the attendant talking again", func() bool { return !where(p).Free })
		if w := where(p); w.X != 10 || w.Y != 4 {
			t.Fatalf("pib %d moved: %+v", p, w)
		}
	}
}

func waitFor(t *testing.T, d time.Duration, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(d); !ok(); time.Sleep(250 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
	}
}
