// Package link manages 2–4 player GBA Cable Club rooms (trading, 1v1 battling, 2v2 multi battles,
// mixing records) across Kubernetes worker pods, and Dark Souls-style overworld map invasions
// triggered when two Pibs meet on the same map and neither is in a dialogue, menu, or battle.
package link

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

const (
	invasionTTL      = 20 * time.Second
	invasionCooldown = 1 * time.Hour // target cannot be invaded again for 1 hour after a live PvP invasion
)

var (
	ErrBadKind       = errors.New("kind must be trade, battle, multi, or mix")
	ErrAlreadyInRoom = errors.New("you are already in a room or link session")
	ErrNotInRoom     = errors.New("you are not in a room")
	ErrRoomNotFound  = errors.New("room not found")
	ErrRoomFull      = errors.New("room is full")
	ErrNotHost       = errors.New("only the room host can start the link")
	ErrTooFewPlayers = errors.New("need at least 2 players to start a link")
	ErrSelfTarget    = errors.New("cannot invade yourself")
	ErrSameSide      = errors.New("you can only invade players from the opposing team")
	ErrTooFar        = errors.New("move adjacent to the player (distance 1) to invade")
	ErrNotStanding   = errors.New("player is not free in the overworld (in a battle, menu, or dialogue)")
	ErrDifferentMap  = errors.New("you must be on the same map to invade")
	ErrSafeZone      = errors.New("cannot invade inside a safe zone (Pokémon Center, Gym, League, etc.)")
	ErrCooldown      = errors.New("that Pib was invaded recently; try again later")
	ErrInvasionGone  = errors.New("invasion expired or not found")
)

// Spot is where a Pib currently stands free in the overworld (from ground.Standing).
type Spot struct {
	Map        string
	Group, Num int8
	X, Y       int16
	Handle     string
	Side       string
	Game       gen3.Game
}

// Deps are the callbacks wired by app so link stays decoupled from fleet, ground, and live.
type Deps struct {
	LinkStart        func(pibs []int64) (uint64, error)
	LinkStop         func(sessionID uint64)
	LinkStopPib      func(pib int64)
	StartInvasion    func(invader, target int64, invaderName, targetName, invaderSprite, targetSprite string) (mode string, err error)
	AwardInvasion    func(winnerPib int64, game gen3.Game, group, num int8, inv Invasion)
	OnCooldownChange func()
	Profile          func(pib int64) (game gen3.Game, gender, sprite string, party []gen3.Mon)
	Standing         func(pib int64) (Spot, bool)
	Locate           func(pib int64) (Spot, bool, bool)                   // optional: returns target spot even if busy for AI fallback
	Dig              func(pib int64, kind string, sprites []string) error // optional: takes the player to kind's counter on a Pokémon Center's 2F; sprites: each slot's, for the link room
	Send             func(pib int64, v any)
	Online           func(pib int64) bool // optional: has a tab open (invites go only to Pibs who can answer)
	Broadcast        func(v any)
	Handle           func(pib int64) string
	Side             func(pib int64) string
	// Record, if set, keeps what happened in the Cable Club and on the map (ev:link): kind, the Pib
	// it is about, d with every Pib it is about ("pibs"). Must not block.
	Record func(kind string, pib int64, d map[string]any)
}

// Member is one Pib inside a Cable Club room or active link session.
type Member struct {
	Pib    int64  `json:"pib"`
	Handle string `json:"handle"`
	Side   string `json:"side"`
	Slot   int    `json:"slot"` // 0 = Master, 1..3 = Slaves
}

// Room is a waiting 2–4 player Cable Club room.
type Room struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"` // trade, battle, multi, mix
	Host       int64     `json:"host"`
	MaxPlayers int       `json:"maxPlayers"`
	Members    []Member  `json:"members"`
	CreatedAt  time.Time `json:"createdAt"`
}

// Session is an active cross-pod 2–4 player GBA link cable session.
type Session struct {
	ID        uint64    `json:"id"`
	Kind      string    `json:"kind"`
	Members   []Member  `json:"members"`
	StartedAt time.Time `json:"startedAt"`

	parties map[int64][]gen3.Mon // each member's party when it started: what changed hands is a trade
	results map[int64]uint8      // each member's last battle outcome in it (gen3.BattleOutcome*)
}

// Invasion is a Dark Souls-style map battle triggered from seeing another Pib on the overworld.
type Invasion struct {
	ID            string     `json:"id"`
	Invader       int64      `json:"invader"`
	InvaderHandle string     `json:"invaderHandle"`
	InvaderSide   string     `json:"invaderSide"`
	InvaderGame   gen3.Game  `json:"invaderGame,omitempty"`
	InvaderGender string     `json:"invaderGender,omitempty"`
	InvaderSprite string     `json:"invaderSprite,omitempty"`
	InvaderParty  []gen3.Mon `json:"invaderParty,omitempty"`
	Target        int64      `json:"target"`
	TargetHandle  string     `json:"targetHandle"`
	TargetSide    string     `json:"targetSide"`
	TargetGame    gen3.Game  `json:"targetGame,omitempty"`
	TargetGender  string     `json:"targetGender,omitempty"`
	TargetSprite  string     `json:"targetSprite,omitempty"`
	TargetParty   []gen3.Mon `json:"targetParty,omitempty"`
	Map           string     `json:"map"`
	Mode          string     `json:"mode"`   // "live" (real link battle) or "ghost" (Secret Base AI)
	Status        string     `json:"status"` // "pending", "active", "declined", "expired"
	SessionID     uint64     `json:"sessionId,omitempty"`
	ExpiresAt     time.Time  `json:"expiresAt"`
}

// StateView is returned by GET /api/v1/link for a signed-in Pib.
type StateView struct {
	Rooms    []Room    `json:"rooms"`
	Room     *Room     `json:"room,omitempty"`
	Session  *Session  `json:"session,omitempty"`
	Invasion *Invasion `json:"invasion,omitempty"`
	Invites  []Invite  `json:"invites,omitempty"` // to pib, still open
	// Unready: in pib's room, the Pibs its counter would turn away, and why ("doesn't have the
	// Pokédex yet"): the invite list shows it instead of an Invite button.
	Unready map[int64]string `json:"unready,omitempty"`
}

type Service struct {
	deps Deps
	now  func() time.Time

	mu            sync.Mutex
	nextRoom      int64
	nextInvasion  int64
	rooms         map[string]*Room
	roomByPib     map[int64]*Room
	sessions      map[uint64]*Session
	sessionByPib  map[int64]*Session
	invasions     map[string]*Invasion
	invadedAt     map[int64]time.Time // pib -> last live PvP invasion time
	invasionByPib map[int64]*Invasion
	activeBattles map[int64]*activeInvasion
	nextInvite    int64
	invites       map[string]*Invite
	ready         map[int64]Ready // each Pib's game as last read: what the Cable Club asks of it
}

type activeInvasion struct {
	inv        Invasion
	game       gen3.Game
	group, num int8
	seenBattle map[int64]bool
	settled    bool
	unplugged  bool
}

func New(deps Deps) *Service {
	return &Service{
		deps:          deps,
		now:           time.Now,
		rooms:         map[string]*Room{},
		roomByPib:     map[int64]*Room{},
		sessions:      map[uint64]*Session{},
		sessionByPib:  map[int64]*Session{},
		invasions:     map[string]*Invasion{},
		invadedAt:     map[int64]time.Time{},
		invasionByPib: map[int64]*Invasion{},
		activeBattles: map[int64]*activeInvasion{},
		invites:       map[string]*Invite{},
		ready:         map[int64]Ready{},
	}
}

// CooldownUntil returns when pib's live PvP invasion cooldown expires (zero if not on cooldown).
func (s *Service) CooldownUntil(pib int64) time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	last, ok := s.invadedAt[pib]
	if !ok {
		return time.Time{}
	}
	until := last.Add(invasionCooldown)
	if !until.After(s.now()) {
		delete(s.invadedAt, pib)
		return time.Time{}
	}
	return until
}

// ResetCooldown clears the invasion cooldown for pib (or all Pibs when pib == 0).
func (s *Service) ResetCooldown(pib int64) {
	s.mu.Lock()
	if pib == 0 {
		clear(s.invadedAt)
	} else {
		delete(s.invadedAt, pib)
	}
	s.mu.Unlock()
	if s.deps.OnCooldownChange != nil {
		s.deps.OnCooldownChange()
	}
	if s.deps.Broadcast != nil {
		s.deps.Broadcast(map[string]any{"t": "cooldown_reset", "pib": pib})
	}
}

// ObserveWhere watches overworld/battle-outcome transitions to award turf points when an active
// invasion battle finishes, and unplugs the virtual link cable once the player returns to the overworld.
func (s *Service) ObserveWhere(pib int64, ow bool, battleOutcome uint8) {
	s.mu.Lock()
	if sess := s.sessionByPib[pib]; sess != nil && sess.results != nil && battleOutcome != 0 {
		sess.results[pib] = battleOutcome // a Cable Club battle's: kept with the session's end
	}
	ab := s.activeBattles[pib]
	if ab == nil {
		s.mu.Unlock()
		return
	}
	if !ow {
		ab.seenBattle[pib] = true
	}
	var awardWinner int64
	var awardGame gen3.Game
	var awardGroup, awardNum int8
	var awardInv Invasion
	var clearWinnerCD bool
	if ab.seenBattle[pib] && !ab.settled && battleOutcome != 0 {
		ab.settled = true
		awardInv = ab.inv
		awardGame, awardGroup, awardNum = ab.game, ab.group, ab.num
		switch battleOutcome {
		case gen3.BattleOutcomeWon:
			awardWinner = pib
		case gen3.BattleOutcomeLost, gen3.BattleOutcomeRan, gen3.BattleOutcomeForfeited:
			if ab.inv.Mode == "pvp" {
				if pib == ab.inv.Invader {
					awardWinner = ab.inv.Target
				} else {
					awardWinner = ab.inv.Invader
				}
			}
		}
		// Only the loser stays on the 1-hour invasion cooldown; the winner is immediately open again.
		if awardWinner != 0 && ab.inv.Mode == "pvp" {
			delete(s.invadedAt, awardWinner)
			clearWinnerCD = true
		}
	}
	var unplugPib int64
	if ab.seenBattle[pib] && ow {
		if ab.inv.Mode == "pvp" && !ab.unplugged {
			ab.unplugged = true
			unplugPib = pib
		}
		delete(s.activeBattles, ab.inv.Invader)
		delete(s.activeBattles, ab.inv.Target)
	}
	s.mu.Unlock()

	if clearWinnerCD {
		if s.deps.OnCooldownChange != nil {
			s.deps.OnCooldownChange()
		}
		if s.deps.Broadcast != nil {
			s.deps.Broadcast(map[string]any{"t": "cooldown_reset", "pib": awardWinner})
		}
	}
	if awardInv.ID != "" {
		s.record("invasion_settled", awardInv.Invader, []int64{awardInv.Invader, awardInv.Target},
			map[string]any{"invasion": awardInv.ID, "mode": awardInv.Mode, "winner": awardWinner, "outcome": outcome(battleOutcome), "by": pib})
	}
	if awardWinner != 0 && s.deps.AwardInvasion != nil {
		s.deps.AwardInvasion(awardWinner, awardGame, awardGroup, awardNum, awardInv)
	}
	if unplugPib != 0 && s.deps.LinkStopPib != nil {
		s.deps.LinkStopPib(unplugPib)
	}
}

// record keeps kind through Record, about pib and every one of pibs.
func (s *Service) record(kind string, pib int64, pibs []int64, d map[string]any) {
	if s.deps.Record == nil {
		return
	}
	d["pibs"] = pibs
	s.deps.Record(kind, pib, d)
}

// party is pib's party now (Profile), or nil.
func (s *Service) party(pib int64) []gen3.Mon {
	if s.deps.Profile == nil {
		return nil
	}
	_, _, _, p := s.deps.Profile(pib)
	return p
}

// Trade is a Pokémon that changed hands in a session: in From's party when it started, in To's at its end.
type Trade struct {
	From    int64  `json:"from"`
	To      int64  `json:"to"`
	Dex     uint16 `json:"dex"`
	Level   uint8  `json:"level"`
	Nick    string `json:"nick,omitempty"`
	Pid     uint32 `json:"personality"`
	Trainer uint32 `json:"otid"`
}

// trades is what changed hands between before (each Pib's party at the start) and after.
// ponytail: from the parties the readers last saw (feed's progress): a trade the game had not
// reported yet when the session ended is missed.
func trades(before, after map[int64][]gen3.Mon) []Trade {
	out := []Trade{}
	for from, ms := range before {
		for _, m := range ms {
			for to, now := range after {
				if to == from {
					continue
				}
				if slices.ContainsFunc(now, func(x gen3.Mon) bool { return x.Key() == m.Key() }) {
					out = append(out, Trade{From: from, To: to, Dex: m.Dex, Level: m.Level, Nick: m.Nick, Pid: m.Personality, Trainer: m.OTID})
				}
			}
		}
	}
	slices.SortFunc(out, func(a, b Trade) int { return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.Pid, b.Pid)) })
	return out
}

func (s *Service) memberOf(pib int64, slot int) Member {
	h := ""
	if s.deps.Handle != nil {
		h = s.deps.Handle(pib)
	}
	side := ""
	if s.deps.Side != nil {
		side = s.deps.Side(pib)
	}
	return Member{Pib: pib, Handle: h, Side: side, Slot: slot}
}

func (s *Service) sweepLocked() {
	now := s.now()
	for id, inv := range s.invites {
		if !now.Before(inv.ExpiresAt) {
			delete(s.invites, id)
		}
	}
	for id, inv := range s.invasions {
		if inv.Status == "pending" && !now.Before(inv.ExpiresAt) {
			inv.Status = "expired"
			delete(s.invasions, id)
			if s.invasionByPib[inv.Invader] == inv {
				delete(s.invasionByPib, inv.Invader)
			}
			if s.invasionByPib[inv.Target] == inv {
				delete(s.invasionByPib, inv.Target)
			}
			s.notifyInvasion(*inv)
		}
	}
}

func (s *Service) notifyRooms() {
	if s.deps.Broadcast != nil {
		s.deps.Broadcast(map[string]any{"t": "link"})
	}
}

func (s *Service) notifyInvasion(inv Invasion) {
	if s.deps.Send != nil {
		msg := map[string]any{"t": "invasion", "invasion": inv}
		s.deps.Send(inv.Invader, msg)
		s.deps.Send(inv.Target, msg)
	}
}

// State returns the open Cable Club rooms and pib's own room, session, or pending invasion.
func (s *Service) State(pib int64) StateView {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sweepLocked()
	v := StateView{Rooms: make([]Room, 0, len(s.rooms))}
	for _, r := range s.rooms {
		cp := *r
		cp.Members = slices.Clone(r.Members)
		v.Rooms = append(v.Rooms, cp)
	}
	slices.SortFunc(v.Rooms, func(a, b Room) int {
		if a.CreatedAt.Before(b.CreatedAt) {
			return -1
		}
		if a.CreatedAt.After(b.CreatedAt) {
			return 1
		}
		return 0
	})
	if r := s.roomByPib[pib]; r != nil {
		cp := *r
		cp.Members = slices.Clone(r.Members)
		v.Room = &cp
		for p, rd := range s.ready {
			if nr, ok := rd.check("them", r.Kind).(notReady); ok {
				if v.Unready == nil {
					v.Unready = map[int64]string{}
				}
				v.Unready[p] = strings.TrimPrefix(nr.they, "%s ")
			}
		}
	}
	if sess := s.sessionByPib[pib]; sess != nil {
		cp := *sess
		cp.Members = slices.Clone(sess.Members)
		v.Session = &cp
	}
	if inv := s.invasionByPib[pib]; inv != nil {
		cp := *inv
		v.Invasion = &cp
	}
	for _, inv := range s.invites {
		if inv.To == pib {
			v.Invites = append(v.Invites, *inv)
		}
	}
	slices.SortFunc(v.Invites, func(a, b Invite) int { return a.ExpiresAt.Compare(b.ExpiresAt) })
	return v
}

// CreateRoom opens a new 2–4 player Cable Club room.
func (s *Service) CreateRoom(host int64, kind string, maxPlayers int) (Room, error) {
	switch kind {
	case "trade", "battle":
		maxPlayers = 2
	case "multi", "mix":
		if maxPlayers < 2 || maxPlayers > 4 {
			maxPlayers = 4
		}
	default:
		return Room{}, ErrBadKind
	}
	if err := s.canLink(host, "", kind, false); err != nil {
		return Room{}, err
	}

	s.mu.Lock()
	if s.roomByPib[host] != nil || s.sessionByPib[host] != nil {
		s.mu.Unlock()
		return Room{}, ErrAlreadyInRoom
	}
	s.nextRoom++
	id := "r" + strconv.FormatInt(s.nextRoom, 10)
	r := &Room{
		ID:         id,
		Kind:       kind,
		Host:       host,
		MaxPlayers: maxPlayers,
		Members:    []Member{s.memberOf(host, 0)},
		CreatedAt:  s.now(),
	}
	s.rooms[id] = r
	s.roomByPib[host] = r
	cp := *r
	cp.Members = slices.Clone(r.Members)
	s.mu.Unlock()

	s.notifyRooms()
	return cp, nil
}

// JoinRoom adds pib to an existing open room, once nothing holds them in their game.
func (s *Service) JoinRoom(pib int64, roomID string) (Room, error) {
	s.mu.Lock()
	var kind string
	if r := s.rooms[roomID]; r != nil {
		kind = r.Kind
	}
	s.mu.Unlock()
	if err := s.canLink(pib, "", kind, true); err != nil {
		return Room{}, err
	}
	s.mu.Lock()
	if s.roomByPib[pib] != nil || s.sessionByPib[pib] != nil || s.invasionByPib[pib] != nil {
		s.mu.Unlock()
		return Room{}, ErrAlreadyInRoom
	}
	r := s.rooms[roomID]
	if r == nil {
		s.mu.Unlock()
		return Room{}, ErrRoomNotFound
	}
	if len(r.Members) >= r.MaxPlayers {
		s.mu.Unlock()
		return Room{}, ErrRoomFull
	}
	r.Members = append(r.Members, s.memberOf(pib, len(r.Members)))
	s.roomByPib[pib] = r
	cp := *r
	cp.Members = slices.Clone(r.Members)
	s.mu.Unlock()

	s.notifyRooms()
	return cp, nil
}

// LeaveRoom removes pib from their waiting room (closing it if empty or transferring host).
func (s *Service) LeaveRoom(pib int64) error {
	s.mu.Lock()
	r := s.roomByPib[pib]
	if r == nil {
		s.mu.Unlock()
		return ErrNotInRoom
	}
	delete(s.roomByPib, pib)
	r.Members = slices.DeleteFunc(r.Members, func(m Member) bool { return m.Pib == pib })
	if len(r.Members) == 0 {
		delete(s.rooms, r.ID)
	} else {
		for i := range r.Members {
			r.Members[i].Slot = i
		}
		r.Host = r.Members[0].Pib
	}
	s.mu.Unlock()
	s.notifyRooms()
	return nil
}

// StartRoom plugs all 2–4 members of host's room into a cross-pod GBA SIO_MULTI link session.
func (s *Service) StartRoom(host int64) (Session, error) {
	s.mu.Lock()
	r := s.roomByPib[host]
	if r == nil {
		s.mu.Unlock()
		return Session{}, ErrNotInRoom
	}
	if r.Host != host {
		s.mu.Unlock()
		return Session{}, ErrNotHost
	}
	if len(r.Members) < 2 {
		s.mu.Unlock()
		return Session{}, ErrTooFewPlayers
	}
	pibs := make([]int64, len(r.Members))
	for i, m := range r.Members {
		pibs[i] = m.Pib
	}
	members := slices.Clone(r.Members)
	kind := r.Kind
	roomID := r.ID
	s.mu.Unlock()

	// Plugging the cable into a Game Boy mid-battle or mid-dialogue breaks the game, and the counter
	// turns away a game not ready for the room: everyone must pass canLink. The room stays, so the
	// host plugs again once they do.
	for _, m := range members {
		who := m.Handle
		if m.Pib == host {
			who = ""
		}
		if err := s.canLink(m.Pib, who, kind, true); err != nil {
			return Session{}, err
		}
	}

	if s.deps.LinkStart == nil {
		return Session{}, errors.New("link hub not wired")
	}
	sessID, err := s.deps.LinkStart(pibs)
	if err != nil {
		return Session{}, fmt.Errorf("start link: %w", err)
	}
	parties := map[int64][]gen3.Mon{}
	for _, p := range pibs {
		parties[p] = s.party(p)
	}

	s.mu.Lock()
	if cur := s.rooms[roomID]; cur != nil {
		delete(s.rooms, roomID)
		for _, m := range cur.Members {
			delete(s.roomByPib, m.Pib)
		}
	}
	sess := &Session{
		ID:        sessID,
		Kind:      kind,
		Members:   members,
		StartedAt: s.now(),
		parties:   parties,
		results:   map[int64]uint8{},
	}
	s.sessions[sessID] = sess
	for _, m := range members {
		s.sessionByPib[m.Pib] = sess
	}
	cp := *sess
	cp.Members = slices.Clone(sess.Members)
	s.mu.Unlock()

	s.record("link_started", host, pibs, map[string]any{"session": sessID, "kind": kind})
	s.notifyRooms()
	// Everyone spins over to the Cable Club counter. One who cannot go now (canLink passed a moment
	// ago, so rarely) walks there: the cable is plugged either way.
	if s.deps.Dig != nil {
		sprites := make([]string, len(pibs)) // in the cable's slot order: the link room draws each so
		if s.deps.Profile != nil {
			for i, p := range pibs {
				_, _, sprites[i], _ = s.deps.Profile(p)
			}
		}
		for _, p := range pibs {
			go func() {
				if err := s.deps.Dig(p, kind, sprites); err != nil {
					slog.Info("link: dig to the counter", "pib", p, "err", err)
				}
			}()
		}
	}
	return cp, nil
}

// Unplug ends pib's active link cable session for all 2–4 participants.
func (s *Service) Unplug(pib int64) {
	s.mu.Lock()
	sess := s.sessionByPib[pib]
	if sess == nil {
		s.mu.Unlock()
		return
	}
	delete(s.sessions, sess.ID)
	var pibs []int64
	for _, m := range sess.Members {
		if s.sessionByPib[m.Pib] == sess {
			delete(s.sessionByPib, m.Pib)
		}
		pibs = append(pibs, m.Pib)
	}
	sessID, kind, before, results := sess.ID, sess.Kind, sess.parties, maps.Clone(sess.results)
	s.mu.Unlock()

	if s.deps.LinkStop != nil {
		s.deps.LinkStop(sessID)
	}
	d := map[string]any{"session": sessID, "kind": kind, "by": pib}
	if before != nil {
		after := map[int64][]gen3.Mon{}
		for _, p := range pibs {
			after[p] = s.party(p)
		}
		d["trades"] = trades(before, after)
	}
	if len(results) > 0 {
		out := map[string]string{}
		for p, r := range results {
			out[strconv.FormatInt(p, 10)] = outcome(r)
		}
		d["results"] = out
	}
	s.record("link_ended", pib, pibs, d)
	s.notifyRooms()
}

// outcome is a battle outcome's word.
func outcome(o uint8) string {
	switch o {
	case gen3.BattleOutcomeWon:
		return "won"
	case gen3.BattleOutcomeLost:
		return "lost"
	case gen3.BattleOutcomeRan:
		return "ran"
	case gen3.BattleOutcomeForfeited:
		return "forfeited"
	}
	return strconv.Itoa(int(o))
}

func manhattan(x1, y1, x2, y2 int16) int {
	dx := int(x1) - int(x2)
	if dx < 0 {
		dx = -dx
	}
	dy := int(y1) - int(y2)
	if dy < 0 {
		dy = -dy
	}
	return dx + dy
}

// Invade immediately triggers a Dark Souls-style map battle when invader stands within Manhattan
// distance 1 of an opposing-team player on a non-safe map. Live PvP is launched on both consoles
// when target is connected and free (recording a 1-hour cooldown on target); otherwise it falls
// back to an AI ghost battle on invader's console without putting target on cooldown.
func (s *Service) Invade(invader, target int64, mode string) (Invasion, error) {
	if invader == target {
		return Invasion{}, ErrSelfTarget
	}
	if s.deps.Standing == nil {
		return Invasion{}, ErrNotStanding
	}
	spInv, okInv := s.deps.Standing(invader)
	if !okInv {
		return Invasion{}, ErrNotStanding
	}
	var spTgt Spot
	var okTgt bool
	if s.deps.Locate != nil {
		spTgt, _, okTgt = s.deps.Locate(target)
	} else {
		spTgt, okTgt = s.deps.Standing(target)
	}
	if !okTgt {
		return Invasion{}, ErrNotStanding
	}
	if spInv.Map != spTgt.Map {
		return Invasion{}, ErrDifferentMap
	}
	if spInv.Side != "" && spInv.Side == spTgt.Side {
		return Invasion{}, ErrSameSide
	}
	if manhattan(spInv.X, spInv.Y, spTgt.X, spTgt.Y) > 1 {
		return Invasion{}, ErrTooFar
	}
	if gen3.IsInvasionSafeMap(spTgt.Map) {
		return Invasion{}, ErrSafeZone
	}

	s.mu.Lock()
	s.sweepLocked()
	if s.sessionByPib[invader] != nil || s.sessionByPib[target] != nil ||
		s.invasionByPib[invader] != nil || s.invasionByPib[target] != nil {
		s.mu.Unlock()
		return Invasion{}, ErrAlreadyInRoom
	}
	if last, ok := s.invadedAt[target]; ok && s.now().Sub(last) < invasionCooldown {
		s.mu.Unlock()
		return Invasion{}, ErrCooldown
	}
	s.mu.Unlock()

	if s.deps.StartInvasion == nil {
		return Invasion{}, errors.New("invasion battle launcher not wired")
	}

	var invGame, tgtGame gen3.Game = spInv.Game, spTgt.Game
	var invGender, tgtGender string
	var invSprite, tgtSprite string
	var invParty, tgtParty []gen3.Mon
	if s.deps.Profile != nil {
		if g, gen, spr, p := s.deps.Profile(invader); g != "" || gen != "" || spr != "" || len(p) > 0 {
			if g != "" {
				invGame = g
			}
			invGender, invSprite, invParty = gen, spr, p
		}
		if g, gen, spr, p := s.deps.Profile(target); g != "" || gen != "" || spr != "" || len(p) > 0 {
			if g != "" {
				tgtGame = g
			}
			tgtGender, tgtSprite, tgtParty = gen, spr, p
		}
	}

	actualMode, err := s.deps.StartInvasion(invader, target, spInv.Handle, spTgt.Handle, invSprite, tgtSprite)
	if err != nil {
		return Invasion{}, fmt.Errorf("start invasion battle: %w", err)
	}
	if actualMode != "ai" {
		actualMode = "pvp"
	}

	s.mu.Lock()
	s.nextInvasion++
	id := "inv" + strconv.FormatInt(s.nextInvasion, 10)
	inv := Invasion{
		ID:            id,
		Invader:       invader,
		InvaderHandle: spInv.Handle,
		InvaderSide:   spInv.Side,
		InvaderGame:   invGame,
		InvaderGender: invGender,
		InvaderSprite: invSprite,
		InvaderParty:  invParty,
		Target:        target,
		TargetHandle:  spTgt.Handle,
		TargetSide:    spTgt.Side,
		TargetGame:    tgtGame,
		TargetGender:  tgtGender,
		TargetSprite:  tgtSprite,
		TargetParty:   tgtParty,
		Map:           spTgt.Map,
		Mode:          actualMode,
		Status:        "active",
		ExpiresAt:     s.now().Add(invasionTTL),
	}
	// Track active battle so ObserveWhere can award turf points to the winning team on completion.
	ab := &activeInvasion{
		inv:        inv,
		game:       spInv.Game,
		group:      spInv.Group,
		num:        spInv.Num,
		seenBattle: map[int64]bool{},
	}
	s.activeBattles[invader] = ab
	// Only record the 1-hour cooldown if the target actually participated in live PvP.
	if actualMode == "pvp" {
		s.activeBattles[target] = ab
		now := s.now()
		s.invadedAt[target] = now
		s.invadedAt[invader] = now
	}
	s.mu.Unlock()

	if actualMode == "pvp" && s.deps.OnCooldownChange != nil {
		s.deps.OnCooldownChange()
	}
	s.record("invasion", invader, []int64{invader, target}, map[string]any{"invasion": id, "mode": actualMode, "map": spTgt.Map})

	if s.deps.Send != nil {
		msg := map[string]any{"t": "invasion", "invasion": inv}
		s.deps.Send(inv.Invader, msg)
		if actualMode == "pvp" {
			s.deps.Send(inv.Target, msg)
		}
	}
	return inv, nil
}

// RespondInvasion lets target accept or decline a pending map invasion.
// Accepting verifies both players are still free in the overworld and plugs their consoles together.
func (s *Service) RespondInvasion(target int64, invasionID string, accept bool) (Invasion, error) {
	s.mu.Lock()
	s.sweepLocked()
	inv := s.invasions[invasionID]
	if inv == nil || inv.Target != target || inv.Status != "pending" {
		s.mu.Unlock()
		return Invasion{}, ErrInvasionGone
	}
	if !accept {
		inv.Status = "declined"
		delete(s.invasions, invasionID)
		delete(s.invasionByPib, inv.Invader)
		delete(s.invasionByPib, inv.Target)
		cp := *inv
		s.mu.Unlock()
		s.record("invasion_declined", target, []int64{cp.Invader, target}, map[string]any{"invasion": cp.ID})
		s.notifyInvasion(cp)
		return cp, nil
	}
	invader := inv.Invader
	s.mu.Unlock()

	// Re-check both are still free in the overworld before plugging the cable.
	if s.deps.Standing != nil {
		if _, ok := s.deps.Standing(invader); !ok {
			return Invasion{}, ErrNotStanding
		}
		if _, ok := s.deps.Standing(target); !ok {
			return Invasion{}, ErrNotStanding
		}
	}
	if s.deps.LinkStart == nil {
		return Invasion{}, errors.New("link hub not wired")
	}
	sessID, err := s.deps.LinkStart([]int64{invader, target})
	if err != nil {
		return Invasion{}, fmt.Errorf("start invasion link: %w", err)
	}

	s.mu.Lock()
	inv.Status = "active"
	inv.SessionID = sessID
	s.invadedAt[target] = s.now()
	delete(s.invasions, invasionID)
	delete(s.invasionByPib, inv.Invader)
	delete(s.invasionByPib, inv.Target)
	sess := &Session{
		ID:   sessID,
		Kind: "invasion",
		Members: []Member{
			s.memberOf(invader, 0),
			s.memberOf(target, 1),
		},
		StartedAt: s.now(),
	}
	s.sessions[sessID] = sess
	s.sessionByPib[invader] = sess
	s.sessionByPib[target] = sess
	cp := *inv
	s.mu.Unlock()

	s.notifyInvasion(cp)
	s.notifyRooms()
	return cp, nil
}

// Battling says whether pib is in an invasion or live PvP battle (from its start until it is back
// on the overworld): its faints are not real, the Nuzlocke rules spare them. ponytail: a battle
// whose end is never seen (nobody watched) counts for battleCap after it began, then no more.
func (s *Service) Battling(pib int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	ab := s.activeBattles[pib]
	return ab != nil && s.now().Before(ab.inv.ExpiresAt.Add(battleCap))
}

const battleCap = 30 * time.Minute
