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
	// OnWhere, if set, gets where a watched Pib's player stands (worker.Fleet.OnWhere), for the
	// console's current run only. It runs on the link's read loop: it must not block.
	OnWhere func(pib int64, w gen3.Where)
	// OnLearn, if set, gets a watched Pib's live move-learning screen (worker.Fleet.OnLearn), for
	// the console's current run only. It runs on the link's read loop: it must not block.
	OnLearn func(pib, run int64, l gen3.MoveLearn)
	// OnReplay, if set, gets a Pib's replay GIF after a blackout (worker.Fleet.OnReplay), from the
	// worker their console is placed on. It runs on the link's read loop: it must not block.
	OnReplay func(pib int64, gif []byte)
	// OnStill, if set, gets a Pib's screen as a PNG once their player left (worker.Fleet.OnStill):
	// the watchers' offline tile. It runs on the link's read loop: it must not block.
	OnStill func(pib int64, png []byte)

	mu       sync.Mutex
	links    map[*link]bool
	consoles map[int64]*console // by Pib: placed on a worker, for as long as its link lasts
	looks    map[string]string  // zone → "magma"/"aqua" (SetLooks)
	looksMsg []byte             // looks as a Looks message carries them; nil until SetLooks
	hub      linkHub            // cross-pod 2-4 player GBA SIO_MULTI relay (link.go)
}

func New() *Fleet {
	return &Fleet{
		links:    map[*link]bool{},
		consoles: map[int64]*console{},
		hub:      newLinkHub(),
	}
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
	pib      int64
	l        *link
	viewers  map[*Viewer]bool // the player's: they keep the console placed and running
	watchers map[*Viewer]bool // read only (Spectate): never counted for keep-alive
	run      int64            // the run it plays, from the last Watch
	game     gen3.Game        // that run's game
	zone     string           // where the Pib stands, from the last progress ("" = a map of no zone)
	seen     bool             // a progress came since it was placed
}

// Viewer gets a console's Video and Audio (and wire.Restarting) on C. C closes when the viewer is
// dropped: it fell too far behind, or the console or its worker went.
type Viewer struct {
	C      <-chan wire.Msg
	ch     chan wire.Msg
	f      *Fleet
	c      *console
	reason string // why C closed, for the player; set before it closes
	look   string // the last look message it was sent

	watch bool // a watcher (Spectate): Video only, from a key frame on
	spy   bool // watching today's spy target: EndSpies drops it
	keyed bool // a watcher has had a key frame: deltas may follow
	code  int  // why a watcher's C closed: StatusOffline or StatusSpyOver
}

// Close codes of a watch socket.
const (
	StatusOffline = 4404 // nobody plays that console (now, or any more)
	StatusSpyOver = 4403 // the daily tick picked another spy target
)

// Spectate adds a read-only watcher to the Pib's console, only while their player has it open: it
// never places, boots, resumes or keeps a console (ok false: offline). The worker is asked for a key
// frame, nothing else. Every watcher is dropped when the player's last viewer goes.
func (f *Fleet) Spectate(pib int64, spy bool) (v *Viewer, ok bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := f.consoles[pib]
	if c == nil || len(c.viewers) == 0 {
		return nil, false
	}
	ch := make(chan wire.Msg, viewerBuffer)
	v = &Viewer{C: ch, ch: ch, f: f, c: c, watch: true, spy: spy}
	c.watchers[v] = true
	c.l.send(wire.KeyFrame, pib, nil)
	return v, true
}

// Playing says whether the Pib's player has their console open (a watcher would see it live).
func (f *Fleet) Playing(pib int64) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := f.consoles[pib]
	return c != nil && len(c.viewers) > 0
}

// EndSpies drops every watcher of a spy target: after the tick, each opens again and is checked
// against the new target.
func (f *Fleet) EndSpies() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.consoles {
		for w := range c.watchers {
			if w.spy {
				w.code = StatusSpyOver
				f.drop(w)
			}
		}
	}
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
	if c.run != cart.RunID {
		c.zone, c.seen = "", false
	}
	c.run, c.game = cart.RunID, cart.Game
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
	if c.seen {
		f.showLook(c) // the zone is known: no wait for the next progress
	}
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
	c := &console{pib: pib, l: best, viewers: map[*Viewer]bool{}, watchers: map[*Viewer]bool{}}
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

// drop removes a viewer and tells the worker when it was the last, whose watchers go with it
// (offline); f.mu held.
func (f *Fleet) drop(v *Viewer) {
	c := v.c
	if v.watch {
		if c.watchers[v] {
			delete(c.watchers, v)
			close(v.ch)
		}
		return
	}
	if !c.viewers[v] {
		return
	}
	delete(c.viewers, v)
	close(v.ch)
	if len(c.viewers) == 0 {
		c.l.send(wire.Unwatch, c.pib, nil)
		for w := range c.watchers {
			w.code = StatusOffline
			f.drop(w)
		}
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
	if f.looksMsg != nil {
		l.send(wire.Looks, 0, f.looksMsg)
	}
	f.mu.Unlock()
	defer func() {
		var dropped []int64
		f.mu.Lock()
		delete(f.links, l)
		for pib, c := range f.consoles {
			if c.l == l {
				delete(f.consoles, pib)
				dropped = append(dropped, pib)
				for v := range c.viewers {
					v.reason = "The console's worker went away: play again to start it elsewhere"
					f.drop(v)
				}
			}
		}
		f.mu.Unlock()
		for _, pib := range dropped {
			f.LinkStopPib(pib)
			if f.OnLearn != nil {
				f.OnLearn(pib, 0, gen3.MoveLearn{})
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

	ws.SetReadLimit(8 << 20) // a Replay's GIF: the console sends none over 4 MB (emu.maxReplay)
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
		case wire.Video, wire.Audio, wire.Music, wire.Effect, wire.Restarting:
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
				break
			}
			if f.OnProgress != nil {
				f.OnProgress(pr.Run, pr.Snapshot, pr.Events, pr.Active)
			}
			f.progress(l, pr.Run, pr.Snapshot)
		case wire.Where:
			var m worker.Where
			if err := json.Unmarshal(p, &m); err != nil {
				slog.Error("where unreadable", "err", err)
				break
			}
			f.mu.Lock()
			c := f.consoles[pib]
			ours := c != nil && c.l == l && c.run == m.Run // not a console that ran an older run
			f.mu.Unlock()
			if ours && f.OnWhere != nil {
				f.OnWhere(pib, m.Where)
			}
		case wire.Learn:
			var m worker.Learn
			if err := json.Unmarshal(p, &m); err != nil {
				slog.Error("learn unreadable", "err", err)
				break
			}
			f.mu.Lock()
			c := f.consoles[pib]
			ours := c != nil && c.l == l && c.run == m.Run
			f.mu.Unlock()
			if ours && f.OnLearn != nil {
				f.OnLearn(pib, m.Run, m.MoveLearn)
			}
		case wire.Still:
			f.mu.Lock()
			c := f.consoles[pib]
			ours := c != nil && c.l == l
			f.mu.Unlock()
			if ours && f.OnStill != nil {
				f.OnStill(pib, p)
			}
		case wire.Replay:
			f.mu.Lock()
			c := f.consoles[pib]
			ours := c != nil && c.l == l
			f.mu.Unlock()
			if ours && f.OnReplay != nil {
				f.OnReplay(pib, p)
			}
		case wire.LinkMsg:
			f.handleLinkMsg(pib, p)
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
	if m.Kind != wire.Video {
		return // watchers get frames only: no audio, no status
	}
	for w := range c.watchers {
		if !w.keyed && (len(m.Payload) == 0 || m.Payload[0] != 1) {
			continue // a delta before its first key frame would garble the screen
		}
		w.keyed = true
		select {
		case w.ch <- m:
		default:
			w.code = StatusOffline // ponytail: a slow watcher reconnects as if offline
			f.drop(w)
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

// SetLooks takes every zone's look (zone id → "magma" or "aqua": held, not contested at the last
// tick), passes them to every worker for turf weather and shows play sockets what changed. Workers
// that link later get them as they link. It never blocks: link sends are queued, viewer sends skip.
func (f *Fleet) SetLooks(looks map[string]string) {
	p, _ := json.Marshal(looks)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.looks, f.looksMsg = looks, p
	for l := range f.links {
		l.send(wire.Looks, 0, p)
	}
	for _, c := range f.consoles {
		if c.seen {
			f.showLook(c)
		}
	}
}

// progress notes where a run's Pib stands and shows their play sockets the look if it changed.
//
// ponytail: a scan of the consoles per report; a map by run when there are hundreds.
func (f *Fleet) progress(l *link, run int64, s gen3.Snapshot) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.consoles {
		if c.l == l && c.run == run {
			c.zone, _ = gen3.ZoneOf(c.game, s.MapGroup, s.MapNum)
			c.seen = true
			f.showLook(c)
			return
		}
	}
}

// showLook sends the console's look message to each viewer that has not had it; f.mu held. A viewer
// too far behind misses it and gets it at the next progress.
func (f *Fleet) showLook(c *console) {
	msg := lookMsg(c.zone, f.looks[c.zone])
	for v := range c.viewers {
		if v.look == string(msg) {
			continue
		}
		select {
		case v.ch <- wire.Msg{Kind: wire.Toast, Payload: msg}:
			v.look = string(msg)
		default:
		}
	}
}

// lookMsg is the play socket's look message: the zone the Pib stands in and who colours it.
func lookMsg(zone, look string) []byte {
	m := struct {
		Zone string  `json:"zone"`
		Name string  `json:"name"`
		Look *string `json:"look"`
	}{Zone: zone}
	for _, z := range gen3.Zones {
		if z.ID == zone {
			m.Name = z.Name
		}
	}
	if look != "" {
		m.Look = &look
	}
	b, _ := json.Marshal(m)
	return b
}
