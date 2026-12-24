package report

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
)

// The report reader (docs/superpowers/specs/2026-12-14-events-design.md): ev:player's claims, pack
// picks, the Konami code's gift (8f) and the dev tools' forgotten claim; ev:delivery's gifts written into the games; ev:world's
// season_reset (dev tools: claims and picks go with the seasons); ev:admin's Mystery Gifts; ev:game's
// progress_reset (an admin's Start over).

// parcel is a gift as a claim or pick queues it: an item, or a Pokémon (Species at Level). ID is
// reserved by the handler: ev:delivery names it.
type parcel struct {
	ID      int64 `json:"id"`
	Item    int   `json:"item,omitempty"`
	Qty     int   `json:"qty,omitempty"`
	Species int   `json:"species,omitempty"`
	Level   int   `json:"level,omitempty"`
}

type claimed struct {
	Tick     time.Time `json:"tick"`
	Day      int       `json:"day"`
	Streak   int       `json:"streak"`
	Item     int       `json:"item"`
	Qty      int       `json:"qty"`
	Bonus    *int      `json:"bonus,omitempty"`
	BonusQty *int      `json:"bonusQty,omitempty"`
	Rank     *int      `json:"rank,omitempty"`
	Title    string    `json:"title,omitempty"`
	Gifts    []parcel  `json:"gifts"`
}

type packPicked struct {
	Season int       `json:"season"`
	Pack   string    `json:"pack"`
	Tick   time.Time `json:"tick"`
	Gifts  []parcel  `json:"gifts"`
}

// Outcome is an ev:delivery event's data: what was written (gift, mentor_gift, vet_mon, vet_dex,
// tidy, catch_block), which one, and why it failed.
type Outcome struct {
	What  string `json:"what"`
	ID    int64  `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

func (s *Service) do(ctx context.Context, e events.Event) error {
	return events.Do(ctx, s.db, s.Player, Apply, e)
}

// ids gives each parcel its gift id, from the gifts' sequence.
func (s *Service) ids(ctx context.Context, ps []parcel) ([]parcel, error) {
	for i := range ps {
		if err := s.db.QueryRow(ctx, "SELECT nextval(pg_get_serial_sequence('gifts', 'id'))").Scan(&ps[i].ID); err != nil {
			return nil, err
		}
	}
	return ps, nil
}

// Apply is the report reader's handler: e changes the tables in tx, at e.At.
func Apply(ctx context.Context, tx pgx.Tx, e events.Event) error {
	if err := apply(ctx, tx, e); err != nil {
		return fmt.Errorf("report: %s: %w", e.Kind, err)
	}
	return nil
}

func apply(ctx context.Context, tx pgx.Tx, e events.Event) error {
	switch e.Kind {
	case "claimed": // once per tick: a second one (two clicks) pays nothing
		var d claimed
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `INSERT INTO daily_claims (pib_id, tick, day_n, streak, item, qty, bonus_item, bonus_qty, rank, title, claimed_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) ON CONFLICT DO NOTHING`,
			e.Pib, d.Tick, d.Day, d.Streak, d.Item, d.Qty, d.Bonus, d.BonusQty, d.Rank, d.Title, e.At)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return give(ctx, tx, e, d.Tick, d.Gifts, false)
	case "pack_picked": // once per cycle
		var d packPicked
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, "INSERT INTO pack_picks (pib_id, season_n, pack, picked_at) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING",
			e.Pib, d.Season, d.Pack, e.At)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return give(ctx, tx, e, d.Tick, d.Gifts, false)
	case "konami": // once per Pib, ever
		var d struct{ Gifts []parcel }
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, "INSERT INTO konami (pib_id, at) VALUES ($1, $2) ON CONFLICT DO NOTHING", e.Pib, e.At)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return give(ctx, tx, e, e.At, d.Gifts, false)
	case "mystery_gift": // ev:admin: an admin's gift, its time as its tick
		var d struct{ Gifts []parcel }
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		return give(ctx, tx, e, e.At, d.Gifts, true)
	case "claim_forgotten":
		var d struct{ Tick time.Time }
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM daily_claims WHERE pib_id = $1 AND tick = $2", e.Pib, d.Tick); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "DELETE FROM gifts WHERE pib_id = $1 AND tick = $2 AND delivered_at IS NULL", e.Pib, d.Tick)
		return err
	case "season_reset":
		_, err := tx.Exec(ctx, "DELETE FROM daily_claims; DELETE FROM pack_picks")
		return err
	case "progress_reset": // the gifts on their way were the old game's; the ones delivered stay as the record
		for _, q := range []string{"DELETE FROM daily_claims WHERE pib_id = $1", "DELETE FROM pack_picks WHERE pib_id = $1",
			"DELETE FROM konami WHERE pib_id = $1", "DELETE FROM gifts WHERE pib_id = $1 AND delivered_at IS NULL"} {
			if _, err := tx.Exec(ctx, q, e.Pib); err != nil {
				return err
			}
		}
		return nil
	case "delivered":
		var d Outcome
		if err := json.Unmarshal(e.Data, &d); err != nil || d.What != "gift" {
			return err
		}
		_, err := tx.Exec(ctx, "UPDATE gifts SET delivered_at = $2 WHERE id = $1 AND delivered_at IS NULL", d.ID, e.At)
		return err
	}
	return nil // full, failed: the record only
}

// give queues gs into the Pib's PC, with their reserved ids; mystery: an admin's Mystery Gift.
func give(ctx context.Context, tx pgx.Tx, e events.Event, tick time.Time, gs []parcel, mystery bool) error {
	for _, g := range gs {
		kind, item, qty, species, level := "item", g.Item, g.Qty, &g.Species, &g.Level
		if g.Species == 0 {
			species, level = nil, nil
		} else {
			kind, item, qty = "pokemon", 0, 1
		}
		if _, err := tx.Exec(ctx, `INSERT INTO gifts (id, pib_id, tick, kind, item, qty, species, level, created_at, mystery) OVERRIDING SYSTEM VALUE
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, g.ID, e.Pib, tick, kind, item, qty, species, level, e.At, mystery); err != nil {
			return err
		}
	}
	return nil
}

// Reset puts the claims, pack picks, Konami gifts and gifts back to genesis (a replay). The gifts' ids were
// reserved when asked: their sequence stays where it is.
func Reset(ctx context.Context, tx pgx.Tx) error {
	for t, keep := range map[string]string{"daily_claims": "", "pack_picks": "", "konami": "", "gifts": "false"} {
		if err := events.Restore(ctx, tx, t, keep); err != nil {
			return err
		}
	}
	return nil
}
