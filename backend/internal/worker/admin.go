package worker

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

var (
	ErrNotRunning = errors.New("console not running")
	ErrNoSnapshot = errors.New("no such snapshot")
)

// ConsoleInfo is one running console, for the admin.
type ConsoleInfo struct {
	PibID   int64     `json:"pibId"`
	RunID   int64     `json:"runId"`
	Game    gen3.Game `json:"game"`
	State   string    `json:"state"` // running, paused or starting
	Viewers int       `json:"viewers"`
	Since   time.Time `json:"since"`   // when the current process came up; zero while starting
	Crashes int       `json:"crashes"` // in the last minute
	Worker  string    `json:"worker"`  // the worker's name (its hostname)
}

// host is this worker's name for the admin: its hostname (the pod's name).
var host, _ = os.Hostname()

// WorkerInfo is one worker for the admin: its name, CPU cores and 1-minute load average (-1 where
// the system has no /proc/loadavg).
type WorkerInfo struct {
	Name  string  `json:"name"`
	Cores int     `json:"cores"`
	Load  float64 `json:"load"`
}

// Info is this worker's WorkerInfo.
func Info() WorkerInfo {
	load := -1.0
	if b, err := os.ReadFile("/proc/loadavg"); err == nil {
		if f := strings.Fields(string(b)); len(f) > 0 {
			if v, err := strconv.ParseFloat(f[0], 64); err == nil {
				load = v
			}
		}
	}
	return WorkerInfo{Name: host, Cores: runtime.NumCPU(), Load: load}
}

// List is every console the fleet holds, by Pib.
func (f *Fleet) List() []ConsoleInfo {
	f.mu.Lock()
	cs := make([]*console, 0, len(f.consoles))
	for _, c := range f.consoles {
		cs = append(cs, c)
	}
	f.mu.Unlock()
	out := make([]ConsoleInfo, 0, len(cs))
	for _, c := range cs {
		c.mu.Lock()
		i := ConsoleInfo{PibID: c.cart.PibID, RunID: c.cart.RunID, Game: c.cart.Game, State: "running", Viewers: len(c.viewers), Since: c.up, Worker: host}
		switch {
		case c.conn == nil:
			i.State, i.Since = "starting", time.Time{}
		case c.paused:
			i.State = "paused"
		}
		for _, t := range c.crashes {
			if time.Since(t) <= time.Minute {
				i.Crashes++
			}
		}
		c.mu.Unlock()
		out = append(out, i)
	}
	slices.SortFunc(out, func(a, b ConsoleInfo) int { return cmp.Compare(a.PibID, b.PibID) })
	return out
}

// Restart kills the Pib's console process; its supervisor boots a new one from the newest state.
// It counts as a crash.
func (f *Fleet) Restart(pib int64) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil { // starting: no process of its own yet
		return ErrNotRunning
	}
	c.restarting = true
	err := c.proc.Kill()
	c.restarting = err == nil
	return err
}

// Reset power-cycles the Pib's running GBA (back to title screen) while preserving the .sav file.
func (f *Fleet) Reset(pib int64) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return ErrNotRunning
	}
	c.sendLocked(wire.Reset, nil)
	return nil
}

// Save writes a state of the Pib's running console now (the resume point), as parking does.
func (f *Fleet) Save(pib int64) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	c.mu.Lock()
	up := c.conn != nil
	c.mu.Unlock()
	if !up {
		return ErrNotRunning
	}
	c.snapshotReason(ReasonManual)
	return nil
}

// Sav is the run's .sav as the game last saved it, and when; ErrNoSnapshot before its first save.
func (f *Fleet) Sav(pib, run int64) (Sav, error) {
	p := (&console{f: f, cart: Cart{PibID: pib, RunID: run}}).savePath()
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return Sav{}, ErrNoSnapshot
	}
	if err != nil {
		return Sav{}, fmt.Errorf("sav: %w", err)
	}
	fi, err := os.Stat(p)
	if err != nil {
		return Sav{}, fmt.Errorf("sav: %w", err)
	}
	return Sav{Data: b, Time: fi.ModTime()}, nil
}

// Sav is a run's battery save file.
type Sav struct {
	Data []byte    `json:"data"`
	Time time.Time `json:"time"`
}

// Snapshot is one state file of a run.
type Snapshot struct {
	Stamp  int64     `json:"stamp"` // unix ms, its name
	Time   time.Time `json:"time"`
	Size   int64     `json:"size"`
	Reason string    `json:"reason"` // auto, manual, park, close, pre-restore, pre-link, restored
	Tier   string    `json:"tier"`   // recent, hourly, daily, pinned
}

// Snapshots lists a run's states, newest first (the newest is what boots), tagged with reason & tier.
func (f *Fleet) Snapshots(pib, run int64) []Snapshot {
	dir := (&console{f: f, cart: Cart{PibID: pib, RunID: run}}).stateDir()
	keep, _ := planRetention(listStateMeta(dir))
	out := make([]Snapshot, 0, len(keep))
	for _, m := range keep {
		fi, err := os.Stat(m.path)
		if err != nil {
			continue
		}
		out = append(out, Snapshot{
			Stamp:  m.stamp,
			Time:   time.UnixMilli(m.stamp),
			Size:   fi.Size(),
			Reason: m.reason,
			Tier:   m.tier,
		})
	}
	return out
}

// Restore makes the state stamp the run's newest, so the next Watch boots from it. A running
// console writes a pre-restore state first and is ended (its viewers dropped): nothing is lost,
// the state it was in stays listed as the undo.
func (f *Fleet) Restore(pib, run, stamp int64) error {
	dir := (&console{f: f, cart: Cart{PibID: pib, RunID: run}}).stateDir()
	srcPath, ok := findStateFile(dir, stamp)
	if !ok {
		return ErrNoSnapshot
	}
	b, err := os.ReadFile(srcPath)
	if errors.Is(err, os.ErrNotExist) {
		return ErrNoSnapshot
	}
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}

	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c != nil {
		c.quiesceReason(ReasonPreRestore)
	}
	// Under f.mu: a Watch now boots after the copy, so from it.
	f.mu.Lock()
	defer f.mu.Unlock()
	if c != nil {
		f.detach(pib, c, "Restored to an earlier save by an admin")
	}
	// Named after the newest, so it sorts first even if a clock went back.
	next := time.Now().UnixMilli()
	if s := f.Snapshots(pib, run); len(s) > 0 && s[0].Stamp >= next {
		next = s[0].Stamp + 1
	}
	tmp, err := os.CreateTemp(dir, ".state-*")
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(b) // sha1 header and payload (compressed or legacy raw)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), filepath.Join(dir, stateFileName(next, ReasonRestored)))
	}
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	return nil
}

// End writes a state and ends the Pib's console, dropping its viewers with reason; the next Watch
// boots the cartridge it is given (runs.Switch changed it). Not running: nothing to do.
func (f *Fleet) End(pib int64, reason string) {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return
	}
	c.quiesceReason(ReasonClose)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.detach(pib, c, reason)
}

// Recart gives the Pib's running console cart's ROM in place, without a restart (a sprite change):
// the bytes that differ go into the live ROM between two frames, so what the game draws next is
// cart's, and a crash restart boots cart. Unsaved progress stays. Not running (or another run): nil,
// the next Watch boots cart. An error while it (re)starts or for another cartridge: End it instead.
func (f *Fleet) Recart(cart Cart) error {
	f.mu.Lock()
	c := f.consoles[cart.PibID]
	f.mu.Unlock()
	if c == nil || c.cart.RunID != cart.RunID {
		return nil
	}
	if c.cart.SHA1 != cart.SHA1 || len(c.cart.ROM) != len(cart.ROM) {
		return errors.New("another cartridge")
	}
	c.mu.Lock()
	up := c.conn != nil
	c.mu.Unlock()
	if !up {
		return errors.New("the console is starting")
	}
	ws := gen3.ROMWrites(c.cart.ROM, cart.ROM)
	// ponytail: c.cart.ROM changes in place, unlocked: a crash restart booting at this very moment
	// could read half of it. Lock the ROM if sprite changes ever race restarts.
	for _, w := range ws {
		copy(c.cart.ROM[w.Addr-0x08000000:], w.Data)
	}
	c.poke(ws)
	return nil
}

// quiesce writes a state and halts the console; a state being written finishes and no other starts.
func (c *console) quiesce() {
	c.quiesceReason(ReasonClose)
}

func (c *console) quiesceReason(reason string) {
	c.snapshotReason(reason)
	c.halt()
	c.smu.Lock()
	c.smu.Unlock()
}

// detach forgets a stopped console and drops its viewers with reason. Caller holds f.mu.
func (f *Fleet) detach(pib int64, c *console, reason string) {
	if f.consoles[pib] == c {
		delete(f.consoles, pib)
	}
	c.mu.Lock()
	for v := range c.viewers {
		v.reason = reason
		c.drop(v)
	}
	c.mu.Unlock()
}
