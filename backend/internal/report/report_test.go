package report_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

var day0 = time.Date(2026, 12, 1, 19, 0, 0, 0, time.UTC) // a tick

// world is a report service whose latest tick is *tick (ticks a day apart), with Pibs who have runs.
type world struct {
	s    *report.Service
	db   *pgxpool.Pool
	tick *time.Time
	pib  map[string]int64
	rank int // Standing's answer
}

func newWorld(t *testing.T, names ...string) *world {
	t.Helper()
	ctx := context.Background()
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ('ruby', '1.0', 'r')"); err != nil {
		t.Fatal(err)
	}
	ps := pibs.New(db)
	rs := runs.New(db, cs, ps)
	// Even sides, so three Ruby Pibs can all start.
	rs.Strength = func(context.Context) (map[runs.Side]float64, error) {
		return map[runs.Side]float64{runs.Magma: 1, runs.Aqua: 1}, nil
	}
	tick := day0
	w := &world{s: report.New(db, rs, ps), db: db, tick: &tick, pib: map[string]int64{}, rank: 5}
	w.s.Tick = func(context.Context) (time.Time, error) { return *w.tick, nil }
	w.s.NextTick = func(t time.Time) time.Time { return t.AddDate(0, 0, 1) }
	w.s.Standing = func(context.Context, int64) (int, string, bool) { return w.rank, "Magma Youngster", true }
	w.s.Night = func(_ context.Context, pib int64, side runs.Side) (report.Night, error) {
		n := report.Night{Tick: *w.tick, Prev: w.tick.AddDate(0, 0, -1), Tipped: []string{}}
		if pib == w.pib["ana"] {
			n.Points, n.Tipped = 12.5, []string{"Route 104"}
		}
		return n, nil
	}
	for _, n := range names {
		p, err := ps.Ensure(ctx, n+"@x.io", n)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := rs.Start(ctx, p.ID, "", carts.GameRuby); err != nil {
			t.Fatal(err)
		}
		w.pib[n] = p.ID
	}
	return w
}

func (w *world) gifts(t *testing.T, pib int64) (n int) {
	t.Helper()
	gs, err := w.s.Pending(context.Background(), pib)
	if err != nil {
		t.Fatal(err)
	}
	return len(gs)
}

// TestClaim: the calendar counts claims, the streak counts ticks in a row and pays a bonus on its
// 7th; a missed tick resets the streak, never the day; a tick pays once.
func TestClaim(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, "ana")
	ana := w.pib["ana"]
	claim := func() report.Reward {
		t.Helper()
		r, err := w.s.Claim(ctx, ana, nil)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	for i := 1; i <= 7; i++ {
		r := claim()
		if r.Day != i || r.Streak != i || !r.Claimed || r.Qty < 1 || r.Name == "" || (r.Bonus != nil) != (i == 7) {
			t.Fatalf("claim %d = %+v", i, r)
		}
		*w.tick = w.tick.AddDate(0, 0, 1)
	}
	if n := w.gifts(t, ana); n != 8 { // 7 days and the bonus
		t.Fatalf("%d gifts, want 8", n)
	}
	*w.tick = w.tick.AddDate(0, 0, 1) // a tick missed
	if r := claim(); r.Day != 8 || r.Streak != 1 || r.Bonus != nil {
		t.Fatalf("after a missed tick = %+v", r)
	}
	if _, err := w.s.Claim(ctx, ana, nil); !errors.Is(err, report.ErrClaimed) {
		t.Fatalf("the same tick again: %v", err)
	}

	// Two tabs at once: one claim pays.
	*w.tick = w.tick.AddDate(0, 0, 1)
	before := w.gifts(t, ana)
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for range 8 {
		wg.Go(func() {
			_, err := w.s.Claim(ctx, ana, nil)
			errs <- err
		})
	}
	wg.Wait()
	close(errs)
	paid := 0
	for err := range errs {
		switch {
		case err == nil:
			paid++
		case !errors.Is(err, report.ErrClaimed):
			t.Fatal(err)
		}
	}
	if paid != 1 || w.gifts(t, ana)-before != 1 {
		t.Fatalf("%d claims paid, %d gifts", paid, w.gifts(t, ana)-before)
	}

	// A Pib without a run claims nothing.
	if _, err := w.s.Claim(ctx, 999, nil); !errors.Is(err, runs.ErrNoRun) {
		t.Fatalf("no run: %v", err)
	}
}

// TestReport: the reward before and after the claim, your day against your last claim, newcomers.
func TestReport(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, "ana", "bo")
	ana, bo := w.pib["ana"], w.pib["bo"]
	if _, err := w.db.Exec(ctx, "UPDATE runs SET started_at = $1 WHERE pib_id = $2", day0.Add(-time.Hour), bo); err != nil {
		t.Fatal(err)
	}
	w.s.Firsts = func(_ context.Context, from, to time.Time) ([]report.First, error) {
		return []report.First{{Pib: bo, Name: "bo", Side: runs.Magma, Species: 359, SpeciesName: "ABSOL"}}, nil
	}

	r, err := w.s.Report(ctx, ana, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Reward.Claimed || r.Reward.Day != 1 || r.You == nil || r.You.Points != 12.5 || r.You.Rank != 5 || r.You.RankDelta != 0 ||
		r.You.Title != "" || len(r.Crowd.Newcomers) != 1 || r.Crowd.Newcomers[0].Name != "bo" || len(r.Crowd.Firsts) != 1 {
		t.Fatalf("report = %+v you %+v", r, r.You)
	}
	if r, _ := w.s.Report(ctx, bo, nil); r.You != nil {
		t.Fatalf("bo did not play: you = %+v", r.You)
	}
	paid, err := w.s.Claim(ctx, ana, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r, _ := w.s.Report(ctx, ana, nil); !r.Reward.Claimed || r.Reward.Grant != paid.Grant {
		t.Fatalf("after the claim: %+v, paid %+v", r.Reward, paid)
	}

	// The next tick: up two places since the claim, and a new title.
	*w.tick = w.tick.AddDate(0, 0, 1)
	w.rank = 3
	w.s.Standing = func(context.Context, int64) (int, string, bool) { return w.rank, "Magma Bug Catcher", true }
	r, err = w.s.Report(ctx, ana, nil)
	if err != nil || r.You.RankDelta != 2 || r.You.Title != "Magma Bug Catcher" || r.Reward.Day != 2 || r.Reward.Streak != 2 ||
		len(r.Crowd.Newcomers) != 0 {
		t.Fatalf("day 2 = %+v you %+v %v", r, r.You, err)
	}
	// A preview (dev tools) shows another day, and claiming it pays that day.
	if r, _ := w.s.Report(ctx, ana, &report.Preview{Day: 7, Streak: 7}); r.Reward.Day != 7 || r.Reward.Bonus == nil {
		t.Fatalf("preview = %+v", r.Reward)
	}
	if rw, err := w.s.Claim(ctx, ana, &report.Preview{Day: 7, Streak: 7}); err != nil || rw.Day != 7 || rw.Bonus == nil {
		t.Fatalf("claimed preview = %+v %v", rw, err)
	}
}

// TestHandlers: the codes, the dev preview only with dev tools, and Reset letting the tick pay again.
func TestHandlers(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, "ana")
	ana := w.pib["ana"]
	do := func(h report.Handlers, f func(report.Handlers) http.HandlerFunc, pib int64, query string) (int, string) {
		h.S, h.PibOf = w.s, func(context.Context) int64 { return pib }
		rec := httptest.NewRecorder()
		f(h)(rec, httptest.NewRequest("GET", "/"+query, nil))
		return rec.Code, rec.Body.String()
	}
	get := func(h report.Handlers) http.HandlerFunc { return h.Report }
	claim := func(h report.Handlers) http.HandlerFunc { return h.Claim }
	reset := func(h report.Handlers) http.HandlerFunc { return h.Reset }
	prod, dev := report.Handlers{}, report.Handlers{Dev: true}

	if code, _ := do(prod, get, 999, ""); code != 404 {
		t.Errorf("no run: %d", code)
	}
	if _, body := do(prod, get, ana, "?day=7&streak=7"); !strings.Contains(body, `"day":1,`) || !strings.Contains(body, `"bonus":null`) {
		t.Errorf("a preview without dev tools: %s", body)
	}
	if _, body := do(dev, get, ana, "?day=7&streak=7"); !strings.Contains(body, `"day":7,`) || strings.Contains(body, `"bonus":null`) {
		t.Errorf("a dev preview: %s", body)
	}
	if code, body := do(prod, claim, ana, ""); code != 200 || !strings.Contains(body, `"claimed":true`) {
		t.Errorf("claim = %d %s", code, body)
	}
	if code, _ := do(prod, claim, ana, ""); code != 409 {
		t.Errorf("claim again = %d", code)
	}
	// One gift landed, then a reset: the claim and the undelivered gifts go, the delivered stay.
	gs, _ := w.s.Pending(ctx, ana)
	if err := w.s.Delivered(ctx, gs[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := w.db.Exec(ctx, "INSERT INTO gifts (pib_id, tick, item, qty) VALUES ($1, $2, 4, 1)", ana, *w.tick); err != nil {
		t.Fatal(err)
	}
	if code, _ := do(dev, reset, ana, ""); code != 204 || w.gifts(t, ana) != 0 {
		t.Fatalf("reset = %d, %d gifts pending", code, w.gifts(t, ana))
	}
	var delivered int
	if err := w.db.QueryRow(ctx, "SELECT count(*) FROM gifts WHERE delivered_at IS NOT NULL").Scan(&delivered); err != nil || delivered != 1 {
		t.Fatalf("delivered gifts after a reset: %d %v", delivered, err)
	}
	if code, body := do(prod, claim, ana, ""); code != 200 || !strings.Contains(body, fmt.Sprintf(`"day":%d,`, 1)) {
		t.Errorf("claim after a reset = %d %s", code, body)
	}
	// Before the first tick: 404.
	w.s.Night = func(context.Context, int64, runs.Side) (report.Night, error) { return report.Night{}, report.ErrNoTick }
	if code, _ := do(prod, get, ana, ""); code != 404 {
		t.Errorf("no tick: %d", code)
	}
}

// TestSeasonPrizes: the first report after a season closed opens with its finale; Claim pays the
// winners' Pokémon with the day's reward, once; a draw pays Master Balls; under 1 point, the loser
// and a season without prizes pay nothing; a Grand Champion's Pib picks one pack, once.
func TestSeasonPrizes(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, "ana", "bo", "cy")
	ana, bo, cy := w.pib["ana"], w.pib["bo"], w.pib["cy"]
	type earn struct {
		side runs.Side
		pts  float64
	}
	earned := map[int64]earn{ana: {runs.Magma, 10}, bo: {runs.Aqua, 10}, cy: {runs.Magma, 0.5}}
	var seasons []report.Season
	w.s.Seasons = func(context.Context) ([]report.Season, error) { return seasons, nil }
	w.s.Earned = func(_ context.Context, pib int64, _, _ time.Time) (runs.Side, float64, error) {
		return earned[pib].side, earned[pib].pts, nil
	}
	w.s.MVPs = func(context.Context, time.Time, time.Time) (map[runs.Side]*report.Who, error) {
		return map[runs.Side]*report.Who{runs.Magma: {Pib: ana, Name: "ana", Side: runs.Magma, Points: 10}}, nil
	}
	closed := func(n, pos int, winner runs.Side, grand string, prized bool) {
		seasons = append([]report.Season{{N: n, Cycle: 1, Pos: pos, From: w.tick.AddDate(0, 0, -7), To: *w.tick,
			Share: map[runs.Side]float64{runs.Magma: 0.4, runs.Aqua: 0.3}, Winner: winner, Grand: grand, Prized: prized,
			CycleFrom: w.tick.AddDate(0, 0, -7*pos)}}, seasons...)
	}
	rep := func(pib int64) report.Report {
		t.Helper()
		r, err := w.s.Report(ctx, pib, nil)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	mons := func(pib int64) (out []uint16) {
		t.Helper()
		gs, err := w.s.Pending(ctx, pib)
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range gs {
			if g.Species != 0 {
				out = append(out, g.Species)
				if g.Level != 5 || g.Qty != 1 {
					t.Fatalf("prize gift %+v", g)
				}
			} else if g.Item == 1 {
				out = append(out, 0) // a Master Ball
			}
		}
		return
	}

	// No season closed yet: no finale.
	if r := rep(ana); r.Finale != nil || r.Pack != nil || r.Reward.Prize != nil {
		t.Fatalf("before any season: %+v %+v", r.Finale, r.Pack)
	}
	// Season 1 closes, Magma wins: Ana's prize is Mew; Bo lost; Cy earned under 1 point.
	closed(1, 1, runs.Magma, "", true)
	r := rep(ana)
	if r.Finale == nil || r.Finale.Season.N != 1 || r.Finale.MVP[runs.Magma].Pib != ana || r.Finale.Prize == nil ||
		r.Finale.Prize.Species != 151 || r.Finale.Prize.Name != "Mew" || r.Finale.Prize.Level != 5 || r.Reward.Prize == nil {
		t.Fatalf("ana's finale = %+v", r.Finale)
	}
	if r := rep(bo); r.Finale == nil || r.Finale.Prize != nil {
		t.Fatalf("bo's finale = %+v", r.Finale)
	}
	if r := rep(cy); r.Finale == nil || r.Finale.Prize != nil {
		t.Fatalf("cy's finale = %+v", r.Finale)
	}
	for _, pib := range []int64{ana, bo, cy} {
		if rw, err := w.s.Claim(ctx, pib, nil); err != nil || (rw.Prize != nil) != (pib == ana) {
			t.Fatalf("claim %d = %+v %v", pib, rw, err)
		}
	}
	if m := mons(ana); len(m) != 1 || m[0] != 151 {
		t.Fatalf("ana's prizes %v", m)
	}
	if r := rep(ana); r.Finale == nil || !r.Reward.Claimed || r.Reward.Prize == nil { // the replay still shows it
		t.Fatalf("replay = %+v", r.Finale)
	}
	// The next tick: the season is old news, and nothing pays twice.
	*w.tick = w.tick.AddDate(0, 0, 1)
	if r := rep(ana); r.Finale != nil {
		t.Fatalf("a day later: %+v", r.Finale)
	}
	if rw, err := w.s.Claim(ctx, ana, nil); err != nil || rw.Prize != nil || len(mons(ana)) != 1 {
		t.Fatalf("a day later: %+v %v", rw, err)
	}

	// Season 2 is a draw: a Master Ball for both sides' participants.
	*w.tick = w.tick.AddDate(0, 0, 6)
	closed(2, 2, "", "", true)
	for _, pib := range []int64{ana, bo} {
		if rw, err := w.s.Claim(ctx, pib, nil); err != nil || rw.Prize == nil || rw.Prize.Item != 1 || rw.Prize.Name != "Master Ball" {
			t.Fatalf("draw claim %d = %+v %v", pib, rw.Prize, err)
		}
	}
	if m := mons(bo); len(m) != 1 || m[0] != 0 {
		t.Fatalf("bo's prizes %v", m)
	}

	// A season past the cycle pays nothing.
	*w.tick = w.tick.AddDate(0, 0, 7)
	closed(3, 3, runs.Magma, "", false)
	if r := rep(ana); r.Finale == nil || r.Finale.Prize != nil {
		t.Fatalf("unprized finale = %+v", r.Finale)
	}

	// Ana misses Season 4's report (Magma wins: Deoxys); Season 5 makes Magma Grand Champion. The
	// finale owes her Deoxys too, and her claim pays both: being away loses no prize.
	*w.tick = w.tick.AddDate(0, 0, 7)
	closed(4, 4, runs.Magma, "", true)
	*w.tick = w.tick.AddDate(0, 0, 7)
	closed(5, 5, runs.Magma, "magma", true)
	if r := rep(ana); r.Pack == nil || r.Pack.Season != 5 || len(r.Pack.Packs) != 4 || r.Finale.Prize.Name != "Mewtwo" ||
		len(r.Finale.Earlier) != 1 || r.Finale.Earlier[0].Name != "Deoxys" {
		t.Fatalf("ana's pack = %+v, prize %+v, earlier %+v", r.Pack, r.Finale.Prize, r.Finale.Earlier)
	}
	paid := len(mons(ana))
	if _, err := w.s.Claim(ctx, ana, nil); err != nil {
		t.Fatal(err)
	}
	if m := mons(ana); len(m) != paid+2 || m[len(m)-2] != 386 || m[len(m)-1] != 150 {
		t.Fatalf("ana's prizes after being away %v", m)
	}
	if r := rep(bo); r.Pack != nil {
		t.Fatalf("bo's pack = %+v", r.Pack)
	}
	if _, err := w.s.Pick(ctx, bo, "birds"); !errors.Is(err, report.ErrNoPack) {
		t.Fatalf("bo picks: %v", err)
	}
	if _, err := w.s.Pick(ctx, ana, "pikachu"); !errors.Is(err, report.ErrBadPack) {
		t.Fatalf("a bad pack: %v", err)
	}
	before := len(mons(ana))
	if p, err := w.s.Pick(ctx, ana, "birds"); err != nil || len(p.Mons) != 3 || len(mons(ana)) != before+3 {
		t.Fatalf("ana picks = %+v %v", p, err)
	}
	if _, err := w.s.Pick(ctx, ana, "dogs"); !errors.Is(err, report.ErrPicked) {
		t.Fatalf("a second pick: %v", err)
	}
	if r := rep(ana); r.Pack != nil {
		t.Fatalf("picked, still offered: %+v", r.Pack)
	}
	// Feats (achievements): Ana claimed two ticks in a row, won seasons and is a Grand Champion; Bo only
	// drew; Cy earned too little.
	for _, c := range []struct {
		pib  int64
		want string
	}{{ana, "2 true true"}, {bo, "1 false false"}, {cy, "1 false false"}} {
		streak, err := w.s.Streak(ctx, c.pib)
		if err != nil {
			t.Fatal(err)
		}
		won, grand, err := w.s.Feats(ctx, c.pib)
		if got := fmt.Sprint(streak, won, grand); err != nil || got != c.want {
			t.Errorf("feats of %d = %s %v, want %s", c.pib, got, err, c.want)
		}
	}
}
