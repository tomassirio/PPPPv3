package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/bits"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/veterans"
)

// vets is what the veterans' hook and delivery need; brain.go fills it, tests fake it.
type vets struct {
	run   func(context.Context, int64) (runs.Run, error)
	pib   func(context.Context, int64) (pibs.Pib, error)
	svc   *veterans.Service
	mon   func(pib int64, m gen3.Foreign) error      // fleet.GiftVet
	dex   func(pib int64, seen, caught []byte) error // fleet.GiftDex
	toast func(pib int64, text string)               // on the game screen (fleet.Notify)
	send  func(pib int64, v any)                     // the live socket: {"t": "veterans", ...}
	trust func(pib, run int64)                       // ev:game's dex_import: dex and score take the next torn-looking report whole
}

// vetApply is ev:game's veterans reader: each report stores its run's progress toward the
// milestones (the page's locks show it) and, once the run has entered the Hall of Fame (where the
// Nuzlocke rules end: a game over never takes a reward away), records its milestones at the report's
// time: the Hall of Fame itself, a Battle Tower record streak of 21 (either level, any battle mode),
// the Hoenn Pokédex complete as the game's diploma counts it (pokeemerald HasAllHoennMons: the first
// 200 Hoenn entries caught). The Hall of Fame is the report's game clear, or one stored before (an
// earlier report, or ev:game's cleared). A new milestone is sent and toasted live only (fx).
func vetApply(vs *veterans.Service, fx effects, l *later) func(context.Context, pgx.Tx, events.Event, gen3.Snapshot, gameReport) error {
	return func(ctx context.Context, tx pgx.Tx, e events.Event, snap gen3.Snapshot, _ gameReport) error {
		if e.Kind != "report" {
			return nil
		}
		p := veterans.Progress{Badges: bits.OnesCount8(snap.Badges), Tower: int(max(snap.Tower[0], snap.Tower[1])), Hoenn: hoennCaught(snap.Owned),
			HallOfFame: snap.GameClear}
		hof, err := vs.SetProgress(ctx, tx, e.Run, p)
		if err != nil || !hof {
			return err
		}
		kinds := []string{veterans.HallOfFame}
		if p.Tower >= 21 {
			kinds = append(kinds, veterans.Tower21)
		}
		if p.Hoenn == 200 {
			kinds = append(kinds, veterans.HoennDex)
		}
		for _, k := range kinds {
			fresh, err := vs.Reach(ctx, tx, e.At, e.Run, k)
			if err != nil {
				return err
			}
			if !fresh {
				continue
			}
			if fx.send != nil {
				l.add(func() { fx.send(e.Pib, map[string]any{"t": "veterans", "milestone": k}) })
			}
			if msg := reached[k]; msg != "" && fx.toast != nil {
				l.add(func() { fx.toast(e.Pib, msg) })
			}
		}
		return nil
	}
}

var reached = map[string]string{
	veterans.Tower21:  "21 in a row! AAAA's Pokédex is on its way",
	veterans.HoennDex: "Hoenn Pokédex complete! AAAA's Pokémon wait on the Veterans page",
}

// hoennCaught counts the diploma's Hoenn Pokédex caught: its first 200 entries.
func hoennCaught(owned [52]byte) (n int) {
	for _, d := range gen3.HoennDex[:200] {
		n += int(owned[(d-1)/8] >> ((d - 1) % 8) & 1)
	}
	return n
}

// vetDeliver writes a run's pending veteran rewards into its Pib's console: unlocked Pokédexes first,
// then withdrawals in the order asked. Not now (a battle, a menu) or not running: the next report
// tries again; boxes full: marked, tried again at each report. One delivery per Pib at a time: a
// call while one runs makes it go round once more (a withdrawal asked meanwhile is not left for the
// next report). It waits on the worker, so call it in its own goroutine. Each outcome is an
// ev:delivery event; the Pokédex's dex_import on ev:game goes first, as before.
func vetDeliver(x vets) func(pib, run int64) { return serial(vetDeliverOnce(x)) }

// serial runs once one call per Pib at a time; a call while one runs makes it run once more after.
func serial(once func(pib, run int64)) func(pib, run int64) {
	var mu sync.Mutex
	busy := map[int64]bool{} // a call runs; true: asked again meanwhile
	return func(pib, run int64) {
		mu.Lock()
		if _, ok := busy[pib]; ok {
			busy[pib] = true
			mu.Unlock()
			return
		}
		for again := true; again; {
			busy[pib] = false
			mu.Unlock()
			once(pib, run)
			mu.Lock()
			again = busy[pib]
		}
		delete(busy, pib)
		mu.Unlock()
	}
}

func vetDeliverOnce(x vets) func(pib, run int64) {
	return func(pib, run int64) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		p, err := x.pib(ctx, pib)
		if err != nil {
			return
		}
		mons, dexes, err := x.svc.Pending(ctx, run, p.Email)
		if err != nil {
			slog.Error("veterans: pending", "run", run, "err", err)
			return
		}
		changed := false
		defer func() {
			if changed {
				x.send(pib, map[string]any{"t": "veterans"})
			}
		}()
		for _, d := range dexes {
			x.trust(pib, run) // first: the report after the write may come at once
			if err := x.dex(pib, d.Seen, d.Caught); err != nil {
				if !notTried(err) {
					if err := x.svc.Failed(ctx, "vet_dex", run, d.Collection, err); err != nil {
						slog.Error("veterans: failure not recorded", "run", run, "err", err)
					}
				}
				return // the next report tries again
			}
			if err := x.svc.DexWritten(ctx, run, d.Collection); err != nil {
				slog.Error("veterans: pokédex written but not marked: it is written again", "run", run, "err", err)
				return
			}
			changed = true
			x.toast(pib, fmt.Sprintf("%s: %d species brought over", map[string]string{"v1": "AAAA's Pokédex", "v2": "Your v2 Pokédex"}[d.Source], d.N))
		}
		for _, m := range mons {
			err := x.mon(pib, m.Foreign)
			switch {
			case err == nil:
				if err := x.svc.Delivered(ctx, run, m.Mon); err != nil {
					slog.Error("veterans: pokémon delivered but not marked: it lands again", "run", run, "mon", m.Mon, "err", err)
					return
				}
				changed = true
				x.toast(pib, fmt.Sprintf("%s is in your PC", m.Name))
			case errors.Is(err, fleet.ErrBoxesFull):
				if err := x.svc.Full(ctx, run, m.Mon); err != nil {
					slog.Error("veterans: full not marked", "run", run, "err", err)
				}
				changed = true
				return
			default:
				if !notTried(err) {
					if err := x.svc.Failed(ctx, "vet_mon", run, m.Mon, err); err != nil {
						slog.Error("veterans: failure not recorded", "run", run, "err", err)
					}
				}
				return
			}
		}
	}
}

// vetNames is the Veterans page's words from the newest cartridge, Emerald first; read once.
func vetNames(cs *carts.Service) func(context.Context) veterans.Names {
	var mu sync.Mutex
	var cached *veterans.Names
	return func(ctx context.Context) veterans.Names {
		mu.Lock()
		defer mu.Unlock()
		if cached != nil {
			return *cached
		}
		for _, g := range []carts.Game{carts.GameEmerald, carts.GameRuby, carts.GameSapphire} {
			c, err := cs.ForGame(ctx, g)
			if err != nil {
				continue
			}
			rom, err := cs.Load(ctx, c.ID)
			if err != nil {
				continue
			}
			w, ok1 := gen3.Words(rom)
			items, ok2 := gen3.ItemNames(rom)
			if ok1 && ok2 {
				cached = &veterans.Names{Species: w.Pokemon, Moves: w.Moves, Items: items}
				return *cached
			}
		}
		return veterans.Names{}
	}
}
