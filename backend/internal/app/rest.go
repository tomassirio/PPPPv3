package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/chat"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/link"
	"github.com/tomassirio/PPPPv3/backend/internal/nuzlocke"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
)

// ev:link, ev:social and ev:admin (docs/superpowers/specs/2026-12-14-events-design.md, phase 5).
//
//	ev:link    link_started {session, kind, pibs}   link_ended {session, kind, pibs, trades, results}
//	           invasion {invasion, mode, map, pibs}   invasion_declined   invasion_settled {invasion, winner, outcome}
//	           invasion_won {who, game, group, num, mode, invasion, pibs}: turf's points
//	ev:social  line {id, ch, side, to, map, text, system, mentions}   line_deleted {id}   lines_pruned {before}: chat
//	           note {id, …, before, perPib}   note_good {id, author}   note_removed {id}: the notes
//	           reacted {stain, face, pibs}   unreacted   stain_removed: stains (Redis), kept as the record
//	ev:admin   muted {until, by}   v2_scores {scores}: pibs   vet_collection {…}   vet_v1_players {emails}: veterans
//	           mode {mode, by}: pibs   mystery_gift {by, gifts}: report   system_cleared: chat
//	           console_restarted   console_saved   console_closed   snapshot_restored {stamp}   cooldown_reset   world_reset: the record
const (
	evLink   = "ev:link"
	evSocial = "ev:social"
	evAdmin  = "ev:admin"
)

// topics is every topic, in the order ties across them are broken.
var topics = []string{evGame, evWorld, evPlayer, evDelivery, evLink, evSocial, evAdmin}

// keep appends to topic what no reader needs (or a reader takes later) without waiting: the record
// of what happened. A failed append is logged.
func keep(rdb *redis.Client, topic string) func(kind string, pib int64, d map[string]any) {
	return func(kind string, pib int64, d map[string]any) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := events.Append(ctx, rdb, topic, events.Event{At: time.Now(), Kind: kind, Pib: pib, Data: events.Data(d)}); err != nil {
			slog.Error("event not appended", "topic", topic, "kind", kind, "pib", pib, "err", err)
		}
	}
}

// linkData is an ev:link event's data, as turf reads invasion_won.
type linkData struct {
	Who   *score.Who `json:"who,omitempty"` // the winner's run and mode then
	Game  gen3.Game  `json:"game,omitempty"`
	Group int8       `json:"group"`
	Num   int8       `json:"num"`
	Mode  string     `json:"mode,omitempty"` // the invasion's: "ai" pays half
}

// withLink makes r a reader of ev:link too, last in its topics: apply gets its events with their data.
func withLink(r *events.Reader, apply func(ctx context.Context, tx pgx.Tx, e events.Event, d linkData) error) {
	prev := r.Apply
	r.Topics = append(r.Topics, evLink)
	r.Apply = func(ctx context.Context, tx pgx.Tx, topic string, e events.Event) error {
		if topic != evLink {
			return prev(ctx, tx, topic, e)
		}
		var d linkData
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return fmt.Errorf("%s %s: %w", evLink, e.ID, err)
		}
		return apply(ctx, tx, e, d)
	}
}

// invasionWon is link's AwardInvasion: ev:link's invasion_won with the winner's run and mode now;
// turf's reader pays it and toasts it (After).
func invasionWon(rdb *redis.Client, current func(context.Context, int64) (runs.Run, error), whoOf func(context.Context, runs.Run, bool) (score.Who, error)) func(int64, gen3.Game, int8, int8, link.Invasion) {
	return func(winner int64, game gen3.Game, group, num int8, inv link.Invasion) {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			r, err := current(ctx, winner)
			var w score.Who
			if err == nil {
				w, err = whoOf(ctx, r, false)
			}
			if err == nil {
				_, err = events.Append(ctx, rdb, evLink, events.Event{At: time.Now(), Kind: "invasion_won", Pib: winner, Run: r.ID,
					Data: events.Data(map[string]any{"who": w, "game": game, "group": group, "num": num, "mode": inv.Mode,
						"invasion": inv.ID, "pibs": []int64{inv.Invader, inv.Target}})})
			}
			if err != nil {
				slog.Error("invasion points not recorded", "winner", winner, "err", err)
			}
		}()
	}
}

// socialReaders are ev:social's readers: chat's lines (and ev:admin's system lines cleared) and the notes.
func socialReaders() []events.Reader {
	apply := func(f func(context.Context, pgx.Tx, events.Event) error) func(context.Context, pgx.Tx, string, events.Event) error {
		return func(ctx context.Context, tx pgx.Tx, _ string, e events.Event) error { return f(ctx, tx, e) }
	}
	return []events.Reader{
		{Name: "chat", Topics: []string{evSocial, evAdmin}, Apply: apply(chat.Apply), Reset: chat.Reset, Skip: func(t string, e events.Event) bool {
			return t == evAdmin && e.Kind != "system_cleared"
		}},
		{Name: "notes", Topics: []string{evSocial}, Apply: apply(ground.ApplyNotes), Reset: ground.ResetNotes},
	}
}

// audited records an admin's action on a Pib (path value "pib") in ev:admin once it succeeded:
// kind, by whom, and the path values named.
func audited(rdb *redis.Client) func(kind string, f http.HandlerFunc, values ...string) http.HandlerFunc {
	rec := keep(rdb, evAdmin)
	return func(kind string, f http.HandlerFunc, values ...string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			sw := &coded{ResponseWriter: w, code: http.StatusOK}
			f(sw, r)
			if sw.code >= 300 {
				return
			}
			var pib int64
			fmt.Sscan(r.PathValue("pib"), &pib)
			if pib == 0 {
				fmt.Sscan(r.URL.Query().Get("pib"), &pib)
			}
			d := map[string]any{"by": pibOf(r.Context())}
			for _, v := range values {
				d[v] = r.PathValue(v)
			}
			go rec(kind, pib, d)
		}
	}
}

// coded is a ResponseWriter that remembers the status code.
type coded struct {
	http.ResponseWriter
	code int
}

func (s *coded) WriteHeader(code int) { s.code = code; s.ResponseWriter.WriteHeader(code) }

// whosOf is the clock's ticked Who: every Pib with a Trainer Score and a run, read now.
func whosOf(sc *score.Service, current func(context.Context, int64) (runs.Run, error)) func(context.Context) (map[int64]score.Who, error) {
	return func(ctx context.Context) (map[int64]score.Who, error) {
		totals, err := sc.Totals(ctx)
		if err != nil {
			return nil, err
		}
		out := map[int64]score.Who{}
		for pib := range totals {
			r, err := current(ctx, pib)
			if errors.Is(err, runs.ErrNoRun) {
				continue
			}
			if err != nil {
				return nil, err
			}
			if out[pib], err = sc.WhoOf(ctx, r, true); err != nil {
				return nil, err
			}
		}
		return out, nil
	}
}

// nuzReader is what ev:game's Nuzlocke reader needs: the rules' service, each cartridge's world and,
// live, where each report's result goes (the recorder's hook waits there; nil: a replay).
type nuzReader struct {
	svc   *nuzlocke.Service
	world func(ctx context.Context, cart int64) (nuzlocke.World, bool)
	box   *mailbox[nuzlocke.Result]
}

// mailbox hands a reader's result for an event to whoever waits for it; either may come first.
type mailbox[T any] struct {
	mu sync.Mutex
	m  map[string]chan T
}

func newMailbox[T any]() *mailbox[T] { return &mailbox[T]{m: map[string]chan T{}} }

func (b *mailbox[T]) ch(id string) chan T {
	b.mu.Lock()
	defer b.mu.Unlock()
	c, ok := b.m[id]
	if !ok {
		c = make(chan T, 1)
		b.m[id] = c
	}
	return c
}

// put leaves v for id. ponytail: one nobody takes (the hook gave up) stays, a few bytes; sweep if it shows.
func (b *mailbox[T]) put(id string, v T) { b.ch(id) <- v }

// take waits for id's value until ctx ends.
func (b *mailbox[T]) take(ctx context.Context, id string) (T, bool) {
	c := b.ch(id)
	defer func() { b.mu.Lock(); delete(b.m, id); b.mu.Unlock() }()
	select {
	case v := <-c:
		return v, true
	case <-ctx.Done():
		var zero T
		return zero, false
	}
}

// pibUUIDs sets the events' Pib hooks (events.PibUUID, events.PibOf) to db's pibs: every event
// about a Pib carries its uuid, and readers apply it to the Pib with that uuid. A uuid never
// changes: the lookups are cached.
func pibUUIDs(db *pgxpool.Pool) {
	var cache sync.Map
	events.PibUUID = func(ctx context.Context, pib int64) string {
		if u, ok := cache.Load(pib); ok {
			return u.(string)
		}
		var u string
		if err := db.QueryRow(ctx, "SELECT uuid::text FROM pibs WHERE id = $1", pib).Scan(&u); err != nil {
			return "" // no such Pib (yet): the numeric id alone
		}
		cache.Store(pib, u)
		return u
	}
	events.PibOf = func(ctx context.Context, tx pgx.Tx, uuid string) (id int64, ok bool) {
		return id, tx.QueryRow(ctx, "SELECT id FROM pibs WHERE uuid = $1", uuid).Scan(&id) == nil
	}
}
