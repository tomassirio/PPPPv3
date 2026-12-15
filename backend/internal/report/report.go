// Package report owns the daily report (4c): last night's facts for one Pib, the reward calendar,
// the claims (daily_claims) and the gifts on their way into a Pib's PC (gifts). The facts come from
// other modules through funcs app wires; the gifts go into the games through app too.
package report

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

var (
	ErrNoTick  = errors.New("no tick has run yet")
	ErrClaimed = errors.New("today's reward is claimed already")
	ErrKonami  = errors.New("the Konami code pays once")
)

// Zone is a zone in the report: its id, name and Magma's share (0–1) at the tick.
type Zone struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Share float64 `json:"share"`
}

// Flip is a zone that changed hands at the tick ("" is nobody).
type Flip struct {
	Zone string    `json:"zone"`
	Name string    `json:"name"`
	From runs.Side `json:"from"`
	To   runs.Side `json:"to"`
}

// Who is a Pib in the report: never their email, never where they are.
type Who struct {
	Pib    int64     `json:"pib"`
	Name   string    `json:"name"`
	Side   runs.Side `json:"side"`
	Points float64   `json:"points,omitempty"`
}

// First is a server-first catch on the tick's day.
type First struct {
	Pib         int64     `json:"pib"`
	Name        string    `json:"name"`
	Side        runs.Side `json:"side"`
	Species     uint16    `json:"species"`
	SpeciesName string    `json:"speciesName"`
}

type War struct {
	Score      map[runs.Side]int `json:"score"` // zones held after the tick
	Flips      []Flip            `json:"flips"`
	Closest    *Zone             `json:"closest"`
	WeekLeader runs.Side         `json:"weekLeader"` // "" a draw
	// Each side's map share (0–1, by zone weight) after the tick and after the one before: the gauge.
	Share     map[runs.Side]float64 `json:"share"`
	PrevShare map[runs.Side]float64 `json:"prevShare"`
}

// You is the Pib's own day; nil in the report when they earned nothing at the tick.
type You struct {
	Points    float64  `json:"points"`
	Tipped    []string `json:"tipped"`    // zone names
	Rank      int      `json:"rank"`      // on the scoreboard now; 0 without a Score
	RankDelta int      `json:"rankDelta"` // places up since the last claim (down is negative)
	Title     string   `json:"title"`     // a title new since the last claim; "" none
}

type Crowd struct {
	MVP       map[runs.Side]*Who `json:"mvp"`
	Firsts    []First            `json:"firsts"`
	Newcomers []Who              `json:"newcomers"`
}

type Forecast struct {
	Tint    map[runs.Side]int `json:"tint"` // zones each side tints in the games (held, not contested)
	AtRisk  []Zone            `json:"atRisk"`
	NeedYou []Zone            `json:"needYou"`
}

// Night is what turf knows of the latest tick for one Pib (app wires turf.Night to it).
type Night struct {
	Tick, Prev time.Time
	War        War
	Points     float64
	Tipped     []string
	MVP        map[runs.Side]*Who
	Forecast   Forecast
	Jackpots   []string // the running season's ×10 zones, by name
}

// Reward is a calendar day's reward: its grant, the streak bonus, and whether it is claimed.
type Reward struct {
	Day     int    `json:"day"`
	Grant          // item, name, qty
	Bonus   *Grant `json:"bonus"`
	Streak  int    `json:"streak"`
	Claimed bool   `json:"claimed"`
	Prize   *Prize `json:"prize"` // a season's prize, paid with this claim (4d); nil none
}

// Report is the latest tick's report for one Pib.
type Report struct {
	Tick     time.Time   `json:"tick"`
	Side     runs.Side   `json:"side"`
	War      War         `json:"war"`
	You      *You        `json:"you"`
	Crowd    Crowd       `json:"crowd"`
	Forecast Forecast    `json:"forecast"`
	Reward   Reward      `json:"reward"`
	Season   *SeasonInfo `json:"season,omitempty"` // running season at this tick (Day 1 reveals mystery prize hint)
	Finale   *Finale     `json:"finale"`           // the first report after a season closed opens with it; nil otherwise
	Pack     *PackOffer  `json:"pack"`             // a Grand Champion pack waiting to be picked; nil none
}

// Preview is a dev tools reward: as if it were calendar day Day with streak Streak.
type Preview struct{ Day, Streak int }

// Gift is an item on its way into a Pib's PC, or a Pokémon (Species, National Dex, at Level; 0 for
// an item) on its way into the PC boxes.
type Gift struct {
	ID      int64
	Pib     int64
	Item    uint16
	Qty     uint16
	Species uint16
	Level   uint8
	Mystery bool // an admin's Mystery Gift
}

type Service struct {
	db   *pgxpool.Pool
	once sync.Mutex // Claim's and Konami's check, then append: two tabs at once must not both be told they were paid
	runs *runs.Service
	pibs *pibs.Service

	// Player and Delivery append an ev:player (claims, pack picks) or ev:delivery (a gift's outcome)
	// event and wait for the report reader to apply it (app wires them); nil: applied at once (tests).
	Player, Delivery func(context.Context, events.Event) error
	// Admin appends an ev:admin event (Mystery Gifts) and waits for the report reader; nil: at once.
	Admin func(context.Context, events.Event) error

	// Tick is the latest tick (turf.Latest); ErrNoTick before the first.
	Tick func(ctx context.Context) (time.Time, error)
	// NextTick is the tick after t (turf.NextTick): a claim keeps the streak when the Pib's last
	// claim was the tick before.
	NextTick func(t time.Time) time.Time
	// Night is the latest tick's facts for pib on side (turf.Night); ErrNoTick before the first.
	Night func(ctx context.Context, pib int64, side runs.Side) (Night, error)
	// Firsts is the server-first catches in [from, to) (dex.FirstsBetween). Nil: none.
	Firsts func(ctx context.Context, from, to time.Time) ([]First, error)
	// Standing is the Pib's scoreboard rank and title, with the side (score.Card); ok false without
	// a Score. Nil: none.
	Standing func(ctx context.Context, pib int64) (rank int, title string, ok bool)
	// Seasons is every closed season, the latest first (turf.Seasons). Nil: seasons off.
	Seasons func(ctx context.Context) ([]Season, error)
	// SeasonAt describes the running season at tick at (turf.SeasonAt). Nil: seasons off.
	SeasonAt func(at time.Time) *SeasonInfo
	// Earned is pib's turf points counted at the ticks after from up to to, and their side (turf.Earned).
	Earned func(ctx context.Context, pib int64, from, to time.Time) (runs.Side, float64, error)
	// MVPs is each side's Pib with the most turf points counted after from up to to (turf.MVPs).
	MVPs func(ctx context.Context, from, to time.Time) (map[runs.Side]*Who, error)
	// Podium is each side's n Pibs with the most turf points after from up to to (turf.Podium). Nil: none.
	Podium func(ctx context.Context, from, to time.Time, n int) (map[runs.Side][]Who, error)
	// ServerFirsts is every server first, newest first (score.Firsts); Holders each record's #1
	// (score.Holders). Nil: none.
	ServerFirsts func(ctx context.Context) ([]Feat, error)
	Holders      func(ctx context.Context) ([]Holder, error)
}

func New(db *pgxpool.Pool, r *runs.Service, p *pibs.Service) *Service {
	return &Service{db: db, runs: r, pibs: p}
}

// claim is a daily_claims row.
type claim struct {
	tick        time.Time
	day, streak int
	item, qty   int
	bonus, bqty *int
	rank        *int
	title       string
	ok          bool // the row exists
}

func (c claim) reward() Reward {
	r := Reward{Day: c.day, Grant: grant(uint16(c.item), c.qty), Streak: c.streak, Claimed: true}
	if c.bonus != nil {
		b := grant(uint16(*c.bonus), *c.bqty)
		r.Bonus = &b
	}
	return r
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// claimOf is the Pib's claim of tick (at true), or their latest before it.
func claimOf(ctx context.Context, q querier, pib int64, tick time.Time, at bool) (claim, error) {
	op := "<"
	if at {
		op = "="
	}
	var c claim
	err := q.QueryRow(ctx, `SELECT tick, day_n, streak, item, qty, bonus_item, bonus_qty, rank, title FROM daily_claims
		WHERE pib_id = $1 AND tick `+op+` $2 ORDER BY tick DESC LIMIT 1`, pib, tick).
		Scan(&c.tick, &c.day, &c.streak, &c.item, &c.qty, &c.bonus, &c.bqty, &c.rank, &c.title)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, nil
	}
	c.ok = err == nil
	return c, err
}

// next is the reward the Pib's claim of tick pays, after their last claim before it (last): the
// next calendar day; the streak goes on if last was the tick before, else starts again. A preview
// sets both.
func (s *Service) next(last claim, tick time.Time, pv *Preview) Reward {
	r := Reward{Day: 1, Streak: 1}
	if last.ok {
		r.Day = last.day + 1
		if s.NextTick(last.tick).Equal(tick) {
			r.Streak = last.streak + 1
		}
	}
	if pv != nil {
		r.Day, r.Streak = max(pv.Day, 1), max(pv.Streak, 1)
	}
	r.Grant, r.Bonus = rewardOf(r.Day, r.Streak)
	return r
}

// Report is the latest tick's report for pib: runs.ErrNoRun without a run, ErrNoTick before the
// first tick. pv (dev tools) previews an unclaimed reward.
func (s *Service) Report(ctx context.Context, pib int64, pv *Preview) (Report, error) {
	run, err := s.runs.Current(ctx, pib)
	if err != nil {
		return Report{}, err
	}
	n, err := s.Night(ctx, pib, run.Side)
	if err != nil {
		return Report{}, err
	}
	fail := func(err error) (Report, error) { return Report{}, fmt.Errorf("report: %w", err) }
	r := Report{Tick: n.Tick.UTC(), Side: run.Side, War: n.War, Forecast: n.Forecast,
		Crowd: Crowd{MVP: n.MVP, Firsts: []First{}, Newcomers: []Who{}}}
	this, err := claimOf(ctx, s.db, pib, n.Tick, true)
	if err != nil {
		return fail(err)
	}
	last, err := claimOf(ctx, s.db, pib, n.Tick, false)
	if err != nil {
		return fail(err)
	}
	if r.Reward = s.next(last, n.Tick, pv); this.ok {
		r.Reward = this.reward()
	}
	ss, err := s.seasons(ctx)
	if err != nil {
		return fail(err)
	}
	if s.SeasonAt != nil {
		if si := s.SeasonAt(n.Tick); si != nil {
			si.FillPrize()
			si.Jackpots = n.Jackpots
			r.Season = si
		}
	}
	if r.Finale, err = s.finale(ctx, pib, ss, last); err != nil {
		return fail(err)
	}
	if r.Finale != nil {
		r.Reward.Prize = r.Finale.Prize
	}
	if r.Pack, err = s.packOffer(ctx, pib, ss); err != nil {
		return fail(err)
	}
	if n.Points > 0 {
		r.You = &You{Points: n.Points, Tipped: n.Tipped}
		if s.Standing != nil {
			if rank, title, ok := s.Standing(ctx, pib); ok {
				r.You.Rank = rank
				if last.ok && last.rank != nil {
					r.You.RankDelta = *last.rank - rank
				}
				if last.ok && last.title != "" && last.title != title {
					r.You.Title = title
				}
			}
		}
	}
	if s.Firsts != nil {
		if r.Crowd.Firsts, err = s.Firsts(ctx, n.Prev, n.Tick); err != nil {
			return fail(err)
		}
	}
	joined, err := s.runs.Joined(ctx, n.Prev, n.Tick)
	if err != nil {
		return fail(err)
	}
	for _, j := range joined {
		p, err := s.pibs.ByID(ctx, j.PibID)
		if err != nil {
			return fail(err)
		}
		r.Crowd.Newcomers = append(r.Crowd.Newcomers, Who{Pib: p.ID, Name: p.Name, Side: j.Side})
	}
	return r, nil
}

// Claim pays pib's reward for the latest tick: the claim and its gifts, with the prizes of every
// season that closed since their last claim, in one transaction, once (ErrClaimed after). runs.ErrNoRun
// without a run, ErrNoTick before the first tick. pv (dev tools) pays a previewed day.
//
// ponytail: one lock for every Pib's claim (one brain); per-Pib locks if claims ever queue up.
func (s *Service) Claim(ctx context.Context, pib int64, pv *Preview) (Reward, error) {
	s.once.Lock()
	defer s.once.Unlock()
	if _, err := s.runs.Current(ctx, pib); err != nil {
		return Reward{}, err
	}
	tick, err := s.Tick(ctx)
	if err != nil {
		return Reward{}, err
	}
	var rank *int
	var title string
	if s.Standing != nil {
		if n, t, ok := s.Standing(ctx, pib); ok {
			rank, title = &n, t
		}
	}
	ss, err := s.seasons(ctx)
	if err != nil {
		return Reward{}, err
	}
	if this, err := claimOf(ctx, s.db, pib, tick, true); err != nil || this.ok {
		return Reward{}, cmp.Or(err, ErrClaimed)
	}
	last, err := claimOf(ctx, s.db, pib, tick, false)
	if err != nil {
		return Reward{}, fmt.Errorf("claim: %w", err)
	}
	r := s.next(last, tick, pv)
	if x := news(ss, last); x != nil {
		if r.Prize, err = s.prize(ctx, pib, *x); err != nil {
			return Reward{}, fmt.Errorf("claim: %w", err)
		}
	}
	owed, err := s.owed(ctx, pib, ss, last)
	if err != nil {
		return Reward{}, fmt.Errorf("claim: %w", err)
	}
	d := claimed{Tick: tick, Day: r.Day, Streak: r.Streak, Item: int(r.Item), Qty: r.Qty, Rank: rank, Title: title}
	gifts := []parcel{{Item: int(r.Item), Qty: r.Qty}}
	if r.Bonus != nil {
		b := int(r.Bonus.Item)
		d.Bonus, d.BonusQty = &b, &r.Bonus.Qty
		gifts = append(gifts, parcel{Item: b, Qty: r.Bonus.Qty})
	}
	var mons []parcel
	for _, p := range owed { // the news season's prize (r.Prize) is the last of these
		if p.Species != 0 {
			mons = append(mons, parcel{Species: int(p.Species), Level: prizeLevel})
		} else {
			gifts = append(gifts, parcel{Item: int(p.Item), Qty: 1})
		}
	}
	if d.Gifts, err = s.ids(ctx, append(mons, gifts...)); err != nil { // the Pokémon first, as before
		return Reward{}, fmt.Errorf("claim: %w", err)
	}
	if err := s.do(ctx, events.Event{Kind: "claimed", Pib: pib, Data: events.Data(d)}); err != nil {
		return Reward{}, fmt.Errorf("claim: %w", err)
	}
	r.Claimed = true
	return r, nil
}

// KonamiGift is what the Konami code puts into the PC, once per Pib (8f): a Rare Candy.
var KonamiGift = grant(rareCandy, 1)

// Konami queues KonamiGift into the Pib's PC, once ever (ErrKonami after); runs.ErrNoRun without a run.
func (s *Service) Konami(ctx context.Context, pib int64) (Grant, error) {
	s.once.Lock()
	defer s.once.Unlock()
	if _, err := s.runs.Current(ctx, pib); err != nil {
		return Grant{}, err
	}
	var done bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM konami WHERE pib_id = $1)", pib).Scan(&done); err != nil || done {
		return Grant{}, cmp.Or(err, ErrKonami)
	}
	gifts, err := s.ids(ctx, []parcel{{Item: int(KonamiGift.Item), Qty: KonamiGift.Qty}})
	if err != nil {
		return Grant{}, fmt.Errorf("konami: %w", err)
	}
	if err := s.do(ctx, events.Event{Kind: "konami", Pib: pib, Data: events.Data(map[string][]parcel{"gifts": gifts})}); err != nil {
		return Grant{}, fmt.Errorf("konami: %w", err)
	}
	return KonamiGift, nil
}

// Reset (dev tools) forgets pib's claim of the latest tick and its gifts not delivered yet, so the
// report plays again and Claim pays again.
func (s *Service) Reset(ctx context.Context, pib int64) error {
	tick, err := s.Tick(ctx)
	if err != nil {
		return err
	}
	return s.do(ctx, events.Event{Kind: "claim_forgotten", Pib: pib, Data: events.Data(map[string]time.Time{"tick": tick})})
}

// Pending is pib's gifts not delivered yet, oldest first.
func (s *Service) Pending(ctx context.Context, pib int64) ([]Gift, error) {
	rows, err := s.db.Query(ctx, `SELECT id, pib_id, item, qty, coalesce(species, 0), coalesce(level, 0), mystery FROM gifts
		WHERE pib_id = $1 AND delivered_at IS NULL ORDER BY id`, pib)
	if err != nil {
		return nil, fmt.Errorf("pending gifts: %w", err)
	}
	gs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Gift])
	if err != nil {
		return nil, fmt.Errorf("pending gifts: %w", err)
	}
	return gs, nil
}

// ErrBadGift is a Mystery Gift that is no item of the list (qty 1–99) and no Pokémon (National Dex
// 1–386, level 1–100).
var ErrBadGift = errors.New("a gift is an item of the list (qty 1–99) or a Pokémon (No. 1–386, level 1–100)")

// MysteryItems is what a Mystery Gift may be, besides a Pokémon: the report's items.
func MysteryItems() []Grant {
	out := make([]Grant, 0, len(itemNames))
	for id, name := range itemNames {
		out = append(out, Grant{Item: id, Name: name, Qty: 1})
	}
	slices.SortFunc(out, func(a, b Grant) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

// Mystery is an admin's (by) Mystery Gift into each of pibs' PCs: qty of item, or a Pokémon (species
// at level; item 0). Each Pib's is an ev:admin event; the delivery loop writes it like a claim's.
func (s *Service) Mystery(ctx context.Context, by int64, pibs []int64, item, qty, species, level int) error {
	_, known := itemNames[uint16(item)]
	known = known && item == int(uint16(item))
	switch {
	case species == 0 && known && qty >= 1 && qty <= 99:
		species, level = 0, 0
	case item == 0 && species >= 1 && species <= 386 && level >= 1 && level <= 100:
		qty = 0
	default:
		return ErrBadGift
	}
	at := time.Now()
	for _, pib := range pibs {
		ps, err := s.ids(ctx, []parcel{{Item: item, Qty: qty, Species: species, Level: level}})
		if err != nil {
			return fmt.Errorf("mystery gift: %w", err)
		}
		if err := events.Do(ctx, s.db, s.Admin, Apply, events.Event{At: at, Kind: "mystery_gift", Pib: pib,
			Data: events.Data(map[string]any{"by": by, "gifts": ps})}); err != nil {
			return fmt.Errorf("mystery gift: %w", err)
		}
	}
	return nil
}

// Delivered marks gift id as in its Pib's PC (ev:delivery).
func (s *Service) Delivered(ctx context.Context, id int64) error {
	return s.delivery(ctx, "delivered", id)
}

// Full says gift id found its Pib's PC full (ev:delivery: the record; nothing is stored).
func (s *Service) Full(ctx context.Context, id int64) error {
	return s.delivery(ctx, "full", id)
}

// Failed says writing gift id into its Pib's game failed (ev:delivery: the record; it stays pending).
func (s *Service) Failed(ctx context.Context, id int64, why error) error {
	return s.delivery(ctx, "failed", id, why.Error())
}

func (s *Service) delivery(ctx context.Context, kind string, id int64, why ...string) error {
	var pib int64
	if err := s.db.QueryRow(ctx, "SELECT pib_id FROM gifts WHERE id = $1", id).Scan(&pib); err != nil {
		return fmt.Errorf("gift %s: %w", kind, err)
	}
	d := Outcome{What: "gift", ID: id}
	if len(why) > 0 {
		d.Error = why[0]
	}
	if err := events.Do(ctx, s.db, s.Delivery, Apply, events.Event{Kind: kind, Pib: pib, Data: events.Data(d)}); err != nil {
		return fmt.Errorf("gift %s: %w", kind, err)
	}
	return nil
}
