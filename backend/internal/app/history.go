package app

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// history is the admin's view of one Pib ("help one player"): their events across every topic, and
// their rows as a replay up to a time rebuilds them.
type history struct {
	db  *pgxpool.Pool
	rdb *redis.Client
	cfg config.Config
}

// historyEntry is one event in the admin's list.
type historyEntry struct {
	ID      string          `json:"id"`
	Topic   string          `json:"topic"`
	Kind    string          `json:"kind"`
	At      time.Time       `json:"at"`
	Pib     int64           `json:"pib,omitempty"`
	Run     int64           `json:"run,omitempty"`
	Summary string          `json:"summary"`
	Data    json.RawMessage `json:"data,omitempty"` // left out past 4 kB (a report's snapshot)
}

// historyLimit is how many events the list shows at most: the latest.
const historyLimit = 1000

// pibParam is path value "pib".
func pibParam(w http.ResponseWriter, r *http.Request) (int64, bool) {
	pib, err := strconv.ParseInt(r.PathValue("pib"), 10, 64)
	if err != nil || pib <= 0 {
		web.Error(w, http.StatusBadRequest, "bad pib")
		return 0, false
	}
	return pib, true
}

// timeParam is query value name as RFC 3339; zero when missing.
func timeParam(r *http.Request, name string) (time.Time, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339, v)
}

// mentions is what in an event's data names Pibs.
type mentions struct {
	Pibs     []int64 `json:"pibs"`
	To       *int64  `json:"to"`
	Mentions []int64 `json:"mentions"`
}

// about says if e is about pib, whose runs are runs.
func about(e events.Event, pib int64, runs []int64) bool {
	if e.Pib == pib || e.Run != 0 && slices.Contains(runs, e.Run) {
		return true
	}
	if !json.Valid(e.Data) || !strings.Contains(string(e.Data), strconv.FormatInt(pib, 10)) {
		return false
	}
	var m mentions
	_ = json.Unmarshal(e.Data, &m)
	return slices.Contains(m.Pibs, pib) || m.To != nil && *m.To == pib || slices.Contains(m.Mentions, pib)
}

// Events is GET /api/v1/admin/pibs/{pib}/events?topic=&kind=&from=&to=&run=: the Pib's events (their
// own, their runs', the ones naming them) in order, archived days too; the latest historyLimit.
// ponytail: it reads every topic whole; an index by Pib when it gets slow.
func (h history) Events(w http.ResponseWriter, r *http.Request) {
	pib, ok := pibParam(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	from, err := timeParam(r, "from")
	to, err2 := timeParam(r, "to")
	run, err3 := strconv.ParseInt(cmp.Or(q.Get("run"), "0"), 10, 64)
	if err != nil || err2 != nil || err3 != nil {
		web.Error(w, http.StatusBadRequest, "from and to are RFC 3339 times, run a number")
		return
	}
	ts := topics
	if t := q.Get("topic"); t != "" {
		if !slices.Contains(topics, t) {
			web.Error(w, http.StatusBadRequest, "no such topic")
			return
		}
		ts = []string{t}
	}
	kinds := strings.FieldsFunc(q.Get("kind"), func(r rune) bool { return r == ',' })
	rows, err := h.db.Query(r.Context(), "SELECT id FROM runs WHERE pib_id = $1", pib)
	if err != nil {
		web.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	runs, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		web.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	until := ""
	if !to.IsZero() {
		until = fmt.Sprintf("%d-%d", to.UnixMilli(), uint64(math.MaxUint64))
	}
	out := []historyEntry{}
	err = events.Each(r.Context(), h.rdb, eventsDir(h.cfg.DataDir), ts, nil, until, func(topic string, e events.Event) error {
		if !about(e, pib, runs) || run != 0 && e.Run != run || len(kinds) > 0 && !slices.Contains(kinds, e.Kind) ||
			!from.IsZero() && e.At.Before(from) || !to.IsZero() && e.At.After(to) {
			return nil
		}
		x := historyEntry{ID: e.ID, Topic: topic, Kind: e.Kind, At: e.At, Pib: e.Pib, Run: e.Run, Summary: summary(e)}
		if len(e.Data) <= 4<<10 {
			x.Data = e.Data
		}
		out = append(out, x)
		if len(out) > 2*historyLimit {
			out = slices.Delete(out, 0, len(out)-historyLimit)
		}
		return nil
	})
	if err != nil {
		web.Error(w, http.StatusInternalServerError, "events: "+err.Error())
		return
	}
	if len(out) > historyLimit {
		out = out[len(out)-historyLimit:]
	}
	web.JSON(w, http.StatusOK, map[string]any{"events": out, "topics": topics})
}

// summary is a line about e for a person: a report's game events, otherwise its small fields.
func summary(e events.Event) string {
	var d map[string]any
	if json.Unmarshal(e.Data, &d) != nil {
		return ""
	}
	if e.Kind == "report" {
		var r gameReport
		_ = json.Unmarshal(e.Data, &r)
		var parts []string
		for _, x := range r.Events {
			s := x.Kind
			if n, ok := x.Data["dex"].(float64); ok {
				s += " #" + strconv.Itoa(int(n))
			}
			parts = append(parts, s)
		}
		head := "progress"
		if r.Full {
			head = "full snapshot"
		}
		if len(parts) == 0 {
			return head
		}
		return head + ": " + strings.Join(parts, ", ")
	}
	keys := make([]string, 0, len(d))
	for k := range d {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		switch v := d[k].(type) {
		case string:
			if len(v) > 80 {
				v = v[:80] + "…"
			}
			parts = append(parts, k+": "+v)
		case float64:
			parts = append(parts, k+": "+strconv.FormatFloat(v, 'f', -1, 64))
		case bool:
			if v {
				parts = append(parts, k)
			}
		case []any:
			if k != "pibs" && len(v) > 0 {
				parts = append(parts, fmt.Sprintf("%s: %d", k, len(v)))
			}
		}
	}
	return strings.Join(parts, " · ")
}

// State is GET /api/v1/admin/pibs/{pib}/state?at=&id=: the Pib's rows in every projection table (theirs
// by pib_id, their runs' by run_id) as a replay of every event up to at (default now) builds them,
// (or up to the event id, on every topic), in temporary tables of a transaction that is rolled back:
// nothing live changes.
// ponytail: a whole replay per request (seconds today); a snapshot to start from when it gets slow.
func (h history) State(w http.ResponseWriter, r *http.Request) {
	pib, ok := pibParam(w, r)
	if !ok {
		return
	}
	at, err := timeParam(r, "at")
	if err != nil {
		web.Error(w, http.StatusBadRequest, "at is an RFC 3339 time")
		return
	}
	if at.IsZero() {
		at = time.Now()
	}
	until := fmt.Sprintf("%d-%d", at.UnixMilli(), uint64(math.MaxUint64))
	if id := r.URL.Query().Get("id"); id != "" { // just after this event (its time is its writer's, its id later)
		until = id
	}
	rows, err := stateAt(r.Context(), h.db, h.rdb, h.cfg, pib, until)
	if err != nil {
		web.Error(w, http.StatusInternalServerError, "state: "+err.Error())
		return
	}
	web.JSON(w, http.StatusOK, map[string]any{"at": at, "tables": rows})
}

// projectionTables is every reader's tables, sorted.
func projectionTables() []string {
	var ts []string
	for _, t := range replayTables {
		ts = append(ts, t...)
	}
	slices.Sort(ts)
	return slices.Compact(ts)
}

// stateAt rebuilds every projection up to the stream id until in temporary tables shadowing the real ones (pg_temp
// comes first in the search path), and returns pib's rows by table.
func stateAt(ctx context.Context, db *pgxpool.Pool, rdb *redis.Client, cfg config.Config, pib int64, until string) (map[string]json.RawMessage, error) {
	readers, err := rebuilders(db, rdb, cfg)
	if err != nil {
		return nil, err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(context.Background()) //nolint:errcheck // always: it only ever reads
	var schema string
	if err := tx.QueryRow(ctx, "SELECT current_schema()").Scan(&schema); err != nil {
		return nil, err
	}
	tables := projectionTables()
	for _, t := range tables {
		id := pgx.Identifier{t}.Sanitize()
		if _, err := tx.Exec(ctx, "CREATE TEMP TABLE "+id+" (LIKE "+pgx.Identifier{schema, t}.Sanitize()+" INCLUDING ALL)"); err != nil {
			return nil, fmt.Errorf("%s: %w", t, err)
		}
	}
	if _, err := tx.Exec(ctx, "CREATE TRIGGER pibs_handle BEFORE INSERT ON pg_temp.pibs FOR EACH ROW EXECUTE FUNCTION "+
		pgx.Identifier{schema, "pibs_handle"}.Sanitize()+"()"); err != nil {
		return nil, err
	}
	for _, r := range readers {
		if _, err := r.Rebuild(ctx, tx, rdb, until); err != nil {
			return nil, err
		}
	}
	out := map[string]json.RawMessage{}
	for _, t := range tables {
		var where string
		switch {
		case t == "pibs":
			where = "id = $1"
		case hasColumn(ctx, tx, schema, t, "pib_id"):
			where = "pib_id = $1"
		case hasColumn(ctx, tx, schema, t, "run_id"):
			where = "run_id IN (SELECT id FROM runs WHERE pib_id = $1)"
		default:
			continue
		}
		var rows json.RawMessage
		if err := tx.QueryRow(ctx, "SELECT coalesce(jsonb_agg(to_jsonb(x)), '[]') FROM "+pgx.Identifier{t}.Sanitize()+" x WHERE "+where, pib).
			Scan(&rows); err != nil {
			return nil, fmt.Errorf("%s: %w", t, err)
		}
		out[t] = rows
	}
	return out, nil
}

func hasColumn(ctx context.Context, tx pgx.Tx, schema, table, col string) bool {
	var ok bool
	_ = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = $1 AND table_name = $2
		AND column_name = $3)`, schema, table, col).Scan(&ok)
	return ok
}
