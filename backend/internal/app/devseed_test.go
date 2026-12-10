package app

import (
	"context"
	"math/bits"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
)

func TestDevSeed(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	bsas, _ := time.LoadLocation("America/Argentina/Buenos_Aires")
	now := time.Date(2026, 12, 8, 18, 30, 0, 0, bsas)
	q := func(sql string, args ...any) (n int) {
		t.Helper()
		if err := db.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return n
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}

	// A real Pib with a run, a catch, a counted turf point at a tick that ran, and a chat line.
	cart := map[gen3.Game]int64{}
	for _, g := range []gen3.Game{gen3.Ruby, gen3.Sapphire, gen3.Emerald} {
		var id int64
		if err := db.QueryRow(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ($1, '1.0', $1) RETURNING id", g).Scan(&id); err != nil {
			t.Fatal(err)
		}
		cart[g] = id
	}
	var real, realRun int64
	if err := db.QueryRow(ctx, "INSERT INTO pibs (email, name) VALUES ('real@x.io', 'Real Person') RETURNING id").Scan(&real); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, "INSERT INTO runs (pib_id, cartridge_id, game, side) VALUES ($1, $2, 'emerald', 'magma') RETURNING id",
		real, cart[gen3.Emerald]).Scan(&realRun); err != nil {
		t.Fatal(err)
	}
	realTick := turf.LastTick(now.Add(-3 * 24 * time.Hour))
	exec("INSERT INTO ticks (at) VALUES ($1)", realTick)
	exec(`INSERT INTO turf_points (pib_id, run_id, side, zone, source, base, multiplier, points, at, tick)
		VALUES ($1, $2, 'magma', 'route-101', 'test', 5, 1, 5, $3, $4)`, real, realRun, realTick.Add(-time.Hour), realTick)
	exec("INSERT INTO dex_owners (pib_id, species, kind, at) VALUES ($1, 252, 'seen', now()), ($1, 252, 'caught', now())", real)
	exec("INSERT INTO messages (pib_id, ch, side, text) VALUES ($1, 'all', 'magma', 'hi')", real)

	var bst [387]int
	for i := range bst {
		bst[i] = 450 // C, roughly the average: the Score comes out as it does with a cartridge's
	}
	tiers := score.NewTiers(bst)
	dark, err := seed(ctx, db, 24, now, tiers, cart)
	if err != nil {
		t.Fatal(err)
	}
	seeded := " IN (" + seedPibs + ")"
	if n := q("SELECT count(*) FROM pibs WHERE id" + seeded); n != 24 {
		t.Fatalf("seed pibs = %d", n)
	}
	if m, a := q("SELECT count(*) FROM runs WHERE active AND side = 'magma' AND pib_id"+seeded), q("SELECT count(*) FROM runs WHERE active AND side = 'aqua' AND pib_id"+seeded); m != 12 || a != 12 {
		t.Errorf("sides %d/%d", m, a)
	}
	if n := q("SELECT count(*) FROM runs WHERE (game = 'ruby' AND side <> 'magma') OR (game = 'sapphire' AND side <> 'aqua')"); n != 0 {
		t.Errorf("%d runs on the wrong side for their cartridge", n)
	}
	if n := q("SELECT count(DISTINCT game) FROM runs WHERE pib_id" + seeded); n != 3 {
		t.Errorf("games = %d", n)
	}
	for _, table := range []string{"progress p JOIN runs r ON r.id = p.run_id", "scores r", "turf_pibs r"} {
		if n := q("SELECT count(*) FROM " + table + " WHERE r.pib_id" + seeded); n != 24 {
			t.Errorf("%s: %d rows", table, n)
		}
	}

	// Every Score adds up, stays within its maxima, has the title its total and flags give, and
	// agrees with progress and the Pokédex.
	rows, _ := db.Query(ctx, `SELECT s.story, s.pokedex, s.team, s.key_items, s.side_quests, s.rarities, s.total, s.title, s.grade,
			s.hall_of_fame, s.full_dex, s.badges, s.dex_owned, p.badges, p.dex_owned, p.dex_seen,
			(SELECT count(*) FROM dex_owners d WHERE d.pib_id = s.pib_id AND kind = 'caught'),
			(SELECT count(*) FROM dex_owners d WHERE d.pib_id = s.pib_id AND kind = 'seen')
		FROM scores s JOIN progress p ON p.run_id = s.run_id WHERE s.pib_id`+seeded)
	titles := map[string]int{}
	var p score.Parts
	var total, mask, owned, pBadges, pOwned, pSeen, caught, seen int
	var title, grade string
	var hof, full bool
	if _, err := pgx.ForEachRow(rows, []any{&p.Story, &p.Pokedex, &p.Team, &p.KeyItems, &p.Side, &p.Rarities, &total, &title, &grade,
		&hof, &full, &mask, &owned, &pBadges, &pOwned, &pSeen, &caught, &seen}, func() error {
		wantTitle, wantGrade := score.Title(total, hof, full)
		switch {
		case total != p.Total() || p.Story > 200 || p.Pokedex > 400 || p.Team > 150 || p.KeyItems > 100 || p.Side > 100 || p.Rarities > 50:
			t.Errorf("parts %+v, total %d", p, total)
		case title != wantTitle || grade != wantGrade:
			t.Errorf("total %d hof %v: %s %s, want %s %s", total, hof, title, grade, wantTitle, wantGrade)
		case bits.OnesCount(uint(mask)) != pBadges || mask != 1<<pBadges-1:
			t.Errorf("badges %b vs %d", mask, pBadges)
		case owned != pOwned || owned != caught || pSeen != seen || caught > seen || seen > 202:
			t.Errorf("dex owned %d/%d/%d seen %d/%d", owned, pOwned, caught, pSeen, seen)
		}
		titles[title]++
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if titles["Champion"]+titles["Elite Four"]+titles["Sky Pillar Legend"] == 0 || titles["Youngster"]+titles["Bug Catcher"] == 0 {
		t.Errorf("titles %v: want veterans and beginners", titles)
	}
	if n := q(`SELECT count(*) FROM dex_owners c WHERE kind = 'caught' AND NOT EXISTS (SELECT 1 FROM dex_owners s
		WHERE s.pib_id = c.pib_id AND s.species = c.species AND s.kind = 'seen' AND s.at <= c.at)`); n != 0 {
		t.Errorf("%d catches without an earlier seen", n)
	}
	if n := q("SELECT count(*) FROM trainer_points WHERE source LIKE 'first_%' AND pib_id" + seeded); n == 0 {
		t.Error("no server firsts")
	}
	if n := q("SELECT count(DISTINCT pib_id) FROM records WHERE id = 'owned' AND pib_id" + seeded); n != 24 {
		t.Errorf("%d seed Pibs with an owned record, want 24", n)
	}
	if n := q(`SELECT count(*) FROM records r JOIN scores s USING (pib_id) WHERE r.id IN ('badges8', 'champion') AND r.value > s.play_seconds`); n != 0 {
		t.Errorf("%d speed records slower than the whole play clock", n)
	}
	if n := q("SELECT count(*) FROM trainer_points WHERE source = 'first_catch' AND ref = 252"); n != 0 {
		t.Error("a seed Pib took a first the real Pib had")
	}
	if n := q("SELECT count(*) FROM trainer_points WHERE at < $1 OR at > $2", now.Add(-9*24*time.Hour), now); n != 0 {
		t.Errorf("%d points outside the last 8 days", n)
	}

	// The map is alive: both sides hold zones, some are contested, a fortress stands.
	c, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ps := pibs.New(db)
	ts := turf.New(db, runs.New(db, c, ps), ps)
	ts.Now = func() time.Time { return now }
	m, err := ts.Map(ctx)
	if err != nil {
		t.Fatal(err)
	}
	contested, fortress := 0, 0
	for _, z := range m.Zones {
		if z.Contested {
			contested++
		}
		if z.Holder != nil && (z.Share >= 0.85 || z.Share > 0 && z.Share <= 0.15) {
			fortress++
		}
	}
	t.Logf("titles %v; held %v, contested %d, fortresses %d, dark %d", titles, m.Held, contested, fortress, len(dark))
	if m.Held[runs.Magma] < 3 || m.Held[runs.Aqua] < 3 || contested < 2 || fortress < 1 {
		t.Errorf("held %v, contested %d, fortresses %d", m.Held, contested, fortress)
	}
	if n := q("SELECT count(*) FROM turf_points WHERE tick IS NOT NULL AND pib_id" + seeded); n == 0 {
		t.Error("no seed turf counted at past ticks")
	}
	if n := q("SELECT count(DISTINCT side) FROM messages WHERE ch = 'team'"); n != 2 {
		t.Errorf("team channels: %d", n)
	}
	if n := q("SELECT count(*) FROM alerts WHERE pib = $1", real); n != 2 {
		t.Errorf("the real Pib's alerts: %d", n)
	}
	if n := q("SELECT count(*) FROM notes"); n != len(noteSpots) {
		t.Errorf("notes: %d", n)
	}
	if len(dark) == 0 {
		t.Error("nobody goes dark")
	}

	// Again: the same crowd, not two.
	fingerprint := func() (s string) {
		if err := db.QueryRow(ctx, `SELECT string_agg(p.name || s.total || s.title || s.badges, ',' ORDER BY p.email)
			FROM pibs p JOIN scores s ON s.pib_id = p.id WHERE p.id`+seeded).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	before, points := fingerprint(), q("SELECT count(*) FROM trainer_points")
	if _, err := seed(ctx, db, 24, now, tiers, cart); err != nil {
		t.Fatal(err)
	}
	if fingerprint() != before || q("SELECT count(*) FROM trainer_points") != points || q("SELECT count(*) FROM pibs") != 25 {
		t.Error("a second seed is not the same crowd")
	}

	// -clear leaves only the real Pib's rows.
	if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { _, err := clearSeed(ctx, tx); return err }); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"pibs", "runs", "messages", "dex_owners", "turf_points", "ticks"} {
		if n := q("SELECT count(*) FROM " + table); n != 1 && !(table == "dex_owners" && n == 2) {
			t.Errorf("%s: %d rows left", table, n)
		}
	}
	for _, table := range []string{"progress", "scores", "trainer_points", "turf_pibs", "game_events", "alerts", "notes", "note_goods"} {
		if n := q("SELECT count(*) FROM " + table); n != 0 {
			t.Errorf("%s: %d rows left", table, n)
		}
	}
	var magma float64
	if err := db.QueryRow(ctx, "SELECT magma FROM zone_days WHERE zone = 'route-101' AND tick = $1", realTick).Scan(&magma); err != nil || magma != 5 {
		t.Errorf("the real tick's day: %v %v", magma, err)
	}
}
