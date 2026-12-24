package mentor

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
)

// The mentor reader (docs/superpowers/specs/2026-12-14-events-design.md): ev:player's picks, drops and
// gifts sent; ev:delivery's gifts written into the pupils' games; ev:game's progress_reset (an admin's
// Start over).

// pairPicked is mentor_picked's data: the pair's runs and the pupil's live mentors when the handler
// checked them (whether a pair still holds reads runs and Pibs: not the reader's).
type pairPicked struct {
	Pupil     int64   `json:"pupil"`
	MentorRun int64   `json:"mentorRun"`
	PupilRun  int64   `json:"pupilRun"`
	Live      []int64 `json:"live"`
}

// giftSent is mentor_gift's data: its id (reserved: ev:delivery names it) and the week it counts in.
type giftSent struct {
	ID    int64     `json:"id"`
	Pupil int64     `json:"pupil"`
	Gift  string    `json:"gift"`
	Item  uint16    `json:"item"`
	Qty   uint16    `json:"qty"`
	Week  time.Time `json:"week"`
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// countOthers is the pupil's mentors other than mentor: the live ones and any picked since at.
func countOthers(ctx context.Context, q querier, mentor int64, d pairPicked, at time.Time) (n int, err error) {
	err = q.QueryRow(ctx, `SELECT count(*) FROM mentors WHERE pupil_id = $1 AND mentor_id <> $2
		AND (mentor_id = ANY($3) OR picked_at >= $4)`, d.Pupil, mentor, d.Live, at).Scan(&n)
	return n, err
}

// allowance is the gifts mentor sent in d's week, and whether d's gift is a once-only one they sent
// the pupil already.
func allowance(ctx context.Context, q querier, mentor int64, d giftSent) (n int, once bool, err error) {
	g, _ := giftOf(d.Gift)
	err = q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE sent_at >= $2),
		$5 AND count(*) FILTER (WHERE pupil_id = $3 AND gift = $4) > 0 FROM mentor_gifts WHERE mentor_id = $1`,
		mentor, d.Week, d.Pupil, d.Gift, g.Once).Scan(&n, &once)
	return n, once, err
}

// Apply is the mentor reader's handler: e changes the tables in tx, at e.At. The rules are checked
// again here (two at once): a pick past the limits, or a gift past the allowance, changes nothing.
func Apply(ctx context.Context, tx pgx.Tx, e events.Event) error {
	if err := apply(ctx, tx, e); err != nil {
		return fmt.Errorf("mentor: %s: %w", e.Kind, err)
	}
	return nil
}

func apply(ctx context.Context, tx pgx.Tx, e events.Event) error {
	switch e.Kind {
	case "mentor_picked":
		var d pairPicked
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		var picked time.Time
		err := tx.QueryRow(ctx, "SELECT picked_at FROM mentors WHERE mentor_id = $1", e.Pib).Scan(&picked)
		if err == nil && e.At.Before(picked.Add(SwitchEvery)) {
			return nil
		}
		if n, err := countOthers(ctx, tx, e.Pib, d, e.At); err != nil || n >= MaxMentors {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO mentors (mentor_id, mentor_run, pupil_id, pupil_run, picked_at) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (mentor_id) DO UPDATE SET mentor_run = EXCLUDED.mentor_run, pupil_id = EXCLUDED.pupil_id,
				pupil_run = EXCLUDED.pupil_run, picked_at = EXCLUDED.picked_at`, e.Pib, d.MentorRun, d.Pupil, d.PupilRun, e.At)
		return err
	case "mentor_dropped":
		var d struct{ Mentor int64 }
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "UPDATE mentors SET pupil_id = NULL, pupil_run = NULL WHERE mentor_id = $1 AND pupil_id = $2", d.Mentor, e.Pib)
		return err
	case "mentor_gift":
		var d giftSent
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		if n, once, err := allowance(ctx, tx, e.Pib, d); err != nil || n >= PerWeek || once {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO mentor_gifts (id, mentor_id, pupil_id, gift, item, qty, sent_at) OVERRIDING SYSTEM VALUE
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, d.ID, e.Pib, d.Pupil, d.Gift, d.Item, d.Qty, e.At)
		return err
	case "progress_reset": // their pairs end, both ways, and the gifts on their way to the old game go
		for _, q := range []string{"DELETE FROM mentors WHERE mentor_id = $1",
			"UPDATE mentors SET pupil_id = NULL, pupil_run = NULL WHERE pupil_id = $1",
			"DELETE FROM mentor_gifts WHERE pupil_id = $1 AND delivered_at IS NULL"} {
			if _, err := tx.Exec(ctx, q, e.Pib); err != nil {
				return err
			}
		}
		return nil
	case "delivered", "full":
		var d struct {
			What string
			ID   int64
		}
		if err := json.Unmarshal(e.Data, &d); err != nil || d.What != "mentor_gift" {
			return err
		}
		col := map[string]string{"delivered": "delivered_at", "full": "full_at"}[e.Kind]
		_, err := tx.Exec(ctx, "UPDATE mentor_gifts SET "+col+" = $2 WHERE id = $1 AND delivered_at IS NULL", d.ID, e.At)
		return err
	}
	return nil
}

// Reset puts the pairs and gifts back to genesis (a replay). The gifts' ids were reserved when sent:
// their sequence stays where it is.
func Reset(ctx context.Context, tx pgx.Tx) error {
	if err := events.Restore(ctx, tx, "mentors", ""); err != nil {
		return err
	}
	return events.Restore(ctx, tx, "mentor_gifts", "false")
}
