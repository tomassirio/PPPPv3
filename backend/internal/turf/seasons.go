package turf

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Seasons (4d). Set once at start by SetSeasons (PPPP_SEASONS, PPPP_SEASON_START, PPPP_SEASON_TICKS,
// PPPP_SEASON_CYCLE, PPPP_SEASON_NEW_CYCLE); off by default: the old endless war, closed weekly.
// ponytail: package-level like the tick's settings, not safe to change while a Service runs.
var seasons struct {
	on           bool
	open         int // the day (days since 1970 in the tick's zone) whose tick opens Season 1
	ticks, cycle int
	newCycle     bool
}

// SetSeasons turns seasons on or off: Season 1 opens at the tick on start ("2006-01-02"), a season
// is ticks ticks, a cycle is cycle seasons (prizes, then the Grand Champion), and newCycle starts
// over at the first prize after a Grand Champion instead of going on without prizes. Call it after
// SetTick.
func SetSeasons(on bool, start string, ticks, cycle int, newCycle bool) error {
	d, err := time.Parse(time.DateOnly, start)
	if err != nil {
		return fmt.Errorf("PPPP_SEASON_START %q: want YYYY-MM-DD", start)
	}
	if ticks < 1 || cycle < 1 {
		return errors.New("PPPP_SEASON_TICKS and PPPP_SEASON_CYCLE: want 1 or more")
	}
	seasons.on, seasons.open, seasons.ticks, seasons.cycle, seasons.newCycle = on, int(d.Unix()/86400), ticks, cycle, newCycle
	return nil
}

// weights is each zone's base weight in the map share (4d); every zone not listed weighs 1. 82 in
// all. A season's ×10 zones (jackpots) weigh JackpotWeight instead.
var weights = map[string]int{
	"ever-grande": 5, "sootopolis": 5,
	"rustboro": 3, "dewford": 3, "mauville": 3, "lavaridge": 3, "petalburg": 3, "fortree": 3, "mossdeep": 3,
	"littleroot": 2, "oldale": 2, "slateport": 2, "verdanturf": 2, "fallarbor": 2, "lilycove": 2, "pacifidlog": 2,
	"route-112": 2, "route-121": 2, "route-131": 2, // Mt. Chimney, the Safari Zone, Sky Pillar
}

func weight(zone string) int {
	if w, ok := weights[zone]; ok {
		return w
	}
	return 1
}

// mapWeight is every zone's base weight added up.
var mapWeight = func() (n int) {
	for id := range zones {
		n += weight(id)
	}
	return
}()

// JackpotWeight is a ×10 zone's weight in its season's map share, whatever its base weight.
const JackpotWeight = 10

// jackpotCount is how many ×10 zones each season gets (PPPP_SEASON_JACKPOTS; SetJackpots).
// ponytail: package-level like the tick's settings.
var jackpotCount = 2

// SetJackpots sets how many zones each new season makes ×10 (0 none, at most 5).
func SetJackpots(n int) error {
	if n < 0 || n > 5 {
		return fmt.Errorf("PPPP_SEASON_JACKPOTS %d: want 0 to 5", n)
	}
	jackpotCount = n
	return nil
}

// weightIn is zone's weight in a season whose ×10 zones are jp.
func weightIn(zone string, jp []string) int {
	if slices.Contains(jp, zone) {
		return JackpotWeight
	}
	return weight(zone)
}

// totalWeight is every zone's weight in a season whose ×10 zones are jp: the map share's whole.
func totalWeight(jp []string) int {
	n := mapWeight
	for _, z := range jp {
		if _, ok := zones[z]; ok {
			n += JackpotWeight - weight(z)
		}
	}
	return n
}

// mapShares is each side's map share (0–1, to 3 places) from the zone weight each holds, in a season
// whose ×10 zones are jp.
func mapShares(held map[runs.Side]int, jp []string) map[runs.Side]float64 {
	all := float64(totalWeight(jp))
	f := func(w int) float64 { return math.Round(float64(w)/all*1000) / 1000 }
	return map[runs.Side]float64{runs.Magma: f(held[runs.Magma]), runs.Aqua: f(held[runs.Aqua])}
}

// weighed is the zone weight each side holds in z, in a season whose ×10 zones are jp.
func weighed(z map[string]*tally, jp []string) map[runs.Side]int {
	held := map[runs.Side]int{}
	for id, t := range z {
		if t.holder != "" {
			held[t.holder] += weightIn(id, jp)
		}
	}
	return held
}

// jackpotsOf is the ×10 zones stored on the tick at (the season it opened); none for any other.
func jackpotsOf(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, at time.Time) ([]string, error) {
	var jp []string
	err := q.QueryRow(ctx, "SELECT jackpots FROM ticks WHERE at = $1", at).Scan(&jp)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return jp, err
}

// JackpotsNow is the running season's ×10 zones; none with seasons off or before it opened.
func (s *Service) JackpotsNow(ctx context.Context) ([]string, error) {
	if !seasons.on {
		return nil, nil
	}
	_, from, _ := seasonAt(s.Now())
	jp, err := jackpotsOf(ctx, s.db, from)
	if err != nil {
		return nil, fmt.Errorf("jackpots: %w", err)
	}
	return jp, nil
}

// PickJackpots is season n's ×10 zones, picked by the brain's clock when it appends the tick that
// opens the season (ev:world keeps them: replay never picks again). The pool: zones at least half of
// the active Pibs (points on activeDays of the last activeWindow days) have earned a point in, ever;
// with fewer than jackpotCount there, every zone without story weather. A shuffle seeded with n
// picks them; they come back in gen3.Zones order.
func (s *Service) PickJackpots(ctx context.Context, n int) ([]string, error) {
	if jackpotCount == 0 {
		return nil, nil
	}
	rows, err := s.db.Query(ctx, `WITH active AS (
			SELECT pib_id FROM turf_points WHERE at > $1 GROUP BY pib_id
			HAVING count(DISTINCT (at AT TIME ZONE $2)::date) >= $3)
		SELECT zone, count(DISTINCT pib_id) * 2 >= (SELECT count(*) FROM active)
		FROM turf_points WHERE pib_id IN (SELECT pib_id FROM active) GROUP BY zone`,
		s.Now().Add(-activeWindow*24*time.Hour), Zone(), activeDays)
	if err != nil {
		return nil, fmt.Errorf("pick jackpots: %w", err)
	}
	reached := map[string]bool{}
	var zone string
	var half bool
	if _, err := pgx.ForEachRow(rows, []any{&zone, &half}, func() error { reached[zone] = half; return nil }); err != nil {
		return nil, fmt.Errorf("pick jackpots: %w", err)
	}
	return pickJackpots(n, reached), nil
}

// pickJackpots is PickJackpots' choice from the zones reached (true: by at least half the active Pibs).
func pickJackpots(n int, reached map[string]bool) []string {
	var pool, rest []string
	for _, z := range gen3.Zones {
		if reached[z.ID] {
			pool = append(pool, z.ID)
		}
		if !gen3.StoryWeather(z.ID) {
			rest = append(rest, z.ID)
		}
	}
	if len(pool) < jackpotCount {
		pool = rest
	}
	r := rand.New(rand.NewPCG(uint64(n), 0x5EA50))
	var out []string
	for _, i := range r.Perm(len(pool))[:jackpotCount] {
		out = append(out, pool[i])
	}
	slices.SortFunc(out, func(a, b string) int { return cmp.Compare(zoneIndex[a], zoneIndex[b]) })
	return out
}

// zoneIndex is each zone's place in gen3.Zones.
var zoneIndex = func() map[string]int {
	m := map[string]int{}
	for i, z := range gen3.Zones {
		m[z.ID] = i
	}
	return m
}()

// dayOf is t's date in the tick's zone as days since 1970: whole days between ticks, DST or not.
func dayOf(t time.Time) int {
	y, m, d := t.In(zone).Date()
	return int(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400)
}

// bound is the tick that closes season n; bound(0) opens Season 1.
func bound(n int) time.Time {
	d := time.Unix(int64(seasons.open+n*seasons.ticks)*86400, 0).UTC()
	return tickAt(d.Year(), d.Month(), d.Day())
}

// resets says whether tick t empties the map: the tick that opens Season 1 and every season's close.
func resets(t time.Time) bool {
	d := dayOf(t) - seasons.open
	return seasons.on && d >= 0 && d%seasons.ticks == 0
}

// closes is the season tick t closes; 0 for none.
func closes(t time.Time) int {
	if !resets(t) {
		return 0
	}
	return (dayOf(t) - seasons.open) / seasons.ticks
}

// seasonAt is the season running at now (Season 1 before it opens) and the ticks that open and close
// it; 0 with seasons off.
func seasonAt(now time.Time) (n int, from, to time.Time) {
	if !seasons.on {
		return 0, time.Time{}, time.Time{}
	}
	n = max(0, dayOf(LastTick(now))-seasons.open)/seasons.ticks + 1
	return n, bound(n - 1), bound(n)
}

// cycleOf is season n's cycle and its place in it, 1 to PPPP_SEASON_CYCLE.
func cycleOf(n int) (cycle, pos int) { return (n-1)/seasons.cycle + 1, (n-1)%seasons.cycle + 1 }

// prized says whether season n pays prizes: the first cycle's seasons, and every cycle's with
// PPPP_SEASON_NEW_CYCLE.
func prized(n int) bool { return seasons.newCycle || n <= seasons.cycle }

// Season is a closed season.
type Season struct {
	N         int                   `json:"n"`
	Cycle     int                   `json:"cycle"`
	Pos       int                   `json:"pos"`
	From      time.Time             `json:"from"` // the tick that opened it: points counted after it are its
	To        time.Time             `json:"to"`   // the tick that closed it
	Share     map[runs.Side]float64 `json:"share"`
	Winner    runs.Side             `json:"winner"`              // "" a draw
	Grand     string                `json:"grand"`               // at a cycle's last season: its Grand Champion, "magma", "aqua" or "both"
	Prized    bool                  `json:"prized"`              // it pays prizes (and a Grand Champion's packs)
	NextCycle bool                  `json:"nextCycle,omitempty"` // PPPP_SEASON_NEW_CYCLE: whether seasons beyond this cycle are enabled
	// CycleFrom is the tick that opened its cycle's first season.
	CycleFrom time.Time `json:"-"`
}

// SeasonNow is the season running, for the banner: its number and when it opens and closes.
type SeasonNow struct {
	N    int       `json:"n"`
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

// SeasonStatus describes the season running at a specific tick (for daily report Day 1 teasers).
type SeasonStatus struct {
	N         int
	Pos       int
	Day       int // 1-based tick within the season (1 = opening day)
	TotalDays int
	From, To  time.Time
	Prized    bool
}

// SeasonAt returns the season running at tick at (ok false when seasons are off or before Season 1).
func SeasonAt(at time.Time) (SeasonStatus, bool) {
	if !seasons.on {
		return SeasonStatus{}, false
	}
	d := dayOf(at) - seasons.open
	if d < 0 {
		return SeasonStatus{}, false
	}
	n := d/seasons.ticks + 1
	if !seasons.newCycle && n > seasons.cycle {
		return SeasonStatus{}, false
	}
	_, pos := cycleOf(n)
	return SeasonStatus{
		N:         n,
		Pos:       pos,
		Day:       d%seasons.ticks + 1,
		TotalDays: seasons.ticks,
		From:      bound(n - 1).UTC(),
		To:        bound(n).UTC(),
		Prized:    prized(n),
	}, true
}

// AdvanceTick (dev tools) forces the next daily tick to run right now, even if it is in the future,
// so admins/devs can step day-by-day through a season and inspect every daily & finale report. It
// goes through the brain's clock (Clock: ev:world, as every tick).
func (s *Service) AdvanceTick(ctx context.Context) (time.Time, error) {
	var last *time.Time
	if err := s.db.QueryRow(ctx, "SELECT max(at) FROM ticks").Scan(&last); err != nil {
		return time.Time{}, fmt.Errorf("advance tick: %w", err)
	}
	var next time.Time
	if last != nil {
		next = NextTick(*last)
	} else if seasons.on {
		next = bound(0)
	} else {
		next = LastTick(s.Now())
	}
	if err := s.Clock(ctx, "tick", next); err != nil {
		return time.Time{}, fmt.Errorf("advance tick %s: %w", next, err)
	}
	return next.UTC(), nil
}

// ResetSeason (dev tools) clears ticks, zone_days and seasons (ev:world's season_reset; the report's
// reader clears the daily claims and pack picks with them), then runs Season 1's opening tick so
// devs can walk through Day 1 -> Daily -> Finale from a clean slate.
func (s *Service) ResetSeason(ctx context.Context) (time.Time, error) {
	if err := s.Clock(ctx, "season_reset", s.Now()); err != nil {
		return time.Time{}, fmt.Errorf("reset season: %w", err)
	}
	return s.AdvanceTick(ctx)
}

// closeSeason writes season n's row at its closing tick at, from the zones as the tick left them:
// map shares, the winner (the larger share; equal is a draw) and, at a prized cycle's last season,
// the Grand Champion (the side that won most of its seasons; equal is both).
func closeSeason(ctx context.Context, tx pgx.Tx, n int, at time.Time, z map[string]*tally) error {
	jp, err := jackpotsOf(ctx, tx, bound(n-1))
	if err != nil {
		return err
	}
	held := weighed(z, jp)
	var winner runs.Side
	switch {
	case held[runs.Magma] > held[runs.Aqua]:
		winner = runs.Magma
	case held[runs.Aqua] > held[runs.Magma]:
		winner = runs.Aqua
	}
	cycle, pos := cycleOf(n)
	var grand *string
	if pos == seasons.cycle && prized(n) {
		won := map[runs.Side]int{}
		if winner != "" {
			won[winner]++
		}
		var side runs.Side
		var count int
		rows, err := tx.Query(ctx, "SELECT winner, count(*) FROM seasons WHERE n > $1 AND n < $2 AND winner IS NOT NULL GROUP BY winner", n-pos, n)
		if err != nil {
			return err
		}
		if _, err := pgx.ForEachRow(rows, []any{&side, &count}, func() error { won[side] += count; return nil }); err != nil {
			return err
		}
		g := "both"
		switch {
		case won[runs.Magma] > won[runs.Aqua]:
			g = string(runs.Magma)
		case won[runs.Aqua] > won[runs.Magma]:
			g = string(runs.Aqua)
		}
		grand = &g
	}
	sh := mapShares(held, jp)
	_, err = tx.Exec(ctx, `INSERT INTO seasons (n, cycle, pos, first_tick, last_tick, magma_share, aqua_share, winner, grand)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) ON CONFLICT (n) DO NOTHING`,
		n, cycle, pos, bound(n-1), at, sh[runs.Magma], sh[runs.Aqua], sideOrNil(winner), grand)
	return err
}

// Seasons is every closed season, the latest first.
func (s *Service) Seasons(ctx context.Context) ([]Season, error) {
	rows, err := s.db.Query(ctx, `SELECT n, cycle, pos, first_tick, last_tick, magma_share, aqua_share, coalesce(winner, ''), coalesce(grand, '')
		FROM seasons ORDER BY n DESC`)
	if err != nil {
		return nil, fmt.Errorf("seasons: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Season, error) {
		var x Season
		var m, a float64
		err := row.Scan(&x.N, &x.Cycle, &x.Pos, &x.From, &x.To, &m, &a, &x.Winner, &x.Grand)
		x.From, x.To = x.From.UTC(), x.To.UTC()
		x.Share = map[runs.Side]float64{runs.Magma: m, runs.Aqua: a}
		x.Prized, x.NextCycle, x.CycleFrom = prized(x.N), seasons.newCycle, bound(x.N-x.Pos).UTC()
		return x, err
	})
	if err != nil {
		return nil, fmt.Errorf("seasons: %w", err)
	}
	return out, nil
}

// Earned is pib's turf points counted at the ticks after from up to to, and the side they went to
// (the one with more): blackouts are the other side's ink, not the Pib's.
func (s *Service) Earned(ctx context.Context, pib int64, from, to time.Time) (runs.Side, float64, error) {
	var side runs.Side
	var pts float64
	err := s.db.QueryRow(ctx, `SELECT side, sum(points) FROM turf_points
		WHERE pib_id = $1 AND tick > $2 AND tick <= $3 AND source <> 'blackout' GROUP BY side ORDER BY 2 DESC LIMIT 1`, pib, from, to).
		Scan(&side, &pts)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", 0, nil
	}
	if err != nil {
		return "", 0, fmt.Errorf("earned: %w", err)
	}
	return side, round1(pts), nil
}

// MVPs is each side's Pib with the most turf points counted at the ticks after from up to to.
func (s *Service) MVPs(ctx context.Context, from, to time.Time) (map[runs.Side]*Top, error) {
	p, err := s.Podium(ctx, from, to, 1)
	if err != nil {
		return nil, fmt.Errorf("mvps: %w", err)
	}
	out := map[runs.Side]*Top{}
	for side, ts := range p {
		out[side] = &ts[0]
	}
	return out, nil
}

// Podium is each side's n Pibs with the most turf points counted at the ticks after from up to to,
// the most first (ties to the lower id).
func (s *Service) Podium(ctx context.Context, from, to time.Time, n int) (map[runs.Side][]Top, error) {
	out := map[runs.Side][]Top{}
	names := s.namer(ctx)
	var side runs.Side
	var who int64
	var pts float64
	rows, err := s.db.Query(ctx, `SELECT side, pib_id, pts FROM (SELECT side, pib_id, sum(points) AS pts,
			row_number() OVER (PARTITION BY side ORDER BY sum(points) DESC, pib_id) AS k
		FROM turf_points WHERE tick > $1 AND tick <= $2 AND source <> 'blackout' GROUP BY side, pib_id) x
		WHERE k <= $3 ORDER BY side, k`, from, to, n)
	if err != nil {
		return nil, fmt.Errorf("podium: %w", err)
	}
	_, err = pgx.ForEachRow(rows, []any{&side, &who, &pts}, func() error {
		out[side] = append(out[side], Top{Pib: who, Name: names(who), Side: side, Points: round1(pts)})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("podium: %w", err)
	}
	return out, nil
}

// SeasonBest is the most turf points pib earned in one season, the running one too (a record).
// ponytail: with seasons off the whole war is one season; weeks if seasons are ever off for long.
func (s *Service) SeasonBest(ctx context.Context, pib int64) (float64, error) {
	rows, err := s.db.Query(ctx, `SELECT tick, sum(points) FROM turf_points
		WHERE pib_id = $1 AND tick IS NOT NULL AND source <> 'blackout' GROUP BY tick`, pib)
	if err != nil {
		return 0, fmt.Errorf("season best: %w", err)
	}
	per := map[int]float64{}
	var tick time.Time
	var pts float64
	if _, err := pgx.ForEachRow(rows, []any{&tick, &pts}, func() error { per[seasonOf(tick)] += pts; return nil }); err != nil {
		return 0, fmt.Errorf("season best: %w", err)
	}
	best := 0.0
	for _, v := range per {
		best = max(best, v)
	}
	return round1(best), nil
}

// seasonOf is the season whose points tick t counts: n with bound(n-1) < t <= bound(n); 0 before
// Season 1 opens, and always with seasons off.
func seasonOf(t time.Time) int {
	d := dayOf(t) - seasons.open
	if !seasons.on || d <= 0 {
		return 0
	}
	return (d + seasons.ticks - 1) / seasons.ticks
}
