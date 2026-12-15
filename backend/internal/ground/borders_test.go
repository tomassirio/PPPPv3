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
	cuts := 0
	b.Edges = func(_ context.Context, game gen3.Game, group, num int8) ([]gen3.Edge, error) {
		cuts++
		return []gen3.Edge{{X: 1, Y: 2, N: 3, Side: 'u'}}, nil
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

	b.Enter(1, "MAP_ROUTE101") // no looks yet: null, and no cartridge read
	if m := last(); m.Borders != nil || m.Map != "MAP_ROUTE101" || m.T != "ground" || cuts != 0 {
		t.Fatalf("no look: %+v, %d cuts", m, cuts)
	}
	zone, _ := gen3.ZoneOf(gen3.Emerald, 0, 16)
	b.SetLooks(map[string]string{zone: "aqua"}) // a look change re-sends to everyone on a map
	m := last()
	if m.Borders == nil || m.Borders.Look != "aqua" || len(m.Borders.Edges) != 1 {
		t.Fatalf("held: %+v", m)
	}
	j, _ := json.Marshal(m)
	if string(j) != `{"t":"ground","map":"MAP_ROUTE101","borders":{"look":"aqua","edges":[[1,2,3,"u",0]]}}` {
		t.Fatalf("json: %s", j)
	}
	b.Enter(1, "MAP_ROUTE102") // no longer there: nothing
	time.Sleep(20 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 0 {
		t.Fatalf("sent for a map the Pib left: %+v", got)
	}
}
