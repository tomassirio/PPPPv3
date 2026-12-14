package events_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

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
