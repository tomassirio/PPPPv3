package ground

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"sync"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Borders outlines the trees and closed edges of a held zone's towns and routes in the holder's
// colour (docs/superpowers/specs/2026-12-15-turf-borders-design.md): the live socket's "ground"
// part borders, sent as a Pib is shown a map (OnEnter) and again when the looks change. The maps
// connected to theirs come along, each in its own zone's colour, so a line carries on across the
// seam. /play and the watch screens draw it on the frame's camera.
type Borders struct {
	g *Service
	// Cut draws a map's outline; New makes it read the game's newest cartridge (tests set a fake).
	Cut func(ctx context.Context, g gen3.Game, group, num int) (Cut, error)

	mu    sync.Mutex
	looks map[string]string // zone → "magma"/"aqua" (SetLooks)
	cut   map[string]Cut    // by cartridge sha1, group and num: a layout never changes
}

// Cut is a map's outline as the browser takes it, and the maps it links to.
type Cut struct {
	PNG   []byte
	W, H  int // tiles
	Links []gen3.Link
	band  map[int][]byte // the linked-from side's band of this map, by the link's side (cut on demand)
	o     gen3.Outline
}

// BordersHere is the "ground" part: Borders is null when no map in view has a look.
type BordersHere struct {
	T       string `json:"t"`
	Map     string `json:"map"`
	Borders []Part `json:"borders"`
}

// Part is one map's outline: whose colour, where its top left tile falls in the map the Pib stands
// on, its size in tiles, and the picture (a 1-bit PNG, base64 in JSON: white where the line is).
type Part struct {
	Look string `json:"look"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	W    int    `json:"w"`
	H    int    `json:"h"`
	PNG  []byte `json:"png"`
}

// NewBorders sends through g (to the Pib's tabs and spectators) and cuts outlines from c's cartridges.
func NewBorders(g *Service, c *carts.Service) *Borders {
	b := &Borders{g: g, cut: map[string]Cut{}}
	b.Cut = func(ctx context.Context, game gen3.Game, group, num int) (Cut, error) {
		cart, err := c.ForGame(ctx, carts.Game(game))
		if err != nil {
			return Cut{}, err
		}
		key := fmt.Sprintf("%s/%d/%d", cart.SHA1, group, num)
		b.mu.Lock()
		k, ok := b.cut[key]
		b.mu.Unlock()
		if ok {
			return k, nil
		}
		rom, err := c.Load(ctx, cart.ID)
		if err != nil {
			return Cut{}, err
		}
		o, ok := gen3.ReadOutline(rom, group, num)
		if !ok {
			return Cut{}, fmt.Errorf("cartridge %d: no layout for map %d.%d", cart.ID, group, num)
		}
		k = Cut{PNG: o.PNG(0, 0, o.W/16, o.H/16), W: o.W / 16, H: o.H / 16, Links: o.Links, band: map[int][]byte{}, o: o}
		b.mu.Lock()
		b.cut[key] = k
		b.mu.Unlock()
		return k, nil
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

// Enter sends pib the borders around map key, where they stand (ground's OnEnter): the map's own
// outline when its zone has a look, and the near band of each connected map whose zone has one; null
// when none has.
func (b *Borders) Enter(pib int64, key string) {
	game, group, num, ok := b.g.mapOf(pib, key)
	if !ok {
		return
	}
	look := func(group, num int) string {
		b.mu.Lock()
		defer b.mu.Unlock()
		return gen3.LookAt(game, int8(group), int8(num), b.looks)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	here, err := b.Cut(ctx, game, int(group), int(num))
	if err != nil {
		slog.Warn("borders not cut", "map", key, "err", err) // the next map entry tries again
		return
	}
	var parts []Part
	if l := look(int(group), int(num)); l != "" {
		parts = append(parts, Part{Look: l, W: here.W, H: here.H, PNG: here.PNG})
	}
	for _, k := range here.Links {
		l := look(k.Group, k.Num)
		if l == "" {
			continue
		}
		next, err := b.Cut(ctx, game, k.Group, k.Num)
		if err != nil {
			slog.Warn("borders not cut", "map", key, "link", k, "err", err)
			continue
		}
		x, y := k.At(here.W, here.H)
		bx, by, bw, bh := k.Band()
		parts = append(parts, Part{Look: l, X: x + bx, Y: y + by, W: bw, H: bh, PNG: b.band(next, k.Side, bx, by, bw, bh)})
	}
	b.g.send(pib, BordersHere{T: "ground", Map: key, Borders: parts})
}

// band is the part of c a link from side shows, cut once.
func (b *Borders) band(c Cut, side, x, y, w, h int) []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	if p, ok := c.band[side]; ok {
		return p
	}
	if c.band == nil { // a test's fake
		return c.o.PNG(x, y, w, h)
	}
	c.band[side] = c.o.PNG(x, y, w, h)
	return c.band[side]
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
