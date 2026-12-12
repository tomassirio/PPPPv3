package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
	"github.com/tomassirio/PPPPv3/backend/internal/watch"
)

// latestTick is turf's latest tick for watch: zero before the first.
func latestTick(t *turf.Service) func(context.Context) (time.Time, error) {
	return func(ctx context.Context) (time.Time, error) {
		at, err := t.Latest(ctx)
		if errors.Is(err, turf.ErrNoTick) {
			return time.Time{}, nil
		}
		return at, err
	}
}

// stills keeps each console's last frame off the link's read loop.
func stills(ctx context.Context, w *watch.Service) func(pib int64, png []byte) {
	return func(pib int64, png []byte) {
		at := time.Now()
		go func() {
			if err := w.SaveStill(ctx, pib, png, at); err != nil {
				slog.Error("last frame not kept", "pib", pib, "err", err)
			}
		}()
	}
}

// watchIntel is a watched Pib's side panel: their trainer, party and dex (null before their game's
// first report), which badges they hold, their Trainer Score (null before one), the zone they stand
// in and who holds it in the war (null on a map of no zone), and today: species caught and badges
// won since the latest tick, and the zones they helped tip to their side at it.
type watchIntel struct {
	Progress   *feed.Progress `json:"progress"`
	BadgeFlags int            `json:"badgeFlags"` // bit n-1 = badge n
	Score      *intelScore    `json:"score"`
	Zone       *intelZone     `json:"zone"`
	Today      intelToday     `json:"today"`
}
type intelScore struct {
	Score int    `json:"score"`
	Rank  int    `json:"rank"` // among everyone
	Title string `json:"title"`
}
type intelZone struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Holder    *string `json:"holder"` // "magma", "aqua" or null
	Contested bool    `json:"contested"`
}
type intelToday struct {
	Catches []int    `json:"catches"` // National Dex numbers
	Badges  []int    `json:"badges"`  // 1–8
	Tipped  []string `json:"tipped"`  // zone names
}

// intel builds the panel from the feed and turf, the trainer card (score.Card) and the turf map's
// zones (turf.Map).
//
// ponytail: a whole trainer card and turf map per read (every 30 s per open panel); a per-Pib score
// row and a one-zone holder query if many watch at once.
func intel(f *feed.Service, t *turf.Service, card func(context.Context, int64) (score.Card, error),
	zones func(context.Context) (turf.Map, error)) func(context.Context, runs.Run) (any, error) {
	return func(ctx context.Context, r runs.Run) (any, error) {
		out := watchIntel{Today: intelToday{Catches: []int{}, Badges: []int{}, Tipped: []string{}}}
		p, err := f.Progress(ctx, r.ID)
		if err != nil && !errors.Is(err, feed.ErrNotFound) {
			return nil, err
		}
		if err == nil {
			out.Progress = &p
			out.BadgeFlags = 1<<p.Badges - 1 // the first n, until the card says which
			if z, ok := zoneAt(r.Game, p); ok {
				out.Zone = &intelZone{ID: z.ID, Name: z.Name}
			}
		}
		c, err := card(ctx, r.PibID)
		if err != nil && !errors.Is(err, score.ErrNoScore) {
			return nil, err
		}
		if err == nil {
			out.Score = &intelScore{c.Score, c.Rank, c.Title}
			out.BadgeFlags = c.BadgeFlags
		}
		if out.Zone != nil {
			m, err := zones(ctx)
			if err != nil {
				return nil, err
			}
			for _, z := range m.Zones {
				if z.ID == out.Zone.ID {
					out.Zone.Holder, out.Zone.Contested = z.Holder, z.Contested
				}
			}
		}
		night, err := t.Night(ctx, r.PibID, r.Side)
		if err != nil && !errors.Is(err, turf.ErrNoTick) {
			return nil, err
		}
		out.Today.Tipped = append(out.Today.Tipped, night.Tipped...)
		ev, err := f.Since(ctx, r.ID, night.Tick, "catch", "badge") // zero tick: since ever
		if err != nil {
			return nil, err
		}
		for _, e := range ev {
			if n, ok := e.Data["dex"].(float64); ok && e.Kind == "catch" {
				out.Today.Catches = append(out.Today.Catches, int(n))
			}
			if n, ok := e.Data["badge"].(float64); ok && e.Kind == "badge" {
				out.Today.Badges = append(out.Today.Badges, int(n))
			}
		}
		return out, nil
	}
}

// zoneAt is the zone a run's latest report stands in; ok false on a map of no zone.
func zoneAt(g carts.Game, p feed.Progress) (gen3.Zone, bool) {
	id, ok := gen3.ZoneOf(gen3.Game(g), int8(p.MapGroup), int8(p.MapNum))
	for _, z := range gen3.Zones {
		if ok && z.ID == id {
			return z, true
		}
	}
	return gen3.Zone{}, false
}
