package score

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"log/slog"
	"math/bits"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Entry is an achievement (4e): unlocked once its value reaches Goal (1 for a yes/no one). IDs are
// stable (rows keep them); names and hints are copy.
type Entry struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Hint  string `json:"hint"`
	Tier  string `json:"tier"`  // bronze, silver, gold
	Group string `json:"group"` // Journey, Collector, Battler, Turf, Habits
	Goal  int    `json:"goal"`
}

// TierPoints is what unlocking one pays into the Points ledger.
var TierPoints = map[string]int{"bronze": 5, "silver": 15, "gold": 40}

// Entries is every achievement, in the order the trainer card shows them.
// Not retroactive (spec): evolve10 and hatch count the ledger, which started at 4a; whiteout10
// counts the current run's blackouts; notes10 and good10 count only notes still on the map at launch.
var Entries = []Entry{
	{"badge1", "First Badge", "Win a gym badge", "bronze", "Journey", 1},
	{"badge4", "Halfway There", "Win 4 gym badges", "silver", "Journey", 4},
	{"badge8", "Eight Badges", "Win all 8 gym badges", "gold", "Journey", 8},
	{"champion", "Champion", "Enter the Hall of Fame", "gold", "Journey", 1},
	{"natdex", "National Dex", "Get the National Dex", "silver", "Journey", 1},
	{"own50", "Collector", "Own 50 species", "bronze", "Collector", 50},
	{"own100", "Researcher", "Own 100 species", "silver", "Collector", 100},
	{"own200", "Professor", "Own 200 species", "gold", "Collector", 200},
	{"catch100", "Catch 'Em", "Catch 100 Pokémon", "silver", "Collector", 100},
	{"hatch", "First Hatch", "Hatch an egg", "bronze", "Collector", 1},
	{"evolve10", "Evolutionist", "See 10 evolutions", "bronze", "Collector", 10},
	{"shiny", "Shiny!", "Have a shiny in your party or PC", "gold", "Collector", 1},
	{"ribbons10", "Star Performer", "Win 10 contest ribbons", "silver", "Collector", 10},
	{"lv50", "Seasoned", "Raise a Pokémon to Lv 50", "bronze", "Battler", 50},
	{"lv100", "Lv 100", "Raise a Pokémon to Lv 100", "gold", "Battler", 100},
	{"trainers50", "Trainer Slayer", "Beat 50 trainers", "silver", "Battler", 50},
	{"tower21", "Tower Climber", "Win 21 in a row at the Battle Tower", "silver", "Battler", 21},
	{"tower49", "Tower Master", "Win 49 in a row at the Battle Tower", "gold", "Battler", 49},
	{"frontier", "Frontier Brain", "Win a Frontier symbol (Emerald)", "gold", "Battler", 1},
	{"whiteout10", "Whited Out", "Black out 10 times", "bronze", "Battler", 10},
	{"zone1", "Flag Planted", "Tip a zone to your side at the tick", "bronze", "Turf", 1},
	{"zone5x", "High Ground", "Tip a zone of weight 5", "silver", "Turf", 1},
	{"zones10", "Conqueror", "Tip 10 zones to your side", "silver", "Turf", 10},
	{"season", "Season Winner", "Earn a season's prize on the winning side", "gold", "Turf", 1},
	{"grand", "Grand Champion", "Earn a Grand Champion pack", "gold", "Turf", 1},
	{"notes10", "Graffiti", "Leave 10 notes", "bronze", "Habits", 10},
	{"good10", "Wise Words", "Have one note found good by 10 Pibs", "silver", "Habits", 10},
	{"streak7", "Regular", "Claim the daily report 7 days in a row", "silver", "Habits", 7},
	{"streak30", "Devoted", "Claim the daily report 30 days in a row", "gold", "Habits", 30},
}

// Counts is what achievements read from other modules (app wires Service.Counts).
type Counts struct {
	Blackouts int  // the current run's (feed)
	Zones     int  // zones tipped: flipped to the Pib's side at a tick with their points in (turf)
	Heaviest  int  // the heaviest tipped zone's weight (turf)
	Streak    int  // the best daily report streak (report)
	Season    bool // earned a season's prize on the winning side (report)
	Grand     bool // earned a Grand Champion pack (report)
	Notes     int  // notes ever left (ground)
	BestGood  int  // the most Pibs who found one of the Pib's notes good (ground)
	// SeasonTurf is the most turf points earned in one season (turf; a record, full checks only).
	SeasonTurf float64
}

// Achievement is an entry as one Pib has it: Have toward Goal, when they unlocked it (nil: locked)
// and how many Pibs have it.
type Achievement struct {
	Entry
	Have int        `json:"have"`
	At   *time.Time `json:"at"`
	Pibs int        `json:"pibs"`
}

func yes(b bool) int {
	if b {
		return 1
	}
	return 0
}

// SnapHave is each snapshot achievement's value, as achievement_checks keeps it.
func SnapHave(s gen3.Snapshot) map[string]int {
	b, trainers := bits.OnesCount8(s.Badges), 0
	for _, x := range s.Trainers {
		trainers += bits.OnesCount8(x)
	}
	tower := int(max(s.Tower[0], s.Tower[1]))
	return map[string]int{"badge1": b, "badge4": b, "badge8": b, "champion": yes(s.GameClear), "natdex": yes(s.NationalDex),
		"own50": s.DexOwned, "own100": s.DexOwned, "own200": s.DexOwned, "catch100": int(s.Captures),
		"shiny": yes(len(s.Shinies) > 0), "ribbons10": s.Contest,
		// ponytail: the party's top level; a Lv 100 kept in the PC counts once it is back in the party.
		"lv50": int(s.TopLevel), "lv100": int(s.TopLevel), "trainers50": trainers,
		"tower21": tower, "tower49": tower, "frontier": yes(s.Symbols != 0)}
}

// progress is every achievement's value for pib: the snapshot's (snap, or the latest check's when
// nil), the ledger's and the counts (full: with turf and seasons, which only change at the tick):
// counts, the event's, or Counts' read live when nil. tc, if set, replaces the turf values (the
// tick's, from ev:world).
func (s *Service) progress(ctx context.Context, q querier, pib int64, snap *gen3.Snapshot, full bool, counts *Counts, tc *TurfCounts) (map[string]int, Counts, error) {
	have := map[string]int{}
	if snap != nil {
		have = SnapHave(*snap)
	} else if err := q.QueryRow(ctx, "SELECT have FROM achievement_checks WHERE pib_id = $1", pib).Scan(&have); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, Counts{}, err
	}
	var evolved, hatched int
	if err := q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE source = 'evolve'), count(*) FILTER (WHERE source = 'hatch')
		FROM trainer_points WHERE pib_id = $1`, pib).Scan(&evolved, &hatched); err != nil {
		return nil, Counts{}, err
	}
	var c Counts
	if counts != nil {
		c = *counts
	} else if s.Counts != nil {
		var err error
		if c, err = s.Counts(ctx, pib, full); err != nil {
			return nil, c, err
		}
	}
	if tc != nil {
		c.Zones, c.Heaviest, c.SeasonTurf = tc.Zones, tc.Heaviest, tc.SeasonTurf
	}
	have["evolve10"], have["hatch"], have["whiteout10"] = evolved, hatched, c.Blackouts
	have["streak7"], have["streak30"], have["notes10"], have["good10"] = c.Streak, c.Streak, c.Notes, c.BestGood
	if full { // otherwise left out: a check without them unlocks none of them
		have["zone1"], have["zones10"], have["zone5x"] = c.Zones, c.Zones, yes(c.Heaviest >= 5)
		have["season"], have["grand"] = yes(c.Season), yes(c.Grand)
	}
	return have, c, nil
}

// ref is an achievement's ledger ref: its id hashed, stable while the id is (TestRefsDistinct).
func ref(id string) int64 {
	h := fnv.New32a()
	h.Write([]byte(id))
	return int64(h.Sum32())
}

// srcAchievement is the ledger source of an unlock's points.
const srcAchievement = "achievement"

// Achieve unlocks and pays every achievement pib has reached, each once, and sets the records it
// beat. snap is a report's snapshot (nil: a check after the tick or a good, which reuses the latest
// report's). OnUnlock hears of each unlock.
// A Pib without a run has nothing to unlock. A report's check (every 30 s per player) is a handful of
// small queries and writes only when something unlocks or the snapshot's values changed.
func (s *Service) Achieve(ctx context.Context, pib int64, snap *gen3.Snapshot) error {
	r, err := s.runs.Current(ctx, pib)
	if errors.Is(err, runs.ErrNoRun) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("achieve: %w", err)
	}
	w, err := s.WhoOf(ctx, r, snap == nil)
	if err != nil {
		return fmt.Errorf("achieve: %w", err)
	}
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return s.achieve(ctx, tx, w, snap, s.Now(), nil) })
}

// querier is a pool or a transaction.
type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// achieve is Achieve for w's Pib in tx at now (a report's check: its run, time and Who; the tick's:
// tc too).
func (s *Service) achieve(ctx context.Context, tx pgx.Tx, w Who, snap *gen3.Snapshot, now time.Time, tc *TurfCounts) error {
	r := w.Run
	pib := r.PibID
	var got []string
	if err := tx.QueryRow(ctx, "SELECT array(SELECT id FROM achievements WHERE pib_id = $1)", pib).Scan(&got); err != nil {
		return fmt.Errorf("achieve: %w", err)
	}
	have, c, err := s.progress(ctx, tx, pib, snap, snap == nil, &w.Counts, tc)
	if err != nil {
		return fmt.Errorf("achieve: %w", err)
	}
	if err := s.best(ctx, tx, pib, recordValues(have, snap, c, snap == nil), now); err != nil {
		return fmt.Errorf("achieve: %w", err)
	}
	var ids []string
	for _, e := range Entries {
		if have[e.ID] >= e.Goal && !slices.Contains(got, e.ID) {
			ids = append(ids, e.ID)
		}
	}
	if len(ids) == 0 && snap == nil {
		return nil
	}
	rate := pibs.PointsRate(w.Mode, r.ClearedMode)
	var unlocked []Entry
	b := &bonus{pupil: pib, mentors: w.Mentors}
	err = pgx.BeginFunc(ctx, tx, func(tx pgx.Tx) error {
		if len(ids) > 0 {
			// The row is the arbiter: of checks racing, only the one that inserts it pays and announces.
			rows, err := tx.Query(ctx, `INSERT INTO achievements (pib_id, id, unlocked_at) SELECT $1, unnest($2::text[]), $3
				ON CONFLICT DO NOTHING RETURNING id`, pib, ids, now)
			if err != nil {
				return err
			}
			won, err := pgx.CollectRows(rows, pgx.RowTo[string])
			if err != nil {
				return err
			}
			for _, e := range Entries {
				if !slices.Contains(won, e.ID) {
					continue
				}
				var row int64
				err := tx.QueryRow(ctx, `INSERT INTO trainer_points (pib_id, run_id, source, ref, base, points, at)
					VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT DO NOTHING RETURNING id`, pib, r.ID, srcAchievement, ref(e.ID), TierPoints[e.Tier],
					scaled(TierPoints[e.Tier], rate), now).Scan(&row)
				if err == nil {
					err = b.pay(ctx, tx, row, scaled(TierPoints[e.Tier], rate), now)
				}
				if err != nil && !errors.Is(err, pgx.ErrNoRows) {
					return err
				}
				unlocked = append(unlocked, e)
			}
		}
		if snap == nil {
			return nil
		}
		_, err := tx.Exec(ctx, `INSERT INTO achievement_checks (pib_id, have, at) VALUES ($1, $2, $3)
			ON CONFLICT (pib_id) DO UPDATE SET have = EXCLUDED.have, at = EXCLUDED.at
			WHERE achievement_checks.have IS DISTINCT FROM EXCLUDED.have`, pib, SnapHave(*snap), now)
		return err
	})
	if err != nil {
		return fmt.Errorf("achieve: %w", err)
	}
	if len(unlocked) > 0 && s.OnUnlock != nil {
		s.OnUnlock(ctx, pib, unlocked)
	}
	return nil
}

// TurfCounts is a Pib's turf for the tick's achievements, as the tick left it: carried by ev:world's
// ticked so a replay checks what the tick saw.
type TurfCounts struct {
	Zones      int     `json:"zones"`
	Heaviest   int     `json:"heaviest"`
	SeasonTurf float64 `json:"seasonTurf,omitempty"`
}

// Ticked is the tick's achievement check (ev:world's ticked) in tx at at: every Pib with a Trainer
// Score, their turf from turf (nil: Counts' own) and their Who from whos (the run then, the mode,
// mentors and counts; a Pib missing has no run; nil: read live, for a ticked from before events
// carried them). One Pib's failure is logged and does not stop the others'.
func (s *Service) Ticked(ctx context.Context, tx pgx.Tx, at time.Time, turf map[int64]TurfCounts, whos map[int64]Who) error {
	rows, err := tx.Query(ctx, "SELECT DISTINCT pib_id FROM scores ORDER BY pib_id")
	if err != nil {
		return fmt.Errorf("achieve all: %w", err)
	}
	ps, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return fmt.Errorf("achieve all: %w", err)
	}
	for _, p := range ps {
		var tc *TurfCounts
		if turf != nil {
			t := turf[p]
			tc = &t
		}
		err := pgx.BeginFunc(ctx, tx, func(tx pgx.Tx) error {
			w, ok := whos[p]
			if whos == nil {
				r, err := s.runs.Current(ctx, p)
				if errors.Is(err, runs.ErrNoRun) {
					return nil
				}
				if err != nil {
					return err
				}
				if w, err = s.WhoOf(ctx, r, true); err != nil {
					return err
				}
			} else if !ok {
				return nil
			}
			return s.achieve(ctx, tx, w, nil, at, tc)
		})
		if err != nil {
			slog.Error("achievements after the tick", "pib", p, "err", err)
		}
	}
	return nil
}

// AchieveAll is Ticked in a transaction of its own, now, with Counts' turf (tests, tools).
func (s *Service) AchieveAll(ctx context.Context) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return s.Ticked(ctx, tx, s.Now(), nil, nil) })
}

// Achievements is every achievement as pib has it.
func (s *Service) Achievements(ctx context.Context, pib int64) ([]Achievement, error) {
	have, _, err := s.progress(ctx, s.db, pib, nil, true, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("achievements: %w", err)
	}
	at, holders := map[string]time.Time{}, map[string]int{}
	rows, err := s.db.Query(ctx, `SELECT id, count(*), max(unlocked_at) FILTER (WHERE pib_id = $1) FROM achievements GROUP BY id`, pib)
	if err != nil {
		return nil, fmt.Errorf("achievements: %w", err)
	}
	var id string
	var n int
	var when *time.Time
	if _, err := pgx.ForEachRow(rows, []any{&id, &n, &when}, func() error {
		if holders[id] = n; when != nil {
			at[id] = *when
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("achievements: %w", err)
	}
	out := make([]Achievement, 0, len(Entries))
	for _, e := range Entries {
		a := Achievement{Entry: e, Have: min(have[e.ID], e.Goal), Pibs: holders[e.ID]}
		if t, ok := at[e.ID]; ok {
			a.At, a.Have = &t, e.Goal
		}
		out = append(out, a)
	}
	return out, nil
}
