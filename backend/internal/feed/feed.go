// Package feed keeps what happens in the games: game_events (append-only) and each run's latest
// progress snapshot.
package feed

import (
	"context"
	"encoding/json"
	"errors"
	"math/bits"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

type Progress struct {
	Trainer     string     `json:"trainer"`
	Badges      int        `json:"badges"` // how many
	DexSeen     int        `json:"dexSeen"`
	DexOwned    int        `json:"dexOwned"`
	MapGroup    int        `json:"mapGroup"`
	MapNum      int        `json:"mapNum"`
	PlaySeconds int        `json:"playSeconds"`
	Party       []gen3.Mon `json:"party"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

var ErrNotFound = errors.New("no progress yet")

type Service struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Service { return &Service{db: db} }

// Record stores a run's snapshot and the events that led to it, together.
func (s *Service) Record(ctx context.Context, runID int64, snap gen3.Snapshot, events []gen3.Event) error {
	party, err := json.Marshal(append([]gen3.Mon{}, snap.Party...))
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		for _, e := range events {
			if _, err := tx.Exec(ctx, "INSERT INTO game_events (run_id, kind, payload) VALUES ($1, $2, $3)", runID, e.Kind, e.Data); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `INSERT INTO progress (run_id, trainer, badges, dex_seen, dex_owned, map_group, map_num, play_seconds, party)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (run_id) DO UPDATE SET trainer = EXCLUDED.trainer, badges = EXCLUDED.badges,
				dex_seen = EXCLUDED.dex_seen, dex_owned = EXCLUDED.dex_owned, map_group = EXCLUDED.map_group,
				map_num = EXCLUDED.map_num, play_seconds = EXCLUDED.play_seconds, party = EXCLUDED.party, updated_at = now()`,
			runID, snap.Name, bits.OnesCount8(snap.Badges), snap.DexSeen, snap.DexOwned, snap.MapGroup, snap.MapNum,
			int(snap.PlayHours)*3600+int(snap.PlayMinutes)*60+int(snap.PlaySeconds), party)
		return err
	})
}

// ClearParty empties a run's stored party: its game was power-cycled, and what comes up next (the
// saved game, whose party loads at Continue, or a new game, whose first report comes once the player
// is named) may hold another one or none. The next report fills it again.
func (s *Service) ClearParty(ctx context.Context, runID int64) error {
	_, err := s.db.Exec(ctx, "UPDATE progress SET party = '[]', updated_at = now() WHERE run_id = $1", runID)
	return err
}

func (s *Service) Progress(ctx context.Context, runID int64) (Progress, error) {
	var p Progress
	err := s.db.QueryRow(ctx, `SELECT trainer, badges, dex_seen, dex_owned, map_group, map_num, play_seconds, party, updated_at
		FROM progress WHERE run_id = $1`, runID).
		Scan(&p.Trainer, &p.Badges, &p.DexSeen, &p.DexOwned, &p.MapGroup, &p.MapNum, &p.PlaySeconds, &p.Party, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

// Events lists a run's events, oldest first.
func (s *Service) Events(ctx context.Context, runID int64) ([]gen3.Event, error) {
	rows, err := s.db.Query(ctx, "SELECT kind, payload FROM game_events WHERE run_id = $1 ORDER BY at, id", runID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (gen3.Event, error) {
		var e gen3.Event
		return e, r.Scan(&e.Kind, &e.Data)
	})
}

// Since is a run's events of the given kinds at or after t, oldest first (team watch: today's).
func (s *Service) Since(ctx context.Context, runID int64, t time.Time, kinds ...string) ([]gen3.Event, error) {
	rows, err := s.db.Query(ctx, "SELECT kind, payload FROM game_events WHERE run_id = $1 AND at >= $2 AND kind = ANY($3) ORDER BY at, id",
		runID, t, kinds)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (gen3.Event, error) {
		var e gen3.Event
		return e, r.Scan(&e.Kind, &e.Data)
	})
}

// Played is every run whose player did something at or after t: an event in their game (a catch, a
// badge, a trainer, a level, a new map...). Not the progress row: an idle console refreshes that too.
//
// ponytail: a scan of game_events since t, once a tick; an index on at if it shows.
func (s *Service) Played(ctx context.Context, t time.Time) ([]int64, error) {
	rows, err := s.db.Query(ctx, "SELECT DISTINCT run_id FROM game_events WHERE at >= $1 ORDER BY run_id", t)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

// Count is how many events of kind a run had (achievements: blackouts).
func (s *Service) Count(ctx context.Context, runID int64, kind string) (int, error) {
	var n int
	err := s.db.QueryRow(ctx, "SELECT count(*) FROM game_events WHERE run_id = $1 AND kind = $2", runID, kind).Scan(&n)
	return n, err
}

// Firsts is when a run's game first reported each species seen and caught (its "seen" and "catch"
// events), by National Dex number: the Pokédex's times from before it kept its own.
func (s *Service) Firsts(ctx context.Context, runID int64) (seen, caught map[uint16]time.Time, err error) {
	rows, err := s.db.Query(ctx, `SELECT kind, (payload->>'dex')::int, min(at) FROM game_events
		WHERE run_id = $1 AND kind IN ('seen', 'catch') GROUP BY 1, 2`, runID)
	if err != nil {
		return nil, nil, err
	}
	seen, caught = map[uint16]time.Time{}, map[uint16]time.Time{}
	var kind string
	var dex int
	var at time.Time
	_, err = pgx.ForEachRow(rows, []any{&kind, &dex, &at}, func() error {
		if kind == "seen" {
			seen[uint16(dex)] = at
		} else {
			caught[uint16(dex)] = at
		}
		return nil
	})
	return seen, caught, err
}
