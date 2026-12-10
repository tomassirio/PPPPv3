package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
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

// watchIntel is a watched Pib's side panel: their party (null before their game's first report), the
// zone they stand in (null on a map of no zone), and today: species caught and badges won since the
// latest tick, and the zones they helped tip to their side at it.
type watchIntel struct {
	Progress *feed.Progress `json:"progress"`
	Zone     *intelZone     `json:"zone"`
	Today    intelToday     `json:"today"`
}
type intelZone struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type intelToday struct {
	Catches []int    `json:"catches"` // National Dex numbers
	Badges  []int    `json:"badges"`  // 1–8
	Tipped  []string `json:"tipped"`  // zone names
}

func intel(f *feed.Service, t *turf.Service) func(context.Context, runs.Run) (any, error) {
	return func(ctx context.Context, r runs.Run) (any, error) {
		out := watchIntel{Today: intelToday{Catches: []int{}, Badges: []int{}, Tipped: []string{}}}
		p, err := f.Progress(ctx, r.ID)
		if err != nil && !errors.Is(err, feed.ErrNotFound) {
			return nil, err
		}
		if err == nil {
			out.Progress = &p
			if id, ok := gen3.ZoneOf(gen3.Game(r.Game), int8(p.MapGroup), int8(p.MapNum)); ok {
				for _, z := range gen3.Zones {
					if z.ID == id {
						out.Zone = &intelZone{z.ID, z.Name}
					}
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
