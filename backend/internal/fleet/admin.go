package fleet

import (
	"cmp"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
	"github.com/tomassirio/PPPPv3/backend/internal/worker"
)

// The admin's view of the consoles: each call goes over the link to the worker that runs them.
type (
	ConsoleInfo = worker.ConsoleInfo
	Snapshot    = worker.Snapshot
	Sav         = worker.Sav
)

// WorkerInfo is one linked worker for the admin, with the consoles the brain placed on it.
type WorkerInfo struct {
	worker.WorkerInfo
	Consoles int `json:"consoles"`
}

// Workers is every linked worker, by name.
func (f *Fleet) Workers() []WorkerInfo {
	f.mu.Lock()
	placed := map[*link]int{}
	for l := range f.links {
		placed[l] = 0
	}
	for _, c := range f.consoles {
		placed[c.l]++
	}
	f.mu.Unlock()
	out := []WorkerInfo{}
	for l, n := range placed {
		var i worker.WorkerInfo
		if err := l.ask(0, worker.AdminAsk{Op: "info"}, &i); err != nil {
			slog.Warn("worker info: a worker did not answer", "err", err)
			continue
		}
		out = append(out, WorkerInfo{i, n})
	}
	slices.SortFunc(out, func(a, b WorkerInfo) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

var (
	ErrNotRunning = worker.ErrNotRunning
	ErrNoSnapshot = worker.ErrNoSnapshot
	ErrNotNow     = worker.ErrNotNow
	ErrPCFull     = worker.ErrPCFull
	ErrBoxesFull  = worker.ErrBoxesFull
)

// List is every console on every worker, by Pib, with the brain's viewers.
func (f *Fleet) List() []ConsoleInfo {
	f.mu.Lock()
	links := make([]*link, 0, len(f.links))
	for l := range f.links {
		links = append(links, l)
	}
	f.mu.Unlock()
	out := []ConsoleInfo{}
	for _, l := range links {
		var part []ConsoleInfo
		if err := l.ask(0, worker.AdminAsk{Op: "list"}, &part); err != nil {
			slog.Warn("console list: a worker did not answer", "err", err)
			continue
		}
		out = append(out, part...)
	}
	f.mu.Lock()
	for i := range out {
		out[i].Viewers = 0
		if c := f.consoles[out[i].PibID]; c != nil {
			out[i].Viewers = len(c.viewers)
		}
	}
	f.mu.Unlock()
	slices.SortFunc(out, func(a, b ConsoleInfo) int { return cmp.Compare(a.PibID, b.PibID) })
	return out
}

// Restart kills the Pib's console process; its worker boots a new one from the newest state.
func (f *Fleet) Restart(pib int64) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	return c.l.ask(pib, worker.AdminAsk{Op: "restart"}, nil)
}

// Reset power-cycles the Pib's running GBA (unplugging any link cable first), keeping the .sav intact.
func (f *Fleet) Reset(pib int64) error {
	f.LinkStopPib(pib)
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	return c.l.ask(pib, worker.AdminAsk{Op: "reset"}, nil)
}

// Snapshots lists a run's states, newest first, as the Pib's worker sees them (it is placed for this).
func (f *Fleet) Snapshots(pib, run int64) ([]Snapshot, error) {
	l, err := f.linkOf(pib)
	if err != nil {
		return nil, err
	}
	var out []Snapshot
	err = l.ask(pib, worker.AdminAsk{Op: "snapshots", Run: run}, &out)
	return out, err
}

// Restore makes the state stamp the run's newest on the Pib's worker, which parks a running console
// first; the Pib's viewers are dropped with the reason (see worker.Fleet.Restore).
func (f *Fleet) Restore(pib, run, stamp int64) error {
	l, err := f.linkOf(pib)
	if err != nil {
		return err
	}
	return l.ask(pib, worker.AdminAsk{Op: "restore", Run: run, Stamp: stamp}, nil)
}

// linkOf places the Pib if it is not, so the next Watch goes to the worker an admin acted on.
func (f *Fleet) linkOf(pib int64) (*link, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := f.place(pib)
	if c == nil {
		return nil, ErrNoWorker
	}
	return c.l, nil
}

// ask sends an Admin and waits for its Answer, decoded into out (nil: none expected).
func (l *link) ask(pib int64, a worker.AdminAsk, out any) error {
	l.amu.Lock()
	defer l.amu.Unlock()
	select { // a late answer to an earlier ask is stale
	case <-l.answers:
	default:
	}
	b, _ := json.Marshal(a)
	l.send(wire.Admin, pib, b)
	var p []byte
	select {
	case p = <-l.answers:
	case <-l.done:
		return ErrNoWorker
	case <-time.After(30 * time.Second):
		return errors.New("the worker did not answer")
	}
	var ans worker.AdminAnswer
	if err := json.Unmarshal(p, &ans); err != nil {
		return err
	}
	switch ans.Err {
	case "":
	case ErrNotRunning.Error():
		return ErrNotRunning
	case ErrNoSnapshot.Error():
		return ErrNoSnapshot
	case ErrNotNow.Error():
		return ErrNotNow
	case ErrPCFull.Error():
		return ErrPCFull
	case ErrBoxesFull.Error():
		return ErrBoxesFull
	default:
		return errors.New(ans.Err)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(ans.Data, out)
}

// Save writes a state of the Pib's running console now (worker.Fleet.Save): ErrNotRunning.
func (f *Fleet) Save(pib int64) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	return c.l.ask(pib, worker.AdminAsk{Op: "save"}, nil)
}

// Sav is the run's .sav from the Pib's worker (it is placed for this): ErrNoSnapshot before the
// game's first save.
func (f *Fleet) Sav(pib, run int64) (Sav, error) {
	l, err := f.linkOf(pib)
	if err != nil {
		return Sav{}, err
	}
	var s Sav
	err = l.ask(pib, worker.AdminAsk{Op: "sav", Run: run}, &s)
	return s, err
}

// Close parks the Pib's console (a state, then ended) and drops its player with the reason: an
// admin closed it. ErrNotRunning when it is not placed.
func (f *Fleet) Close(pib int64) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	return c.l.ask(pib, worker.AdminAsk{Op: "close"}, nil)
}

// End ends the Pib's console on its worker (a state is written first), so the next Watch boots the
// cartridge CartOf gives then. Not placed: nothing to do.
func (f *Fleet) End(pib int64) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return nil
	}
	return c.l.ask(pib, worker.AdminAsk{Op: "end"}, nil)
}

// Recart gives the Pib's running console cart's ROM in place, without a restart
// (worker.Fleet.Recart): a sprite change shows in the game as it is. Not placed: nothing to do.
//
// ponytail: the whole ROM travels for a few hundred changed bytes, as on every first viewer.
func (f *Fleet) Recart(cart Cart) error {
	f.mu.Lock()
	c := f.consoles[cart.PibID]
	f.mu.Unlock()
	if c == nil {
		return nil
	}
	return c.l.ask(cart.PibID, worker.AdminAsk{Op: "recart", Cart: &cart}, nil)
}

// Gift puts qty of item into the PC of the Pib's console on its worker (worker.Fleet.Gift):
// ErrNotRunning when it is not placed, ErrNotNow or ErrPCFull from the worker. It waits for the
// worker's answer: never call it on a link's read loop.
func (f *Fleet) Gift(pib int64, item, qty uint16) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	return c.l.ask(pib, worker.AdminAsk{Op: "gift", Item: item, Qty: qty}, nil)
}

// PartyDetails is the party in the Pib's running game, for its stat cards (worker.Fleet.PartyDetails):
// ErrNotRunning when it is not placed, ErrNotNow before the game has a party.
func (f *Fleet) PartyDetails(pib int64) ([]gen3.BattleMon, error) {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return nil, ErrNotRunning
	}
	var out []gen3.BattleMon
	err := c.l.ask(pib, worker.AdminAsk{Op: "details"}, &out)
	return out, err
}

// Dig takes the Pib's player to the Cable Club counter for kind (worker.Fleet.Dig): ErrNotRunning when
// it is not placed, ErrNotNow from the worker. It waits for the worker's answer. sprites are every
// player's, in the cable's slot order (worker.Fleet.Dig).
func (f *Fleet) Dig(pib int64, kind string, sprites []string) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	return c.l.ask(pib, worker.AdminAsk{Op: "dig", Kind: kind, Sprites: sprites}, nil)
}

// GiftMon puts a new Pokémon, National Dex number dex at level, into the PC boxes of the Pib's console
// on its worker (worker.Fleet.GiftMon): ErrNotRunning when it is not placed, ErrNotNow or
// ErrBoxesFull from the worker. It waits for the worker's answer: never call it on a link's read loop.
func (f *Fleet) GiftMon(pib int64, dex uint16, level uint8) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	return c.l.ask(pib, worker.AdminAsk{Op: "mon", Species: dex, Level: level}, nil)
}

// GiftHMDitto puts a Nuzlocke run's Lv. 1 Shiny HM Ditto into PC Box 1 of the Pib's console on its
// worker (worker.Fleet.GiftHMDitto): ErrNotRunning, ErrNotNow or ErrBoxesFull.
func (f *Fleet) GiftHMDitto(pib int64) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	return c.l.ask(pib, worker.AdminAsk{Op: "hmditto"}, nil)
}

// GiftVet puts a veteran's Pokémon into the PC boxes of the Pib's console on its worker
// (worker.Fleet.GiftVet), as GiftMon. It waits for the worker's answer: never call it on a link's read loop.
func (f *Fleet) GiftVet(pib int64, m gen3.Foreign) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	return c.l.ask(pib, worker.AdminAsk{Op: "vet", Vet: &m}, nil)
}

// GiftDex writes a veteran Pokédex into the Pib's console on its worker (worker.Fleet.GiftDex):
// ErrNotRunning, ErrNotNow. It waits for the worker's answer: never call it on a link's read loop.
func (f *Fleet) GiftDex(pib int64, seen, caught []byte) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	return c.l.ask(pib, worker.AdminAsk{Op: "dex", Seen: seen, Caught: caught}, nil)
}

// Nuzlocke does the Nuzlocke rules' writes in the Pib's console on its worker (worker.Fleet.Nuzlocke):
// removals, the party refill; moved is how many came up from the boxes. ErrNotRunning when it
// is not placed, ErrNotNow from the worker. It waits for the worker's answer: never call it on a
// link's read loop.
func (f *Fleet) Nuzlocke(pib int64, gone []gen3.Key) (int, error) {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return 0, ErrNotRunning
	}
	var moved int
	err := c.l.ask(pib, worker.AdminAsk{Op: "nuzlocke", Gone: gone}, &moved)
	return moved, err
}

// CatchBlock sets the Nuzlocke catch block in the Pib's console on its worker
// (worker.Fleet.CatchBlock): the areas whose encounter is used and the area encounter's personality.
// ErrNotRunning when it is not placed. It waits for the worker's answer: never call it on a link's
// read loop.
func (f *Fleet) CatchBlock(pib int64, used []uint8, allow uint32) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	return c.l.ask(pib, worker.AdminAsk{Op: "block", Used: used, Allow: allow}, nil)
}

// Switch sends the party's Pokémon with personality pid out in the Pib's battle (worker.Fleet.Switch):
// ErrNotRunning when it is not placed, ErrNotNow when the player has no such choice right now.
func (f *Fleet) Switch(pib int64, pid uint32) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	return c.l.ask(pib, worker.AdminAsk{Op: "switch", PID: pid}, nil)
}
