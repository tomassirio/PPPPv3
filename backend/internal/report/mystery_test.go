package report

import (
	"context"
	"errors"
	"testing"
)

// A Mystery Gift is an item of the list (qty 1–99) or a Pokémon (No. 1–386, level 1–100), never both.
func TestMysteryRefusesBadGifts(t *testing.T) {
	s := &Service{}
	for _, g := range [][4]int{{0, 0, 0, 0}, {9999, 1, 0, 0}, {rareCandy, 0, 0, 0}, {rareCandy, 100, 0, 0}, {rareCandy + 65536, 1, 0, 0},
		{0, 0, 387, 5}, {0, 0, 25, 0}, {0, 0, 25, 101}, {rareCandy, 1, 25, 5}} {
		if err := s.Mystery(context.Background(), 1, nil, g[0], g[1], g[2], g[3]); !errors.Is(err, ErrBadGift) {
			t.Errorf("%v: %v, want ErrBadGift", g, err)
		}
	}
	if len(MysteryItems()) != len(itemNames) {
		t.Error("the item list is not the report's items")
	}
}
