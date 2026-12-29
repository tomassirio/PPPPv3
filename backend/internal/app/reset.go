package app

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/postgres"
	"github.com/tomassirio/PPPPv3/backend/migrations"
)

// keepTables survive reset-world: Pibs (admins, handles, mutes, v2 Trainer Scores are columns),
// access requests, cartridges, the veterans' imports (collections, v1's players) and migration bookkeeping. Every other table is game progress and is
// emptied, tables added later included; runs too, so everyone picks a side and game again.
var keepTables = []string{"pibs", "access_requests", "cartridges", "vet_collections", "vet_mons", "vet_v1_players", "push_key", "push_subs", "schema_migrations"}

// wipeDirs are the game's files under PPPP_DATA_DIR (roms/ stays): saves, states, archived runs'
// files, bloodstain replays, archived events.
var wipeDirs = []string{"saves", "states", "archive", "replays", "events"}

// keepKeys are the Redis key prefixes that stay: sessions. Every other key is game state.
var keepKeys = []string{"sess:", "pibsess:"}

// ResetWorld is pppp3 reset-world --yes: the world wiped before launch, behind a closed gate.
func ResetWorld(ctx context.Context, cfg config.Config, args []string, out io.Writer) error {
	if len(args) != 1 || args[0] != "--yes" {
		return errors.New("usage: pppp3 reset-world --yes (it deletes every Pib's game: saves, turf, scores, chat)")
	}
	if !gateOf(cfg).isClosed() {
		return errors.New("reset-world: the launch gate is open (PPPP_COMING_SOON, PPPP_LAUNCH_AT): close it first")
	}
	if err := workersIdle(ctx, cfg.Addr); err != nil {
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
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer rdb.Close()
	if err := resetWorld(ctx, db, rdb, cfg.DataDir, out); err != nil {
		return err
	}
	fmt.Fprintln(out, "reset-world: done. Restart the brain, then scale the workers back.")
	return nil
}

// workersIdle refuses while a worker is linked to the brain listening on addr (PPPP_ADDR): its
// consoles would write their saves back. It reads the brain's pppp_workers gauge (/metrics). No
// brain answering means no link, and a worker parks every console when its link goes.
// ponytail: a worker that relinks mid-reset is not seen; the runbook scales them to 0 first.
func workersIdle(ctx context.Context, addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("reset-world: PPPP_ADDR %q: %w", addr, err)
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+net.JoinHostPort(host, port)+"/metrics", nil)
	resp, err := http.DefaultClient.Do(req)
	if errors.Is(err, syscall.ECONNREFUSED) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reset-world: cannot tell if workers are linked: %w", err)
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		if v, ok := strings.CutPrefix(sc.Text(), "pppp_workers "); ok {
			n, err := strconv.ParseFloat(v, 64)
			if err != nil || n > 0 {
				return fmt.Errorf("reset-world: %s worker(s) linked to the brain: scale the workers to 0 (and stop a local brain) first", v)
			}
			return nil
		}
	}
	return fmt.Errorf("reset-world: the brain's /metrics has no pppp_workers (HTTP %d)", resp.StatusCode)
}

// resetWorld empties the game's tables, files and Redis keys, and says what went.
func resetWorld(ctx context.Context, db *pgxpool.Pool, rdb *redis.Client, dataDir string, out io.Writer) error {
	// Postgres: one TRUNCATE, no CASCADE, so a kept table that points at a wiped one fails it whole.
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT table_name FROM information_schema.tables
			WHERE table_schema = current_schema() AND table_type = 'BASE TABLE' AND NOT (table_name = ANY($1))
			ORDER BY table_name`, keepTables)
		if err != nil {
			return err
		}
		tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil || len(tables) == 0 {
			return err
		}
		for _, t := range tables {
			var n int64
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+pgx.Identifier{t}.Sanitize()).Scan(&n); err != nil {
				return err
			}
			fmt.Fprintf(out, "table %s: %d rows\n", t, n)
		}
		quoted := make([]string, len(tables))
		for i, t := range tables {
			quoted[i] = pgx.Identifier{t}.Sanitize()
		}
		if _, err := tx.Exec(ctx, "TRUNCATE "+strings.Join(quoted, ", ")+" RESTART IDENTITY"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE pibs SET defected_at = NULL, toured_at = NULL"); err != nil { // switched sides: a past run's, gone with it; the hosts welcome everyone again
			return err
		}
		// The kept tables events feed (ev:player's, ev:admin's) start their history again: their genesis
		// is what stays (the streams go with the other keys below).
		for _, t := range []string{"pibs", "access_requests", "vet_collections", "vet_mons", "vet_v1_players"} {
			g := pgx.Identifier{"genesis_" + t}.Sanitize()
			if _, err := tx.Exec(ctx, "DROP TABLE IF EXISTS "+g+"; CREATE TABLE "+g+" AS TABLE "+pgx.Identifier{t}.Sanitize()); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("reset-world: postgres: %w", err)
	}
	fmt.Fprintf(out, "kept tables: %s\n", strings.Join(keepTables, ", "))

	for _, d := range wipeDirs {
		dir := filepath.Join(dataDir, d)
		files := 0
		_ = filepath.WalkDir(dir, func(_ string, e fs.DirEntry, err error) error {
			if err == nil && !e.IsDir() {
				files++
			}
			return nil
		})
		entries, err := os.ReadDir(dir)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("reset-world: %w", err)
		}
		for _, e := range entries { // the folder stays: a running brain writes replays into it
			if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
				return fmt.Errorf("reset-world: %w", err)
			}
		}
		fmt.Fprintf(out, "files %s: %d\n", dir, files)
	}

	gone := 0
	iter := rdb.Scan(ctx, 0, "*", 500).Iterator()
	for iter.Next(ctx) {
		k := iter.Val()
		if slices.ContainsFunc(keepKeys, func(p string) bool { return strings.HasPrefix(k, p) }) {
			continue
		}
		if err := rdb.Del(ctx, k).Err(); err != nil {
			return fmt.Errorf("reset-world: redis: %w", err)
		}
		gone++
	}
	if err := iter.Err(); err != nil {
		return fmt.Errorf("reset-world: redis: %w", err)
	}
	fmt.Fprintf(out, "redis: %d keys (sessions kept)\n", gone)
	// The new history's first event: who sees ev:admin sees where the world began again.
	if _, err := events.Append(ctx, rdb, evAdmin, events.Event{At: time.Now(), Kind: "world_reset"}); err != nil {
		return fmt.Errorf("reset-world: %w", err)
	}
	return nil
}
