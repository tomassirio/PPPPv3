package ground

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

func TestBordersEnter(t *testing.T) {
	var mu sync.Mutex
	var got []BordersHere
	g := New(func(_ int64, v any) {
		if m, ok := v.(BordersHere); ok {
			mu.Lock()
			defer mu.Unlock()
			got = append(got, m)
		}
	}, nil)
	b := NewBorders(g, nil)
	// Route 101 (20x20) with Oldale (0.10, 20x20) north of it.
	b.Cut = func(_ context.Context, game gen3.Game, group, num int) (Cut, error) {
		if num == 16 {
			return Cut{PNG: []byte("r101"), W: 20, H: 20, Links: []gen3.Link{{Side: gen3.North, Group: 0, Num: 10, W: 20, H: 20}}}, nil
		}
		return Cut{PNG: []byte("old"), W: 20, H: 20, o: gen3.Outline{W: 320, H: 320, Px: make([]bool, 320*320)}}, nil
	}
	last := func() BordersHere {
		t.Helper()
		for range 100 {
			mu.Lock()
			n := len(got)
			mu.Unlock()
			if n > 0 {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		mu.Lock()
		defer mu.Unlock()
		if len(got) == 0 {
			t.Fatal("nothing sent")
		}
		m := got[len(got)-1]
		got = nil
		return m
	}
	g.Playing(1, Who{Handle: "ANA", Side: "magma", Game: gen3.Emerald})
	g.move(1, route101, time.Now())

	b.Enter(1, "MAP_ROUTE101") // no looks yet: null
	if m := last(); m.Borders != nil || m.Map != "MAP_ROUTE101" || m.T != "ground" {
		t.Fatalf("no look: %+v", m)
	}
	r101, _ := gen3.ZoneOf(gen3.Emerald, 0, 16)
	oldale, _ := gen3.ZoneOf(gen3.Emerald, 0, 10)
	b.SetLooks(map[string]string{r101: "aqua"}) // a look change re-sends to everyone on a map
	m := last()
	j, _ := json.Marshal(m)
	if string(j) != `{"t":"ground","map":"MAP_ROUTE101","borders":[{"group":0,"num":16,"mx":0,"my":0,"look":"aqua","x":0,"y":0,"w":20,"h":20,"png":"cjEwMQ=="},{"group":0,"num":10,"mx":0,"my":-20,"look":"","x":0,"y":0,"w":0,"h":0}]}` {
		t.Fatalf("held: %s", j)
	}
	// Oldale held by the other side: its band of 8 rows next to the seam comes along in its colour.
	b.SetLooks(map[string]string{r101: "aqua", oldale: "magma"})
	m = last()
	if len(m.Borders) != 2 || m.Borders[1].Look != "magma" || m.Borders[1].X != 0 || m.Borders[1].Y != -8 || m.Borders[1].W != 20 || m.Borders[1].H != 8 {
		t.Fatalf("with Oldale: %+v", m.Borders)
	}
	// Only Oldale held: just its band.
	b.SetLooks(map[string]string{oldale: "magma"})
	if m = last(); len(m.Borders) != 1 || m.Borders[0].Look != "magma" || m.Borders[0].Num != 10 || m.Borders[0].MY != -20 {
		t.Fatalf("only Oldale: %+v", m.Borders)
	}
	b.Enter(1, "MAP_ROUTE102") // no longer there: nothing
	time.Sleep(20 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 0 {
		t.Fatalf("sent for a map the Pib left: %+v", got)
	}
}
