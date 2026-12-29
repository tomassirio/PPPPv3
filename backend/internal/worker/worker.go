// Package worker runs a node's consoles: one `pppp3 console` process per Pib, its viewers, its
// input, its states, and a new process from the newest state when one crashes. Link connects it to
// the brain, whose fleet places Pibs on workers and relays their streams.
package worker

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// Lifecycle timings (vars so tests can shorten them before New, which copies them).
var (
	pauseAfter = 2 * time.Minute // with no viewer: no CPU for nobody
	parkAfter  = time.Hour       // with no viewer: state written, process ended
	lifeEvery  = 10 * time.Second
)

const (
	snapshotEvery = 5 * time.Minute
	readEvery     = time.Second
	progressEvery = 30 * time.Second
	activeFor     = 5 * time.Minute // a player is at the keys if one went down this recently
	viewerBuffer  = 256
)

// Cart is what a console boots: the run's patched ROM.
type Cart struct {
	RunID, PibID int64
	Game         gen3.Game
	ROM          []byte
	SHA1         string      // of ROM, after patches: a state made from another ROM is never loaded
	Block        *gen3.Write // the Nuzlocke catch block at placement (Fleet.CatchBlock keeps it after); nil none
	UTCOffset    *int        // the player's browser's minutes east of UTC; nil not known
}

type Fleet struct {
	// OnProgress, if set, gets each run's snapshot with what happened since the last one: on every
	// event, and every progressEvery otherwise; active: a key went down in the last activeFor.
	// It must not block for long.
	OnProgress func(runID int64, s gen3.Snapshot, events []gen3.Event, active bool)
	// OnWhere, if set, gets where a watched console's player stands: on every change, and every
	// whereBeat otherwise (see watchWhere). It must not block for long.
	OnWhere func(pib, run int64, w gen3.Where)
	// OnLearn, if set, gets a watched console's live move-learning state on every change
	// (including closing back to On: false). It must not block for long.
	OnLearn func(pib, run int64, l gen3.MoveLearn)
	// OnReplay, if set, gets a watched console's last 5 s as a GIF after a blackout (see replay).
	OnReplay func(pib int64, gif []byte)
	// OnStill, if set, gets a console's screen as a PNG once its last viewer has left: what watchers
	// see while nobody plays it. It must not block for long.
	OnStill func(pib int64, png []byte)
	// OnLinkMsg, if set, gets a GBA SIO_MULTI network cable message from a linked console.
	OnLinkMsg func(pib int64, payload []byte)

	dataDir, self string
	mu            sync.Mutex
	consoles      map[int64]*console // by Pib
	looks         map[string]string  // zone → "magma"/"aqua", from the brain (SetLooks)
	// Weather turns turf weather on (PPPP_TURF_WEATHER): the zone holder's weather written into each
	// console (weather.go). Off by default: the tint replaced it. Set before the first Watch.
	Weather bool
	wg      sync.WaitGroup

	pauseAfter, parkAfter, lifeEvery time.Duration
}

// New runs consoles as `self console` (self: this binary), with files under dataDir.
func New(dataDir, self string) *Fleet {
	return &Fleet{dataDir: dataDir, self: self, consoles: map[int64]*console{},
		pauseAfter: pauseAfter, parkAfter: parkAfter, lifeEvery: lifeEvery}
}

// SetLooks takes the zones' looks from the brain (zone id → "magma" or "aqua": held, not contested
// now) and passes them to every console, which tints its game from them every frame
// (gen3.Tinter); with Weather on, every console also draws turf weather from them at its next read.
func (f *Fleet) SetLooks(looks map[string]string) {
	f.mu.Lock()
	f.looks = looks
	cs := slices.Collect(maps.Values(f.consoles))
	f.mu.Unlock()
	for _, c := range cs {
		c.sendLooks(looks)
	}
}

// sendLooks passes the zones' looks to the console (a booting one gets them once Ready).
func (c *console) sendLooks(looks map[string]string) {
	if b, err := json.Marshal(looks); err == nil {
		c.send(wire.Looks, b)
	}
}

func (f *Fleet) looksNow() map[string]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.looks // replaced whole, never changed: safe to read after the lock
}

// Viewer gets a console's Video and Audio (and Restarting) on C. C closes when the viewer is
// dropped: it fell too far behind, or the console gave up.
type Viewer struct {
	C      <-chan wire.Msg
	ch     chan wire.Msg
	c      *console
	reason string // why C closed, for the player; set before it closes
}

// Watch starts the Pib's console if it is not running and adds a viewer to it. A console running
// another run (End after a switch failed) is ended first, its viewers dropped.
func (f *Fleet) Watch(cart Cart) *Viewer {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := f.consoles[cart.PibID]
	if c != nil && c.cart.RunID != cart.RunID {
		// ponytail: quiesce under f.mu (a state write) stalls other Pibs' Watch; only after a failed End.
		c.quiesce()
		f.detach(cart.PibID, c, "You switched cartridge")
		c = nil
	}
	if c == nil {
		c = &console{f: f, cart: cart, alone: time.Now(), viewers: map[*Viewer]bool{}, states: make(chan []byte, 1), peeked: make(chan []byte, 1), replays: make(chan []byte, 1), stop: make(chan struct{}), wake: make(chan struct{}, 1)}
		f.consoles[cart.PibID] = c
		f.wg.Add(1)
		go c.supervise()
	}
	ch := make(chan wire.Msg, viewerBuffer)
	v := &Viewer{C: ch, ch: ch, c: c}
	c.mu.Lock()
	c.viewers[v] = true
	if cart.Block != nil {
		c.block = cart.Block
	}
	if cart.UTCOffset != nil {
		c.utcOffset = cart.UTCOffset
		c.sendUTCOffsetLocked() // a booting one gets it once Ready
	}
	if c.paused && !c.holding { // a hold resumes it when done
		c.sendLocked(wire.Resume, nil) // under c.mu: a hold's Pause cannot slip in before it
	}
	c.paused = false
	c.mu.Unlock()
	c.send(wire.KeyFrame, nil) // the new viewer starts from a whole frame
	return v
}

// sendUTCOffsetLocked tells the console the player's time zone, if known; c.mu held.
func (c *console) sendUTCOffsetLocked() {
	if c.utcOffset != nil {
		c.sendLocked(wire.UTCOffset, binary.LittleEndian.AppendUint16(nil, uint16(int16(*c.utcOffset))))
	}
}

// Press holds or releases a button ("a", "start", ...; see wire.Buttons).
func (v *Viewer) Press(button string, down bool) {
	bit, ok := wire.Buttons[button]
	if !ok {
		return
	}
	c := v.c
	c.mu.Lock()
	if down {
		c.keys |= bit
		c.pressed = time.Now()
	} else {
		c.keys &^= bit
	}
	keys := c.keys
	c.mu.Unlock()
	c.send(wire.Keys, binary.LittleEndian.AppendUint16(nil, keys))
}

// KeyFrame makes the next frame a whole one, for a viewer that joins downstream.
func (v *Viewer) KeyFrame() { v.c.send(wire.KeyFrame, nil) }

// Close leaves the console running; with no viewer left it is paused, then parked (lifecycle).
func (v *Viewer) Close() {
	v.c.mu.Lock()
	defer v.c.mu.Unlock()
	v.c.drop(v)
}

// drop removes a viewer; c.mu held. The last one leaving asks the console for its screen (OnStill).
func (c *console) drop(v *Viewer) {
	if c.viewers[v] {
		delete(c.viewers, v)
		close(v.ch)
		if len(c.viewers) == 0 {
			c.alone = time.Now()
			c.sendLocked(wire.Still, nil)
		}
	}
}

// Stop writes a state for every console and ends them; the next Watch boots a new one.
func (f *Fleet) Stop(ctx context.Context) {
	f.mu.Lock()
	cs := make([]*console, 0, len(f.consoles))
	for _, c := range f.consoles {
		cs = append(cs, c)
	}
	clear(f.consoles)
	f.mu.Unlock()
	for _, c := range cs {
		c.snapshotReason(ReasonPark)
		c.halt()
	}
	done := make(chan struct{})
	go func() { f.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-ctx.Done():
	}
}

type console struct {
	f        *Fleet
	cart     Cart
	stop     chan struct{}
	wake     chan struct{} // the party or a battler changed (watchVitals): watchGame reads now
	stopOnce sync.Once

	mu              sync.Mutex
	viewers         map[*Viewer]bool
	alone           time.Time // since when it has had no viewer
	paused          bool
	holding         bool // a hold paused it for a write (see hold, unhold)
	keys            uint16
	pressed         time.Time // the last key down, for active & active-only snapshots
	lastSnapPressed time.Time // c.pressed when the last periodic snapshot succeeded
	conn            net.Conn  // nil while (re)starting
	proc            *os.Process
	up              time.Time   // when conn came up
	crashes         []time.Time // the supervisor's, in the last minute when written
	restarting      bool        // an admin killed the process: not a crash
	block           *gen3.Write // the Nuzlocke catch block, poked at every read (Fleet.CatchBlock)
	utcOffset       *int        // the player's minutes east of UTC, nil not known (Cart.UTCOffset)
	reportNow       bool        // the next read reports progress (after a Nuzlocke write)

	hmu    sync.Mutex // one hold at a time; taken before c.mu, never under it
	wmu    sync.Mutex // one writer at a time on conn
	states chan []byte
	pmu    sync.Mutex // one Peek at a time; taken before c.mu, never under it
	peeked chan []byte
	smu    sync.Mutex // held while a state is written: none is written once halted

	rmu     sync.Mutex // one Replay at a time
	replays chan []byte
}

func (c *console) active() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return time.Since(c.pressed) < activeFor
}

func (c *console) dir(kind string) string {
	return filepath.Join(c.f.dataDir, kind, strconv.FormatInt(c.cart.PibID, 10))
}
func (c *console) savePath() string {
	return filepath.Join(c.dir("saves"), strconv.FormatInt(c.cart.RunID, 10)+".sav")
}
func (c *console) stateDir() string {
	return filepath.Join(c.dir("states"), strconv.FormatInt(c.cart.RunID, 10))
}

// halt ends the console for good (Stop, park): no restart.
func (c *console) halt() {
	c.stopOnce.Do(func() { close(c.stop) })
	c.send(0, nil) // closes the socket: the process exits
}

func (c *console) stopping() bool {
	select {
	case <-c.stop:
		return true
	default:
		return false
	}
}

// send writes to the console if it is up; kind 0 closes the socket instead (Stop).
func (c *console) send(k wire.Kind, p []byte) {
	c.mu.Lock()
	conn := c.conn
	c.mu.Unlock()
	if conn == nil {
		return
	}
	if k == 0 {
		conn.Close()
		return
	}
	c.write(conn, k, p)
}

// sendLocked is send for a caller holding c.mu (lock order c.mu, then wmu), so that the decision
// and the message cannot be split by another sender.
func (c *console) sendLocked(k wire.Kind, p []byte) {
	if c.conn == nil {
		return
	}
	c.write(c.conn, k, p)
}

// write sends one message. A console that has not read it within 2 s is stuck: closing its
// socket makes the supervisor restart it (a half-written message would corrupt the stream).
func (c *console) write(conn net.Conn, k wire.Kind, p []byte) {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if wire.Write(conn, k, p) != nil {
		conn.Close()
	}
}

func (c *console) broadcast(m wire.Msg) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for v := range c.viewers {
		select {
		case v.ch <- m:
		default: // too far behind: a skipped delta would garble the screen, so drop it
			c.drop(v)
		}
	}
}

// supervise runs the console and runs it again after a crash, until Stop or too many crashes.
func (c *console) supervise() {
	defer c.f.wg.Done()
	log := slog.With("pib", c.cart.PibID, "run", c.cart.RunID)
	var crashes []time.Time
	tick := time.NewTicker(snapshotEvery)
	defer tick.Stop()
	go func() {
		for {
			select {
			case <-c.stop:
				return
			case <-tick.C:
				c.snapshotIfActive()
			}
		}
	}()
	go c.watchGame()
	go c.watchWhere()
	go c.lifecycle()
	for {
		err := c.run()
		if c.stopping() {
			return
		}
		c.mu.Lock()
		byAdmin := c.restarting
		c.restarting = false
		c.mu.Unlock()
		if byAdmin {
			log.Info("console restarted by an admin")
			c.broadcast(wire.Msg{Kind: wire.Restarting})
			continue
		}
		now := time.Now()
		crashes = append(slices.DeleteFunc(crashes, func(t time.Time) bool { return now.Sub(t) > time.Minute }), now)
		crashesTotal.Inc()
		c.mu.Lock()
		c.crashes = slices.Clone(crashes)
		c.mu.Unlock()
		log.Error("console crashed", "err", err, "inLastMinute", len(crashes))
		if len(crashes) >= 5 {
			log.Error("console gave up after 5 crashes in a minute")
			c.f.forget(c)
			c.mu.Lock()
			for v := range c.viewers {
				c.drop(v)
			}
			c.mu.Unlock()
			return
		}
		c.broadcast(wire.Msg{Kind: wire.Restarting})
		select {
		case <-c.stop:
			return
		case <-time.After(time.Second):
		}
	}
}

// run boots one console process and pumps its messages until it ends.
func (c *console) run() error {
	if err := os.MkdirAll(c.dir("saves"), 0o755); err != nil {
		return err
	}
	// Close-on-exec, under ForkLock: a console that inherits a socket's other end never sees it close.
	syscall.ForkLock.RLock()
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err == nil {
		syscall.CloseOnExec(fds[0])
		syscall.CloseOnExec(fds[1])
	}
	syscall.ForkLock.RUnlock()
	if err != nil {
		return err
	}
	ours, theirs := os.NewFile(uintptr(fds[0]), "brain"), os.NewFile(uintptr(fds[1]), "console")
	cmd := exec.Command(c.f.self, "console")
	cmd.ExtraFiles = []*os.File{theirs} // fd 3
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	err = cmd.Start()
	theirs.Close()
	if err != nil {
		ours.Close()
		return err
	}
	conn, err := net.FileConn(ours)
	ours.Close()
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return err
	}
	defer func() {
		c.mu.Lock()
		c.conn = nil
		c.mu.Unlock()
		conn.Close()
		_ = cmd.Wait()
	}()

	state := c.newestState()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	for _, m := range []wire.Msg{{Kind: wire.Boot, Payload: c.cart.ROM}, {Kind: wire.Path, Payload: []byte(c.savePath())}, {Kind: wire.State, Payload: state}} {
		if err := wire.Write(conn, m.Kind, m.Payload); err != nil {
			return err
		}
	}
	if k, _, err := wire.Read(conn); err != nil || k != wire.Ready {
		return fmt.Errorf("console did not boot: %c %v", k, err)
	}
	_ = conn.SetDeadline(time.Time{})
	looks, _ := json.Marshal(c.f.looksNow()) // before c.mu: Watch takes f.mu, then c.mu
	c.mu.Lock()
	c.conn, c.proc, c.up = conn, cmd.Process, time.Now()
	c.sendLocked(wire.Keys, binary.LittleEndian.AppendUint16(nil, c.keys))
	if looks != nil {
		c.sendLocked(wire.Looks, looks) // the turf tint from its first frame
	}
	c.sendUTCOffsetLocked()
	if c.paused || c.holding { // nobody watches, or a hold is mid-write (unhold resumes it)
		c.sendLocked(wire.Pause, nil)
	}
	c.mu.Unlock()
	if c.stopping() { // Stop came while it booted
		return nil
	}

	for {
		k, p, err := wire.Read(conn)
		if err != nil {
			return err
		}
		switch k {
		case wire.Video, wire.Audio:
			streamBytes.WithLabelValues(map[wire.Kind]string{wire.Video: "video", wire.Audio: "audio"}[k]).Add(float64(len(p)))
			c.broadcast(wire.Msg{Kind: k, Payload: p})
		case wire.Music, wire.Effect:
			c.broadcast(wire.Msg{Kind: k, Payload: p})
		case wire.State:
			select {
			case c.states <- p:
			default:
			}
		case wire.Peeked:
			select {
			case c.peeked <- p:
			default:
			}
		case wire.Replay:
			select {
			case c.replays <- p:
			default:
			}
		case wire.Still:
			if c.f.OnStill != nil && len(p) > 0 {
				go c.f.OnStill(c.cart.PibID, p)
			}
		case wire.LinkMsg:
			if c.f.OnLinkMsg != nil && len(p) > 0 {
				c.f.OnLinkMsg(c.cart.PibID, p)
			}
		}
	}
}

// lifecycle pauses a console nobody watches and parks one nobody has watched for parkAfter.
func (c *console) lifecycle() {
	tick := time.NewTicker(c.f.lifeEvery)
	defer tick.Stop()
	for {
		select {
		case <-c.stop:
			return
		case <-tick.C:
		}
		c.mu.Lock()
		alone := time.Duration(0)
		if len(c.viewers) == 0 {
			alone = time.Since(c.alone)
		}
		if alone >= c.f.pauseAfter && !c.paused && c.conn != nil {
			c.paused = true
			c.sendLocked(wire.Pause, nil) // under c.mu: a Watch's Resume cannot land before it
		}
		c.mu.Unlock()
		if alone >= c.f.parkAfter {
			c.park()
			return
		}
	}
}

// SendLink forwards a LinkPlug, LinkUnplug, or LinkMsg to pib's running console process.
// Plugging a cable triggers a pre-link safety snapshot asynchronously.
func (f *Fleet) SendLink(pib int64, k wire.Kind, payload []byte) {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c != nil {
		if k == wire.LinkPlug {
			go c.snapshotReason(ReasonPreLink)
		}
		c.send(k, payload)
	}
}

// SendPoke writes raw wire.Poke operations directly to pib's running console process.
func (f *Fleet) SendPoke(pib int64, payload []byte) {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c != nil {
		c.send(wire.Poke, payload)
	}
}

// forget removes c from the fleet, unless Stop already did and a newer console took its place.
func (f *Fleet) forget(c *console) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.consoles[c.cart.PibID] == c {
		delete(f.consoles, c.cart.PibID)
	}
}

// park writes a state and ends the console; the next Watch boots a new one from that state.
func (c *console) park() {
	c.snapshotReason(ReasonPark)
	f := c.f
	f.mu.Lock()
	c.mu.Lock()
	watched := len(c.viewers) > 0 // someone came back while the state was written
	c.mu.Unlock()
	if !watched && f.consoles[c.cart.PibID] == c { // Stop may have put a newer one there
		delete(f.consoles, c.cart.PibID)
	}
	f.mu.Unlock()
	if !watched {
		slog.Info("console parked", "pib", c.cart.PibID, "run", c.cart.RunID)
		c.halt()
	}
}

// peek reads the console's memory; nil when it is not up or does not answer within 2 s. The
// answer echoes its request: a late answer to an earlier ask is skipped, not taken for this one.
func (c *console) peek(addr, n uint32) []byte {
	c.pmu.Lock()
	defer c.pmu.Unlock()
	c.mu.Lock()
	up := c.conn != nil
	c.mu.Unlock()
	if !up {
		return nil
	}
	q := binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint32(nil, addr), n)
	select { // drop a late answer to an earlier ask of the same address: it may predate a Pause
	case <-c.peeked:
	default:
	}
	c.send(wire.Peek, q)
	deadline := time.After(2 * time.Second)
	for {
		select {
		case p := <-c.peeked:
			if len(p) >= 8 && bytes.Equal(p[:8], q) {
				return p[8:]
			}
		case <-deadline:
			return nil
		}
	}
}

// watchGame reads the game every readEvery (at once when watchVitals wakes it), keeps turf weather on it (Weather) and reports progress (see
// Fleet.OnProgress).
func (c *console) watchGame() {
	tick := time.NewTicker(readEvery)
	defer tick.Stop()
	var last gen3.Snapshot
	var have bool
	var mine wrote // the turf weather last written; kept over restarts: a state holds it
	var reported time.Time
	for {
		select {
		case <-c.stop:
			return
		case <-tick.C:
		case <-c.wake:
		}
		if c.f.OnProgress == nil {
			continue
		}
		c.mu.Lock()
		up, block, now := c.conn != nil, c.block, c.reportNow
		c.reportNow = false
		c.mu.Unlock()
		if !up {
			have = false // a restarted console is a new baseline
			continue
		}
		if block != nil {
			c.poke([]gen3.Write{*block}) // not answered; cheap, and a boot or soft reset has it back within a second
		}
		s, ok := gen3.Read(c.cart.Game, c.peek)
		if !ok {
			continue
		}
		if b, ok := gen3.ReadBattle(c.cart.Game, c.peek); ok {
			s.Battle = b
		} else if have {
			s.Battle = last.Battle // mid-turn or the transition: the last choosing point's
			if v, ok := gen3.ReadBattleVitals(c.cart.Game, c.peek); ok && s.Battle.On {
				s.Battle = s.Battle.Follow(v)
			}
		}
		if have && s.Battle.On {
			s.Party = gen3.KeepOrder(last.Party, s.Party)
		}
		var ev []gen3.Event
		if have {
			ev = gen3.Diff(last, s)
		}
		if blackedOut(ev) {
			go c.replay() // the ring holds the battle's last seconds: ask before it rolls on
		}
		prevBattle := last.Battle
		prevParty := last.Party
		lentBefore := len(last.Lent)
		hadPrev := have
		last, have = s, true
		if c.f.Weather {
			mine = c.turfWeather(s, c.f.looksNow(), mine)
		}
		if now || !hadPrev || len(ev) > 0 || !last.Battle.Equal(prevBattle) || !slices.Equal(last.Party, prevParty) || len(last.Lent) != lentBefore || time.Since(reported) >= progressEvery { // battle or party change: report at once
			c.f.OnProgress(c.cart.RunID, s, ev, c.active())
			reported = time.Now()
		}
	}
}

// snapshotIfActive takes a periodic auto snapshot only if the player pressed keys since the
// previous periodic snapshot and the console is not paused.
func (c *console) snapshotIfActive() {
	c.mu.Lock()
	paused := c.paused
	pressed := c.pressed
	last := c.lastSnapPressed
	c.mu.Unlock()
	if paused || pressed.IsZero() || !pressed.After(last) {
		return
	}
	if c.snapshotReason(ReasonAuto) {
		c.mu.Lock()
		if pressed.After(c.lastSnapPressed) {
			c.lastSnapPressed = pressed
		}
		c.mu.Unlock()
	}
}

// snapshot asks the console for a state and writes it as a ReasonAuto state.
func (c *console) snapshot() {
	c.snapshotReason(ReasonAuto)
}

// snapshotReason asks the console for a state and writes it compressed with reason in its filename.
func (c *console) snapshotReason(reason string) bool {
	select { // a late answer to an earlier ask is stale
	case <-c.states:
	default:
	}
	c.send(wire.SaveState, nil)
	var st []byte
	select {
	case st = <-c.states:
	case <-time.After(5 * time.Second):
		return false // not up: nothing new to keep
	}
	c.smu.Lock()
	defer c.smu.Unlock()
	if c.stopping() { // halted meanwhile: a state now could land after a Restore
		return false
	}
	if err := c.writeStateReason(st, reason); err != nil {
		writeFailures.Inc()
		slog.Error("state write failed", "pib", c.cart.PibID, "reason", reason, "err", err)
		return false
	}
	return true
}

func (c *console) writeState(st []byte) error {
	return c.writeStateReason(st, ReasonAuto)
}

func (c *console) writeStateReason(st []byte, reason string) error {
	dir := c.stateDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	payload, err := encodeStatePayload(c.cart.SHA1, st)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(payload)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	name := filepath.Join(dir, stateFileName(time.Now().UnixMilli(), reason))
	if err := os.Rename(tmp.Name(), name); err != nil {
		return err
	}
	pruneStateDir(dir)
	return nil
}

// stateFiles lists this run's state files, newest first.
func (c *console) stateFiles() []string {
	ms := listStateMeta(c.stateDir())
	paths := make([]string, len(ms))
	for i, m := range ms {
		paths[i] = m.path
	}
	return paths
}

// newestState is the newest state made from this cartridge, without its header (and decompressed); nil = start fresh.
func (c *console) newestState() []byte {
	for _, p := range c.stateFiles() {
		b, err := os.ReadFile(p)
		if err == nil {
			if raw, ok := decodeStatePayload(c.cart.SHA1, b); ok {
				return raw
			}
		}
		slog.Warn("state skipped: unreadable or from another cartridge", "path", p, "err", err)
	}
	return nil
}
