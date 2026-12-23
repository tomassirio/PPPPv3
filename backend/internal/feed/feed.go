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
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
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

// Record is Apply in a transaction of its own, timed now (tests, tools).
func (s *Service) Record(ctx context.Context, runID int64, snap gen3.Snapshot, events []gen3.Event) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return s.Apply(ctx, tx, time.Now(), runID, snap, events) })
}

// Apply stores a report (ev:game) in tx: the events that led to the run's snapshot, and the
// snapshot, at the report's time.
func (s *Service) Apply(ctx context.Context, tx pgx.Tx, at time.Time, runID int64, snap gen3.Snapshot, events []gen3.Event) error {
	party, err := json.Marshal(append([]gen3.Mon{}, snap.Party...))
	if err != nil {
		return err
	}
	for _, e := range events {
		if _, err := tx.Exec(ctx, "INSERT INTO game_events (run_id, kind, payload, at) VALUES ($1, $2, $3, $4)", runID, e.Kind, e.Data, at); err != nil {
			return err
		}
	}
	var num, x, y *int16 // indoors: the tile outside stays
	if gen3.Outdoors(snap.MapGroup, snap.MapNum) {
		n := int16(snap.MapNum)
		num, x, y = &n, &snap.X, &snap.Y
	}
	_, err = tx.Exec(ctx, `INSERT INTO progress (run_id, trainer, badges, dex_seen, dex_owned, map_group, map_num, play_seconds, party, updated_at, out_num, out_x, out_y)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (run_id) DO UPDATE SET trainer = EXCLUDED.trainer, badges = EXCLUDED.badges,
			dex_seen = EXCLUDED.dex_seen, dex_owned = EXCLUDED.dex_owned, map_group = EXCLUDED.map_group,
			map_num = EXCLUDED.map_num, play_seconds = EXCLUDED.play_seconds, party = EXCLUDED.party, updated_at = EXCLUDED.updated_at,
			out_num = coalesce(EXCLUDED.out_num, progress.out_num), out_x = coalesce(EXCLUDED.out_x, progress.out_x),
			out_y = coalesce(EXCLUDED.out_y, progress.out_y)`,
		runID, snap.Name, bits.OnesCount8(snap.Badges), snap.DexSeen, snap.DexOwned, snap.MapGroup, snap.MapNum,
		int(snap.PlayHours)*3600+int(snap.PlayMinutes)*60+int(snap.PlaySeconds), party, at, num, x, y)
	return err
}

// ClearParty is Clear in a transaction of its own, timed now (tests).
func (s *Service) ClearParty(ctx context.Context, runID int64) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return s.Clear(ctx, tx, time.Now(), runID) })
}

// Clear empties a run's stored party (ev:game's reset): its game was power-cycled, and what comes up
// next (the saved game, whose party loads at Continue, or a new game, whose first report comes once
// the player is named) may hold another one or none. The next report fills it again.
func (s *Service) Clear(ctx context.Context, tx pgx.Tx, at time.Time, runID int64) error {
	_, err := tx.Exec(ctx, "UPDATE progress SET party = '[]', updated_at = $2 WHERE run_id = $1", runID, at)
	return err
}

// Reset puts feed's tables back to before ev:game (a replay).
func Reset(ctx context.Context, tx pgx.Tx) error {
	for _, t := range []string{"game_events", "progress"} {
		if err := events.Restore(ctx, tx, t, ""); err != nil {
			return err
		}
	}
	return nil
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

// Spot is where a run's game last was: its map, the last tile it stood on outdoors (nil before one), and its
// party.
type Spot struct {
	Group, Num         int8
	OutNum, OutX, OutY *int16
	Party              []gen3.Mon
}

// Spots is every run's Spot, by run.
func (s *Service) Spots(ctx context.Context) (map[int64]Spot, error) {
	rows, err := s.db.Query(ctx, "SELECT run_id, map_group, map_num, out_num, out_x, out_y, party FROM progress")
	if err != nil {
		return nil, err
	}
	out := map[int64]Spot{}
	var run int64
	var p Spot
	_, err = pgx.ForEachRow(rows, []any{&run, &p.Group, &p.Num, &p.OutNum, &p.OutX, &p.OutY, &p.Party}, func() error {
		out[run] = p
		p.Party = nil // the next row's is its own
		return nil
	})
	return out, err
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
