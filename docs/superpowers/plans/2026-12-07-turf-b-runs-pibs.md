# Turf B: runs per game, strength guard, switching, v2 import — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A Pib keeps one run per game with one active. The cartridge decides the side (Ruby is Magma, Sapphire is Aqua, Emerald chooses), new Pibs are guarded by team strength, and a Pib can switch sides under the 4-week, weaker-side-only Defector rule. v2 Trainer Scores can be imported.

**Architecture:** `runs` gains a `game` column, an `active` flag and a `Switch`. The side guard asks a `Strength` function that `app` wires to `turf` in plan C; until then it falls back to active head counts. `pibs` gains `defected_at` and `v2_trainer_score`. After a switch, `app` ends the Pib's console through a new `fleet.End` → worker op `end`, so the next Play boots the new cartridge.

**Tech Stack:** Go 1.26, pgx v5, Postgres 16 (testcontainers in tests), SvelteKit 3 / Svelte 5 runes, `node --test`.

## Global Constraints

- Spec: `docs/superpowers/specs/2026-12-07-turf-war-design.md`. Contracts: `docs/superpowers/plans/2026-12-07-turf-war.md` (binding; do not rename or reshape anything listed there).
- Migration file: `backend/migrations/0005_runs_per_cartridge.sql` (plan C owns `0006_turf.sql`).
- URLs only in `backend/internal/app/routes.go` and `frontend/src/lib/api.ts`. Existing API prefix is `/api/v1/`.
- Modules never query another module's tables; they call its Go API (`docs/architecture.md`). `runs` may import `platform`, `pibs`, `carts`.
- Lazy first: stdlib before a dependency, no interface with one implementation. Deliberate shortcuts carry a `ponytail:` comment naming the ceiling.
- Rules: Ruby = Magma, Sapphire = Aqua, Emerald chooses. A side is closed when `mine >= theirs * 1.15`. Switching sides: at most once every 4 weeks (28 days), only toward the weaker side, sets the Defector tag (`pibs.defected_at`). Points already earned stay with the old side (turf's ledger stores the side; nothing to do here).
- Backend tests need Docker (testcontainers). Run only the packages named in each step: full `./...` runs have hung Docker Desktop. Emulator tests need `PPPP_TEST_ROMS` and skip without it.
- Never commit ROMs, saves or secrets. Commit messages end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Deviations from the spec (report in the PR)

- Runs are unique per **(Pib, game)**, not per cartridge: a game can have several cartridge revisions, and `Switch` takes a game (contract). A new revision does not start a second Ruby run.
- Strengths must be **at least 1** per side (the spec's "a side with no active Pibs counts strength 1"); `Closed(0, 0)` would be true. The head-count fallback floors at 1; turf's `Strength` (plan C) must too.
- New: `fleet.End(pib)` / worker op `end`, needed so a switch takes effect at once (a worker's `Watch` ignores the cartridge of a console that is already running).

---

### Task 1: Migration 0005 and pibs (defector stamp, v2 scores, import)

**Files:**
- Create: `backend/migrations/0005_runs_per_cartridge.sql`
- Modify: `backend/internal/pibs/pibs.go`
- Test: `backend/internal/pibs/pibs_test.go`

**Interfaces:**
- Produces: `pibs.Pib.DefectedAt *time.Time` (JSON `defectedAt`, omitted when nil); `func (s *Service) V2Scores(ctx context.Context) (map[int64]int, error)`; `func (s *Service) ImportV2(ctx context.Context, r io.Reader) (matched, skipped int, err error)`; `func MarkDefected(ctx context.Context, tx pgx.Tx, id int64) error`. Tables: `runs.game`, `runs.active`, unique `(pib_id, game)`, partial unique index one active run per Pib; `pibs.v2_trainer_score`, `pibs.defected_at`.

- [ ] **Step 1: Write the migration**

`backend/migrations/0005_runs_per_cartridge.sql`:

```sql
-- A Pib keeps one run per game (Ruby, Sapphire, Emerald); exactly one is active: the cartridge their
-- console boots and the side they fight for. The others keep their saves for a switch back.
ALTER TABLE runs ADD COLUMN game text;
UPDATE runs r SET game = c.game FROM cartridges c WHERE c.id = r.cartridge_id;
ALTER TABLE runs
    ALTER COLUMN game SET NOT NULL,
    ADD CONSTRAINT runs_game_check CHECK (game IN ('ruby', 'sapphire', 'emerald')),
    ADD COLUMN active boolean NOT NULL DEFAULT true,
    DROP CONSTRAINT runs_pib_id_key,
    ADD CONSTRAINT runs_pib_game_key UNIQUE (pib_id, game);
CREATE UNIQUE INDEX runs_one_active ON runs (pib_id) WHERE active;

-- v2_trainer_score: PPPPv2's Trainer Score, imported once (pppp3 import-v2), for team strength.
-- defected_at: when the Pib last switched sides (the Defector tag and the 4-week rule).
ALTER TABLE pibs ADD COLUMN v2_trainer_score int, ADD COLUMN defected_at timestamptz;
```

- [ ] **Step 2: Write the failing tests**

Append to `backend/internal/pibs/pibs_test.go` (add `"strings"` and `"github.com/jackc/pgx/v5"` to its imports):

```go
func TestImportV2(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "a")
	b, _ := s.Ensure(ctx, "b@x.io", "b")
	matched, skipped, err := s.ImportV2(ctx, strings.NewReader(
		"email,trainer_score\n A@x.io ,120\nb@x.io,80\nnobody@x.io,5\nbad\n"))
	if err != nil || matched != 2 || skipped != 3 { // the header, nobody, bad
		t.Fatalf("import = %d matched, %d skipped, %v", matched, skipped, err)
	}
	if got, _ := s.V2Scores(ctx); len(got) != 2 || got[a.ID] != 120 || got[b.ID] != 80 {
		t.Fatalf("scores = %v", got)
	}
	if _, _, err := s.ImportV2(ctx, strings.NewReader("a@x.io,130\n")); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.V2Scores(ctx); got[a.ID] != 130 {
		t.Fatalf("again = %v", got)
	}
}

func TestMarkDefected(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	s := pibs.New(db)
	a, _ := s.Ensure(ctx, "a@x.io", "a")
	if a.DefectedAt != nil {
		t.Fatal("new Pib is a defector")
	}
	if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { return pibs.MarkDefected(ctx, tx, a.ID) }); err != nil {
		t.Fatal(err)
	}
	if p, _ := s.ByID(ctx, a.ID); p.DefectedAt == nil {
		t.Fatal("not marked")
	}
}
```

- [ ] **Step 3: Run them to see them fail**

Run: `cd backend && go test -count=1 ./internal/pibs`
Expected: FAIL to compile: `s.ImportV2 undefined`, `pibs.MarkDefected undefined`, `a.DefectedAt undefined`.

- [ ] **Step 4: Implement**

In `backend/internal/pibs/pibs.go`, add `"encoding/csv"`, `"fmt"`, `"io"`, `"strconv"` to the imports, then:

```go
type Pib struct {
	ID         int64      `json:"id"`
	Email      string     `json:"email"`
	Name       string     `json:"name"`
	Role       Role       `json:"role"`
	DefectedAt *time.Time `json:"defectedAt,omitempty"` // last side switch: the Defector tag
}
```

```go
const cols = "id, email, name, role, defected_at"

func scan(row pgx.Row) (Pib, error) {
	var p Pib
	err := row.Scan(&p.ID, &p.Email, &p.Name, &p.Role, &p.DefectedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}
```

Append:

```go
// MarkDefected stamps the Pib as having switched sides now, inside the caller's transaction
// (runs.Switch), so the switch and the stamp land together.
func MarkDefected(ctx context.Context, tx pgx.Tx, id int64) error {
	_, err := tx.Exec(ctx, "UPDATE pibs SET defected_at = now() WHERE id = $1", id)
	return err
}

// V2Scores gives each Pib's PPPPv2 Trainer Score, for those who had one.
func (s *Service) V2Scores(ctx context.Context) (map[int64]int, error) {
	rows, err := s.db.Query(ctx, "SELECT id, v2_trainer_score FROM pibs WHERE v2_trainer_score IS NOT NULL")
	if err != nil {
		return nil, err
	}
	out := map[int64]int{}
	var id int64
	var score int
	_, err = pgx.ForEachRow(rows, []any{&id, &score}, func() error { out[id] = score; return nil })
	return out, err
}

// ImportV2 reads "email,trainer_score" lines (PPPPv2's Trainer Scores) into the Pibs with those
// emails. A line that is not that (a header, say) or names no Pib is skipped; importing again
// overwrites.
func (s *Service) ImportV2(ctx context.Context, r io.Reader) (matched, skipped int, err error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	for {
		rec, rerr := cr.Read()
		if rerr == io.EOF {
			return matched, skipped, nil
		}
		if rerr != nil {
			return matched, skipped, fmt.Errorf("import v2: %w", rerr)
		}
		if len(rec) != 2 {
			skipped++
			continue
		}
		score, aerr := strconv.Atoi(strings.TrimSpace(rec[1]))
		if aerr != nil {
			skipped++
			continue
		}
		tag, xerr := s.db.Exec(ctx, "UPDATE pibs SET v2_trainer_score = $2 WHERE email = $1", norm(rec[0]), score)
		if xerr != nil {
			return matched, skipped, fmt.Errorf("import v2: %w", xerr)
		}
		if tag.RowsAffected() == 1 {
			matched++
		} else {
			skipped++
		}
	}
}
```

- [ ] **Step 5: Run the tests**

Run: `cd backend && gofmt -l ./internal/pibs && go test -count=1 ./internal/pibs ./internal/auth`
Expected: PASS (`auth` scans Pibs too; it must still pass).

- [ ] **Step 6: Commit**

```bash
git add backend/migrations/0005_runs_per_cartridge.sql backend/internal/pibs
git commit -m "pibs: defector stamp, v2 trainer scores and their import; runs per game in 0005

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 2: runs: one run per game, the active run, strength guard, cartridge-bound sides

**Files:**
- Modify: `backend/internal/runs/runs.go` (whole file below)
- Modify: `backend/internal/runs/http.go` (Sides message, `fullText`)
- Modify: `backend/internal/app/brain.go:53` (`runs.New` signature)
- Test: `backend/internal/runs/runs_test.go` (replace), `backend/internal/runs/http_test.go`

**Interfaces:**
- Consumes: Task 1 (`runs.game`, `runs.active`, `pibs.Service`).
- Produces (contract): `Run.Game carts.Game`, `Run.Active bool`; `func (s *Service) Current(ctx, pibID int64) (Run, error)` (the active run); `func (s *Service) ByID(ctx, runID int64) (Run, error)`; field `Strength func(ctx context.Context) (map[Side]float64, error)`; `func Closed(mine, theirs float64) bool`. Also: `func SideOf(g carts.Game, chosen Side) Side`; `SideState{Strength float64 "strength"; Open bool "open"}`; `func New(db *pgxpool.Pool, c *carts.Service, p *pibs.Service) *Service`.

- [ ] **Step 1: Write the failing tests**

Replace `backend/internal/runs/runs_test.go` with:

```go
package runs_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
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
		{carts.GameRuby, "", runs.Magma}, {carts.GameRuby, runs.Magma, runs.Magma}, {carts.GameRuby, runs.Aqua, ""},
		{carts.GameSapphire, "", runs.Aqua}, {carts.GameSapphire, runs.Magma, ""},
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
	if _, err := s.Start(ctx, a.ID, runs.Magma, carts.GameRuby); !errors.Is(err, runs.ErrNoCartridge) {
		t.Fatalf("no ruby cartridge: %v", err)
	}
	if _, err := s.Start(ctx, a.ID, runs.Magma, carts.GameSapphire); !errors.Is(err, runs.ErrBadChoice) {
		t.Fatalf("sapphire as magma: %v", err)
	}
	if _, err := s.Start(ctx, a.ID, "rocket", carts.GameEmerald); !errors.Is(err, runs.ErrBadChoice) {
		t.Fatalf("bad side: %v", err)
	}
	r, err := s.Start(ctx, a.ID, "", carts.GameSapphire) // the cartridge picks the side
	if err != nil || r.Side != runs.Aqua || r.Game != carts.GameSapphire || !r.Active {
		t.Fatalf("start: %+v %v", r, err)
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

func TestStrengthWithoutTurf(t *testing.T) {
	ctx := context.Background()
	s, ps, _ := newService(t, "emerald") // Strength nil: active Pibs per side, at least 1
	for i, want := range []error{nil, nil, runs.ErrSideClosed} { // 1v1 open, 2v1 closed
		p, _ := ps.Ensure(ctx, string(rune('a'+i))+"@x.io", "p")
		if _, err := s.Start(ctx, p.ID, runs.Magma, carts.GameEmerald); !errors.Is(err, want) {
			t.Fatalf("pib %d: %v, want %v", i, err, want)
		}
	}
}
```

Add to `backend/internal/runs/http_test.go`, replacing the body of `TestHandlers` after `cs` is built: change `runs.New(db, cs)` to `runs.New(db, cs, pibs.New(db))`, set strengths before the requests, and change the Sides assertion:

```go
	s := runs.New(db, cs, pibs.New(db))
	s.Strength = func(context.Context) (map[runs.Side]float64, error) {
		return map[runs.Side]float64{runs.Magma: 100, runs.Aqua: 100}, nil
	}
	h := runs.Handlers{S: s, PibOf: func(context.Context) int64 { return p.ID }}
```

```go
	if w := do(h.Sides, ""); !strings.Contains(w.Body.String(), `"magma":{"strength":100,"open":true}`) {
		t.Fatalf("sides = %s", w.Body)
	}
```

- [ ] **Step 2: Run them to see them fail**

Run: `cd backend && go test -count=1 ./internal/runs`
Expected: FAIL to compile (`runs.New` takes 2 arguments, `runs.SideOf` undefined, `Closed` takes int).

- [ ] **Step 3: Implement**

Replace `backend/internal/runs/runs.go` with:

```go
// Package runs owns each Pib's runs: one per game they have played. The active one is the cartridge
// their console boots and the side they fight for; the cartridge decides the side (Ruby is Magma,
// Sapphire is Aqua, Emerald chooses).
package runs

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
)

type Side string

const (
	Magma Side = "magma"
	Aqua  Side = "aqua"
)

func other(s Side) Side {
	if s == Magma {
		return Aqua
	}
	return Magma
}

type Run struct {
	ID          int64      `json:"id"`
	PibID       int64      `json:"pibId"`
	CartridgeID int64      `json:"cartridgeId"`
	Game        carts.Game `json:"game"`
	Side        Side       `json:"side"`
	Active      bool       `json:"active"`
	StartedAt   time.Time  `json:"startedAt"`
}

type SideState struct {
	Strength float64 `json:"strength"`
	Open     bool    `json:"open"`
}

var (
	ErrNoRun       = errors.New("no run")
	ErrHasRun      = errors.New("you already have a run")
	ErrSideClosed  = errors.New("side is full for now")
	ErrNoCartridge = errors.New("no cartridge for that game yet")
	ErrBadChoice   = errors.New("Ruby fights for Magma, Sapphire for Aqua; Emerald picks magma or aqua")
	ErrSameRun     = errors.New("that is the game you are playing")
	ErrTooSoon     = errors.New("you switched sides less than 4 weeks ago")
	ErrNotWeaker   = errors.New("you can only switch to the weaker side")
)

// SwitchEvery is how long a Pib waits between side switches.
const SwitchEvery = 28 * 24 * time.Hour

// Closed says whether a side of strength mine, against theirs, takes no new Pibs: it is 15% or more
// stronger. Strengths are at least 1 (see Service.Strength).
func Closed(mine, theirs float64) bool { return mine >= theirs*1.15 }

// SideOf is the side a run of g fights for: Ruby is always Magma, Sapphire always Aqua, Emerald the
// chosen one. "" when chosen does not fit g, or g is no game.
func SideOf(g carts.Game, chosen Side) Side {
	switch {
	case g == carts.GameRuby && (chosen == "" || chosen == Magma):
		return Magma
	case g == carts.GameSapphire && (chosen == "" || chosen == Aqua):
		return Aqua
	case g == carts.GameEmerald && (chosen == Magma || chosen == Aqua):
		return chosen
	}
	return ""
}

type Service struct {
	db    *pgxpool.Pool
	carts *carts.Service
	pibs  *pibs.Service
	// Strength gives each side's team strength, at least 1 each; app wires it to turf. Nil: active
	// Pibs per side.
	Strength func(ctx context.Context) (map[Side]float64, error)
}

func New(db *pgxpool.Pool, c *carts.Service, p *pibs.Service) *Service {
	return &Service{db: db, carts: c, pibs: p}
}

const cols = "id, pib_id, cartridge_id, game, side, active, started_at"

func scan(row pgx.Row) (Run, error) {
	var r Run
	err := row.Scan(&r.ID, &r.PibID, &r.CartridgeID, &r.Game, &r.Side, &r.Active, &r.StartedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNoRun
	}
	return r, err
}

// Current is the Pib's active run.
func (s *Service) Current(ctx context.Context, pibID int64) (Run, error) {
	return scan(s.db.QueryRow(ctx, "SELECT "+cols+" FROM runs WHERE pib_id = $1 AND active", pibID))
}

func (s *Service) ByID(ctx context.Context, runID int64) (Run, error) {
	return scan(s.db.QueryRow(ctx, "SELECT "+cols+" FROM runs WHERE id = $1", runID))
}

func (s *Service) strength(ctx context.Context) (map[Side]float64, error) {
	if s.Strength != nil {
		return s.Strength(ctx)
	}
	// ponytail: heads until turf wires Strength (plan C): active runs per side, at least 1.
	rows, err := s.db.Query(ctx, "SELECT side, count(*) FROM runs WHERE active GROUP BY side")
	if err != nil {
		return nil, err
	}
	n := map[Side]float64{Magma: 1, Aqua: 1}
	var side Side
	var c int
	_, err = pgx.ForEachRow(rows, []any{&side, &c}, func() error { n[side] = max(1, float64(c)); return nil })
	return n, err
}

// Sides gives each side's strength and whether it takes new Pibs.
func (s *Service) Sides(ctx context.Context) (map[Side]SideState, error) {
	st, err := s.strength(ctx)
	if err != nil {
		return nil, err
	}
	return map[Side]SideState{
		Magma: {Strength: st[Magma], Open: !Closed(st[Magma], st[Aqua])},
		Aqua:  {Strength: st[Aqua], Open: !Closed(st[Aqua], st[Magma])},
	}, nil
}

func (s *Service) cartFor(ctx context.Context, g carts.Game) (carts.Cartridge, error) {
	c, err := s.carts.ForGame(ctx, g)
	if errors.Is(err, carts.ErrNotFound) {
		return c, ErrNoCartridge
	}
	return c, err
}

// Start gives a Pib with no run their first, on the newest cartridge of game, for SideOf(game, side).
//
// ponytail: the guard reads strength outside the insert, so two Pibs starting in the same instant
// can both join a side that is just closing; one new Pib barely moves team strength.
func (s *Service) Start(ctx context.Context, pibID int64, side Side, game carts.Game) (Run, error) {
	if side = SideOf(game, side); side == "" {
		return Run{}, ErrBadChoice
	}
	c, err := s.cartFor(ctx, game)
	if err != nil {
		return Run{}, err
	}
	st, err := s.strength(ctx)
	if err != nil {
		return Run{}, err
	}
	if Closed(st[side], st[other(side)]) {
		return Run{}, ErrSideClosed
	}
	r, err := scan(s.db.QueryRow(ctx, `INSERT INTO runs (pib_id, cartridge_id, game, side)
		SELECT $1, $2, $3, $4 WHERE NOT EXISTS (SELECT 1 FROM runs WHERE pib_id = $1)
		RETURNING `+cols, pibID, c.ID, game, side))
	if pgErr := (*pgconn.PgError)(nil); errors.Is(err, ErrNoRun) || errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Run{}, ErrHasRun
	}
	return r, err
}
```

(`Switch` comes in Task 3.)

In `backend/internal/runs/http.go`, replace the `ErrSideClosed` branch of `Start` with:

```go
	if errors.Is(err, ErrSideClosed) {
		web.Error(w, http.StatusConflict, fullText(SideOf(in.Game, in.Side)))
		return
	}
```

and append:

```go
// fullText tells a Pib whose side is closed what they can play instead.
func fullText(s Side) string {
	if s == Magma {
		return "Magma is full: play Sapphire, or Emerald as Aqua"
	}
	return "Aqua is full: play Ruby, or Emerald as Magma"
}
```

In `backend/internal/app/brain.go`, change `runsSvc := runs.New(db, cartsSvc)` to `runsSvc := runs.New(db, cartsSvc, pibsSvc)`.

- [ ] **Step 4: Run the tests**

Run: `cd backend && gofmt -l ./internal && go vet ./internal/runs ./internal/app && go test -count=1 ./internal/runs`
Expected: PASS, gofmt prints nothing.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/runs backend/internal/app/brain.go
git commit -m "runs: one run per game, cartridge-bound sides, strength guard

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 3: runs.Switch and POST /api/v1/run/switch

**Files:**
- Modify: `backend/internal/runs/runs.go` (append `Switch`)
- Modify: `backend/internal/runs/http.go` (`Handlers.OnSwitch`, `Switch`, `fail`)
- Modify: `backend/internal/app/routes.go` (route)
- Test: `backend/internal/runs/runs_test.go`, `backend/internal/runs/http_test.go`

**Interfaces:**
- Consumes: Task 1 `pibs.MarkDefected`, `pibs.Pib.DefectedAt`; Task 2 everything.
- Produces (contract): `func (s *Service) Switch(ctx context.Context, pibID int64, game carts.Game, side Side) (Run, error)`; `Handlers.OnSwitch func(pib int64)` (called after a successful switch; app ends the console in Task 5); route `POST /api/v1/run/switch` body `{"game":"sapphire","side":""}` → `200` with the new active `Run`, `409` for `ErrSameRun`/`ErrTooSoon`/`ErrNotWeaker`, `400` bad choice, `404` no run, `422` no cartridge.

- [ ] **Step 1: Write the failing tests**

Append to `backend/internal/runs/runs_test.go`:

```go
func TestSwitch(t *testing.T) {
	ctx := context.Background()
	s, ps, db := newService(t, "ruby", "sapphire", "emerald")
	strength := fixed(s, 100, 100)
	a, _ := ps.Ensure(ctx, "a@x.io", "a")
	if _, err := s.Switch(ctx, a.ID, carts.GameRuby, ""); !errors.Is(err, runs.ErrNoRun) {
		t.Fatalf("switch without a run: %v", err)
	}
	ruby, _ := s.Start(ctx, a.ID, "", carts.GameRuby)
	if _, err := s.Switch(ctx, a.ID, carts.GameRuby, ""); !errors.Is(err, runs.ErrSameRun) {
		t.Fatalf("same run: %v", err)
	}
	if _, err := s.Switch(ctx, a.ID, carts.GameRuby, runs.Aqua); !errors.Is(err, runs.ErrBadChoice) {
		t.Fatalf("ruby as aqua: %v", err)
	}

	// Another game on the same side is free: no Defector tag.
	em, err := s.Switch(ctx, a.ID, carts.GameEmerald, runs.Magma)
	if err != nil || em.Side != runs.Magma || !em.Active || em.ID == ruby.ID {
		t.Fatalf("to emerald: %+v %v", em, err)
	}
	if p, _ := ps.ByID(ctx, a.ID); p.DefectedAt != nil {
		t.Fatal("same-side switch made a defector")
	}

	// Changing side: only to the weaker one.
	if _, err := s.Switch(ctx, a.ID, carts.GameSapphire, ""); !errors.Is(err, runs.ErrNotWeaker) {
		t.Fatalf("to an equal side: %v", err)
	}
	strength[runs.Aqua] = 90
	sap, err := s.Switch(ctx, a.ID, carts.GameSapphire, "")
	if err != nil || sap.Side != runs.Aqua || sap.Game != carts.GameSapphire {
		t.Fatalf("to sapphire: %+v %v", sap, err)
	}
	if p, _ := ps.ByID(ctx, a.ID); p.DefectedAt == nil {
		t.Fatal("not a defector after changing side")
	}
	if cur, _ := s.Current(ctx, a.ID); cur.ID != sap.ID {
		t.Fatalf("current = %+v", cur)
	}
	if old, _ := s.ByID(ctx, ruby.ID); old.Active || old.Side != runs.Magma {
		t.Fatalf("old run = %+v, want kept and inactive", old)
	}

	// Back within 4 weeks: refused, even toward the weaker side.
	strength[runs.Magma] = 80
	if _, err := s.Switch(ctx, a.ID, carts.GameRuby, ""); !errors.Is(err, runs.ErrTooSoon) {
		t.Fatalf("too soon: %v", err)
	}
	ago := func() {
		if _, err := db.Exec(ctx, "UPDATE pibs SET defected_at = now() - interval '29 days'"); err != nil {
			t.Fatal(err)
		}
	}
	ago()
	back, err := s.Switch(ctx, a.ID, carts.GameRuby, "")
	if err != nil || back.ID != ruby.ID || !back.Active {
		t.Fatalf("back to ruby: %+v %v, want run %d again", back, err, ruby.ID)
	}

	// Emerald changes its run's side.
	ago()
	strength[runs.Aqua] = 70
	em2, err := s.Switch(ctx, a.ID, carts.GameEmerald, runs.Aqua)
	if err != nil || em2.ID != em.ID || em2.Side != runs.Aqua {
		t.Fatalf("emerald as aqua: %+v %v", em2, err)
	}
}
```

Append to `TestHandlers` in `backend/internal/runs/http_test.go` (before its closing brace); also insert a sapphire cartridge next to the emerald one at the top: `INSERT INTO cartridges (game, revision, sha1) VALUES ('sapphire', '1.0', 'y')`, and change the handler to record switches:

```go
	var switched []int64
	h.OnSwitch = func(pib int64) { switched = append(switched, pib) }
	if w := do(h.Switch, `{"game":"emerald","side":"magma"}`); w.Code != http.StatusConflict {
		t.Fatalf("same run = %d %s", w.Code, w.Body)
	}
	if w := do(h.Switch, `{"game":"sapphire"}`); w.Code != http.StatusConflict ||
		!strings.Contains(w.Body.String(), "weaker") {
		t.Fatalf("to an equal side = %d %s", w.Code, w.Body)
	}
	s.Strength = func(context.Context) (map[runs.Side]float64, error) {
		return map[runs.Side]float64{runs.Magma: 100, runs.Aqua: 90}, nil
	}
	if w := do(h.Switch, `{"game":"sapphire"}`); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"side":"aqua"`) {
		t.Fatalf("switch = %d %s", w.Code, w.Body)
	}
	if len(switched) != 1 || switched[0] != p.ID {
		t.Fatalf("OnSwitch calls = %v", switched)
	}
```

- [ ] **Step 2: Run them to see them fail**

Run: `cd backend && go test -count=1 ./internal/runs`
Expected: FAIL to compile (`s.Switch undefined`, `h.OnSwitch undefined`).

- [ ] **Step 3: Implement**

Append to `backend/internal/runs/runs.go`:

```go
// Switch makes the Pib's run of game active, with the side SideOf gives, starting it on the newest
// cartridge if they have none. Changing side is allowed once every SwitchEvery, only to the weaker
// side, and marks the Pib a defector; another game on the same side is free. The run left keeps its
// save and states; points it earned stay with its side.
func (s *Service) Switch(ctx context.Context, pibID int64, game carts.Game, side Side) (Run, error) {
	if side = SideOf(game, side); side == "" {
		return Run{}, ErrBadChoice
	}
	cur, err := s.Current(ctx, pibID)
	if err != nil {
		return Run{}, err
	}
	if cur.Game == game && cur.Side == side {
		return Run{}, ErrSameRun
	}
	defect := side != cur.Side
	if defect {
		p, err := s.pibs.ByID(ctx, pibID)
		if err != nil {
			return Run{}, err
		}
		if p.DefectedAt != nil && time.Since(*p.DefectedAt) < SwitchEvery {
			return Run{}, ErrTooSoon
		}
		st, err := s.strength(ctx)
		if err != nil {
			return Run{}, err
		}
		if st[side] >= st[cur.Side] {
			return Run{}, ErrNotWeaker
		}
	}
	c, err := s.cartFor(ctx, game) // used only when the Pib has no run of game yet
	if err != nil {
		return Run{}, err
	}
	var r Run
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE runs SET active = false WHERE pib_id = $1 AND active", pibID); err != nil {
			return err
		}
		var err error
		r, err = scan(tx.QueryRow(ctx, `INSERT INTO runs (pib_id, cartridge_id, game, side) VALUES ($1, $2, $3, $4)
			ON CONFLICT (pib_id, game) DO UPDATE SET active = true, side = EXCLUDED.side
			RETURNING `+cols, pibID, c.ID, game, side))
		if err != nil || !defect {
			return err
		}
		return pibs.MarkDefected(ctx, tx, pibID)
	})
	return r, err
}
```

In `backend/internal/runs/http.go`:

```go
type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64
	// OnSwitch, if set, is told the Pib whose active run changed (app ends their console).
	OnSwitch func(pib int64)
}
```

```go
// Switch takes {"game": "sapphire", "side": ""}: side is needed only for Emerald.
func (h Handlers) Switch(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Side Side       `json:"side"`
		Game carts.Game `json:"game"`
	}
	if err := web.Decode(r, &in); err != nil {
		web.Error(w, http.StatusBadRequest, ErrBadChoice.Error())
		return
	}
	pib := h.PibOf(r.Context())
	run, err := h.S.Switch(r.Context(), pib, in.Game, in.Side)
	if err != nil {
		fail(w, err)
		return
	}
	if h.OnSwitch != nil {
		h.OnSwitch(pib)
	}
	web.JSON(w, http.StatusOK, run)
}
```

In `fail`, change the `ErrHasRun` case to:

```go
	case errors.Is(err, ErrHasRun), errors.Is(err, ErrSameRun), errors.Is(err, ErrTooSoon), errors.Is(err, ErrNotWeaker):
		web.Error(w, http.StatusConflict, err.Error())
```

In `backend/internal/app/routes.go`, after `signedIn("POST /api/v1/run", h.runs.Start)`:

```go
	signedIn("POST /api/v1/run/switch", h.runs.Switch) // {"game": "sapphire", "side": ""}: side only for Emerald
```

- [ ] **Step 4: Run the tests**

Run: `cd backend && gofmt -l ./internal && go vet ./internal/runs ./internal/app && go test -count=1 ./internal/runs`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/runs backend/internal/app/routes.go
git commit -m "runs: switch game or side (4 weeks, weaker side only, Defector)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 4: End a Pib's console (worker op `end`, `fleet.End`)

**Files:**
- Modify: `backend/internal/worker/admin.go` (append `End`)
- Modify: `backend/internal/worker/link.go:27-50` (`AdminAsk.Op` comment, `case "end"`)
- Modify: `backend/internal/fleet/admin.go` (append `End`)
- Test: `backend/internal/worker/worker_test.go`, `backend/internal/fleet/http_test.go`

**Interfaces:**
- Produces: `func (f *worker.Fleet) End(pib int64, reason string)`; `func (f *fleet.Fleet) End(pib int64) error` (nil when the Pib's console is not placed). The player sees the reason `"You switched cartridge"`.

Note: plan A also edits `fleet` and `worker` (OnProgress, Notify). Different functions; resolve any merge conflict by keeping both.

- [ ] **Step 1: Write the failing tests**

Append to `backend/internal/worker/worker_test.go` (needs `PPPP_TEST_ROMS`, skips without):

```go
func TestEnd(t *testing.T) {
	f, cart := setup(t)
	defer f.Stop(context.Background())
	f.End(cart.PibID, "nothing running") // a no-op
	v := f.Watch(cart)
	waitFor(t, v, wire.Video)
	f.End(cart.PibID, "You switched cartridge")
	for range v.C { // dropped
	}
	if v.reason != "You switched cartridge" {
		t.Fatalf("reason = %q", v.reason)
	}
	if len(f.List()) != 0 {
		t.Fatal("console still listed after end")
	}
	if len(f.Snapshots(cart.PibID, cart.RunID)) == 0 {
		t.Fatal("no state written on end")
	}
	other := cart
	other.RunID = 8 // the run switched to boots, not the old one
	v = f.Watch(other)
	waitFor(t, v, wire.Video)
	if l := f.List(); len(l) != 1 || l[0].RunID != 8 {
		t.Fatalf("list = %+v", l)
	}
}
```

Append to `backend/internal/fleet/http_test.go`:

```go
func TestEnd(t *testing.T) {
	f, url, cart := setup(t)
	if err := f.End(3); err != nil {
		t.Fatalf("end of nothing: %v", err)
	}
	w := linkWorker(t, f, url, 1)
	v, _ := f.Watch(cart)
	expect(t, w, wire.Watch)
	got := make(chan error, 1)
	go func() { got <- f.End(3) }()
	_, p := expect(t, w, wire.Admin)
	if !strings.Contains(string(p), `"Op":"end"`) {
		t.Fatalf("admin = %s", p)
	}
	send(t, w, wire.Answer, 0, []byte(`{}`))
	if err := <-got; err != nil {
		t.Fatal(err)
	}
	send(t, w, wire.Dropped, 3, []byte("You switched cartridge"))
	for range v.C {
	}
	if v.reason != "You switched cartridge" {
		t.Fatalf("reason = %q", v.reason)
	}
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `cd backend && go test -count=1 ./internal/fleet ./internal/worker`
Expected: FAIL to compile (`f.End undefined`).

- [ ] **Step 3: Implement**

Append to `backend/internal/worker/admin.go`:

```go
// End writes a state and ends the Pib's console, dropping its viewers with reason; the next Watch
// boots the cartridge it is given (runs.Switch changed it). Not running: nothing to do.
func (f *Fleet) End(pib int64, reason string) {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return
	}
	c.snapshot()
	c.halt()
	c.smu.Lock() // a state being written finishes; no other starts
	c.smu.Unlock()
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.consoles[pib] == c {
		delete(f.consoles, pib)
	}
	c.mu.Lock()
	for v := range c.viewers {
		v.reason = reason
		c.drop(v)
	}
	c.mu.Unlock()
}
```

In `backend/internal/worker/link.go`, update the `AdminAsk.Op` comment to `// list, restart, snapshots, restore, end` and add to the `switch a.Op` in `admin`:

```go
	case "end":
		f.End(pib, "You switched cartridge")
```

Append to `backend/internal/fleet/admin.go`:

```go
// End ends the Pib's console on its worker (a state is written first), so the next Watch boots the
// cartridge CartOf gives then. Not placed: nothing to do.
func (f *Fleet) End(pib int64) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return nil
	}
	return c.l.ask(pib, worker.AdminAsk{Op: "end"}, nil)
}
```

- [ ] **Step 4: Run the tests**

Run: `cd backend && gofmt -l ./internal && go vet ./internal/fleet ./internal/worker && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./internal/fleet ./internal/worker`
Expected: PASS (worker `TestEnd` skips without ROMs; run it with them at least once).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/worker backend/internal/fleet
git commit -m "fleet, worker: end a Pib's console so a switched cartridge boots

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 5: app wiring and the `pppp3 import-v2` role

**Files:**
- Create: `backend/internal/app/import.go`
- Modify: `backend/internal/app/brain.go` (`runs.Handlers.OnSwitch`)
- Modify: `backend/cmd/pppp3/main.go` (role)

**Interfaces:**
- Consumes: Task 1 `pibs.ImportV2`; Task 3 `Handlers.OnSwitch`; Task 4 `fleet.End`.
- Produces: `func app.ImportV2(ctx context.Context, cfg config.Config, args []string) error`; CLI `pppp3 import-v2 <file.csv|->` (`-` reads stdin).

- [ ] **Step 1: Wire the switch to the console**

In `backend/internal/app/brain.go`, replace `runs:   runs.Handlers{S: runsSvc, PibOf: pibOf},` with:

```go
		runs: runs.Handlers{S: runsSvc, PibOf: pibOf, OnSwitch: func(pib int64) {
			if err := consoles.End(pib); err != nil { // the next Play boots the new cartridge anyway once it parks
				slog.Warn("console not ended after a switch", "pib", pib, "err", err)
			}
		}},
```

- [ ] **Step 2: Write the import role**

`backend/internal/app/import.go`:

```go
package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/postgres"
	"github.com/tomassirio/PPPPv3/backend/migrations"
)

// ImportV2 loads PPPPv2's Trainer Scores ("email,trainer_score" lines) from the file named, or from
// stdin for "-" (kubectl exec -i ... -- /pppp3 import-v2 - < scores.csv).
func ImportV2(ctx context.Context, cfg config.Config, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: pppp3 import-v2 <file.csv|->")
	}
	in := io.Reader(os.Stdin)
	if args[0] != "-" {
		f, err := os.Open(args[0])
		if err != nil {
			return err
		}
		defer f.Close()
		in = f
	}
	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := postgres.Migrate(ctx, db, migrations.FS); err != nil {
		return err
	}
	matched, skipped, err := pibs.New(db).ImportV2(ctx, in)
	if err != nil {
		return err
	}
	slog.Info("v2 trainer scores imported", "matched", matched, "skipped", skipped)
	return nil
}
```

Check the imports against `brain.go` (same `postgres` and `migrations` packages it already uses); adjust the import paths to match them exactly.

- [ ] **Step 3: Add the role to main**

In `backend/cmd/pppp3/main.go`, add to the doc comment `//	pppp3 import-v2 F  load PPPPv2 Trainer Scores ("email,trainer_score" lines; F "-" is stdin)`, change the usage line to `"usage: pppp3 brain|worker|console|import-v2|version"`, and add a case:

```go
	case "import-v2":
		var cfg config.Config
		if cfg, err = config.FromEnv(); err == nil {
			err = app.ImportV2(ctx, cfg, os.Args[2:])
		}
```

- [ ] **Step 4: Build, vet, run the module tests**

Run: `cd backend && gofmt -l . && go vet ./... && go build ./cmd/pppp3 && go test -count=1 ./internal ./internal/runs ./internal/pibs`
Expected: PASS (`./internal` is `arch_test.go`: `runs` imports only `platform`, `pibs`, `carts`).

- [ ] **Step 5: Try the import locally**

With the local stack up (CLAUDE.md "Run locally"), from `backend/` with `.env` loaded:

```bash
printf 'email,trainer_score\nnobody@x.io,10\n' | go run ./cmd/pppp3 import-v2 -
```

Expected: a log line `v2 trainer scores imported matched=0 skipped=2`.

- [ ] **Step 6: Commit**

```bash
git add backend/internal/app backend/cmd/pppp3/main.go
git commit -m "app: end the console after a switch; pppp3 import-v2

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 6: Frontend: cartridge-bound picker, switching, strength

**Files:**
- Create: `frontend/src/lib/sides.ts`, `frontend/src/lib/sides.test.ts`
- Modify: `frontend/src/lib/api.ts` (types, `startRun`, `switchRun`)
- Modify: `frontend/src/routes/start/+page.svelte` (whole script and markup below; keep the existing `<style>`)
- Modify: `frontend/src/routes/+page.svelte` (switch link)

**Interfaces:**
- Consumes: `GET /api/v1/sides` → `Record<Side, {strength: number, open: boolean}>`; `POST /api/v1/run` `{side, game}`; `POST /api/v1/run/switch` `{game, side}`.
- Produces: `sideOf(game: Game, chosen?: Side): Side | undefined`, `gameOpen(game: Game, sides: Record<Side, SideState>): boolean`, `fullText(side: Side): string`; `brain.switchRun(game: Game, side?: Side)`.

- [ ] **Step 1: Write the failing test**

`frontend/src/lib/sides.test.ts`:

```ts
// node --test (npm test): which side a game fights for, and when the picker greys it out.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fullText, gameOpen, sideOf } from './sides.ts';

test('the cartridge decides the side; Emerald takes the choice', () => {
	assert.equal(sideOf('ruby'), 'magma');
	assert.equal(sideOf('ruby', 'aqua'), 'magma');
	assert.equal(sideOf('sapphire'), 'aqua');
	assert.equal(sideOf('emerald'), undefined);
	assert.equal(sideOf('emerald', 'aqua'), 'aqua');
});

test('a game is open when its side is; Emerald when either is', () => {
	const sides = { magma: { strength: 115, open: false }, aqua: { strength: 100, open: true } };
	assert.equal(gameOpen('ruby', sides), false);
	assert.equal(gameOpen('sapphire', sides), true);
	assert.equal(gameOpen('emerald', sides), true);
	assert.equal(fullText('magma'), 'Magma is full: play Sapphire, or Emerald as Aqua');
});
```

- [ ] **Step 2: Run it to see it fail**

Run: `cd frontend && npm test`
Expected: FAIL: `Cannot find module './sides.ts'`.

- [ ] **Step 3: Implement**

`frontend/src/lib/sides.ts`:

```ts
import type { Game, Side, SideState } from './api.ts';

/** Ruby always fights for Magma, Sapphire for Aqua; Emerald for the side its player picks. */
export const sideOf = (game: Game, chosen?: Side): Side | undefined =>
	game === 'ruby' ? 'magma' : game === 'sapphire' ? 'aqua' : chosen;

/** Whether a new Pib can start game: its side is open (Emerald: either side is). */
export const gameOpen = (game: Game, sides: Record<Side, SideState>): boolean => {
	const s = sideOf(game);
	return s ? sides[s].open : sides.magma.open || sides.aqua.open;
};

/** What a closed side's game says instead (same text as the brain's 409). */
export const fullText = (s: Side) =>
	s === 'magma' ? 'Magma is full: play Sapphire, or Emerald as Aqua' : 'Aqua is full: play Ruby, or Emerald as Magma';
```

In `frontend/src/lib/api.ts`:

```ts
export type Pib = { id: number; email: string; name: string; role: 'pib' | 'admin'; defectedAt?: string };
export type Run = { id: number; game: Game; side: Side; active: boolean; startedAt: string };
export type SideState = { strength: number; open: boolean };
```

```ts
export const startRun = (side: Side | undefined, game: Game) => api<Run>('POST', '/api/v1/run', { side: side ?? '', game });
/** Makes the Pib's run of game active (side only for Emerald); 409 explains a refused side change. */
export const switchRun = (game: Game, side?: Side) => api<Run>('POST', '/api/v1/run/switch', { game, side: side ?? '' });
```

Replace the `<script>` and `<main>` of `frontend/src/routes/start/+page.svelte` (keep `<style>`):

```svelte
<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import type { Game, Side } from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import { fullText, gameOpen, sideOf } from '#lib/sides.ts';

	const choices = Promise.all([brain.sides(), brain.games(), brain.run()]);
	let game = $state<Game>();
	let chosen = $state<Side>();
	let error = $state('');
	const side = $derived(game ? sideOf(game, chosen) : undefined);

	async function go(switching: boolean) {
		if (!game || !side) return;
		try {
			await (switching ? brain.switchRun(game, side) : brain.startRun(side, game));
			await goto('/');
		} catch (e) {
			error = (e as Error).message;
		}
	}
</script>

<main>
	{#await choices then [sides, games, run]}
		<h1>{run ? 'Switch game or side' : 'Pick your game'}</h1>
		{#if run}
			<p class="muted">
				You play {gameName[run.game]} for {sideName[run.side]}. Another game on the same side is free; changing
				side is allowed once every 4 weeks, only to the weaker side, and makes you a Defector.
			</p>
		{:else}
			<p class="muted">Ruby fights for Magma, Sapphire for Aqua. Emerald lets you choose.</p>
		{/if}

		{#if games.length === 0}
			<p class="muted">No cartridges yet: ask an admin.</p>
		{:else}
			<div class="row">
				{#each games as g (g)}
					{@const s = sideOf(g)}
					{@const open = !!run || gameOpen(g, sides)}
					<button class={s} class:picked={game === g} disabled={!open} onclick={() => (game = g)}>
						{gameName[g]}
						<small>{s ? (open ? sideName[s] : fullText(s)) : 'Pick your side'}</small>
					</button>
				{/each}
			</div>
		{/if}

		{#if game === 'emerald'}
			<h2>Side</h2>
			<div class="row">
				{#each ['magma', 'aqua'] as const as s (s)}
					{@const open = !!run || sides[s].open}
					<button class={s} class:picked={chosen === s} disabled={!open} onclick={() => (chosen = s)}>
						{sideName[s]}
						<small>{open ? `Strength ${Math.round(sides[s].strength)}` : 'Full for now'}</small>
					</button>
				{/each}
			</div>
		{/if}

		<p><button disabled={!side} onclick={() => go(!!run)}>{run ? 'Switch' : 'Start'}</button></p>
	{:catch e}
		<p class="down">{e.message}</p>
	{/await}
	{#if error}<p class="down">{error}</p>{/if}
	<p><a href="/">Back</a></p>
</main>
```

In `frontend/src/routes/+page.svelte`, after `<p><a class="button" href="/play">Play</a></p>` add:

```svelte
					<p><a href="/start">Switch game or side</a></p>
```

- [ ] **Step 4: Check and test**

Run: `cd frontend && npm run check && npm test`
Expected: `svelte-check found 0 errors`, all tests pass.

- [ ] **Step 5: Try it locally**

With the local stack (CLAUDE.md "Run locally"; dev sign-in or Google on `http://127.0.0.1:5173`): a new Pib sees Ruby/Sapphire/Emerald, Emerald shows the side buttons, starting works; on `/start` again, switching to another game on the same side works and Play boots that cartridge; switching side to the equal side shows "you can only switch to the weaker side".

- [ ] **Step 6: Commit**

```bash
git add frontend/src
git commit -m "frontend: cartridge-bound picker, switching, team strength

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 7: Docs and the v2 export

**Files:**
- Modify: `docs/architecture.md` (`runs` and `fleet` rows)
- Modify: `CLAUDE.md` (one line under Deploy)

- [ ] **Step 1: Update the module table**

In `docs/architecture.md`, change the `runs` row's "Owns" to: `A Pib's runs (one per game, one active): side from the cartridge, strength guard, switching`. Append to the `fleet` row's "Owns": `, ending a console after a switch`.

- [ ] **Step 2: Note the one-time v2 import in CLAUDE.md**

Under `## Deploy`, add:

```
v2 Trainer Scores (team strength), once: export `email,score` from v2's Redis (`pibs:trainer:<email>`
hashes, field `score`) and pipe it to `kubectl --context turing -n ppppv3 exec -i ppppv3-brain-0 -- /pppp3 import-v2 - < scores.csv`.
```

Check the binary path inside the image (`backend/Dockerfile` `ENTRYPOINT`) and use it in that line.

- [ ] **Step 3: Full verification**

Run: `cd backend && gofmt -l . && go vet ./... && go test -count=1 ./internal ./internal/runs ./internal/pibs ./internal/fleet ./internal/auth` then `cd frontend && npm run check && npm test`.
Expected: all PASS. (Leave the other packages to CI: full local runs have hung Docker Desktop.)

- [ ] **Step 4: Commit**

```bash
git add docs/architecture.md CLAUDE.md
git commit -m "docs: runs per game and switching; the v2 score import

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```
