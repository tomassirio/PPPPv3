// Package ground is what Pibs share on the map: where each one stands (their console's Where
// stream), their ghosts on other Pibs' screens, and the sprite sheets ghosts are drawn with, cut
// from the cartridges. Notes, stains and footprints come with later plans.
package ground

import (
	"cmp"
	"context"
	"slices"
	"sync"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

const (
	stale      = 30 * time.Second // a Pib with no Where this long is off the map: the worker sends one every 10 s while watched
	sweepEvery = 5 * time.Second
)

// Who a Pib's ghost is: app tells ground when their play socket opens.
type Who struct {
	Handle string
	Side   string // "magma" or "aqua"
	Game   gen3.Game
}

// Ghost is another Pib on your map.
type Ghost struct {
	Pib    int64     `json:"pib"`
	Handle string    `json:"handle"`
	Side   string    `json:"side"`
	Game   gen3.Game `json:"game"`
	Gender string    `json:"gender"` // "brendan" or "may": the sprite sheet
	X      int16     `json:"x"`
	Y      int16     `json:"y"`
}

// You is where you stand, for your own overlay.
type You struct {
	X    int16 `json:"x"`
	Y    int16 `json:"y"`
	OW   bool  `json:"ow"`
	Free bool  `json:"free"`
}

// Here is the live socket's "here": who is on your map. Map is "" on a map with no key.
type Here struct {
	T    string  `json:"t"`
	Map  string  `json:"map"`
	You  You     `json:"you"`
	Pibs []Ghost `json:"pibs"`
}

// spot is a Pib's latest Where.
type spot struct {
	key  string // gen3.MapKey: "" on a map with no key (a link room)
	w    gen3.Where
	seen time.Time
	// The map, tile and gait before the last change of tile or map ("" and zero before the first):
	// footprints (social plan 5) take a step's direction and its new tile from them.
	prevKey string
	prev    gen3.Where
}

type Service struct {
	send  func(pib int64, v any)
	carts *carts.Service

	mu  sync.Mutex
	who map[int64]Who
	at  map[int64]*spot

	bots     int64         // dev ghosts made (dev.go)
	stopBots chan struct{} // closed by ClearBots

	smu    sync.Mutex
	sheets map[string][]byte // PNG by cartridge sha1 and gender (sprites.go)
}

// New sends live messages through send (live.Hub.Send) and cuts sprite sheets from c's cartridges.
func New(send func(pib int64, v any), c *carts.Service) *Service {
	return &Service{send: send, carts: c, who: map[int64]Who{}, at: map[int64]*spot{}, sheets: map[string][]byte{}}
}

// Playing records who pib's ghost is, as their play socket opens (a switch may have changed it).
// A Where from a Pib ground has not seen is ignored: every watched console was opened from /play.
func (s *Service) Playing(pib int64, w Who) {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, had := s.who[pib]
	s.who[pib] = w
	if sp, on := s.at[pib]; had && on && old != w { // a new side or handle shows without waiting for a step
		s.push(sp.key)
	}
}

// Move takes a Pib's Where (fleet.OnWhere) and shows it to every Pib on the maps involved. It never
// blocks: live sends are queued.
//
// ponytail: the full list to everyone on the map on every move (a map holds a handful of Pibs);
// diff when crowds gather.
func (s *Service) Move(pib int64, w gen3.Where) { s.move(pib, w, time.Now()) }

func (s *Service) move(pib int64, w gen3.Where, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	who, ok := s.who[pib]
	if !ok {
		return
	}
	key := gen3.MapKey(who.Game, w.Group, w.Num)
	sp, had := s.at[pib]
	if had && sp.key == key && sp.w == w { // the worker's heartbeat: nothing to show
		sp.seen = now
		return
	}
	if !had {
		sp = &spot{}
		s.at[pib] = sp
	}
	old := sp.key
	if had && (old != key || sp.w.X != w.X || sp.w.Y != w.Y) {
		sp.prevKey, sp.prev = old, sp.w
	}
	sp.key, sp.w, sp.seen = key, w, now
	if had && old != key {
		s.push(old)
	}
	s.push(key)
	if key == "" {
		s.send(pib, s.here(pib)) // on no map: their own overlay empties
	}
}

// Here is pib's "here", for a new live socket; ok is false without a position.
func (s *Service) Here(pib int64) (Here, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.at[pib] == nil {
		return Here{}, false
	}
	return s.here(pib), true
}

// Loop drops Pibs whose console stopped reporting, until ctx ends.
func (s *Service) Loop(ctx context.Context) {
	t := time.NewTicker(sweepEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			s.sweep(now)
		}
	}
}

func (s *Service) sweep(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	left := map[string]bool{}
	for pib, sp := range s.at {
		if now.Sub(sp.seen) > stale {
			delete(s.at, pib)
			left[sp.key] = true
			s.send(pib, Here{T: "here", Pibs: []Ghost{}}) // off the map: their own overlay empties
		}
	}
	for key := range left {
		s.push(key)
	}
}

// push sends every Pib on key their "here"; s.mu held.
func (s *Service) push(key string) {
	if key == "" {
		return
	}
	for pib, sp := range s.at {
		if sp.key == key {
			s.send(pib, s.here(pib))
		}
	}
}

// here builds pib's "here"; s.mu held, pib has a spot.
func (s *Service) here(pib int64) Here {
	me := s.at[pib]
	h := Here{T: "here", Map: me.key, You: You{me.w.X, me.w.Y, me.w.OW, me.w.Free}, Pibs: []Ghost{}}
	if me.key == "" {
		return h
	}
	for p, sp := range s.at {
		if p == pib || sp.key != me.key {
			continue
		}
		who := s.who[p]
		gender := "brendan"
		if sp.w.Gender == 1 {
			gender = "may"
		}
		h.Pibs = append(h.Pibs, Ghost{p, who.Handle, who.Side, who.Game, gender, sp.w.X, sp.w.Y})
	}
	slices.SortFunc(h.Pibs, func(a, b Ghost) int { return cmp.Compare(a.Pib, b.Pib) })
	return h
}
