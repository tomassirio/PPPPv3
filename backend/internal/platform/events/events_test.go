package events_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// seen is a projection for tests: one row per event it applied, in a table of its own.
const seen = `CREATE TABLE seen (n bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, topic text, kind text, at timestamptz, pib bigint, run bigint, data jsonb)`

func TestAppendRunReplay(t *testing.T) {
	ctx := context.Background()
	db, rdb := testkit.Postgres(t), testkit.Redis(t)
	if _, err := db.Exec(ctx, seen); err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	add := func(topic, kind string, i int) string {
		t.Helper()
		time.Sleep(2 * time.Millisecond) // ids across streams tie within a millisecond (then: topic order)
		id, err := events.Append(ctx, rdb, topic, events.Event{At: t0.Add(time.Duration(i) * time.Second), Kind: kind, Pib: 7, Run: 9,
			Data: json.RawMessage(`{"i":` + string(rune('0'+i)) + `}`)})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	add("ev:b", "one", 1)
	add("ev:a", "two", 2)
	add("ev:b", "three", 3)
	add("ev:a", "boom", 4)

	fails := 0
	r := events.Reader{Name: "test", Topics: []string{"ev:a", "ev:b"},
		Apply: func(ctx context.Context, tx pgx.Tx, topic string, e events.Event) error {
			if e.Kind == "boom" && fails < 10 {
				fails++
				return errors.New("boom")
			}
			_, err := tx.Exec(ctx, "INSERT INTO seen (topic, kind, at, pib, run, data) VALUES ($1, $2, $3, $4, $5, $6)", topic, e.Kind, e.At, e.Pib, e.Run, e.Data)
			return err
		},
		Reset: func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "TRUNCATE seen RESTART IDENTITY")
			return err
		}}
	var after []string // side effects: once per event applied live, never for a skipped one or on a replay
	r.After = func(_ context.Context, _ string, e events.Event) { after = append(after, e.Kind) }
	kinds := func() []string {
		t.Helper()
		rows, err := db.Query(ctx, "SELECT kind FROM seen ORDER BY n")
		if err != nil {
			t.Fatal(err)
		}
		ks, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		return ks
	}

	// Live: in id order across both topics; boom fails every try and is skipped.
	if n, err := r.Step(ctx, db, rdb); err != nil || n != 4 {
		t.Fatalf("step = %d, %v", n, err)
	}
	if ks := kinds(); !slices.Equal(ks, []string{"one", "two", "three"}) || fails != 3 {
		t.Fatalf("applied %v, fails %d", ks, fails)
	}
	var at time.Time
	var pib, run int64
	if err := db.QueryRow(ctx, "SELECT at, pib, run FROM seen WHERE kind = 'two'").Scan(&at, &pib, &run); err != nil || !at.Equal(t0.Add(2*time.Second)) || pib != 7 || run != 9 {
		t.Fatalf("two = %v %d %d %v", at, pib, run, err)
	}
	// Again: nothing new.
	if n, err := r.Step(ctx, db, rdb); err != nil || n != 0 {
		t.Fatalf("second step = %d, %v", n, err)
	}
	last := add("ev:b", "five", 5)
	if n, err := r.Step(ctx, db, rdb); err != nil || n != 1 {
		t.Fatalf("third step = %d, %v", n, err)
	}
	var off string
	if err := db.QueryRow(ctx, "SELECT id FROM event_offsets WHERE reader = 'test' AND topic = 'ev:b'").Scan(&off); err != nil || off != last {
		t.Fatalf("offset %q, want %q (%v)", off, last, err)
	}

	// A dry run changes nothing; a replay applies everything again, boom included now.
	fails = 10
	if _, err := db.Exec(ctx, "DELETE FROM seen WHERE kind = 'one'"); err != nil {
		t.Fatal(err)
	}
	if err := r.Replay(ctx, db, rdb, false); err != nil {
		t.Fatal(err)
	}
	if ks := kinds(); !slices.Equal(ks, []string{"two", "three", "five"}) {
		t.Fatalf("after a dry run %v", ks)
	}
	if err := r.Replay(ctx, db, rdb, true); err != nil {
		t.Fatal(err)
	}
	if ks := kinds(); !slices.Equal(ks, []string{"one", "two", "three", "boom", "five"}) {
		t.Fatalf("after a replay %v", ks)
	}
	if !slices.Equal(after, []string{"one", "two", "three", "five"}) {
		t.Fatalf("after hooks %v", after)
	}
	wctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	if err := events.Wait(wctx, db, "test", "ev:b", last); err != nil {
		t.Fatalf("wait for an applied id: %v", err)
	}
	if n, err := r.Step(ctx, db, rdb); err != nil || n != 0 {
		t.Fatalf("step after a replay = %d, %v", n, err)
	}
}

func TestRunTails(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	db, rdb := testkit.Postgres(t), testkit.Redis(t)
	got := make(chan string, 4)
	r := events.Reader{Name: "tail", Topics: []string{"ev:a"},
		Apply: func(_ context.Context, _ pgx.Tx, _ string, e events.Event) error { got <- e.Kind; return nil }}
	go r.Run(ctx, db, rdb)
	time.Sleep(200 * time.Millisecond) // blocked on XREAD
	if _, err := events.Append(ctx, rdb, "ev:a", events.Event{At: time.Now(), Kind: "late"}); err != nil {
		t.Fatal(err)
	}
	select {
	case k := <-got:
		if k != "late" {
			t.Fatalf("got %q", k)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the reader never saw the event")
	}
}

func TestRestore(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	for _, q := range []string{
		"CREATE TABLE things (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, kind text)",
		"INSERT INTO things (kind) VALUES ('old'), ('kept')",
		"CREATE TABLE genesis_things AS TABLE things",
		"ALTER TABLE things ADD COLUMN extra int NOT NULL DEFAULT 1", // a later migration
		"INSERT INTO things (kind) VALUES ('new'), ('new')",
	} {
		if _, err := db.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { return events.Restore(ctx, tx, "things", "kind = 'kept'") }); err != nil {
		t.Fatal(err)
	}
	rows, _ := db.Query(ctx, "SELECT id || kind FROM things ORDER BY id")
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || !slices.Equal(got, []string{"1old", "2kept"}) {
		t.Fatalf("restored %v %v", got, err)
	}
	if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { return events.Restore(ctx, tx, "things", "") }); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := db.QueryRow(ctx, "INSERT INTO things (kind) VALUES ('next') RETURNING id").Scan(&id); err != nil || id != 3 {
		t.Fatalf("next id %d %v", id, err)
	}
}

// Archive moves whole past days to files and trims them from Redis, never a day a reader is still
// in; a replay and a reader starting from nothing read the files, then Redis, in the same order as
// before.
func TestArchive(t *testing.T) {
	ctx := context.Background()
	db, rdb := testkit.Postgres(t), testkit.Redis(t)
	if _, err := db.Exec(ctx, seen); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	d0 := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	add := func(topic string, at time.Time, kind string) {
		t.Helper()
		if err := rdb.XAdd(ctx, &redis.XAddArgs{Stream: topic, ID: fmt.Sprintf("%d-0", at.UnixMilli()), Values: []any{
			"at", at.Format(time.RFC3339Nano), "kind", kind, "pib", 1, "run", 2, "data", `{"k":"<` + kind + `>"}`}}).Err(); err != nil {
			t.Fatal(err)
		}
	}
	for d := range 3 { // three days; the same millisecond in both topics once a day (ev:a first)
		at := d0.AddDate(0, 0, d)
		add("ev:a", at.Add(time.Hour), fmt.Sprintf("a%d", d))
		add("ev:b", at.Add(time.Hour), fmt.Sprintf("b%d", d))
		add("ev:b", at.Add(23*time.Hour+59*time.Minute), fmt.Sprintf("late%d", d))
	}
	r := events.Reader{Name: "test", Topics: []string{"ev:a", "ev:b"}, Archive: dir,
		Apply: func(ctx context.Context, tx pgx.Tx, topic string, e events.Event) error {
			_, err := tx.Exec(ctx, "INSERT INTO seen (topic, kind, at, pib, run, data) VALUES ($1, $2, $3, $4, $5, $6)", topic, e.Kind, e.At, e.Pib, e.Run, e.Data)
			return err
		},
		Reset: func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "TRUNCATE seen RESTART IDENTITY")
			return err
		}}
	dump := func() string {
		t.Helper()
		var s string
		if err := db.QueryRow(ctx, "SELECT json_agg(to_jsonb(x) ORDER BY n)::text FROM seen x").Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	archive := func(topic string) int {
		t.Helper()
		n, err := events.Archive(ctx, db, rdb, dir, topic, d0.AddDate(0, 0, 2).Add(time.Hour)) // days 0 and 1 are done
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if _, err := r.Step(ctx, db, rdb); err != nil {
		t.Fatal(err)
	}
	live := dump()

	// A reader that has not applied them yet holds the days back.
	if _, err := db.Exec(ctx, "INSERT INTO event_offsets (reader, topic, id) VALUES ('slow', 'ev:b', $1)", fmt.Sprintf("%d-0", d0.Add(time.Hour).UnixMilli())); err != nil {
		t.Fatal(err)
	}
	if n := archive("ev:b"); n != 0 {
		t.Fatalf("archived %d events a reader is still on", n)
	}
	if _, err := db.Exec(ctx, "DELETE FROM event_offsets WHERE reader = 'slow'"); err != nil {
		t.Fatal(err)
	}
	if a, b := archive("ev:a"), archive("ev:b"); a != 2 || b != 4 {
		t.Fatalf("archived %d and %d events, want 2 and 4", a, b)
	}
	if n := archive("ev:b"); n != 0 {
		t.Fatalf("archived %d again", n)
	}
	if a, b := rdb.XLen(ctx, "ev:a").Val(), rdb.XLen(ctx, "ev:b").Val(); a != 1 || b != 2 {
		t.Fatalf("Redis keeps %d and %d events, want 1 and 2", a, b)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "ev-b", "*"))
	if len(files) != 2 || filepath.Base(files[0]) != "2026-11-01.jsonl.gz" {
		t.Fatalf("files %v", files)
	}

	// A replay reads the files, then Redis: the same rows.
	if err := r.Replay(ctx, db, rdb, true); err != nil {
		t.Fatal(err)
	}
	if got := dump(); got != live {
		t.Fatalf("replay from the archive:\n%s\nwant\n%s", got, live)
	}
	// So does a reader that starts from nothing, live.
	var order []string
	fresh := events.Reader{Name: "fresh", Topics: r.Topics, Archive: dir,
		Apply: func(_ context.Context, _ pgx.Tx, _ string, e events.Event) error {
			order = append(order, e.Kind)
			return nil
		}}
	for {
		n, err := fresh.Step(ctx, db, rdb)
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			break
		}
	}
	want := []string{"a0", "b0", "late0", "a1", "b1", "late1", "a2", "b2", "late2"}
	if !slices.Equal(order, want) {
		t.Fatalf("fresh reader %v, want %v", order, want)
	}
}

// The collector: Redis's memory, each topic's length, and a reader's lag behind its topic's head.
func TestCollector(t *testing.T) {
	ctx := context.Background()
	db, rdb := testkit.Postgres(t), testkit.Redis(t)
	for _, id := range []string{"1000-0", "61000-0"} {
		if err := rdb.XAdd(ctx, &redis.XAddArgs{Stream: "ev:a", ID: id, Values: []any{"at", "2026-12-14T00:00:00Z", "kind", "k"}}).Err(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(ctx, "INSERT INTO event_offsets (reader, topic, id) VALUES ('slow', 'ev:a', '1000-0'), ('done', 'ev:a', '61000-0')"); err != nil {
		t.Fatal(err)
	}
	reg := prometheus.NewRegistry()
	reg.MustRegister(events.Collector(db, rdb))
	mfs, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]float64{}
	for _, mf := range mfs {
		for _, m := range mf.GetMetric() {
			k := mf.GetName()
			for _, l := range m.GetLabel() {
				k += " " + l.GetValue()
			}
			got[k] = m.GetGauge().GetValue()
		}
	}
	if got["pppp_events_stream_length ev:a"] != 2 || got["pppp_events_reader_lag_seconds slow ev:a"] != 60 ||
		got["pppp_events_reader_lag_seconds done ev:a"] != 0 || got["pppp_redis_memory_used_bytes"] <= 0 {
		t.Fatalf("metrics %v", got)
	}
	if _, ok := got["pppp_redis_memory_max_bytes"]; !ok {
		t.Fatalf("no maxmemory: %v", got)
	}
}

// A reader's Skip: what it has nothing to do with costs no transaction, its offset still moves past
// it (with the next event applied, or at the batch's end), and a replay skips it too.
func TestSkip(t *testing.T) {
	ctx := context.Background()
	db, rdb := testkit.Postgres(t), testkit.Redis(t)
	if _, err := db.Exec(ctx, seen); err != nil {
		t.Fatal(err)
	}
	var last string
	for i, k := range []string{"noise", "want", "noise", "noise"} {
		id, err := events.Append(ctx, rdb, "ev:a", events.Event{At: time.Now(), Kind: k, Data: json.RawMessage(`{"i":` + string(rune('0'+i)) + `}`)})
		if err != nil {
			t.Fatal(err)
		}
		last = id
	}
	applied := 0
	r := events.Reader{Name: "skip", Topics: []string{"ev:a"},
		Apply: func(context.Context, pgx.Tx, string, events.Event) error { applied++; return nil },
		Skip:  func(_ string, e events.Event) bool { return e.Kind == "noise" }}
	if n, err := r.Step(ctx, db, rdb); err != nil || n != 4 || applied != 1 {
		t.Fatalf("step: %d %v, applied %d", n, err, applied)
	}
	wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := events.Wait(wctx, db, "skip", "ev:a", last); err != nil {
		t.Fatal(err)
	}
	if n, err := r.Step(ctx, db, rdb); err != nil || n != 0 {
		t.Fatalf("again: %d %v", n, err)
	}
	if err := r.Replay(ctx, db, rdb, true); err != nil || applied != 2 {
		t.Fatalf("replay: %v, applied %d", err, applied)
	}
}
