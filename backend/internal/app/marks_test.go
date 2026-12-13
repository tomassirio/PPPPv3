package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/nuzlocke"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestMarks(t *testing.T) {
	var stains []ground.StainView
	g := ground.New(func(_ int64, v any) {
		if m, ok := v.(ground.StainsHere); ok {
			stains = m.Stains
		}
	}, nil)
	s, err := ground.NewMarks(g, testkit.Redis(t), t.TempDir(), ground.Limits{StainsFor: time.Hour, StainsPerPib: 10,
		FootprintsFor: time.Hour, StepsFor: time.Hour, StepsPerMap: 300, DarkFor: time.Hour, DarkEvery: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	asked := 0
	hook := marks(s, func(_ context.Context, run int64) (runs.Run, error) {
		asked++
		return runs.Run{ID: run, PibID: 4, Game: carts.Game(gen3.Ruby), Side: runs.Aqua}, nil
	}, func(_ context.Context, r runs.Run, _ gen3.Snapshot) *ground.Wipe {
		return &ground.Wipe{Fallen: []ground.Fallen{{Nick: "BLAZE", Species: 255, Level: 12}}}
	})
	ctx := context.Background()
	snap := gen3.Snapshot{MapGroup: 0, MapNum: 16} // Route 101
	hook(ctx, 7, snap, []gen3.Event{{Kind: "catch"}}, false)
	if asked != 0 {
		t.Fatal("asked for the run with nothing to mark")
	}
	blackout := gen3.Event{Kind: "blackout", Data: map[string]any{"group": 0.0, "num": 16.0, "x": 3.0, "y": 4.0}}
	hook(ctx, 7, snap, []gen3.Event{blackout}, true)
	s.Enter(4, "MAP_ROUTE101")
	if len(stains) != 1 || stains[0].X != 3 || stains[0].Y != 4 || !stains[0].Mine || stains[0].Wipe == nil {
		t.Fatalf("stains %+v", stains)
	}
	if seen, err := s.Footprints(ctx, "magma"); err != nil || seen["route-101"].IsZero() {
		t.Fatalf("Magma sees %v %v", seen, err)
	}
}

// A blackout is a Nuzlocke wipe when every Pokémon of its party (eggs aside) is in the Graveyard: the
// party's own keys, so no time window. Game over when the rules ended the run on that report.
func TestWipe(t *testing.T) {
	ctx := context.Background()
	grave := func(pid uint32, nick string, dex uint16, lvl uint8) nuzlocke.Grave {
		return nuzlocke.Grave{Key: gen3.Key{PID: pid, OTID: 0x1234}, Cause: "fainted", Nick: nick, Species: dex, Level: lvl}
	}
	graves := []nuzlocke.Grave{grave(3, "OLD", 263, 4), grave(2, "ZIGGY", 263, 9), grave(1, "BLAZE", 255, 12)} // latest first
	var err error
	wipe := wipeOf(func(context.Context, int64) ([]nuzlocke.Grave, error) { return graves, err })
	egg := partyMon(9, 255, "EGG", 0)
	egg.Egg = true
	snap := gen3.Snapshot{Party: []gen3.Mon{partyMon(1, 255, "BLAZE", 0), egg, partyMon(2, 263, "ZIGGY", 0)}}
	w := wipe(ctx, runs.Run{ID: 7, Active: true}, snap)
	if w == nil || w.Over || len(w.Fallen) != 2 || w.Fallen[0] != (ground.Fallen{Nick: "BLAZE", Species: 255, Level: 12}) || w.Fallen[1].Nick != "ZIGGY" {
		t.Fatalf("wipe %+v", w)
	}
	if w := wipe(ctx, runs.Run{ID: 7, EndReason: "nuzlocke"}, snap); w == nil || !w.Over {
		t.Fatalf("game over %+v", w)
	}
	// One of the party not dead under the rules (spared, rules off, a failed write): a plain stain.
	snap.Party = append(snap.Party, partyMon(5, 263, "SPARED", 0))
	if w := wipe(ctx, runs.Run{ID: 7, Active: true}, snap); w != nil {
		t.Fatalf("partly dead: %+v", w)
	}
	snap.Party, err = snap.Party[:3], errors.New("db down")
	if w := wipe(ctx, runs.Run{ID: 7, Active: true}, snap); w != nil {
		t.Fatalf("no graveyard: %+v", w)
	}
}
