package fleet

import (
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/worker"
)

// TestTradeOneEndToEnd: two Pibs with one Pokémon each (gen3.PatchTradeOne in their ROM) dig to
// the Trade Center, sit down and trade them: each ends up with the other's.
func TestTradeOneEndToEnd(t *testing.T) {
	rom, sav, bin := emeraldPair(t)
	rom = append([]byte(nil), rom...)
	if err := gen3.PatchTradeOne(rom); err != nil {
		t.Fatal(err)
	}
	if err := gen3.PatchLinkSprites(rom); err != nil {
		t.Fatal(err)
	}
	f, pibs, viewers, where := pair(t, bin, rom, sav, 1)
	defer func() {
		if dir := os.Getenv("PPPP_DIG_SHOTS"); dir != "" && t.Failed() {
			f.OnStill = func(pib int64, png []byte) {
				os.WriteFile(filepath.Join(dir, "trade-"+strconv.FormatInt(pib, 10)+".png"), png, 0o644)
			}
			for _, v := range viewers {
				v.Close()
			}
			time.Sleep(3 * time.Second)
		}
	}()

	// One Hoenn Pokémon each (the game refuses Mew, Deoxys and, without the National Dex, the rest).
	keep := map[int64]uint16{3: 385, 5: 384} // Jirachi, Rayquaza
	for _, p := range pibs {
		f.mu.Lock()
		l := f.consoles[p].l
		f.mu.Unlock()
		var snap worker.PartySnapshot
		if err := l.ask(p, worker.AdminAsk{Op: "party"}, &snap); err != nil {
			t.Fatal(err)
		}
		var gone []gen3.Key
		for _, m := range snap.Party {
			if m.Dex != keep[p] {
				gone = append(gone, m.Key())
			}
		}
		if len(gone) != len(snap.Party)-1 {
			t.Fatalf("pib %d: no dex %d in %+v", p, keep[p], snap.Party)
		}
		if _, err := f.Nuzlocke(p, gone); err != nil {
			t.Fatal(err)
		}
	}
	var mu sync.Mutex
	party := map[int64][]uint16{}
	f.OnProgress = func(run int64, s gen3.Snapshot, _ []gen3.Event, _ bool) {
		var dex []uint16
		for _, m := range s.Party {
			dex = append(dex, m.Dex)
		}
		mu.Lock()
		party[run] = dex
		mu.Unlock()
	}

	if _, err := f.LinkStart(pibs); err != nil {
		t.Fatal(err)
	}
	for _, p := range pibs {
		waitFor(t, 10*time.Second, "dig accepted", func() bool { return f.Dig(p, "trade", []string{"red", "wally"}) == nil })
	}
	for _, p := range pibs {
		waitFor(t, 90*time.Second, "the Trade Center", func() bool {
			w := where(p)
			return w.Free && gen3.MapKey(gen3.Emerald, w.Group, w.Num) == "" && w.Group != 0
		})
		t.Logf("pib %d in the Trade Center at %+v", p, where(p))
	}

	shots := os.Getenv("PPPP_DIG_SHOTS")
	stills := make(chan []byte, 4)
	shot := func(p int64, name string) { // the screen as the last viewer leaves; then watch again
		if shots == "" {
			return
		}
		f.OnStill = func(pib int64, png []byte) {
			if pib == p {
				stills <- png
			}
		}
		viewers[p].Close()
		select {
		case png := <-stills:
			os.WriteFile(filepath.Join(shots, name+"-"+strconv.FormatInt(p, 10)+".png"), png, 0o644)
		case <-time.After(5 * time.Second):
		}
		v, err := f.Watch(Cart{RunID: runOf(p), PibID: p, Game: gen3.Emerald, ROM: rom, SHA1: "sha"})
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			for range v.C {
			}
		}()
		viewers[p] = v
	}
	for _, p := range pibs { // Red and Wally (the table PatchLinkSprites reads), not Brendan
		shot(p, "0room")
	}

	// Each to their chair (pret's TradeCenter coord events, 4,5 and 7,5), then the trade menu opens.
	step := func(p int64, dir string) { // one tile: a tap may only turn the player, so tap until moved
		t.Helper()
		from := where(p)
		waitFor(t, 5*time.Second, dir, func() bool {
			if w := where(p); w.X != from.X || w.Y != from.Y {
				return true
			}
			viewers[p].Press(dir, true)
			time.Sleep(120 * time.Millisecond)
			viewers[p].Press(dir, false)
			time.Sleep(300 * time.Millisecond)
			return false
		})
	}
	// Spawns (5,8) and (6,8); seats 4,5 (slot 0) and 7,5 (slot 1): up, up, aside, up.
	for p, aside := range map[int64]string{3: "left", 5: "right"} {
		for _, d := range []string{"up", "up", aside, "up"} {
			step(p, d)
		}
		t.Logf("pib %d seated at %+v", p, where(p))
	}

	// Trade menu: A on the one Pokémon, down to TRADE, A; both picked: YES (A). Then the
	// animation, and the menu again. A keeps it going; B never (it cancels).
	press := func(p int64, b string) {
		viewers[p].Press(b, true)
		time.Sleep(80 * time.Millisecond)
		viewers[p].Press(b, false)
		time.Sleep(700 * time.Millisecond)
	}
	time.Sleep(25 * time.Second) // the menu loads both parties over the cable
	for _, p := range pibs {
		press(p, "a")
		press(p, "down")
		press(p, "a")
	}
	for _, p := range pibs {
		shot(p, "2picked")
	}
	time.Sleep(5 * time.Second)
	for _, p := range pibs {
		shot(p, "3confirm")
	}
	waitFor(t, 3*time.Minute, "the trade", func() bool {
		for _, p := range pibs {
			press(p, "a")
		}
		mu.Lock()
		defer mu.Unlock()
		return len(party[runOf(3)]) == 1 && party[runOf(3)][0] == 384 && len(party[runOf(5)]) == 1 && party[runOf(5)][0] == 385
	})
}
