package runs_test

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
	"github.com/tomassirio/PPPPv3/backend/migrations"
)

// newService has a cartridge row for each game (no file needed to start a run).
func newService(t *testing.T, games ...string) (*runs.Service, *pibs.Service, *pgxpool.Pool) {
	t.Helper()
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range games {
		if _, err := db.Exec(context.Background(),
			"INSERT INTO cartridges (game, revision, sha1) VALUES ($1, '1.0', $1)", g); err != nil {
			t.Fatal(err)
		}
	}
	ps := pibs.New(db)
	return runs.New(db, cs, ps), ps, db
}

// fixed makes s see these strengths; change the map to change them.
func fixed(s *runs.Service, magma, aqua float64) map[runs.Side]float64 {
	m := map[runs.Side]float64{runs.Magma: magma, runs.Aqua: aqua}
	s.Strength = func(context.Context) (map[runs.Side]float64, error) { return m, nil }
	return m
}

func TestClosed(t *testing.T) {
	for _, c := range []struct {
		mine, theirs float64
		closed       bool
	}{
		{1, 1, false}, {114, 100, false}, {115, 100, true}, {100, 115, false}, {2, 1, true},
	} {
		if got := runs.Closed(c.mine, c.theirs); got != c.closed {
			t.Errorf("Closed(%v, %v) = %v", c.mine, c.theirs, got)
		}
	}
}

func TestSideOf(t *testing.T) {
	for _, c := range []struct {
		g      carts.Game
		chosen runs.Side
		want   runs.Side
	}{
		{carts.GameRuby, "", runs.Aqua}, {carts.GameRuby, runs.Aqua, runs.Aqua}, {carts.GameRuby, runs.Magma, ""},
		{carts.GameSapphire, "", runs.Magma}, {carts.GameSapphire, runs.Aqua, ""},
		{carts.GameEmerald, runs.Aqua, runs.Aqua}, {carts.GameEmerald, "", ""}, {carts.GameEmerald, "rocket", ""},
		{"crystal", runs.Magma, ""},
	} {
		if got := runs.SideOf(c.g, c.chosen); got != c.want {
			t.Errorf("SideOf(%s, %q) = %q", c.g, c.chosen, got)
		}
	}
}

func TestStart(t *testing.T) {
	ctx := context.Background()
	s, ps, _ := newService(t, "emerald", "sapphire")
	strength := fixed(s, 100, 100)
	a, _ := ps.Ensure(ctx, "a@x.io", "a")
	b, _ := ps.Ensure(ctx, "b@x.io", "b")
	if _, err := s.Start(ctx, a.ID, runs.Aqua, carts.GameRuby); !errors.Is(err, runs.ErrNoCartridge) {
		t.Fatalf("no ruby cartridge: %v", err)
	}
	if _, err := s.Start(ctx, a.ID, runs.Aqua, carts.GameSapphire); !errors.Is(err, runs.ErrBadChoice) {
		t.Fatalf("sapphire as aqua: %v", err)
	}
	if _, err := s.Start(ctx, a.ID, "rocket", carts.GameEmerald); !errors.Is(err, runs.ErrBadChoice) {
		t.Fatalf("bad side: %v", err)
	}
	r, err := s.Start(ctx, a.ID, "", carts.GameSapphire) // the cartridge picks the side
	if err != nil || r.Side != runs.Magma || r.Game != carts.GameSapphire || !r.Active {
		t.Fatalf("start: %+v %v", r, err)
	}
	if _, err := ps.SetMode(ctx, a.ID, "rookie"); err != nil { // no repick from here
		t.Fatal(err)
	}
	if _, err := s.Start(ctx, a.ID, runs.Magma, carts.GameEmerald); !errors.Is(err, runs.ErrHasRun) {
		t.Fatalf("second start: %v", err)
	}
	strength[runs.Magma] = 115
	if _, err := s.Start(ctx, b.ID, runs.Magma, carts.GameEmerald); !errors.Is(err, runs.ErrSideClosed) {
		t.Fatalf("magma 15%% stronger should be closed: %v", err)
	}
	sides, _ := s.Sides(ctx)
	if sides[runs.Magma].Open || !sides[runs.Aqua].Open || sides[runs.Magma].Strength != 115 {
		t.Fatalf("sides = %+v", sides)
	}
	if cur, err := s.Current(ctx, a.ID); err != nil || cur.ID != r.ID {
		t.Fatalf("current: %+v %v", cur, err)
	}
	if got, err := s.ByID(ctx, r.ID); err != nil || got.PibID != a.ID || got.Game != carts.GameSapphire {
		t.Fatalf("by id: %+v %v", got, err)
	}
	if _, err := s.Current(ctx, b.ID); !errors.Is(err, runs.ErrNoRun) {
		t.Fatalf("b current: %v", err)
	}
	if _, err := s.ByID(ctx, 999); !errors.Is(err, runs.ErrNoRun) {
		t.Fatalf("by id 999: %v", err)
	}
}

// A run with no mode picked and never played may still change cartridge: the same run, not a second one.
func TestStartRepicks(t *testing.T) {
	ctx := context.Background()
	s, ps, db := newService(t, "ruby", "sapphire", "emerald")
	strength := fixed(s, 100, 100)
	p, _ := ps.Ensure(ctx, "a@x.io", "a")
	first, err := s.Start(ctx, p.ID, "", carts.GameRuby)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := s.CanRepick(ctx, first); err != nil || !ok {
		t.Fatalf("fresh run: %v %v", ok, err)
	}
	got, err := s.Start(ctx, p.ID, "", carts.GameSapphire)
	if err != nil || got.ID != first.ID || got.Game != carts.GameSapphire || got.Side != runs.Magma || got.CartridgeID == first.CartridgeID || !got.Active {
		t.Fatalf("repick: %+v %v", got, err)
	}
	strength[runs.Magma] = 200 // their own side closed behind them: the same pick stands, the other side is open
	if same, err := s.Start(ctx, p.ID, "", carts.GameSapphire); err != nil || same.ID != first.ID {
		t.Fatalf("same pick: %+v %v", same, err)
	}
	strength[runs.Aqua] = 400
	if _, err := s.Start(ctx, p.ID, "", carts.GameRuby); !errors.Is(err, runs.ErrSideClosed) {
		t.Fatalf("repick into a closed side: %v", err)
	}
	strength[runs.Magma], strength[runs.Aqua] = 100, 100

	played := true
	s.Played = func(context.Context, int64) (bool, error) { return played, nil }
	if _, err := s.Start(ctx, p.ID, "", carts.GameRuby); !errors.Is(err, runs.ErrHasRun) {
		t.Fatalf("a played run: %v", err)
	}
	played = false
	if _, err := ps.SetMode(ctx, p.ID, "rookie"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Start(ctx, p.ID, "", carts.GameRuby); !errors.Is(err, runs.ErrHasRun) {
		t.Fatalf("a mode picked: %v", err)
	}

	// After a game over the mode is empty again, but the next run keeps its game and side.
	if err := s.End(ctx, first.ID, "nuzlocke"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "UPDATE pibs SET mode = NULL WHERE id = $1", p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Start(ctx, p.ID, "", carts.GameRuby); !errors.Is(err, runs.ErrHasRun) {
		t.Fatalf("an ended run: %v", err)
	}
	if _, err := s.Again(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Start(ctx, p.ID, "", carts.GameRuby); !errors.Is(err, runs.ErrHasRun) {
		t.Fatalf("a run after a game over: %v", err)
	}
}

func TestStrengthWithoutTurf(t *testing.T) {
	ctx := context.Background()
	s, ps, _ := newService(t, "emerald")                         // Strength nil: active Pibs per side, at least 1
	for i, want := range []error{nil, nil, runs.ErrSideClosed} { // 1v1 open, 2v1 closed
		p, _ := ps.Ensure(ctx, string(rune('a'+i))+"@x.io", "p")
		if _, err := s.Start(ctx, p.ID, runs.Magma, carts.GameEmerald); !errors.Is(err, want) {
			t.Fatalf("pib %d: %v, want %v", i, err, want)
		}
	}
}

func TestOnSide(t *testing.T) {
	ctx := context.Background()
	s, ps, db := newService(t, "ruby", "sapphire", "emerald")
	fixed(s, 100, 100)
	a, _ := ps.Ensure(ctx, "a@x.io", "a")
	b, _ := ps.Ensure(ctx, "b@x.io", "b")
	c, _ := ps.Ensure(ctx, "c@x.io", "c")
	for _, st := range []struct {
		pib  int64
		side runs.Side
		game carts.Game
	}{{a.ID, "", carts.GameRuby}, {b.ID, "", carts.GameSapphire}, {c.ID, runs.Aqua, carts.GameEmerald}} {
		if _, err := s.Start(ctx, st.pib, st.side, st.game); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := s.OnSide(ctx, runs.Aqua); err != nil || len(got) != 2 || got[0] != a.ID || got[1] != c.ID {
		t.Fatalf("aqua = %v %v", got, err)
	}
	// Only the active run counts: an archived Sapphire run of a's is not Magma's.
	if _, err := db.Exec(ctx, `INSERT INTO runs (pib_id, cartridge_id, game, side, active)
		SELECT $1, id, 'sapphire', 'magma', false FROM cartridges WHERE game = 'sapphire'`, a.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.OnSide(ctx, runs.Magma); len(got) != 1 || got[0] != b.ID {
		t.Fatalf("magma = %v", got)
	}
	if old, err := s.Archived(ctx); err != nil || len(old) != 1 || old[0].PibID != a.ID || old[0].Active {
		t.Fatalf("archived = %+v %v", old, err)
	}
	// Joined: active runs by when they started; a's archived run is not a newcomer.
	if _, err := db.Exec(ctx, "UPDATE runs SET started_at = '2026-12-01T12:00:00Z' WHERE pib_id = $1", c.ID); err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	if got, err := s.Joined(ctx, from, from.Add(24*time.Hour)); err != nil || len(got) != 1 || got[0].PibID != c.ID || got[0].Side != runs.Aqua {
		t.Fatalf("joined = %+v %v", got, err)
	}
}

// TestOneRunPerPib runs migration 0010 again over Pibs with several runs: each keeps the run with
// the most progress, the rest are inactive and keep their rows, turf_pibs follows.
func TestOneRunPerPib(t *testing.T) {
	ctx := context.Background()
	s, ps, db := newService(t, "ruby", "sapphire", "emerald")
	cart := map[string]int64{}
	for _, g := range []string{"ruby", "sapphire", "emerald"} {
		var id int64
		if err := db.QueryRow(ctx, "SELECT id FROM cartridges WHERE game = $1", g).Scan(&id); err != nil {
			t.Fatal(err)
		}
		cart[g] = id
	}
	run := func(pib int64, game, side string, active bool, badges, dex, secs int) int64 {
		var id int64
		if err := db.QueryRow(ctx, "INSERT INTO runs (pib_id, cartridge_id, game, side, active) VALUES ($1, $2, $3, $4, $5) RETURNING id",
			pib, cart[game], game, side, active).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if badges+dex+secs > 0 {
			if _, err := db.Exec(ctx, `INSERT INTO progress (run_id, trainer, badges, dex_seen, dex_owned, map_group, map_num, play_seconds, party)
				VALUES ($1, 'X', $2, $3, $3, 0, 0, $4, '[]')`, id, badges, dex, secs); err != nil {
				t.Fatal(err)
			}
		}
		return id
	}
	a, _ := ps.Ensure(ctx, "a@x.io", "a")
	b, _ := ps.Ensure(ctx, "b@x.io", "b")
	c, _ := ps.Ensure(ctx, "c@x.io", "c")
	// a: active Emerald with 1 badge; an old Ruby with 3 badges wins.
	aE := run(a.ID, "emerald", "aqua", true, 1, 50, 9000)
	aR := run(a.ID, "ruby", "magma", false, 3, 10, 100)
	aS := run(a.ID, "sapphire", "aqua", false, 0, 0, 0)
	// b: badges tie, Pokédex decides.
	bR := run(b.ID, "ruby", "magma", true, 2, 5, 100)
	bS := run(b.ID, "sapphire", "aqua", false, 2, 9, 50)
	// c: no progress anywhere: the active run stays.
	cE := run(c.ID, "emerald", "magma", true, 0, 0, 0)
	cS := run(c.ID, "sapphire", "aqua", false, 0, 0, 0)
	if _, err := db.Exec(ctx, "INSERT INTO turf_pibs (pib_id, run_id, side, game, badges, top_level) VALUES ($1, $2, 'aqua', 'emerald', 1, 20)", a.ID, aE); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO turf_points (pib_id, run_id, side, zone, source, base, multiplier, points)
		VALUES ($1, $2, 'aqua', 'route-101', 'test', 1, 1, 1)`, a.ID, aE); err != nil {
		t.Fatal(err)
	}
	sql, err := fs.ReadFile(migrations.FS, "0010_runs_one_per_pib.sql")
	if err != nil {
		t.Fatal(err)
	}
	if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { _, err := tx.Exec(ctx, string(sql)); return err }); err != nil {
		t.Fatal(err)
	}
	for pib, want := range map[int64]int64{a.ID: aR, b.ID: bS, c.ID: cE} {
		if r, err := s.Current(ctx, pib); err != nil || r.ID != want {
			t.Errorf("pib %d keeps run %d, want %d (%v)", pib, r.ID, want, err)
		}
	}
	old, err := s.Archived(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for _, r := range old {
		ids = append(ids, r.ID)
	}
	if !slices.Equal(ids, []int64{aE, aS, bR, cS}) {
		t.Fatalf("archived %v, want %v", ids, []int64{aE, aS, bR, cS})
	}
	var tp struct {
		run        int64
		side, game string
	}
	if err := db.QueryRow(ctx, "SELECT run_id, side, game FROM turf_pibs WHERE pib_id = $1", a.ID).Scan(&tp.run, &tp.side, &tp.game); err != nil ||
		tp.run != aR || tp.side != "magma" || tp.game != "ruby" {
		t.Fatalf("turf_pibs = %+v %v", tp, err)
	}
	var n int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM turf_points WHERE run_id = $1", aE).Scan(&n); err != nil || n != 1 {
		t.Fatalf("the archived run's turf points: %d %v", n, err)
	}
	if _, err := s.Start(ctx, a.ID, runs.Aqua, carts.GameEmerald); !errors.Is(err, runs.ErrHasRun) {
		t.Fatalf("a second run: %v", err)
	}
}

// TestTones: Start gives the lowest tone free on the side, an inactive run frees its tone, the unique
// index refuses a clash, and migration 0025 numbers runs that had none by started_at.
func TestTones(t *testing.T) {
	ctx := context.Background()
	s, ps, db := newService(t, "ruby", "sapphire")
	fixed(s, 100, 100)
	start := func(email string, game carts.Game) runs.Run {
		t.Helper()
		p, _ := ps.Ensure(ctx, email, email)
		r, err := s.Start(ctx, p.ID, "", game)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	m0, m1, m2 := start("a@x.io", carts.GameSapphire), start("b@x.io", carts.GameSapphire), start("c@x.io", carts.GameSapphire)
	a0, a1 := start("d@x.io", carts.GameRuby), start("e@x.io", carts.GameRuby)
	if m0.Tone != 0 || m1.Tone != 1 || m2.Tone != 2 || a0.Tone != 0 || a1.Tone != 1 {
		t.Fatalf("tones = %d %d %d | %d %d", m0.Tone, m1.Tone, m2.Tone, a0.Tone, a1.Tone)
	}
	if _, err := db.Exec(ctx, "UPDATE runs SET active = false WHERE id = $1", m1.ID); err != nil {
		t.Fatal(err)
	}
	if r := start("f@x.io", carts.GameSapphire); r.Tone != 1 {
		t.Fatalf("freed tone not reused: %d", r.Tone)
	}
	if _, err := db.Exec(ctx, "UPDATE runs SET tone = 0 WHERE id = $1", m2.ID); err == nil {
		t.Fatal("two active Magma runs share tone 0")
	}
	if got, err := s.Tones(ctx, 0); err != nil || len(got) != 5 || got[0].Handle == "" || got[0].Side != runs.Magma {
		t.Fatalf("tones list = %+v %v", got, err)
	}

	// The backfill: runs with no tone, numbered per side in started_at order.
	if _, err := db.Exec(ctx, "DROP INDEX runs_side_tone; UPDATE runs SET tone = NULL"); err != nil {
		t.Fatal(err)
	}
	for id, at := range map[int64]string{m2.ID: "2026-01-01", m0.ID: "2026-02-01"} {
		if _, err := db.Exec(ctx, "UPDATE runs SET started_at = $2 WHERE id = $1", id, at); err != nil {
			t.Fatal(err)
		}
	}
	sql, err := fs.ReadFile(migrations.FS, "0025_run_tone.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, string(sql)); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[int64]int{m2.ID: 0, m0.ID: 1, a0.ID: 0, a1.ID: 1} {
		if r, _ := s.ByID(ctx, id); r.Tone != want {
			t.Errorf("run %d backfilled tone %d, want %d", id, r.Tone, want)
		}
	}
	if r, _ := s.ByID(ctx, m1.ID); r.Active || r.Tone != 0 {
		t.Errorf("inactive run %+v", r)
	}
}

func TestEndAgainClear(t *testing.T) {
	ctx := context.Background()
	s, ps, _ := newService(t, "emerald")
	fixed(s, 100, 100)
	a, _ := ps.Ensure(ctx, "a@x.io", "a")
	if _, err := s.Again(ctx, a.ID); !errors.Is(err, runs.ErrNoRun) {
		t.Fatalf("again with no run: %v", err)
	}
	r, err := s.Start(ctx, a.ID, runs.Aqua, carts.GameEmerald)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Again(ctx, a.ID); !errors.Is(err, runs.ErrHasRun) {
		t.Fatalf("again with a run: %v", err)
	}
	if _, err := s.Ended(ctx, a.ID); !errors.Is(err, runs.ErrNoRun) {
		t.Fatalf("ended while playing: %v", err)
	}
	if ok, err := s.Clear(ctx, r.ID, "nuzlocke"); !ok || err != nil {
		t.Fatalf("clear: %v %v", ok, err)
	}
	if ok, _ := s.Clear(ctx, r.ID, "rookie"); ok {
		t.Fatal("cleared twice")
	}
	if err := s.End(ctx, r.ID, "nuzlocke"); err != nil {
		t.Fatal(err)
	}
	if err := s.End(ctx, r.ID, "nuzlocke"); !errors.Is(err, runs.ErrNoRun) {
		t.Fatalf("ended twice: %v", err)
	}
	if _, err := s.Current(ctx, a.ID); !errors.Is(err, runs.ErrNoRun) {
		t.Fatalf("current after the end: %v", err)
	}
	e, err := s.Ended(ctx, a.ID)
	if err != nil || e.ID != r.ID || e.EndReason != "nuzlocke" || e.EndedAt == nil || e.ClearedMode != "nuzlocke" || e.ClearedAt == nil {
		t.Fatalf("ended = %+v %v", e, err)
	}
	n, err := s.Again(ctx, a.ID)
	if err != nil || n.ID == r.ID || n.Side != runs.Aqua || n.Game != carts.GameEmerald || !n.Active || n.ClearedAt != nil {
		t.Fatalf("again = %+v %v", n, err)
	}
	if _, err := s.Again(ctx, a.ID); !errors.Is(err, runs.ErrHasRun) {
		t.Fatalf("again twice: %v", err)
	}
	if _, err := s.Ended(ctx, a.ID); !errors.Is(err, runs.ErrNoRun) {
		t.Fatalf("ended after again: %v", err)
	}
}
