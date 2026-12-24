package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/mentor"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/veterans"
)

// ev:player and ev:delivery (docs/superpowers/specs/2026-12-14-events-design.md): what Pibs do on
// the site, and what the brain writes into their games.
const (
	evPlayer   = "ev:player"
	evDelivery = "ev:delivery"
)

// writer is how a module writes through topic: append e, then wait until reader applied it, so the
// API answers with the applied state (as before events). Readers run in the brain: a few ms.
func writer(db *pgxpool.Pool, rdb *redis.Client, topic, reader string) func(context.Context, events.Event) error {
	return func(ctx context.Context, e events.Event) error {
		id, err := events.Append(ctx, rdb, topic, e)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		if err := events.Wait(ctx, db, reader, topic, id); err != nil {
			return fmt.Errorf("%s %s %s: not applied yet: %w", topic, e.Kind, id, err)
		}
		return nil
	}
}

// wire points each module's writes at its topics and reader (the brain; tests and tools leave them
// nil: applied at once).
func wire(db *pgxpool.Pool, rdb *redis.Client, ps *pibs.Service, rs *runs.Service, re *report.Service, me *mentor.Service, vs *veterans.Service) {
	ps.Player, ps.Admin = writer(db, rdb, evPlayer, "pibs"), writer(db, rdb, evAdmin, "pibs")
	rs.Player, rs.Game = writer(db, rdb, evPlayer, "runs"), writer(db, rdb, evGame, "runs")
	re.Player, re.Delivery, re.Admin = writer(db, rdb, evPlayer, "report"), writer(db, rdb, evDelivery, "report"), writer(db, rdb, evAdmin, "report")
	me.Player, me.Delivery = writer(db, rdb, evPlayer, "mentor"), writer(db, rdb, evDelivery, "mentor")
	vs.Player, vs.Delivery, vs.Admin = writer(db, rdb, evPlayer, "veterans"), writer(db, rdb, evDelivery, "veterans"), writer(db, rdb, evAdmin, "veterans")
}

// playerReaders are ev:player's readers (with what they take from ev:game, ev:delivery, ev:world
// and ev:admin), one per module, each at its own offset. The veterans reader is with ev:game's
// (projections).
func playerReaders() []events.Reader {
	apply := func(f func(context.Context, pgx.Tx, events.Event) error) func(context.Context, pgx.Tx, string, events.Event) error {
		return func(ctx context.Context, tx pgx.Tx, _ string, e events.Event) error { return f(ctx, tx, e) }
	}
	only := func(topic string, kinds ...string) func(string, events.Event) bool { // the rest of topic is skipped
		return func(t string, e events.Event) bool { return t == topic && !slices.Contains(kinds, e.Kind) }
	}
	return []events.Reader{
		{Name: "pibs", Topics: []string{evGame, evPlayer, evAdmin}, Apply: apply(pibs.Apply), Reset: pibs.Reset, Skip: only(evGame, "cleared", "game_over", progressReset)},
		{Name: "runs", Topics: []string{evGame, evPlayer}, Apply: apply(runs.Apply), Reset: runs.Reset, Skip: only(evGame, "cleared", "game_over", progressReset)},
		{Name: "report", Topics: []string{evGame, evWorld, evPlayer, evDelivery, evAdmin}, Apply: apply(report.Apply), Reset: report.Reset,
			Skip: func(t string, e events.Event) bool {
				return only(evGame, progressReset)(t, e) || only(evWorld, "season_reset")(t, e) || only(evAdmin, "mystery_gift")(t, e)
			}},
		{Name: "mentor", Topics: []string{evGame, evPlayer, evDelivery}, Apply: apply(mentor.Apply), Reset: mentor.Reset, Skip: only(evGame, progressReset)},
	}
}

// notTried says the write never reached the game: not running, no worker, the player not free. The
// next report tries again; nothing is recorded.
func notTried(err error) bool {
	return errors.Is(err, fleet.ErrNotRunning) || errors.Is(err, fleet.ErrNotNow) || errors.Is(err, fleet.ErrNoWorker) || errors.Is(err, fleet.ErrNoCart)
}

// record appends to ev:delivery a write into a game no reader keeps (the Nuzlocke writes: asked, then
// delivered or failed): the record of what the brain did to a game. A failed append is logged.
func record(rdb *redis.Client) func(kind string, pib, run int64, d map[string]any) {
	return func(kind string, pib, run int64, d map[string]any) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		b, _ := json.Marshal(d)
		if _, err := events.Append(ctx, rdb, evDelivery, events.Event{At: time.Now(), Kind: kind, Pib: pib, Run: run, Data: b}); err != nil {
			slog.Error("ev:delivery not appended", "kind", kind, "what", d["what"], "pib", pib, "err", err)
		}
	}
}
