package app

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"math"
	"math/bits"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/chat"
	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/postgres"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
	"github.com/tomassirio/PPPPv3/backend/migrations"
)

// dev-seed fills a local database with a crowd: Pibs (seed-<n>@seed.invalid) with runs, progress,
// Scores, Points, turf, Pokédex, chat, alerts and notes, a week of it, from a fixed random seed.
// Nobody can sign in as them, so no console ever boots for them (a console starts only from its own
// Pib's /ws/play). It writes every module's tables itself: a dev tool, not a module.
//
// The turf ticks of the last 8 days that never ran are added with ran_at 'epoch' (so -clear knows
// them), seed rows keep the tick that would have counted them, and turf.Rebuild derives zone_days
// and weeks again.

const seedPibs = "SELECT id FROM pibs WHERE email LIKE 'seed-%@seed.invalid'"

// DevSeed is pppp3 dev-seed [-n 24] [-clear]: the seed Pibs made afresh (or, with -clear, only removed).
func DevSeed(ctx context.Context, cfg config.Config, args []string) error {
	if !cfg.DevTools {
		return errors.New("dev-seed: PPPP_DEV_TOOLS is not true (it makes fake Pibs: never in production)")
	}
	fs := flag.NewFlagSet("dev-seed", flag.ContinueOnError)
	n := fs.Int("n", 24, "seed Pibs to make")
	clear := fs.Bool("clear", false, "remove the seed Pibs and everything tied to them, make none")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := turf.SetTick(cfg.TurfTick, cfg.TurfTZ); err != nil {
		return err
	}
	if err := turf.SetSeasons(cfg.Seasons, cfg.SeasonStart, cfg.SeasonTicks, cfg.SeasonCycle, cfg.SeasonNewCycle); err != nil {
		return err // Rebuild closes seasons (and empties the map) as the brain's ticks do
	}
	if err := turf.SetJackpots(cfg.SeasonJackpots); err != nil {
		return err
	}
	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := postgres.Migrate(ctx, db, migrations.FS); err != nil {
		return err
	}
	if *clear {
		var gone int64
		err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) (err error) { gone, err = clearSeed(ctx, tx); return err })
		if err == nil {
			slog.Info("dev-seed: cleared", "pibs", gone)
		}
		return err
	}
	cs, err := carts.New(db, cfg.DataDir)
	if err != nil {
		return err
	}
	cart := map[gen3.Game]int64{}
	for _, g := range []carts.Game{carts.GameRuby, carts.GameSapphire, carts.GameEmerald} {
		if c, err := cs.ForGame(ctx, g); err == nil {
			cart[gen3.Game(g)] = c.ID
		}
	}
	sc := score.New(db, nil, nil)
	sc.BaseTotals = baseTotals(cs) // the tiers the brain scores with
	dark, err := seed(ctx, db, *n, time.Now(), sc.Tiers(ctx), cart)
	if err != nil {
		return err
	}
	// Achievements, as the brain's checks would unlock them (now).
	ps := pibs.New(db)
	rs := runs.New(db, cs, ps)
	g := ground.New(func(int64, any) {}, cs)
	sc = score.New(db, rs, ps)
	re := report.New(db, rs, ps)
	ts := turf.New(db, rs, ps)
	re.Seasons, re.Earned = seasonsOf(ts), ts.Earned
	sc.Counts = counts(rs, feed.New(db), ts, re, ground.NewNotes(db, g, cs, cfg.NotesPerPib, cfg.NotesRetention))
	if _, err := db.Exec(ctx, "INSERT INTO notes_left (pib_id, n) SELECT pib_id, count(*) FROM notes WHERE pib_id IN ("+seedPibs+
		") GROUP BY pib_id ON CONFLICT DO NOTHING"); err != nil {
		return err
	}
	rows, _ := db.Query(ctx, seedPibs)
	seeded, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	for _, p := range seeded {
		if err := sc.Achieve(ctx, p, nil); err != nil {
			return fmt.Errorf("dev-seed: %w", err)
		}
	}
	// Each Grand Champion's top turf earner picked a pack (the Hall shows them).
	ss, err := ts.Seasons(ctx)
	if err != nil {
		return err
	}
	for i, x := range ss {
		if x.Grand == "" {
			continue
		}
		mvp, err := ts.MVPs(ctx, x.CycleFrom, x.To)
		if err != nil {
			return err
		}
		for side, m := range mvp {
			if x.Grand == "both" || x.Grand == string(side) {
				pack := []string{"birds", "towers", "dogs", "eon"}[(i+int(m.Pib))%4]
				if _, err := db.Exec(ctx, "INSERT INTO pack_picks (pib_id, season_n, pack, picked_at) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING",
					m.Pib, x.N, pack, x.To.Add(3*time.Hour)); err != nil {
					return err
				}
			}
		}
	}
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer rdb.Close()
	marks, err := ground.NewMarks(g, rdb, cfg.DataDir, ground.Limits{DarkFor: cfg.DarkFor, DarkEvery: cfg.DarkEvery})
	if err != nil {
		return err
	}
	for _, p := range dark { // ponytail: dark lasts PPPP_DARK_FOR (1h); seed again for fresh screenshots
		if _, err := marks.GoDark(ctx, p); err != nil {
			return fmt.Errorf("dev-seed: dark: %w", err)
		}
	}
	slog.Info("dev-seed: done", "pibs", *n, "dark", len(dark))
	return nil
}

// clearSeed deletes the seed Pibs and every row tied to them (and the ticks dev-seed added), then
// derives the turf's days again from what is left. It returns how many Pibs went.
func clearSeed(ctx context.Context, tx pgx.Tx) (int64, error) {
	in := " IN (" + seedPibs + ")"
	runsIn := " IN (SELECT id FROM runs WHERE pib_id" + in + ")"
	var gone int64
	for _, q := range []string{
		"DELETE FROM alerts WHERE pib" + in + " OR (kind IN ('dm', 'mention') AND ref IN (SELECT 'dm:' || pib_id FROM messages WHERE pib_id" + in +
			" UNION ALL SELECT ch || ':' || id FROM messages WHERE pib_id" + in + "))",
		"DELETE FROM note_goods WHERE pib_id" + in + " OR note_id IN (SELECT id FROM notes WHERE pib_id" + in + ")",
		"DELETE FROM notes WHERE pib_id" + in,
		"DELETE FROM messages WHERE pib_id" + in + " OR to_pib" + in,
		"DELETE FROM dex_owners WHERE pib_id" + in,
		"DELETE FROM trainer_points WHERE pib_id" + in,
		"DELETE FROM achievements WHERE pib_id" + in,
		"DELETE FROM records WHERE pib_id" + in,
		"DELETE FROM pack_picks WHERE pib_id" + in,
		"DELETE FROM mentor_gifts WHERE mentor_id" + in + " OR pupil_id" + in,
		"DELETE FROM mentors WHERE mentor_id" + in + " OR pupil_id" + in,
		"DELETE FROM achievement_checks WHERE pib_id" + in,
		"DELETE FROM notes_left WHERE pib_id" + in,
		"DELETE FROM scores WHERE pib_id" + in,
		"DELETE FROM turf_pibs WHERE pib_id" + in,
		"DELETE FROM turf_points WHERE pib_id" + in,
		"DELETE FROM game_events WHERE run_id" + runsIn,
		"DELETE FROM progress WHERE run_id" + runsIn,
		"DELETE FROM runs WHERE pib_id" + in,
		"DELETE FROM zone_days WHERE tick IN (SELECT at FROM ticks WHERE ran_at = 'epoch')",
		"DELETE FROM weeks WHERE tick IN (SELECT at FROM ticks WHERE ran_at = 'epoch')",
		"DELETE FROM seasons WHERE last_tick IN (SELECT at FROM ticks WHERE ran_at = 'epoch')",
		"DELETE FROM ticks WHERE ran_at = 'epoch'",
		"DELETE FROM pibs WHERE email LIKE 'seed-%@seed.invalid'",
	} {
		tag, err := tx.Exec(ctx, q)
		if err != nil {
			return 0, fmt.Errorf("dev-seed clear: %w", err)
		}
		gone = tag.RowsAffected()
	}
	return gone, turf.Rebuild(ctx, tx)
}

var seedNames = []string{"Lucia Fernández", "Mateo Gómez", "Camila Ruiz", "Joaquin Paz", "Valentina Soto",
	"Santiago Ibarra", "Martina López", "Benja Díaz", "Sofia Castro", "Juampi Ríos", "Agus Vera",
	"Facu Molina", "Delfi Herrera", "Nico Acosta", "Renata Silva", "Thiago Romero", "Emma Navarro",
	"Bruno Sosa", "Olivia Medina", "Lautaro Ortiz", "Mia Rojas", "Felipe Aguirre", "Isabella Cruz",
	"Nacho Benítez", "Abril Domínguez", "Tobias Peralta", "Julieta Ramos", "Gael Torres", "Cata Vega", "Dante Morales"}

// Zones each side leans on (on top of 1 for every zone a Pib has reached): Magma's volcano and
// land, Aqua's sea, and the middle both fight over. Lavaridge and Sootopolis end up fortresses.
var (
	magmaLean = map[string]float64{"lavaridge": 9, "route-112": 4, "route-111": 3, "fallarbor": 3, "route-113": 3,
		"rustboro": 3, "route-114": 2, "petalburg": 2, "verdanturf": 2, "route-116": 2}
	aquaLean = map[string]float64{"sootopolis": 9, "mossdeep": 4, "route-124": 3, "route-126": 3, "slateport": 3,
		"route-109": 3, "route-105": 2, "pacifidlog": 2, "dewford": 2, "route-107": 2}
	bothLean = map[string]float64{"mauville": 4, "route-110": 4, "route-119": 3, "lilycove": 3, "route-104": 3,
		"route-118": 3, "fortree": 2, "route-103": 2}
	// reach: the zones open from n badges on (story order, roughly).
	reach = []struct {
		badges int
		zones  []string
	}{
		{0, []string{"littleroot", "oldale", "petalburg", "rustboro", "route-101", "route-102", "route-103", "route-104", "route-116"}},
		{1, []string{"dewford", "slateport", "route-105", "route-106", "route-107", "route-108", "route-109", "route-110"}},
		{2, []string{"mauville", "verdanturf", "fallarbor", "lavaridge", "route-111", "route-112", "route-113", "route-114", "route-115", "route-117"}},
		{4, []string{"fortree", "route-118", "route-119", "route-120"}},
		{5, []string{"lilycove", "route-121", "route-122", "route-123", "route-124", "route-125", "mossdeep"}},
		{7, []string{"sootopolis", "pacifidlog", "ever-grande", "route-126", "route-127", "route-128", "route-129",
			"route-130", "route-131", "route-132", "route-133", "route-134"}},
	}
	chatTeam = map[runs.Side][]string{
		runs.Magma: {"Lavaridge held again. Keep the sun up over there.", "Mauville is close to even, two trainers each and it's ours tonight",
			"who's pushing Route 110 before the tick?", "Aqua keeps sneaking into Route 119 at night",
			"need someone on Route 104, it's flipping", "tick in a couple of hours, spend your cap!",
			"just got my 5th badge, heading to Fortree", "@%s Elite Four already? nice"},
		runs.Aqua: {"Sootopolis is a fortress, don't even bother", "Mossdeep needs bodies", "Route 110 is a coin flip, we can take it",
			"rain over Slateport again, love it", "who has Surf? Route 124 is free points",
			"Magma is stacking Mauville, counter it", "finally caught a Wailord", "@%s Lilycove is contested, go go"},
	}
	chatAll = []string{"gg on Mauville last night", "anyone seen a shiny on Route 119?", "Magma can keep the volcano, we have the sea",
		"first time in the Hall of Fame, that Elite Four is brutal", "how do I get the Devon Scope again?",
		"the daily tick is at 21:00 Buenos Aires right?", "Ruby gang", "the Battle Frontier is eating my evenings"}
	chatDMs   = [][]string{{"rematch at the Mauville gym?", "sure, after the tick", "deal"}, {"trade me a Lotad?", "for what", "a Zigzagoon, it knows Pickup", "fine lol"}}
	noteSpots = []struct {
		key  string
		x, y int16
	}{{"MAP_ROUTE101", 10, 12}, {"MAP_ROUTE102", 22, 8}, {"MAP_ROUTE104", 14, 40}, {"MAP_PETALBURG_CITY", 15, 9},
		{"MAP_RUSTBORO_CITY", 16, 20}, {"MAP_MAUVILLE_CITY", 22, 7}, {"MAP_ROUTE110", 12, 30}, {"MAP_SLATEPORT_CITY", 19, 25}}
)

type seedPib struct {
	id, run      int64
	name, handle string
	side         runs.Side
	game         gen3.Game
	start, last  time.Time
	badgeAt      []time.Time
	hof          bool
}

// seed clears the seed Pibs, then makes n of them, in one transaction. It returns the ones to go dark.
func seed(ctx context.Context, db *pgxpool.Pool, n int, now time.Time, tiers score.Tiers, cart map[gen3.Game]int64) (dark []int64, err error) {
	if n < 2 {
		return nil, errors.New("dev-seed: -n is at least 2")
	}
	pick := func(side runs.Side) []gen3.Game {
		var gs []gen3.Game
		for _, g := range []gen3.Game{gen3.Ruby, gen3.Sapphire, gen3.Emerald} {
			if cart[g] != 0 && (g == gen3.Emerald || (g == gen3.Ruby) == (side == runs.Aqua)) {
				gs = append(gs, g)
			}
		}
		return gs
	}
	if len(pick(runs.Magma)) == 0 || len(pick(runs.Aqua)) == 0 {
		return nil, errors.New("dev-seed: upload cartridges first (Sapphire or Emerald for Magma, Ruby or Emerald for Aqua)")
	}
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		dark = nil
		if _, err := clearSeed(ctx, tx); err != nil {
			return err
		}
		d, err := seedTx(ctx, tx, n, now, &tiers, cart, pick)
		dark = d
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("dev-seed: %w", err)
	}
	return dark, nil
}

func seedTx(ctx context.Context, tx pgx.Tx, n int, now time.Time, tiers *score.Tiers, cart map[gen3.Game]int64, pick func(runs.Side) []gen3.Game) ([]int64, error) {
	r := rand.New(rand.NewPCG(3, 2026))
	between := func(lo, hi int) int { return lo + r.IntN(hi-lo+1) }
	hours := func(lo, hi float64) time.Duration {
		return time.Duration((lo + r.Float64()*(hi-lo)) * float64(time.Hour))
	}

	// The ticks of the last 8 days; those that never ran are added, marked.
	for t, i := turf.LastTick(now), 0; i < 9; t, i = turf.LastTick(t.Add(-time.Second)), i+1 {
		if _, err := tx.Exec(ctx, "INSERT INTO ticks (at, ran_at) VALUES ($1, 'epoch') ON CONFLICT DO NOTHING", t); err != nil {
			return nil, err
		}
	}
	rows, _ := tx.Query(ctx, "SELECT at FROM ticks ORDER BY at")
	ticks, err := pgx.CollectRows(rows, pgx.RowTo[time.Time])
	if err != nil {
		return nil, err
	}
	tickOf := func(at time.Time) *time.Time { // the tick that counts a row: the first after it
		i, _ := slices.BinarySearchFunc(ticks, at, func(t, at time.Time) int {
			if t.After(at) {
				return 1
			}
			return -1
		})
		if i == len(ticks) {
			return nil
		}
		return &ticks[i]
	}
	// Species other Pibs caught are theirs to have been first at.
	rows, _ = tx.Query(ctx, "SELECT DISTINCT species FROM dex_owners WHERE kind = 'caught' AND pib_id NOT IN ("+seedPibs+")")
	taken, err := pgx.CollectRows(rows, pgx.RowTo[int32])
	if err != nil {
		return nil, err
	}

	type first struct {
		pib, run int64
		at       time.Time
		pts      int
	}
	firsts := map[[2]int64]first{} // {source kind, ref}: 0 catch, 1 badge, 2 champion
	firstAt := func(k, ref int64, f first) {
		if old, ok := firsts[[2]int64{k, ref}]; !ok || f.at.Before(old.at) {
			firsts[[2]int64{k, ref}] = f
		}
	}
	var points, owners, events, turfRows [][]any
	names := slices.Clone(seedNames)
	r.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
	vets, mids := max(2, n/5), n*2/5
	var pibs []*seedPib

	for i := range n {
		tier := 2 // 0 veteran, 1 middle, 2 beginner; sides alternate, so each tier splits evenly
		if i < vets {
			tier = 0
		} else if i < vets+mids {
			tier = 1
		}
		p := &seedPib{name: names[i%len(names)], side: runs.Magma}
		if i >= len(names) {
			p.name = fmt.Sprintf("%s %d", strings.Fields(p.name)[0], i/len(names)+1)
		}
		if i%2 == 1 {
			p.side = runs.Aqua
		}
		gs := pick(p.side)
		p.game = gs[r.IntN(len(gs))]

		var badges, caught, extra, topLv, partyN int
		var playH, startD float64
		switch tier {
		case 0:
			badges, caught, extra, topLv, partyN, playH, startD = between(6, 8), between(120, 190), between(4, 10), between(50, 72), 6, 35+r.Float64()*45, 7+r.Float64()
			if badges < 8 && r.IntN(2) == 0 {
				badges = 8
			}
		case 1:
			badges, caught, extra, topLv, partyN, playH, startD = between(3, 5), between(35, 100), between(8, 25), between(22, 42), between(4, 6), 10+r.Float64()*20, 4+r.Float64()*3
		default:
			badges, caught, extra, topLv, partyN, playH, startD = between(0, 2), between(4, 30), between(3, 12), between(5, 18), between(1, 4), 1+r.Float64()*7, 0.5+r.Float64()*2.5
		}
		partyN = min(partyN, caught)
		p.start = now.Add(-time.Duration(startD * 24 * float64(time.Hour)))
		switch b := r.IntN(20); { // last seen: now, minutes, hours or days ago
		case b < 6:
			p.last = now.Add(-hours(0, 0.03))
		case b < 11:
			p.last = now.Add(-hours(0.08, 0.9))
		case b < 16:
			p.last = now.Add(-hours(1, 20))
		default:
			p.last = now.Add(-hours(24, 96))
		}
		if floor := p.start.Add(time.Hour + time.Duration(playH*float64(time.Hour)/4)); p.last.Before(floor) {
			p.last = floor
		}
		if p.last.After(now) {
			p.last = now
		}
		at := func(f float64) time.Time { return p.start.Add(time.Duration(f * float64(p.last.Sub(p.start)))) }
		p.hof = badges == 8 && r.Float64() < 0.8

		if err := tx.QueryRow(ctx, "INSERT INTO pibs (email, name, origin, created_at, last_seen_at) VALUES ($1, $2, 'seed', $3, $4) RETURNING id, handle",
			fmt.Sprintf("seed-%d@seed.invalid", i+1), p.name, p.start.Add(-10*time.Minute), p.last).Scan(&p.id, &p.handle); err != nil {
			return nil, err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO runs (pib_id, cartridge_id, side, started_at, game, tone) VALUES ($1, $2, $3, $4, $5,
			(SELECT min(n) FROM generate_series(0, 1000) n WHERE NOT EXISTS (SELECT 1 FROM runs WHERE side = $3 AND active AND tone = n))) RETURNING id`,
			p.id, cart[p.game], p.side, p.start, p.game).Scan(&p.run); err != nil {
			return nil, err
		}
		pt := func(source string, ref int64, pts int, at time.Time) {
			points = append(points, []any{p.id, p.run, source, ref, pts, pts, at}) // seed Pibs have no mode: ×1
		}
		ev := func(kind string, data map[string]any, at time.Time) {
			b, _ := json.Marshal(data)
			events = append(events, []any{p.run, kind, string(b), at})
		}

		// The Pokédex: the Hoenn Dex (no Jirachi, Deoxys) in a jittered story order.
		order := slices.Clone(gen3.HoennDex[:200])
		key := map[uint16]float64{}
		for j, d := range order {
			key[d] = float64(j) + r.Float64()*30
		}
		slices.SortFunc(order, func(a, b uint16) int { return cmp.Compare(key[a], key[b]) })
		if p.hof { // a Champion caught their cover legend and a few more, late
			legends := []uint16{map[gen3.Game]uint16{gen3.Ruby: 383, gen3.Sapphire: 382, gen3.Emerald: 384}[p.game]}
			for _, d := range r.Perm(5)[:between(1, 3)] {
				legends = append(legends, uint16(377+d)) // the Regis, Latias, Latios
			}
			order = slices.DeleteFunc(order, func(d uint16) bool { return slices.Contains(legends, d) })
			order = slices.Insert(order, caught-len(legends), legends...)
		}
		var snap gen3.Snapshot
		set := func(b *[52]byte, d uint16) { b[(d-1)/8] |= 1 << ((d - 1) % 8) }
		for j, d := range order[:min(200, caught+extra)] {
			seenAt := at((float64(j) + r.Float64()) / float64(caught+extra+1))
			set(&snap.Seen, d)
			owners = append(owners, []any{p.id, int32(d), "seen", seenAt})
			pt("seen", int64(d), max(1, tiers.Of(d).Pts/5), seenAt)
			if j >= caught {
				continue
			}
			caughtAt := seenAt.Add(hours(0, 0.5))
			set(&snap.Owned, d)
			owners = append(owners, []any{p.id, int32(d), "caught", caughtAt})
			pts := tiers.Of(d).Pts
			if tiers.Legendary(d) {
				pts *= 2
			}
			pt("catch", int64(d), pts, caughtAt)
			ev("catch", map[string]any{"dex": d}, caughtAt)
			if !slices.Contains(taken, int32(d)) {
				firstAt(0, int64(d), first{p.id, p.run, caughtAt, tiers.Of(d).Pts})
			}
		}
		snap.Held = snap.Owned

		// Badges, the Elite Four, the Hall of Fame.
		for b := 1; b <= badges; b++ {
			t := at((float64(b) - 0.5 + r.Float64()*0.4) / float64(badges+1))
			p.badgeAt = append(p.badgeAt, t)
			snap.Badges |= 1 << (b - 1)
			pt("badge", int64(b), 50, t)
			ev("badge", map[string]any{"badge": b}, t)
			firstAt(1, int64(b), first{p.id, p.run, t, 100})
		}
		if p.hof {
			for m := 1; m <= 4; m++ {
				t := at(0.95 + float64(m)*0.007)
				pt("e4", int64(m), 25, t)
				ev("e4", map[string]any{"member": m}, t)
			}
			t := at(0.985)
			pt("champion", 0, 200, t)
			ev("champion", map[string]any{}, t)
			firstAt(2, 0, first{p.id, p.run, t, 300})
			snap.GameClear, snap.NationalDex = true, r.Float64() < 0.6
		}

		// The party: from the later half of what was caught, the best near the top level.
		cands := slices.Clone(order[caught/2 : caught])
		r.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		for j, d := range cands[:partyN] {
			lv := topLv
			if j > 0 {
				lv = max(2, topLv-between(0, 12))
			}
			maxHP := uint16(12 + lv*3)
			m := gen3.Mon{Personality: r.Uint32(), Species: speciesOf(d), Dex: d, Level: uint8(lv), MaxHP: maxHP,
				HP: uint16(float64(maxHP) * (0.3 + r.Float64()*0.7))}
			for k, step := range []struct{ lv, pts int }{{25, 5}, {50, 10}, {75, 25}} {
				if lv >= step.lv {
					pt("level", int64(m.Personality)*1000+int64(step.lv), step.pts, at(0.3+0.25*float64(k)+r.Float64()*0.2))
				}
			}
			snap.Party = append(snap.Party, m)
		}
		if tier == 0 && r.IntN(3) == 0 { // a shiny now and then
			snap.Party[0].Shiny = true
			snap.Shinies = []uint32{snap.Party[0].Personality}
			pt("shiny", int64(snap.Party[0].Personality), 100, at(0.6))
		}
		snap.TopLevel = uint8(topLv)

		// The rest of the Score's reads.
		list := gen3.KeyItems(p.game)
		snap.KeyItems = list[:len(list)*(badges+1)/10]
		snap.HMs = uint8(1<<min(badges, 8) - 1)
		planted := tier < 2 && r.IntN(2) == 0
		if planted {
			for k := range between(2, 6) {
				t := at(r.Float64())
				pt("plant", t.Unix()/86400*1000+int64(k), 1, t)
			}
		}
		if tier < 2 {
			snap.SecretBase = r.Float64() < 0.6
			if r.Float64() < 0.4 {
				snap.Contest = between(1, 12)
			}
		}
		if tier == 0 {
			snap.Tower[0] = uint16(between(0, 30))
			if p.game == gen3.Emerald && p.hof {
				snap.Symbols = uint16(between(0, 7)) & 0b10101 // a few silvers
			}
		}
		snap.Name = strings.ToUpper(strings.Fields(p.name)[0])
		snap.Name = snap.Name[:min(7, len(snap.Name))]
		snap.DexSeen, snap.DexOwned = popcount(snap.Seen), popcount(snap.Owned)
		play := int(playH * 3600)

		// Trainers beaten: Points, and turf below.
		trainerIDs := r.Perm(850)[:[]int{between(60, 110), between(25, 60), between(3, 20)}[tier]]
		type earn struct {
			at     time.Time
			source string
			base   float64
			ref    *int64
		}
		var earns []earn
		for _, id := range trainerIDs {
			t, ref := at(r.Float64()), int64(id+1)
			pt("trainer", ref, 2, t)
			earns = append(earns, earn{t, "trainer", 2, &ref})
		}
		for _, t := range p.badgeAt {
			earns = append(earns, earn{t, "badge", 10, nil})
		}
		for k := range caught { // repeat catches feed turf, a few at a time
			if k%3 == 0 {
				earns = append(earns, earn{at(r.Float64()), "catch", float64(between(1, 3)), nil})
			}
		}
		for t := p.start.Add(hours(0, 2)); t.Before(p.last); t = t.Add(hours(0.2, 3)) { // presence while playing
			earns = append(earns, earn{t, "presence", 0.5 * float64(topLv) / 25, nil})
			if r.IntN(25) == 0 {
				earns = append(earns, earn{t.Add(time.Minute), "blackout", 1, nil})
			}
		}
		slices.SortFunc(earns, func(a, b earn) int { return a.at.Compare(b.at) })
		used, usedPresence, day := 0.0, 0.0, time.Time{}
		lastZone := "littleroot"
		for _, e := range earns {
			if d := turf.LastTick(e.at); !d.Equal(day) { // the daily cap, as turf.Earn
				used, usedPresence, day = 0, 0, d
			}
			b := min(e.base, turf.Cap-used)
			if e.source == "presence" {
				b = min(b, 30-usedPresence)
			}
			if b <= 0 {
				continue
			}
			zone := lastZone
			badgesThen := 0
			for _, t := range p.badgeAt {
				if !t.After(e.at) {
					badgesThen++
				}
			}
			if e.source == "badge" {
				zone = gen3.BadgeTown(badgesThen)
			} else {
				zone = leanZone(r, p.side, badgesThen)
			}
			side := p.side
			if e.source == "blackout" {
				side = otherSide(side)
			}
			mult := seedHome(side, zone)
			turfRows = append(turfRows, []any{p.id, p.run, string(side), zone, e.source, b, mult, math.Round(b*mult*10) / 10, e.at, tickOf(e.at), e.ref})
			used += b
			if e.source == "presence" {
				usedPresence += b
			}
			lastZone = zone
		}
		group, num := mapOf(p.game, lastZone)
		snap.MapGroup, snap.MapNum = group, num

		// Progress, the Score, turf's view of the Pib.
		party, _ := json.Marshal(snap.Party)
		if _, err := tx.Exec(ctx, `INSERT INTO progress (run_id, trainer, badges, dex_seen, dex_owned, map_group, map_num, play_seconds, party, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, p.run, snap.Name, bits.OnesCount8(snap.Badges), snap.DexSeen, snap.DexOwned,
			group, num, play, party, p.last); err != nil {
			return nil, err
		}
		parts := score.Of(snap, p.game, tiers, planted)
		reached := p.last.Add(-hours(0, 3))
		if reached.Before(p.start) {
			reached = p.start
		}
		full := score.FullDex(snap)
		title, grade := score.Title(parts.Total(), p.hof, full)
		type dot struct {
			Dex   uint16 `json:"dex"`
			Level uint8  `json:"level"`
		}
		var dots []dot
		for _, m := range snap.Party {
			dots = append(dots, dot{m.Dex, m.Level})
		}
		dj, _ := json.Marshal(dots)
		if _, err := tx.Exec(ctx, `INSERT INTO scores (run_id, pib_id, team_side, story, pokedex, team, key_items, side_quests, rarities, total,
				title, grade, hall_of_fame, full_dex, reached_at, game, badges, dex_owned, play_seconds, party, map_group, map_num, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23)`,
			p.run, p.id, p.side, parts.Story, parts.Pokedex, parts.Team, parts.KeyItems, parts.Side, parts.Rarities, parts.Total(),
			title, grade, p.hof, full, reached, p.game, int(snap.Badges), snap.DexOwned, play, dj,
			group, num, p.last); err != nil {
			return nil, err
		}
		sh := score.SnapHave(snap)
		have, _ := json.Marshal(sh) // the report's part of achievements; DevSeed checks them after
		if _, err := tx.Exec(ctx, "INSERT INTO achievement_checks (pib_id, have, at) VALUES ($1, $2, $3)", p.id, have, p.last); err != nil {
			return nil, err
		}
		// Records the reports would have set (turf and streak: DevSeed's checks). Speed ones: the play
		// clock at the 8th badge, the Champion's a little later.
		recs := map[string]float64{"owned": float64(sh["own50"]), "catches": float64(sh["catch100"]), "shinies": float64(len(snap.Shinies)),
			"toplevel": float64(sh["lv50"]), "tower": float64(sh["tower21"]), "trainers": float64(sh["trainers50"]), "ribbons": float64(sh["ribbons10"])}
		recs["catches"] = float64(max(sh["catch100"], caught+extra)) // the seed's snapshots have no capture count
		recs["trainers"] = float64(max(sh["trainers50"], len(trainerIDs)))
		recs["streak"] = float64(between(1, 9)) // as if they had claimed reports (the seed makes no claims)
		recAt := map[string]time.Time{}
		if len(p.badgeAt) == 8 {
			t := p.badgeAt[7]
			recs["badges8"] = math.Round(float64(play) * float64(t.Sub(p.start)) / float64(p.last.Sub(p.start)))
			recAt["badges8"] = t
			if p.hof {
				recs["champion"], recAt["champion"] = math.Round(recs["badges8"]*1.08)+float64(between(600, 5400)), t.Add(hours(1, 6))
			}
		}
		for id, v := range recs {
			when, ok := recAt[id]
			if !ok || when.After(p.last) {
				when = p.last
			}
			if v > 0 {
				if _, err := tx.Exec(ctx, "INSERT INTO records (pib_id, id, value, at) VALUES ($1, $2, $3, $4)", p.id, id, v, when); err != nil {
					return nil, err
				}
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO turf_pibs (pib_id, run_id, side, game, badges, top_level, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, p.id, p.run, p.side, p.game, bits.OnesCount8(snap.Badges), topLv, p.last); err != nil {
			return nil, err
		}
		pibs = append(pibs, p)
	}

	for _, c := range []struct {
		table string
		cols  []string
		rows  [][]any
	}{
		{"trainer_points", []string{"pib_id", "run_id", "source", "ref", "base", "points", "at"}, points},
		{"dex_owners", []string{"pib_id", "species", "kind", "at"}, owners},
		{"game_events", []string{"run_id", "kind", "payload", "at"}, events},
		{"turf_points", []string{"pib_id", "run_id", "side", "zone", "source", "base", "multiplier", "points", "at", "tick", "ref"}, turfRows},
	} {
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{c.table}, c.cols, pgx.CopyFromRows(c.rows)); err != nil {
			return nil, fmt.Errorf("%s: %w", c.table, err)
		}
	}
	// Server firsts: whoever got there first among the seed Pibs, unless a real Pib already has it.
	for k, f := range firsts {
		source := []string{"first_catch", "first_badge", "first_champion"}[k[0]]
		if _, err := tx.Exec(ctx, `INSERT INTO trainer_points (pib_id, run_id, source, ref, base, points, at) VALUES ($1, $2, $3, $4, $5, $5, $6)
			ON CONFLICT DO NOTHING`, f.pib, f.run, source, k[1], f.pts, f.at); err != nil {
			return nil, err
		}
	}
	if err := turf.Rebuild(ctx, tx); err != nil {
		return nil, err
	}
	return seedSocial(ctx, tx, r, now, pibs)
}

// seedSocial writes chat (both team channels, Everyone, DMs), DMs and mentions to the real Pibs with
// their alerts, and notes; it returns the Pibs to go dark: three of those playing now.
func seedSocial(ctx context.Context, tx pgx.Tx, r *rand.Rand, now time.Time, pibs []*seedPib) ([]int64, error) {
	line := func(from *seedPib, ch string, to *int64, text string, at time.Time) (int64, error) {
		var id int64
		err := tx.QueryRow(ctx, "INSERT INTO messages (pib_id, ch, side, to_pib, text, at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id",
			from.id, ch, from.side, to, text, at).Scan(&id)
		return id, err
	}
	onSide := func(s runs.Side) []*seedPib {
		var out []*seedPib
		for _, p := range pibs {
			if p.side == s {
				out = append(out, p)
			}
		}
		return out
	}
	ago := func(k, of int) time.Time { return now.Add(-time.Duration(of-k) * 47 * time.Minute) }
	for _, s := range []runs.Side{runs.Magma, runs.Aqua} {
		team := onSide(s)
		for k, text := range chatTeam[s] {
			from := team[k%len(team)]
			if strings.Contains(text, "%s") {
				text = fmt.Sprintf(text, team[(k+1)%len(team)].handle)
			}
			if _, err := line(from, "team", nil, text, ago(k, len(chatTeam[s]))); err != nil {
				return nil, err
			}
		}
	}
	for k, text := range chatAll {
		if _, err := line(pibs[(k*5)%len(pibs)], "all", nil, text, ago(k, len(chatAll))); err != nil {
			return nil, err
		}
	}
	for k, convo := range chatDMs {
		a, b := pibs[(k*2)%len(pibs)], pibs[(k*2+3)%len(pibs)]
		for j, text := range convo {
			from, to := a, b
			if j%2 == 1 {
				from, to = b, a
			}
			if _, err := line(from, "dm", &to.id, text, ago(j, 4)); err != nil {
				return nil, err
			}
		}
	}

	// The real Pibs get a DM and a mention in Everyone, with their alerts (unread).
	rows, _ := tx.Query(ctx, "SELECT id, handle FROM pibs WHERE email NOT LIKE 'seed-%@seed.invalid' ORDER BY id")
	type person struct {
		ID     int64
		Handle string
	}
	reals, err := pgx.CollectRows(rows, pgx.RowToStructByPos[person])
	if err != nil {
		return nil, err
	}
	for k, rp := range reals {
		from := pibs[(k+1)%len(pibs)]
		text := "hey, want to team up on Route 110 before the tick?"
		at := now.Add(-time.Duration(20+k*7) * time.Minute)
		id, err := line(from, "dm", &rp.ID, text, at)
		if err != nil {
			return nil, err
		}
		k1, t1, r1 := mentionAlert("dm", chat.Line{ID: id, Ch: "dm", From: chat.From{Pib: from.id, Handle: from.handle}, Text: text})
		from2 := pibs[(k+4)%len(pibs)]
		text2 := "@" + rp.Handle + " you coming to Mauville tonight?"
		id2, err := line(from2, "all", nil, text2, at.Add(5*time.Minute))
		if err != nil {
			return nil, err
		}
		k2, t2, r2 := mentionAlert("mention", chat.Line{ID: id2, Ch: "all", From: chat.From{Pib: from2.id, Handle: from2.handle}, Text: text2})
		for _, a := range []struct {
			kind, text, ref string
			at              time.Time
		}{{string(k1), t1, r1, at}, {string(k2), t2, r2, at.Add(5 * time.Minute)}} {
			if _, err := tx.Exec(ctx, "INSERT INTO alerts (pib, kind, text, ref, at) VALUES ($1, $2, $3, $4, $5)",
				rp.ID, a.kind, a.text, a.ref, a.at); err != nil {
				return nil, err
			}
		}
	}

	// Notes on the ground, a couple for a team only, and some found good.
	var noteIDs []int64
	for k, spot := range noteSpots {
		p := pibs[(k*3)%len(pibs)]
		scope := "public"
		if k%4 == 3 {
			scope = "team"
		}
		text := ground.Render(r.IntN(len(ground.Phrases)), ground.Things[r.IntN(len(ground.Things))], nil, 0, "")
		var id int64
		if err := tx.QueryRow(ctx, "INSERT INTO notes (pib_id, handle, map, x, y, scope, side, text, at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id",
			p.id, p.handle, spot.key, spot.x, spot.y, scope, p.side, text, now.Add(-time.Duration(k+1)*5*time.Hour)).Scan(&id); err != nil {
			return nil, err
		}
		noteIDs = append(noteIDs, id)
	}
	for k, id := range noteIDs {
		for j := range k % 4 {
			if _, err := tx.Exec(ctx, "INSERT INTO note_goods (note_id, pib_id) VALUES ($1, $2) ON CONFLICT DO NOTHING",
				id, pibs[(k*3+j+1)%len(pibs)].id); err != nil {
				return nil, err
			}
		}
	}

	var dark []int64
	for _, p := range pibs {
		if now.Sub(p.last) < 2*time.Minute && len(dark) < 3 {
			dark = append(dark, p.id)
		}
	}
	return dark, nil
}

// leanZone picks where a Pib of side with this many badges earns: a zone they have reached,
// weighted by their side's lean.
func leanZone(r *rand.Rand, side runs.Side, badges int) string {
	lean := magmaLean
	if side == runs.Aqua {
		lean = aquaLean
	}
	var zones []string
	var w []float64
	total := 0.0
	for _, step := range reach {
		if badges < step.badges {
			break
		}
		for _, z := range step.zones {
			x := 1 + lean[z] + bothLean[z]
			zones, w, total = append(zones, z), append(w, x), total+x
		}
	}
	x := r.Float64() * total
	for i, z := range zones {
		if x -= w[i]; x < 0 {
			return z
		}
	}
	return zones[len(zones)-1]
}

// seedHome is turf's home-ground bonus (the handicap taken as 1): Magma ×1.15 on land, Aqua ×1.3 at sea.
func seedHome(side runs.Side, zone string) float64 {
	i := slices.IndexFunc(gen3.Zones, func(z gen3.Zone) bool { return z.ID == zone })
	switch sea := gen3.Zones[i].Sea; {
	case side == runs.Magma && !sea:
		return 1.15
	case side == runs.Aqua && sea:
		return 1.3
	}
	return 1
}

func otherSide(s runs.Side) runs.Side {
	if s == runs.Magma {
		return runs.Aqua
	}
	return runs.Magma
}

// mapOf is an outdoor map of zone in game g (group 0 holds every town and route).
func mapOf(g gen3.Game, zone string) (int8, int8) {
	for num := int8(0); num < 60; num++ {
		if z, _ := gen3.ZoneOf(g, 0, num); z == zone {
			return 0, num
		}
	}
	return 0, 0
}

// speciesOf is the games' internal species index of a National Dex number.
func speciesOf(dex uint16) uint16 {
	for s := uint16(1); s <= 411; s++ {
		if gen3.NationalDex(s) == dex {
			return s
		}
	}
	return 0
}

func popcount(b [52]byte) int {
	n := 0
	for _, x := range b {
		n += bits.OnesCount8(x)
	}
	return n
}
