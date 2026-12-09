package gen3

import (
	"encoding/binary"
	"errors"
	"testing"
)

func TestPCItems(t *testing.T) {
	le := binary.LittleEndian
	slot := func(b1 []byte, i int) (id, qty uint16) {
		return le.Uint16(b1[pcItems+4*i:]), le.Uint16(b1[pcItems+4*i+2:])
	}
	for _, g := range []Game{Ruby, Emerald} {
		m, b1, _ := game(g)
		put := func(i int, id, qty uint16) {
			le.PutUint16(b1[pcItems+4*i:], id)
			le.PutUint16(b1[pcItems+4*i+2:], qty)
		}
		apply := func(item, qty uint16) error {
			ws, err := PCItems(g, m.read, item, qty)
			for _, w := range ws {
				copy(m.read(w.Addr, uint32(len(w.Data))), w.Data)
			}
			return err
		}
		put(0, 13, 1) // a Potion, as a new game leaves it

		// A new item takes the first empty slot.
		if err := apply(3, 3); err != nil {
			t.Fatalf("%s: %v", g, err)
		}
		if id, n := slot(b1, 1); id != 3 || n != 3 {
			t.Fatalf("%s: new slot = %d ×%d", g, id, n)
		}
		// The same item tops its stack up.
		if err := apply(3, 2); err != nil {
			t.Fatal(err)
		}
		if id, n := slot(b1, 1); id != 3 || n != 5 {
			t.Fatalf("%s: top-up = %d ×%d", g, id, n)
		}
		if id, _ := slot(b1, 2); id != 0 {
			t.Fatalf("%s: a top-up took a new slot", g)
		}
		// A stack stops at 999; the rest goes into a new slot.
		put(1, 3, 995)
		if err := apply(3, 10); err != nil {
			t.Fatal(err)
		}
		if _, n := slot(b1, 1); n != 999 {
			t.Fatalf("%s: capped stack = %d", g, n)
		}
		if id, n := slot(b1, 2); id != 3 || n != 6 {
			t.Fatalf("%s: overflow = %d ×%d", g, id, n)
		}
		// A full PC takes nothing: not even the top-up.
		for i := range pcSlots {
			put(i, uint16(100+i), 998)
		}
		if err := apply(100, 5); !errors.Is(err, ErrPCFull) {
			t.Fatalf("%s: full PC = %v", g, err)
		}
		if _, n := slot(b1, 0); n != 998 {
			t.Fatalf("%s: a full PC was written: %d", g, n)
		}
		// ...unless the top-up alone fits.
		if err := apply(100, 1); err != nil {
			t.Fatalf("%s: top-up in a full PC = %v", g, err)
		}
		if _, n := slot(b1, 0); n != 999 {
			t.Fatalf("%s: top-up in a full PC = %d", g, n)
		}
	}

	// Emerald before its SaveBlock1 pointer is set: no game.
	if _, err := PCItems(Emerald, memory{}.read, 3, 1); !errors.Is(err, ErrNoGame) {
		t.Fatalf("no pointer = %v", err)
	}
}
