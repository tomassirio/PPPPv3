// Package watch is team watch and the daily spy: who a Pib may watch (their side, and their side's
// spy target of the day), the wall of screens, each side's daily target (spy_targets, picked after
// the tick and announced in team chat) and the last frame of each console (Redis). The streams
// themselves are fleet's (Spectate); app wires the rest.
package watch

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

const (
	playedFor = 72 * time.Hour     // a target played in the last 3 days
	freshFor  = 7 * 24 * time.Hour // and was not a target in the last 7, while anyone else qualifies
)

type Service struct {
	db   *pgxpool.Pool
	rdb  *redis.Client
	runs *runs.Service
	pibs *pibs.Service

	On       bool                                                                    // PPPP_SPY: Pick picks
	Tick     func(ctx context.Context) (time.Time, error)                            // the latest tick (turf.Latest); zero before the first
	Played   func(ctx context.Context, since time.Time) ([]int64, error)             // runs whose game reported since (feed.Played)
	Announce func(ctx context.Context, side runs.Side, pib int64, text string) error // a system line on side's team chat
	Playing  func(pib int64) bool                                                    // the Pib's player has their console open (fleet.Playing)
	Intel    func(ctx context.Context, r runs.Run) (any, error)                      // party, location, today's activity
	Help     func(ctx context.Context, pibs []int64) (map[int64]time.Time, error)    // when each open help request ends (help.OpenMany)
}

func New(db *pgxpool.Pool, rdb *redis.Client, r *runs.Service, p *pibs.Service) *Service {
	return &Service{db: db, rdb: rdb, runs: r, pibs: p}
}

func other(s runs.Side) runs.Side {
	if s == runs.Magma {
		return runs.Aqua
	}
	return runs.Magma
}

var sideName = map[runs.Side]string{runs.Magma: "Magma", runs.Aqua: "Aqua"}

// Pick is Choose for the latest tick, stored in a transaction of its own and told (tests, tools).
func (s *Service) Pick(ctx context.Context) error {
	if !s.On {
		return nil
	}
	day, err := s.Tick(ctx)
	if err != nil || day.IsZero() {
		return err
	}
	ts, err := s.Choose(ctx, day)
	if err != nil {
		return err
	}
	if err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return Apply(ctx, tx, day, ts) }); err != nil {
		return err
	}
	return s.Tell(ctx, ts)
}

// Choose gives each side without one yet a target from the other side for tick day: random among
// the Pibs who played in the 3 days before it, avoiding the 7 days' earlier targets while anyone
// else qualifies; nobody: no target that day. The brain's clock puts them in ev:world's spy.
func (s *Service) Choose(ctx context.Context, day time.Time) (map[runs.Side]int64, error) {
	played, err := s.Played(ctx, day.Add(-playedFor))
	if err != nil {
		return nil, fmt.Errorf("spy: %w", err)
	}
	pool := map[runs.Side][]int64{}
	for _, id := range played { // ponytail: a query per run that played; one join when sides are in the hundreds
		r, err := s.runs.ByID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("spy: %w", err)
		}
		if r.Active {
			pool[r.Side] = append(pool[r.Side], r.PibID)
		}
	}
	out := map[runs.Side]int64{}
	for _, side := range []runs.Side{runs.Magma, runs.Aqua} {
		them := pool[other(side)]
		var picked bool
		if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM spy_targets WHERE day = $1 AND side = $2)", day, side).Scan(&picked); err != nil {
			return nil, fmt.Errorf("spy: %w", err)
		}
		if picked {
			continue
		}
		rows, err := s.db.Query(ctx, "SELECT target_pib FROM spy_targets WHERE side = $1 AND day >= $2 AND day < $3",
			side, day.Add(-freshFor), day)
		if err != nil {
			return nil, fmt.Errorf("spy: %w", err)
		}
		past, err := pgx.CollectRows(rows, pgx.RowTo[int64])
		if err != nil {
			return nil, fmt.Errorf("spy: %w", err)
		}
		if fresh := slices.DeleteFunc(slices.Clone(them), func(p int64) bool { return slices.Contains(past, p) }); len(fresh) > 0 {
			them = fresh
		}
		if len(them) > 0 {
			out[side] = them[rand.IntN(len(them))]
		}
	}
	return out, nil
}

// Apply stores tick day's targets (ev:world's spy) in tx; a side that has one keeps it.
func Apply(ctx context.Context, tx pgx.Tx, day time.Time, targets map[runs.Side]int64) error {
	for _, side := range []runs.Side{runs.Magma, runs.Aqua} {
		if t, ok := targets[side]; ok {
			if _, err := tx.Exec(ctx, "INSERT INTO spy_targets (day, side, target_pib) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING", day, side, t); err != nil {
				return fmt.Errorf("spy: %w", err)
			}
		}
	}
	return nil
}

// Reset puts spy_targets back to before ev:world's first event (a replay).
func Reset(ctx context.Context, tx pgx.Tx) error { return events.Restore(ctx, tx, "spy_targets", "") }

// Tell announces each new target in its side's team chat only (live, after Apply).
func (s *Service) Tell(ctx context.Context, targets map[runs.Side]int64) error {
	for _, side := range []runs.Side{runs.Magma, runs.Aqua} {
		target, ok := targets[side]
		if !ok {
			continue
		}
		p, err := s.pibs.ByID(ctx, target)
		if err != nil {
			return fmt.Errorf("spy: %w", err)
		}
		if err := s.Announce(ctx, side, target, fmt.Sprintf("Today's spy target: %s (%s)", p.Handle, sideName[other(side)])); err != nil {
			return fmt.Errorf("spy: %w", err)
		}
	}
	return nil
}

// Target is side's spy target for the latest tick; ok false: none (no tick, nobody qualified).
func (s *Service) Target(ctx context.Context, side runs.Side) (pib int64, ok bool, err error) {
	day, err := s.Tick(ctx)
	if err != nil || day.IsZero() {
		return 0, false, err
	}
	err = s.db.QueryRow(ctx, "SELECT target_pib FROM spy_targets WHERE day = $1 AND side = $2", day, side).Scan(&pib)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	return pib, err == nil, err
}

// May says whether me may watch pib: a Pib on their side, or their side's target today (spy).
func (s *Service) May(ctx context.Context, me, pib int64) (ok, spy bool, err error) {
	mine, err := s.runs.Current(ctx, me)
	if errors.Is(err, runs.ErrNoRun) {
		return false, false, nil
	}
	if err != nil {
		return false, false, fmt.Errorf("may watch: %w", err)
	}
	theirs, err := s.runs.Current(ctx, pib)
	if errors.Is(err, runs.ErrNoRun) {
		return false, false, nil
	}
	if err != nil {
		return false, false, fmt.Errorf("may watch: %w", err)
	}
	if theirs.Side == mine.Side {
		return true, false, nil
	}
	t, ok, err := s.Target(ctx, mine.Side)
	if err != nil {
		return false, false, fmt.Errorf("may watch: %w", err)
	}
	return ok && t == pib, ok && t == pib, nil
}

// Tile is one screen on the wall.
type Tile struct {
	Pib      int64      `json:"pib"`
	Handle   string     `json:"handle"`
	Side     runs.Side  `json:"side"`
	Game     carts.Game `json:"game"`
	Online   bool       `json:"online"`   // their player has the console open: the stream is live
	LastSeen *time.Time `json:"lastSeen"` // when the last frame was kept; null: none yet
	Spy      bool       `json:"spy"`      // today's spy target
	Help     *time.Time `json:"help"`     // a teammate's open help request: when it ends; null: none (never the spy target's)
}

// Wall is me's teammates (me left out) by id, then their side's spy target of the day, if any.
//
// ponytail: two queries per teammate; one join when a side is in the hundreds.
func (s *Service) Wall(ctx context.Context, me int64) ([]Tile, error) {
	mine, err := s.runs.Current(ctx, me)
	if errors.Is(err, runs.ErrNoRun) {
		return []Tile{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("wall: %w", err)
	}
	mates, err := s.runs.OnSide(ctx, mine.Side)
	if err != nil {
		return nil, fmt.Errorf("wall: %w", err)
	}
	ids := slices.DeleteFunc(mates, func(p int64) bool { return p == me })
	t, spy, err := s.Target(ctx, mine.Side)
	if err != nil {
		return nil, fmt.Errorf("wall: %w", err)
	}
	if spy {
		ids = append(ids, t)
	}
	asks, err := s.Help(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("wall: %w", err)
	}
	out := make([]Tile, 0, len(ids))
	for _, id := range ids {
		p, err := s.pibs.ByID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("wall: %w", err)
		}
		r, err := s.runs.Current(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("wall: %w", err)
		}
		tile := Tile{Pib: id, Handle: p.Handle, Side: r.Side, Game: r.Game, Online: s.Playing(id), Spy: spy && id == t}
		if until, ok := asks[id]; ok && !tile.Spy {
			tile.Help = &until
		}
		if at, err := s.rdb.HGet(ctx, stillKey(id), "at").Int64(); err == nil {
			seen := time.UnixMilli(at)
			tile.LastSeen = &seen
		}
		out = append(out, tile)
	}
	return out, nil
}

func stillKey(pib int64) string { return "watch:still:" + strconv.FormatInt(pib, 10) }

// SaveStill keeps a console's last frame (a PNG) and when it was taken. Redis: rebuildable, the next
// player's exit makes another.
func (s *Service) SaveStill(ctx context.Context, pib int64, png []byte, at time.Time) error {
	if err := s.rdb.HSet(ctx, stillKey(pib), "png", png, "at", at.UnixMilli()).Err(); err != nil {
		return fmt.Errorf("still: %w", err)
	}
	return nil
}

// Still is a Pib's last frame and when it was taken; ok false: none kept.
func (s *Service) Still(ctx context.Context, pib int64) (png []byte, at time.Time, ok bool, err error) {
	v, err := s.rdb.HMGet(ctx, stillKey(pib), "png", "at").Result()
	if err != nil {
		return nil, at, false, fmt.Errorf("still: %w", err)
	}
	b, _ := v[0].(string)
	ms, _ := strconv.ParseInt(fmt.Sprint(v[1]), 10, 64)
	return []byte(b), time.UnixMilli(ms), b != "", nil
}
