package link

import (
	"errors"
	"strconv"
	"time"
)

const inviteTTL = 60 * time.Second

var (
	ErrOffline    = errors.New("that Pib is not online")
	ErrBusy       = errors.New("that Pib is already in a room or link")
	ErrInviteGone = errors.New("invite expired or not found")
)

// Invite asks one Pib into another's waiting Cable Club room. It lives a minute; joining
// goes through JoinRoom, so a room that filled or closed meanwhile refuses as usual.
type Invite struct {
	ID         string    `json:"id"`
	Room       string    `json:"room"`
	Kind       string    `json:"kind"`
	Seats      int       `json:"seats"` // members when sent
	MaxPlayers int       `json:"maxPlayers"`
	From       int64     `json:"from"`
	FromHandle string    `json:"fromHandle"`
	FromSide   string    `json:"fromSide"`
	To         int64     `json:"to"`
	ToHandle   string    `json:"toHandle"`
	ExpiresAt  time.Time `json:"expiresAt"`
}

// Invite asks Pib to into from's room. A second invite from the same room replaces the first.
func (s *Service) Invite(from, to int64) (Invite, error) {
	if from == to {
		return Invite{}, ErrSelfTarget
	}
	if s.deps.Online != nil && !s.deps.Online(to) {
		return Invite{}, ErrOffline
	}
	me, them := s.memberOf(from, 0), s.memberOf(to, 0) // names first: they read the database
	s.mu.Lock()
	s.sweepLocked()
	r := s.roomByPib[from]
	if r == nil {
		s.mu.Unlock()
		return Invite{}, ErrNotInRoom
	}
	if len(r.Members) >= r.MaxPlayers {
		s.mu.Unlock()
		return Invite{}, ErrRoomFull
	}
	if s.roomByPib[to] != nil || s.sessionByPib[to] != nil {
		s.mu.Unlock()
		return Invite{}, ErrBusy
	}
	for id, old := range s.invites {
		if old.Room == r.ID && old.To == to {
			delete(s.invites, id)
		}
	}
	s.nextInvite++
	inv := &Invite{
		ID:         "i" + strconv.FormatInt(s.nextInvite, 10),
		Room:       r.ID,
		Kind:       r.Kind,
		Seats:      len(r.Members),
		MaxPlayers: r.MaxPlayers,
		From:       from,
		FromHandle: me.Handle,
		FromSide:   me.Side,
		To:         to,
		ToHandle:   them.Handle,
		ExpiresAt:  s.now().Add(inviteTTL),
	}
	s.invites[inv.ID] = inv
	cp := *inv
	s.mu.Unlock()

	if s.deps.Send != nil {
		s.deps.Send(to, map[string]any{"t": "link_invite", "invite": cp})
	}
	return cp, nil
}

// RespondInvite answers an invite sent to pib: accept joins the room. Either way the sender hears it.
func (s *Service) RespondInvite(pib int64, id string, accept bool) (*Room, error) {
	s.mu.Lock()
	s.sweepLocked()
	inv := s.invites[id]
	if inv == nil || inv.To != pib {
		s.mu.Unlock()
		return nil, ErrInviteGone
	}
	delete(s.invites, id)
	cp := *inv
	s.mu.Unlock()

	var room *Room
	if accept {
		r, err := s.JoinRoom(pib, cp.Room)
		if err != nil {
			return nil, err
		}
		room = &r
	}
	if s.deps.Send != nil {
		s.deps.Send(cp.From, map[string]any{"t": "link_invite_reply", "invite": cp, "accepted": accept})
	}
	return room, nil
}

// busyErr: a Pib not free in the overworld (a battle, a menu, a text box or a script holds them,
// or their Game Boy is not running), so the cable must wait. Is ErrNotStanding (409).
type busyErr struct{ who string }

func (e busyErr) Error() string {
	if e.who == "" {
		return "finish your battle, menu or dialogue first"
	}
	return e.who + " is in a battle, a menu or a dialogue"
}

func (e busyErr) Is(target error) bool { return target == ErrNotStanding }

// free says whether pib can link right now: their game runs and nothing holds them. Without a
// Locate (tests) everyone is. Reads the ground service: call it without s.mu.
func (s *Service) free(pib int64) bool {
	if s.deps.Locate == nil {
		return true
	}
	_, free, ok := s.deps.Locate(pib)
	return ok && free
}
