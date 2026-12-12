package app

import (
	"context"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/guide"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func TestBattleAdvice(t *testing.T) {
	who := map[int64]pibs.Pib{ // run id = pib id
		1: {ID: 1, Mode: "rookie", Advice: true},
		2: {ID: 2, Mode: "rookie", Advice: false},
		3: {ID: 3, Mode: "experienced", Advice: true},
	}
	sent := map[int64][]guide.BattleAdvice{}
	n := gen3.Names{Species: make([]string, 412), Moves: make([]gen3.Move, 355)}
	hook := battleAdvice(func(_ context.Context, run int64) (runs.Run, error) {
		return runs.Run{ID: run, PibID: run, CartridgeID: 9, Active: true}, nil
	}, func(_ context.Context, pib int64) (pibs.Pib, error) {
		return who[pib], nil
	}, func(_ context.Context, cart int64) (gen3.Names, bool) {
		if cart != 9 {
			t.Fatalf("names of cartridge %d", cart)
		}
		return n, true
	}, func(pib int64, v any) {
		sent[pib] = append(sent[pib], v.(guide.BattleAdvice))
	})
	ctx := context.Background()
	on := gen3.Snapshot{Battle: gen3.Battle{On: true, Wild: true, Mons: []gen3.BattleMon{{Foe: true, Species: 74}}}}
	for _, run := range []int64{1, 2, 3} {
		hook(ctx, run, gen3.Snapshot{}) // before any battle: nothing changed
		hook(ctx, run, on)
		hook(ctx, run, on) // the same battle again: nothing new
		hook(ctx, run, gen3.Snapshot{})
	}
	if s := sent[1]; len(s) != 2 || !s[0].On || s[1].On {
		t.Errorf("rookie with advice got %+v", s)
	}
	for _, pib := range []int64{2, 3} { // off only: the panel never sticks
		if s := sent[pib]; len(s) != 1 || s[0].On {
			t.Errorf("pib %d got %+v", pib, s)
		}
	}
}
