// Package events is the record of what happened: one Redis Stream per topic, one writer each, and
// readers (projections) that apply every event to their Postgres tables in stream order, each
// storing where it is in the same transaction as its changes. Tables can then be wiped and rebuilt
// from the events (Replay), the same way every time.
package events

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// Event is one fact on a topic. At is its own time: handlers take time from it, never the clock.
type Event struct {
	ID   string          `json:"id"` // the stream id ("1734180000000-0"), set when read
	At   time.Time       `json:"at"`
	Kind string          `json:"kind"`
	Pib  int64           `json:"pib"`            // 0: none
	Run  int64           `json:"run"`            // 0: none
	UUID string          `json:"uuid,omitempty"` // the Pib's permanent id (PibUUID); "": none or an older event
	Data json.RawMessage `json:"data"`
}

// PibUUID, if set, is the uuid of the Pib numbered pib ("" if none): Append stamps every event about
// a Pib with it. PibOf, if set, is the Pib's number now for a uuid in tx: readers apply an event to
// it, so a replay into tables whose numbers changed still finds the right Pib. app sets both.
// ponytail: package-level hooks, set once at start; a field per reader if they ever differ.
var (
	PibUUID func(ctx context.Context, pib int64) string
	PibOf   func(ctx context.Context, tx pgx.Tx, uuid string) (int64, bool)
)

// apply is r.Apply on it in tx, its Pib found by uuid (PibOf).
func (r Reader) apply(ctx context.Context, tx pgx.Tx, it item) error {
	if it.UUID != "" && PibOf != nil {
		if id, ok := PibOf(ctx, tx, it.UUID); ok {
			it.Pib = id
		}
	}
	return r.Apply(ctx, tx, it.topic, it.Event)
}

// Append adds e to topic and returns its id.
func Append(ctx context.Context, rdb *redis.Client, topic string, e Event) (string, error) {
	data := e.Data
	if data == nil {
		data = json.RawMessage("{}")
	}
	if e.UUID == "" && e.Pib != 0 && PibUUID != nil {
		e.UUID = PibUUID(ctx, e.Pib)
	}
	values := []any{"at", e.At.UTC().Format(time.RFC3339Nano), "kind", e.Kind, "pib", e.Pib, "run", e.Run, "data", string(data)}
	if e.UUID != "" {
		values = append(values, "uuid", e.UUID)
	}
	id, err := rdb.XAdd(ctx, &redis.XAddArgs{Stream: topic, Values: values}).Result()
	if err != nil {
		return "", fmt.Errorf("append %s %s: %w", topic, e.Kind, err)
	}
	return id, nil
}

// Range is topic's events after id (exclusive; "0-0": from the start), oldest first, at most n.
func Range(ctx context.Context, rdb *redis.Client, topic, after string, n int64) ([]Event, error) {
	return parse(rdb.XRangeN(ctx, topic, "("+after, "+", n).Result())
}

// Before is topic's events before id (exclusive; "": from the newest), newest first, at most n.
func Before(ctx context.Context, rdb *redis.Client, topic, before string, n int64) ([]Event, error) {
	end := "+"
	if before != "" {
		end = "(" + before
	}
	return parse(rdb.XRevRangeN(ctx, topic, end, "-", n).Result())
}

func parse(msgs []redis.XMessage, err error) ([]Event, error) {
	if err != nil {
		return nil, err
	}
	out := make([]Event, 0, len(msgs))
	for _, m := range msgs {
		e := Event{ID: m.ID}
		s := func(k string) string { v, _ := m.Values[k].(string); return v }
		var perr error
		if e.At, perr = time.Parse(time.RFC3339Nano, s("at")); perr != nil {
			return nil, fmt.Errorf("event %s: at: %w", m.ID, perr)
		}
		e.Kind, e.Data, e.UUID = s("kind"), json.RawMessage(s("data")), s("uuid")
		e.Pib, _ = strconv.ParseInt(s("pib"), 10, 64)
		e.Run, _ = strconv.ParseInt(s("run"), 10, 64)
		out = append(out, e)
	}
	return out, nil
}

// Less orders stream ids ("ms-seq") as Redis does.
func Less(a, b string) bool { return compare(a, b) < 0 }

func compare(a, b string) int {
	am, as, _ := strings.Cut(a, "-")
	bm, bs, _ := strings.Cut(b, "-")
	x, _ := strconv.ParseUint(am, 10, 64)
	y, _ := strconv.ParseUint(bm, 10, 64)
	if c := cmp.Compare(x, y); c != 0 {
		return c
	}
	x, _ = strconv.ParseUint(as, 10, 64)
	y, _ = strconv.ParseUint(bs, 10, 64)
	return cmp.Compare(x, y)
}

// Reader is a projection: Apply runs once for every event of Topics, in id order (ties: the order
// of Topics), inside the transaction that stores the event's id as the reader's offset. Apply
// changes its tables in tx only and never reads the clock or another module's tables.
type Reader struct {
	Name   string
	Topics []string
	Apply  func(ctx context.Context, tx pgx.Tx, topic string, e Event) error
	// Reset puts the reader's tables back to before the first event (Replay): usually Restore.
	Reset func(ctx context.Context, tx pgx.Tx) error
	// Settle, if set, runs after a replay's last event, in its transaction.
	Settle func(ctx context.Context, tx pgx.Tx) error
	// Moved, if set, is called when the offsets moved under Step (a replay applied events it would
	// have): a reader that keeps state in memory between events drops it.
	Moved func()
	// After, if set, runs once an event's transaction has committed, live only (Step, never
	// Replay): side effects that must not happen twice or on a replay (bells, chat lines).
	After func(ctx context.Context, topic string, e Event)
	// Archive, if set, is the archive's folder (Archive): events trimmed from Redis are read there.
	Archive string
	// Skip, if set, says the reader has nothing to do with e (another kind on a busy topic): no
	// transaction for it; the offset moves past it with the next event applied, or once per batch.
	Skip func(topic string, e Event) bool
	// Late says the reader came after its topics had events, which its tables already reflect (their
	// genesis copy was taken then): its first start puts its offsets at the topics' heads, stored as
	// its genesis, where a Replay starts too.
	Late bool
}

const (
	batch = 256
	tries = 3
)

// item is an event with its topic.
type item struct {
	topic string
	Event
}

// next is the reader's next events after offs, merged across topics in id order: a batch from
// each (Redis's, or the rest of a day from the archive), cut at the smallest last id among the
// topics that may hold more (past it, such a topic may hold events not fetched yet).
func (r Reader) next(ctx context.Context, rdb *redis.Client, offs map[string]string) ([]item, error) {
	var all []item
	cut := ""
	for _, t := range r.Topics {
		var es []Event
		var err error
		if r.Archive != "" {
			es, err = archived(ctx, rdb, r.Archive, t, offs[t])
		}
		more := len(es) > 0 // a day from the archive: Redis follows
		if err == nil && !more {
			es, err = Range(ctx, rdb, t, offs[t], batch)
			more = len(es) == batch
		}
		if err != nil {
			return nil, fmt.Errorf("%s: read %s: %w", r.Name, t, err)
		}
		for _, e := range es {
			all = append(all, item{t, e})
		}
		if more && (cut == "" || Less(es[len(es)-1].ID, cut)) {
			cut = es[len(es)-1].ID
		}
	}
	order := func(t string) int { return slices.Index(r.Topics, t) }
	slices.SortStableFunc(all, func(a, b item) int {
		return cmp.Or(compare(a.ID, b.ID), cmp.Compare(order(a.topic), order(b.topic)))
	})
	if cut != "" {
		all = slices.DeleteFunc(all, func(it item) bool { return Less(cut, it.ID) })
	}
	return all, nil
}

// Ensure makes the reader's offsets if it has none: at each topic's start, or a Late reader's at its
// head. The brain calls it before anything appends, so a Late reader's genesis is exact.
func (r Reader) Ensure(ctx context.Context, db *pgxpool.Pool, rdb *redis.Client) error {
	ids := make([]string, len(r.Topics))
	for i, t := range r.Topics {
		ids[i] = "0-0"
		if !r.Late {
			continue
		}
		head, err := Before(ctx, rdb, t, "", 1)
		if err != nil {
			return err
		}
		if len(head) > 0 {
			ids[i] = head[0].ID
		}
	}
	_, err := db.Exec(ctx, `INSERT INTO event_offsets (reader, topic, id, genesis) SELECT $1, t, i, i FROM unnest($2::text[], $3::text[]) AS x(t, i)
		ON CONFLICT DO NOTHING`, r.Name, r.Topics, ids)
	return err
}

// read is the reader's offsets; in a transaction with lock, its rows stay locked until it ends.
func (r Reader) read(ctx context.Context, q pgx.Tx, lock bool) (map[string]string, error) {
	sql := "SELECT topic, id FROM event_offsets WHERE reader = $1 ORDER BY topic"
	if lock {
		sql += " FOR UPDATE"
	}
	rows, err := q.Query(ctx, sql, r.Name)
	if err != nil {
		return nil, err
	}
	offs := map[string]string{}
	var t, id string
	_, err = pgx.ForEachRow(rows, []any{&t, &id}, func() error { offs[t] = id; return nil })
	return offs, err
}

// Step applies what is new, each event in its own transaction, and says how many events it went
// through (applied, or skipped after failing tries times). An event another process applied
// meanwhile (a replay) is skipped; when the offsets moved under it, Step stops and the next starts
// from them.
func (r Reader) Step(ctx context.Context, db *pgxpool.Pool, rdb *redis.Client) (int, error) {
	if err := r.Ensure(ctx, db, rdb); err != nil {
		return 0, fmt.Errorf("%s: offsets: %w", r.Name, err)
	}
	var offs map[string]string
	if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) (err error) { offs, err = r.read(ctx, tx, false); return err }); err != nil {
		return 0, fmt.Errorf("%s: offsets: %w", r.Name, err)
	}
	items, err := r.next(ctx, rdb, offs)
	if err != nil {
		return 0, err
	}
	n := 0
	skipped := map[string]string{} // by topic: the last skipped event past the offset
	for _, it := range items {
		if r.Skip != nil && r.Skip(it.topic, it.Event) {
			skipped[it.topic] = it.ID
			n++
			continue
		}
		delete(skipped, it.topic) // this one's offset covers them
		moved, applied, err := r.one(ctx, db, offs, it)
		if err != nil {
			return n, err
		}
		if moved {
			if r.Moved != nil {
				r.Moved()
			}
			return n, nil
		}
		if applied && r.After != nil {
			r.After(ctx, it.topic, it.Event)
		}
		offs[it.topic] = it.ID
		n++
	}
	if len(skipped) == 0 {
		return n, nil
	}
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		now, err := r.read(ctx, tx, true)
		if err != nil {
			return err
		}
		for t, id := range offs {
			if now[t] != id {
				return errMoved
			}
		}
		for t, id := range skipped {
			if _, err := tx.Exec(ctx, "UPDATE event_offsets SET id = $3 WHERE reader = $1 AND topic = $2", r.Name, t, id); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, errMoved) {
		if r.Moved != nil {
			r.Moved()
		}
		return n, nil
	}
	if err != nil {
		return n, fmt.Errorf("%s: offsets: %w", r.Name, err)
	}
	return n, nil
}

var errMoved = errors.New("offsets moved")

// one applies it in a transaction with the offsets locked; moved: they are not what Step read.
// A failing Apply is tried again, then skipped with its offset stored (applied false).
func (r Reader) one(ctx context.Context, db *pgxpool.Pool, offs map[string]string, it item) (moved, applied bool, err error) {
	for try := 1; ; try++ {
		var applyErr error
		err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			now, err := r.read(ctx, tx, true)
			if err != nil {
				return err
			}
			for t, id := range offs {
				if now[t] != id {
					return errMoved
				}
			}
			if try <= tries {
				if applyErr = pgx.BeginFunc(ctx, tx, func(tx pgx.Tx) error { return r.apply(ctx, tx, it) }); applyErr != nil {
					return applyErr
				}
			} else {
				slog.Error("event skipped: its handler kept failing", "reader", r.Name, "topic", it.topic, "id", it.ID, "kind", it.Kind)
			}
			_, err = tx.Exec(ctx, "UPDATE event_offsets SET id = $3 WHERE reader = $1 AND topic = $2", r.Name, it.topic, it.ID)
			return err
		})
		switch {
		case errors.Is(err, errMoved):
			return true, false, nil
		case err == nil:
			return false, try <= tries, nil
		case applyErr == nil || ctx.Err() != nil: // the offsets' own queries
			return false, false, fmt.Errorf("%s: %s: %w", r.Name, it.ID, err)
		}
		slog.Warn("event handler failed", "reader", r.Name, "topic", it.topic, "id", it.ID, "kind", it.Kind, "try", try, "err", applyErr)
		select {
		case <-ctx.Done():
			return false, false, ctx.Err()
		case <-time.After(time.Duration(try) * 100 * time.Millisecond):
		}
	}
}

// Wait returns once reader's offset on topic is at or past id (it applied it), or ctx ends.
func Wait(ctx context.Context, db *pgxpool.Pool, reader, topic, id string) error {
	for {
		var at string
		err := db.QueryRow(ctx, "SELECT id FROM event_offsets WHERE reader = $1 AND topic = $2", reader, topic).Scan(&at)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil && !Less(at, id) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// Run applies events as they come until ctx ends; errors are logged and tried again.
func (r Reader) Run(ctx context.Context, db *pgxpool.Pool, rdb *redis.Client) {
	for ctx.Err() == nil {
		n, err := r.Step(ctx, db, rdb)
		if err != nil {
			if ctx.Err() == nil {
				slog.Error("events reader", "reader", r.Name, "err", err)
				time.Sleep(5 * time.Second)
			}
			continue
		}
		if n > 0 {
			continue
		}
		var offs map[string]string
		if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) (err error) { offs, err = r.read(ctx, tx, false); return err }); err != nil {
			continue
		}
		streams := append([]string{}, r.Topics...)
		for _, t := range r.Topics {
			streams = append(streams, cmp.Or(offs[t], "0-0"))
		}
		// Wakes on anything new; the next Step reads it. redis.Nil: 5 s and nothing.
		_ = rdb.XRead(ctx, &redis.XReadArgs{Streams: streams, Count: 1, Block: 5 * time.Second}).Err()
	}
}

// Replay rebuilds the reader's tables in one transaction: Reset, every event of its topics from the
// start (each in a savepoint: one that fails is logged and skipped), Settle, the offsets. commit
// false rolls it all back (a dry run). A live reader meanwhile waits on the offsets' lock, then
// finds them past what it would apply.
//
// ponytail: one transaction for the whole history: fine for months of reports; batch it (with the
// live reader paused) when a replay takes too long to hold.
func (r Reader) Replay(ctx context.Context, db *pgxpool.Pool, rdb *redis.Client, commit bool) error {
	if err := r.Ensure(ctx, db, rdb); err != nil {
		return fmt.Errorf("%s: offsets: %w", r.Name, err)
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background()) //nolint:errcheck
	if _, err := r.read(ctx, tx, true); err != nil {
		return fmt.Errorf("%s: offsets: %w", r.Name, err)
	}
	offs, err := r.Rebuild(ctx, tx, rdb, "")
	if err != nil {
		return err
	}
	for t, id := range offs {
		if _, err := tx.Exec(ctx, "UPDATE event_offsets SET id = $3 WHERE reader = $1 AND topic = $2", r.Name, t, id); err != nil {
			return err
		}
	}
	if !commit {
		return nil
	}
	return tx.Commit(ctx)
}

// Rebuild is a replay's work in tx: Reset, then every event from the reader's genesis up to and
// including until ("": all), each in a savepoint (one that fails is logged and skipped), then
// Settle. offs is where it got to on each topic. The offsets are not touched: the admin's state at
// a time (history.go) rebuilds into temporary tables with it.
func (r Reader) Rebuild(ctx context.Context, tx pgx.Tx, rdb *redis.Client, until string) (offs map[string]string, err error) {
	if r.Reset != nil {
		if err := r.Reset(ctx, tx); err != nil {
			return nil, fmt.Errorf("%s: reset: %w", r.Name, err)
		}
	}
	if offs, err = Genesis(ctx, tx, r.Name); err != nil {
		return nil, fmt.Errorf("%s: offsets: %w", r.Name, err)
	}
events:
	for {
		items, err := r.next(ctx, rdb, offs)
		if err != nil {
			return nil, err
		}
		if len(items) == 0 {
			break
		}
		for _, it := range items {
			if until != "" && Less(until, it.ID) {
				break events
			}
			if r.Skip != nil && r.Skip(it.topic, it.Event) {
				offs[it.topic] = it.ID
				continue
			}
			if err := pgx.BeginFunc(ctx, tx, func(tx pgx.Tx) error { return r.apply(ctx, tx, it) }); err != nil {
				if ctx.Err() != nil {
					return nil, ctx.Err()
				}
				slog.Error("replay: event skipped", "reader", r.Name, "topic", it.topic, "id", it.ID, "kind", it.Kind, "err", err)
			}
			offs[it.topic] = it.ID
		}
	}
	if r.Settle != nil {
		if err := r.Settle(ctx, tx); err != nil {
			return nil, fmt.Errorf("%s: settle: %w", r.Name, err)
		}
	}
	return offs, nil
}

// Genesis is where reader's replay starts on each of its topics ("0-0" but for a Late reader).
func Genesis(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, reader string) (map[string]string, error) {
	rows, err := q.Query(ctx, "SELECT topic, genesis FROM event_offsets WHERE reader = $1", reader)
	if err != nil {
		return nil, err
	}
	offs := map[string]string{}
	var t, id string
	_, err = pgx.ForEachRow(rows, []any{&t, &id}, func() error { offs[t] = id; return nil })
	return offs, err
}

// Each calls fn for every event of topics after after (each topic's; "0-0" when missing) in id
// order (ties: the order of topics), archived days first, up to and including until ("": all).
// ponytail: it reads whole topics in batches; an index by Pib if per-player views get slow.
func Each(ctx context.Context, rdb *redis.Client, archive string, topics []string, after map[string]string, until string, fn func(topic string, e Event) error) error {
	r := Reader{Name: "each", Topics: topics, Archive: archive}
	offs := map[string]string{}
	for _, t := range topics {
		offs[t] = cmp.Or(after[t], "0-0")
	}
	for {
		items, err := r.next(ctx, rdb, offs)
		if err != nil || len(items) == 0 {
			return err
		}
		for _, it := range items {
			if until != "" && Less(until, it.ID) {
				return nil
			}
			if err := fn(it.topic, it.Event); err != nil {
				return err
			}
			offs[it.topic] = it.ID
		}
	}
}

// RestoreAll is Restore of each table for tables that point at each other: rows go from the last to
// the first, the copies come back from the first to the last. Their ids are reserved by the writers
// (events name them): no sequence goes back.
func RestoreAll(ctx context.Context, tx pgx.Tx, tables ...string) error {
	for i := len(tables) - 1; i >= 0; i-- {
		if _, err := tx.Exec(ctx, "DELETE FROM "+pgx.Identifier{tables[i]}.Sanitize()); err != nil {
			return fmt.Errorf("restore %s: %w", tables[i], err)
		}
	}
	for _, t := range tables {
		if err := Restore(ctx, tx, t, "false"); err != nil {
			return err
		}
	}
	return nil
}

// Missing brings back the rows of table's genesis copy whose id is gone (the table was emptied): for
// the tables whose Reset keeps their rows (other tables point at them) and fixes their columns.
func Missing(ctx context.Context, tx pgx.Tx, table string) error {
	t, g := pgx.Identifier{table}.Sanitize(), pgx.Identifier{"genesis_" + table}.Sanitize()
	rows, err := tx.Query(ctx, `SELECT column_name FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = $1 ORDER BY ordinal_position`, "genesis_"+table)
	if err != nil {
		return err
	}
	cols, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for i, c := range cols {
		cols[i] = pgx.Identifier{c}.Sanitize()
	}
	list := strings.Join(cols, ", ")
	_, err = tx.Exec(ctx, "INSERT INTO "+t+" ("+list+") OVERRIDING SYSTEM VALUE SELECT "+list+" FROM "+g+" WHERE id NOT IN (SELECT id FROM "+t+")")
	if err != nil {
		return fmt.Errorf("missing %s: %w", table, err)
	}
	return nil
}

// Restore puts table back to its genesis copy (genesis_<table>, made by the migration that
// brought its topic in): its rows go, the copy's come back with their ids. keep, if not "", is a
// condition on rows that are not the reader's (written elsewhere): those stay, and the copy's are
// not brought back. Without keep, an identity id starts again after the copy's.
func Restore(ctx context.Context, tx pgx.Tx, table, keep string) error {
	t, g := pgx.Identifier{table}.Sanitize(), pgx.Identifier{"genesis_" + table}.Sanitize()
	rows, err := tx.Query(ctx, `SELECT column_name FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = $1 ORDER BY ordinal_position`, "genesis_"+table)
	if err != nil {
		return err
	}
	cols, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		return fmt.Errorf("restore %s: no genesis_%s", table, table)
	}
	for i, c := range cols {
		cols[i] = pgx.Identifier{c}.Sanitize()
	}
	list := strings.Join(cols, ", ")
	not := ""
	if keep != "" {
		not = " WHERE NOT (" + keep + ")"
	}
	if _, err := tx.Exec(ctx, "DELETE FROM "+t+not); err != nil {
		return fmt.Errorf("restore %s: %w", table, err)
	}
	if _, err := tx.Exec(ctx, "INSERT INTO "+t+" ("+list+") OVERRIDING SYSTEM VALUE SELECT "+list+" FROM "+g+not); err != nil {
		return fmt.Errorf("restore %s: %w", table, err)
	}
	if keep != "" {
		return nil
	}
	var seq *string
	err = tx.QueryRow(ctx, `SELECT pg_get_serial_sequence($1, 'id') FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = $1 AND column_name = 'id'`, table).Scan(&seq)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && seq == nil {
		return nil // no id, or not an identity
	}
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "SELECT setval($1, coalesce((SELECT max(id) FROM "+t+"), 0) + 1, false)", *seq)
	return err
}

// Data is v as an event's data.
func Data(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("events: data: %v", err)) // a type of ours that does not marshal: a bug
	}
	return b
}

// Do is how a module writes what it owns: e (At now when zero) through log, which appends it to its
// topic and returns once the module's reader applied it; with log nil (tests, tools), apply runs at
// once in a transaction of its own, as the reader would.
func Do(ctx context.Context, db *pgxpool.Pool, log func(context.Context, Event) error, apply func(context.Context, pgx.Tx, Event) error, e Event) error {
	if e.At.IsZero() {
		e.At = time.Now()
	}
	if log != nil {
		return log(ctx, e)
	}
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { return apply(ctx, tx, e) })
}
