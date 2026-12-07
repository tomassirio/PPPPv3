package postgres_test

import (
	"context"
	"io/fs"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/postgres"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
	"github.com/tomassirio/PPPPv3/backend/migrations"
)

func TestMigrateIsIdempotent(t *testing.T) {
	db := testkit.Postgres(t) // already migrated once
	ctx := context.Background()
	if err := postgres.Migrate(ctx, db, migrations.FS); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	var n int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM schema_migrations").Scan(&n); err != nil {
		t.Fatal(err)
	}
	files, _ := fs.Glob(migrations.FS, "*.sql")
	if n != len(files) {
		t.Fatalf("schema_migrations rows = %d, want %d", n, len(files))
	}
	if _, err := db.Exec(ctx, "INSERT INTO pibs (email, name) VALUES ('Upper@x.io', 'x')"); err == nil {
		t.Fatal("upper-case email accepted")
	}
}
