package pibs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
)

// The pibs reader (docs/superpowers/specs/2026-12-14-events-design.md): ev:player's access requests,
// Pibs joining, handles, sprites, modes and the first day tour; ev:game's game clear and game over (the mode the game
// changes); ev:admin's mutes and v2's Trainer Scores; ev:player's avatar and alert kinds off (8e). Battle advice and email alerts are UI preferences, not events: written directly.

type access struct {
	ID      int64  `json:"id,omitempty"`   // approved: the Pib's, reserved by the handler (older events: none)
	UUID    string `json:"uuid,omitempty"` // approved: the Pib's permanent id, made by the handler
	Email   string `json:"email"`
	Name    string `json:"name,omitempty"`
	Picture string `json:"picture,omitempty"`
}

type joined struct {
	ID     int64  `json:"id,omitempty"`   // the Pib's, reserved by the handler (older events: none)
	UUID   string `json:"uuid,omitempty"` // the Pib's permanent id, made by the handler
	Email  string `json:"email"`
	Name   string `json:"name"`
	Admin  bool   `json:"admin,omitempty"`
	Origin Origin `json:"origin,omitempty"`
}

// create makes the Pib with email, or finds it. A Pib a replay has not created yet holds a
// placeholder handle (Reset): it gets its handle from its name now, as the insert's trigger gives it.
// Its id and uuid: the event's; an older event's (none), the ones the Pib had when migration 0038 ran
// (genesis_pib_ids); else new.
const create = `INSERT INTO pibs (id, uuid, email, name, picture, role, origin, created_at) OVERRIDING SYSTEM VALUE
	VALUES (coalesce($6, (SELECT id FROM genesis_pib_ids WHERE email = $1), nextval(pg_get_serial_sequence('pibs', 'id'))),
		coalesce($7::uuid, (SELECT uuid FROM genesis_pib_ids WHERE email = $1), gen_random_uuid()),
		$1, $2, $3, CASE WHEN $4 THEN 'admin' ELSE 'pib' END, $8, $5)
	ON CONFLICT (email) DO UPDATE SET
		picture = CASE WHEN EXCLUDED.picture <> '' THEN EXCLUDED.picture ELSE pibs.picture END,
		role = CASE WHEN $4 THEN 'admin' ELSE pibs.role END,
		handle = CASE WHEN pibs.handle = '__' || pibs.id THEN pib_handle(pibs.name) ELSE pibs.handle END`

// nullID is id, or NULL for 0.
func nullID(id int64) *int64 {
	if id == 0 {
		return nil
	}
	return &id
}

// nullUUID is u, or NULL for "".
func nullUUID(u string) *string {
	if u == "" {
		return nil
	}
	return &u
}

// Apply is the pibs reader's handler: e changes the tables in tx, at e.At.
func Apply(ctx context.Context, tx pgx.Tx, e events.Event) error {
	var d struct {
		access
		Admin  bool       `json:"admin"`
		Origin Origin     `json:"origin"`
		Handle string     `json:"handle"`
		Sprite string     `json:"sprite"`
		Mode   string     `json:"mode"`
		Avatar string     `json:"avatar"`
		Off    []string   `json:"off"`
		Until  *time.Time `json:"until"`
		On     bool       `json:"on"`
		Scores []v2Score  `json:"scores"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		return fmt.Errorf("pibs: %s: %w", e.Kind, err)
	}
	var err error
	switch e.Kind {
	case "access_asked":
		_, err = tx.Exec(ctx, `INSERT INTO access_requests (email, name, picture, created_at) VALUES ($1, $2, $3, $4)
			ON CONFLICT (email) DO NOTHING`, d.Email, d.Name, d.Picture, e.At)
	case "access_approved":
		var name, picture string
		err = tx.QueryRow(ctx, "UPDATE access_requests SET status = 'approved' WHERE email = $1 RETURNING name, picture", d.Email).Scan(&name, &picture)
		switch {
		case errors.Is(err, pgx.ErrNoRows): // no such request: nothing
			err = nil
		case err == nil:
			if _, err = tx.Exec(ctx, create, d.Email, name, picture, false, e.At, nullID(d.ID), nullUUID(d.UUID), OriginGoogle); err == nil {
				_, err = tx.Exec(ctx, freeMon, d.Email)
			}
		}
	case "access_denied":
		_, err = tx.Exec(ctx, "UPDATE access_requests SET status = 'denied' WHERE email = $1", d.Email)
	case "joined":
		origin := d.Origin
		if origin == "" {
			origin = OriginGoogle
		}
		if _, err = tx.Exec(ctx, create, d.Email, d.Name, "", d.Admin, e.At, nullID(d.ID), nullUUID(d.UUID), origin); err == nil {
			_, err = tx.Exec(ctx, freeMon, d.Email)
		}
	case "handle": // taken meanwhile (two at once): the first keeps it
		_, err = tx.Exec(ctx, `UPDATE pibs SET handle = $2 WHERE id = $1
			AND NOT EXISTS (SELECT 1 FROM pibs WHERE lower(handle) = lower($2) AND id <> $1)`, e.Pib, d.Handle)
	case "sprite":
		_, err = tx.Exec(ctx, "UPDATE pibs SET sprite = $2 WHERE id = $1", e.Pib, d.Sprite)
	case "mode":
		_, err = tx.Exec(ctx, "UPDATE pibs SET mode = $2 WHERE id = $1", e.Pib, d.Mode)
	case "toured": // the first day tour, seen or skipped: the first time counts (since a Start over)
		_, err = tx.Exec(ctx, "UPDATE pibs SET toured_at = coalesce(toured_at, $2) WHERE id = $1", e.Pib, e.At)
	case "avatar": // somebody's Pokémon: they keep it
		_, err = tx.Exec(ctx, "UPDATE pibs SET avatar = $2 WHERE id = $1", e.Pib, d.Avatar)
	case "alerts_off":
		_, err = tx.Exec(ctx, "UPDATE pibs SET alerts_off = $2 WHERE id = $1", e.Pib, append([]string{}, d.Off...))
	case "cleared": // ev:game: a Rookie who beats the Champion becomes Experienced
		_, err = tx.Exec(ctx, "UPDATE pibs SET mode = 'experienced' WHERE id = $1 AND mode = 'rookie'", e.Pib)
	case "game_over": // ev:game: a USOABDNTT game over clears the mode, none chosen
		_, err = tx.Exec(ctx, "UPDATE pibs SET mode = NULL WHERE id = $1", e.Pib)
	case "progress_reset": // ev:game: an admin's Start over, as new: no mode, and the hosts welcome them again
		_, err = tx.Exec(ctx, "UPDATE pibs SET mode = NULL, toured_at = NULL WHERE id = $1", e.Pib)
	case "muted": // ev:admin: until nil unmutes
		_, err = tx.Exec(ctx, "UPDATE pibs SET muted_until = $2 WHERE id = $1", e.Pib, d.Until)
	case "early_access": // ev:admin: alpha access past the Coming Soon launch gate
		_, err = tx.Exec(ctx, "UPDATE pibs SET early_access = $2 WHERE id = $1", e.Pib, d.On)
	case "v2_scores": // ev:admin: PPPPv2's Trainer Scores, by email
		for _, v := range d.Scores {
			if _, err = tx.Exec(ctx, "UPDATE pibs SET v2_trainer_score = $2 WHERE email = $1", v.Email, v.Score); err != nil {
				break
			}
		}
	}
	if err != nil {
		return fmt.Errorf("pibs: %s: %w", e.Kind, err)
	}
	return nil
}

// Reset puts what the reader writes back to genesis (a replay). Pibs are never deleted (everything
// points at them): the columns it writes (handle, sprite, mode, toured_at) go back to their genesis copy's, and a
// Pib created since waits with a placeholder handle ("__<id>") and the defaults until its event
// creates it again. Every handle goes through the placeholder first, so none collides midway.
// The columns no event writes (name, picture, role, prefs) stay as they are.
func Reset(ctx context.Context, tx pgx.Tx) error {
	if err := events.Missing(ctx, tx, "pibs"); err != nil {
		return err
	}
	for _, q := range []string{
		"UPDATE pibs SET handle = '__' || id",
		`UPDATE pibs SET sprite = DEFAULT, mode = DEFAULT, muted_until = NULL, v2_trainer_score = NULL, toured_at = NULL, avatar = DEFAULT, alerts_off = DEFAULT, early_access = false
			WHERE id NOT IN (SELECT id FROM genesis_pibs)`,
		`UPDATE pibs p SET handle = g.handle, sprite = g.sprite, mode = g.mode, muted_until = g.muted_until, v2_trainer_score = g.v2_trainer_score,
			toured_at = g.toured_at, avatar = g.avatar, alerts_off = g.alerts_off, early_access = g.early_access FROM genesis_pibs g WHERE p.id = g.id`,
	} {
		if _, err := tx.Exec(ctx, q); err != nil {
			return fmt.Errorf("pibs: reset: %w", err)
		}
	}
	return events.Restore(ctx, tx, "access_requests", "")
}
