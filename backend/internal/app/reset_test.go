package app

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestResetWorldRefuses(t *testing.T) {
	ctx := context.Background()
	bad := config.Config{DatabaseURL: "postgres://nobody@127.0.0.1:1/none", RedisAddr: "127.0.0.1:1"} // never reached
	for _, c := range []struct {
		name string
		cfg  config.Config
		args []string
		want string
	}{
		{"no --yes", withGate(bad, true, time.Time{}), nil, "--yes"},
		{"gate off", withGate(bad, false, time.Time{}), []string{"--yes"}, "gate"},
		{"launched", withGate(bad, true, time.Now().Add(-time.Minute)), []string{"--yes"}, "gate"},
	} {
		if err := ResetWorld(ctx, c.cfg, c.args, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error about %q", c.name, err, c.want)
		}
	}
}

// A brain with a worker linked (its /metrics) or one that cannot tell: refused before anything goes.
func TestResetWorldRefusesLiveWorkers(t *testing.T) {
	ctx := context.Background()
	for body, want := range map[string]string{"pppp_workers 1\n": "worker", "": "pppp_workers"} {
		brain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("pppp_viewers 0\n" + body)) }))
		cfg := withGate(config.Config{Addr: strings.TrimPrefix(brain.URL, "http://")}, true, time.Time{})
		if err := ResetWorld(ctx, cfg, []string{"--yes"}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("metrics %q: %v, want an error about %q", body, err, want)
		}
		brain.Close()
	}
	idle := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("pppp_workers 0\n")) }))
	defer idle.Close()
	if err := workersIdle(ctx, strings.TrimPrefix(idle.URL, "http://")); err != nil {
		t.Errorf("idle brain: %v", err)
	}
	down := httptest.NewServer(http.NotFoundHandler())
	addr := strings.TrimPrefix(down.URL, "http://")
	down.Close() // no brain: no link, so every console is parked
	if err := workersIdle(ctx, addr); err != nil {
		t.Errorf("no brain: %v", err)
	}
}

func withGate(c config.Config, on bool, at time.Time) config.Config {
	c.ComingSoon, c.LaunchAt = on, at
	return c
}

// The reset empties every table but the keep list (identities restart), the game's files and the
// game's Redis keys, runs included (everyone picks a side again; no Defector left); Pibs, access
// requests, cartridges, ROMs and sessions stay.
func TestResetWorld(t *testing.T) {
	ctx := context.Background()
	db, rdb, dir := testkit.Postgres(t), testkit.Redis(t), t.TempDir()
	exec := func(q string) {
		t.Helper()
		if _, err := db.Exec(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	exec(`INSERT INTO pibs (email, name, role, v2_trainer_score, defected_at, toured_at) VALUES ('a@x.io', 'Ana', 'admin', 700, now(), now()), ('b@x.io', 'Bo', 'pib', NULL, NULL, NULL)`)
	exec(`INSERT INTO access_requests (email, name) VALUES ('c@x.io', 'Cy')`)
	exec(`INSERT INTO cartridges (game, revision, sha1) VALUES ('emerald', '1.0', 'abc')`)
	exec(`INSERT INTO runs (pib_id, cartridge_id, side, game) SELECT id, 1, 'magma', 'emerald' FROM pibs`)
	exec(`INSERT INTO progress (run_id, trainer, badges, dex_seen, dex_owned, map_group, map_num, play_seconds, party)
		SELECT id, 'ANA', 3, 10, 5, 0, 9, 3600, '[]' FROM runs`)
	exec(`INSERT INTO game_events (run_id, kind, payload) SELECT id, 'badge', '{}' FROM runs`)
	exec(`INSERT INTO ticks (at) VALUES ('2026-12-01')`)
	exec(`INSERT INTO zone_days (zone, tick, magma, aqua, holder) VALUES ('route101', '2026-12-01', 5, 1, 'magma')`)
	exec(`INSERT INTO seasons (n, cycle, pos, first_tick, last_tick, magma_share, aqua_share) VALUES (1, 1, 1, '2026-11-24', '2026-12-01', 0.5, 0.2)`)
	exec(`INSERT INTO turf_points (pib_id, run_id, side, zone, source, base, multiplier, points) SELECT pib_id, id, side, 'route101', 'walk', 1, 1, 1 FROM runs`)
	exec(`INSERT INTO messages (pib_id, ch, text) SELECT id, 'all', 'hi' FROM pibs`)
	exec(`INSERT INTO alerts (pib, kind, text, at) SELECT id, 'flip', 'lost', now() FROM pibs`)
	exec(`INSERT INTO gifts (pib_id, tick, item, qty) SELECT id, now(), 1, 1 FROM pibs`)

	write := func(rel string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(rel), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"roms/abc.gba", "saves/1/1.sav", "states/1/1/100.state", "archive/saves/1/0.sav", "replays/s1.gif"} {
		write(f)
	}
	for k, v := range map[string]string{"sess:tok": "1", "pibsess:1": "tok", "stain:s1": "{}", "stains:pib:1": "s1", "chat:every:1": "1"} {
		if err := rdb.Set(ctx, k, v, 0).Err(); err != nil {
			t.Fatal(err)
		}
	}

	var out bytes.Buffer
	if err := resetWorld(ctx, db, rdb, dir, &out); err != nil {
		t.Fatal(err)
	}
	t.Log(out.String())

	count := func(table string) (n int) {
		t.Helper()
		if err := db.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for table, want := range map[string]int{"pibs": 2, "access_requests": 1, "cartridges": 1, "runs": 0,
		"progress": 0, "game_events": 0, "ticks": 0, "zone_days": 0, "seasons": 0, "turf_points": 0, "messages": 0, "alerts": 0, "gifts": 0} {
		if got := count(table); got != want {
			t.Errorf("%s: %d rows, want %d", table, got, want)
		}
	}
	if n := count("schema_migrations"); n == 0 {
		t.Error("schema_migrations emptied")
	}
	var score int
	var role, handle string
	var defected, toured *time.Time
	if err := db.QueryRow(ctx, `SELECT v2_trainer_score, role, handle, defected_at, toured_at FROM pibs WHERE email = 'a@x.io'`).Scan(&score, &role, &handle, &defected, &toured); err != nil ||
		score != 700 || role != "admin" || handle != "Ana" || defected != nil || toured != nil {
		t.Errorf("kept pib: %d %s %s %v %v %v", score, role, handle, defected, toured, err)
	}
	var id int64
	if err := db.QueryRow(ctx, `INSERT INTO alerts (pib, kind, text, at) VALUES (1, 'flip', 'x', now()) RETURNING id`).Scan(&id); err != nil || id != 1 {
		t.Errorf("alerts identity not restarted: %d %v", id, err)
	}

	for f, want := range map[string]bool{"roms/abc.gba": true, "saves/1/1.sav": false, "states/1/1/100.state": false,
		"archive/saves/1/0.sav": false, "replays/s1.gif": false, "replays": true} {
		if _, err := os.Stat(filepath.Join(dir, f)); (err == nil) != want {
			t.Errorf("%s exists %v, want %v", f, err == nil, want)
		}
	}
	keys, _ := rdb.Keys(ctx, "*").Result()
	slices.Sort(keys)
	if strings.Join(keys, ",") != "ev:admin,pibsess:1,sess:tok" { // ev:admin: the world_reset that starts the new history
		t.Errorf("redis keys left: %v", keys)
	}
	for _, s := range []string{"progress", "saves", "redis"} {
		if !strings.Contains(out.String(), s) {
			t.Errorf("report lacks %q:\n%s", s, out.String())
		}
	}
}
