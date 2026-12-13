package help_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/help"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

type alert struct {
	pib       int64
	text, ref string
}

type world struct {
	t      *testing.T
	db     *pgxpool.Pool
	rdb    *redis.Client
	s      *help.Service
	alerts []alert
	sent   map[int64][]map[string]any
}

func newWorld(t *testing.T) *world {
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ps := pibs.New(db)
	w := &world{t: t, db: db, rdb: testkit.Redis(t), sent: map[int64][]map[string]any{}}
	w.s = help.New(w.rdb, runs.New(db, cs, ps), ps)
	w.s.Zone = func(context.Context, runs.Run) string { return "Route 104" }
	w.s.Alert = func(_ context.Context, pib int64, text, ref string) error {
		w.alerts = append(w.alerts, alert{pib, text, ref})
		return nil
	}
	w.s.Send = func(pib int64, v any) { w.sent[pib] = append(w.sent[pib], v.(map[string]any)) }
	return w
}

// pib makes a Pib in mode with an Emerald run on side ("": no run).
func (w *world) pib(handle, mode string, side runs.Side) int64 {
	ctx := context.Background()
	var pib int64
	if err := w.db.QueryRow(ctx, "INSERT INTO pibs (email, name, handle, mode) VALUES (lower($1) || '@x.io', $1, $1, $2) RETURNING id",
		handle, mode).Scan(&pib); err != nil {
		w.t.Fatal(err)
	}
	if side == "" {
		return pib
	}
	if _, err := w.db.Exec(ctx, `WITH c AS (INSERT INTO cartridges (game, revision, sha1) VALUES ('emerald', '1.0', $1) RETURNING id)
		INSERT INTO runs (pib_id, cartridge_id, game, side) SELECT $2, c.id, 'emerald', $3 FROM c`, handle, pib, side); err != nil {
		w.t.Fatal(err)
	}
	return pib
}

func TestAsk(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	rookie := w.pib("ROO", "rookie", runs.Magma)
	mate := w.pib("MATE", "experienced", runs.Magma)
	foe := w.pib("FOE", "experienced", runs.Aqua)
	runless := w.pib("NEW", "rookie", "")

	if err := w.s.Mark(ctx, foe, rookie, help.Mark{Kind: "tap", Points: [][2]float64{{0.5, 0.5}}}); !errors.Is(err, help.ErrNotMate) {
		t.Errorf("foe marks, nothing open: %v", err) // not 404: the other side cannot probe
	}
	if _, err := w.s.Ask(ctx, mate); !errors.Is(err, help.ErrNotRookie) {
		t.Errorf("experienced asks: %v", err)
	}
	if _, err := w.s.Ask(ctx, runless); !errors.Is(err, help.ErrNoRun) {
		t.Errorf("no run asks: %v", err)
	}
	if _, ok, _ := w.s.Open(ctx, rookie); ok {
		t.Fatal("open before asking")
	}
	req, err := w.s.Ask(ctx, rookie)
	if err != nil {
		t.Fatal(err)
	}
	if req.Pib != rookie || req.Handle != "ROO" || req.Side != runs.Magma || req.Zone != "Route 104" ||
		time.Until(req.Until) < 14*time.Minute {
		t.Errorf("request %+v", req)
	}
	// The side's bell (the Rookie left out), and every tab of the side; never the other side.
	if len(w.alerts) != 1 || w.alerts[0] != (alert{mate, "ROO needs help in Route 104", strconv.FormatInt(rookie, 10)}) {
		t.Errorf("alerts %+v", w.alerts)
	}
	if len(w.sent[mate]) != 1 || w.sent[mate][0]["t"] != "help" || w.sent[mate][0]["open"] != true || len(w.sent[rookie]) != 1 || len(w.sent[foe]) != 0 {
		t.Errorf("sent %+v", w.sent)
	}
	got, ok, err := w.s.Open(ctx, rookie)
	if err != nil || !ok || !got.Until.Equal(req.Until) {
		t.Errorf("open %+v %v %v", got, ok, err)
	}
	if ttl := w.rdb.TTL(ctx, "help:pib:"+strconv.FormatInt(rookie, 10)).Val(); ttl <= 14*time.Minute || ttl > 15*time.Minute {
		t.Errorf("ttl %v", ttl)
	}
	if many, err := w.s.OpenMany(ctx, []int64{mate, rookie}); err != nil || len(many) != 1 || !many[rookie].Equal(req.Until) {
		t.Errorf("open many %v %v", many, err)
	}

	// Asking again while open: the same request, nobody told twice.
	again, err := w.s.Ask(ctx, rookie)
	if err != nil || !again.Until.Equal(req.Until) || len(w.alerts) != 1 || len(w.sent[mate]) != 1 {
		t.Errorf("ask while open: %+v %v, %d alerts", again, err, len(w.alerts))
	}

	// One every 5 minutes, even after Done.
	if err := w.s.Done(ctx, rookie); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := w.s.Open(ctx, rookie); ok {
		t.Error("open after done")
	}
	if last := w.sent[mate][len(w.sent[mate])-1]; last["open"] != false {
		t.Errorf("done sent %+v", last)
	}
	if _, err := w.s.Ask(ctx, rookie); !errors.Is(err, help.ErrCooldown) {
		t.Errorf("again: %v", err)
	}
	if at := w.s.Cooldown(ctx, rookie); time.Until(at) < 4*time.Minute {
		t.Errorf("cooldown ends %v", at)
	}
	// Expired: the key's TTL ran out.
	w.rdb.Del(ctx, "help:cool:"+strconv.FormatInt(rookie, 10))
	if _, err := w.s.Ask(ctx, rookie); err != nil {
		t.Fatal(err)
	}
	w.rdb.PExpire(ctx, "help:pib:"+strconv.FormatInt(rookie, 10), time.Millisecond)
	time.Sleep(5 * time.Millisecond)
	if _, ok, _ := w.s.Open(ctx, rookie); ok {
		t.Error("open after expiry")
	}
}

// TestAskMentors: the Rookie's mentors read "Your pupil ROO needs help in Route 104"; other teammates the plain words.
func TestAskMentors(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	rookie := w.pib("ROO", "rookie", runs.Magma)
	mentor := w.pib("MEN", "experienced", runs.Magma)
	mate := w.pib("MATE", "experienced", runs.Magma)
	w.s.Mentors = func(_ context.Context, pupil int64) []int64 {
		if pupil != rookie {
			t.Fatalf("mentors of %d", pupil)
		}
		return []int64{mentor}
	}
	if _, err := w.s.Ask(ctx, rookie); err != nil {
		t.Fatal(err)
	}
	ref := strconv.FormatInt(rookie, 10)
	want := []alert{{mentor, "Your pupil ROO needs help in Route 104", ref}, {mate, "ROO needs help in Route 104", ref}}
	if len(w.alerts) != 2 || w.alerts[0] != want[0] || w.alerts[1] != want[1] {
		t.Errorf("alerts %+v", w.alerts)
	}
}

func TestMark(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	rookie := w.pib("ROO", "rookie", runs.Magma)
	mate := w.pib("MATE", "experienced", runs.Magma)
	foe := w.pib("FOE", "experienced", runs.Aqua)
	tap := help.Mark{Kind: "tap", Points: [][2]float64{{0.5, 0.5}}}

	if err := w.s.Mark(ctx, mate, rookie, tap); !errors.Is(err, help.ErrNotOpen) {
		t.Errorf("no request: %v", err)
	}
	if _, err := w.s.Ask(ctx, rookie); err != nil {
		t.Fatal(err)
	}
	if err := w.s.Mark(ctx, foe, rookie, tap); !errors.Is(err, help.ErrNotMate) {
		t.Errorf("foe: %v", err)
	}
	w.sent = map[int64][]map[string]any{}
	for name, c := range map[string]struct {
		from int64
		m    help.Mark
		want error
	}{
		"foe":         {foe, tap, help.ErrNotMate},
		"self":        {rookie, tap, help.ErrNotMate},
		"no points":   {mate, help.Mark{Kind: "tap"}, help.ErrBadMark},
		"two taps":    {mate, help.Mark{Kind: "tap", Points: [][2]float64{{0, 0}, {1, 1}}}, help.ErrBadMark},
		"short line":  {mate, help.Mark{Kind: "line", Points: [][2]float64{{0, 0}}}, help.ErrBadMark},
		"long line":   {mate, help.Mark{Kind: "line", Points: make([][2]float64, 65)}, help.ErrBadMark},
		"off screen":  {mate, help.Mark{Kind: "tap", Points: [][2]float64{{1.2, 0.5}}}, help.ErrBadMark},
		"other kind":  {mate, help.Mark{Kind: "circle", Points: [][2]float64{{0, 0}}}, help.ErrBadMark},
		"line of 64":  {mate, help.Mark{Kind: "line", Points: make([][2]float64, 64)}, nil},
		"tap on mine": {mate, tap, nil},
	} {
		if err := w.s.Mark(ctx, c.from, rookie, c.m); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
	// Only the Rookie's tabs get them.
	if len(w.sent) != 1 || len(w.sent[rookie]) != 2 {
		t.Fatalf("sent %+v", w.sent)
	}
	m := w.sent[rookie][1]
	if m["t"] != "mark" || m["from"] != (help.From{Pib: mate, Handle: "MATE", Side: runs.Magma}) {
		t.Errorf("mark %+v", m)
	}
	// 30 per 10 s: two sent, 28 more, then refused.
	for range 28 {
		if err := w.s.Mark(ctx, mate, rookie, tap); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.s.Mark(ctx, mate, rookie, tap); !errors.Is(err, help.ErrTooMany) {
		t.Errorf("31st: %v", err)
	}
}

// The handlers' status codes.
func TestHTTP(t *testing.T) {
	w := newWorld(t)
	rookie := w.pib("ROO", "rookie", runs.Magma)
	mate := w.pib("MATE", "experienced", runs.Magma)
	foe := w.pib("FOE", "experienced", runs.Aqua)
	type ctxKey struct{}
	h := help.Handlers{S: w.s, PibOf: func(ctx context.Context) int64 { return ctx.Value(ctxKey{}).(int64) }}
	do := func(as int64, f http.HandlerFunc, method, body string, pib int64) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/", strings.NewReader(body))
		r = r.WithContext(context.WithValue(r.Context(), ctxKey{}, as))
		r.SetPathValue("pib", strconv.FormatInt(pib, 10))
		rec := httptest.NewRecorder()
		f(rec, r)
		return rec
	}
	tap := `{"kind": "tap", "points": [[0.1, 0.9]]}`
	for i, c := range []struct {
		as   int64
		f    http.HandlerFunc
		m    string
		body string
		want int
	}{
		{rookie, h.Mine, "GET", "", 200},
		{foe, h.Mark, "POST", tap, 403}, // a foe learns nothing of who asks
		{mate, h.Mark, "POST", tap, 404},
		{mate, h.Ask, "POST", "", 403},
		{rookie, h.Ask, "POST", "", 201},
		{rookie, h.Ask, "POST", "", 200}, // still open: the same request
		{mate, h.Mark, "POST", tap, 204},
		{foe, h.Mark, "POST", tap, 403},
		{mate, h.Mark, "POST", `{"kind": "tap", "points": []}`, 400},
		{mate, h.Mark, "POST", `{"kind": "tap", "points": [[0.1, 0.9]], "x": 1}`, 400},
		{rookie, h.Done, "DELETE", "", 204},
		{mate, h.Mark, "POST", tap, 404},
		{rookie, h.Ask, "POST", "", 409}, // cooldown
	} {
		if rec := do(c.as, c.f, c.m, c.body, rookie); rec.Code != c.want {
			t.Errorf("%d: %d %s, want %d", i, rec.Code, rec.Body, c.want)
		}
	}
	if rec := do(rookie, h.Mine, "GET", "", 0); strings.TrimSpace(rec.Body.String()) != "null" {
		t.Errorf("mine after done: %s", rec.Body)
	}
}

// A failing alert never fails an ask whose request is saved; Done tells the side it was opened for
// even when the Rookie's run is gone.
func TestAskAlertFails(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	rookie := w.pib("ROO", "rookie", runs.Magma)
	mate := w.pib("MATE", "experienced", runs.Magma)
	w.s.Alert = func(context.Context, int64, string, string) error { return errors.New("bell down") }
	if _, err := w.s.Ask(ctx, rookie); err != nil {
		t.Fatalf("ask: %v", err)
	}
	if _, ok, _ := w.s.Open(ctx, rookie); !ok || len(w.sent[mate]) != 1 {
		t.Errorf("open %v, sent %+v", ok, w.sent)
	}
	if _, err := w.db.Exec(ctx, "DELETE FROM runs WHERE pib_id = $1", rookie); err != nil {
		t.Fatal(err)
	}
	if err := w.s.Done(ctx, rookie); err != nil {
		t.Fatalf("done without a run: %v", err)
	}
	if last := w.sent[mate][len(w.sent[mate])-1]; last["open"] != false {
		t.Errorf("done sent %+v", last)
	}
}
