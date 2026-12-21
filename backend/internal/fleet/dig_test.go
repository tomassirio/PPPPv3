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
// Center, the attendant welcomes them with no menus, and both walk into the Trade Center.
func TestCableClubDigEndToEnd(t *testing.T) {
	rom, sav, bin := emeraldPair(t)
	for _, workers := range []int{1, 2} {
		t.Run(map[int]string{1: "one worker", 2: "two workers"}[workers], func(t *testing.T) {
			digBoth(t, bin, rom, sav, workers)
		})
	}
}

// emeraldPair is an Emerald ROM, a saved game for it ("<rom>.sav" next to it in $PPPP_TEST_ROMS)
// and the pppp3 binary for workers; it skips the test without them.
func emeraldPair(t *testing.T) (rom, sav []byte, bin string) {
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
	bin = filepath.Join(t.TempDir(), "pppp3")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/pppp3").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return rom, sav, bin
}

// TestInvasionPvPEndToEnd invades between two Pibs on real worker processes (one worker, then one
// each) and expects the live link battle at its move menu (gen3.ReadBattle sees the master's). A worker pausing a console
// mid-battle (healAfterBattle once held it every second) stalls the cable: "Communication error".
func TestInvasionPvPEndToEnd(t *testing.T) {
	rom, sav, bin := emeraldPair(t)
	for _, workers := range []int{1, 2} {
		t.Run(map[int]string{1: "one worker", 2: "two workers"}[workers], func(t *testing.T) {
			f, pibs, viewers, _ := pair(t, bin, rom, sav, workers)
			var mu sync.Mutex
			linked := map[int64]bool{}
			f.OnProgress = func(run int64, s gen3.Snapshot, _ []gen3.Event, _ bool) {
				mu.Lock()
				linked[run] = s.Battle.Link
				mu.Unlock()
			}
			if mode, err := f.StartInvasionBattle(3, 5, "", "", "", ""); err != nil || mode != "pvp" {
				t.Fatalf("invasion: %q, %v", mode, err)
			}
			waitFor(t, 100*time.Second, "the link battle", func() bool {
				for _, p := range pibs { // A through the intro; at the menu it picks a move: next turn
					viewers[p].Press("a", true)
					time.Sleep(60 * time.Millisecond)
					viewers[p].Press("a", false)
				}
				time.Sleep(2 * time.Second)
				mu.Lock()
				defer mu.Unlock()
				return linked[runOf(3)] || linked[runOf(5)] // the master's battle loop picks moves
			})
		})
	}
}

// pair starts Pibs 3 and 5 on workers worker processes (2: one each), both playing sav (run 7 is
// 3's, 8 is 5's), and presses A until both stand free in the overworld.
func pair(t *testing.T, bin string, rom, sav []byte, workers int) (f *Fleet, pibs []int64, viewers map[int64]*Viewer, where func(int64) gen3.Where) {
	f, url, _ := setup(t)
	pibs = []int64{3, 5}
	var mu sync.Mutex
	at := map[int64]gen3.Where{}
	f.OnWhere = func(pib int64, w gen3.Where) {
		mu.Lock()
		at[pib] = w
		mu.Unlock()
	}
	where = func(pib int64) gen3.Where {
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
			if err := os.WriteFile(filepath.Join(dir, strconv.FormatInt(runOf(p), 10)+".sav"), sav, 0o644); err != nil {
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

	viewers = map[int64]*Viewer{}
	for _, p := range pibs {
		v, err := f.Watch(Cart{RunID: runOf(p), PibID: p, Game: gen3.Emerald, ROM: rom, SHA1: "sha"})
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
	return f, pibs, viewers, where
}

func runOf(pib int64) int64 { return map[int64]int64{3: 7, 5: 8}[pib] }

func digBoth(t *testing.T, bin string, rom, sav []byte, workers int) {
	f, pibs, viewers, where := pair(t, bin, rom, sav, workers)
	time.Sleep(2 * time.Second)
	start := where(3)

	if _, err := f.LinkStart(pibs); err != nil {
		t.Fatal(err)
	}
	for _, p := range pibs {
		waitFor(t, 10*time.Second, "dig accepted", func() bool {
			err := f.Dig(p, "trade", nil)
			if err != nil && !errors.Is(err, worker.ErrNotNow) {
				t.Fatalf("dig %d: %v", p, err)
			}
			return err == nil
		})
	}
	for _, p := range pibs {
		waitFor(t, 30*time.Second, "landing at the counter", func() bool {
			w := where(p)
			return strings.HasPrefix(gen3.MapKey(gen3.Emerald, w.Group, w.Num), "MAP_OLDALE_TOWN_POKEMON_CENTER_2F") && w.X == 10 && w.Y == 4
		})
	}
	// The worker turns them to her, she welcomes them, the save asks nothing: both walk into the
	// Trade Center together.
	counter := where(3)
	for deadline := time.Now().Add(60 * time.Second); where(3) == counter || where(5) == counter || where(3).Group == counter.Group && where(3).Num == counter.Num; time.Sleep(250 * time.Millisecond) {
		if time.Now().Before(deadline) {
			continue
		}
		if dir := os.Getenv("PPPP_DIG_SHOTS"); dir != "" { // where they stand: each screen as it closes
			f.OnStill = func(pib int64, png []byte) {
				os.WriteFile(filepath.Join(dir, strconv.Itoa(workers)+"-"+strconv.FormatInt(pib, 10)+".png"), png, 0o644)
			}
			for _, v := range viewers {
				v.Close()
			}
			time.Sleep(3 * time.Second)
		}
		t.Fatalf("still at the counter: 3 %+v, 5 %+v", where(3), where(5))
	}
	if dir := os.Getenv("PPPP_DIG_SHOTS"); dir != "" { // let the room draw, then keep each screen
		time.Sleep(3 * time.Second)
		f.OnStill = func(pib int64, png []byte) {
			os.WriteFile(filepath.Join(dir, "in-"+strconv.Itoa(workers)+"-"+strconv.FormatInt(pib, 10)+".png"), png, 0o644)
		}
		for _, v := range viewers {
			v.Close()
		}
		time.Sleep(3 * time.Second)
	}
	for _, p := range pibs {
		w := where(p)
		t.Logf("pib %d: %s (%d, %d) -> counter -> %d.%d %q", p, gen3.MapKey(gen3.Emerald, start.Group, start.Num), start.X, start.Y, w.Group, w.Num, gen3.MapKey(gen3.Emerald, w.Group, w.Num))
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
