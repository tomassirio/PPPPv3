# Foundation F2: Cartridges and runs — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** An admin uploads Ruby, Sapphire or Emerald ROMs; a known revision is stored, an unknown
one refused with its sha1; a Pib picks a side (guarded) and a game, which starts their run.

**Architecture:** Module `carts` owns ROM files, the table of supported revisions and the patch
pipeline (IPS and checked byte patches, applied in memory on load). Module `runs` owns a Pib's run:
side, cartridge and the side guard, taken under an advisory lock. `app` mounts both; `runs` gets the
current Pib through a function, so it never imports `auth`.

**Tech Stack:** Go 1.26 stdlib (`crypto/sha1`, `os`), pgx v5; SvelteKit 3.

Spec: `docs/superpowers/specs/2026-12-07-foundation-design.md` (Gen 3 reader → Supported cartridges,
ROM patch pipeline, Data). Previous: F1 (accounts).

## Global Constraints

- Everything in F1's Global Constraints still holds (module rules, lower-case emails, public errors
  carry no internal detail).
- ROMs are stored at `<PPPP_DATA_DIR>/roms/<sha1>.gba`, written to a temporary file and renamed. They
  are never served to browsers and never committed.
- Supported revisions are identified by ROM sha1 only. An unknown sha1 is refused with
  `unsupported ROM (sha1 <hex>)`.
- Upload cap 32 MB (a Gen 3 ROM is 16 MB). nginx `client_max_body_size 32m` on `/api/`.
- Side guard (canvas rule, evaluated on the current counts before the pick): a side is closed when
  it leads the other by 2 or more Pibs, or leads by any amount that is more than 15% of all Pibs
  with a run. Picks are serialized with `pg_advisory_xact_lock`.
- One run per Pib (`runs.pib_id UNIQUE`).
- Deviations from the spec, on purpose: no `cartridges.patches` column (the patch set is computed on
  load from the registry), and the registry ships empty (the pipeline is tested with synthetic patches;
  content patches arrive with their features).

## File map

```
backend/migrations/0002_carts.sql, 0003_runs.sql
backend/internal/carts/carts.go        Game, Revision, Known, Cartridge, Service (Upload, List, Games, ForGame, Load)
backend/internal/carts/patch.go        BytePatch, Patch, Patches, Apply, applyIPS
backend/internal/carts/http.go         AdminRoutes, Routes (GET /api/v1/games)
backend/internal/carts/*_test.go
backend/internal/runs/runs.go          Side, Run, Closed, Service (Current, Sides, Start)
backend/internal/runs/http.go          Routes
backend/internal/runs/*_test.go
backend/internal/platform/config/config.go   + DataDir (PPPP_DATA_DIR, default "data")
backend/internal/app/brain.go          wiring
chart/templates/brain.yaml, frontend-config.yaml, values.yaml
frontend/src/lib/api.ts                body support
frontend/src/routes/+page.svelte, start/+page.svelte, admin/+page.svelte
```

---

### Task 1: Patch pipeline

**Files:** Create `backend/internal/carts/patch.go`, `patch_test.go`

**Interfaces — Produces:**
```go
type BytePatch struct { Offset int; Old, New []byte }
type Patch struct { Name, SHA1 string; Bytes []BytePatch; IPS []byte } // SHA1: the source ROM it fits
var Patches []Patch                         // the registry, empty for now
func Apply(rom []byte, p Patch) ([]byte, error) // copy of rom; IPS first, then Bytes
```

- [ ] **Step 1: Failing tests** (`patch_test.go`, package `carts`):

```go
func TestBytePatchChecksOldBytes(t *testing.T) {
	rom := []byte{0, 1, 2, 3}
	out, err := Apply(rom, Patch{Name: "ok", Bytes: []BytePatch{{Offset: 1, Old: []byte{1, 2}, New: []byte{9, 9}}}})
	if err != nil || !bytes.Equal(out, []byte{0, 9, 9, 3}) || rom[1] != 1 {
		t.Fatalf("apply = %v %v (rom %v)", out, err, rom)
	}
	if _, err := Apply(rom, Patch{Name: "wrong", Bytes: []BytePatch{{Offset: 1, Old: []byte{7}, New: []byte{9}}}}); err == nil {
		t.Fatal("patch for another revision applied")
	}
	if _, err := Apply(rom, Patch{Name: "past end", Bytes: []BytePatch{{Offset: 3, Old: []byte{3, 0}, New: []byte{9, 9}}}}); err == nil {
		t.Fatal("patch past the end applied")
	}
}

func TestIPS(t *testing.T) {
	ips := []byte("PATCH")
	ips = append(ips, 0, 0, 1, 0, 2, 0xAA, 0xBB) // offset 1: AA BB
	ips = append(ips, 0, 0, 5, 0, 0, 0, 3, 0xCC) // offset 5: RLE CC x3 (grows the ROM)
	ips = append(ips, []byte("EOF")...)
	out, err := Apply(make([]byte, 6), Patch{Name: "ips", IPS: ips})
	if err != nil || !bytes.Equal(out, []byte{0, 0xAA, 0xBB, 0, 0, 0xCC, 0xCC, 0xCC}) {
		t.Fatalf("ips = %x %v", out, err)
	}
	if _, err := Apply(make([]byte, 6), Patch{Name: "bad", IPS: []byte("NOPE")}); err == nil {
		t.Fatal("bad header accepted")
	}
	if _, err := Apply(make([]byte, 6), Patch{Name: "cut", IPS: []byte("PATCH\x00\x00\x01\x00\x05\xAA")}); err == nil {
		t.Fatal("truncated record accepted")
	}
}
```

- [ ] **Step 2:** `go test ./internal/carts/` → FAIL (undefined).
- [ ] **Step 3: Implement** `patch.go`: `Apply` copies the ROM, runs `applyIPS` when `IPS` is set
  (header `PATCH`; records of 3-byte big-endian offset, 2-byte size, data; size 0 = RLE with 2-byte
  count and 1 value byte; ends at `EOF`; the ROM grows when a record writes past its end; any short
  read is an error naming the patch), then each `BytePatch` (bounds checked; `Old` must equal the
  bytes at `Offset`, else `fmt.Errorf("patch %s: bytes at 0x%X are not what it expects (wrong revision?)")`).
- [ ] **Step 4:** `go test ./internal/carts/` → PASS.
- [ ] **Step 5:** commit `feat(carts): patch pipeline (IPS and checked byte patches)`.

---

### Task 2: Cartridge store

**Files:** Create `backend/migrations/0002_carts.sql`, `backend/internal/carts/carts.go`, `carts_test.go`

**Interfaces — Produces:**
```go
type Game string // GameRuby "ruby", GameSapphire "sapphire", GameEmerald "emerald"
type Revision struct { Game Game; Name string }
var Known map[string]Revision // sha1 hex → revision; see table below
type Cartridge struct { ID int64; Game Game; Revision, SHA1 string; UploadedAt time.Time } // json camelCase
var ErrUnsupported, ErrNotFound error
func New(db *pgxpool.Pool, dataDir string) (*Service, error) // creates <dataDir>/roms, proves it writable
func (*Service) Upload(ctx, rom []byte) (Cartridge, error)  // ErrUnsupported wraps the sha1 in its message
func (*Service) List(ctx) ([]Cartridge, error)              // newest first
func (*Service) Games(ctx) ([]Game, error)                  // games that have a cartridge, in Ruby/Sapphire/Emerald order
func (*Service) ForGame(ctx, g Game) (Cartridge, error)     // newest upload of that game; ErrNotFound
func (*Service) ByID(ctx, id int64) (Cartridge, error)
func (*Service) Load(ctx, id int64) ([]byte, error)         // file → sha1 check → every matching patch
```

`Known` (US English revisions, sha1 from the pret projects' READMEs):

| sha1 | game | revision |
| --- | --- | --- |
| f28b6ffc97847e94a6c21a63cacf633ee5c8df1e | ruby | 1.0 |
| 610b96a9c9a7d03d2bafb655e7560ccff1a6d894 | ruby | 1.1 |
| 5b64eacf892920518db4ec664e62a086dd5f5bc8 | ruby | 1.2 |
| 3ccbbd45f8553c36463f13b938e833f652b793e4 | sapphire | 1.0 |
| 4722efb8cd45772ca32555b98fd3b9719f8e60a9 | sapphire | 1.1 |
| 89b45fb172e6b55d51fc0e61989775187f6fe63c | sapphire | 1.2 |
| f3ae088181bf583e55daf962a92bb46f4f1d07b7 | emerald | 1.0 |

`0002_carts.sql`:
```sql
CREATE TABLE cartridges (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    game        text NOT NULL CHECK (game IN ('ruby', 'sapphire', 'emerald')),
    revision    text NOT NULL,
    sha1        text NOT NULL UNIQUE,
    uploaded_at timestamptz NOT NULL DEFAULT now()
);
```

- [ ] **Step 1: Failing tests** (`carts_test.go`, package `carts`, so a test can add a fake sha1 to `Known`):

```go
func fakeROM(t *testing.T, game Game) []byte {
	rom := []byte("rom of " + string(game) + " " + t.Name())
	sum := sha1.Sum(rom)
	Known[hex.EncodeToString(sum[:])] = Revision{Game: game, Name: "test"}
	return rom
}

func TestUploadKnownAndUnknown(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s, err := New(testkit.Postgres(t), dir)
	if err != nil {
		t.Fatal(err)
	}
	rom := fakeROM(t, GameEmerald)
	c, err := s.Upload(ctx, rom)
	if err != nil || c.Game != GameEmerald {
		t.Fatalf("upload: %+v %v", c, err)
	}
	if again, err := s.Upload(ctx, rom); err != nil || again.ID != c.ID {
		t.Fatalf("re-upload: %+v %v", again, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "roms", c.SHA1+".gba")); !bytes.Equal(b, rom) {
		t.Fatal("file not stored")
	}
	if _, err := s.Upload(ctx, []byte("homebrew")); !errors.Is(err, ErrUnsupported) || !strings.Contains(err.Error(), "sha1") {
		t.Fatalf("unknown rom: %v", err)
	}
	if g, _ := s.Games(ctx); len(g) != 1 || g[0] != GameEmerald {
		t.Fatalf("games = %v", g)
	}
	if _, err := s.ForGame(ctx, GameRuby); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ruby: %v", err)
	}
}

func TestLoadAppliesMatchingPatchesAndChecksFile(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s, _ := New(testkit.Postgres(t), dir)
	rom := fakeROM(t, GameRuby)
	c, _ := s.Upload(ctx, rom)
	Patches = []Patch{
		{Name: "fits", SHA1: c.SHA1, Bytes: []BytePatch{{Offset: 0, Old: rom[:3], New: []byte("ROM")}}},
		{Name: "other rom", SHA1: "0000", Bytes: []BytePatch{{Offset: 0, Old: []byte{1}, New: []byte{2}}}},
	}
	t.Cleanup(func() { Patches = nil })
	out, err := s.Load(ctx, c.ID)
	if err != nil || string(out[:3]) != "ROM" {
		t.Fatalf("load = %q %v", out[:3], err)
	}
	_ = os.WriteFile(filepath.Join(dir, "roms", c.SHA1+".gba"), []byte("tampered"), 0o644)
	if _, err := s.Load(ctx, c.ID); err == nil {
		t.Fatal("tampered file loaded")
	}
}
```

- [ ] **Step 2:** `go test ./internal/carts/` → FAIL.
- [ ] **Step 3: Implement** `carts.go`: `New` does `os.MkdirAll(dir/roms, 0o755)` and writes and
  removes a probe file, returning `fmt.Errorf("data dir %s is not writable: %w")` on failure.
  `Upload`: sha1 → `Known` lookup (else `fmt.Errorf("%w (sha1 %s)", ErrUnsupported, hex)`), write
  `roms/<sha1>.gba` via `os.CreateTemp` in the same dir + `os.Rename`, then
  `INSERT ... ON CONFLICT (sha1) DO UPDATE SET sha1 = EXCLUDED.sha1 RETURNING ...`. `Load`: `ByID`,
  read the file, compare its sha1 with the row (else error), `Apply` each `Patches` entry whose
  `SHA1` equals the cartridge's.
- [ ] **Step 4:** `go test ./internal/carts/` → PASS.
- [ ] **Step 5:** commit `feat(carts): cartridge store with supported revisions`.

---

### Task 3: Cartridge routes

**Files:** Create `backend/internal/carts/http.go`, `http_test.go`

**Interfaces — Produces:**
- `func AdminRoutes(s *Service) http.Handler` — `POST /api/v1/admin/cartridges` (raw body, 32 MB cap):
  201 + cartridge; 422 `{"error":"unsupported ROM (sha1 …)"}`; 413 over the cap.
  `GET /api/v1/admin/cartridges` → list.
- `func Routes(s *Service) http.Handler` — `GET /api/v1/games` → `["ruby", ...]` (mounted behind
  `auth.Required`).

- [ ] **Step 1: Failing test** — upload a `fakeROM` → 201 and the list contains its sha1; upload
  `"homebrew"` → 422 with `sha1` in the body; `GET /api/v1/games` → `["ruby"]`.
- [ ] **Step 2:** FAIL. **Step 3:** implement with `http.MaxBytesReader` (`*http.MaxBytesError` → 413).
- [ ] **Step 4:** PASS. **Step 5:** commit `feat(carts): admin upload and games routes`.

---

### Task 4: Runs and the side guard

**Files:** Create `backend/migrations/0003_runs.sql`, `backend/internal/runs/runs.go`, `runs_test.go`

**Interfaces — Produces:**
```go
type Side string // Magma "magma", Aqua "aqua"
type Run struct { ID, PibID, CartridgeID int64; Game carts.Game; Side Side; StartedAt time.Time } // json camelCase
type SideState struct { Pibs int `json:"pibs"`; Open bool `json:"open"` }
var ErrNoRun, ErrHasRun, ErrSideClosed, ErrNoCartridge, ErrBadChoice error
func Closed(mine, theirs int) bool
func New(db *pgxpool.Pool, c *carts.Service) *Service
func (*Service) Current(ctx, pibID int64) (Run, error)
func (*Service) Sides(ctx) (map[Side]SideState, error)
func (*Service) Start(ctx, pibID int64, side Side, game carts.Game) (Run, error)
```

`0003_runs.sql`:
```sql
CREATE TABLE runs (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pib_id       bigint NOT NULL UNIQUE REFERENCES pibs (id),
    cartridge_id bigint NOT NULL REFERENCES cartridges (id),
    side         text NOT NULL CHECK (side IN ('magma', 'aqua')),
    started_at   timestamptz NOT NULL DEFAULT now()
);
```

- [ ] **Step 1: Failing tests**

```go
func TestClosed(t *testing.T) {
	for _, c := range []struct {
		mine, theirs int
		closed       bool
	}{
		{0, 0, false}, {1, 0, true}, {1, 1, false}, {2, 1, true}, // 1 of 3 = 33%
		{4, 3, false},  // 1 of 7 = 14.3%
		{10, 9, false}, // 5.3%
		{11, 9, true},  // leads by 2
		{0, 5, false},
	} {
		if got := runs.Closed(c.mine, c.theirs); got != c.closed {
			t.Errorf("Closed(%d, %d) = %v", c.mine, c.theirs, got)
		}
	}
}

func TestStartGuardsSideAndOneRun(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	ps := pibs.New(db)
	cs, _ := carts.New(db, t.TempDir())
	// a known revision: insert the row directly (no file needed to start a run)
	_, _ = db.Exec(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ('emerald', '1.0', 'x')")
	s := runs.New(db, cs)
	a, _ := ps.Ensure(ctx, "a@x.io", "a")
	b, _ := ps.Ensure(ctx, "b@x.io", "b")
	if _, err := s.Start(ctx, a.ID, runs.Magma, carts.GameRuby); !errors.Is(err, runs.ErrNoCartridge) {
		t.Fatalf("no ruby cartridge: %v", err)
	}
	if _, err := s.Start(ctx, a.ID, "rocket", carts.GameEmerald); !errors.Is(err, runs.ErrBadChoice) {
		t.Fatalf("bad side: %v", err)
	}
	r, err := s.Start(ctx, a.ID, runs.Magma, carts.GameEmerald)
	if err != nil || r.Side != runs.Magma || r.Game != carts.GameEmerald {
		t.Fatalf("start: %+v %v", r, err)
	}
	if _, err := s.Start(ctx, a.ID, runs.Aqua, carts.GameEmerald); !errors.Is(err, runs.ErrHasRun) {
		t.Fatalf("second run: %v", err)
	}
	if _, err := s.Start(ctx, b.ID, runs.Magma, carts.GameEmerald); !errors.Is(err, runs.ErrSideClosed) {
		t.Fatalf("magma 1-0 should be closed: %v", err)
	}
	sides, _ := s.Sides(ctx)
	if sides[runs.Magma].Open || !sides[runs.Aqua].Open || sides[runs.Magma].Pibs != 1 {
		t.Fatalf("sides = %+v", sides)
	}
	if cur, err := s.Current(ctx, a.ID); err != nil || cur.ID != r.ID {
		t.Fatalf("current: %+v %v", cur, err)
	}
	if _, err := s.Current(ctx, b.ID); !errors.Is(err, runs.ErrNoRun) {
		t.Fatalf("b current: %v", err)
	}
}
```

- [ ] **Step 2:** FAIL. **Step 3: Implement**: `Closed(mine, theirs)`: `lead := mine - theirs;
  return lead >= 2 || (lead > 0 && lead*100 > 15*(mine+theirs))`. `Start` validates side and game
  (`ErrBadChoice`), finds `ForGame` (`carts.ErrNotFound` → `ErrNoCartridge`), then in one
  transaction: `SELECT pg_advisory_xact_lock(<const>)`, count runs per side, `Closed` →
  `ErrSideClosed`, insert (unique violation `23505` → `ErrHasRun`). `Current` joins `cartridges`
  for `Game`.
- [ ] **Step 4:** PASS. **Step 5:** commit `feat(runs): runs with the side guard`.

---

### Task 5: Run routes

**Files:** Create `backend/internal/runs/http.go`, `http_test.go`

**Interfaces — Produces:** `func Routes(s *Service, pibOf func(context.Context) int64) http.Handler`:
`GET /api/v1/run` (200 run | 404), `GET /api/v1/sides` (200 map),
`POST /api/v1/run` with `{"side":"magma","game":"emerald"}` → 201 | 400 bad choice | 409
`{"error":"you already have a run"}` | 409 `{"error":"Team Magma is full for now: pick Aqua"}` |
422 `{"error":"no cartridge for that game yet"}`.

- [ ] **Step 1: Failing test** — via `httptest`, `pibOf` returning a fixed Pib id: POST starts the
  run (201), POST again → 409, GET run → 200 with `"side":"magma"`.
- [ ] **Steps 2–5:** FAIL → implement (`web.Decode`, error switch) → PASS → commit
  `feat(runs): run and sides routes`.

---

### Task 6: Wiring, config, chart

**Files:** Modify `config.go` (+ `DataDir string` from `PPPP_DATA_DIR`, default `data`), `brain.go`,
`chart/templates/brain.yaml`, `chart/templates/frontend-config.yaml`, `chart/values.yaml`,
`.gitignore` (+ `data/`), `.env.example`.

- [ ] **Step 1:** In `RunBrain`: `cartsSvc, err := carts.New(db, cfg.DataDir)`; `runsSvc := runs.New(db, cartsSvc)`;
  mount `mux.Handle("/api/v1/admin/cartridges", a.Admin(carts.AdminRoutes(cartsSvc)))`,
  `mux.Handle("GET /api/v1/games", a.Required(carts.Routes(cartsSvc)))`,
  `rr := a.Required(runs.Routes(runsSvc, func(ctx context.Context) int64 { p, _ := auth.Current(ctx); return p.ID }))`
  on `/api/v1/run` and `GET /api/v1/sides`.
- [ ] **Step 2:** Chart: brain env `PPPP_DATA_DIR=/data`; volume from
  `.Values.brain.data.existingClaim` (`ppppv3-data-pvc`, subPath `data`) when set, else `emptyDir`;
  `values-local.yaml` leaves it unset. nginx: `client_max_body_size 32m;` in the `/api|ws` location.
- [ ] **Step 3:** `go vet ./... && go test -count=1 ./... && helm lint chart` → all pass.
- [ ] **Step 4:** commit `feat: wire cartridges and runs into the brain and chart`.

---

### Task 7: Frontend

**Files:** Modify `frontend/src/lib/api.ts` (`api(method, path, body?)`: a `File`/`Blob` is sent raw,
anything else as JSON), `+page.svelte`, `admin/+page.svelte`; Create `start/+page.svelte`.

- [ ] **Step 1:** Home, signed in: `GET /api/v1/run`; no run → a "Pick your side" link to `/start`;
  a run → "Team Magma · Emerald" (side in its colour) and "Your Game Boy arrives with the consoles."
- [ ] **Step 2:** `/start`: `GET /api/v1/sides` and `/api/v1/games`; two side buttons (Magma, Aqua) with
  their Pib counts, a closed one disabled with "Full for now"; game buttons for available games only
  (none → "No cartridges yet: ask an admin"); Start → `POST /api/v1/run` → home; errors shown in line.
- [ ] **Step 3:** `/admin`: a Cartridges section: list (game, revision, short sha1) and an
  `<input type="file" accept=".gba">` that uploads on change and shows the server's error.
- [ ] **Step 4:** `npm run check && npm run build` → 0 errors. Local run (CLAUDE.md): sign in, upload
  a ROM in `/admin`, pick a side and game, see the run on the home page.
- [ ] **Step 5:** commit `feat(frontend): side and game pick, cartridge upload`; push; PR.

## Manual steps for the owner

1. Create `/volume1/PPPPv3` on the NAS before deploying F2 (the brain now mounts it and refuses to
   start if it cannot write there).
2. Upload the ROMs you own from `/admin`; an unknown revision is refused with its sha1, to add to `Known`.
