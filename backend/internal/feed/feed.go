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
