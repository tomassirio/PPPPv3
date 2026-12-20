// Package turf owns the war over Hoenn: points earned in each zone (a ledger), the daily tick that
// decays them and decides who holds what, and each side's strength and the handicap it sets.
package turf

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/bits"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Earning is points a Pib earned for their own side, for a toast.
type Earning struct {
	Pib      int64
	Zone     string
	ZoneName string
	Points   float64
}

type Service struct {
	db   *pgxpool.Pool
	runs *runs.Service
	pibs *pibs.Service

	Now    func() time.Time                                  // tests set a fixed clock
	ZoneOf func(g gen3.Game, group, num int8) (string, bool) // tests set a fixed zone
	// OnLooks, if set, gets every zone's look after Refresh: zone id -> "magma" or "aqua" for each
	// zone held and not contested at the last tick. It must not block for long.
	OnLooks func(looks map[string]string)
	// Weather turns turf weather's marks on in the map (PPPP_TURF_WEATHER, off: the tint replaced it).
	Weather bool
	// OnFlip, if set, is called after a tick commits, once for every zone a side held before it and
	// does not now: to is the other side, or "" for nobody. Missed ticks run (and flip) in order.
	OnFlip func(ctx context.Context, z gen3.Zone, from, to runs.Side)
	// Clock appends an ev:world event (kind "tick" or "season_reset", at at) and returns once turf
	// has applied it: the dev tools' ticks go the way the clock's do. app wires it.
	Clock func(ctx context.Context, kind string, at time.Time) error
	// Scores gives each Pib's Trainer Score (score.Totals) for their strength. Nil: v2's only.
	Scores func(ctx context.Context) (map[int64]int, error)
	// Dark says whether a Pib went dark (ground.Marks.Dark): the team's feed hides their zones. Nil: nobody.
	Dark func(ctx context.Context, pib int64) bool

	mu      sync.Mutex
	looks   map[string]string // OnLooks' last map
	unknown sync.Map          // maps with no zone, already logged
}

func New(db *pgxpool.Pool, r *runs.Service, p *pibs.Service) *Service {
	return &Service{db: db, runs: r, pibs: p, Now: time.Now, ZoneOf: gen3.ZoneOf}
}

type pay struct {
	source, zone string
	base         float64
	side         runs.Side
	ref          *int64 // trainer id
}

// Earn is Apply in a transaction of its own, timed now, with the run and mode read live (tests, tools).
func (s *Service) Earn(ctx context.Context, runID int64, snap gen3.Snapshot, events []gen3.Event, active bool) (out []Earning, err error) {
	r, mode, err := s.live(ctx, func() (runs.Run, error) { return s.runs.ByID(ctx, runID) })
	if err != nil {
		return nil, fmt.Errorf("earn: %w", err)
	}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) (err error) {
		out, err = s.Apply(ctx, tx, s.Now(), r, mode, snap, events, active)
		return err
	})
	return out, err
}

// live is a run and its Pib's mode, read now (Earn, AwardInvasion: tests and tools).
func (s *Service) live(ctx context.Context, run func() (runs.Run, error)) (runs.Run, string, error) {
	r, err := run()
	if err != nil {
		return r, "", err
	}
	p, err := s.pibs.ByID(ctx, r.PibID)
	return r, p.Mode, err
}

// Apply pays a report of run r (ev:game) in tx, at the report's time now: its events, and presence
// for its active time, with the handicap in force then and the Pib's mode as the report carries it.
// Points past the day's cap are dropped. It returns what the Pib earned for their own side. Reports
// must be applied in order, one at a time (ev:game's turf reader).
func (s *Service) Apply(ctx context.Context, tx pgx.Tx, now time.Time, r runs.Run, mode string, snap gen3.Snapshot, events []gen3.Event, active bool) ([]Earning, error) {
	runID := r.ID
	game := gen3.Game(r.Game)
	here, known := s.ZoneOf(game, snap.MapGroup, snap.MapNum)
	if !known {
		if _, logged := s.unknown.LoadOrStore(fmt.Sprint(game, snap.MapGroup, snap.MapNum), true); !logged {
			slog.Warn("map has no zone", "game", game, "group", snap.MapGroup, "num", snap.MapNum)
		}
	}
	if gen3.Torn(events) { // ev:game has none (app's recorder drops them) but a Pokédex import's
		slog.Warn("report dropped as a torn read", "run", runID, "events", len(events))
		return nil, nil
	}
	// A Pib's badges and top level here move at their accepted reports; rosters and strength read
	// runs (members), so a pick or a switch counts at once.
	if _, err := tx.Exec(ctx, `INSERT INTO turf_pibs (pib_id, run_id, side, game, badges, top_level, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (pib_id) DO UPDATE SET run_id = EXCLUDED.run_id, side = EXCLUDED.side, game = EXCLUDED.game,
			badges = EXCLUDED.badges, top_level = EXCLUDED.top_level, updated_at = EXCLUDED.updated_at
		WHERE (turf_pibs.run_id, turf_pibs.side, turf_pibs.badges, turf_pibs.top_level) IS DISTINCT FROM
			(EXCLUDED.run_id, EXCLUDED.side, EXCLUDED.badges, EXCLUDED.top_level)`,
		r.PibID, r.ID, r.Side, string(r.Game), bits.OnesCount8(snap.Badges), int(snap.TopLevel), now); err != nil {
		return nil, fmt.Errorf("earn: %w", err)
	}

	var pays []pay
	for _, e := range events {
		source, base, toOther, ok := worth(e, gen3.Game(r.Game), r.Side)
		if !ok {
			continue
		}
		zone := here
		if e.Kind == "badge" {
			zone = gen3.BadgeTown(int(num(e.Data["badge"])))
		} else if !known {
			continue
		}
		side := r.Side
		if toOther {
			side = other(side)
		}
		p := pay{source: source, zone: zone, base: base, side: side}
		if e.Kind == "trainer" {
			id := int64(num(e.Data["trainer"]))
			p.ref = &id
		}
		pays = append(pays, p)
	}
	paid, err := present(ctx, tx, runID, now, active)
	if err != nil {
		return nil, fmt.Errorf("earn: %w", err)
	}
	if paid && known {
		pays = append(pays, pay{source: "presence", zone: here, base: presenceBase * float64(snap.TopLevel) / presenceLevel, side: r.Side})
	}
	if len(pays) == 0 {
		return nil, nil
	}

	rate := pibs.Rate(mode, r.ClearedMode)
	var out []Earning
	hc, err := handicapAt(ctx, tx, now)
	if err != nil {
		return nil, fmt.Errorf("earn: %w", err)
	}
	err = pgx.BeginFunc(ctx, tx, func(tx pgx.Tx) error {
		out = nil
		// One Pib at a time: two reports of one Pib (a run switch) must not both read the same presence used.
		// Namespace 3 keeps clear of postgres.go's migration lock (single-int form).
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(3, $1)", int32(r.PibID)); err != nil {
			return err
		}
		usedPresence := map[string]float64{} // zone → presence base points since the tick
		rows, err := tx.Query(ctx, `SELECT zone, sum(base) FROM turf_points
			WHERE pib_id = $1 AND at >= $2 AND source = 'presence' GROUP BY zone`, r.PibID, LastTick(now))
		if err != nil {
			return err
		}
		for rows.Next() {
			var z string
			var b float64
			if err := rows.Scan(&z, &b); err != nil {
				return err
			}
			usedPresence[z] = b
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for _, p := range pays {
			b := p.base
			if p.source == "presence" {
				b = min(b, presenceCap-usedPresence[p.zone])
			}
			if b <= 0 {
				continue
			}
			z := zones[p.zone]
			mult := home(p.side, z.Sea) * hc[p.side] * rate
			pts := round1(b * mult)
			tag, err := tx.Exec(ctx, `INSERT INTO turf_points (pib_id, run_id, side, zone, source, base, multiplier, points, at, ref)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ON CONFLICT (run_id, ref) WHERE source = 'trainer' DO NOTHING`, r.PibID, r.ID, p.side, p.zone, p.source, b, mult, pts, now, p.ref)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 { // a trainer paid already
				continue
			}
			if p.source == "presence" {
				usedPresence[p.zone] += b
			}
			if p.side == r.Side {
				out = append(out, Earning{Pib: r.PibID, Zone: p.zone, ZoneName: z.Name, Points: pts})
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("earn: %w", err)
	}
	return out, nil
}

// AwardInvasion is ApplyInvasion in a transaction of its own, now, with the winner's current run
// and mode read live (tests, tools).
func (s *Service) AwardInvasion(ctx context.Context, winnerPib int64, game gen3.Game, group, num int8, mode string) (e Earning, err error) {
	r, pm, err := s.live(ctx, func() (runs.Run, error) { return s.runs.Current(ctx, winnerPib) })
	if err != nil {
		return Earning{}, fmt.Errorf("award invasion: %w", err)
	}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) (err error) {
		e, err = s.ApplyInvasion(ctx, tx, s.Now(), r, pm, game, group, num, mode)
		return err
	})
	return e, err
}

// ApplyInvasion pays turf points (ev:link's invasion_won) in tx at at to the winner's run r, for their
// side, in the zone where the invasion took place: 10 base points for a live PvP win, 5 for an AI
// ghost win (mode "ai"), × home ground, the handicap in force then and the winner's mode (pibMode).
// Uncapped, as before events.
func (s *Service) ApplyInvasion(ctx context.Context, tx pgx.Tx, at time.Time, r runs.Run, pibMode string, game gen3.Game, group, num int8, mode string) (Earning, error) {
	zoneID, ok := s.ZoneOf(game, group, num)
	if !ok {
		return Earning{}, nil
	}
	base := baseInvasion
	if mode == "ai" {
		base = baseGhost
	}
	z := zones[zoneID]
	hc, err := handicapAt(ctx, tx, at)
	if err != nil {
		return Earning{}, fmt.Errorf("award invasion: %w", err)
	}
	mult := home(r.Side, z.Sea) * hc[r.Side] * pibs.Rate(pibMode, r.ClearedMode)
	pts := round1(base * mult)
	if _, err := tx.Exec(ctx, `INSERT INTO turf_points (pib_id, run_id, side, zone, source, base, multiplier, points, at)
		VALUES ($1, $2, $3, $4, 'invasion', $5, $6, $7, $8)`,
		r.PibID, r.ID, r.Side, zoneID, base, mult, pts, at); err != nil {
		return Earning{}, fmt.Errorf("award invasion: %w", err)
	}
	return Earning{Pib: r.PibID, Zone: zoneID, ZoneName: z.Name, Points: pts}, nil
}

// present adds a report's active time to its run (turf_presence, in tx) and says whether that
// completed 5 active minutes. One report adds at most a minute, so a console that was away (or
// paused: ev:game has no report while nothing changes) does not pay for the gap.
func present(ctx context.Context, tx pgx.Tx, run int64, now time.Time, active bool) (bool, error) {
	var last time.Time
	var secs float64
	err := tx.QueryRow(ctx, "SELECT last, secs FROM turf_presence WHERE run_id = $1", run).Scan(&last, &secs)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}
	if active && !last.IsZero() {
		secs += max(min(now.Sub(last), presenceGap), 0).Seconds()
	}
	paid := secs >= presenceEvery.Seconds()
	if paid {
		secs -= presenceEvery.Seconds()
	}
	_, err = tx.Exec(ctx, `INSERT INTO turf_presence (run_id, last, secs) VALUES ($1, $2, $3)
		ON CONFLICT (run_id) DO UPDATE SET last = EXCLUDED.last, secs = EXCLUDED.secs`, run, now, secs)
	return paid, err
}

// Today is the base points the Pib earned since the last tick.
func (s *Service) Today(ctx context.Context, pib int64) (float64, error) {
	var used float64
	err := s.db.QueryRow(ctx, "SELECT coalesce(sum(base), 0) FROM turf_points WHERE pib_id = $1 AND at >= $2",
		pib, LastTick(s.Now())).Scan(&used)
	return round1(used), err
}

// Share is what pib earned for side in zone since the last tick, since the week's start, and
// during the current season (with a per-source breakdown), plus what all of side earned there.
func (s *Service) Share(ctx context.Context, pib int64, side runs.Side, zone string) (Shares, error) {
	now := s.Now()
	var sh Shares
	err := s.db.QueryRow(ctx, `SELECT coalesce(sum(points) FILTER (WHERE pib_id = $1 AND at >= $4), 0),
			coalesce(sum(points) FILTER (WHERE at >= $4), 0),
			coalesce(sum(points) FILTER (WHERE pib_id = $1), 0), coalesce(sum(points), 0)
		FROM turf_points WHERE zone = $2 AND side = $3 AND at >= $5`, pib, zone, side, LastTick(now), WeekStart(now)).
		Scan(&sh.You, &sh.Side, &sh.WeekYou, &sh.WeekSide)
	if err != nil {
		return sh, err
	}
	sh.You, sh.Side, sh.WeekYou, sh.WeekSide = round1(sh.You), round1(sh.Side), round1(sh.WeekYou), round1(sh.WeekSide)

	var seasonFrom time.Time
	if _, from, _ := seasonAt(now); !from.IsZero() && !now.Before(from) {
		seasonFrom = from
	}
	rows, err := s.db.Query(ctx, `SELECT source, count(*), coalesce(sum(points), 0)
		FROM turf_points
		WHERE pib_id = $1 AND zone = $2 AND side = $3 AND at >= $4
		GROUP BY source
		ORDER BY sum(points) DESC, source`, pib, zone, side, seasonFrom)
	if err != nil {
		return sh, err
	}
	defer rows.Close()
	var total float64
	for rows.Next() {
		var b SourceShare
		if err := rows.Scan(&b.Source, &b.Count, &b.Points); err != nil {
			return sh, err
		}
		total += b.Points
		b.Points = round1(b.Points)
		sh.SeasonBreakdown = append(sh.SeasonBreakdown, b)
	}
	if err := rows.Err(); err != nil {
		return sh, err
	}
	sh.SeasonYou = round1(total)
	return sh, nil
}

// SourceShare is how many times and how many points a Pib earned from one source in a zone.
type SourceShare struct {
	Source string  `json:"source"`
	Count  int     `json:"count"`
	Points float64 `json:"points"`
}

// Shares is a Pib's and their side's points in a zone, today, this week, and this season.
type Shares struct {
	You             float64       `json:"you"`
	Side            float64       `json:"side"`
	WeekYou         float64       `json:"weekYou"`
	WeekSide        float64       `json:"weekSide"`
	SeasonYou       float64       `json:"seasonYou"`
	SeasonBreakdown []SourceShare `json:"seasonBreakdown,omitempty"`
}

// YourWeek is what a Pib did for their side this week: points added, the zones they helped tip to
// it at this week's ticks, and their points per day from the week's start to today.
type YourWeek struct {
	Added  float64   `json:"added"`
	Tipped []string  `json:"tipped"` // zone ids
	Days   []float64 `json:"days"`
}

// Week is pib's week for side. Blackouts are ink for the other side, not theirs: left out.
func (s *Service) Week(ctx context.Context, pib int64, side runs.Side) (YourWeek, error) {
	start := WeekStart(s.Now())
	w := YourWeek{Tipped: []string{}, Days: make([]float64, min(7, int(s.Now().Sub(start)/(24*time.Hour))+1))}
	rows, err := s.db.Query(ctx, `SELECT least(6, floor(extract(epoch FROM at - $3) / 86400))::int, sum(points)
		FROM turf_points WHERE pib_id = $1 AND side = $2 AND at >= $3 AND source <> 'blackout' GROUP BY 1`, pib, side, start)
	if err != nil {
		return w, fmt.Errorf("your week: %w", err)
	}
	var day int
	var pts float64
	if _, err := pgx.ForEachRow(rows, []any{&day, &pts}, func() error {
		if day < len(w.Days) { // an earning stamped ahead of the clock: counted, not drawn
			w.Days[day] = round1(pts)
		}
		w.Added += pts
		return nil
	}); err != nil {
		return w, fmt.Errorf("your week: %w", err)
	}
	w.Added = round1(w.Added)
	// Tipped: a tick this week gave side a zone it did not hold before, and pib's points were in that count.
	rows, err = s.db.Query(ctx, `WITH d AS (SELECT zone, tick, holder, lag(holder) OVER (PARTITION BY zone ORDER BY tick) AS was
			FROM zone_days)
		SELECT DISTINCT zone FROM d WHERE tick >= $3 AND holder = $2 AND was IS DISTINCT FROM $2
			AND EXISTS (SELECT 1 FROM turf_points t WHERE t.pib_id = $1 AND t.zone = d.zone AND t.side = $2 AND t.tick = d.tick)
		ORDER BY zone`, pib, side, start)
	if err != nil {
		return w, fmt.Errorf("your week: %w", err)
	}
	if w.Tipped, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
		return w, fmt.Errorf("your week: %w", err)
	}
	return w, nil
}

// Captures is how many times pib tipped a zone (a tick gave a side a zone it did not hold before,
// with pib's points for that side in its count), all time, and the heaviest such zone's weight.
// ponytail: like Week, "before" is the zone's previous tick row, so the tick after a season's reset
// counts no flip; Night's rule if it matters.
func (s *Service) Captures(ctx context.Context, pib int64) (n, heaviest int, err error) {
	rows, err := s.db.Query(ctx, `WITH d AS (SELECT zone, tick, holder, lag(holder) OVER (PARTITION BY zone ORDER BY tick) AS was
			FROM zone_days)
		SELECT zone, count(*)::int FROM d WHERE holder IS NOT NULL AND was IS DISTINCT FROM holder
			AND EXISTS (SELECT 1 FROM turf_points t WHERE t.pib_id = $1 AND t.zone = d.zone AND t.side = d.holder
				AND t.tick = d.tick AND t.source <> 'blackout')
		GROUP BY zone`, pib)
	if err != nil {
		return 0, 0, fmt.Errorf("captures: %w", err)
	}
	var zone string
	var c int
	_, err = pgx.ForEachRow(rows, []any{&zone, &c}, func() error {
		n, heaviest = n+c, max(heaviest, weight(zone))
		return nil
	})
	if err != nil {
		return 0, 0, fmt.Errorf("captures: %w", err)
	}
	return n, heaviest, nil
}
