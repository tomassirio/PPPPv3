package turf

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// tally is one zone's points per side and its holder.
type tally struct {
	magma, aqua float64
	holder      runs.Side
}

func (t *tally) add(side runs.Side, points float64) {
	if side == runs.Magma {
		t.magma += points
	} else {
		t.aqua += points
	}
}

// RunDue runs every daily tick that is due, oldest first (the first ever is the latest tick), then
// refreshes the handicap.
func (s *Service) RunDue(ctx context.Context) error {
	now, ran := s.Now(), false
	for {
		var last *time.Time
		if err := s.db.QueryRow(ctx, "SELECT max(at) FROM ticks").Scan(&last); err != nil {
			return fmt.Errorf("tick: %w", err)
		}
		next := LastTick(now)
		if last != nil {
			next = NextTick(*last)
		}
		if next.After(now) {
			break
		}
		if err := s.tick(ctx, next); err != nil {
			return fmt.Errorf("tick %s: %w", next, err)
		}
		ran = true
	}
	if !ran {
		return nil
	}
	if s.OnTick != nil {
		defer s.OnTick(ctx)
	}
	return s.Refresh(ctx)
}

// flip is a zone that changed hands at a tick, for OnFlip.
type flip struct {
	zone     string
	from, to runs.Side
}

// tick decays every zone, adds the ledger rows no tick has counted yet, decides holders and, on
// Sunday, the week. All in one transaction with its ticks row, so it runs once; then OnFlip hears
// of every zone a side lost.
func (s *Service) tick(ctx context.Context, at time.Time) error {
	var flips []flip
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "INSERT INTO ticks (at) VALUES ($1) ON CONFLICT DO NOTHING", at)
		if err != nil || tag.RowsAffected() == 0 {
			return err // already ran
		}
		if _, err := tx.Exec(ctx, "UPDATE turf_points SET tick = $1 WHERE tick IS NULL AND at < $1", at); err != nil {
			return err
		}
		flips, err = settle(ctx, tx, at)
		return err
	})
	if err != nil || s.OnFlip == nil {
		return err
	}
	for _, f := range flips {
		s.OnFlip(ctx, zones[f.zone], f.from, f.to)
	}
	return nil
}

// settle writes tick at's zone_days (the tick before's, decayed, plus the ledger rows at counted;
// nothing of the tick before when that one emptied the map) and, at a season's close, its seasons
// row, or with seasons off, on Sunday, its week; it returns the zones that changed hands.
func settle(ctx context.Context, tx pgx.Tx, at time.Time) ([]flip, error) {
	var flips []flip
	z := map[string]*tally{}
	for _, zone := range gen3.Zones {
		z[zone.ID] = &tally{}
	}
	var id string
	var m, a, p float64
	var h, side runs.Side
	var prev *time.Time
	if err := tx.QueryRow(ctx, "SELECT max(at) FROM ticks WHERE at < $1", at).Scan(&prev); err != nil {
		return nil, err
	}
	if prev != nil && !resets(*prev) { // after a season's close the map starts empty
		rows, err := tx.Query(ctx, "SELECT zone, magma, aqua, coalesce(holder, '') FROM zone_days WHERE tick = $1", *prev)
		if err != nil {
			return nil, err
		}
		if _, err := pgx.ForEachRow(rows, []any{&id, &m, &a, &h}, func() error {
			if t := z[id]; t != nil {
				*t = tally{m * decay, a * decay, h}
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}
	rows, err := tx.Query(ctx, "SELECT zone, side, points FROM turf_points WHERE tick = $1", at)
	if err != nil {
		return nil, err
	}
	if _, err := pgx.ForEachRow(rows, []any{&id, &side, &p}, func() error {
		if t := z[id]; t != nil {
			t.add(side, p)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	held := map[runs.Side]int{}
	for id, t := range z {
		prev := t.holder
		t.holder = holder(t.magma, t.aqua, t.holder)
		if t.magma+t.aqua == 0 {
			t.holder = "" // holder(0, 0, prev) keeps prev: an empty zone is nobody's
		}
		if prev != "" && t.holder != prev {
			flips = append(flips, flip{id, prev, t.holder})
		}
		if t.holder != "" {
			held[t.holder]++
		}
		if _, err := tx.Exec(ctx, "INSERT INTO zone_days (zone, tick, magma, aqua, holder) VALUES ($1, $2, $3, $4, $5)",
			id, at, t.magma, t.aqua, sideOrNil(t.holder)); err != nil {
			return nil, err
		}
	}
	if n := closes(at); n > 0 {
		return flips, closeSeason(ctx, tx, n, at, z)
	}
	if seasons.on || at.In(zone).Weekday() != time.Sunday { // seasons replace the weekly close
		return flips, nil
	}
	var winner runs.Side
	switch {
	case held[runs.Magma] > held[runs.Aqua]:
		winner = runs.Magma
	case held[runs.Aqua] > held[runs.Magma]:
		winner = runs.Aqua
	}
	_, err = tx.Exec(ctx, "INSERT INTO weeks (tick, magma, aqua, winner) VALUES ($1, $2, $3, $4)",
		at, held[runs.Magma], held[runs.Aqua], sideOrNil(winner))
	return flips, err
}

// Rebuild derives every tick's zone_days, weeks and seasons again from the ledger, oldest first (each row
// keeps the tick that counted it), without OnFlip: for dev-seed, whose rows go into past ticks.
func Rebuild(ctx context.Context, tx pgx.Tx) error {
	for _, q := range []string{"DELETE FROM zone_days", "DELETE FROM weeks", "DELETE FROM seasons"} {
		if _, err := tx.Exec(ctx, q); err != nil {
			return fmt.Errorf("rebuild: %w", err)
		}
	}
	rows, err := tx.Query(ctx, "SELECT at FROM ticks ORDER BY at")
	if err != nil {
		return fmt.Errorf("rebuild: %w", err)
	}
	ticks, err := pgx.CollectRows(rows, pgx.RowTo[time.Time])
	if err != nil {
		return fmt.Errorf("rebuild: %w", err)
	}
	for _, at := range ticks {
		if _, err := settle(ctx, tx, at); err != nil {
			return fmt.Errorf("rebuild %s: %w", at, err)
		}
	}
	return nil
}

// sideOrNil is a side as JSON/SQL: null for nobody.
func sideOrNil(s runs.Side) *string {
	if s == "" {
		return nil
	}
	v := string(s)
	return &v
}

// Loop runs due ticks now and then every minute until ctx ends.
func (s *Service) Loop(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		if err := s.RunDue(ctx); err != nil {
			slog.Error("turf tick", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
