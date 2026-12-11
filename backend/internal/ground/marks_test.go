package ground

import (
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// lastOf is the newest message of type T sent to pib (inbox: notes_test.go).
func lastOf[T any](t *testing.T, b *inbox, pib int64) T {
	t.Helper()
	b.mu.Lock()
	defer b.mu.Unlock()
	for i := len(b.got[pib]) - 1; i >= 0; i-- {
		if m, ok := b.got[pib][i].(T); ok {
			return m
		}
	}
	var zero T
	t.Fatalf("no %T sent to %d: %v", zero, pib, b.got[pib])
	return zero
}

var testLimits = Limits{StainsFor: 168 * time.Hour, StainsPerPib: 2, FootprintsFor: 6 * time.Hour,
	StepsFor: time.Hour, StepsPerMap: 5, DarkFor: time.Hour, DarkEvery: 24 * time.Hour}

// marked is marks on a ground Service (Redis from testkit, a temp data dir) where ANA (1, Magma,
// Ruby) and JO (2, Aqua, Emerald) stand on Route 101, placed before the marks' OnEnter hook so no
// hook message comes late.
func marked(t *testing.T) (*Marks, *inbox) {
	b := &inbox{got: map[int64][]any{}}
	g := New(b.send, nil)
	g.Playing(1, Who{Handle: "ANA", Side: "magma", Game: gen3.Ruby})
	g.Playing(2, Who{Handle: "JO", Side: "aqua", Game: gen3.Emerald})
	g.move(1, route101, time.Now())
	g.move(2, route101, time.Now())
	s, err := NewMarks(g, testkit.Redis(t), t.TempDir(), testLimits)
	if err != nil {
		t.Fatal(err)
	}
	return s, b
}
