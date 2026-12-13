// Package nuzlocke enforces the Nuzlocke rules of Never Taxi runs: a fainted Pokémon is dead, only an
// area's first wild encounter may be caught (dupe and shiny clauses), every Pokémon wears a
// nickname, a wiped party refills from the PC, and no living Pokémon left is game over. The rules
// (Step) are pure; the Service keeps each run's areas and dead in Postgres and its memory of the
// run's reports in memory. app runs it on every report of a Never Taxi run not yet cleared, and
// does what it says in the game through fleet.
package nuzlocke

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

var (
	ErrBadName  = errors.New("a nickname is 1 to 10 letters, digits, spaces or . , ' ! ? - /")
	ErrSameName = errors.New("give it a name of its own, not its species'")
	ErrNoMon    = errors.New("that Pokémon does not need a name")
)

type Service struct {
	db  *pgxpool.Pool
	Now func() time.Time

	mu    sync.Mutex
	runs  map[int64]*State
	last  map[int64]Result // each run's latest Step: what /play shows
	names map[int64]World
}

func New(db *pgxpool.Pool) *Service {
	return &Service{db: db, Now: time.Now, runs: map[int64]*State{}, last: map[int64]Result{}, names: map[int64]World{}}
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
	st.Areas, st.Gone = areas, gone
	s.runs[run] = st
	return st, nil
}

// Report runs the rules on one report of a Never Taxi run and stores what they found (new areas,
// the dead and the released); invaded: an invasion or live PvP battle is on for the Pib (Step). A
// failed write reloads the stored rows at the next report and forgets this report's new Pokémon, so
// it finds the same again.
func (s *Service) Report(ctx context.Context, run int64, snap gen3.Snapshot, w World, invaded bool) (Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.state(ctx, run)
	if err != nil {
		return Result{}, fmt.Errorf("nuzlocke: %w", err)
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
	if res.Mons == nil { // a Held map's rentals: the run's own Pokémon are the last ones seen
		res.Mons = s.last[run].Mons
	}
	s.last[run], s.names[run] = res, w
	return res, nil
}

// Last is the run's latest Result (the area status and the Pokémon without a name); ok false before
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
	delete(s.names, run)
}

// Name takes the nickname typed for Pokémon k of the run: it must be one of the latest report's
// Pokémon without a name, the name must fit the game (gen3.EncodeName) and not be its species'.
// The name is written into the game at each report until one shows it (app delivers it).
// ponytail: typed names live in memory; a brain restart before the write asks for the name again.
func (s *Service) Name(run int64, k gen3.Key, name string) error {
	b, ok := gen3.EncodeName(name)
	if !ok {
		return ErrBadName
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st, res := s.runs[run], s.last[run]
	if st == nil {
		return ErrNoMon
	}
	for i, u := range res.Unnamed {
		if u.Key != k {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(name), u.Species) {
			return ErrSameName
		}
		st.pending[k] = b
		res.Unnamed = append(res.Unnamed[:i:i], res.Unnamed[i+1:]...)
		if res.Names == nil {
			res.Names = map[gen3.Key][]byte{}
		}
		res.Names[k] = b
		s.last[run] = res
		return nil
	}
	return ErrNoMon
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
