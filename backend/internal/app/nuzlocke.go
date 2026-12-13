package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"sync"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/nuzlocke"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/worker"
)

// rules is what the Nuzlocke hook needs from the other modules; brain.go fills it, tests fake it.
type rules struct {
	run      func(context.Context, int64) (runs.Run, error)
	pib      func(context.Context, int64) (pibs.Pib, error)
	clear    func(ctx context.Context, run int64, mode string) (bool, error)
	end      func(ctx context.Context, run int64, reason string) error
	setMode  func(ctx context.Context, pib int64, mode string) (pibs.Pib, error)
	alert    func(ctx context.Context, pib int64, kind alerts.Kind, text, ref string) (alerts.Alert, error)
	world    func(ctx context.Context, cart int64) (nuzlocke.World, bool)
	write    func(pib int64, gone []gen3.Key, names []worker.Named) (int, error) // fleet.Nuzlocke
	endGame  func(pib int64) error                                               // fleet.End: the console of an ended run goes
	toast    func(pib int64, text string)                                        // on the game screen (fleet.Notify)
	send     func(pib int64, v any)                                              // the live socket
	invaded  func(pib int64) bool                                                // link.Battling: an invasion or live PvP battle is on
	svc      *nuzlocke.Service
	retry    time.Duration // between tries of a write while the player is not free; 3 s
	attempts int           // tries per delivery; 10
}

// panel is the live message for /play's Nuzlocke panel: {"t": "nuzlocke", "on": true, "status":
// {...}, "unnamed": [...], "died": true when the Graveyard grew}; {"t": "nuzlocke", "on": false} takes
// it down (the game was cleared, the mode changed).
type panel struct {
	T       string             `json:"t"`
	On      bool               `json:"on"`
	Status  nuzlocke.Status    `json:"status"`
	Unnamed []nuzlocke.Unnamed `json:"unnamed"`
	Died    bool               `json:"died,omitempty"`
}

// nuzlockeHook is the recorder's hook for the game clear and the Nuzlocke rules. On every report:
// a run that just entered the Hall of Fame is cleared once (its mode kept for the rates; a Rookie
// becomes Experienced, a Never Taxi run's rules stop), and a Never Taxi run not cleared gets the
// rules (nuzlocke.Step): toasts on the game screen, the panel on /play when it changed, the game's
// writes delivered (deliver), and on game over the run ends. Only the recorder goroutine calls it.
func nuzlockeHook(x rules) (hook func(context.Context, int64, gen3.Snapshot), deliver func(pib, run int64)) {
	var mu sync.Mutex
	busy := map[int64]bool{}
	deliver = func(pib, run int64) {
		mu.Lock()
		if busy[pib] {
			mu.Unlock()
			return
		}
		busy[pib] = true
		mu.Unlock()
		defer func() {
			mu.Lock()
			delete(busy, pib)
			mu.Unlock()
		}()
		for try := 0; try < x.attempts; try++ {
			if !ruled(x, pib, run) {
				return
			}
			res, ok := x.svc.Last(run)
			if !ok || res.Over || len(res.Remove) == 0 && !res.Refill && len(res.Names) == 0 {
				return
			}
			var names []worker.Named
			for k, b := range res.Names {
				names = append(names, worker.Named{Key: k, Name: b})
			}
			moved, err := x.write(pib, res.Remove, names)
			switch {
			case err == nil:
				if moved > 0 {
					x.toast(pib, fmt.Sprintf("Your party is gone: %d Pokémon came from the PC", moved))
				}
				return // the next report shows what is left
			case errors.Is(err, fleet.ErrNotNow):
				time.Sleep(x.retry) // a battle's end, a menu: soon free again
			default: // not running, no worker: the next report tries again
				return
			}
		}
	}
	last := map[int64]panel{} // what each Pib's panel shows
	hook = func(ctx context.Context, run int64, snap gen3.Snapshot) {
		r, err := x.run(ctx, run)
		if err != nil {
			slog.Error("nuzlocke: run", "run", run, "err", err)
			return
		}
		if !r.Active {
			return
		}
		p, err := x.pib(ctx, r.PibID)
		if err != nil {
			slog.Error("nuzlocke: pib", "pib", r.PibID, "err", err)
			return
		}
		if snap.GameClear && r.ClearedAt == nil {
			if ok, err := x.clear(ctx, run, p.Mode); err != nil {
				slog.Error("game clear not recorded", "run", run, "err", err) // the next report tries again
				return
			} else if ok {
				champion(ctx, x, r, p)
				now := time.Now()
				r.ClearedAt = &now
			}
		}
		if r.ClearedAt != nil && p.Mode == "rookie" { // a Champion; tried again at each report until it holds
			if _, err := x.setMode(ctx, p.ID, "experienced"); err != nil {
				slog.Error("champion: rookie not made experienced", "pib", p.ID, "err", err)
			}
		}
		down := func() {
			x.svc.Forget(run)
			if _, up := last[r.PibID]; up {
				delete(last, r.PibID)
				x.send(r.PibID, panel{T: "nuzlocke"})
			}
		}
		if p.Mode != "nuzlocke" || r.ClearedAt != nil {
			down()
			return
		}
		w, ok := x.world(ctx, r.CartridgeID)
		if !ok {
			return
		}
		res, err := x.svc.Report(ctx, run, snap, w, x.invaded(r.PibID))
		if err != nil {
			slog.Error("nuzlocke rules", "run", run, "err", err) // the next report reads it again
			return
		}
		for _, t := range res.Toasts {
			x.toast(r.PibID, t)
		}
		if res.Over {
			gameOver(ctx, x, r)
			delete(last, r.PibID)
			return
		}
		pn := panel{T: "nuzlocke", On: true, Status: res.Status, Unnamed: res.Unnamed, Died: len(res.Graves) > 0}
		if pn.Unnamed == nil {
			pn.Unnamed = []nuzlocke.Unnamed{}
		}
		if l, up := last[r.PibID]; !up || pn.Died || !reflect.DeepEqual(l, pn) {
			x.send(r.PibID, pn)
			pn.Died = false
			last[r.PibID] = pn
		}
		if len(res.Remove) > 0 || res.Refill || len(res.Names) > 0 {
			go deliver(r.PibID, run)
		}
	}
	return hook, deliver
}

// champion is the game clear's word to the Pib: a Rookie becomes Experienced; a Never Taxi run's
// rules end; an Experienced Pib is told their turf weighs more.
func champion(ctx context.Context, x rules, r runs.Run, p pibs.Pib) {
	text := "You beat the Champion! Your turf counts ×1.2 from now on."
	switch p.Mode {
	case "rookie": // the hook makes them Experienced
		text = "You beat the Champion! You're Experienced now."
	case "nuzlocke":
		x.svc.Forget(r.ID)
		text = "You beat the Champion! The Nuzlocke rules are over."
	}
	x.toast(p.ID, text)
	if _, err := x.alert(ctx, p.ID, alerts.Champion, text, fmt.Sprint(r.ID)); err != nil {
		slog.Error("champion alert", "pib", p.ID, "err", err)
	}
}

// ruled says whether run is still under the Nuzlocke rules: active, not cleared, its Pib Never Taxi.
func ruled(x rules, pib, run int64) bool {
	ctx := context.Background()
	r, err := x.run(ctx, run)
	if err != nil || !r.Active || r.ClearedAt != nil {
		return false
	}
	p, err := x.pib(ctx, pib)
	return err == nil && p.Mode == "nuzlocke"
}

// gameOver ends a Never Taxi run with no living Pokémon: the run ends (its Points and turf stay), the
// mode is cleared so any can be picked, the Pib's tabs go to the Game over screen, the console goes.
func gameOver(ctx context.Context, x rules, r runs.Run) {
	if err := x.end(ctx, r.ID, "nuzlocke"); err != nil {
		slog.Error("game over: run not ended", "run", r.ID, "err", err) // the next report finds it again
		return
	}
	x.svc.Forget(r.ID)
	if _, err := x.setMode(ctx, r.PibID, ""); err != nil {
		slog.Error("game over: mode not cleared", "pib", r.PibID, "err", err)
	}
	x.send(r.PibID, map[string]any{"t": "gameover", "run": r.ID})
	go func() {
		if err := x.endGame(r.PibID); err != nil {
			slog.Warn("game over: console not ended", "pib", r.PibID, "err", err)
		}
	}()
}

// nuzlockeWorld reads a cartridge's areas and species names once (rules.world, the Nuzlocke page).
// ponytail: never evicted, a few kB per cartridge; one lock over the first read of a ROM.
func nuzlockeWorld(cs *carts.Service) func(context.Context, int64) (nuzlocke.World, bool) {
	var mu sync.Mutex
	cache := map[int64]nuzlocke.World{}
	return func(ctx context.Context, cart int64) (nuzlocke.World, bool) {
		mu.Lock()
		defer mu.Unlock()
		if w, ok := cache[cart]; ok {
			return w, true
		}
		rom, err := cs.Load(ctx, cart)
		if err != nil {
			slog.Error("nuzlocke: cartridge not loaded", "cartridge", cart, "err", err)
			return nuzlocke.World{}, false
		}
		a, ok1 := gen3.ReadAreas(rom)
		n, ok2 := gen3.ReadNames(rom)
		r, ok3 := gen3.Identify(rom)
		if !ok1 || !ok2 || !ok3 {
			return nuzlocke.World{}, false
		}
		cache[cart] = nuzlocke.World{Game: r.Game, Areas: a, Species: n.Species}
		return cache[cart], true
	}
}
