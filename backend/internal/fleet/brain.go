// Package fleet is the brain's side of the consoles: it places each Pib's console on the least-loaded
// worker, fans the worker's video and audio out to the Pib's viewers and forwards their input. It
// never decodes a frame. The consoles themselves run in package worker.
package fleet

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"

	"github.com/coder/websocket"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
	"github.com/tomassirio/PPPPv3/backend/internal/worker"
)

// Cart is what a console boots: the run's patched ROM.
type Cart = worker.Cart

// ErrNoWorker is Watch's answer while no worker is linked.
var ErrNoWorker = errors.New("no console worker is up yet: try again in a moment")

const viewerBuffer = 256

type Fleet struct {
	// OnProgress, if set, gets each run's snapshot with what happened since the last one, and
	// whether the player is at the keys (see worker.Fleet.OnProgress). It must not block for long.
	OnProgress func(runID int64, s gen3.Snapshot, events []gen3.Event, active bool)

	mu       sync.Mutex
	links    map[*link]bool
	consoles map[int64]*console // by Pib: placed on a worker, for as long as its link lasts
}

func New() *Fleet {
	return &Fleet{links: map[*link]bool{}, consoles: map[int64]*console{}}
}

// link is one worker's socket. Sends never block the fleet: a worker this far behind is dropped.
type link struct {
	out  chan []byte
	kill context.CancelFunc
	done <-chan struct{}

	amu     sync.Mutex  // one Admin at a time
	answers chan []byte // to the last Admin
}

func (l *link) send(k wire.Kind, pib int64, p []byte) {
	select {
	case l.out <- wire.Pack(k, pib, p):
	default:
		l.kill()
	}
}

type console struct {
	pib     int64
	l       *link
	viewers map[*Viewer]bool
}

// Viewer gets a console's Video and Audio (and wire.Restarting) on C. C closes when the viewer is
// dropped: it fell too far behind, or the console or its worker went.
type Viewer struct {
	C      <-chan wire.Msg
	ch     chan wire.Msg
	f      *Fleet
	c      *console
	reason string // why C closed, for the player; set before it closes
}

// Watch places the Pib's console if it is not placed (least-loaded worker: fewest consoles) and adds
// a viewer to it.
//
// ponytail: load is consoles placed since the link came up, parked ones included; CPU is no
// tie-break. Report parks from the worker when that skews placement.
func (f *Fleet) Watch(cart Cart) (*Viewer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := f.place(cart.PibID)
	if c == nil {
		return nil, ErrNoWorker
	}
	if len(c.viewers) == 0 {
		p, err := json.Marshal(cart)
		if err != nil {
			return nil, err
		}
		c.l.send(wire.Watch, c.pib, p) // ponytail: the ROM travels on every first viewer
	} else {
		c.l.send(wire.KeyFrame, c.pib, nil) // the new viewer starts from a whole frame
	}
	ch := make(chan wire.Msg, viewerBuffer)
	v := &Viewer{C: ch, ch: ch, f: f, c: c}
	c.viewers[v] = true
	return v, nil
}

// place gives the Pib's console, placing it if it is not; nil without a worker. f.mu held.
func (f *Fleet) place(pib int64) *console {
	if c := f.consoles[pib]; c != nil {
		return c
	}
	load := map[*link]int{}
	for l := range f.links {
		load[l] = 0
	}
	for _, c := range f.consoles {
		load[c.l]++
	}
	var best *link
	for l, n := range load {
		if best == nil || n < load[best] {
			best = l
		}
	}
	if best == nil {
		return nil
	}
	c := &console{pib: pib, l: best, viewers: map[*Viewer]bool{}}
	f.consoles[pib] = c
	return c
}

// Press holds or releases a button ("a", "start", ...; see wire.Buttons).
func (v *Viewer) Press(button string, down bool) {
	if _, ok := wire.Buttons[button]; !ok {
		return
	}
	d := byte(0)
	if down {
		d = 1
	}
	v.f.mu.Lock()
	defer v.f.mu.Unlock()
	if v.c.viewers[v] {
		v.c.l.send(wire.Press, v.c.pib, append([]byte{d}, button...))
	}
}

// Close leaves the console running; with no viewer left the worker pauses, then parks it.
func (v *Viewer) Close() {
	v.f.mu.Lock()
	defer v.f.mu.Unlock()
	v.f.drop(v)
}

// drop removes a viewer and tells the worker when it was the last; f.mu held.
func (f *Fleet) drop(v *Viewer) {
	c := v.c
	if !c.viewers[v] {
		return
	}
	delete(c.viewers, v)
	close(v.ch)
	if len(c.viewers) == 0 {
		c.l.send(wire.Unwatch, c.pib, nil)
	}
}

// Stop closes every worker link; each worker then parks its consoles (a state each).
func (f *Fleet) Stop(context.Context) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for l := range f.links {
		l.kill()
	}
}

// serve holds one worker's link until it or ctx goes; then its consoles count as parked: their
// viewers are dropped and the next Watch places them again.
func (f *Fleet) serve(ctx context.Context, ws *websocket.Conn) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	l := &link{out: make(chan []byte, 1024), kill: cancel, done: ctx.Done(), answers: make(chan []byte, 1)}
	f.mu.Lock()
	f.links[l] = true
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		delete(f.links, l)
		for pib, c := range f.consoles {
			if c.l == l {
				delete(f.consoles, pib)
				for v := range c.viewers {
					v.reason = "The console's worker went away: play again to start it elsewhere"
					f.drop(v)
				}
			}
		}
	}()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case b := <-l.out:
				if ws.Write(ctx, websocket.MessageBinary, b) != nil {
					cancel()
					return
				}
			}
		}
	}()

	ws.SetReadLimit(1 << 20)
	for {
		_, b, err := ws.Read(ctx)
		if err != nil {
			return err
		}
		k, pib, p, err := wire.Unpack(b)
		if err != nil {
			return err
		}
		switch k {
		case wire.Video, wire.Audio, wire.Restarting:
			f.broadcast(l, pib, wire.Msg{Kind: k, Payload: p})
		case wire.Dropped:
			f.mu.Lock()
			if c := f.consoles[pib]; c != nil && c.l == l {
				for v := range c.viewers {
					v.reason = string(p)
					f.drop(v)
				}
			}
			f.mu.Unlock()
		case wire.Answer:
			select {
			case l.answers <- p:
			default:
			}
		case wire.Progress:
			var pr worker.Progress
			if err := json.Unmarshal(p, &pr); err != nil {
				slog.Error("progress unreadable", "err", err)
			} else if f.OnProgress != nil {
				f.OnProgress(pr.Run, pr.Snapshot, pr.Events, pr.Active)
			}
		}
	}
}

// broadcast hands m to the Pib's viewers.
//
// ponytail: one lock for every console's frames; per-console locks when a profile shows it.
func (f *Fleet) broadcast(l *link, pib int64, m wire.Msg) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := f.consoles[pib]
	if c == nil || c.l != l {
		return
	}
	for v := range c.viewers {
		select {
		case v.ch <- m:
		default: // too far behind: a skipped delta would garble the screen, so drop it
			f.drop(v)
		}
	}
}

// Notify shows text to the Pib on every play socket they have open. A viewer too far behind just
// misses it: a toast is not worth dropping a stream for.
func (f *Fleet) Notify(pib int64, text string) {
	p, _ := json.Marshal(map[string]string{"toast": text})
	f.mu.Lock()
	defer f.mu.Unlock()
	c := f.consoles[pib]
	if c == nil {
		return
	}
	for v := range c.viewers {
		select {
		case v.ch <- wire.Msg{Kind: wire.Toast, Payload: p}:
		default:
		}
	}
}
