package ground

import (
	"slices"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

func TestNear(t *testing.T) {
	s := New(newOutbox().send, nil)
	now := time.Now()
	for pib, g := range map[int64]gen3.Game{1: gen3.Ruby, 2: gen3.Emerald, 3: gen3.Sapphire} {
		s.Playing(pib, Who{Handle: "P", Side: "magma", Game: g})
	}
	if key, pibs := s.Near(1); key != "" || pibs != nil {
		t.Fatalf("no position: %q %v", key, pibs)
	}
	s.move(1, route101, now)
	s.move(2, route101, now) // Emerald on the same route: the same key
	elsewhere := route101
	elsewhere.Num = 17
	s.move(3, elsewhere, now)
	if key, pibs := s.Near(1); key != "MAP_ROUTE101" || !slices.Equal(pibs, []int64{1, 2}) {
		t.Fatalf("near 1: %q %v", key, pibs)
	}
	if _, pibs := s.Near(3); !slices.Equal(pibs, []int64{3}) {
		t.Fatalf("near 3: %v", pibs)
	}
}
