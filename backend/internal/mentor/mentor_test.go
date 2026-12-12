package mentor_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/mentor"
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
	s      *mentor.Service
	now    time.Time
	alerts []alert
}

var ba, _ = time.LoadLocation("America/Argentina/Buenos_Aires")

func newWorld(t *testing.T) *world {
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ps := pibs.New(db)
	// Wednesday 2026-12-09 12:00 in Buenos Aires.
	w := &world{t: t, db: db, now: time.Date(2026, 12, 9, 12, 0, 0, 0, ba)}
	w.s = mentor.New(db, runs.New(db, cs, ps), ps, ba)
	w.s.Now = func() time.Time { return w.now }
	w.s.Alert = func(_ context.Context, pib int64, text, ref string) error {
		w.alerts = append(w.alerts, alert{pib, text, ref})
		return nil
	}
	return w
}

// pib makes a Pib in mode with an Emerald run on side ("": no run).
func (w *world) pib(handle, mode string, side runs.Side) int64 {
	ctx := context.Background()
	var pib int64
	if err := w.db.QueryRow(ctx, "INSERT INTO pibs (email, name, handle, mode) VALUES (lower($1) || '@x.io', $1, $1, nullif($2, '')) RETURNING id",
		handle, mode).Scan(&pib); err != nil {
		w.t.Fatal(err)
	}
	if side != "" {
		w.run(pib, side)
	}
	return pib
}

// run starts a new run for pib on side, ending the one it had.
func (w *world) run(pib int64, side runs.Side) {
	ctx := context.Background()
	if _, err := w.db.Exec(ctx, "UPDATE runs SET active = false WHERE pib_id = $1", pib); err != nil {
		w.t.Fatal(err)
	}
	if _, err := w.db.Exec(ctx, `WITH c AS (INSERT INTO cartridges (game, revision, sha1) VALUES ('emerald', '1.0', gen_random_uuid()::text) RETURNING id)
		INSERT INTO runs (pib_id, cartridge_id, game, side) SELECT $1, c.id, 'emerald', $2 FROM c`, pib, side); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) mentors(pupil int64) []int64 {
	ms, err := w.s.Mentors(context.Background(), pupil)
	if err != nil {
		w.t.Fatal(err)
	}
	var out []int64
	for _, m := range ms {
		out = append(out, m.Pib)
	}
	return out
}

func TestWeekStart(t *testing.T) {
	for _, c := range []struct{ at, want time.Time }{
		{time.Date(2026, 12, 9, 12, 0, 0, 0, ba), time.Date(2026, 12, 7, 0, 0, 0, 0, ba)},       // Wednesday
		{time.Date(2026, 12, 7, 0, 0, 0, 0, ba), time.Date(2026, 12, 7, 0, 0, 0, 0, ba)},        // Monday 00:00 itself
		{time.Date(2026, 12, 6, 23, 59, 0, 0, ba), time.Date(2026, 11, 30, 0, 0, 0, 0, ba)},     // Sunday night
		{time.Date(2026, 12, 7, 2, 0, 0, 0, time.UTC), time.Date(2026, 11, 30, 0, 0, 0, 0, ba)}, // Monday in UTC, still Sunday in BA
	} {
		if got := mentor.WeekStart(c.at, ba); !got.Equal(c.want) {
			t.Errorf("WeekStart(%v) = %v, want %v", c.at, got, c.want)
		}
	}
}

func TestPick(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	roo := w.pib("ROO", "rookie", runs.Magma)
	roo2 := w.pib("ROO2", "rookie", runs.Magma)
	foeRoo := w.pib("FOEROO", "rookie", runs.Aqua)
	exp := w.pib("EXP", "experienced", runs.Magma)
	nuz := w.pib("NUZ", "nuzlocke", runs.Magma)
	third := w.pib("THIRD", "experienced", runs.Magma)
	rookie := w.pib("ROOM", "rookie", runs.Magma)
	none := w.pib("NONE", "", runs.Magma)
	runless := w.pib("NORUN", "experienced", "")
	rooless := w.pib("ROOLESS", "rookie", "")

	for _, c := range []struct {
		name          string
		mentor, pupil int64
		want          error
	}{
		{"a Rookie", rookie, roo, mentor.ErrNotMentor},
		{"no mode yet", none, roo, mentor.ErrNotMentor},
		{"no run", runless, roo, mentor.ErrNoRun},
		{"not a Rookie", exp, nuz, mentor.ErrNotRookie},
		{"the other side", exp, foeRoo, mentor.ErrOtherSide},
		{"a Rookie with no run", exp, rooless, mentor.ErrPupilNoRun},
	} {
		if err := w.s.Pick(ctx, c.mentor, c.pupil); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}

	if err := w.s.Pick(ctx, exp, roo); err != nil {
		t.Fatal(err)
	}
	if err := w.s.Pick(ctx, exp, roo); err != nil { // the same pupil again: nothing changes
		t.Fatalf("again: %v", err)
	}
	if err := w.s.Pick(ctx, nuz, roo); err != nil {
		t.Fatal(err)
	}
	if err := w.s.Pick(ctx, third, roo); !errors.Is(err, mentor.ErrFull) {
		t.Fatalf("a third mentor: %v", err)
	}
	if got := w.mentors(roo); len(got) != 2 || got[0] != exp || got[1] != nuz {
		t.Fatalf("mentors %v", got)
	}

	// One pupil: switching inside 7 days is refused, after it moves the mentor.
	if err := w.s.Pick(ctx, exp, roo2); !errors.Is(err, mentor.ErrSwitched) {
		t.Fatalf("switch within 7 days: %v", err)
	}
	w.now = w.now.Add(mentor.SwitchEvery)
	if err := w.s.Pick(ctx, exp, roo2); err != nil {
		t.Fatal(err)
	}
	if got := w.mentors(roo); len(got) != 1 || got[0] != nuz {
		t.Fatalf("after the switch, ROO's mentors %v", got)
	}
	if err := w.s.Pick(ctx, third, roo); err != nil { // a place is free again
		t.Fatal(err)
	}

	// The Rookie drops a mentor: gone now; the mentor picks again only after 7 days.
	if err := w.s.Drop(ctx, roo2, exp); err != nil {
		t.Fatal(err)
	}
	if got := w.mentors(roo2); len(got) != 0 {
		t.Fatalf("after the drop, mentors %v", got)
	}
	if err := w.s.Pick(ctx, exp, roo2); !errors.Is(err, mentor.ErrSwitched) {
		t.Fatalf("pick again right after a drop: %v", err)
	}

	// A run that ends ends the pair: the pupil's, or the mentor's.
	w.run(roo, runs.Magma)
	if got := w.mentors(roo); len(got) != 0 {
		t.Fatalf("after the pupil's new run, mentors %v", got)
	}
	w.now = w.now.Add(mentor.SwitchEvery)
	if err := w.s.Pick(ctx, exp, roo2); err != nil {
		t.Fatal(err)
	}
	w.run(exp, runs.Aqua) // a side change
	if got := w.mentors(roo2); len(got) != 0 {
		t.Fatalf("after the mentor's side change, mentors %v", got)
	}
}

func TestSend(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	roo := w.pib("ROO", "rookie", runs.Magma)
	roo2 := w.pib("ROO2", "rookie", runs.Magma)
	exp := w.pib("EXP", "experienced", runs.Magma)
	if _, err := w.s.Send(ctx, exp, "rare-candy"); !errors.Is(err, mentor.ErrNoPupil) {
		t.Fatalf("no pupil: %v", err)
	}
	if err := w.s.Pick(ctx, exp, roo); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.Send(ctx, exp, "master-ball"); !errors.Is(err, mentor.ErrBadGift) {
		t.Fatalf("a gift off the list: %v", err)
	}
	s, err := w.s.Send(ctx, exp, "rare-candy")
	if err != nil {
		t.Fatal(err)
	}
	if s.What != "3 Rare Candies" || s.To != "ROO" || s.State != "waiting" {
		t.Fatalf("sent %+v", s)
	}
	if _, err := w.s.Send(ctx, exp, "lucky-egg"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.Send(ctx, exp, "lucky-egg"); !errors.Is(err, mentor.ErrOnce) {
		t.Fatalf("a second Lucky Egg: %v", err)
	}
	if _, err := w.s.Send(ctx, exp, "fire-stone"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.Send(ctx, exp, "ultra-ball"); !errors.Is(err, mentor.ErrAllowance) {
		t.Fatalf("a fourth gift this week: %v", err)
	}
	v, err := w.s.View(ctx, exp)
	if err != nil {
		t.Fatal(err)
	}
	if v.Sent != 3 || len(v.Week) != 3 || v.Pupil == nil || v.Pupil.Pib != roo {
		t.Fatalf("view %+v", v)
	}
	for _, o := range v.Gifts {
		if o.Used != (o.ID == "lucky-egg") {
			t.Errorf("%s used %v", o.ID, o.Used)
		}
	}

	// Monday 00:00 Buenos Aires: a new week, 3 more.
	w.now = time.Date(2026, 12, 14, 0, 0, 0, 0, ba)
	if _, err := w.s.Send(ctx, exp, "ultra-ball"); err != nil {
		t.Fatalf("next week: %v", err)
	}
	// Once-only is per pupil: a new pupil may get a Lucky Egg too.
	w.now = w.now.Add(mentor.SwitchEvery)
	if err := w.s.Pick(ctx, exp, roo2); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.Send(ctx, exp, "lucky-egg"); err != nil {
		t.Fatalf("a Lucky Egg for a new pupil: %v", err)
	}
}

func TestDelivery(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	roo := w.pib("ROO", "rookie", runs.Magma)
	exp := w.pib("EXP", "experienced", runs.Magma)
	if err := w.s.Pick(ctx, exp, roo); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.Send(ctx, exp, "rare-candy"); err != nil {
		t.Fatal(err)
	}
	ps, err := w.s.Pending(ctx, roo)
	if err != nil || len(ps) != 1 {
		t.Fatalf("pending %v %v", ps, err)
	}
	p := ps[0]
	if p.Item != 68 || p.Qty != 3 || p.From != "EXP" || p.Name != "Rare Candy" {
		t.Fatalf("parcel %+v", p)
	}
	if err := w.s.Full(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	if v, _ := w.s.View(ctx, exp); v.Week[0].State != "full" {
		t.Fatalf("state %q, want full", v.Week[0].State)
	}
	if err := w.s.Delivered(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	if err := w.s.Delivered(ctx, p.ID); err != nil { // twice: told once
		t.Fatal(err)
	}
	if ps, _ := w.s.Pending(ctx, roo); len(ps) != 0 {
		t.Fatalf("still pending: %v", ps)
	}
	if v, _ := w.s.View(ctx, exp); v.Week[0].State != "delivered" {
		t.Fatalf("state %q, want delivered", v.Week[0].State)
	}
	want := []alert{{roo, "EXP sent you 3 Rare Candies. Pick them up at any Pokémon Center PC.", "gift:" + strconv.FormatInt(exp, 10)},
		{exp, "Your gift reached ROO", "reached:" + strconv.FormatInt(roo, 10)}}
	if len(w.alerts) != 2 || w.alerts[0] != want[0] || w.alerts[1] != want[1] {
		t.Fatalf("alerts %+v", w.alerts)
	}
}

func TestViewRookie(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	roo := w.pib("ROO", "rookie", runs.Magma)
	full := w.pib("FULL", "rookie", runs.Magma)
	exp := w.pib("EXP", "experienced", runs.Magma)
	a := w.pib("AA", "experienced", runs.Magma)
	b := w.pib("BB", "experienced", runs.Magma)
	for _, p := range [][2]int64{{exp, roo}, {a, full}, {b, full}} {
		if err := w.s.Pick(ctx, p[0], p[1]); err != nil {
			t.Fatal(err)
		}
	}
	v, err := w.s.View(ctx, roo)
	if err != nil {
		t.Fatal(err)
	}
	if v.Can == "" || len(v.Mentors) != 1 || v.Mentors[0].Name != "EXP" {
		t.Fatalf("a Rookie's view %+v", v)
	}
	v, err = w.s.View(ctx, exp)
	if err != nil {
		t.Fatal(err)
	}
	if v.Can != "" || v.Rookies[roo] != "" || v.Rookies[full] != "full" || v.SwitchAt == nil {
		t.Fatalf("a mentor's view %+v", v)
	}
}
