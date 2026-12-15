package score_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

type world struct {
	db   *pgxpool.Pool
	s    *score.Service
	ps   *pibs.Service
	rs   *runs.Service
	runs map[string]runs.Run // by name
}

// newWorld has Pibs a (Ruby, Magma), b (Sapphire, Aqua) and c (Emerald, Magma), one run each.
func newWorld(t *testing.T) world {
	t.Helper()
	ctx := context.Background()
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range []string{"ruby", "sapphire", "emerald"} {
		if _, err := db.Exec(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ($1, '1.0', $1)", g); err != nil {
			t.Fatal(err)
		}
	}
	ps := pibs.New(db)
	rs := runs.New(db, cs, ps)
	rs.Strength = func(context.Context) (map[runs.Side]float64, error) {
		return map[runs.Side]float64{runs.Magma: 1, runs.Aqua: 1}, nil
	}
	w := world{db: db, s: score.New(db, rs, ps), ps: ps, rs: rs, runs: map[string]runs.Run{}}
	for _, p := range []struct {
		name string
		side runs.Side
		game carts.Game
	}{{"a", runs.Magma, carts.GameRuby}, {"b", runs.Aqua, carts.GameSapphire}, {"c", runs.Magma, carts.GameEmerald}} {
		pib, err := ps.Ensure(ctx, p.name+"@x.io", p.name)
		if err != nil {
			t.Fatal(err)
		}
		if w.runs[p.name], err = rs.Start(ctx, pib.ID, p.side, p.game); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func ev(kind string, data map[string]any) gen3.Event { return gen3.Event{Kind: kind, Data: data} }

func (w world) record(t *testing.T, name string, snap gen3.Snapshot, events ...gen3.Event) {
	t.Helper()
	if err := w.s.Record(context.Background(), w.runs[name].ID, snap, events); err != nil {
		t.Fatal(err)
	}
}

func (w world) points(t *testing.T, name string) int {
	t.Helper()
	var n int
	if err := w.db.QueryRow(context.Background(), "SELECT coalesce(sum(points), 0) FROM trainer_points WHERE pib_id = $1 AND source NOT LIKE 'achievement%'",
		w.runs[name].PibID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRecordPoints(t *testing.T) {
	w := newWorld(t)
	// Badge 1: 50, and 100 for the server's first. b's Badge 1 is no first.
	w.record(t, "a", gen3.Snapshot{Badges: 1}, ev("badge", map[string]any{"badge": 1.0}))
	w.record(t, "a", gen3.Snapshot{Badges: 1}, ev("badge", map[string]any{"badge": 1.0})) // paid once
	w.record(t, "b", gen3.Snapshot{Badges: 1}, ev("badge", map[string]any{"badge": 1.0}))
	if a, b := w.points(t, "a"), w.points(t, "b"); a != 150 || b != 50 {
		t.Errorf("badge points a %d b %d, want 150 50", a, b)
	}

	// Repeat catches: 20 a day.
	for i := 1; i <= 3; i++ {
		w.record(t, "b", gen3.Snapshot{Captures: uint32(8 * i)}, ev("catch_any", map[string]any{"n": 8.0}))
	}
	if b := w.points(t, "b"); b != 50+20 {
		t.Errorf("b has %d points, want 70: catch_any caps at 20 a day", b)
	}
	w.s.Now = func() time.Time { return time.Now().Add(24 * time.Hour) } // the next day
	w.record(t, "b", gen3.Snapshot{Captures: 30}, ev("catch_any", map[string]any{"n": 6.0}))
	if b := w.points(t, "b"); b != 76 {
		t.Errorf("b has %d points the next day, want 76", b)
	}
	w.s.Now = time.Now

	// Emerald's Tower and Frontier: 280 ever. Ruby's Tower: no cap.
	for m := range 3 {
		w.record(t, "c", gen3.Snapshot{}, ev("tower", map[string]any{"mode": float64(m), "from": 0.0, "to": 50.0}))
	}
	if c := w.points(t, "c"); c != 280 {
		t.Errorf("c has %d points, want 280", c)
	}
	w.record(t, "a", gen3.Snapshot{}, ev("tower", map[string]any{"mode": 0.0, "from": 0.0, "to": 50.0}),
		ev("tower", map[string]any{"mode": 1.0, "from": 0.0, "to": 50.0}), ev("tower", map[string]any{"mode": 2.0, "from": 0.0, "to": 50.0}))
	if a := w.points(t, "a"); a != 150+3*140 {
		t.Errorf("a has %d points, want 570", a)
	}

	// A torn report (11 of a kind) pays nothing.
	var torn []gen3.Event
	for i := range 11 {
		torn = append(torn, ev("trainer", map[string]any{"trainer": float64(i)}))
	}
	w.record(t, "b", gen3.Snapshot{}, torn...)
	if b := w.points(t, "b"); b != 76 {
		t.Errorf("a torn report paid: b has %d", b)
	}
	// Trusted (a veterans Pokédex import, ev:game's dex_import): the same report pays.
	if err := pgx.BeginFunc(context.Background(), w.db, func(tx pgx.Tx) error {
		return w.s.Apply(context.Background(), tx, time.Now(), score.Who{Run: w.runs["b"]}, gen3.Snapshot{}, torn, func() bool { return true })
	}); err != nil {
		t.Fatal(err)
	}
	if b := w.points(t, "b"); b == 76 {
		t.Errorf("a trusted report paid nothing: b has %d", b)
	}
}

func TestRecordScore(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	var told []string
	w.s.OnTitle = func(pib int64, title, grade string) { told = append(told, title+" "+grade) }

	w.record(t, "a", gen3.Snapshot{})
	if len(told) != 0 {
		t.Errorf("the first report told %v", told)
	}
	// Every badge and the Hall of Fame: Story 170, a new title.
	w.record(t, "a", gen3.Snapshot{Badges: 0xFF, GameClear: true, PlayHours: 2})
	// A worse report later keeps the best.
	w.record(t, "a", gen3.Snapshot{PlayHours: 3})
	board, err := w.s.Board(ctx, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(board) != 1 || board[0].Score != 170 || board[0].Badges != 0 || board[0].PlaySeconds != 3*3600 {
		t.Fatalf("board = %+v", board)
	}
	name, grade := score.Title(board[0].Score, true, false)
	if want := "Magma " + name + " " + grade; len(told) != 1 || told[0] != want {
		t.Errorf("told %v, want [%s]", told, want)
	}
	if board[0].Title != "Magma "+name {
		t.Errorf("title %q", board[0].Title)
	}
	// Each tier reached is dated once: F on the first report, E on the one that raised it.
	card, err := w.s.Card(ctx, w.runs["a"].PibID)
	if err != nil {
		t.Fatal(err)
	}
	if f, e := card.Tiers["F"], card.Tiers["E"]; len(card.Tiers) != 2 || f.IsZero() || e.Before(f) {
		t.Errorf("tiers = %v", card.Tiers)
	}

	// An archived run's reports change nothing.
	if _, err := w.db.Exec(ctx, "UPDATE runs SET active = false WHERE id = $1", w.runs["b"].ID); err != nil {
		t.Fatal(err)
	}
	w.record(t, "b", gen3.Snapshot{Badges: 1}, ev("badge", map[string]any{"badge": 1.0}))
	if b := w.points(t, "b"); b != 0 {
		t.Errorf("an archived run earned %d", b)
	}
}

func TestBoard(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.s.Online = func(pib int64) bool { return pib == w.runs["c"].PibID }
	// Nobody has a score yet: the board is empty, and JSON's [] (null breaks the page).
	if rows, err := w.s.Board(ctx, "", ""); err != nil || rows == nil {
		t.Fatalf("empty board = %#v %v", rows, err)
	}
	w.s.TurfOf = func(context.Context) (map[int64]float64, error) {
		return map[int64]float64{w.runs["a"].PibID: 9}, nil
	}
	// a: Score 30 (two badges), no Points. b: the same Score, Points 50, so b is first. c: Score 0.
	w.record(t, "a", gen3.Snapshot{Badges: 3, MapGroup: 0, MapNum: 9})
	w.record(t, "b", gen3.Snapshot{Badges: 3, Party: []gen3.Mon{{Species: 1, Dex: 1, Level: 5}, {Egg: true}}},
		ev("trainer", map[string]any{"trainer": 1.0}))
	w.record(t, "c", gen3.Snapshot{PlayHours: 9})

	rank := func(side runs.Side, sort string) []string {
		t.Helper()
		rows, err := w.s.Board(ctx, side, sort)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, r := range rows {
			out = append(out, r.Name)
		}
		return out
	}
	for _, c := range []struct {
		side runs.Side
		sort string
		want string
	}{
		{"", "score", "[b a c]"}, {"", "turf", "[a b c]"}, {"", "week", "[b a c]"},
		{runs.Magma, "", "[a c]"}, {runs.Aqua, "badges", "[b]"},
	} {
		if got := rank(c.side, c.sort); fmtList(got) != c.want {
			t.Errorf("Board(%q, %q) = %v, want %s", c.side, c.sort, got, c.want)
		}
	}
	// The veterans' tag: a v1 player; a v2 veteran with the tier of their v2 Trainer Score (650: Champion A).
	w.s.Veterans = func(context.Context) (map[string]bool, map[string]bool, error) {
		return map[string]bool{"a@x.io": true}, map[string]bool{"b@x.io": true}, nil
	}
	if _, err := w.db.Exec(ctx, "UPDATE pibs SET v2_trainer_score = 650 WHERE email = 'b@x.io'"); err != nil {
		t.Fatal(err)
	}
	tags := map[string]string{}
	rows, _ := w.s.Board(ctx, "", "")
	for _, r := range rows {
		tags[r.Name] = fmt.Sprint(r.Veteran)
	}
	if fmt.Sprint(tags) != "map[a:&{true false  } b:&{false true Champion A} c:<nil>]" {
		t.Errorf("tags %v", tags)
	}
	if _, err := w.s.Board(ctx, "rocket", ""); !errors.Is(err, score.ErrBadSide) {
		t.Errorf("bad side: %v", err)
	}
	for _, bad := range []string{"luck", "time", "points"} { // play time is no sort any more
		if _, err := w.s.Board(ctx, "", bad); !errors.Is(err, score.ErrBadSort) {
			t.Errorf("sort %q: %v", bad, err)
		}
	}

	card, err := w.s.Card(ctx, w.runs["b"].PibID)
	if err != nil {
		t.Fatal(err)
	}
	if card.Rank != 1 || card.Points != 2+5 || card.Game != "sapphire" || card.BadgeFlags != 3 || card.Parts.Story != 30 ||
		len(card.Party) != 1 || card.Party[0].Tier == "" || len(card.Recent) != 2 || card.Recent[1].Source != "trainer" {
		t.Errorf("card = %+v", card)
	}
	if card.Where.Online {
		t.Error("b is not online")
	}
	a, _ := w.s.Card(ctx, w.runs["a"].PibID)
	if a.Where.Zone != "Littleroot Town" {
		t.Errorf("a is at %q", a.Where.Zone)
	}
	w.s.Dark = func(_ context.Context, pib int64) bool { return pib == w.runs["a"].PibID } // a went dark
	if a, _ = w.s.Card(ctx, w.runs["a"].PibID); a.Where.Zone != "" {
		t.Errorf("dark a is shown at %q", a.Where.Zone)
	}
	if _, err := w.s.Card(ctx, 999); !errors.Is(err, score.ErrNoScore) {
		t.Errorf("no card: %v", err)
	}

	// A Nuzlocke game over ends c's run and starts another: c is on the board once, with the new run.
	if err := w.rs.End(ctx, w.runs["c"].ID, "nuzlocke"); err != nil {
		t.Fatal(err)
	}
	again, err := w.rs.Again(ctx, w.runs["c"].PibID)
	if err != nil {
		t.Fatal(err)
	}
	w.runs["c"] = again
	w.record(t, "c", gen3.Snapshot{Badges: 1})
	if got := rank(runs.Magma, ""); fmtList(got) != "[a c]" {
		t.Errorf("after a game over Board = %v, want [a c]", got)
	}
	if c, _ := w.s.Card(ctx, again.PibID); c.BadgeFlags != 1 {
		t.Errorf("c's card is the ended run's: %+v", c)
	}
}

func TestWeekAndHistory(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	now := time.Now()
	w.s.WeekStart = func(time.Time) time.Time { return now.Add(-time.Hour) }
	// 25 trainers last week, 3 this week: Week counts the 3 (2 points each).
	w.s.Now = func() time.Time { return now.Add(-2 * time.Hour) }
	for i := range 25 {
		w.record(t, "a", gen3.Snapshot{}, ev("trainer", map[string]any{"trainer": float64(i)}))
	}
	w.s.Now = func() time.Time { return now }
	w.record(t, "a", gen3.Snapshot{}, ev("trainer", map[string]any{"trainer": 100.0}), ev("trainer", map[string]any{"trainer": 101.0}),
		ev("trainer", map[string]any{"trainer": 102.0}))
	rows, err := w.s.Board(ctx, "", "")
	if err != nil || len(rows) != 1 || rows[0].Points != 56 || rows[0].Week != 6 {
		t.Fatalf("board = %+v %v, want Points 56 and Week 6", rows, err)
	}

	// The card has the newest page; History pages back from its last award without a gap.
	c, err := w.s.Card(ctx, w.runs["a"].PibID)
	if err != nil || len(c.Recent) != score.HistoryPage {
		t.Fatalf("card recent = %d %v", len(c.Recent), err)
	}
	older, err := w.s.History(ctx, w.runs["a"].PibID, c.Recent[len(c.Recent)-1].ID)
	if err != nil || len(older) != 28-score.HistoryPage {
		t.Fatalf("older = %d %v, want %d", len(older), err, 28-score.HistoryPage)
	}
	seen := map[int64]bool{}
	for _, r := range append(c.Recent, older...) {
		if seen[r.ID] {
			t.Errorf("award %d twice", r.ID)
		}
		seen[r.ID] = true
	}
	if !older[0].At.Before(c.Recent[len(c.Recent)-1].At) && older[0].ID > c.Recent[len(c.Recent)-1].ID {
		t.Errorf("older page starts after the newest page ends")
	}
	if other, _ := w.s.History(ctx, w.runs["b"].PibID, 0); len(other) != 0 {
		t.Errorf("b has %d awards", len(other))
	}
}

func fmtList(s []string) string {
	out := "["
	for i, x := range s {
		if i > 0 {
			out += " "
		}
		out += x
	}
	return out + "]"
}

// TestModeRate: Points scale with the mode (at least 1; a Rookie earns as much as no mode), caps
// count the unscaled base so every mode gets the same number of awards, and the Trainer Score
// ignores the mode.
func TestModeRate(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	for name, mode := range map[string]string{"a": "rookie", "b": "nuzlocke"} { // c: no mode, ×1
		if _, err := w.ps.SetMode(ctx, w.runs[name].PibID, mode); err != nil {
			t.Fatal(err)
		}
	}
	snap := gen3.Snapshot{Badges: 1}
	for _, n := range []string{"b", "a", "c"} { // b first: its first_badge is the server's
		w.record(t, n, snap, ev("badge", map[string]any{"badge": 1.0}))
	}
	// Badge 50 (+100 first): Rookie 50, USOABDNTT 80 + 160, none 50.
	if a, b, c := w.points(t, "a"), w.points(t, "b"), w.points(t, "c"); a != 50 || b != 240 || c != 50 {
		t.Errorf("badge points a %d b %d c %d, want 50 240 50", a, b, c)
	}
	// 24 repeat catches, 20 paid: 1 point each is 1 for a Rookie, 2 for USOABDNTT.
	for _, n := range []string{"a", "b", "c"} {
		for i := 1; i <= 3; i++ {
			w.record(t, n, gen3.Snapshot{Badges: 1, Captures: uint32(8 * i)}, ev("catch_any", map[string]any{"n": 8.0}))
		}
	}
	for n, want := range map[string]int{"a": 50 + 20, "b": 240 + 40, "c": 50 + 20} {
		var rows, base int
		if err := w.db.QueryRow(ctx, "SELECT count(*), sum(base) FROM trainer_points WHERE pib_id = $1 AND source = 'catch_any'",
			w.runs[n].PibID).Scan(&rows, &base); err != nil || rows != 20 || base != 20 {
			t.Errorf("%s catches %d rows base %d %v, want 20 20", n, rows, base, err)
		}
		if got := w.points(t, n); got != want {
			t.Errorf("%s has %d points, want %d", n, got, want)
		}
	}
	// The Trainer Score: the same run, whatever the mode.
	var totals []int
	for _, n := range []string{"a", "b", "c"} {
		var total int
		if err := w.db.QueryRow(ctx, "SELECT total FROM scores WHERE run_id = $1", w.runs[n].ID).Scan(&total); err != nil {
			t.Fatal(err)
		}
		totals = append(totals, total)
	}
	if totals[0] != totals[1] || totals[1] != totals[2] || totals[0] == 0 {
		t.Errorf("trainer scores %v, want all equal and > 0", totals)
	}
	// After the game clear a USOABDNTT Pib earns ×1: a repeat catch (cap spent) pays nothing, badge 2 is 50 + 100 (the server's first).
	if _, err := w.db.Exec(ctx, "UPDATE runs SET cleared_at = now(), cleared_mode = 'nuzlocke' WHERE id = $1", w.runs["b"].ID); err != nil {
		t.Fatal(err)
	}
	w.record(t, "b", gen3.Snapshot{Badges: 3, Captures: 24}, ev("badge", map[string]any{"badge": 2.0}))
	if got := w.points(t, "b"); got != 240+40+150 {
		t.Errorf("cleared USOABDNTT has %d points, want %d", got, 240+40+150)
	}
}

// TestMentorBonus: each Points row a pupil is paid pays their mentors a quarter of it, rounded down
// (a row under 4 pays nothing), once, as source mentor; the bonus is never shared again.
func TestMentorBonus(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	a, b, c := w.runs["a"], w.runs["b"], w.runs["c"]
	w.s.Mentors = func(_ context.Context, pupil int64) ([]score.Mentor, error) {
		switch pupil {
		case a.PibID: // a's mentor is c
			return []score.Mentor{{Pib: c.PibID, Run: c.ID}}, nil
		case c.PibID: // and c's is b: c's bonus must not reach b
			return []score.Mentor{{Pib: b.PibID, Run: b.ID}}, nil
		}
		return nil, nil
	}
	bonus := func(name string) int {
		n, err := w.s.MentorBonus(ctx, w.runs[name].PibID)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	// Badge 1: 50 and 100 (the server's first): 12 + 25.
	w.record(t, "a", gen3.Snapshot{Badges: 1}, ev("badge", map[string]any{"badge": 1.0}))
	w.record(t, "a", gen3.Snapshot{Badges: 1}, ev("badge", map[string]any{"badge": 1.0})) // paid once
	// Repeat catches pay 1 each: no bonus.
	w.record(t, "a", gen3.Snapshot{Badges: 1, Captures: 3}, ev("catch_any", map[string]any{"n": 3.0}))
	// Every row of a's of 4 or more (badges, an achievement) pays c a quarter of it, rounded down.
	var want int
	if err := w.db.QueryRow(ctx, "SELECT coalesce(sum(points / 4), 0) FROM trainer_points WHERE pib_id = $1", a.PibID).Scan(&want); err != nil {
		t.Fatal(err)
	}
	if got := bonus("c"); got != want || want < 37 {
		t.Errorf("c's bonus %d, want %d (37 of it the badge)", got, want)
	}
	if got := bonus("b"); got != 0 {
		t.Errorf("b's bonus %d, want 0: a bonus is never shared again", got)
	}
	if a := w.points(t, "a"); a != 153 {
		t.Errorf("a has %d points, want 153: the bonus costs the pupil nothing", a)
	}
	var bad int
	if err := w.db.QueryRow(ctx, `SELECT count(*) FROM trainer_points m LEFT JOIN trainer_points p ON p.id = m.ref
		WHERE m.source = 'mentor' AND (p.pib_id IS DISTINCT FROM $1 OR m.points <> p.points / 4 OR m.pib_id <> $2)`, a.PibID, c.PibID).Scan(&bad); err != nil || bad != 0 {
		t.Errorf("%d mentor rows not a quarter of a's row %v", bad, err)
	}
	h, err := w.s.History(ctx, c.PibID, 0)
	var handle string
	_ = w.db.QueryRow(ctx, "SELECT handle FROM pibs WHERE id = $1", a.PibID).Scan(&handle)
	if err != nil || len(h) == 0 || h[0].Source != "mentor" || h[0].Name == "" || h[0].Name != handle {
		t.Errorf("c's history %+v %v, want mentor rows naming a (%q)", h, err, handle)
	}
}
