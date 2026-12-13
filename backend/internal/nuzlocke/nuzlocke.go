// Package nuzlocke enforces the Nuzlocke rules of Never Taxi runs: a fainted Pokémon is dead, only an
// area's first wild encounter may be caught (dupe and shiny clauses), every Pokémon wears a
// nickname, a wiped party refills from the PC, and no living Pokémon left is game over. The rules
// (Step) are pure; the Service keeps each run's areas and dead in Postgres and its memory of the
// run's reports in memory. app runs it on every report of a Never Taxi run not yet cleared, and
// does what it says in the game through fleet.
package nuzlocke

import (
	"context"
	"fmt"
	"maps"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

type Service struct {
	db  *pgxpool.Pool
	Now func() time.Time

	mu   sync.Mutex
	runs map[int64]*State
	last map[int64]Result // each run's latest Step: what /play shows
}

func New(db *pgxpool.Pool) *Service {
	return &Service{db: db, Now: time.Now, runs: map[int64]*State{}, last: map[int64]Result{}}
}

// state is the run's State, its stored rows loaded from Postgres on first use and again after a
// failed write (Areas nil); the memory of the reports (known Pokémon, the last foe, the link window,
// the spared) stays. s.mu held.
func (s *Service) state(ctx context.Context, run int64) (*State, error) {
	st := s.runs[run]
	if st != nil && st.Areas != nil {
		return st, nil
	}
	if st == nil {
		st = NewState()
	}
	areas, gone := map[uint8]Area{}, map[gen3.Key]Grave{}
	rows, err := s.Areas(ctx, run)
	if err != nil {
		return nil, err
	}
	for _, a := range rows {
		areas[a.ID] = a
	}
	graves, err := s.graves(ctx, run, "")
	if err != nil {
		return nil, err
	}
	for _, g := range graves {
		gone[g.Key] = g
	}
	var trainer int64
	if err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM nuzlocke_balls WHERE run_id = $1),
		COALESCE((SELECT otid FROM nuzlocke_trainer WHERE run_id = $1), 0)`, run).Scan(&st.Balls, &trainer); err != nil {
		return nil, err
	}
	st.Trainer = uint32(trainer)
	st.Areas, st.Gone = areas, gone
	s.runs[run] = st
	return st, nil
}

// Report runs the rules on one report of a Never Taxi run and stores what they found (new areas,
// the dead and the released); invaded: an invasion or live PvP battle is on for the Pib (Step). A
// failed write reloads the stored rows at the next report and forgets this report's new Pokémon, so
// it finds the same again.
//
// A trainer other than the run's (gen3.Snapshot.OTID; 0 through the intro) is a new game in the
// cartridge: the run's Nuzlocke starts over (its areas, dead, Poké Ball and memory go; Result.NewGame).
// The run, its mode and turf stay.
func (s *Service) Report(ctx context.Context, run int64, snap gen3.Snapshot, w World, invaded bool) (Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.state(ctx, run)
	if err != nil {
		return Result{}, fmt.Errorf("nuzlocke: %w", err)
	}
	newGame := false
	if snap.OTID != 0 && snap.OTID != st.Trainer {
		newGame = st.Trainer != 0
		err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
			if newGame {
				for _, t := range []string{"nuzlocke_areas", "nuzlocke_dead", "nuzlocke_balls"} {
					if _, err := tx.Exec(ctx, "DELETE FROM "+t+" WHERE run_id = $1", run); err != nil {
						return err
					}
				}
			}
			_, err := tx.Exec(ctx, `INSERT INTO nuzlocke_trainer (run_id, otid) VALUES ($1, $2)
				ON CONFLICT (run_id) DO UPDATE SET otid = excluded.otid`, run, int64(snap.OTID))
			return err
		})
		if err != nil {
			return Result{}, fmt.Errorf("nuzlocke: new game: %w", err)
		}
		if newGame {
			st = NewState()
			s.runs[run] = st
			delete(s.last, run)
		}
		st.Trainer = snap.OTID
	}
	known := maps.Clone(st.known)
	res := Step(st, snap, w, s.Now(), invaded)
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		for _, a := range res.Areas {
			var pid, otid *int64
			if a.Caught != nil {
				p, o := int64(a.Caught.PID), int64(a.Caught.OTID)
				pid, otid = &p, &o
			}
			if _, err := tx.Exec(ctx, `INSERT INTO nuzlocke_areas (run_id, area, species, caught_pid, caught_otid, at) VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (run_id, area) DO UPDATE SET caught_pid = excluded.caught_pid, caught_otid = excluded.caught_otid`,
				run, a.ID, a.Species, pid, otid, a.At); err != nil {
				return err
			}
		}
		if res.Balls {
			if _, err := tx.Exec(ctx, "INSERT INTO nuzlocke_balls (run_id, at) VALUES ($1, $2) ON CONFLICT DO NOTHING", run, s.Now()); err != nil {
				return err
			}
		}
		for _, g := range res.Graves {
			if _, err := tx.Exec(ctx, `INSERT INTO nuzlocke_dead (run_id, personality, otid, cause, nickname, species, species_name, level, area, at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ON CONFLICT DO NOTHING`,
				run, int64(g.Key.PID), int64(g.Key.OTID), g.Cause, g.Nick, g.Species, g.Name, g.Level, g.Area, g.At); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		st.Areas, st.known = nil, known
		return Result{}, fmt.Errorf("nuzlocke: %w", err)
	}
	if res.Mons == nil { // a Held map's rentals or no party yet: the run's own Pokémon are the last ones seen
		res.Mons = s.last[run].Mons
	}
	res.NewGame = newGame
	s.last[run] = res
	return res, nil
}

// Last is the run's latest Result (the area status, the living Pokémon); ok false before
// its first report since the brain started.
func (s *Service) Last(run int64) (Result, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.last[run]
	return r, ok
}

// Forget drops the run's memory (it ended).
func (s *Service) Forget(run int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.runs, run)
	delete(s.last, run)
}

// Areas is the run's areas with an encounter.
func (s *Service) Areas(ctx context.Context, run int64) ([]Area, error) {
	rows, err := s.db.Query(ctx, "SELECT area, species, caught_pid, caught_otid, at FROM nuzlocke_areas WHERE run_id = $1 ORDER BY area", run)
	if err != nil {
		return nil, err
	}
	var out []Area
	var a Area
	var pid, otid *int64
	_, err = pgx.ForEachRow(rows, []any{&a.ID, &a.Species, &pid, &otid, &a.At}, func() error {
		a.Caught = nil
		if pid != nil && otid != nil {
			a.Caught = &gen3.Key{PID: uint32(*pid), OTID: uint32(*otid)}
		}
		out = append(out, a)
		return nil
	})
	return out, err
}

// Graveyard is the run's fainted Pokémon, the latest first.
func (s *Service) Graveyard(ctx context.Context, run int64) ([]Grave, error) {
	return s.graves(ctx, run, "fainted")
}

// graves is the run's rows of cause ("": both), the latest first.
func (s *Service) graves(ctx context.Context, run int64, cause string) ([]Grave, error) {
	rows, err := s.db.Query(ctx, `SELECT personality, otid, cause, nickname, species, species_name, level, area, at FROM nuzlocke_dead
		WHERE run_id = $1 AND ($2 = '' OR cause = $2) ORDER BY at DESC, personality`, run, cause)
	if err != nil {
		return nil, err
	}
	out := []Grave{}
	var pid, otid int64
	var g Grave
	_, err = pgx.ForEachRow(rows, []any{&pid, &otid, &g.Cause, &g.Nick, &g.Species, &g.Name, &g.Level, &g.Area, &g.At}, func() error {
		g.Key = gen3.Key{PID: uint32(pid), OTID: uint32(otid)}
		out = append(out, g)
		return nil
	})
	return out, err
}
