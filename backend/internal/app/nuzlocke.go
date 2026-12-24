package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/nuzlocke"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// rules is what the Nuzlocke hook needs from the other modules; brain.go fills it, tests fake it.
type rules struct {
	run       func(context.Context, int64) (runs.Run, error)
	pib       func(context.Context, int64) (pibs.Pib, error)
	clear     func(ctx context.Context, run int64, mode string) (bool, error) // ev:game's cleared (runs.Clear): the Pibs' reader makes a Rookie Experienced
	end       func(ctx context.Context, run int64, reason string) error       // ev:game's game_over (runs.End): the Pibs' reader clears the mode
	alert     func(ctx context.Context, pib int64, kind alerts.Kind, text, ref string) (alerts.Alert, error)
	world     func(ctx context.Context, cart int64) (nuzlocke.World, bool)
	write     func(pib int64, gone []gen3.Key) (int, error)     // fleet.Nuzlocke
	giveDitto func(pib int64) error                             // fleet.GiftHMDitto: Lv. 1 Shiny HM Ditto into PC Box 1
	endGame   func(pib int64) error                             // fleet.End: the console of an ended run goes
	toast     func(pib int64, text string)                      // on the game screen (fleet.Notify)
	send      func(pib int64, v any)                            // the live socket
	invaded   func(pib int64) bool                              // link.Battling: an invasion or live PvP battle is on
	block     func(pib int64, used []uint8, allow uint32) error // fleet.CatchBlock: the patched game's catch block
	svc       *nuzlocke.Service
	retry     time.Duration                                       // between tries of a write while the player is not free; 3 s
	attempts  int                                                 // tries per delivery; 10
	record    func(kind string, pib, run int64, d map[string]any) // ev:delivery: the writes asked and how they went; nil: none
	// step is the rules' result for the report appended as id (ev:game's Nuzlocke reader applied it):
	// false when there is none (not appended, not the reader's, too late). Nil (tests): the hook runs
	// the rules itself (svc.Report).
	step func(ctx context.Context, id string) (nuzlocke.Result, bool)
}

// panel is the live message for /play's Nuzlocke panel: {"t": "nuzlocke", "on": true, "status":
// {...}, "died": true when the Graveyard grew, "newGame": true when a new game started the run's
// Nuzlocke over}; {"t": "nuzlocke", "on": false} takes it down (the game was cleared, the mode changed).
type panel struct {
	T       string          `json:"t"`
	On      bool            `json:"on"`
	Status  nuzlocke.Status `json:"status"`
	Died    bool            `json:"died,omitempty"`
	NewGame bool            `json:"newGame,omitempty"`
}

// nuzlockeHook is the recorder's hook for the game clear and the Nuzlocke rules. On every report:
// a run that just entered the Hall of Fame is cleared once (its mode kept for the rates; a Rookie
// becomes Experienced: ev:game's cleared, a USOABDNTT run's rules stop), and a USOABDNTT run not cleared gets the
// rules (nuzlocke.Step): toasts on the game screen, the panel on /play when it changed, the game's
// writes delivered (deliver; tests call it to wait for one), and on game over the run ends. Only
// the recorder goroutine calls it, with the report's ev:game id ("": not appended).
func nuzlockeHook(x rules) (hook func(context.Context, int64, gen3.Snapshot, string), deliver func(pib, run int64)) {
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
		rec := func(kind string, d map[string]any) {
			if x.record != nil {
				d["what"] = "tidy"
				x.record(kind, pib, run, d)
			}
		}
		asked := false
		var err error
		defer func() { // each ask has its outcome
			if asked && err != nil {
				rec("failed", map[string]any{"error": err.Error()})
			}
		}()
		for try := 0; try < x.attempts; try++ {
			if !ruled(x, pib, run) {
				return
			}
			res, ok := x.svc.Last(run)
			needTidy := len(res.Remove) > 0 || res.Refill
			needDitto := res.GiveDitto && x.giveDitto != nil
			if !ok || res.Over || !needTidy && !needDitto {
				return
			}
			if needDitto {
				err = x.giveDitto(pib)
				switch {
				case err == nil:
					if x.record != nil {
						x.record("delivered", pib, run, map[string]any{"what": "hmditto"})
					}
					x.toast(pib, "Mr. Slave (Lv. 1 Shiny Ditto) was placed in your PC to handle HMs!")
					if !needTidy {
						return
					}
				case errors.Is(err, fleet.ErrNotNow):
					time.Sleep(x.retry)
					continue
				default:
					slog.Warn("nuzlocke: give hm ditto failed", "pib", pib, "run", run, "err", err)
					if !needTidy {
						return
					}
				}
			}
			if !needTidy {
				return
			}
			if !asked {
				asked = true
				rec("asked", map[string]any{"remove": res.Remove, "refill": res.Refill})
			}
			var moved int
			moved, err = x.write(pib, res.Remove)
			switch {
			case err == nil:
				rec("delivered", map[string]any{"moved": moved})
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
	setBlock := blocks(x.block)
	parties := map[int64][]gen3.Key{} // each Pib's party at the last report: a change refreshes /play's party card
	hook = func(ctx context.Context, run int64, snap gen3.Snapshot, id string) {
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
		down := func() {
			x.svc.Forget(run)
			delete(parties, r.PibID)
			if _, up := last[r.PibID]; up {
				delete(last, r.PibID)
				x.send(r.PibID, panel{T: "nuzlocke"})
				setBlock(r.PibID, nil, 0) // a console still on the patched ROM blocks nothing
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
		var res nuzlocke.Result
		if x.step != nil { // the reader ran the rules on the report: its result (none on a game clear's)
			var ok bool
			if snap.GameClear {
				return
			}
			if res, ok = x.step(ctx, id); !ok {
				return
			}
		} else if res, err = x.svc.Report(ctx, run, snap, w, x.invaded(r.PibID)); err != nil {
			slog.Error("nuzlocke rules", "run", run, "err", err) // the next report reads it again
			return
		}
		for _, t := range res.Toasts {
			x.toast(r.PibID, t)
		}
		setBlock(r.PibID, res.Used, res.Allow)
		keys := make([]gen3.Key, len(snap.Party))
		for i, m := range snap.Party {
			keys[i] = m.Key()
		}
		if old, seen := parties[r.PibID]; seen && !slices.Equal(old, keys) {
			x.send(r.PibID, map[string]any{"t": "party"}) // the brain took some out or refilled it: /play reloads it now
		}
		parties[r.PibID] = keys
		if res.Over {
			gameOver(ctx, x, r)
			delete(last, r.PibID)
			return
		}
		pn := panel{T: "nuzlocke", On: true, Status: res.Status, Died: len(res.Graves) > 0, NewGame: res.NewGame}
		if l, up := last[r.PibID]; !up || pn.Died || pn.NewGame || !reflect.DeepEqual(l, pn) {
			x.send(r.PibID, pn)
			pn.Died, pn.NewGame = false, false
			last[r.PibID] = pn
		}
		if len(res.Remove) > 0 || res.Refill || (res.GiveDitto && x.giveDitto != nil) {
			go deliver(r.PibID, run)
		}
	}
	return hook, deliver
}

// blocks keeps each Pib's console's catch block as the latest report has it: sent through send
// (fleet.CatchBlock) when it changes, one send per Pib at a time, the latest value; a failed send is
// tried again at the next report. The worker keeps it over console restarts, and the play socket's
// cart carries it to a new placement (cartOf).
func blocks(send func(pib int64, used []uint8, allow uint32) error) func(pib int64, used []uint8, allow uint32) {
	type block struct {
		used  string
		allow uint32
	}
	var mu sync.Mutex
	want, sent, busy := map[int64]block{}, map[int64]block{}, map[int64]bool{}
	return func(pib int64, used []uint8, allow uint32) {
		mu.Lock()
		defer mu.Unlock()
		want[pib] = block{string(used), allow}
		if s, ok := sent[pib]; busy[pib] || ok && s == want[pib] {
			return
		}
		busy[pib] = true
		go func() {
			for {
				mu.Lock()
				b := want[pib]
				if s, ok := sent[pib]; ok && s == b {
					delete(busy, pib)
					mu.Unlock()
					return
				}
				mu.Unlock()
				err := send(pib, []uint8(b.used), b.allow)
				mu.Lock()
				if err != nil { // not placed, no worker: the next report sends it again
					delete(sent, pib)
					delete(busy, pib)
					mu.Unlock()
					return
				}
				sent[pib] = b
				mu.Unlock()
			}
		}()
	}
}

// catchBlock is rules.block: fleet.CatchBlock, each send asked and its outcome on ev:delivery.
func catchBlock(send func(pib int64, used []uint8, allow uint32) error, rec func(string, int64, int64, map[string]any)) func(int64, []uint8, uint32) error {
	return func(pib int64, used []uint8, allow uint32) error {
		areas := make([]int, len(used)) // numbers, not base64
		for i, a := range used {
			areas[i] = int(a)
		}
		rec("asked", pib, 0, map[string]any{"what": "catch_block", "used": areas, "allow": allow})
		err := send(pib, used, allow)
		if err != nil {
			rec("failed", pib, 0, map[string]any{"what": "catch_block", "error": err.Error()})
		} else {
			rec("delivered", pib, 0, map[string]any{"what": "catch_block"})
		}
		return err
	}
}

// champion is the game clear's word to the Pib: a Rookie becomes Experienced; a USOABDNTT run's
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

// ruled says whether run is still under the Nuzlocke rules: active, not cleared, its Pib USOABDNTT.
func ruled(x rules, pib, run int64) bool {
	ctx := context.Background()
	r, err := x.run(ctx, run)
	if err != nil || !r.Active || r.ClearedAt != nil {
		return false
	}
	p, err := x.pib(ctx, pib)
	return err == nil && p.Mode == "nuzlocke"
}

// gameOver ends a USOABDNTT run with no living Pokémon: the run ends (its Points and turf stay), the
// mode is cleared so any can be picked (both ev:game's game_over), the Pib's tabs go to the Game over
// screen, the console goes.
func gameOver(ctx context.Context, x rules, r runs.Run) {
	if err := x.end(ctx, r.ID, "nuzlocke"); err != nil {
		slog.Error("game over: run not ended", "run", r.ID, "err", err) // the next report finds it again
		return
	}
	x.svc.Forget(r.ID)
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
