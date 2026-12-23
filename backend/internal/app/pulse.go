package app

import (
	"context"
	"image"
	"log/slog"
	"math/rand/v2"
	"net/http"

	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
)

// pulse is the war in brief for the signed-out stage: the live map share, who holds which zone, and
// where the Pibs of each side are. Open to all: of a Pib only the handle, the character, the party
// and the spot, never the name, email or photo, and nothing at all while the launch gate is closed.
type pulse struct {
	turf   *turf.Service
	runs   *runs.Service
	pibs   *pibs.Service
	feed   *feed.Service
	gender func(pib int64) string // "brendan" or "may", for a Pib who picked no character
	// ground is a tile to stand on in a zone, for a Pib whose own is not known.
	ground func(ctx context.Context, zone string) (image.Point, bool)
	gate   gate
}

type pulseView struct {
	Magma float64     `json:"magma"`
	Aqua  float64     `json:"aqua"`
	Zones []pulseZone `json:"zones,omitempty"`
	// Players are the Pibs with a game under way (no dev-seed bots), in no order.
	Players map[runs.Side][]pulsePlayer `json:"players,omitempty"`
}

// pulsePlayer is a Pib as strangers see them. The character's sheet: GET /api/v1/public/sprites/{game}/{sprite}.png.
type pulsePlayer struct {
	Handle string `json:"handle"`
	Game   string `json:"game"`
	Sprite string `json:"sprite"`
	// Where they are, or last were: a zone and a tile of its map (indoors, the door they went in by).
	Zone string `json:"zone"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	// Party is their Pokémon by National Dex number, the lead first; eggs keep their secret.
	// Pictures: GET /api/v1/public/mons/{dex}.png.
	Party []uint16 `json:"party,omitempty"`
}

type pulseZone struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Holder    string `json:"holder,omitempty"`
	Contested bool   `json:"contested,omitempty"`
}

func (p pulse) of(ctx context.Context) (pulseView, error) {
	if p.gate.isClosed() || p.turf == nil {
		return pulseView{}, nil
	}
	m, err := p.turf.Map(ctx)
	if err != nil {
		return pulseView{}, err
	}
	out := pulseView{Magma: m.Live[runs.Magma], Aqua: m.Live[runs.Aqua]}
	for _, z := range m.Zones {
		v := pulseZone{ID: z.ID, Name: z.Name, Contested: z.Contested}
		if z.Holder != nil {
			v.Holder = *z.Holder
		}
		out.Zones = append(out.Zones, v)
	}
	out.Players, err = p.players(ctx)
	return out, err
}

func (p pulse) players(ctx context.Context) (map[runs.Side][]pulsePlayer, error) {
	active, err := p.runs.Actives(ctx)
	if err != nil {
		return nil, err
	}
	all, err := p.pibs.All(ctx)
	if err != nil {
		return nil, err
	}
	spots, err := p.feed.Spots(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]pibs.Pib, len(all))
	for _, b := range all {
		byID[b.ID] = b
	}
	out := map[runs.Side][]pulsePlayer{}
	for _, r := range active {
		b := byID[r.PibID]
		at, ok := spots[r.ID]
		if !ok || b.Origin == pibs.OriginSeed {
			continue
		}
		zone, x, y, ok := p.stands(ctx, gen3.Game(r.Game), at)
		if !ok {
			continue
		}
		sprite := b.Sprite
		if sprite == "" || !gen3.ValidSprite(gen3.Game(r.Game), sprite) {
			sprite = p.gender(r.PibID)
		}
		var party []uint16
		for _, m := range at.Party {
			if !m.Egg && m.Dex != 0 {
				party = append(party, m.Dex)
			}
		}
		out[r.Side] = append(out[r.Side], pulsePlayer{b.Handle, string(r.Game), sprite, zone, x, y, party})
	}
	for _, s := range out {
		rand.Shuffle(len(s), func(i, j int) { s[i], s[j] = s[j], s[i] })
	}
	return out, nil
}

// stands is the zone a game is in and the tile there. The tile outdoors counts only if it is in that same
// zone: a cave may have been left by another end.
func (p pulse) stands(ctx context.Context, g gen3.Game, at feed.Spot) (zone string, x, y int, ok bool) {
	zone, in := gen3.ZoneOf(g, at.Group, at.Num)
	if at.OutNum != nil && at.OutX != nil && at.OutY != nil {
		if out, ok := gen3.ZoneOf(g, 0, int8(*at.OutNum)); ok && (!in || out == zone) {
			return out, int(*at.OutX), int(*at.OutY), true
		}
	}
	if !in {
		return "", 0, 0, false
	}
	t, ok := p.ground(ctx, zone)
	return zone, t.X, t.Y, ok
}

// Pulse serves GET /api/v1/pulse, for anyone.
func (p pulse) Pulse(w http.ResponseWriter, r *http.Request) {
	out, err := p.of(r.Context())
	if err != nil {
		slog.Error("pulse", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=15")
	web.JSON(w, http.StatusOK, out)
}
