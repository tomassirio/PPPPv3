package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/nuzlocke"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// fakeRules is a rules over one Pib and run, the Nuzlocke service on a real database.
type fakeRules struct {
	mu       sync.Mutex
	run      runs.Run
	pib      pibs.Pib
	toasts   []string
	sent     []any
	alerts   []string
	writes   [][]gen3.Key
	ended    string
	notNow   int // the first writes refused: the player is not free
	consoles int // consoles ended
	invaded  bool
	modeErr  int      // the first setMode calls fail
	endErr   error    // end fails
	blocks   []string // the catch blocks sent: used areas and allow, %v %X
	blockErr int      // the first block sends fail
}

func newFakeRules(t *testing.T, mode string) (*fakeRules, rules) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	if _, err := db.Exec(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ('ruby', '1.0', 'r')"); err != nil {
		t.Fatal(err)
	}
	cs, _ := carts.New(db, t.TempDir())
	ps := pibs.New(db)
	rs := runs.New(db, cs, ps)
	p, _ := ps.Ensure(ctx, "a@x.io", "a")
	run, err := rs.Start(ctx, p.ID, runs.Magma, carts.GameRuby)
	if err != nil {
		t.Fatal(err)
	}
	p.Mode = mode
	f := &fakeRules{run: run, pib: p}
	names := make([]string, 412)
	names[277], names[gen3.SpeciesOf(288)] = "Treecko", "Zigzagoon"
	areas := make([]string, 20)
	areas[16] = "Route 104"
	world := nuzlocke.World{Areas: gen3.NewAreas([][]uint8{{16}}, areas), Species: names}
	return f, rules{
		run: func(context.Context, int64) (runs.Run, error) { f.mu.Lock(); defer f.mu.Unlock(); return f.run, nil },
		pib: func(context.Context, int64) (pibs.Pib, error) { f.mu.Lock(); defer f.mu.Unlock(); return f.pib, nil },
		clear: func(_ context.Context, _ int64, mode string) (bool, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			if f.run.ClearedAt != nil {
				return false, nil
			}
			now := time.Now()
			f.run.ClearedAt, f.run.ClearedMode = &now, mode
			return true, nil
		},
		end: func(_ context.Context, _ int64, reason string) error {
			f.mu.Lock()
			defer f.mu.Unlock()
			if f.endErr != nil {
				return f.endErr
			}
			f.ended, f.run.Active = reason, false
			return nil
		},
		setMode: func(_ context.Context, _ int64, mode string) (pibs.Pib, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			if f.modeErr > 0 {
				f.modeErr--
				return f.pib, errors.New("db down")
			}
			f.pib.Mode = mode
			return f.pib, nil
		},
		alert: func(_ context.Context, _ int64, _ alerts.Kind, text, _ string) (alerts.Alert, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			f.alerts = append(f.alerts, text)
			return alerts.Alert{}, nil
		},
		world: func(context.Context, int64) (nuzlocke.World, bool) { return world, true },
		write: func(_ int64, gone []gen3.Key) (int, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			if f.notNow > 0 {
				f.notNow--
				return 0, fleet.ErrNotNow
			}
			f.writes = append(f.writes, gone)
			return 1, nil
		},
		endGame: func(int64) error { f.mu.Lock(); defer f.mu.Unlock(); f.consoles++; return nil },
		toast:   func(_ int64, s string) { f.mu.Lock(); defer f.mu.Unlock(); f.toasts = append(f.toasts, s) },
		send:    func(_ int64, v any) { f.mu.Lock(); defer f.mu.Unlock(); f.sent = append(f.sent, v) },
		invaded: func(int64) bool { f.mu.Lock(); defer f.mu.Unlock(); return f.invaded },
		block: func(_ int64, used []uint8, allow uint32) error {
			f.mu.Lock()
			defer f.mu.Unlock()
			if f.blockErr > 0 {
				f.blockErr--
				return fleet.ErrNotRunning
			}
			f.blocks = append(f.blocks, fmt.Sprintf("%v %X", used, allow))
			return nil
		},
		svc: nuzlocke.New(db), retry: time.Millisecond, attempts: 5,
	}
}

func partyMon(pid uint32, dex uint16, nick string, hp uint16) gen3.Mon {
	return gen3.Mon{Personality: pid, OTID: 0x1234, Species: gen3.SpeciesOf(dex), Dex: dex, Level: 5, HP: hp, MaxHP: 20, Met: 16, MetLevel: 5, Nick: nick}
}

// TestNuzlockeHook: a death is toasted and removed (tried again while the player is not free), the
// party refills from the PC, the panel goes out on change, and the last death ends the run.
func TestNuzlockeHook(t *testing.T) {
	f, x := newFakeRules(t, "nuzlocke")
	hook, deliver := nuzlockeHook(x)
	ctx := context.Background()
	leafy, boxed := partyMon(1, 277, "Leafy", 20), partyMon(2, 288, "ZIGZAGOON", 20)
	s := gen3.Snapshot{TrainerID: 0x1234, Party: []gen3.Mon{leafy}, Boxes: []gen3.Mon{boxed}}
	hook(ctx, f.run.ID, s)
	hook(ctx, f.run.ID, s) // nothing changed: no second panel
	if len(f.sent) != 1 || !f.sent[0].(panel).On || f.sent[0].(panel).Status.Kind != "free" {
		t.Fatalf("panel = %+v", f.sent)
	}
	f.notNow = 2
	s.Party[0].HP = 0
	hook(ctx, f.run.ID, s)
	deliver(f.pib.ID, f.run.ID) // the hook's own delivery runs in a goroutine; this one waits (one at a time per Pib)
	time.Sleep(50 * time.Millisecond)
	f.mu.Lock()
	if !slices.Contains(f.toasts, "Leafy fainted and is gone") || !slices.Contains(f.toasts, "Your party is gone: 1 Pokémon came from the PC") ||
		len(f.writes) == 0 || !slices.Equal(f.writes[0], []gen3.Key{leafy.Key()}) || !f.sent[1].(panel).Died {
		t.Fatalf("death: toasts %q writes %v sent %+v", f.toasts, f.writes, f.sent)
	}
	f.mu.Unlock()
	// The Zigzagoon dies too, and nobody is left: game over.
	s = gen3.Snapshot{TrainerID: 0x1234, Party: []gen3.Mon{partyMon(2, 288, "ZIGZAGOON", 0)}}
	hook(ctx, f.run.ID, s)
	time.Sleep(20 * time.Millisecond)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ended != "nuzlocke" || f.pib.Mode != "" || f.consoles != 1 || f.sent[len(f.sent)-1].(map[string]any)["t"] != "gameover" {
		t.Fatalf("game over: ended %q mode %q consoles %d last %+v", f.ended, f.pib.Mode, f.consoles, f.sent[len(f.sent)-1])
	}
}

// TestChampion: the game clear is recorded once with the mode; a Rookie becomes Experienced; a Never
// Taxi run's rules stop and its panel goes.
func TestChampion(t *testing.T) {
	ctx := context.Background()
	f, x := newFakeRules(t, "rookie")
	f.modeErr = 1 // the first try to make them Experienced fails: the next report tries again
	hook, _ := nuzlockeHook(x)
	hook(ctx, f.run.ID, gen3.Snapshot{GameClear: true})
	if f.pib.Mode != "rookie" {
		t.Fatalf("mode after a failed write: %q", f.pib.Mode)
	}
	hook(ctx, f.run.ID, gen3.Snapshot{GameClear: true})
	if f.run.ClearedMode != "rookie" || f.pib.Mode != "experienced" || !slices.Equal(f.alerts, []string{"You beat the Champion! You're Experienced now."}) {
		t.Fatalf("rookie: run %+v mode %q alerts %q", f.run, f.pib.Mode, f.alerts)
	}

	f, x = newFakeRules(t, "nuzlocke")
	hook, _ = nuzlockeHook(x)
	dead := gen3.Snapshot{TrainerID: 0x1234, Party: []gen3.Mon{partyMon(1, 277, "Leafy", 20)}}
	hook(ctx, f.run.ID, dead)
	dead.GameClear, dead.Party[0].HP = true, 0
	hook(ctx, f.run.ID, dead) // cleared: a faint is no death, no game over
	last, _ := f.sent[len(f.sent)-1].(panel)
	if f.run.ClearedMode != "nuzlocke" || f.pib.Mode != "nuzlocke" || f.ended != "" || last.On || len(f.toasts) != 1 || f.toasts[0] != "You beat the Champion! The Nuzlocke rules are over." {
		t.Fatalf("nuzlocke: run %+v ended %q toasts %q last %+v", f.run, f.ended, f.toasts, f.sent)
	}
}

// TestNuzlockeNotReal: an invasion's faints are no deaths; a run that is no longer under the rules
// (mode changed) gets no writes and its memory goes; a game over's result is never delivered.
func TestNuzlockeNotReal(t *testing.T) {
	ctx := context.Background()
	f, x := newFakeRules(t, "nuzlocke")
	hook, deliver := nuzlockeHook(x)
	leafy, zig := partyMon(1, 277, "Leafy", 20), partyMon(2, 288, "Zig", 20)
	s := gen3.Snapshot{TrainerID: 0x1234, Party: []gen3.Mon{leafy, zig}}
	hook(ctx, f.run.ID, s)
	f.invaded = true
	s.Party[0].HP = 0
	hook(ctx, f.run.ID, s)
	f.invaded = false
	hook(ctx, f.run.ID, s) // the invasion is over, Leafy still at 0 HP
	time.Sleep(20 * time.Millisecond)
	f.mu.Lock()
	if len(f.toasts) != 0 || len(f.writes) != 0 {
		t.Fatalf("invasion: toasts %q writes %v", f.toasts, f.writes)
	}
	f.mu.Unlock()

	// Zig dies for real; the Pib leaves Never Taxi before the write lands: no write, memory gone.
	s.Party[0].HP, s.Party[1].HP = 20, 0
	f.notNow = 100
	hook(ctx, f.run.ID, s)
	f.mu.Lock()
	f.pib.Mode, f.notNow = "experienced", 0
	f.mu.Unlock()
	deliver(f.pib.ID, f.run.ID)
	hook(ctx, f.run.ID, s)
	time.Sleep(20 * time.Millisecond)
	f.mu.Lock()
	if len(f.writes) != 0 {
		t.Fatalf("written after the mode changed: %v", f.writes)
	}
	f.mu.Unlock()
	if _, ok := x.svc.Last(f.run.ID); ok {
		t.Fatal("the rules' memory stayed after the mode changed")
	}

	// Game over whose run could not be ended: its removals are never delivered.
	f, x = newFakeRules(t, "nuzlocke")
	hook, deliver = nuzlockeHook(x)
	f.endErr, f.notNow = errors.New("db down"), 100
	s = gen3.Snapshot{TrainerID: 0x1234, Party: []gen3.Mon{leafy}}
	hook(ctx, f.run.ID, s)
	s.Party[0].HP = 0
	hook(ctx, f.run.ID, s)
	f.mu.Lock()
	f.notNow = 0
	f.mu.Unlock()
	deliver(f.pib.ID, f.run.ID)
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.writes) != 0 {
		t.Fatalf("a game over's removal written: %v", f.writes)
	}
}

// TestCatchBlockHook: the catch block goes to the console when the used areas or the allowed
// encounter change (a failed send is tried at the next report), zero when the rules stop; a party
// the brain changed tells /play to reload it.
func TestCatchBlockHook(t *testing.T) {
	ctx := context.Background()
	f, x := newFakeRules(t, "nuzlocke")
	hook, _ := nuzlockeHook(x)
	leafy := partyMon(1, 277, "Leafy", 20)
	s := gen3.Snapshot{TrainerID: 0x1234, Party: []gen3.Mon{leafy}, Balls: 5}
	wait := func(want ...string) {
		t.Helper()
		for range 100 {
			f.mu.Lock()
			got := slices.Clone(f.blocks)
			f.mu.Unlock()
			if slices.Equal(got, want) {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("blocks %q, want %q", f.blocks, want)
	}
	hook(ctx, f.run.ID, s)
	wait("[] 0")
	hook(ctx, f.run.ID, s) // the same: not sent again
	f.blockErr = 1
	s.Battle = gen3.Battle{On: true, Wild: true, Mons: []gen3.BattleMon{{Species: 277}, {Foe: true, Species: gen3.SpeciesOf(288), PID: 0xBEEF}}}
	hook(ctx, f.run.ID, s) // Route 104's encounter: the send fails
	time.Sleep(20 * time.Millisecond)
	wait("[] 0")
	hook(ctx, f.run.ID, s)
	wait("[] 0", "[16] BEEF")
	// The brain took Leafy out and refilled from the PC: /play hears it.
	s.Battle, s.Party = gen3.Battle{}, []gen3.Mon{partyMon(2, 288, "Zig", 20)}
	hook(ctx, f.run.ID, s)
	f.mu.Lock()
	if !slices.ContainsFunc(f.sent, func(v any) bool { m, ok := v.(map[string]any); return ok && m["t"] == "party" }) {
		t.Fatalf("after the party changed: %+v", f.sent)
	}
	f.pib.Mode = "experienced"
	f.mu.Unlock()
	hook(ctx, f.run.ID, s)
	wait("[] 0", "[16] BEEF", "[] 0")
}

// TestNewGameHook: a new game in the cartridge starts the run's Nuzlocke over: /nuzlocke hears it, the
// catch block empties, the run goes on. The intro before it (no trainer, no party), with the old
// game's dead, is no game over and no party wipe.
func TestNewGameHook(t *testing.T) {
	ctx := context.Background()
	f, x := newFakeRules(t, "nuzlocke")
	hook, _ := nuzlockeHook(x)
	leafy, zig := partyMon(1, 277, "Leafy", 20), partyMon(2, 288, "Zig", 20)
	s := gen3.Snapshot{TrainerID: 0x1234, OTID: 0x1234, Party: []gen3.Mon{leafy, zig}, Balls: 5}
	hook(ctx, f.run.ID, s)
	s.Battle = gen3.Battle{On: true, Wild: true, Mons: []gen3.BattleMon{{Species: 277}, {Foe: true, Species: gen3.SpeciesOf(288), PID: 0xBEEF}}}
	hook(ctx, f.run.ID, s) // Route 104's encounter
	s.Battle, s.Party[0].HP = gen3.Battle{}, 0
	hook(ctx, f.run.ID, s)                            // Leafy dies
	hook(ctx, f.run.ID, gen3.Snapshot{Name: "KENNY"}) // the console restarted: Birch's intro
	time.Sleep(20 * time.Millisecond)
	f.mu.Lock()
	if f.ended != "" || len(f.writes) > 1 || !f.run.Active {
		t.Fatalf("intro: ended %q writes %v", f.ended, f.writes)
	}
	n := len(f.sent)
	f.mu.Unlock()
	hook(ctx, f.run.ID, gen3.Snapshot{Name: "MAY", TrainerID: 0x5678, OTID: 0x99995678}) // the truck
	time.Sleep(20 * time.Millisecond)
	f.mu.Lock()
	defer f.mu.Unlock()
	fresh := slices.ContainsFunc(f.sent[n:], func(v any) bool { p, ok := v.(panel); return ok && p.On && p.NewGame })
	if !fresh || f.ended != "" || f.blocks[len(f.blocks)-1] != "[] 0" {
		t.Fatalf("new game: sent %+v blocks %q ended %q", f.sent[n:], f.blocks, f.ended)
	}
	if g, _ := x.svc.Graveyard(ctx, f.run.ID); len(g) != 0 {
		t.Fatalf("graveyard after a new game: %+v", g)
	}
}
