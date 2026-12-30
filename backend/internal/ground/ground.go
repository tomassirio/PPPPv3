// Package ground is what Pibs share on the map: where each one stands (their console's Where
// stream), their ghosts on other Pibs' screens, the sprite sheets ghosts are drawn with, cut from
// the cartridges, the notes left on tiles (notes.go), and the marks Pibs leave behind: bloodstains,
// prints and footprints (marks.go).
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
	Sprite string // custom sprite id, "" for default brendan/may
}

// Ghost is another Pib on your map.
type Ghost struct {
	Pib           int64     `json:"pib"`
	Handle        string    `json:"handle"`
	Side          string    `json:"side"`
	Game          gen3.Game `json:"game"`
	Gender        string    `json:"gender"`           // "brendan" or "may": the fallback sprite sheet
	Sprite        string    `json:"sprite,omitempty"` // custom sprite sheet id, when chosen
	X             int16     `json:"x"`
	Y             int16     `json:"y"`
	Free          bool      `json:"free"`
	CooldownUntil string    `json:"cooldownUntil,omitempty"`
	Buddy         *Buddy    `json:"buddy,omitempty"`
}

// Buddy is the Pokémon walking behind a ghost, and the tile it is on.
type Buddy struct {
	Dex   uint16 `json:"dex"`
	Shiny bool   `json:"shiny,omitempty"`
	X     int16  `json:"x"`
	Y     int16  `json:"y"`
}

// You is where you stand, for your own overlay. Group and Num are the map's, to match the camera
// each video frame carries (emu.CamLen) against this map's ground.
type You struct {
	X     int16 `json:"x"`
	Y     int16 `json:"y"`
	OW    bool  `json:"ow"`
	Free  bool  `json:"free"`
	Group int8  `json:"group"`
	Num   int8  `json:"num"`
	// Which way you face (gen3.Where.Facing), the Pokémon walking behind you (0: none) and its friendship:
	// the browser puts it on its tile, in step with the picture.
	Facing     uint8  `json:"facing"`
	Buddy      uint16 `json:"buddy"`
	Friendship uint8  `json:"friendship"`
	Shiny      bool   `json:"shiny"` // it is
	// Your own sprite sheet, as a Ghost's: it walks behind your outline.
	Game   gen3.Game `json:"game"`
	Sprite string    `json:"sprite"`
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

// buddy is the Pokémon behind sp's Pib: on the tile they stepped off, or right behind them when a read
// saw several tiles go by. Nil until they take a step on this map: it comes out from under them.
func (sp *spot) buddy() *Buddy {
	if sp.w.Buddy == 0 || sp.prevKey != sp.key {
		return nil
	}
	dx, dy := sp.w.X-sp.prev.X, sp.w.Y-sp.prev.Y
	ax, ay := max(dx, -dx), max(dy, -dy)
	switch {
	case ax+ay == 0 || ax+ay > 4: // a warp on the same map
		return nil
	case ax+ay == 1:
		return &Buddy{sp.w.Buddy, sp.w.BuddyShiny, sp.prev.X, sp.prev.Y}
	case ax >= ay:
		return &Buddy{sp.w.Buddy, sp.w.BuddyShiny, sp.w.X - dx/ax, sp.w.Y}
	}
	return &Buddy{sp.w.Buddy, sp.w.BuddyShiny, sp.w.X, sp.w.Y - dy/ay}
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

	enter         []func(pib int64, key string) // OnEnter: set while wiring, read only after
	marks         *Marks                        // NewMarks: set while wiring; nil, Move leaves no prints
	CooldownUntil func(pib int64) time.Time     // optional: returns invasion cooldown expiry for pib

	wmu      sync.Mutex
	watchers map[int64]map[*watcher]bool // Watch: spectators by the Pib they watch
}

// New sends live messages through send (live.Hub.Send) and cuts sprite sheets from c's cartridges.
func New(send func(pib int64, v any), c *carts.Service) *Service {
	s := &Service{carts: c, who: map[int64]Who{}, at: map[int64]*spot{}, sheets: map[string][]byte{}, watchers: map[int64]map[*watcher]bool{}}
	s.send = func(pib int64, v any) { // every ground message goes to the Pib's tabs and their spectators (spectate.go)
		send(pib, v)
		s.spectate(pib, v)
	}
	return s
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
		s.Entered(pib, sp.key) // a new side reads other team notes
	}
}

// SetSprite updates a playing Pib's ghost sprite and pushes their current map if they are on one.
func (s *Service) SetSprite(pib int64, sprite string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w, ok := s.who[pib]
	if !ok || w.Sprite == sprite {
		return
	}
	w.Sprite = sprite
	s.who[pib] = w
	if sp, on := s.at[pib]; on && sp.key != "" {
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
		if old == key && s.marks != nil {
			s.marks.stepped(pib, who.Side, key, sp.prev, w)
		}
	}
	sp.key, sp.w, sp.seen = key, w, now
	if had && old != key {
		s.push(old)
	}
	s.push(key)
	if !had || old != key {
		s.Entered(pib, key)
	}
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

// RefreshAll re-pushes "here" to every active map (used when invasion cooldowns change).
func (s *Service) RefreshAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	keys := map[string]bool{}
	for _, sp := range s.at {
		if sp.key != "" {
			keys[sp.key] = true
		}
	}
	for key := range keys {
		s.push(key)
	}
}

// here builds pib's "here"; s.mu held, pib has a spot.
func (s *Service) here(pib int64) Here {
	me := s.at[pib]
	sheet := s.who[pib].Sprite
	if sheet == "" {
		sheet = "brendan"
		if me.w.Gender == 1 {
			sheet = "may"
		}
	}
	h := Here{T: "here", Map: me.key, You: You{me.w.X, me.w.Y, me.w.OW, me.w.Free, me.w.Group, me.w.Num, me.w.Facing, me.w.Buddy, me.w.Friendship, me.w.BuddyShiny, s.who[pib].Game, sheet}, Pibs: []Ghost{}}
	if me.key == "" {
		return h
	}
	now := time.Now()
	for p, sp := range s.at {
		if p == pib || sp.key != me.key {
			continue
		}
		who := s.who[p]
		gender := "brendan"
		if sp.w.Gender == 1 {
			gender = "may"
		}
		var cd string
		if s.CooldownUntil != nil {
			if until := s.CooldownUntil(p); until.After(now) {
				cd = until.UTC().Format(time.RFC3339)
			}
		}
		h.Pibs = append(h.Pibs, Ghost{p, who.Handle, who.Side, who.Game, gender, who.Sprite, sp.w.X, sp.w.Y, sp.w.Free, cd, sp.buddy()})
	}
	slices.SortFunc(h.Pibs, func(a, b Ghost) int { return cmp.Compare(a.Pib, b.Pib) })
	return h
}

// OnEnter adds f to what runs, each call in its own goroutine, when pib is shown map key: their
// first position, a new map, a new side, or a new live socket (Entered). Things on the ground (notes;
// stains in social plan 5) send their part of the live "ground" message from it. Call it while
// wiring, before the brain serves.
func (s *Service) OnEnter(f func(pib int64, key string)) { s.enter = append(s.enter, f) }

// Entered runs the OnEnter hooks for pib on key; nothing on a map with no key. It never blocks.
func (s *Service) Entered(pib int64, key string) {
	if key == "" {
		return
	}
	for _, f := range s.enter {
		go f(pib, key)
	}
}

// On is who stands on map key now, for pushing what changed there.
func (s *Service) On(key string) map[int64]Who {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[int64]Who{}
	for pib, sp := range s.at {
		if key != "" && sp.key == key {
			out[pib] = s.who[pib]
		}
	}
	return out
}

// WhoIs is who pib's ghost is, once their play socket opened.
func (s *Service) WhoIs(pib int64) (Who, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w, ok := s.who[pib]
	return w, ok
}

// GenderOf returns pib's sprite gender ("brendan" or "may") from their latest position report.
func (s *Service) GenderOf(pib int64) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sp, ok := s.at[pib]; ok && sp.w.Gender == 1 {
		return "may"
	}
	return "brendan"
}

// Spot is a tile a Pib stands on, free in the overworld, on a map with a key.
type Spot struct {
	Map        string
	Group, Num int8
	X, Y       int16
	Who        Who
}

// Standing is where pib stands free right now: their latest Where (the worker sends each change
// within 250 ms; the sweep drops a Pib silent for 30 s) is in the overworld, free, on a keyed map.
// The brain's own record, never the client's: nothing is left from afar.
func (s *Service) Standing(pib int64) (Spot, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sp := s.at[pib]
	if sp == nil || sp.key == "" || !sp.w.OW || !sp.w.Free {
		return Spot{}, false
	}
	return Spot{sp.key, sp.w.Group, sp.w.Num, sp.w.X, sp.w.Y, s.who[pib]}, true
}

// Locate returns pib's latest keyed map tile and whether they are currently free in the overworld
// (used by map invasions to decide between live PvP and AI ghost fallback).
func (s *Service) Locate(pib int64) (Spot, bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sp := s.at[pib]
	if sp == nil || sp.key == "" {
		return Spot{}, false, false
	}
	return Spot{sp.key, sp.w.Group, sp.w.Num, sp.w.X, sp.w.Y, s.who[pib]}, sp.w.OW && sp.w.Free, true
}
