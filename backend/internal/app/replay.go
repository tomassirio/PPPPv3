package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/dex"
	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/mentor"
	"github.com/tomassirio/PPPPv3/backend/internal/nuzlocke"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/postgres"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
	"github.com/tomassirio/PPPPv3/backend/internal/veterans"
	"github.com/tomassirio/PPPPv3/backend/migrations"
)

// replayTables are each reader's tables, for the counts replay prints.
var replayTables = map[string][]string{
	"feed":     {"game_events", "progress"},
	"turf":     {"turf_points", "turf_pibs", "ticks", "zone_days", "weeks", "seasons", "turf_handicaps"},
	"score":    {"scores", "trainer_points", "achievements", "achievement_checks", "records", "tier_ups"},
	"dex":      {"dex_owners"},
	"veterans": {"vet_collections", "vet_mons", "vet_v1_players", "vet_progress", "vet_milestones", "vet_withdrawals", "vet_dex_imports"},
	"nuzlocke": {"nuzlocke_areas", "nuzlocke_dead", "nuzlocke_balls", "nuzlocke_trainer", "nuzlocke_memory"},
	"chat":     {"messages"},
	"notes":    {"notes", "note_goods", "notes_left"},
	"watch":    {"spy_targets"},
	"pibs":     {"pibs", "access_requests"},
	"runs":     {"runs"},
	"report":   {"daily_claims", "pack_picks", "konami", "gifts"},
	"mentor":   {"mentors", "mentor_gifts"},
}

// readerNames is every reader, in the order `all` replays them: runs and Pibs first, as the live
// readers apply them before what points at them.
var readerNames = []string{"pibs", "runs", "feed", "turf", "score", "dex", "veterans", "watch", "report", "mentor", "nuzlocke", "chat", "notes"}

// sortReaders puts readers in readerNames' order.
func sortReaders(rs []events.Reader) {
	slices.SortStableFunc(rs, func(a, b events.Reader) int {
		return slices.Index(readerNames, a.Name) - slices.Index(readerNames, b.Name)
	})
}

// eventsDir is where the archive keeps events trimmed from Redis (events.Archive).
func eventsDir(dataDir string) string { return filepath.Join(dataDir, "events") }

// ArchiveEvents is pppp3 archive: every topic's whole UTC days older than PPPP_EVENTS_KEEP move from
// Redis to <data>/events (events.Archive). Safe with the brain running; a CronJob runs it daily.
func ArchiveEvents(ctx context.Context, cfg config.Config, out io.Writer) error {
	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer rdb.Close()
	var topics []string
	iter := rdb.ScanType(ctx, 0, "ev:*", 100, "stream").Iterator()
	for iter.Next(ctx) {
		topics = append(topics, iter.Val())
	}
	if err := iter.Err(); err != nil {
		return fmt.Errorf("archive: %w", err)
	}
	slices.Sort(topics)
	before := time.Now().Add(-cfg.EventsKeep)
	for _, t := range topics {
		n, err := events.Archive(ctx, db, rdb, eventsDir(cfg.DataDir), t, before)
		fmt.Fprintf(out, "%s: %d events archived\n", t, n)
		if err != nil {
			return fmt.Errorf("archive: %w", err)
		}
	}
	return nil
}

// Replay is pppp3 replay READER… [--dry-run]: each reader's tables wiped back to genesis and rebuilt
// from its events, in one transaction (rolled back with --dry-run), printing each table's rows
// before and after. Safe with the brain running: its reader waits, then goes on from the replay's
// offsets. No side effects: no toasts, bells or chat lines are wired here.
func Replay(ctx context.Context, cfg config.Config, args []string, out io.Writer) error {
	var names []string
	dry := false
	for _, a := range args {
		switch {
		case a == "--dry-run":
			dry = true
		case a == "all":
			names = append(names, readerNames...)
		case replayTables[a] != nil:
			names = append(names, a)
		default:
			return fmt.Errorf("replay: unknown reader %q", a)
		}
	}
	if len(names) == 0 {
		return errors.New("usage: pppp3 replay " + strings.Join(readerNames, "|") + "|all… [--dry-run]")
	}
	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := postgres.Migrate(ctx, db, migrations.FS); err != nil {
		return err
	}
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer rdb.Close()
	if err := turf.SetTick(cfg.TurfTick, cfg.TurfTZ); err != nil {
		return err
	}
	if err := turf.SetSeasons(cfg.Seasons, cfg.SeasonStart, cfg.SeasonTicks, cfg.SeasonCycle, cfg.SeasonNewCycle); err != nil {
		return err
	}
	pibUUIDs(db) // events apply to the Pib with their uuid
	readers, err := rebuilders(db, rdb, cfg)
	if err != nil {
		return err
	}
	sortReaders(readers)
	for _, r := range readers {
		if !slices.Contains(names, r.Name) {
			continue
		}
		tables := replayTables[r.Name]
		before := map[string]int64{}
		for _, tb := range tables {
			var n int64
			if err := db.QueryRow(ctx, "SELECT count(*) FROM "+pgx.Identifier{tb}.Sanitize()).Scan(&n); err != nil {
				return err
			}
			before[tb] = n
		}
		settle := r.Settle
		r.Settle = func(ctx context.Context, tx pgx.Tx) error { // then the counts, before the commit
			if settle != nil {
				if err := settle(ctx, tx); err != nil {
					return err
				}
			}
			for _, tb := range tables {
				var after int64
				if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+pgx.Identifier{tb}.Sanitize()).Scan(&after); err != nil {
					return err
				}
				fmt.Fprintf(out, "%s: %s %d rows, replayed %d\n", r.Name, tb, before[tb], after)
			}
			return nil
		}
		if err := r.Replay(ctx, db, rdb, !dry); err != nil {
			return fmt.Errorf("replay %s: %w", r.Name, err)
		}
		var offs []string
		rows, err := db.Query(ctx, "SELECT topic || ' ' || id FROM event_offsets WHERE reader = $1 ORDER BY topic", r.Name)
		if err == nil {
			offs, err = pgx.CollectRows(rows, pgx.RowTo[string])
		}
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s: offsets %v\n", r.Name, offs)
	}
	if dry {
		fmt.Fprintln(out, "replay: dry run, nothing changed")
		return nil
	}
	fmt.Fprintln(out, "replay: done")
	return nil
}

// rebuilders are every reader, wired as the brain wires them without its side effects (no toasts,
// bells or chat lines): for a replay, or the admin's state at a time (history.go).
func rebuilders(db *pgxpool.Pool, rdb *redis.Client, cfg config.Config) ([]events.Reader, error) {
	loc, err := time.LoadLocation(cfg.TurfTZ)
	if err != nil {
		return nil, err
	}
	ps := pibs.New(db)
	cs, err := carts.New(db, cfg.DataDir)
	if err != nil {
		return nil, err
	}
	rs := runs.New(db, cs, ps)
	f, t := feed.New(db), turf.New(db, rs, ps)
	sc := score.New(db, rs, ps)
	sc.DayStart, sc.WeekStart, sc.BaseTotals = turf.LastTick, turf.WeekStart, baseTotals(cs)
	sc.Mentors = mentorsOf(mentor.New(db, rs, ps, loc))
	notes := ground.NewNotes(db, ground.New(func(int64, any) {}, cs), cs, cfg.NotesPerPib, cfg.NotesRetention)
	sc.Counts = counts(rs, f, t, report.New(db, rs, ps), notes)
	dx := dex.New(db, rs, ps, cs)
	dx.Tiers = func(ctx context.Context) (tt [387]dex.Tier) {
		for i, x := range sc.Tiers(ctx) {
			tt[i] = dex.Tier{Letter: x.Letter, Points: x.Pts}
		}
		return tt
	}
	nz := nuzReader{svc: nuzlocke.New(db), world: nuzlockeWorld(cs)}
	readers := append(append(projections(rdb, f, t, sc, dx, veterans.New(db), nz, effects{}), playerReaders()...), socialReaders()...)
	for i := range readers {
		readers[i].Archive = eventsDir(cfg.DataDir)
	}
	sortReaders(readers)
	return readers, nil
}
