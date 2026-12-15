package watch_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
	"github.com/tomassirio/PPPPv3/backend/internal/watch"
)

type said struct {
	side runs.Side
	pib  int64
	text string
}

// world is a watch service on real Postgres and Redis; the tick, who played and who is online are
// the test's.
type world struct {
	t      *testing.T
	db     *pgxpool.Pool
	s      *watch.Service
	tick   time.Time
	feed   *feed.Service
	said   []said
	online map[int64]bool
	asks   map[int64]time.Time // open help requests
}

func newWorld(t *testing.T) *world {
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ps := pibs.New(db)
	w := &world{t: t, db: db, tick: time.Now(), feed: feed.New(db), online: map[int64]bool{}, asks: map[int64]time.Time{}}
	w.s = watch.New(db, testkit.Redis(t), runs.New(db, cs, ps), ps)
	w.s.On = true
	w.s.Tick = func(context.Context) (time.Time, error) { return w.tick, nil }
	w.s.Played = w.feed.Played
	w.s.Announce = func(_ context.Context, side runs.Side, pib int64, text string) error {
		w.said = append(w.said, said{side, pib, text})
		return nil
	}
	w.s.Playing = func(pib int64) bool { return w.online[pib] }
	w.s.Intel = func(_ context.Context, r runs.Run) (any, error) { return map[string]any{"run": r.ID}, nil }
	w.s.Help = func(_ context.Context, pibs []int64) (map[int64]time.Time, error) {
		out := map[int64]time.Time{}
		for _, p := range pibs {
			if at, ok := w.asks[p]; ok {
				out[p] = at
			}
		}
		return out, nil
	}
	return w
}

// pib makes a Pib with an Emerald run on side whose console reports now; played: something happened
// in their game (a new map), else the console only sat there (its progress refreshed, no event).
func (w *world) pib(name string, side runs.Side, played bool) int64 {
	var pib, run int64
	err := w.db.QueryRow(context.Background(), `WITH p AS (INSERT INTO pibs (email, name) VALUES ($1 || '@x.io', $1) RETURNING id),
		c AS (INSERT INTO cartridges (game, revision, sha1) VALUES ('emerald', '1.0', $1) RETURNING id)
		INSERT INTO runs (pib_id, cartridge_id, game, side) SELECT p.id, c.id, 'emerald', $2 FROM p, c RETURNING pib_id, id`,
		name, side).Scan(&pib, &run)
	if err != nil {
		w.t.Fatal(err)
	}
	var ev []gen3.Event
	if played {
		ev = []gen3.Event{{Kind: "map", Data: map[string]any{"group": 0, "num": 10}}}
	}
	if err := w.feed.Record(context.Background(), run, gen3.Snapshot{}, ev); err != nil {
		w.t.Fatal(err)
	}
	return pib
}

func (w *world) target(side runs.Side) int64 {
	w.t.Helper()
	pib, ok, err := w.s.Target(context.Background(), side)
	if err != nil {
		w.t.Fatal(err)
	}
	if !ok {
		return 0
	}
	return pib
}

func (w *world) pick() {
	w.t.Helper()
	if err := w.s.Pick(context.Background()); err != nil {
		w.t.Fatal(err)
	}
}

func TestPick(t *testing.T) {
	w := newWorld(t)
	ana := w.pib("ana", runs.Magma, true)
	w.pib("mo", runs.Magma, false) // an idle console: never a target
	jo, kai := w.pib("jo", runs.Aqua, true), w.pib("kai", runs.Aqua, true)
	w.pib("lee", runs.Aqua, false)

	w.pick()
	first := w.target(runs.Magma)
	if first != jo && first != kai {
		t.Fatalf("magma's target %d: want jo or kai", first)
	}
	if w.target(runs.Aqua) != ana {
		t.Fatalf("aqua's target %d: want ana", w.target(runs.Aqua))
	}
	if len(w.said) != 2 {
		t.Fatalf("announced %+v", w.said)
	}
	for _, s := range w.said {
		want := map[runs.Side]string{runs.Magma: "Today's spy target: " + map[int64]string{jo: "jo", kai: "kai"}[first] + " (Aqua)",
			runs.Aqua: "Today's spy target: ana (Magma)"}[s.side]
		if s.text != want || s.pib != w.target(s.side) {
			t.Fatalf("announced %+v, want %q", s, want)
		}
	}
	w.pick() // the same tick again: nothing new
	if len(w.said) != 2 {
		t.Fatalf("picked twice: %+v", w.said)
	}

	// The next day avoids the last 7 days' targets while anyone else qualifies.
	w.tick = w.tick.Add(24 * time.Hour)
	w.pick()
	if second := w.target(runs.Magma); second == first || (second != jo && second != kai) {
		t.Fatalf("day 2 magma: %d after %d", second, first)
	}
	if w.target(runs.Aqua) != ana {
		t.Fatal("day 2 aqua: ana is the only one who played")
	}

	// Nobody played in the 3 days before: no target that day, and yesterday's is gone.
	w.tick = w.tick.Add(4 * 24 * time.Hour)
	w.pick()
	if w.target(runs.Magma) != 0 || w.target(runs.Aqua) != 0 {
		t.Fatal("a target with nobody playing")
	}

	// PPPP_SPY off: no pick.
	w.s.On = false
	w.tick = time.Now()
	w.tick = w.tick.Add(24 * time.Hour)
	w.pick()
	if w.target(runs.Magma) != 0 || w.target(runs.Aqua) != 0 {
		t.Fatal("picked with the spy off")
	}
}

func TestMayAndWall(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	ana, mo := w.pib("ana", runs.Magma, true), w.pib("mo", runs.Magma, true)
	jo := w.pib("jo", runs.Aqua, true)
	kai := w.pib("kai", runs.Aqua, false)
	var none int64
	if err := w.db.QueryRow(ctx, "INSERT INTO pibs (email, name) VALUES ('no@x.io', 'no') RETURNING id").Scan(&none); err != nil {
		t.Fatal(err)
	}
	w.pick() // magma spies on jo, aqua on ana or mo
	may := func(me, pib int64, ok, spy bool) {
		t.Helper()
		gotOK, gotSpy, err := w.s.May(ctx, me, pib)
		if err != nil || gotOK != ok || gotSpy != spy {
			t.Fatalf("May(%d, %d) = %v %v %v, want %v %v", me, pib, gotOK, gotSpy, err, ok, spy)
		}
	}
	may(ana, mo, true, false) // a teammate
	may(ana, jo, true, true)  // today's target
	may(ana, kai, false, false)
	may(none, mo, false, false) // no run
	may(ana, none, false, false)
	w.tick = w.tick.Add(24 * time.Hour) // a tick with no pick yet: yesterday's target is over
	may(ana, jo, false, false)
	w.tick = w.tick.Add(-24 * time.Hour)

	w.online[mo] = true
	at := time.Now().Truncate(time.Millisecond)
	if err := w.s.SaveStill(ctx, jo, []byte("PNG"), at); err != nil {
		t.Fatal(err)
	}
	until := at.Add(15 * time.Minute)
	w.asks[mo], w.asks[jo] = until, until // the spy target's request is their side's business
	wall, err := w.s.Wall(ctx, ana)
	if err != nil {
		t.Fatal(err)
	}
	if len(wall) != 2 || wall[0].Pib != mo || !wall[0].Online || wall[0].Spy || wall[0].Handle != "mo" || wall[0].Side != runs.Magma ||
		wall[0].Help == nil || !wall[0].Help.Equal(until) ||
		wall[1].Pib != jo || !wall[1].Spy || wall[1].Online || wall[1].LastSeen == nil || !wall[1].LastSeen.Equal(at) || wall[1].Game != carts.GameEmerald ||
		wall[1].Help != nil {
		t.Fatalf("wall = %+v", wall)
	}

	// The handlers: 403 for a Pib you may not watch.
	h := watch.Handlers{S: w.s, PibOf: func(context.Context) int64 { return ana }}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /watch", h.Wall)
	mux.HandleFunc("GET /watch/{pib}/intel", h.Intel)
	mux.HandleFunc("GET /watch/{pib}/last.png", h.Last)
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		return rec
	}
	id := func(p int64) string { return strconv.FormatInt(p, 10) }
	if r := get("/watch/" + id(kai) + "/intel"); r.Code != http.StatusForbidden {
		t.Fatalf("kai's intel: %d", r.Code)
	}
	if r := get("/watch/" + id(kai) + "/last.png"); r.Code != http.StatusForbidden {
		t.Fatalf("kai's frame: %d", r.Code)
	}
	if r := get("/watch/" + id(jo) + "/last.png"); r.Code != http.StatusOK || r.Body.String() != "PNG" || r.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("jo's frame: %d %q", r.Code, r.Body.String())
	}
	if r := get("/watch/" + id(mo) + "/last.png"); r.Code != http.StatusNotFound {
		t.Fatalf("mo has no frame yet: %d", r.Code)
	}
	r := get("/watch/" + id(jo) + "/intel")
	var intel map[string]any
	if r.Code != http.StatusOK || json.Unmarshal(r.Body.Bytes(), &intel) != nil || intel["run"] == nil {
		t.Fatalf("jo's intel: %d %s", r.Code, r.Body)
	}
	if r := get("/watch"); r.Code != http.StatusOK {
		t.Fatalf("wall: %d", r.Code)
	}

	// An admin watches anyone.
	admin := true
	h.Admin = func(context.Context) bool { return admin }
	mux = http.NewServeMux()
	mux.HandleFunc("GET /watch/{pib}/intel", h.Intel)
	if r := get("/watch/" + id(kai) + "/intel"); r.Code != http.StatusOK {
		t.Fatalf("kai's intel for an admin: %d", r.Code)
	}
	admin = false
	if r := get("/watch/" + id(kai) + "/intel"); r.Code != http.StatusForbidden {
		t.Fatalf("kai's intel, not an admin: %d", r.Code)
	}
}
