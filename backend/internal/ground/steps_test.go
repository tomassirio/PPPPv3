package ground

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

func TestTrail(t *testing.T) {
	at := func(x, y int16) gen3.Where { return gen3.Where{X: x, Y: y} }
	tiles := func(steps []Step) (out [][3]any) {
		for _, s := range steps {
			out = append(out, [3]any{s.X, s.Y, s.Dir})
		}
		return
	}
	for _, c := range []struct {
		a, b gen3.Where
		want [][3]any
	}{
		{at(5, 5), at(5, 5), nil},
		{at(5, 5), at(6, 5), [][3]any{{int16(6), int16(5), "right"}}},
		{at(5, 5), at(5, 2), [][3]any{{int16(5), int16(4), "up"}, {int16(5), int16(3), "up"}, {int16(5), int16(2), "up"}}}, // a bike between reads
		{at(5, 5), at(3, 5), [][3]any{{int16(4), int16(5), "left"}, {int16(3), int16(5), "left"}}},
		{at(5, 5), at(7, 6), [][3]any{{int16(7), int16(6), "right"}}},  // a turn between reads: the gap stays
		{at(5, 5), at(5, 15), [][3]any{{int16(5), int16(15), "down"}}}, // a warp: where it landed
	} {
		if got := tiles(trail(c.a, c.b)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v → %v: %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestSteps(t *testing.T) {
	s, b := marked(t)
	ctx := context.Background()
	now := time.Now()
	walk := func(pib int64, x, y int16, gait gen3.Gait) {
		w := route101
		w.X, w.Y, w.Gait = x, y, gait
		s.g.move(pib, w, now)
	}
	walk(1, 6, 7, gen3.GaitWalk) // ANA from (5, 7)
	walk(1, 8, 7, gen3.GaitRun)  // two tiles in one read: both printed
	walk(1, 8, 8, gen3.GaitSurf) // surfing: no print
	walk(2, 6, 8, gen3.GaitBike) // JO from (5, 7): a turn, only (6, 8)
	s.flushSteps(ctx)

	got := lastOf[StepsHere](t, b, 2) // the map's prints, but JO's own
	if got.T != "ground" || got.Map != "MAP_ROUTE101" || len(got.Steps) != 3 {
		t.Fatalf("JO gets %+v", got)
	}
	if st := got.Steps[1]; st.X != 7 || st.Side != "magma" || st.Dir != "right" || st.Gait != gen3.GaitRun {
		t.Fatalf("JO sees %+v", st)
	}
	if mine := lastOf[StepsHere](t, b, 1); len(mine.Steps) != 1 || mine.Steps[0].Side != "aqua" || mine.Steps[0].Gait != gen3.GaitBike {
		t.Fatalf("ANA gets %+v", mine) // never her own
	}

	// Back over a tile: one print per Pib and tile, the newest. The map keeps its newest 5.
	walk(1, 7, 7, gen3.GaitWalk)
	s.flushSteps(ctx)
	all, err := s.Steps(ctx, "MAP_ROUTE101", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 4 || all[3].X != 7 || all[3].Dir != "left" || all[3].Gait != gen3.GaitWalk {
		t.Fatalf("prints %+v", all)
	}
	for x := int16(9); x < 12; x++ {
		walk(1, x, 7, gen3.GaitMach)
		s.flushSteps(ctx)
	}
	if all, _ := s.Steps(ctx, "MAP_ROUTE101", 0); len(all) != testLimits.StepsPerMap {
		t.Fatalf("%d prints kept, want %d", len(all), testLimits.StepsPerMap)
	}

	// An hour on they are gone; a dark Pib leaves none.
	s.now = func() time.Time { return now.Add(testLimits.StepsFor + time.Second) }
	if all, _ := s.Steps(ctx, "MAP_ROUTE101", 0); len(all) != 0 {
		t.Fatalf("old prints read: %+v", all)
	}
	s.now = time.Now
	if _, err := s.GoDark(ctx, 2); err != nil {
		t.Fatal(err)
	}
	walk(2, 6, 9, gen3.GaitWalk)
	s.flushSteps(ctx)
	if all, _ := s.Steps(ctx, "MAP_ROUTE101", 1); len(all) != 0 {
		t.Fatalf("a dark Pib printed %+v", all)
	}
}

// Stepping onto a map sends its prints and stains (the OnEnter hook), never your own prints.
func TestEnter(t *testing.T) {
	s, b := marked(t)
	ctx := context.Background()
	if err := s.Stain(ctx, 2, gen3.Emerald, blackout(3, 3), nil); err != nil {
		t.Fatal(err)
	}
	s.pending["MAP_ROUTE101"] = []Step{{X: 4, Y: 4, Side: "aqua", Dir: "up", Gait: gen3.GaitWalk, Pib: 2, At: time.Now().UnixMilli()}}
	s.flushSteps(ctx)
	s.g.Playing(3, Who{Handle: "LU", Side: "aqua", Game: gen3.Sapphire})
	s.g.move(3, route101, time.Now())
	deadline := time.Now().Add(5 * time.Second)
	for {
		b.mu.Lock()
		n := len(b.got[3])
		b.mu.Unlock()
		if n >= 3 { // here, then the hook's prints and stains
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("LU got %v", b.got[3])
		}
		time.Sleep(10 * time.Millisecond)
	}
	if st := lastOf[StepsHere](t, b, 3); st.T != "ground" || len(st.Steps) != 1 || st.Steps[0].X != 4 {
		t.Fatalf("LU's prints %+v", st)
	}
	if g := lastOf[StainsHere](t, b, 3); len(g.Stains) != 1 || g.Stains[0].Handle != "JO" {
		t.Fatalf("LU's stains %+v", g)
	}
	s.Enter(2, "MAP_ROUTE101")
	if st := lastOf[StepsHere](t, b, 2); len(st.Steps) != 0 {
		t.Fatalf("JO is sent his own prints: %+v", st)
	}
	if g := lastOf[StainsHere](t, b, 2); !g.Stains[0].Mine {
		t.Fatalf("JO's stains %+v", g)
	}
}
