package turf

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

var ErrNoZone = errors.New("no such zone")

type ZoneView struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Sea        bool    `json:"sea"`
	Magma      float64 `json:"magma"`
	Aqua       float64 `json:"aqua"`
	Share      float64 `json:"share"` // Magma's, 0–1; 0 with no points
	Holder     *string `json:"holder"`
	Contested  bool    `json:"contested"`
	Weight     int     `json:"weight"`            // its weight in this season's map share: its base, or 10 for a ×10 zone
	BaseWeight int     `json:"baseWeight"`        // its weight in any season: 1, 2, 3 or 5
	Jackpot    bool    `json:"jackpot,omitempty"` // one of this season's ×10 zones
	Weather    string  `json:"weather,omitempty"` // "sun" or "rain": turf weather in the games (the last tick's look); only with PPPP_TURF_WEATHER
	// WeekAgo is Magma's share 7 ticks back (the map's trend); null without a count then.
	WeekAgo *float64 `json:"weekAgo,omitempty"`
	// Count is the zone if the tick ran now (Map only): the turf map's ink and its "flips at the count".
	Count *Count `json:"count,omitempty"`
	// Nights is how many ticks in a row Holder has held it (Map only; 0 with no holder).
	Nights int `json:"nights"`
}

// Count is a zone as the tick would leave it now: the last tick's points decayed, plus the rows no
// tick has counted yet, its holder by the tick's rule (settle's, without writing anything).
type Count struct {
	Magma  float64 `json:"magma"`
	Aqua   float64 `json:"aqua"`
	Holder *string `json:"holder"`
}

// atCount is a zone at the next tick from last (the last tick's tally) and now (last plus the rows
// no tick counted yet).
func atCount(last, now tally) Count {
	m := last.magma*decay + now.magma - last.magma
	a := last.aqua*decay + now.aqua - last.aqua
	h := holder(m, a, last.holder)
	if m+a == 0 {
		h = ""
	}
	return Count{Magma: round1(m), Aqua: round1(a), Holder: sideOrNil(h)}
}

// streak is how many of holders (a zone's, newest tick first) in a row are the newest one's; 0
// when the newest is nobody's.
func streak(holders []runs.Side) int {
	n := 0
	for _, h := range holders {
		if h == "" || h != holders[0] {
			break
		}
		n++
	}
	return n
}

type Weeks struct {
	Magma int `json:"magma"`
	Aqua  int `json:"aqua"`
	Draw  int `json:"draw"`
}

type Map struct {
	Zones     []ZoneView            `json:"zones"`
	Held      map[runs.Side]int     `json:"held"`
	Share     map[runs.Side]float64 `json:"share"` // map share: the zone weight each side holds ÷ the season's total (82, more with ×10 zones)
	Live      map[runs.Side]float64 `json:"live"`  // the map share if the tick ran now (LiveShare)
	Weeks     Weeks                 `json:"weeks"` // weeks won; with seasons on, seasons won
	NextTick  time.Time             `json:"nextTick"`
	Season    *SeasonNow            `json:"season"`    // the season running; null with seasons off
	Champions []Season              `json:"champions"` // closed seasons, the latest first
}

type Day struct {
	Tick   time.Time `json:"tick"`
	Share  float64   `json:"share"`
	Holder *string   `json:"holder"`
}

type Top struct {
	Pib    int64     `json:"pib"`
	Name   string    `json:"name"`
	Side   runs.Side `json:"side"`
	Points float64   `json:"points"`
}

type Entry struct {
	ID     int64     `json:"id"`
	Zone   string    `json:"zone"` // "" for a dark Pib in the team's feed
	Pib    int64     `json:"pib"`
	Name   string    `json:"name"`
	Side   runs.Side `json:"side"`
	Source string    `json:"source"`
	Points float64   `json:"points"`
	At     time.Time `json:"at"`
}

type ZonePage struct {
	Zone ZoneView `json:"zone"`
	Days []Day    `json:"days"` // last 14 ticks, oldest first
	Top  []Top    `json:"top"`  // this week, best first
	Feed []Entry  `json:"feed"` // a page of Feed: newest first
}

type Member struct {
	Pib      int64   `json:"pib"`
	Name     string  `json:"name"`
	Picture  string  `json:"picture,omitempty"`
	Game     string  `json:"game"`
	Strength float64 `json:"strength"`
	Active   bool    `json:"active"`
	Defector bool    `json:"defector"`
}

type Team struct {
	Side     runs.Side             `json:"side"`
	Roster   []Member              `json:"roster"`
	Strength map[runs.Side]float64 `json:"strength"`
	Handicap map[runs.Side]float64 `json:"handicap"`
	Closed   map[runs.Side]bool    `json:"closed"`
}

func share(m, a float64) float64 {
	if m+a == 0 {
		return 0
	}
	return math.Round(m/(m+a)*1000) / 1000
}

// view is zone z as tally t has it, in a season whose ×10 zones are jp.
func view(z gen3.Zone, t *tally, jp []string) ZoneView {
	v := ZoneView{ID: z.ID, Name: z.Name, Sea: z.Sea, Magma: round1(t.magma), Aqua: round1(t.aqua),
		Share: share(t.magma, t.aqua), Holder: sideOrNil(t.holder), Weight: weightIn(z.ID, jp), BaseWeight: weight(z.ID)}
	v.Jackpot = slices.Contains(jp, z.ID)
	v.Contested = t.magma > 0 && t.aqua > 0 && v.Share >= contestedLo && v.Share <= contestedHi
	return v
}

// zonesNow is every zone as the last tick left it (empty after a tick that emptied the map), plus
// (live) what was earned since (not decayed yet). Holders change only at ticks.
func (s *Service) zonesNow(ctx context.Context, live bool) (map[string]*tally, error) {
	z := map[string]*tally{}
	for _, zone := range gen3.Zones {
		z[zone.ID] = &tally{}
	}
	var id string
	var m, a float64
	var h runs.Side
	var last *time.Time
	if err := s.db.QueryRow(ctx, "SELECT max(at) FROM ticks").Scan(&last); err != nil {
		return nil, err
	}
	if last != nil && !resets(*last) {
		rows, err := s.db.Query(ctx, "SELECT zone, magma, aqua, coalesce(holder, '') FROM zone_days WHERE tick = $1", *last)
		if err != nil {
			return nil, err
		}
		if _, err := pgx.ForEachRow(rows, []any{&id, &m, &a, &h}, func() error {
			if t := z[id]; t != nil {
				*t = tally{m, a, h}
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}
	if !live {
		return z, nil
	}
	return z, s.addUncounted(ctx, z)
}

// addUncounted adds to z the ledger rows no tick has counted yet.
func (s *Service) addUncounted(ctx context.Context, z map[string]*tally) error {
	var id string
	var p float64
	var side runs.Side
	rows, err := s.db.Query(ctx, "SELECT zone, side, sum(points) FROM turf_points WHERE tick IS NULL GROUP BY zone, side")
	if err != nil {
		return err
	}
	_, err = pgx.ForEachRow(rows, []any{&id, &side, &p}, func() error {
		if t := z[id]; t != nil {
			t.add(side, p)
		}
		return nil
	})
	return err
}

// LiveShare is the map share if the tick ran now: the last tick's points decayed, plus the rows no
// tick counted yet, holders by the tick's rule (settle's, without writing anything).
func (s *Service) LiveShare(ctx context.Context) (map[runs.Side]float64, error) {
	z, err := s.zonesNow(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("live share: %w", err)
	}
	for _, t := range z {
		t.magma, t.aqua = t.magma*decay, t.aqua*decay
	}
	if err := s.addUncounted(ctx, z); err != nil {
		return nil, fmt.Errorf("live share: %w", err)
	}
	for _, t := range z {
		t.holder = holder(t.magma, t.aqua, t.holder)
		if t.magma+t.aqua == 0 {
			t.holder = ""
		}
	}
	jp, err := s.JackpotsNow(ctx)
	if err != nil {
		return nil, fmt.Errorf("live share: %w", err)
	}
	return mapShares(weighed(z, jp), jp), nil
}

// Map is the whole of Hoenn: every zone, zones held and map share, weeks (or seasons) won, when the
// next tick is, the season running and the past champions.
func (s *Service) Map(ctx context.Context) (Map, error) {
	z, err := s.zonesNow(ctx, true)
	if err != nil {
		return Map{}, fmt.Errorf("turf map: %w", err)
	}
	last, err := s.zonesNow(ctx, false)
	if err != nil {
		return Map{}, fmt.Errorf("turf map: %w", err)
	}
	out := Map{Held: map[runs.Side]int{runs.Magma: 0, runs.Aqua: 0}, NextTick: NextTick(LastTick(s.Now())).UTC()}
	looks := s.looksNow()
	jp, err := s.JackpotsNow(ctx)
	if err != nil {
		return Map{}, fmt.Errorf("turf map: %w", err)
	}
	ago := map[string]float64{}
	var id string
	var m, a float64
	var h runs.Side
	held := map[string][]runs.Side{} // each zone's holders, newest tick first
	// ponytail: the last 60 ticks; a streak longer than that shows as 60.
	rows, err := s.db.Query(ctx, `SELECT zone, coalesce(holder, '') FROM zone_days
		WHERE tick IN (SELECT at FROM ticks ORDER BY at DESC LIMIT 60) ORDER BY tick DESC`)
	if err != nil {
		return Map{}, fmt.Errorf("turf map: %w", err)
	}
	if _, err := pgx.ForEachRow(rows, []any{&id, &h}, func() error { held[id] = append(held[id], h); return nil }); err != nil {
		return Map{}, fmt.Errorf("turf map: %w", err)
	}
	rows, err = s.db.Query(ctx, `SELECT zone, magma, aqua FROM zone_days
		WHERE tick = (SELECT at FROM ticks ORDER BY at DESC OFFSET 7 LIMIT 1)`)
	if err != nil {
		return Map{}, fmt.Errorf("turf map: %w", err)
	}
	if _, err := pgx.ForEachRow(rows, []any{&id, &m, &a}, func() error { ago[id] = share(m, a); return nil }); err != nil {
		return Map{}, fmt.Errorf("turf map: %w", err)
	}
	for _, zone := range gen3.Zones {
		t := z[zone.ID]
		v := view(zone, t, jp)
		if s.Weather {
			v.Weather = weather(zone.ID, looks[zone.ID])
		}
		c := atCount(*last[zone.ID], *t)
		v.Count = &c
		if t.holder != "" {
			v.Nights = streak(held[zone.ID])
		}
		if sh, ok := ago[zone.ID]; ok {
			v.WeekAgo = &sh
		}
		out.Zones = append(out.Zones, v)
		if t.holder != "" {
			out.Held[t.holder]++
		}
	}
	out.Share = mapShares(weighed(z, jp), jp)
	if out.Live, err = s.LiveShare(ctx); err != nil {
		return Map{}, fmt.Errorf("turf map: %w", err)
	}
	if out.Champions, err = s.Seasons(ctx); err != nil {
		return Map{}, fmt.Errorf("turf map: %w", err)
	}
	if n, from, to := seasonAt(s.Now()); n > 0 {
		out.Season = &SeasonNow{N: n, From: from.UTC(), To: to.UTC()}
		for _, c := range out.Champions {
			switch c.Winner {
			case runs.Magma:
				out.Weeks.Magma++
			case runs.Aqua:
				out.Weeks.Aqua++
			default:
				out.Weeks.Draw++
			}
		}
		return out, nil
	}
	err = s.db.QueryRow(ctx, `SELECT count(*) FILTER (WHERE winner = 'magma'), count(*) FILTER (WHERE winner = 'aqua'),
		count(*) FILTER (WHERE winner IS NULL) FROM weeks`).Scan(&out.Weeks.Magma, &out.Weeks.Aqua, &out.Weeks.Draw)
	if err != nil {
		return Map{}, fmt.Errorf("turf map: %w", err)
	}
	return out, nil
}

// namer looks Pib names up once per call. ponytail: one query per Pib, a batch when lists grow.
func (s *Service) namer(ctx context.Context) func(int64) string {
	seen := map[int64]string{}
	return func(id int64) string {
		if n, ok := seen[id]; ok {
			return n
		}
		p, _ := s.pibs.ByID(ctx, id)
		seen[id] = p.Name
		return p.Name
	}
}

// Zone is one zone's page: its points, the last 14 ticks, this week's top Pibs and its feed.
func (s *Service) Zone(ctx context.Context, id string) (ZonePage, error) {
	zone, ok := zones[id]
	if !ok {
		return ZonePage{}, ErrNoZone
	}
	z, err := s.zonesNow(ctx, true)
	if err != nil {
		return ZonePage{}, fmt.Errorf("zone: %w", err)
	}
	jp, err := s.JackpotsNow(ctx)
	if err != nil {
		return ZonePage{}, fmt.Errorf("zone: %w", err)
	}
	p := ZonePage{Zone: view(zone, z[id], jp), Days: []Day{}, Top: []Top{}, Feed: []Entry{}}
	names := s.namer(ctx)

	var tick time.Time
	var m, a, pts float64
	var h, side runs.Side
	var pib int64
	rows, err := s.db.Query(ctx, "SELECT tick, magma, aqua, coalesce(holder, '') FROM zone_days WHERE zone = $1 ORDER BY tick DESC LIMIT 14", id)
	if err != nil {
		return ZonePage{}, fmt.Errorf("zone: %w", err)
	}
	if _, err := pgx.ForEachRow(rows, []any{&tick, &m, &a, &h}, func() error {
		p.Days = append(p.Days, Day{Tick: tick.UTC(), Share: share(m, a), Holder: sideOrNil(h)})
		return nil
	}); err != nil {
		return ZonePage{}, fmt.Errorf("zone: %w", err)
	}
	slices.Reverse(p.Days)

	// Blackouts are ink for the enemy, not a Pib's own push: they are not in the top.
	rows, err = s.db.Query(ctx, `SELECT pib_id, side, sum(points) FROM turf_points
		WHERE zone = $1 AND at >= $2 AND source <> 'blackout'
		GROUP BY pib_id, side ORDER BY sum(points) DESC LIMIT 10`, id, WeekStart(s.Now()))
	if err != nil {
		return ZonePage{}, fmt.Errorf("zone: %w", err)
	}
	if _, err := pgx.ForEachRow(rows, []any{&pib, &side, &pts}, func() error {
		p.Top = append(p.Top, Top{Pib: pib, Name: names(pib), Side: side, Points: round1(pts)})
		return nil
	}); err != nil {
		return ZonePage{}, fmt.Errorf("zone: %w", err)
	}

	if p.Feed, err = s.Feed(ctx, id, "", 0); err != nil {
		return ZonePage{}, fmt.Errorf("zone: %w", err)
	}
	return p, nil
}

// FeedPage is how many earnings Feed gives at once.
const FeedPage = 50

// Feed is a page of earnings, newest first: in zone, or ("") everywhere by side's Pibs; the latest,
// or those before earning id before. A dark Pib's earnings in side's feed keep no zone (Dark).
func (s *Service) Feed(ctx context.Context, zone string, side runs.Side, before int64) ([]Entry, error) {
	rows, err := s.db.Query(ctx, `SELECT id, zone, pib_id, side, source, points, at FROM turf_points
		WHERE ($1 = '' OR zone = $1) AND ($2 = '' OR side = $2)
			AND ($3 = 0 OR (at, id) < (SELECT at, id FROM turf_points WHERE id = $3))
		ORDER BY at DESC, id DESC LIMIT $4`, zone, string(side), before, FeedPage)
	if err != nil {
		return nil, fmt.Errorf("feed: %w", err)
	}
	out := []Entry{}
	var e Entry
	names := s.namer(ctx)
	dark := map[int64]bool{}
	_, err = pgx.ForEachRow(rows, []any{&e.ID, &e.Zone, &e.Pib, &e.Side, &e.Source, &e.Points, &e.At}, func() error {
		e.Name, e.At = names(e.Pib), e.At.UTC()
		if zone == "" && s.Dark != nil {
			if _, ok := dark[e.Pib]; !ok {
				dark[e.Pib] = s.Dark(ctx, e.Pib)
			}
			if dark[e.Pib] {
				e.Zone = ""
			}
		}
		out = append(out, e)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("feed: %w", err)
	}
	return out, nil
}

// Team is a side's page: its roster, both sides' strength, handicaps and which side is closed.
func (s *Service) Team(ctx context.Context, mine runs.Side) (Team, error) {
	ms, err := s.members(ctx)
	if err != nil {
		return Team{}, fmt.Errorf("team: %w", err)
	}
	st := sum(ms)
	hc, err := s.Handicaps(ctx)
	if err != nil {
		return Team{}, fmt.Errorf("team: %w", err)
	}
	t := Team{Side: mine, Roster: []Member{}, Handicap: hc,
		Strength: map[runs.Side]float64{runs.Magma: round1(st[runs.Magma]), runs.Aqua: round1(st[runs.Aqua])},
		Closed: map[runs.Side]bool{runs.Magma: runs.Closed(st[runs.Magma], st[runs.Aqua]),
			runs.Aqua: runs.Closed(st[runs.Aqua], st[runs.Magma])}}
	for _, m := range ms {
		if m.Side != mine {
			continue
		}
		p, err := s.pibs.ByID(ctx, m.Pib) // ponytail: one query per teammate, a batch when teams grow
		if err != nil {
			return Team{}, fmt.Errorf("team: %w", err)
		}
		t.Roster = append(t.Roster, Member{Pib: m.Pib, Name: p.Name, Picture: p.Picture, Game: m.Game, Strength: round1(m.Strength),
			Active: m.Active, Defector: p.DefectedAt != nil})
	}
	slices.SortFunc(t.Roster, func(a, b Member) int { return cmp.Compare(b.Strength, a.Strength) })

	return t, nil
}
