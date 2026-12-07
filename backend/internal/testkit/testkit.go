// Package testkit gives tests real dependencies: Postgres and Redis in containers (Docker needed),
// one container per test binary, a fresh database and a flushed Redis per test.
package testkit

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/postgres"
	"github.com/tomassirio/PPPPv3/backend/migrations"
)

const template = "template_pppp3"

var (
	pgOnce sync.Once
	pgURL  string // the template database; other databases are this URL with another name
	pgErr  error
	dbN    atomic.Int64

	redisOnce sync.Once
	redisURL  string
	redisErr  error
	redisN    atomic.Int64
)

// Postgres returns a pool on a new database that already has every migration.
func Postgres(t testing.TB) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	pgOnce.Do(func() { pgURL, pgErr = startPostgres(ctx) })
	if pgErr != nil {
		t.Fatalf("postgres container: %v", pgErr)
	}
	admin, err := postgres.Open(ctx, withDB(pgURL, "postgres"))
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	name := fmt.Sprintf("t%d", dbN.Add(1))
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name+" TEMPLATE "+template); err != nil {
		t.Fatal(err)
	}
	db, err := postgres.Open(ctx, withDB(pgURL, name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
}

// startPostgres runs the container and migrates the template every test database is cloned from.
func startPostgres(ctx context.Context) (string, error) {
	c, err := tcpostgres.Run(ctx, "postgres:17-alpine", tcpostgres.WithDatabase(template),
		tcpostgres.WithUsername("pppp3"), tcpostgres.WithPassword("pppp3"), tcpostgres.BasicWaitStrategies())
	if err != nil {
		return "", err
	}
	url, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return "", err
	}
	db, err := postgres.Open(ctx, url)
	if err != nil {
		return "", err
	}
	defer db.Close() // a template must have no connections when it is cloned
	return url, postgres.Migrate(ctx, db, migrations.FS)
}

// Redis returns a client on its own logical database (0-15), flushed first.
func Redis(t testing.TB) *redis.Client {
	t.Helper()
	ctx := context.Background()
	redisOnce.Do(func() {
		c, err := tcredis.Run(ctx, "redis:7-alpine")
		if err != nil {
			redisErr = err
			return
		}
		redisURL, redisErr = c.ConnectionString(ctx)
	})
	if redisErr != nil {
		t.Fatalf("redis container: %v", redisErr)
	}
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		t.Fatal(err)
	}
	opt.DB = int(redisN.Add(1) % 16)
	rdb := redis.NewClient(opt)
	if err := rdb.FlushDB(ctx).Err(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rdb.Close() })
	return rdb
}

// withDB swaps the database name (the path's last segment) in a postgres:// URL.
func withDB(url, name string) string {
	q := ""
	if i := strings.IndexByte(url, '?'); i >= 0 {
		url, q = url[:i], url[i:]
	}
	return url[:strings.LastIndexByte(url, '/')+1] + name + q
}
