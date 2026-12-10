package report

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// HallSeason is a closed season in the Hall of Fame: its prize ("" none) and the winning side's top
// three turf earners (none in a draw).
type HallSeason struct {
	Season
	Prize  string `json:"prize"`
	Podium []Who  `json:"podium"`
}

// Pick is a Grand Champion's pack as one Pib picked it.
type Pick struct {
	Who
	Pack string    `json:"pack"` // its name: "Lugia + Ho-Oh"
	At   time.Time `json:"at"`
}

// Grand is a cycle's Grand Champion: the side ("both" on a tie) and the packs its Pibs picked.
type Grand struct {
	Season int       `json:"season"` // the cycle's last
	Cycle  int       `json:"cycle"`
	Side   string    `json:"side"`
	At     time.Time `json:"at"`
	Picks  []Pick    `json:"picks"`
}

// Feat is a server first (score.First).
type Feat struct {
	What string    `json:"what"`
	Hint string    `json:"hint"`
	Pib  int64     `json:"pib"`
	Name string    `json:"name"`
	Side runs.Side `json:"side"`
	At   time.Time `json:"at"`
}

// Holder is a record's #1 (score.Holder).
type Holder struct {
	ID     string    `json:"id"`
	Record string    `json:"record"`
	Low    bool      `json:"low"`
	Pib    int64     `json:"pib"`
	Name   string    `json:"name"`
	Side   runs.Side `json:"side"`
	Value  float64   `json:"value"`
	At     time.Time `json:"at"`
}

// Hall is the Hall of Fame, newest first: closed seasons, Grand Champions, server firsts and each
// record's holder.
type Hall struct {
	Seasons []HallSeason `json:"seasons"`
	Grands  []Grand      `json:"grands"`
	Firsts  []Feat       `json:"firsts"`
	Holders []Holder     `json:"holders"`
}

// prizeName is what season x's winners got: its Pokémon, a Master Ball each in a draw; "" when it
// paid nothing.
func prizeName(x Season) string {
	switch {
	case !x.Prized:
		return ""
	case x.Winner == "":
		return ItemName(masterBall)
	}
	return prizes[(x.Pos-1)%len(prizes)].Name
}

// Hall is the Hall of Fame, all from what is stored: turf's seasons and podiums, the pack picks,
// score's firsts and records.
func (s *Service) Hall(ctx context.Context) (Hall, error) {
	h := Hall{Seasons: []HallSeason{}, Grands: []Grand{}, Firsts: []Feat{}, Holders: []Holder{}}
	ss, err := s.seasons(ctx)
	if err != nil {
		return h, fmt.Errorf("hall: %w", err)
	}
	picks, err := s.picks(ctx)
	if err != nil {
		return h, fmt.Errorf("hall: %w", err)
	}
	for _, x := range ss {
		hs := HallSeason{Season: x, Prize: prizeName(x), Podium: []Who{}}
		if x.Winner != "" && s.Podium != nil {
			p, err := s.Podium(ctx, x.From, x.To, 3)
			if err != nil {
				return h, fmt.Errorf("hall: %w", err)
			}
			hs.Podium = append(hs.Podium, p[x.Winner]...)
		}
		h.Seasons = append(h.Seasons, hs)
		if x.Grand != "" {
			h.Grands = append(h.Grands, Grand{Season: x.N, Cycle: x.Cycle, Side: x.Grand, At: x.To, Picks: append([]Pick{}, picks[x.N]...)})
		}
	}
	if s.ServerFirsts != nil {
		if h.Firsts, err = s.ServerFirsts(ctx); err != nil {
			return h, fmt.Errorf("hall: %w", err)
		}
	}
	if s.Holders != nil {
		if h.Holders, err = s.Holders(ctx); err != nil {
			return h, fmt.Errorf("hall: %w", err)
		}
	}
	return h, nil
}

// picks is every pack picked, by season, in the order picked.
func (s *Service) picks(ctx context.Context) (map[int][]Pick, error) {
	all, err := s.pibs.All(ctx)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{}
	for _, p := range all {
		names[p.ID] = p.Name
	}
	rows, err := s.db.Query(ctx, "SELECT pib_id, season_n, pack, picked_at FROM pack_picks ORDER BY picked_at, pib_id")
	if err != nil {
		return nil, err
	}
	out := map[int][]Pick{}
	var p Pick
	var n int
	var id string
	_, err = pgx.ForEachRow(rows, []any{&p.Pib, &n, &id, &p.At}, func() error {
		p.Name, p.Pack = names[p.Pib], id
		for _, k := range packs {
			if k.ID == id {
				p.Pack = k.Name
			}
		}
		out[n] = append(out[n], p)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, ps := range out {
		for i := range ps {
			// ponytail: one query per pick for the side; picks are a handful per cycle.
			if r, err := s.runs.Current(ctx, ps[i].Pib); err == nil {
				ps[i].Side = r.Side
			}
		}
	}
	return out, nil
}
