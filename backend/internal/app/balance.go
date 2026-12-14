package app

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
)

// balance is the admin's team balance: per side the Pibs, who is online and playing, the side
// guard's state (strength, open to new Pibs), the handicap in force and the map.
type balance struct {
	runs     *runs.Service
	turf     *turf.Service
	consoles *fleet.Fleet
	online   func(pib int64) bool
}

type sideBalance struct {
	Pibs     int     `json:"pibs"`    // active runs
	Online   int     `json:"online"`  // with the site open
	Playing  int     `json:"playing"` // consoles running
	Strength float64 `json:"strength"`
	Open     bool    `json:"open"` // the side guard takes new Pibs
	Handicap float64 `json:"handicap"`
	Share    float64 `json:"share"` // map share, 0–1
	Held     int     `json:"held"`  // zones
}

func (b balance) of(ctx context.Context) (map[runs.Side]*sideBalance, error) {
	out := map[runs.Side]*sideBalance{runs.Magma: {}, runs.Aqua: {}}
	sides, err := b.runs.ActiveSides(ctx)
	if err != nil {
		return nil, err
	}
	for pib, side := range sides {
		if s := out[side]; s != nil {
			s.Pibs++
			if b.online(pib) {
				s.Online++
			}
		}
	}
	for _, c := range b.consoles.List() {
		if s := out[sides[c.PibID]]; s != nil && c.State == "running" {
			s.Playing++
		}
	}
	guard, err := b.runs.Sides(ctx)
	if err != nil {
		return nil, err
	}
	hc, err := b.turf.Handicaps(ctx)
	if err != nil {
		return nil, err
	}
	m, err := b.turf.Map(ctx)
	if err != nil {
		return nil, err
	}
	for side, s := range out {
		s.Strength, s.Open, s.Handicap, s.Share, s.Held = guard[side].Strength, guard[side].Open, hc[side], m.Share[side], m.Held[side]
	}
	return out, nil
}

// Balance serves each side's balance (admin).
func (b balance) Balance(w http.ResponseWriter, r *http.Request) {
	out, err := b.of(r.Context())
	if err != nil {
		slog.Error("balance", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	web.JSON(w, http.StatusOK, out)
}
