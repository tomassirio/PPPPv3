package app

import (
	"context"
	"log/slog"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/guide"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// battleOff clears a battle advice panel.
var battleOff = guide.BattleAdvice{T: "battle"}

// battleAdvice is the recorder's hook for battle advice: when a run's battle changes it sends the
// Pib's tabs the advice, a Rookie with advice on only. A panel that was sent is always taken down
// (the battle ends, or the Pib's other run reports no battle), so it never sticks. ponytail: a tab
// that connects mid-battle sees the panel from the next change (a switch-in, a learned move); add
// it to the live hello if Rookies miss it. Turning advice on mid-battle shows it at the next
// report (within 30 s). A mode change mid-battle leaves a sent panel until the battle ends.
func battleAdvice(runOf func(context.Context, int64) (runs.Run, error), pibOf func(context.Context, int64) (pibs.Pib, error),
	names func(context.Context, int64) (gen3.Names, bool), send func(int64, any)) func(context.Context, int64, gen3.Snapshot) {
	type shown struct {
		run int64
		b   gen3.Battle
	}
	// Only the recorder goroutine calls this. last: the panel each Pib has up, one entry per Pib;
	// owner: a run's Pib (never changes; a few bytes per run, never evicted).
	last, owner := map[int64]shown{}, map[int64]int64{}
	return func(ctx context.Context, run int64, snap gen3.Snapshot) {
		b := snap.Battle
		if pib, ok := owner[run]; ok {
			l, up := last[pib]
			if up && l.run == run && b.Equal(l.b) || !up && !b.On {
				return
			}
		}
		r, err := runOf(ctx, run)
		if err != nil {
			slog.Error("battle advice: run", "run", run, "err", err)
			return // the next report tries again
		}
		owner[run] = r.PibID
		l, up := last[r.PibID]
		if !b.On {
			if up {
				delete(last, r.PibID)
				send(r.PibID, battleOff)
			}
			return
		}
		if up && l.run == run && b.Equal(l.b) {
			return
		}
		p, err := pibOf(ctx, r.PibID)
		if err != nil {
			slog.Error("battle advice: pib", "pib", r.PibID, "err", err)
			return
		}
		if p.Mode != "rookie" || !p.Advice || !r.Active {
			return
		}
		n, ok := names(ctx, r.CartridgeID)
		if !ok {
			return
		}
		a := guide.Advice(b, snap.Owned, n)
		send(r.PibID, a)
		if a.On {
			last[r.PibID] = shown{run, b}
		} else { // nothing to show (a Safari battle with nothing to catch): the panel is down
			delete(last, r.PibID)
		}
	}
}

// battleNames reads a cartridge's names for battle advice, once per cartridge. ponytail: never
// evicted, a few kB per cartridge; only the recorder goroutine calls it, so no lock.
func battleNames(cs *carts.Service) func(context.Context, int64) (gen3.Names, bool) {
	cache := map[int64]gen3.Names{}
	return func(ctx context.Context, cart int64) (gen3.Names, bool) {
		if n, ok := cache[cart]; ok {
			return n, true
		}
		rom, err := cs.Load(ctx, cart)
		if err != nil {
			slog.Error("battle advice: cartridge not loaded", "cartridge", cart, "err", err)
			return gen3.Names{}, false
		}
		n, ok := gen3.ReadNames(rom)
		if ok {
			cache[cart] = n
		}
		return n, ok
	}
}
