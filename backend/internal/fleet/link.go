package fleet

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
	"github.com/tomassirio/PPPPv3/backend/internal/worker"
)

const linkXferTimeout = 2 * time.Second

// linkHub coordinates 2–4 player GBA SIO_MULTI transfers across worker pods.
type linkHub struct {
	mu       sync.Mutex
	nextID   uint64
	sessions map[uint64]*linkSession
	byPib    map[int64]*linkSession
}

type linkSession struct {
	id         uint64
	pibs       []int64
	slots      map[int64]int
	pendingSeq uint32
	words      [4]uint16
	replied    [4]bool
	got        int
	timer      *time.Timer
}

func newLinkHub() linkHub {
	return linkHub{
		sessions: map[uint64]*linkSession{},
		byPib:    map[int64]*linkSession{},
	}
}

// LinkStart plugs 2–4 active consoles (on any workers) into a single GBA SIO_MULTI session.
// pibs[0] is slot 0 (Master); pibs[1..N-1] are Slaves.
func (f *Fleet) LinkStart(pibs []int64) (uint64, error) {
	if len(pibs) < 2 || len(pibs) > 4 {
		return 0, fmt.Errorf("fleet: link requires 2 to 4 players, got %d", len(pibs))
	}
	seen := map[int64]bool{}
	for _, p := range pibs {
		if seen[p] {
			return 0, errors.New("fleet: duplicate player in link session")
		}
		seen[p] = true
	}

	// Verify all consoles are currently placed on a worker.
	f.mu.Lock()
	targets := make([]*link, len(pibs))
	for i, p := range pibs {
		c := f.consoles[p]
		if c == nil || len(c.viewers) == 0 {
			f.mu.Unlock()
			return 0, fmt.Errorf("fleet: player %d is not actively playing", p)
		}
		targets[i] = c.l
	}
	f.mu.Unlock()

	f.hub.mu.Lock()
	for _, p := range pibs {
		if f.hub.byPib[p] != nil {
			f.hub.mu.Unlock()
			return 0, fmt.Errorf("fleet: player %d is already linked", p)
		}
	}
	f.hub.nextID++
	id := f.hub.nextID
	sess := &linkSession{
		id:    id,
		pibs:  append([]int64(nil), pibs...),
		slots: make(map[int64]int, len(pibs)),
	}
	for i, p := range pibs {
		sess.slots[p] = i
		f.hub.byPib[p] = sess
	}
	f.hub.sessions[id] = sess
	f.hub.mu.Unlock()

	for i, p := range pibs {
		targets[i].send(wire.LinkPlug, p, wire.PackLinkPlug(id, uint8(i), uint8(len(pibs))))
	}
	return id, nil
}

// LinkStop ends a link session and unplugs all participating consoles.
func (f *Fleet) LinkStop(sessionID uint64) {
	f.hub.mu.Lock()
	sess := f.hub.sessions[sessionID]
	if sess == nil {
		f.hub.mu.Unlock()
		return
	}
	f.removeLinkSessionLocked(sess)
	f.hub.mu.Unlock()
	f.unplugAll(sess.pibs)
}

// LinkStopPib ends whichever link session pib is in (no-op if not linked).
func (f *Fleet) LinkStopPib(pib int64) {
	f.hub.mu.Lock()
	sess := f.hub.byPib[pib]
	if sess == nil {
		f.hub.mu.Unlock()
		return
	}
	f.removeLinkSessionLocked(sess)
	f.hub.mu.Unlock()
	f.unplugAll(sess.pibs)
}

func (f *Fleet) removeLinkSessionLocked(sess *linkSession) {
	if sess.timer != nil {
		sess.timer.Stop()
		sess.timer = nil
	}
	delete(f.hub.sessions, sess.id)
	for _, p := range sess.pibs {
		if f.hub.byPib[p] == sess {
			delete(f.hub.byPib, p)
		}
	}
}

func (f *Fleet) unplugAll(pibs []int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range pibs {
		if c := f.consoles[p]; c != nil {
			c.l.send(wire.LinkUnplug, p, nil)
		}
	}
}

func (f *Fleet) sendToPibs(pibs []int64, k wire.Kind, payload []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range pibs {
		if c := f.consoles[p]; c != nil {
			c.l.send(k, p, payload)
		}
	}
}

func (f *Fleet) handleLinkMsg(pib int64, payload []byte) {
	pkt, err := wire.UnpackLinkMsg(payload)
	if err != nil {
		return
	}
	f.hub.mu.Lock()
	sess := f.hub.sessions[pkt.Session]
	if sess == nil {
		f.hub.mu.Unlock()
		return
	}
	slot, ok := sess.slots[pib]
	if !ok {
		f.hub.mu.Unlock()
		return
	}
	switch pkt.Op {
	case wire.LinkMasterStart:
		if slot != 0 {
			f.hub.mu.Unlock()
			return
		}
		if sess.timer != nil {
			sess.timer.Stop()
		}
		sess.pendingSeq = pkt.Seq
		sess.words = [4]uint16{pkt.Words[0], 0xFFFF, 0xFFFF, 0xFFFF}
		sess.replied = [4]bool{true, false, false, false}
		sess.got = 1
		seq := pkt.Seq
		sessID := sess.id
		sess.timer = time.AfterFunc(linkXferTimeout, func() {
			f.timeoutLinkXfer(sessID, seq)
		})
		slaves := append([]int64(nil), sess.pibs[1:]...)
		f.hub.mu.Unlock()

		req := wire.PackLinkMsg(wire.LinkPacket{
			Op:      wire.LinkSlaveReq,
			Session: sessID,
			Seq:     seq,
			Words:   [4]uint16{pkt.Words[0], 0xFFFF, 0xFFFF, 0xFFFF},
		})
		f.sendToPibs(slaves, wire.LinkMsg, req)

	case wire.LinkSlaveReply:
		if slot == 0 || pkt.Seq != sess.pendingSeq || sess.replied[slot] {
			f.hub.mu.Unlock()
			return
		}
		sess.words[slot] = pkt.Words[slot]
		sess.replied[slot] = true
		sess.got++
		if sess.got < len(sess.pibs) {
			f.hub.mu.Unlock()
			return
		}
		if sess.timer != nil {
			sess.timer.Stop()
			sess.timer = nil
		}
		done := wire.PackLinkMsg(wire.LinkPacket{
			Op:      wire.LinkDone,
			Session: sess.id,
			Seq:     sess.pendingSeq,
			Words:   sess.words,
		})
		// Send LinkDone to all Slaves BEFORE Master so Master cannot wake up and send
		// LinkMasterStart(seq+1) before LinkDone(seq) is already queued to every Slave.
		slaves := append([]int64(nil), sess.pibs[1:]...)
		master := sess.pibs[0]
		f.hub.mu.Unlock()
		f.sendToPibs(slaves, wire.LinkMsg, done)
		f.sendToPibs([]int64{master}, wire.LinkMsg, done)

	case wire.LinkFrame:
		if slot != 0 {
			f.hub.mu.Unlock()
			return
		}
		slaves := append([]int64(nil), sess.pibs[1:]...)
		f.hub.mu.Unlock()
		f.sendToPibs(slaves, wire.LinkMsg, payload)

	default:
		f.hub.mu.Unlock()
	}
}

func (f *Fleet) timeoutLinkXfer(sessID uint64, seq uint32) {
	f.hub.mu.Lock()
	sess := f.hub.sessions[sessID]
	if sess == nil || sess.pendingSeq != seq || sess.got >= len(sess.pibs) {
		f.hub.mu.Unlock()
		return
	}
	sess.timer = nil
	done := wire.PackLinkMsg(wire.LinkPacket{
		Op:      wire.LinkDone,
		Session: sess.id,
		Seq:     seq,
		Words:   sess.words, // missing slaves remain 0xFFFF
	})
	slaves := append([]int64(nil), sess.pibs[1:]...)
	master := sess.pibs[0]
	f.hub.mu.Unlock()
	f.sendToPibs(slaves, wire.LinkMsg, done)
	f.sendToPibs([]int64{master}, wire.LinkMsg, done)
}

// Poke sends raw wire.Poke memory writes to pib's running console (used by map invasions).
func (f *Fleet) Poke(pib int64, payload []byte) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return fmt.Errorf("fleet: player %d has no active console", pib)
	}
	c.l.send(wire.Poke, pib, payload)
	return nil
}

// StartInvasionBattle attempts a real live 2-player PvP link battle on BOTH consoles first.
// If the target is offline or busy (not free in the overworld), it falls back to a Secret Base AI
// ghost battle on the invader's console using the target's live party, returning mode "pvp" or "ai".
func (f *Fleet) StartInvasionBattle(invader, target int64, _, targetName, invaderSprite, targetSprite string) (string, error) {
	f.mu.Lock()
	cInv := f.consoles[invader]
	cTgt := f.consoles[target]
	if cInv == nil || len(cInv.viewers) == 0 {
		f.mu.Unlock()
		return "", errors.New("you must be actively connected to invade")
	}
	lInv := cInv.l
	var lTgt *link
	tgtOnline := false
	if cTgt != nil {
		lTgt = cTgt.l
		tgtOnline = len(cTgt.viewers) > 0
	}
	f.mu.Unlock()

	var tgtParty worker.PartySnapshot
	haveTgtParty := false
	if lTgt != nil {
		if err := lTgt.ask(target, worker.AdminAsk{Op: "party"}, &tgtParty); err == nil {
			haveTgtParty = true
		}
	}

	// Primary path: real live 2-player PvP over cross-pod GBA SIO_MULTI link cable.
	// Launch target first so if target is busy/blocked, invader is still free on the overworld for
	// the AI ghost fallback; CB2_InitBattle waits for the link partner to connect.
	if tgtOnline && haveTgtParty {
		var invParty worker.PartySnapshot
		if err := lInv.ask(invader, worker.AdminAsk{Op: "party"}, &invParty); err == nil {
			players := []gen3.LinkPlayerIdentity{invParty.Identity, tgtParty.Identity}
			f.LinkStopPib(invader)
			f.LinkStopPib(target)
			if sessID, err := f.LinkStart([]int64{invader, target}); err == nil {
				if errTgt := lTgt.ask(target, worker.AdminAsk{Op: "pvp", PvPPlayers: players, PvPSlot: 1, PvPFoeSprite: invaderSprite}, nil); errTgt == nil {
					if errInv := lInv.ask(invader, worker.AdminAsk{Op: "pvp", PvPPlayers: players, PvPSlot: 0, PvPFoeSprite: targetSprite}, nil); errInv == nil {
						return "pvp", nil
					} else {
						f.LinkStop(sessID)
						return "", fmt.Errorf("launch invader pvp battle: %w", errInv)
					}
				}
				// Target was busy/blocked; unplug and fall through to AI ghost fallback below.
				f.LinkStop(sessID)
			}
		}
	}

	// Fallback path: PvAI Secret Base ghost battle on invader's console using target's party.
	if lTgt == nil {
		return "", errors.New("target player has no running console for AI ghost battle")
	}
	if !haveTgtParty {
		if err := lTgt.ask(target, worker.AdminAsk{Op: "party"}, &tgtParty); err != nil {
			return "", fmt.Errorf("read target party for AI ghost: %w", err)
		}
	}
	if err := lInv.ask(invader, worker.AdminAsk{
		Op: "invade",
		Invasion: &worker.InvasionSpec{
			FoeName:      targetName,
			FoeGender:    tgtParty.Gender,
			FoeTrainerID: uint16(target),
			FoeParty:     tgtParty.Party,
		},
	}, nil); err != nil {
		return "", fmt.Errorf("launch AI ghost battle: %w", err)
	}
	return "ai", nil
}
