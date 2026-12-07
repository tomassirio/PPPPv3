# Foundation F1: Accounts — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A Pib can sign in with Google (or a dev login locally), strangers leave an access request,
admins approve or deny it, and every page knows who is signed in.

**Architecture:** Postgres gets its first tables through a tiny embedded migration runner. Module
`pibs` owns Pibs and access requests; module `auth` owns Google OIDC, Redis sessions and the
middleware that puts the current Pib in the request context. `app` mounts both. Cross-site
protection is the stdlib `http.CrossOriginProtection` around the whole mux.

**Tech Stack:** Go 1.26, pgx v5, go-redis v9, coreos/go-oidc v3, x/oauth2, testcontainers-go;
SvelteKit 3.

Spec: `docs/superpowers/specs/2026-12-07-foundation-design.md`. Module rules: `docs/architecture.md`.

## Foundation milestones

| # | Milestone | Plan |
| --- | --- | --- |
| F1 | Accounts | this file |
| F2 | Cartridges and runs (ROM upload, revisions, patches, side + game pick) | written when F1 merges |
| F3 | Consoles (mGBA process, worker, fleet, streams, play screen) | after F2 |
| F4 | Gen 3 reader, events, progress | after F3 |
| F5 | Lifecycle, crash restart, metrics, dashboard, capacity check | after F4 |

## Global Constraints

- Go module `github.com/tomassirio/PPPPv3/backend`; Go 1.26; `gofmt` clean; `go vet` clean.
- Module imports follow `docs/architecture.md`; `internal/arch_test.go` must pass.
- Emails are stored lower-cased; the DB enforces it with `CHECK (email = lower(email))`.
- Session cookie `pppp_session`: HttpOnly, SameSite=Lax, Secure when `PPPP_PUBLIC_URL` is https, 30 days.
- Redis keys carry a TTL: `sess:<token>` → Pib id, `pibsess:<pib id>` → set of tokens.
- Dev login exists only when `PPPP_DEV_LOGIN=true`.
- Errors in public JSON never carry internal detail (hosts, SQL); detail goes to the log.
- Deviation from spec, on purpose: no `golang-migrate` and no `sqlc`. A 40-line runner and hand
  SQL with pgx are enough; add either when the hand path hurts.

## File map

```
backend/migrations/migrations.go          embed of *.sql
backend/migrations/0001_pibs.sql          pibs, access_requests
backend/internal/platform/postgres/postgres.go       Open, Migrate
backend/internal/platform/postgres/postgres_test.go
backend/internal/platform/web/web.go      JSON, Error, Decode
backend/internal/platform/config/config.go   (+ public URL, Google, admins, dev login)
backend/internal/testkit/testkit.go       Postgres(t), Redis(t) with testcontainers
backend/internal/pibs/pibs.go             Pib, Service
backend/internal/pibs/pibs_test.go
backend/internal/pibs/http.go             admin access-request routes
backend/internal/pibs/http_test.go
backend/internal/auth/sessions.go         Redis sessions
backend/internal/auth/sessions_test.go
backend/internal/auth/auth.go             Auth, middleware, current Pib
backend/internal/auth/google.go           OIDC provider
backend/internal/auth/http.go             login, callback, dev login, logout, me
backend/internal/auth/http_test.go
backend/internal/app/brain.go             wiring
chart/templates/brain.yaml, chart/values.yaml, chart/values-local.yaml, .github/workflows/ci.yml
frontend/src/lib/api.ts
frontend/src/routes/+page.svelte, pending/+page.svelte, admin/+page.svelte
```

---

### Task 1: Migrations and the Postgres platform

**Files:**
- Create: `backend/migrations/migrations.go`, `backend/migrations/0001_pibs.sql`
- Create: `backend/internal/platform/postgres/postgres.go`, `postgres_test.go`
- Create: `backend/internal/testkit/testkit.go`

**Interfaces:**
- Produces: `postgres.Open(ctx, url string) (*pgxpool.Pool, error)`,
  `postgres.Migrate(ctx, db *pgxpool.Pool, files fs.FS) error`, `migrations.FS embed.FS`,
  `testkit.Postgres(t testing.TB) *pgxpool.Pool` (fresh migrated database per test),
  `testkit.Redis(t testing.TB) *redis.Client` (flushed per test).

- [ ] **Step 1: Write the migration and its embed**

`backend/migrations/migrations.go`:
```go
// Package migrations holds the SQL migrations, applied in file-name order by postgres.Migrate.
// Name: NNNN_<module>_<what>.sql. Never edit one that has shipped; add the next.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
```

`backend/migrations/0001_pibs.sql`:
```sql
CREATE TABLE pibs (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email        text NOT NULL UNIQUE CHECK (email = lower(email)),
    name         text NOT NULL,
    role         text NOT NULL DEFAULT 'pib' CHECK (role IN ('pib', 'admin')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz
);

CREATE TABLE access_requests (
    email      text PRIMARY KEY CHECK (email = lower(email)),
    name       text NOT NULL,
    status     text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'denied')),
    created_at timestamptz NOT NULL DEFAULT now()
);
```

- [ ] **Step 2: Write testkit**

`backend/internal/testkit/testkit.go` starts one Postgres and one Redis container per test binary,
migrates a template database once, and hands each test its own database cloned from it.

```go
// Package testkit gives tests real dependencies: Postgres and Redis in containers (Docker needed),
// one container per test binary, a fresh database and a flushed Redis per test.
package testkit

import (
	"context"
	"fmt"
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

var (
	pgOnce  sync.Once
	pgAdmin string // URL of the container's admin database
	pgErr   error
	dbN     atomic.Int64

	redisOnce sync.Once
	redisURL  string
	redisErr  error
	redisN    atomic.Int64
)

// Postgres returns a pool on a new database that already has every migration.
func Postgres(t testing.TB) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	pgOnce.Do(func() {
		c, err := tcpostgres.Run(ctx, "postgres:17-alpine",
			tcpostgres.WithDatabase("template_pppp3"), tcpostgres.WithUsername("pppp3"),
			tcpostgres.WithPassword("pppp3"), tcpostgres.BasicWaitStrategies())
		if err != nil {
			pgErr = err
			return
		}
		url, err := c.ConnectionString(ctx, "sslmode=disable")
		if err != nil {
			pgErr = err
			return
		}
		db, err := postgres.Open(ctx, url)
		if err != nil {
			pgErr = err
			return
		}
		pgErr = postgres.Migrate(ctx, db, migrations.FS)
		db.Close()
		pgAdmin, _ = c.ConnectionString(ctx, "sslmode=disable")
	})
	if pgErr != nil {
		t.Fatalf("postgres container: %v", pgErr)
	}
	admin, err := postgres.Open(ctx, replaceDB(pgAdmin, "postgres"))
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	name := fmt.Sprintf("t%d", dbN.Add(1))
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name+" TEMPLATE template_pppp3"); err != nil {
		t.Fatal(err)
	}
	db, err := postgres.Open(ctx, replaceDB(pgAdmin, name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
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

// replaceDB swaps the database name in a postgres:// URL (the path's last segment).
func replaceDB(url, name string) string {
	q := ""
	if i := indexByte(url, '?'); i >= 0 {
		url, q = url[:i], url[i:]
	}
	return url[:lastIndexByte(url, '/')+1] + name + q
}
```
(`indexByte`/`lastIndexByte` are `strings.IndexByte`/`strings.LastIndexByte`; import `strings`.)

- [ ] **Step 3: Write the failing test**

`backend/internal/platform/postgres/postgres_test.go`:
```go
package postgres_test

import (
	"context"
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
	if n != 1 {
		t.Fatalf("schema_migrations rows = %d, want 1", n)
	}
	if _, err := db.Exec(ctx, "INSERT INTO pibs (email, name) VALUES ('Upper@x.io', 'x')"); err == nil {
		t.Fatal("upper-case email accepted")
	}
}
```

- [ ] **Step 4: Run it to make sure it fails**

Run: `cd backend && go test ./internal/platform/postgres/`
Expected: FAIL (build error: `postgres.Open` undefined).

- [ ] **Step 5: Implement**

`backend/internal/platform/postgres/postgres.go`:
```go
// Package postgres opens the pool and applies migrations.
package postgres

import (
	"context"
	"fmt"
	"io/fs"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Open connects and pings, so a bad URL fails at start, not at the first query.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// lockID keeps two brains from migrating at once.
const lockID = 3_2026_12_07

// Migrate applies, in name order, every *.sql in files not yet in schema_migrations, each in its
// own transaction.
func Migrate(ctx context.Context, db *pgxpool.Pool, files fs.FS) error {
	conn, err := db.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", lockID); err != nil {
		return err
	}
	defer conn.Exec(context.Background(), "SELECT pg_advisory_unlock($1)", lockID) //nolint:errcheck
	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)
	for _, name := range names {
		var done bool
		if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)", name).Scan(&done); err != nil {
			return err
		}
		if done {
			continue
		}
		sql, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		if err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", name)
			return err
		}); err != nil {
			return fmt.Errorf("migration %s: %w", name, err)
		}
	}
	return nil
}
```

- [ ] **Step 6: Run it to make sure it passes**

Run: `cd backend && go mod tidy && go test ./internal/platform/postgres/ ./internal/`
Expected: PASS (both). The arch test must allow `testkit` (it is not under `platform/`).

- [ ] **Step 7: Commit**

```bash
git add backend && git commit -m "feat: migration runner, first tables, testkit containers"
```

---

### Task 2: Module `pibs`

**Files:**
- Create: `backend/internal/pibs/pibs.go`, `pibs_test.go`

**Interfaces:**
- Consumes: `testkit.Postgres`.
- Produces:
  ```go
  type Role string // RolePib = "pib", RoleAdmin = "admin"
  type Pib struct { ID int64; Email, Name string; Role Role }
  type AccessRequest struct { Email, Name, Status string; CreatedAt time.Time }
  var ErrNotFound error
  func New(db *pgxpool.Pool) *Service
  func (*Service) ByID(ctx, id int64) (Pib, error)
  func (*Service) ByEmail(ctx, email string) (Pib, error)
  func (*Service) Ensure(ctx, email, name string) (Pib, error)    // create if missing (dev login)
  func (*Service) SeedAdmins(ctx, emails []string) error
  func (*Service) RequestAccess(ctx, email, name string) error
  func (*Service) PendingRequests(ctx) ([]AccessRequest, error)
  func (*Service) Approve(ctx, email string) (Pib, error)
  func (*Service) Deny(ctx, email string) error
  func (*Service) Seen(ctx, id int64) error
  ```
  Every email argument is lower-cased and trimmed inside the service.

- [ ] **Step 1: Write the failing tests**

`backend/internal/pibs/pibs_test.go`:
```go
package pibs_test

import (
	"context"
	"errors"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestSeedAdminsUpgradesAndCreates(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	if _, err := s.Ensure(ctx, "a@x.io", "A"); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedAdmins(ctx, []string{" A@X.io ", "b@x.io", ""}); err != nil {
		t.Fatal(err)
	}
	for _, e := range []string{"a@x.io", "b@x.io"} {
		p, err := s.ByEmail(ctx, e)
		if err != nil || p.Role != pibs.RoleAdmin {
			t.Fatalf("%s: %+v %v", e, p, err)
		}
	}
	if b, _ := s.ByEmail(ctx, "b@x.io"); b.Name != "b" {
		t.Fatalf("seeded name = %q, want the email's local part", b.Name)
	}
}

func TestAccessRequestApproveAndDeny(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	if _, err := s.ByEmail(ctx, "new@x.io"); !errors.Is(err, pibs.ErrNotFound) {
		t.Fatalf("unknown email: %v", err)
	}
	for _, e := range []string{"New@x.io", "new@x.io", "no@x.io"} { // a repeat is not an error
		if err := s.RequestAccess(ctx, e, "N"); err != nil {
			t.Fatal(err)
		}
	}
	reqs, err := s.PendingRequests(ctx)
	if err != nil || len(reqs) != 2 {
		t.Fatalf("pending = %+v %v", reqs, err)
	}
	p, err := s.Approve(ctx, "new@x.io")
	if err != nil || p.Email != "new@x.io" || p.Role != pibs.RolePib {
		t.Fatalf("approve: %+v %v", p, err)
	}
	if err := s.Deny(ctx, "no@x.io"); err != nil {
		t.Fatal(err)
	}
	if err := s.RequestAccess(ctx, "no@x.io", "N"); err != nil { // denied stays denied, silently
		t.Fatal(err)
	}
	if reqs, _ := s.PendingRequests(ctx); len(reqs) != 0 {
		t.Fatalf("still pending: %+v", reqs)
	}
	if _, err := s.Approve(ctx, "ghost@x.io"); !errors.Is(err, pibs.ErrNotFound) {
		t.Fatalf("approve unknown: %v", err)
	}
}
```

- [ ] **Step 2: Run them to make sure they fail**

Run: `cd backend && go test ./internal/pibs/`
Expected: FAIL (package does not exist).

- [ ] **Step 3: Implement**

`backend/internal/pibs/pibs.go`:
```go
// Package pibs owns the Pibs (players) and the access requests of people not yet let in.
package pibs

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Role string

const (
	RolePib   Role = "pib"
	RoleAdmin Role = "admin"
)

type Pib struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  Role   `json:"role"`
}

type AccessRequest struct {
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

var ErrNotFound = errors.New("pib not found")

type Service struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Service { return &Service{db: db} }

func norm(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

const cols = "id, email, name, role"

func scan(row pgx.Row) (Pib, error) {
	var p Pib
	err := row.Scan(&p.ID, &p.Email, &p.Name, &p.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

func (s *Service) ByID(ctx context.Context, id int64) (Pib, error) {
	return scan(s.db.QueryRow(ctx, "SELECT "+cols+" FROM pibs WHERE id = $1", id))
}

func (s *Service) ByEmail(ctx context.Context, email string) (Pib, error) {
	return scan(s.db.QueryRow(ctx, "SELECT "+cols+" FROM pibs WHERE email = $1", norm(email)))
}

// Ensure returns the Pib with this email, creating it if missing. Only the dev login uses it.
func (s *Service) Ensure(ctx context.Context, email, name string) (Pib, error) {
	return scan(s.db.QueryRow(ctx, `INSERT INTO pibs (email, name) VALUES ($1, $2)
		ON CONFLICT (email) DO UPDATE SET email = EXCLUDED.email RETURNING `+cols, norm(email), name))
}

// SeedAdmins makes each email an admin, creating the Pib (named after the email's local part) if needed.
func (s *Service) SeedAdmins(ctx context.Context, emails []string) error {
	for _, e := range emails {
		if e = norm(e); e == "" {
			continue
		}
		name, _, _ := strings.Cut(e, "@")
		if _, err := s.db.Exec(ctx, `INSERT INTO pibs (email, name, role) VALUES ($1, $2, 'admin')
			ON CONFLICT (email) DO UPDATE SET role = 'admin'`, e, name); err != nil {
			return err
		}
	}
	return nil
}

// RequestAccess records a request; asking again changes nothing (a denied one stays denied).
func (s *Service) RequestAccess(ctx context.Context, email, name string) error {
	_, err := s.db.Exec(ctx, `INSERT INTO access_requests (email, name) VALUES ($1, $2)
		ON CONFLICT (email) DO NOTHING`, norm(email), name)
	return err
}

func (s *Service) PendingRequests(ctx context.Context) ([]AccessRequest, error) {
	rows, err := s.db.Query(ctx, `SELECT email, name, status, created_at FROM access_requests
		WHERE status = 'pending' ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AccessRequest])
}

// Approve lets the requester in: the request is marked approved and the Pib created, together.
func (s *Service) Approve(ctx context.Context, email string) (Pib, error) {
	var p Pib
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var name string
		err := tx.QueryRow(ctx, `UPDATE access_requests SET status = 'approved' WHERE email = $1
			RETURNING name`, norm(email)).Scan(&name)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		p, err = scan(tx.QueryRow(ctx, `INSERT INTO pibs (email, name) VALUES ($1, $2)
			ON CONFLICT (email) DO UPDATE SET email = EXCLUDED.email RETURNING `+cols, norm(email), name))
		return err
	})
	return p, err
}

func (s *Service) Deny(ctx context.Context, email string) error {
	tag, err := s.db.Exec(ctx, "UPDATE access_requests SET status = 'denied' WHERE email = $1", norm(email))
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Service) Seen(ctx context.Context, id int64) error {
	_, err := s.db.Exec(ctx, "UPDATE pibs SET last_seen_at = now() WHERE id = $1", id)
	return err
}
```

- [ ] **Step 4: Run them to make sure they pass**

Run: `cd backend && go test ./internal/pibs/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend && git commit -m "feat(pibs): pibs, admin seeding, access requests"
```

---

### Task 3: Sessions and the current Pib

**Files:**
- Create: `backend/internal/auth/sessions.go`, `sessions_test.go`, `backend/internal/auth/auth.go`
- Create: `backend/internal/platform/web/web.go`

**Interfaces:**
- Consumes: `pibs.Service`, `testkit.Redis`.
- Produces:
  ```go
  // web
  func JSON(w http.ResponseWriter, code int, v any)
  func Error(w http.ResponseWriter, code int, msg string)       // {"error": msg}
  func Decode(r *http.Request, v any) error                     // 64 KB cap, unknown fields refused
  // auth
  func NewSessions(rdb *redis.Client, ttl time.Duration) *Sessions
  func (*Sessions) Create(ctx, pibID int64) (string, error)
  func (*Sessions) Lookup(ctx, token string) (int64, error)  // ErrNoSession; slides the TTL
  func (*Sessions) Delete(ctx, token string) error
  func (*Sessions) RevokeAll(ctx, pibID int64) error
  type Auth struct{ ... }
  func New(s *Sessions, p *pibs.Service, secure bool) *Auth
  func (*Auth) Middleware(next http.Handler) http.Handler  // loads the Pib if the cookie is valid
  func (*Auth) Required(next http.Handler) http.Handler    // 401 without a Pib
  func (*Auth) Admin(next http.Handler) http.Handler       // 403 unless admin
  func Current(ctx context.Context) (pibs.Pib, bool)
  func (*Auth) SignIn(w http.ResponseWriter, r *http.Request, pibID int64) error  // sets the cookie
  ```

- [ ] **Step 1: Write the failing test**

`backend/internal/auth/sessions_test.go`:
```go
package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/auth"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestSessions(t *testing.T) {
	ctx := context.Background()
	s := auth.NewSessions(testkit.Redis(t), time.Hour)
	a, _ := s.Create(ctx, 7)
	b, _ := s.Create(ctx, 7)
	if id, err := s.Lookup(ctx, a); err != nil || id != 7 {
		t.Fatalf("lookup = %d %v", id, err)
	}
	if _, err := s.Lookup(ctx, "nope"); !errors.Is(err, auth.ErrNoSession) {
		t.Fatalf("unknown token: %v", err)
	}
	if err := s.Delete(ctx, a); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Lookup(ctx, a); !errors.Is(err, auth.ErrNoSession) {
		t.Fatal("deleted session still valid")
	}
	if err := s.RevokeAll(ctx, 7); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Lookup(ctx, b); !errors.Is(err, auth.ErrNoSession) {
		t.Fatal("revoked session still valid")
	}
}
```

- [ ] **Step 2: Run it to make sure it fails**

Run: `cd backend && go test ./internal/auth/`
Expected: FAIL (package does not exist).

- [ ] **Step 3: Implement**

`backend/internal/platform/web/web.go`:
```go
// Package web holds the few HTTP helpers every module uses.
package web

import (
	"encoding/json"
	"net/http"
)

func JSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func Error(w http.ResponseWriter, code int, msg string) {
	JSON(w, code, map[string]string{"error": msg})
}

// Decode reads a JSON body of at most 64 KB, refusing unknown fields.
func Decode(r *http.Request, v any) error {
	d := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 64<<10))
	d.DisallowUnknownFields()
	return d.Decode(v)
}
```

`backend/internal/auth/sessions.go`:
```go
package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrNoSession = errors.New("no session")

// Sessions live in Redis: sess:<token> holds the Pib id; pibsess:<id> lists a Pib's tokens so they
// can all be revoked. Losing Redis signs everyone out, nothing worse.
type Sessions struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewSessions(rdb *redis.Client, ttl time.Duration) *Sessions { return &Sessions{rdb, ttl} }

func (s *Sessions) Create(ctx context.Context, pibID int64) (string, error) {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // never fails (crypto/rand docs)
	token := base64.RawURLEncoding.EncodeToString(b)
	set := "pibsess:" + strconv.FormatInt(pibID, 10)
	_, err := s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.Set(ctx, "sess:"+token, pibID, s.ttl)
		p.SAdd(ctx, set, token)
		p.Expire(ctx, set, s.ttl)
		return nil
	})
	return token, err
}

// Lookup returns the session's Pib and slides its expiry.
func (s *Sessions) Lookup(ctx context.Context, token string) (int64, error) {
	id, err := s.rdb.GetEx(ctx, "sess:"+token, s.ttl).Int64()
	if errors.Is(err, redis.Nil) {
		return 0, ErrNoSession
	}
	return id, err
}

func (s *Sessions) Delete(ctx context.Context, token string) error {
	return s.rdb.Del(ctx, "sess:"+token).Err()
}

func (s *Sessions) RevokeAll(ctx context.Context, pibID int64) error {
	set := "pibsess:" + strconv.FormatInt(pibID, 10)
	tokens, err := s.rdb.SMembers(ctx, set).Result()
	if err != nil {
		return err
	}
	keys := []string{set}
	for _, t := range tokens {
		keys = append(keys, "sess:"+t)
	}
	return s.rdb.Del(ctx, keys...).Err()
}
```

`backend/internal/auth/auth.go`:
```go
// Package auth signs Pibs in (Google, or the dev login), keeps their sessions and tells every
// handler who is asking.
package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

const cookieName = "pppp_session"

type Auth struct {
	sessions *Sessions
	pibs     *pibs.Service
	secure   bool // Secure cookies: the public URL is https
}

func New(s *Sessions, p *pibs.Service, secure bool) *Auth { return &Auth{s, p, secure} }

type ctxKey struct{}

// Current is the signed-in Pib of this request, if any.
func Current(ctx context.Context) (pibs.Pib, bool) {
	p, ok := ctx.Value(ctxKey{}).(pibs.Pib)
	return p, ok
}

// Middleware puts the cookie's Pib in the context; a missing or stale cookie just means nobody.
func (a *Auth) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		id, err := a.sessions.Lookup(r.Context(), c.Value)
		if err != nil {
			if !errors.Is(err, ErrNoSession) {
				slog.Warn("session lookup", "err", err)
			}
			next.ServeHTTP(w, r)
			return
		}
		p, err := a.pibs.ByID(r.Context(), id)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, p)))
	})
}

func (a *Auth) Required(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := Current(r.Context()); !ok {
			web.Error(w, http.StatusUnauthorized, "sign in first")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *Auth) Admin(next http.Handler) http.Handler {
	return a.Required(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p, _ := Current(r.Context()); p.Role != pibs.RoleAdmin {
			web.Error(w, http.StatusForbidden, "admins only")
			return
		}
		next.ServeHTTP(w, r)
	}))
}

// SignIn starts a session for the Pib and sets its cookie.
func (a *Auth) SignIn(w http.ResponseWriter, r *http.Request, pibID int64) error {
	token, err := a.sessions.Create(r.Context(), pibID)
	if err != nil {
		return err
	}
	_ = a.pibs.Seen(r.Context(), pibID)
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", HttpOnly: true, Secure: a.secure,
		SameSite: http.SameSiteLaxMode, MaxAge: int(a.sessions.ttl.Seconds()),
	})
	return nil
}
```

- [ ] **Step 4: Run it to make sure it passes**

Run: `cd backend && go test ./internal/auth/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend && git commit -m "feat(auth): Redis sessions and current-Pib middleware"
```

---

### Task 4: Sign-in routes (Google, dev login, logout, me)

**Files:**
- Create: `backend/internal/auth/google.go`, `backend/internal/auth/http.go`, `http_test.go`

**Interfaces:**
- Consumes: Task 3.
- Produces:
  ```go
  type Google struct{ ... }
  func NewGoogle(ctx context.Context, clientID, secret, redirectURL string) (*Google, error)
  type Routes struct { Auth *Auth; Pibs *pibs.Service; Google *Google /* nil = off */; DevLogin bool }
  func (rt Routes) Register(mux *http.ServeMux)
  ```
  Routes: `GET /api/v1/auth/google`, `GET /api/v1/auth/google/callback`, `GET /api/v1/auth/dev?email=`,
  `POST /api/v1/auth/logout`, `GET /api/v1/me` (401 when signed out). Sign-in redirects to `/`; an
  email with no Pib records an access request and redirects to `/pending`.

- [ ] **Step 1: Write the failing test**

`backend/internal/auth/http_test.go` (in package `auth` to reach `signInEmail`):
```go
package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func setup(t *testing.T, dev bool) (*http.ServeMux, *pibs.Service) {
	p := pibs.New(testkit.Postgres(t))
	a := New(NewSessions(testkit.Redis(t), time.Hour), p, false)
	mux := http.NewServeMux()
	Routes{Auth: a, Pibs: p, DevLogin: dev}.Register(mux)
	outer := http.NewServeMux()
	outer.Handle("/", a.Middleware(mux))
	return outer, p
}

func do(h http.Handler, method, path string, cookies []*http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestDevLoginMeLogout(t *testing.T) {
	h, _ := setup(t, true)
	if w := do(h, "GET", "/api/v1/me", nil); w.Code != 401 {
		t.Fatalf("me signed out = %d", w.Code)
	}
	w := do(h, "GET", "/api/v1/auth/dev?email=Dev@x.io", nil)
	if w.Code != http.StatusFound || w.Header().Get("Location") != "/" {
		t.Fatalf("dev login = %d %s", w.Code, w.Header().Get("Location"))
	}
	cookies := w.Result().Cookies()
	w = do(h, "GET", "/api/v1/me", cookies)
	var me pibs.Pib
	_ = json.NewDecoder(w.Body).Decode(&me)
	if w.Code != 200 || me.Email != "dev@x.io" {
		t.Fatalf("me = %d %+v", w.Code, me)
	}
	if w := do(h, "POST", "/api/v1/auth/logout", cookies); w.Code != 204 {
		t.Fatalf("logout = %d", w.Code)
	}
	if w := do(h, "GET", "/api/v1/me", cookies); w.Code != 401 {
		t.Fatalf("me after logout = %d", w.Code)
	}
}

func TestDevLoginOffIs404(t *testing.T) {
	h, _ := setup(t, false)
	if w := do(h, "GET", "/api/v1/auth/dev?email=a@x.io", nil); w.Code != 404 {
		t.Fatalf("dev login off = %d", w.Code)
	}
}

func TestStrangerGetsAccessRequest(t *testing.T) {
	p := pibs.New(testkit.Postgres(t))
	rt := Routes{Auth: New(NewSessions(testkit.Redis(t), time.Hour), p, false), Pibs: p}
	w := httptest.NewRecorder()
	rt.signInEmail(w, httptest.NewRequest("GET", "/", nil), "Stranger@x.io", "S")
	if w.Header().Get("Location") != "/pending" || len(w.Result().Cookies()) != 0 {
		t.Fatalf("stranger: %s cookies=%d", w.Header().Get("Location"), len(w.Result().Cookies()))
	}
	if reqs, _ := p.PendingRequests(context.Background()); len(reqs) != 1 || reqs[0].Email != "stranger@x.io" {
		t.Fatalf("requests = %+v", reqs)
	}
}
```

- [ ] **Step 2: Run it to make sure it fails**

Run: `cd backend && go test ./internal/auth/`
Expected: FAIL (`Routes` undefined).

- [ ] **Step 3: Implement**

`backend/internal/auth/google.go`:
```go
package auth

import (
	"context"
	"errors"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// Google is the OIDC sign-in: authorization code with PKCE, nonce and a verified email.
type Google struct {
	oauth    oauth2.Config
	verifier *oidc.IDTokenVerifier
}

func NewGoogle(ctx context.Context, clientID, secret, redirectURL string) (*Google, error) {
	p, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		return nil, err
	}
	return &Google{
		oauth: oauth2.Config{ClientID: clientID, ClientSecret: secret, RedirectURL: redirectURL,
			Endpoint: p.Endpoint(), Scopes: []string{oidc.ScopeOpenID, "email", "profile"}},
		verifier: p.Verifier(&oidc.Config{ClientID: clientID}),
	}, nil
}

// identity exchanges the code and returns the verified email and display name.
func (g *Google) identity(ctx context.Context, code, verifier, nonce string) (email, name string, err error) {
	tok, err := g.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return "", "", err
	}
	raw, ok := tok.Extra("id_token").(string)
	if !ok {
		return "", "", errors.New("no id_token")
	}
	id, err := g.verifier.Verify(ctx, raw)
	if err != nil {
		return "", "", err
	}
	if id.Nonce != nonce {
		return "", "", errors.New("nonce mismatch")
	}
	var c struct {
		Email    string `json:"email"`
		Verified bool   `json:"email_verified"`
		Name     string `json:"name"`
	}
	if err := id.Claims(&c); err != nil {
		return "", "", err
	}
	if !c.Verified || c.Email == "" {
		return "", "", errors.New("email not verified")
	}
	return c.Email, c.Name, nil
}
```

`backend/internal/auth/http.go`:
```go
package auth

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"golang.org/x/oauth2"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

type Routes struct {
	Auth     *Auth
	Pibs     *pibs.Service
	Google   *Google // nil: Google sign-in is off (no client configured)
	DevLogin bool
}

const flowCookie = "pppp_oauth" // state|nonce|PKCE verifier, for the 10 minutes of a sign-in

func (rt Routes) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/auth/google", rt.google)
	mux.HandleFunc("GET /api/v1/auth/google/callback", rt.callback)
	mux.HandleFunc("GET /api/v1/auth/dev", rt.dev)
	mux.HandleFunc("POST /api/v1/auth/logout", rt.logout)
	mux.Handle("GET /api/v1/me", rt.Auth.Required(http.HandlerFunc(rt.me)))
}

func random() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func (rt Routes) google(w http.ResponseWriter, r *http.Request) {
	if rt.Google == nil {
		web.Error(w, http.StatusServiceUnavailable, "Google sign-in is not configured")
		return
	}
	state, nonce, verifier := random(), random(), oauth2.GenerateVerifier()
	http.SetCookie(w, &http.Cookie{Name: flowCookie, Value: state + "|" + nonce + "|" + verifier,
		Path: "/api/v1/auth/", HttpOnly: true, Secure: rt.Auth.secure, SameSite: http.SameSiteLaxMode, MaxAge: 600})
	http.Redirect(w, r, rt.Google.oauth.AuthCodeURL(state, oauth2.SetAuthURLParam("nonce", nonce),
		oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("prompt", "select_account")), http.StatusFound)
}

func (rt Routes) callback(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(flowCookie)
	parts := strings.Split(func() string {
		if err != nil {
			return ""
		}
		return c.Value
	}(), "|")
	if rt.Google == nil || len(parts) != 3 || r.URL.Query().Get("state") != parts[0] {
		web.Error(w, http.StatusBadRequest, "sign-in expired, try again")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: flowCookie, Path: "/api/v1/auth/", MaxAge: -1})
	email, name, err := rt.Google.identity(r.Context(), r.URL.Query().Get("code"), parts[2], parts[1])
	if err != nil {
		slog.Warn("google sign-in", "err", err)
		web.Error(w, http.StatusUnauthorized, "Google sign-in failed")
		return
	}
	rt.signInEmail(w, r, email, name)
}

// signInEmail lets a known Pib in; anyone else leaves an access request and waits on /pending.
func (rt Routes) signInEmail(w http.ResponseWriter, r *http.Request, email, name string) {
	p, err := rt.Pibs.ByEmail(r.Context(), email)
	if errors.Is(err, pibs.ErrNotFound) {
		if err := rt.Pibs.RequestAccess(r.Context(), email, name); err != nil {
			slog.Error("access request", "err", err)
		}
		http.Redirect(w, r, "/pending", http.StatusFound)
		return
	}
	if err == nil {
		err = rt.Auth.SignIn(w, r, p.ID)
	}
	if err != nil {
		slog.Error("sign in", "err", err)
		web.Error(w, http.StatusInternalServerError, "sign-in failed")
		return
	}
	http.Redirect(w, r, "/", http.StatusFound)
}

// dev signs in as any email, creating the Pib. Only with PPPP_DEV_LOGIN=true; never on a reachable host.
func (rt Routes) dev(w http.ResponseWriter, r *http.Request) {
	email := strings.TrimSpace(r.URL.Query().Get("email"))
	if !rt.DevLogin {
		http.NotFound(w, r)
		return
	}
	if !strings.Contains(email, "@") {
		web.Error(w, http.StatusBadRequest, "email=someone@example.com")
		return
	}
	name, _, _ := strings.Cut(email, "@")
	p, err := rt.Pibs.Ensure(r.Context(), email, name)
	if err == nil {
		err = rt.Auth.SignIn(w, r, p.ID)
	}
	if err != nil {
		slog.Error("dev login", "err", err)
		web.Error(w, http.StatusInternalServerError, "sign-in failed")
		return
	}
	http.Redirect(w, r, "/", http.StatusFound)
}

func (rt Routes) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		_ = rt.Auth.sessions.Delete(r.Context(), c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/", MaxAge: -1})
	w.WriteHeader(http.StatusNoContent)
}

func (rt Routes) me(w http.ResponseWriter, r *http.Request) {
	p, _ := Current(r.Context())
	web.JSON(w, http.StatusOK, p)
}
```

- [ ] **Step 4: Run it to make sure it passes**

Run: `cd backend && go mod tidy && go test ./internal/auth/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend && git commit -m "feat(auth): Google OIDC, dev login, logout, me"
```

---

### Task 5: Admin routes for access requests

**Files:**
- Create: `backend/internal/pibs/http.go`, `http_test.go`

**Interfaces:**
- Consumes: `pibs.Service`, `web`.
- Produces: `func AdminRoutes(s *Service) http.Handler` serving, under `/api/v1/admin/`:
  `GET access-requests`, `POST access-requests/{email}/approve`, `POST access-requests/{email}/deny`
  (404 for unknown email). The caller wraps it in `auth.Admin`.

- [ ] **Step 1: Write the failing test**

`backend/internal/pibs/http_test.go`:
```go
package pibs_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestAdminRoutes(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	_ = s.RequestAccess(ctx, "a@x.io", "A")
	h := pibs.AdminRoutes(s)
	call := func(method, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		return w
	}
	if w := call("GET", "/api/v1/admin/access-requests"); w.Code != 200 || !strings.Contains(w.Body.String(), "a@x.io") {
		t.Fatalf("list = %d %s", w.Code, w.Body)
	}
	if w := call("POST", "/api/v1/admin/access-requests/a@x.io/approve"); w.Code != 200 {
		t.Fatalf("approve = %d", w.Code)
	}
	if w := call("POST", "/api/v1/admin/access-requests/ghost@x.io/deny"); w.Code != 404 {
		t.Fatalf("deny unknown = %d", w.Code)
	}
	if _, err := s.ByEmail(ctx, "a@x.io"); err != nil {
		t.Fatalf("approved pib missing: %v", err)
	}
	_ = http.MethodGet
}
```

- [ ] **Step 2: Run it to make sure it fails**

Run: `cd backend && go test ./internal/pibs/`
Expected: FAIL (`AdminRoutes` undefined).

- [ ] **Step 3: Implement**

`backend/internal/pibs/http.go`:
```go
package pibs

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// AdminRoutes serves the access-request queue. Mount it behind auth.Admin.
func AdminRoutes(s *Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/admin/access-requests", func(w http.ResponseWriter, r *http.Request) {
		reqs, err := s.PendingRequests(r.Context())
		if err != nil {
			fail(w, err)
			return
		}
		web.JSON(w, http.StatusOK, reqs)
	})
	mux.HandleFunc("POST /api/v1/admin/access-requests/{email}/approve", func(w http.ResponseWriter, r *http.Request) {
		p, err := s.Approve(r.Context(), r.PathValue("email"))
		if err != nil {
			fail(w, err)
			return
		}
		web.JSON(w, http.StatusOK, p)
	})
	mux.HandleFunc("POST /api/v1/admin/access-requests/{email}/deny", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Deny(r.Context(), r.PathValue("email")); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

func fail(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrNotFound) {
		web.Error(w, http.StatusNotFound, "no such request")
		return
	}
	slog.Error("pibs", "err", err)
	web.Error(w, http.StatusInternalServerError, "something went wrong")
}
```

- [ ] **Step 4: Run it to make sure it passes**

Run: `cd backend && go test ./internal/pibs/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend && git commit -m "feat(pibs): admin access-request routes"
```

---

### Task 6: Wire the brain, config, chart and CI

**Files:**
- Modify: `backend/internal/platform/config/config.go`, `backend/internal/app/brain.go`
- Modify: `chart/templates/brain.yaml`, `chart/values.yaml`, `chart/values-local.yaml`, `.github/workflows/ci.yml`

**Interfaces:**
- Consumes: Tasks 1–5.
- Produces: config fields `PublicURL, GoogleClientID, GoogleClientSecret string; Admins []string; DevLogin bool`
  from `PPPP_PUBLIC_URL` (default `http://127.0.0.1:5173`), `PPPP_GOOGLE_CLIENT_ID`,
  `PPPP_GOOGLE_CLIENT_SECRET`, `PPPP_ADMINS` (comma-separated), `PPPP_DEV_LOGIN` (`true` only).

- [ ] **Step 1: Config**

Add to `Config` and `FromEnv` in `backend/internal/platform/config/config.go`:
```go
	PublicURL          string   // PPPP_PUBLIC_URL, how browsers reach the site (OAuth redirect, cookie Secure)
	GoogleClientID     string   // PPPP_GOOGLE_CLIENT_ID; empty turns Google sign-in off
	GoogleClientSecret string   // PPPP_GOOGLE_CLIENT_SECRET
	Admins             []string // PPPP_ADMINS, comma-separated emails made admins at start
	DevLogin           bool     // PPPP_DEV_LOGIN=true: /api/v1/auth/dev signs in as anyone. Never in production.
```
```go
		PublicURL:          strings.TrimRight(env("PPPP_PUBLIC_URL", "http://127.0.0.1:5173"), "/"),
		GoogleClientID:     os.Getenv("PPPP_GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("PPPP_GOOGLE_CLIENT_SECRET"),
		Admins:             strings.Split(os.Getenv("PPPP_ADMINS"), ","),
		DevLogin:           os.Getenv("PPPP_DEV_LOGIN") == "true",
```

- [ ] **Step 2: Brain wiring**

In `RunBrain` (`backend/internal/app/brain.go`): open with `postgres.Open`, run
`postgres.Migrate(ctx, db, migrations.FS)`, `pibs.New(db).SeedAdmins(ctx, cfg.Admins)`, build
`auth.New(auth.NewSessions(rdb, 30*24*time.Hour), pibsSvc, strings.HasPrefix(cfg.PublicURL, "https://"))`,
`auth.NewGoogle(ctx, id, secret, cfg.PublicURL+"/api/v1/auth/google/callback")` only when the
client id is set, register `auth.Routes{...}`, mount
`mux.Handle("/api/v1/admin/", a.Admin(pibs.AdminRoutes(pibsSvc)))`, and serve
`http.NewCrossOriginProtection().Handler(a.Middleware(mux))`. Log a warning when `DevLogin` is on.

- [ ] **Step 3: Chart and CI**

`chart/templates/brain.yaml` env gains `PPPP_PUBLIC_URL`, `PPPP_ADMINS`, `PPPP_DEV_LOGIN` from
`.Values.brain.{publicURL,admins,devLogin}` and `envFrom: [{secretRef: {name: ppppv3-backend-env, optional: true}}]`
(the Google client id and secret, from turing-pi-server sops). `values.yaml`:
`publicURL: https://pppp-v3.tomassir.io`, `admins: ""`, `devLogin: false`.
`values-local.yaml`: `publicURL: http://127.0.0.1:8083`, `devLogin: true`.
`ci.yml` deploy adds `--set-string brain.admins="${PPPP_ADMINS//,/\\,}"` from `vars.PPPP_ADMINS`.

- [ ] **Step 4: Verify**

Run: `cd backend && gofmt -l . && go vet ./... && go test -count=1 ./... && cd .. && helm lint chart`
Expected: all pass. Then `go run ./cmd/pppp3 brain` with `PPPP_DEV_LOGIN=true PPPP_ADMINS=you@x.io`
and `curl -i 127.0.0.1:8080/api/v1/auth/dev?email=you@x.io` → 302 with `Set-Cookie: pppp_session`.

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -m "feat: wire accounts into the brain, chart and CI"
```

---

### Task 7: Frontend sign-in, pending and admin pages

**Files:**
- Create: `frontend/src/lib/api.ts`, `frontend/src/routes/pending/+page.svelte`, `frontend/src/routes/admin/+page.svelte`
- Modify: `frontend/src/routes/+page.svelte`

**Interfaces:**
- Consumes: the routes of Tasks 4–5.
- Produces: `me(): Promise<Pib | null>`, `api<T>(method, path): Promise<T>` in `$lib/api`.

- [ ] **Step 1: API helper**

`frontend/src/lib/api.ts`:
```ts
export type Pib = { id: number; email: string; name: string; role: 'pib' | 'admin' };

/** Calls the brain; throws the server's {"error"} message on a non-2xx answer. */
export async function api<T>(method: string, path: string): Promise<T> {
	const r = await fetch(path, { method });
	if (!r.ok) throw new Error((await r.json().catch(() => null))?.error ?? `HTTP ${r.status}`);
	return r.status === 204 ? (undefined as T) : r.json();
}

/** The signed-in Pib, or null. */
export async function me(): Promise<Pib | null> {
	const r = await fetch('/api/v1/me');
	return r.ok ? r.json() : null;
}
```

- [ ] **Step 2: Pages**

- `/`: `me()`; signed out → "Sign in with Google" link to `/api/v1/auth/google`; signed in →
  "Signed in as {name}", an Admin link for admins, a Sign out button (`api('POST','/api/v1/auth/logout')`
  then reload); the husk's status line stays as a small footer.
- `/pending`: "Your request is in. An admin will let you in." and a link back to `/`.
- `/admin`: `api('GET','/api/v1/admin/access-requests')`, one row per request with Approve and Deny
  buttons calling the POST routes and dropping the row; 403 shows "Admins only".

- [ ] **Step 3: Verify**

Run: `cd frontend && npm run check && npm run build`
Expected: 0 errors. Then the local Docker Desktop deploy (CLAUDE.md), open
`http://127.0.0.1:8083/api/v1/auth/dev?email=<admin email>`: home shows the name and Admin link.

- [ ] **Step 4: Commit and PR**

```bash
git add -A && git commit -m "feat(frontend): sign-in, pending and admin pages"
git push -u origin feat/f1-accounts && gh pr create --fill
```

---

## Manual steps for the owner (not code)

1. Google Cloud console: an OAuth client (Web) with redirect URIs
   `https://pppp-v3.tomassir.io/api/v1/auth/google/callback` and
   `http://127.0.0.1:5173/api/v1/auth/google/callback`.
2. turing-pi-server: `apps.ppppv3.ppppv3-backend-env.stringData` with `PPPP_GOOGLE_CLIENT_ID` and
   `PPPP_GOOGLE_CLIENT_SECRET` (sops).
3. GitHub repo variable `PPPP_ADMINS` (comma-separated emails).
Until then, Google sign-in answers 503 and the dev login works locally.
