package app

import (
	"context"
	"log/slog"
	"sync"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/guide"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// battleOff clears a battle advice panel; foeOff brings the Here card back.
var (
	battleOff = guide.BattleAdvice{T: "battle"}
	foeOff    = guide.FoeCard{T: "foe"}
)

// battleLive is the recorder's hook for the battle on screen: when a run's battle changes it sends
// the Pib's tabs the foe card (every mode) and battle advice (a Rookie with advice on only). Whatever
// was sent is always taken down (the battle ends, the run ends/resets, or the Pib's other run reports
// no battle), so it never sticks; advice turned off or a mode change mid-battle takes the advice down
// at the next change; turning it on mid-battle shows it at the next change (a turn: the foe's HP).
// up is what a Pib has up now, for the live hello: a tab opened mid-battle shows it at once.
// clear takes down any shown card and advice for a Pib (on game over, start over, or console reset).
func battleLive(runOf func(context.Context, int64) (runs.Run, error), pibOf func(context.Context, int64) (pibs.Pib, error),
	names func(context.Context, int64) (gen3.Names, bool), tier func(context.Context, uint16) string,
	sideCaught func(context.Context, runs.Side, uint16) bool,
	send func(int64, any)) (hook func(context.Context, int64, gen3.Snapshot), up func(int64) []any, clear func(int64)) {
	type shown struct {
		run    int64
		b      gen3.Battle
		advice bool  // an advice panel is up too
		sent   []any // the card and the advice as sent, for the hello
	}
	// last (what each Pib has up, one entry per Pib) is protected by mu because hook runs on the
	// recorder goroutine while up (hello) and clear (game over / reset) run on request goroutines.
	// owner: a run's Pib (only touched by hook; never changes; a few bytes per run, never evicted).
	var mu sync.Mutex
	last, owner := map[int64]shown{}, map[int64]int64{}
	up = func(pib int64) []any {
		mu.Lock()
		defer mu.Unlock()
		return last[pib].sent
	}
	clear = func(pib int64) {
		mu.Lock()
		l, ok := last[pib]
		if ok {
			delete(last, pib)
		}
		mu.Unlock()
		if ok {
			send(pib, foeOff)
			if l.advice {
				send(pib, battleOff)
			}
		}
	}
	hook = func(ctx context.Context, run int64, snap gen3.Snapshot) {
		b := snap.Battle
		if pib, ok := owner[run]; ok {
			mu.Lock()
			l, up := last[pib]
			mu.Unlock()
			if up && l.run == run && b.Equal(l.b) || !up && !b.On {
				return
			}
		}
		r, err := runOf(ctx, run)
		if err != nil {
			slog.Error("battle card: run", "run", run, "err", err)
			return // the next report tries again
		}
		owner[run] = r.PibID
		mu.Lock()
		l, up := last[r.PibID]
		mu.Unlock()
		down := func() {
			clear(r.PibID)
		}
		if !b.On || !r.Active {
			down()
			return
		}
		if up && l.run == run && b.Equal(l.b) {
			return
		}
		n, ok := names(ctx, r.CartridgeID)
		if !ok {
			return
		}
		card := guide.Foes(b, n)
		if !card.On {
			down()
			return
		}
		p, err := pibOf(ctx, r.PibID)
		if err != nil {
			slog.Error("battle advice: pib", "pib", r.PibID, "err", err)
		}
		nuz := err == nil && p.Mode == "nuzlocke" && r.ClearedAt == nil
		for i := range card.Foes {
			dex := uint16(card.Foes[i].Dex)
			card.Foes[i].Tier = tier(ctx, dex)
			if card.Wild {
				sc := true
				if sideCaught != nil {
					sc = sideCaught(ctx, r.Side, dex)
				}
				card.Foes[i].DexBadge = guide.FoeDexBadge(dex, snap.Owned, sc, nuz)
			}
		}
		send(r.PibID, card)
		s := shown{run: run, b: b, sent: []any{card}}
		if err == nil && p.Mode == "rookie" && p.Advice && !b.Tutorial {
			a := guide.Advice(b, snap.Owned, n)
			send(r.PibID, a) // off for a Safari battle with nothing to catch: the panel is down
			if s.advice = a.On; a.On {
				s.sent = append(s.sent, a)
			}
		} else if up && l.advice {
			send(r.PibID, battleOff)
		}
		mu.Lock()
		last[r.PibID] = s
		mu.Unlock()
	}
	return hook, up, clear
}

// battleNames reads a cartridge's names for battle advice and the move-learning card, once per
// cartridge. ponytail: never evicted, a few kB per cartridge.
func battleNames(cs *carts.Service) func(context.Context, int64) (gen3.Names, bool) {
	var mu sync.Mutex
	cache := map[int64]gen3.Names{}
	return func(ctx context.Context, cart int64) (gen3.Names, bool) {
		mu.Lock()
		if n, ok := cache[cart]; ok {
			mu.Unlock()
			return n, true
		}
		mu.Unlock()
		rom, err := cs.Load(ctx, cart)
		if err != nil {
			slog.Error("battle advice: cartridge not loaded", "cartridge", cart, "err", err)
			return gen3.Names{}, false
		}
		n, ok := gen3.ReadNames(rom)
		if ok {
			mu.Lock()
			cache[cart] = n
			mu.Unlock()
		}
		return n, ok
	}
}
