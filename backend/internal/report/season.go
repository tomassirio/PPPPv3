package report

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

var (
	ErrNoPack  = errors.New("no Grand Champion pack for you")
	ErrBadPack = errors.New("no such pack")
	ErrPicked  = errors.New("your pack is picked already")
)

// Season is a closed season as turf keeps it (app wires turf.Seasons to Service.Seasons).
type Season struct {
	N         int                   `json:"n"`
	Cycle     int                   `json:"cycle"`
	Pos       int                   `json:"pos"`
	From      time.Time             `json:"from"` // the tick that opened it
	To        time.Time             `json:"to"`   // the tick that closed it
	Share     map[runs.Side]float64 `json:"share"`
	Winner    runs.Side             `json:"winner"` // "" a draw
	Grand     string                `json:"grand"`  // its cycle's Grand Champion at the cycle's last season: "magma", "aqua", "both"
	Prized    bool                  `json:"prized"`
	NextCycle bool                  `json:"nextCycle,omitempty"` // PPPP_SEASON_NEW_CYCLE: whether seasons beyond this cycle are enabled
	// CycleFrom is the tick that opened its cycle's first season.
	CycleFrom time.Time `json:"-"`
}

// Mon is a Pokémon of the prizes: its National Dex number and name.
type Mon struct {
	Species uint16 `json:"species"`
	Name    string `json:"name"`
}

// Pack is a Grand Champion pack: Pokémon picked together.
type Pack struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Mons []Mon  `json:"mons"`
}

// The prizes (4d), Gen 3 data in code: a season's winners get prizes[pos-1], every Pokémon at
// prizeLevel; a draw pays a Master Ball to both sides; a Grand Champion's Pibs pick one pack.
const prizeLevel = 5

var (
	prizes = []Mon{{151, "Mew"}, {251, "Celebi"}, {385, "Jirachi"}, {386, "Deoxys"}, {150, "Mewtwo"}}
	// Cryptic Day 1 hints for each seasonal prize Pokémon (playful, never spoils it).
	prizeHints = map[uint16]string{
		151: "Nowhere on the map… until it decides to find you.",
		251: "Hard to catch something that was already here yesterday.",
		385: "Sleeps longer than a Snorlax — only wakes when the sky is right.",
		386: "Definitely not from around here — and it never keeps the same shape twice.",
		150: "Not born in the wild — and it didn't ask to be here.",
	}
	packs = []Pack{
		{"birds", "Gen 1 birds", []Mon{{144, "Articuno"}, {145, "Zapdos"}, {146, "Moltres"}}},
		{"towers", "Lugia + Ho-Oh", []Mon{{249, "Lugia"}, {250, "Ho-Oh"}}},
		{"dogs", "The dogs", []Mon{{243, "Raikou"}, {244, "Entei"}, {245, "Suicune"}}},
		{"eon", "Latios + Latias", []Mon{{381, "Latios"}, {380, "Latias"}}},
	}
)

// MonName is a prize Pokémon's name by National Dex number; "" for any other.
func MonName(dex uint16) string {
	for _, m := range prizes {
		if m.Species == dex {
			return m.Name
		}
	}
	for _, p := range packs {
		for _, m := range p.Mons {
			if m.Species == dex {
				return m.Name
			}
		}
	}
	return ""
}

// Prize is what one Pib gets for a season: a Pokémon (Species, Level) or an item.
type Prize struct {
	Species uint16 `json:"species,omitempty"` // National Dex; 0 for an item
	Level   int    `json:"level,omitempty"`
	Item    uint16 `json:"item,omitempty"`
	Name    string `json:"name"` // "Mew", "Master Ball"
}

// Finale is a closed season in the first report after it: the final map shares and winner (in
// Season), each side's MVP and the Pib's prize (nil: none).
type Finale struct {
	Season  Season             `json:"season"`
	MVP     map[runs.Side]*Who `json:"mvp"`
	Prize   *Prize             `json:"prize"`
	Earlier []Prize            `json:"earlier"` // prizes of seasons before it not paid yet, oldest first
}

// PackOffer is a Grand Champion pack waiting for the Pib to pick it.
type PackOffer struct {
	Season int    `json:"season"`
	Packs  []Pack `json:"packs"`
}

// SeasonInfo describes the running season at the report's tick, including Day 1's mystery prize hint.
type SeasonInfo struct {
	N            int       `json:"n"`
	Pos          int       `json:"pos"`
	Day          int       `json:"day"`
	TotalDays    int       `json:"totalDays"`
	From         time.Time `json:"from"`
	To           time.Time `json:"to"`
	Prized       bool      `json:"prized"`
	PrizeSpecies uint16    `json:"prizeSpecies,omitempty"`
	PrizeHint    string    `json:"prizeHint,omitempty"`
}

// FillPrize populates PrizeSpecies and PrizeHint from Pos when Prized is true.
func (si *SeasonInfo) FillPrize() {
	if si == nil || !si.Prized || si.Pos < 1 {
		return
	}
	m := prizes[(si.Pos-1)%len(prizes)]
	si.PrizeSpecies = m.Species
	si.PrizeHint = prizeHints[m.Species]
}

// seasons is every closed season, the latest first; none with seasons off.
func (s *Service) seasons(ctx context.Context) ([]Season, error) {
	if s.Seasons == nil {
		return nil, nil
	}
	ss, err := s.Seasons(ctx)
	if err != nil {
		return nil, fmt.Errorf("seasons: %w", err)
	}
	return ss, nil
}

// news is the latest closed season when it is news to a Pib whose latest claim before the report's
// tick is last: they have claimed no tick since it closed. nil otherwise.
// A Pib away for several seasons hears of the latest; owed pays the ones before it too.
func news(ss []Season, last claim) *Season {
	if len(ss) == 0 || last.ok && !last.tick.Before(ss[0].To) {
		return nil
	}
	return &ss[0]
}

// prize is pib's prize for season x: the cycle position's Pokémon if they earned at least 1 turf
// point in it for the winner, a Master Ball for any participant of a draw; nil otherwise, and for
// every season past a cycle that pays nothing.
func (s *Service) prize(ctx context.Context, pib int64, x Season) (*Prize, error) {
	if !x.Prized {
		return nil, nil
	}
	side, pts, err := s.Earned(ctx, pib, x.From, x.To)
	if err != nil || pts < 1 {
		return nil, err
	}
	switch x.Winner {
	case "":
		return &Prize{Item: masterBall, Name: ItemName(masterBall)}, nil
	case side:
		m := prizes[(x.Pos-1)%len(prizes)]
		return &Prize{Species: m.Species, Level: prizeLevel, Name: m.Name}, nil
	}
	return nil, nil
}

// owed is every prize pib has not been paid yet, oldest first: one per prized season that closed
// since their last claim (all closed seasons before their first). A claim pays them all, so a Pib
// away for weeks loses none.
func (s *Service) owed(ctx context.Context, pib int64, ss []Season, last claim) ([]Prize, error) {
	var ps []Prize
	for i := len(ss) - 1; i >= 0; i-- {
		if last.ok && !last.tick.Before(ss[i].To) {
			continue
		}
		p, err := s.prize(ctx, pib, ss[i])
		if err != nil {
			return nil, err
		}
		if p != nil {
			ps = append(ps, *p)
		}
	}
	return ps, nil
}

// finale is the news season's finale for pib; nil without news.
func (s *Service) finale(ctx context.Context, pib int64, ss []Season, last claim) (*Finale, error) {
	x := news(ss, last)
	if x == nil {
		return nil, nil
	}
	f := &Finale{Season: *x}
	var err error
	if f.MVP, err = s.MVPs(ctx, x.From, x.To); err != nil {
		return nil, fmt.Errorf("finale: %w", err)
	}
	if f.Prize, err = s.prize(ctx, pib, *x); err != nil {
		return nil, fmt.Errorf("finale: %w", err)
	}
	owed, err := s.owed(ctx, pib, ss, last)
	if err != nil {
		return nil, fmt.Errorf("finale: %w", err)
	}
	if f.Prize != nil && len(owed) > 0 {
		owed = owed[:len(owed)-1] // the news season's own prize is the last one owed
	}
	f.Earlier = owed
	return f, nil
}

// grand is the latest Grand Champion's season if pib may pick its pack: their side is Grand
// Champion (or both are) and they earned at least 1 turf point in the cycle's seasons. nil otherwise.
// ponytail: only the latest cycle's pack waits; one left unpicked through a whole cycle is lost.
func (s *Service) grand(ctx context.Context, pib int64, ss []Season) (*Season, error) {
	for _, x := range ss {
		if x.Grand == "" {
			continue
		}
		side, pts, err := s.Earned(ctx, pib, x.CycleFrom, x.To)
		if err != nil || pts < 1 || x.Grand != "both" && x.Grand != string(side) {
			return nil, err
		}
		return &x, nil
	}
	return nil, nil
}

// packOffer is the pack waiting for pib: nil when there is none or they picked it.
func (s *Service) packOffer(ctx context.Context, pib int64, ss []Season) (*PackOffer, error) {
	x, err := s.grand(ctx, pib, ss)
	if err != nil || x == nil {
		return nil, err
	}
	var picked bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pack_picks WHERE pib_id = $1 AND season_n = $2)", pib, x.N).Scan(&picked); err != nil {
		return nil, fmt.Errorf("pack: %w", err)
	}
	if picked {
		return nil, nil
	}
	return &PackOffer{Season: x.N, Packs: packs}, nil
}

// Pick takes pib's Grand Champion pack: the pick and its Pokémon into the gifts in one transaction,
// once (ErrPicked after). ErrNoPack when pib has none, ErrBadPack for an unknown id.
func (s *Service) Pick(ctx context.Context, pib int64, id string) (Pack, error) {
	var p Pack
	for _, q := range packs {
		if q.ID == id {
			p = q
		}
	}
	if p.ID == "" {
		return p, ErrBadPack
	}
	ss, err := s.seasons(ctx)
	if err != nil {
		return p, err
	}
	x, err := s.grand(ctx, pib, ss)
	if err != nil {
		return p, err
	}
	if x == nil {
		return p, ErrNoPack
	}
	tick, err := s.Tick(ctx)
	if err != nil {
		return p, err
	}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "INSERT INTO pack_picks (pib_id, season_n, pack) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING", pib, x.N, p.ID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrPicked
		}
		for _, m := range p.Mons {
			if err := giveMon(ctx, tx, pib, tick, m.Species); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, ErrPicked) {
		return p, ErrPicked
	}
	if err != nil {
		return p, fmt.Errorf("pick: %w", err)
	}
	return p, nil
}

// giveMon queues a prize Pokémon, National Dex dex at prizeLevel, into pib's PC.
func giveMon(ctx context.Context, tx pgx.Tx, pib int64, tick time.Time, dex uint16) error {
	_, err := tx.Exec(ctx, "INSERT INTO gifts (pib_id, tick, kind, item, qty, species, level) VALUES ($1, $2, 'pokemon', 0, 1, $3, $4)",
		pib, tick, dex, prizeLevel)
	return err
}

// Streak is pib's best daily report claim streak (achievements).
func (s *Service) Streak(ctx context.Context, pib int64) (int, error) {
	var n int
	if err := s.db.QueryRow(ctx, "SELECT coalesce(max(streak), 0) FROM daily_claims WHERE pib_id = $1", pib).Scan(&n); err != nil {
		return 0, fmt.Errorf("streak: %w", err)
	}
	return n, nil
}

// Feats is what achievements read from the seasons: whether pib earned a season's Pokémon prize (the
// winning side's) and a Grand Champion pack, in any closed season. A few queries per season: the
// tick's checks, not every report's.
func (s *Service) Feats(ctx context.Context, pib int64) (won, grand bool, err error) {
	ss, err := s.seasons(ctx)
	if err != nil {
		return false, false, err
	}
	for _, x := range ss {
		if !won {
			p, err := s.prize(ctx, pib, x)
			if err != nil {
				return false, false, err
			}
			won = p != nil && p.Species != 0
		}
		if !grand && x.Grand != "" {
			side, pts, err := s.Earned(ctx, pib, x.CycleFrom, x.To)
			if err != nil {
				return false, false, err
			}
			grand = pts >= 1 && (x.Grand == "both" || x.Grand == string(side))
		}
	}
	return won, grand, nil
}
