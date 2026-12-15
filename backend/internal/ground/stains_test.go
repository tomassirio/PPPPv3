package ground

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// blackout is a blackout at (x, y) on Route 101 (group 0, num 16), as the link brings it (float64).
func blackout(x, y int16) gen3.Event {
	return gen3.Event{Kind: "blackout", Data: map[string]any{"group": 0.0, "num": 16.0, "x": float64(x), "y": float64(y)}}
}

func TestStains(t *testing.T) {
	s, b := marked(t)
	ctx := context.Background()
	if err := s.Stain(ctx, 1, gen3.Ruby, blackout(5, 7), nil); err != nil {
		t.Fatal(err)
	}
	g := lastOf[StainsHere](t, b, 2)
	if g.Map != "MAP_ROUTE101" || len(g.Stains) != 1 || g.Stains[0].Handle != "ANA" || g.Stains[0].X != 5 || g.Stains[0].Mine || g.Stains[0].Replay {
		t.Fatalf("JO sees %+v", g)
	}
	id := g.Stains[0].ID
	if mine := lastOf[StainsHere](t, b, 1); !mine.Stains[0].Mine {
		t.Fatalf("ANA sees %+v", mine)
	}
	// A link room has no key: no stain.
	if err := s.Stain(ctx, 1, gen3.Ruby, gen3.Event{Kind: "blackout", Data: map[string]any{"group": 25.0, "num": 25.0, "x": 1.0, "y": 1.0}}, nil); err != nil {
		t.Fatal(err)
	}

	// Reactions: not your own; JO's face counts, again takes it back; one alert per Pib.
	var alerts []string
	s.OnAlert = func(_ context.Context, pib int64, kind, text, ref string) {
		if pib != 1 || kind != "stain" || ref != id {
			t.Errorf("alert to %d %s %s", pib, kind, ref)
		}
		alerts = append(alerts, text)
	}
	if err := s.React(ctx, id, 1, "sad"); !errors.Is(err, ErrOwnStain) {
		t.Fatalf("own stain: %v", err)
	}
	if err := s.React(ctx, id, 2, "meh"); !errors.Is(err, ErrFace) {
		t.Fatalf("bad face: %v", err)
	}
	if err := s.React(ctx, id, 2, "sad"); err != nil {
		t.Fatal(err)
	}
	if g := lastOf[StainsHere](t, b, 2); g.Stains[0].MineFace != "sad" || g.Stains[0].Reactions["sad"] != 1 {
		t.Fatalf("after JO's face: %+v", g.Stains[0])
	}
	if err := s.Unreact(ctx, id, 2); err != nil {
		t.Fatal(err)
	}
	if err := s.React(ctx, id, 2, "wow"); err != nil {
		t.Fatal(err)
	}
	if g := lastOf[StainsHere](t, b, 1); g.Stains[0].MineFace != "" || g.Stains[0].Reactions["wow"] != 1 || g.Stains[0].Reactions["sad"] != 0 {
		t.Fatalf("ANA sees %+v", g.Stains[0])
	}
	if len(alerts) != 1 || alerts[0] != "JO reacted 😢 where you blacked out" {
		t.Fatalf("alerts %q", alerts)
	}

	// Only an admin removes, not even its owner; the GIF goes with it.
	if err := s.Remove(ctx, id, 2, false); !errors.Is(err, ErrNotYourStain) {
		t.Fatalf("JO removes ANA's: %v", err)
	}
	if err := s.Remove(ctx, id, 1, false); !errors.Is(err, ErrNotYourStain) {
		t.Fatalf("ANA removes her own: %v", err)
	}
	if err := s.Replay(ctx, 1, []byte("GIF89a")); err != nil {
		t.Fatal(err)
	}
	path, err := s.ReplayFile(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(ctx, id, 2, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("GIF left behind: %v", err)
	}
	if g := lastOf[StainsHere](t, b, 2); len(g.Stains) != 0 {
		t.Fatalf("removed, JO sees %+v", g.Stains)
	}
	if _, err := s.ReplayFile(ctx, id); !errors.Is(err, ErrNoStain) {
		t.Fatalf("replay of a removed stain: %v", err)
	}
}

// A Pib keeps their newest StainsPerPib stains; older ones go, GIFs included.
func TestStainTrim(t *testing.T) {
	s, b := marked(t)
	ctx := context.Background()
	at := time.Now()
	for i := range 3 {
		s.now = func() time.Time { return at.Add(time.Duration(i) * time.Minute) }
		if err := s.Stain(ctx, 1, gen3.Ruby, blackout(int16(i), 0), nil); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			if err := s.Replay(ctx, 1, []byte("GIF89a")); err != nil {
				t.Fatal(err)
			}
		}
	}
	g := lastOf[StainsHere](t, b, 2)
	if len(g.Stains) != 2 || g.Stains[0].X != 1 || g.Stains[1].X != 2 {
		t.Fatalf("kept %+v", g.Stains)
	}
	if left, _ := os.ReadDir(s.replays); len(left) != 0 {
		t.Fatalf("the dropped stain's GIF is still there: %v", left)
	}
}

// The replay and the stain race: either may come first, within 30 s.
func TestReplayAttach(t *testing.T) {
	s, b := marked(t)
	ctx := context.Background()
	at := time.Now()
	s.now = func() time.Time { return at }
	if err := s.Replay(ctx, 1, []byte("GIF89a-early")); err != nil { // before its stain
		t.Fatal(err)
	}
	if err := s.Stain(ctx, 1, gen3.Ruby, blackout(5, 7), nil); err != nil {
		t.Fatal(err)
	}
	g := lastOf[StainsHere](t, b, 2)
	if len(g.Stains) != 1 || !g.Stains[0].Replay {
		t.Fatalf("early replay not attached: %+v", g.Stains)
	}
	if p, err := s.ReplayFile(ctx, g.Stains[0].ID); err != nil {
		t.Fatal(err)
	} else if got, _ := os.ReadFile(p); string(got) != "GIF89a-early" {
		t.Fatalf("GIF %q", got)
	}

	// A replay 31 s after the newest stain belongs to none; a stain 31 s after a lone replay gets none.
	s.now = func() time.Time { return at.Add(31 * time.Second) }
	if err := s.Replay(ctx, 1, []byte("GIF89a-late")); err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return at.Add(62 * time.Second) }
	if err := s.Stain(ctx, 1, gen3.Ruby, blackout(6, 7), nil); err != nil {
		t.Fatal(err)
	}
	if g := lastOf[StainsHere](t, b, 2); len(g.Stains) != 2 || g.Stains[1].Replay {
		t.Fatalf("late replay attached: %+v", g.Stains)
	}

	// The hourly sweep deletes GIFs older than the retention.
	old := at.Add(-testLimits.StainsFor - time.Hour)
	if err := os.Chtimes(s.gifPath(g.Stains[0].ID), old, old); err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return at }
	s.sweepGIFs()
	if left, _ := os.ReadDir(s.replays); len(left) != 0 {
		t.Fatalf("old GIF kept: %v", left)
	}
}

// A USOABDNTT wipe rides with its stain: the fallen and whether it ended the run. A plain one has none.
func TestStainWipe(t *testing.T) {
	s, b := marked(t)
	ctx := context.Background()
	w := &Wipe{Over: true, Fallen: []Fallen{{Nick: "BLAZE", Species: 255, Level: 12}, {Nick: "ZIGGY", Species: 263, Level: 9}}}
	if err := s.Stain(ctx, 1, gen3.Ruby, blackout(5, 7), w); err != nil {
		t.Fatal(err)
	}
	if err := s.Stain(ctx, 1, gen3.Ruby, blackout(6, 7), nil); err != nil {
		t.Fatal(err)
	}
	g := lastOf[StainsHere](t, b, 2)
	if len(g.Stains) != 2 || g.Stains[0].Wipe == nil || !g.Stains[0].Wipe.Over || len(g.Stains[0].Wipe.Fallen) != 2 ||
		g.Stains[0].Wipe.Fallen[1] != (Fallen{Nick: "ZIGGY", Species: 263, Level: 9}) || g.Stains[1].Wipe != nil {
		t.Fatalf("JO sees %+v", g.Stains)
	}
}
