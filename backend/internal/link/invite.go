package link

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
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
	if rd, seen := s.ready[to]; seen {
		if err := rd.check(them.Handle, r.Kind); err != nil {
			s.mu.Unlock()
			return Invite{}, err
		}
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

// notReady: why a Pib cannot link yet, worded for themselves (you) and for the others (they, with
// %s for their name). Is ErrNotStanding (409); the room keeps waiting.
type notReady struct{ who, you, they string }

func (e notReady) Error() string {
	if e.who == "" {
		return e.you
	}
	return fmt.Sprintf(e.they, e.who)
}

func (e notReady) Is(target error) bool { return target == ErrNotStanding }

func busyErr(who string) notReady {
	return notReady{who, "finish your battle, menu or dialogue first", "%s is in a battle, a menu or a dialogue"}
}

// Ready is what the Cable Club asks of a Pib's game, from its latest reading (ReadyOf).
type Ready struct {
	Game     gen3.Game
	Pokedex  bool // FLAG_SYS_POKEDEX_GET: every receptionist turns you away before it
	Mauville bool // FLAG_VISITED_MAUVILLE_CITY: the Record Corner opens after it
	Party    int  // party slots, eggs included (CalculatePlayerPartyCount)
	Enigma   bool // a party Pokémon holds an Enigma Berry: the Trade Center refuses
}

const itemEnigmaBerry = 175 // ITEM_ENIGMA_BERRY, the same in Ruby, Sapphire and Emerald

// ReadyOf reads Ready from a snapshot. Flags from pret's include/constants/flags.h: SYSTEM_FLAGS is
// 0x800 in Ruby/Sapphire and 0x860 in Emerald (FLAG_SYS_GAME_CLEAR, +4, is 0x804 / 0x864 in gen3);
// FLAG_SYS_POKEDEX_GET is +0x01, FLAG_VISITED_MAUVILLE_CITY +0x18.
func ReadyOf(g gen3.Game, snap gen3.Snapshot) Ready {
	base := 0x800
	if g == gen3.Emerald {
		base = 0x860
	}
	flag := func(n int) bool { return n/8 < len(snap.Flags) && snap.Flags[n/8]>>(n%8)&1 == 1 }
	r := Ready{Game: g, Pokedex: flag(base + 0x01), Mauville: flag(base + 0x18), Party: len(snap.Party)}
	for _, m := range snap.Party {
		r.Enigma = r.Enigma || !m.Egg && m.HeldItem == itemEnigmaBerry
	}
	return r
}

// Observe keeps pib's latest Ready (the brain calls it with every game reading).
func (s *Service) Observe(pib int64, r Ready) {
	s.mu.Lock()
	s.ready[pib] = r
	s.mu.Unlock()
}

// canLink says why pib (named who for the others, "" when it is the caller) cannot be in a kind of
// room: the game's own refusals at the counter (pret's cable_club.inc), a place they cannot walk
// out of, and, with now, anything holding them in the game right now. Nil when they can. Call it
// without s.mu: it reads the ground service.
func (s *Service) canLink(pib int64, who, kind string, now bool) error {
	if s.deps.Locate != nil {
		sp, free, ok := s.deps.Locate(pib)
		switch {
		case now && (!ok || !free):
			return busyErr(who)
		case ok:
			if place := gen3.NoLinkHere(sp.Game, sp.Group, sp.Num); place != "" {
				return notReady{who, "you can't link from " + place, "%s is in " + place}
			}
		}
	}
	s.mu.Lock()
	r, seen := s.ready[pib]
	s.mu.Unlock()
	if !seen { // no reading yet: the game decides at the counter
		return nil
	}
	return r.check(who, kind)
}

// check is what kind's counter asks of this game; a notReady naming who (or you, when who is "")
// when the attendant would turn them away.
func (r Ready) check(who, kind string) error {
	switch {
	case kind == "mix" && !r.Mauville:
		return notReady{who, "the Record Corner opens once you have been to Mauville City", "%s hasn't been to Mauville City yet"}
	case (kind != "mix" || r.Game == gen3.Emerald) && !r.Pokedex:
		return notReady{who, "the Cable Club opens once you have the Pokédex", "%s doesn't have the Pokédex yet"}
	case kind == "trade" && r.Party < 2:
		return notReady{who, "you need two Pokémon to trade", "%s needs two Pokémon to trade"}
	case kind == "trade" && r.Enigma:
		return notReady{who, "an Enigma Berry can't go through the Trade Center: take it off first", "%s holds an Enigma Berry, which can't be traded"}
	case kind == "multi" && r.Game != gen3.Emerald:
		return notReady{who, "Multi Battles need Pokémon Emerald", "%s plays Ruby or Sapphire: Multi Battles need Emerald"}
	}
	return nil
}
