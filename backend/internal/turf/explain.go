package turf

import (
	"context"
	"fmt"
	"sort"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Rules is the turf war's rules as the game plays them, for the rules page (8c): every number from
// the constants and settings the brain uses, never a copy.
type Rules struct {
	Points        map[string]float64    `json:"points"` // base points: catch, trainer, badge, blackout (to the other side), invasion, ghost
	PresenceBase  float64               `json:"presenceBase"`
	PresenceLevel int                   `json:"presenceLevel"` // presence pays presenceBase × top level ÷ presenceLevel
	PresenceEvery int                   `json:"presenceEvery"` // active minutes
	PresenceCap   float64               `json:"presenceCap"`   // per zone a day
	Teams         [2]float64            `json:"teams"`         // Emerald: a team trainer\'s base × this, your own team\'s then the other\'s
	Decay         float64               `json:"decay"`
	Contested     [2]float64            `json:"contested"`
	Home          map[runs.Side]float64 `json:"home"` // Magma on land, Aqua at sea
	HandicapMin   float64               `json:"handicapMin"`
	HandicapMax   float64               `json:"handicapMax"`
	Handicap      map[runs.Side]float64 `json:"handicap"` // in force now
	ActiveDays    int                   `json:"activeDays"`
	ActiveWindow  int                   `json:"activeWindow"`
	ClosedAt      float64               `json:"closedAt"` // a side this much stronger takes no new Pibs
	Modes         map[string]float64    `json:"modes"`    // a mode's rate; "cleared:<mode>" after the game clear in it
	Tick          string                `json:"tick"`     // "21:00"
	TZ            string                `json:"tz"`
	Seasons       bool                  `json:"seasons"`
	SeasonTicks   int                   `json:"seasonTicks"`
	SeasonCycle   int                   `json:"seasonCycle"`
	MapWeight     int                   `json:"mapWeight"` // the season's total: base weights, a ×10 zone's 10 in place of its base
	Jackpot       int                   `json:"jackpot"`   // a ×10 zone's weight
	Jackpots      int                   `json:"jackpots"`  // ×10 zones each new season gets (0: none)
	Weights       []Weighted            `json:"weights"`   // the zones worth more than 1 this season (×10 ones included), heaviest first
	Example       Example               `json:"example"`
}

type Weighted struct {
	Name   string `json:"name"`
	Weight int    `json:"weight"`
}

// Example is a trainer beaten in a home zone of side, paid as Apply pays it now.
type Example struct {
	Side     runs.Side `json:"side"`
	Zone     string    `json:"zone"`
	Sea      bool      `json:"sea"`
	Base     float64   `json:"base"`
	Home     float64   `json:"home"`
	Handicap float64   `json:"handicap"`
	Rate     float64   `json:"rate"`
	Points   float64   `json:"points"`
}

// Rules is the rules now, with the worked example for side and a Pib in mode (cleared: the mode its
// run was cleared in, or "").
func (s *Service) Rules(ctx context.Context, side runs.Side, mode, cleared string) (Rules, error) {
	hc, err := s.Handicaps(ctx)
	if err != nil {
		return Rules{}, fmt.Errorf("rules: %w", err)
	}
	jp, err := s.JackpotsNow(ctx)
	if err != nil {
		return Rules{}, fmt.Errorf("rules: %w", err)
	}
	r := Rules{
		Points: map[string]float64{"catch": baseCatch, "trainer": baseTrainer, "badge": baseBadge,
			"blackout": baseBlackout, "invasion": baseInvasion, "ghost": baseGhost},
		PresenceBase: presenceBase, PresenceLevel: presenceLevel, PresenceEvery: int(presenceEvery.Minutes()),
		PresenceCap: presenceCap, Teams: [2]float64{ownTeam, otherTeam}, Decay: decay, Contested: [2]float64{contestedLo, contestedHi},
		Home:        map[runs.Side]float64{runs.Magma: home(runs.Magma, false), runs.Aqua: home(runs.Aqua, true)},
		HandicapMin: handicapMin, HandicapMax: handicapMax, Handicap: hc,
		ActiveDays: activeDays, ActiveWindow: activeWindow, ClosedAt: runs.ClosedAt,
		Modes: map[string]float64{},
		Tick:  fmt.Sprintf("%02d:%02d", tickHour, tickMin), TZ: Zone(),
		Seasons: seasons.on, SeasonTicks: seasons.ticks, SeasonCycle: seasons.cycle, MapWeight: totalWeight(jp),
		Jackpot: JackpotWeight, Jackpots: jackpotCount,
	}
	for _, m := range []string{"rookie", "experienced", "nuzlocke"} {
		r.Modes[m] = pibs.Rate(m, "")
		r.Modes["cleared:"+m] = pibs.Rate(m, m)
	}
	for _, z := range gen3.Zones {
		if w := weightIn(z.ID, jp); w > 1 {
			r.Weights = append(r.Weights, Weighted{z.Name, w})
		}
	}
	sort.SliceStable(r.Weights, func(i, j int) bool { return r.Weights[i].Weight > r.Weights[j].Weight })

	z := zones["route-110"] // land: Magma's home
	if side == runs.Aqua {
		z = zones["route-124"] // sea: Aqua's
	}
	e := Example{Side: side, Zone: z.Name, Sea: z.Sea, Base: baseTrainer, Home: home(side, z.Sea), Handicap: hc[side], Rate: pibs.Rate(mode, cleared)}
	e.Points = round1(e.Base * e.Home * e.Handicap * e.Rate)
	r.Example = e
	return r, nil
}
