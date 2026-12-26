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
	sent, cards := map[int64][]guide.BattleAdvice{}, map[int64][]guide.FoeCard{}
	n := gen3.Names{Species: make([]string, 412), Moves: make([]gen3.Move, 355)}
	hook, up, clear := battleLive(func(_ context.Context, run int64) (runs.Run, error) {
		return runs.Run{ID: run, PibID: run, CartridgeID: 9, Active: true}, nil
	}, func(_ context.Context, pib int64) (pibs.Pib, error) {
		return who[pib], nil
	}, func(_ context.Context, cart int64) (gen3.Names, bool) {
		if cart != 9 {
			t.Fatalf("names of cartridge %d", cart)
		}
		return n, true
	}, func(_ context.Context, dex uint16) string { return map[uint16]string{74: "D"}[dex] },
		func(_ context.Context, _ runs.Side, _ uint16) bool { return false }, func(pib int64, v any) {
			switch v := v.(type) {
			case guide.BattleAdvice:
				sent[pib] = append(sent[pib], v)
			case guide.FoeCard:
				cards[pib] = append(cards[pib], v)
			}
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
	for _, pib := range []int64{2, 3} { // no panel was sent, so no off either
		if s := sent[pib]; len(s) != 0 {
			t.Errorf("pib %d got %+v", pib, s)
		}
	}
	for _, pib := range []int64{1, 2, 3} { // the foe card: every mode, on then off
		if c := cards[pib]; len(c) != 2 || !c[0].On || c[1].On || c[0].Foes[0].Dex != 74 || c[0].Foes[0].Tier != "D" || c[0].Foes[0].DexBadge != "team-new" {
			t.Errorf("pib %d cards %+v", pib, c)
		}
	}
	// Advice turned off mid-battle: the next change takes the panel down, the card stays.
	sent, cards = map[int64][]guide.BattleAdvice{}, map[int64][]guide.FoeCard{}
	hook(ctx, 1, on)
	if u := up(1); len(u) != 2 || !u[0].(guide.FoeCard).On || !u[1].(guide.BattleAdvice).On { // a tab opened now gets both
		t.Errorf("up = %+v", u)
	}
	who[1] = pibs.Pib{ID: 1, Mode: "rookie"}
	hurt := gen3.Snapshot{Battle: gen3.Battle{On: true, Wild: true, Mons: []gen3.BattleMon{{Foe: true, Species: 74, Info: gen3.FoeInfo{HP: 3}}}}}
	hook(ctx, 1, hurt)
	hook(ctx, 1, gen3.Snapshot{})
	if s, c := sent[1], cards[1]; len(s) != 2 || !s[0].On || s[1].On || len(c) != 3 || !c[1].On || c[1].Foes[0].HP != 3 || c[2].On {
		t.Errorf("advice off mid-battle: advice %+v cards %+v", s, c)
	}
	if u := up(1); len(u) != 0 {
		t.Errorf("up after the battle = %+v", u)
	}
	// Explicit clear (game over / start over / console reset) takes down both card and advice.
	sent, cards = map[int64][]guide.BattleAdvice{}, map[int64][]guide.FoeCard{}
	who[1] = pibs.Pib{ID: 1, Mode: "rookie", Advice: true}
	hook(ctx, 1, on)
	clear(1)
	clear(1) // idempotent once cleared
	if s, c := sent[1], cards[1]; len(s) != 2 || !s[0].On || s[1].On || len(c) != 2 || !c[0].On || c[1].On {
		t.Errorf("clear mid-battle: advice %+v cards %+v", s, c)
	}
	if u := up(1); len(u) != 0 {
		t.Errorf("up after clear = %+v", u)
	}
}

// A Pib that switches runs mid-battle: the other run's report without a battle takes the panel down.
func TestBattleAdviceRunSwitch(t *testing.T) {
	var sent []guide.BattleAdvice
	adv := true
	n := gen3.Names{Species: make([]string, 412), Moves: make([]gen3.Move, 355)}
	hook, _, _ := battleLive(func(_ context.Context, run int64) (runs.Run, error) {
		return runs.Run{ID: run, PibID: 7, CartridgeID: 9, Active: true}, nil // runs 1 and 2: Pib 7's
	}, func(context.Context, int64) (pibs.Pib, error) {
		return pibs.Pib{ID: 7, Mode: "rookie", Advice: adv}, nil
	}, func(context.Context, int64) (gen3.Names, bool) { return n, true }, func(context.Context, uint16) string { return "" },
		func(context.Context, runs.Side, uint16) bool { return true },
		func(_ int64, v any) {
			if a, ok := v.(guide.BattleAdvice); ok {
				sent = append(sent, a)
			}
		})
	ctx := context.Background()
	on := gen3.Snapshot{Battle: gen3.Battle{On: true, Wild: true, Mons: []gen3.BattleMon{{Foe: true, Species: 74}}}}
	hook(ctx, 1, on)
	hook(ctx, 2, gen3.Snapshot{}) // run 2 has no battle: run 1's panel goes
	hook(ctx, 2, gen3.Snapshot{})
	hook(ctx, 1, gen3.Snapshot{})
	if len(sent) != 2 || !sent[0].On || sent[1].On {
		t.Fatalf("run switch sent %+v", sent)
	}
	// Advice off in the battle, on again: the next change (a turn: the foe's HP) shows it.
	sent, adv = nil, false
	hook(ctx, 1, on)
	adv = true
	hook(ctx, 1, on)
	hook(ctx, 1, gen3.Snapshot{Battle: gen3.Battle{On: true, Wild: true, Mons: []gen3.BattleMon{{Foe: true, Species: 74, Info: gen3.FoeInfo{HP: 3}}}}})
	if len(sent) != 1 || !sent[0].On {
		t.Fatalf("advice back on sent %+v", sent)
	}
}
