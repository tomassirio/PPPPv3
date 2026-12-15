package ground

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"sync"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Borders outlines the walkable ground of a held zone's towns and routes in the holder's colour
// (docs/superpowers/specs/2026-12-15-turf-borders-design.md): the live socket's "ground" part
// borders, sent as a Pib is shown a map (OnEnter) and again when the looks change. /play draws it on
// the frame's camera.
type Borders struct {
	g    *Service
	send func(pib int64, v any)
	// Edges cuts a map's outline; New makes it read the game's newest cartridge (tests set a fake).
	Edges func(ctx context.Context, g gen3.Game, group, num int8) ([]gen3.Edge, error)

	mu    sync.Mutex
	looks map[string]string      // zone → "magma"/"aqua" (SetLooks)
	cut   map[string][]gen3.Edge // by cartridge sha1, group and num: a layout never changes
}

// BordersHere is the "ground" part: Borders is null on a map with no look.
type BordersHere struct {
	T       string   `json:"t"`
	Map     string   `json:"map"`
	Borders *Outline `json:"borders"`
}

// Outline is a map's border runs and whose colour they take.
type Outline struct {
	Look  string      `json:"look"`
	Edges []gen3.Edge `json:"edges"`
}

// NewBorders sends through send (live.Hub.Send) and cuts outlines from c's cartridges.
func NewBorders(g *Service, send func(pib int64, v any), c *carts.Service) *Borders {
	b := &Borders{g: g, send: send, cut: map[string][]gen3.Edge{}}
	b.Edges = func(ctx context.Context, game gen3.Game, group, num int8) ([]gen3.Edge, error) {
		cart, err := c.ForGame(ctx, carts.Game(game))
		if err != nil {
			return nil, err
		}
		key := fmt.Sprintf("%s/%d/%d", cart.SHA1, group, num)
		b.mu.Lock()
		e, ok := b.cut[key]
		b.mu.Unlock()
		if ok {
			return e, nil
		}
		rom, err := c.Load(ctx, cart.ID)
		if err != nil {
			return nil, err
		}
		m, ok := gen3.ReadWalkable(rom, int(group), int(num))
		if !ok {
			return nil, fmt.Errorf("cartridge %d: no layout for map %d.%d", cart.ID, group, num)
		}
		e = gen3.Edges(m)
		b.mu.Lock()
		b.cut[key] = e
		b.mu.Unlock()
		return e, nil
	}
	return b
}

// SetLooks takes every zone's look (turf.Service.OnLooks) and sends each Pib on a map its borders again.
func (b *Borders) SetLooks(looks map[string]string) {
	b.mu.Lock()
	b.looks = maps.Clone(looks)
	b.mu.Unlock()
	for pib, key := range b.g.keys() {
		go b.Enter(pib, key)
	}
}

// Enter sends pib the borders of map key, where they stand (ground's OnEnter): the outline on a
// held zone's town or route, null anywhere else. A map with no look reads no cartridge.
func (b *Borders) Enter(pib int64, key string) {
	game, group, num, ok := b.g.mapOf(pib, key)
	if !ok {
		return
	}
	b.mu.Lock()
	look := gen3.LookAt(game, group, num, b.looks)
	b.mu.Unlock()
	msg := BordersHere{T: "ground", Map: key}
	if look != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		e, err := b.Edges(ctx, game, group, num)
		if err != nil {
			slog.Warn("borders not cut", "map", key, "err", err) // the next map entry tries again
			return
		}
		msg.Borders = &Outline{Look: look, Edges: e}
	}
	b.send(pib, msg)
}

// MarshalJSON writes each run as [x, y, n, "side"]: a long route has hundreds.
func (o Outline) MarshalJSON() ([]byte, error) {
	es := make([][]any, len(o.Edges))
	for i, e := range o.Edges {
		es[i] = []any{e.X, e.Y, e.N, string(e.Side)}
	}
	return json.Marshal(struct {
		Look  string  `json:"look"`
		Edges [][]any `json:"edges"`
	}{o.Look, es})
}

// keys is the map key each Pib with a position stands on.
func (s *Service) keys() map[int64]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[int64]string{}
	for pib, sp := range s.at {
		if sp.key != "" {
			out[pib] = sp.key
		}
	}
	return out
}

// mapOf is pib's game and map, while they still stand on key.
func (s *Service) mapOf(pib int64, key string) (gen3.Game, int8, int8, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sp, who := s.at[pib], s.who[pib]
	if sp == nil || sp.key != key || key == "" {
		return "", 0, 0, false
	}
	return who.Game, sp.w.Group, sp.w.Num, true
}
