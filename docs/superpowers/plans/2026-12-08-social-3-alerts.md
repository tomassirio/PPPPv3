# Social 3: Alerts and Email Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A bell on every page with the Pib's alerts (DMs, mentions, "Aqua took Route 104", reactions to their stain), pushed live, and an opt-in email digest of unread alerts through Brevo.

**Architecture:** A new `alerts` module stores alerts in Postgres with a read mark, pushes each one on
`/ws/live` (`{"t":"alert",...}`) through `live.Hub.Send`, serves the bell API, and runs a one-minute
loop that mails a digest (stdlib `net/smtp`, STARTTLS, PLAIN auth) to opted-in Pibs and an hourly
prune. `turf` gains an `OnFlip` hook called after a tick commits; `app` turns each flip into one alert
per Pib of the side that held the zone (`runs.OnSide`). Plan 2's chat reaches the bell through a hook
`app` wires (`mentionAlerts`). The frontend gets the bell (a nav slot with a badge and a top-bar
icon on phones), a two-bubble stack, an `/alerts` page and a `/settings` page with the email toggle.

**Tech Stack:** Go 1.26 (stdlib `net/smtp`, `crypto/tls`, `mime/quotedprintable`; pgx; testcontainers via
`internal/testkit`; promauto), SvelteKit 3 / Svelte 5 runes (TS, `node --test`), Helm.

Spec: `docs/superpowers/specs/2026-12-08-social-design.md` (plan 3 of its "Plans" section: "alerts, the
bell, `turf.OnFlip`, `runs.OnSide`, the Brevo mailer and its start check, the digest, Settings
toggle"). Built on `feat/social-live` (plan 1: `platform/live`, `/ws/live`, `live.svelte.ts`).

## Global Constraints

- Lazy rules (CLAUDE.md): "stdlib before a dependency, no interface with one implementation, no config before it varies. Deliberate shortcuts carry a `ponytail:` comment naming the ceiling."
- Module rules: `docs/architecture.md`, enforced by `backend/internal/arch_test.go`. Spec: "`alerts` (new) | alerts, the bell API, the mailer and the digest | `platform`, `pibs`".
- "Storage: lose it and it hurts → Postgres. Rebuildable → Redis." Alerts are Postgres.
- "Never commit ROMs, saves or secrets. Secrets live in turing-pi-server (sops)." The mail password is never printed, logged or committed: "**Password:** env `PPPP_MAIL_PASSWORD` (a Brevo SMTP key), in `ppppv3-backend-env`. The user adds it to turing-pi-server's sops; Claude never handles it."
- "Chart workloads are StatefulSets, never Deployments." "Phones: page height from `100dvh`/`100svh` in CSS, never measured in JS."
- Alert kinds and recipients: "`dm` | the receiver | "ANA: rematch at 9?"", "`mention` | each Pib the mention reaches | "CAMI mentioned you in Team"", "`flip` | every Pib whose active run is on the side that held the zone | "Aqua took Route 104"", "`stain` | the stain's owner, first reaction per Pib | "LU reacted 😢 where you blacked out"".
- "Stored in Postgres with `read_at`; the bell shows the unread count, the list marks all read up to an id. Pushed live; the site shows the same two-bubble stack as the edge bubbles (canvas)."
- "`turf` gains an `OnFlip(zone, from, to)` hook called after its transaction commits, for every zone whose holder was a side and is now another side or nobody. `app` asks `runs.OnSide(from)` for the Pibs and adds one alert each. Not narrowed to Pibs who earned points there."
- "Retention: `PPPP_ALERTS_RETENTION` (30 d), same hourly job."
- "**Relay:** Brevo, `smtp-relay.brevo.com:587`, STARTTLS required, `net/smtp` with `PlainAuth`. The login is the Brevo account v2 uses (`a39a49001@smtp-brevo.com`, not a secret, in `values.yaml`). From `PPPPv3 <pppp-v3@tomassir.io>`."
- "**Off:** `PPPP_MAIL_ENABLED=false` logs each mail instead of sending (local runs, tests, `values-local.yaml`)."
- "**Start check:** with mail on, the brain dials, STARTTLS, authenticates and quits (10 s deadline on the connection, since `net/smtp` has none). It logs `SMTP host:port as user: connected`, or a clear error ("for Brevo the password is an SMTP key, not the account password"); an empty password logs a warning. Start-up never stops for mail."
- "**Digest:** `pibs.email_alerts` (off by default, a toggle in Settings). Every minute, for each opted-in Pib with unread alerts older than 5 minutes that no email carried yet, and no email in the last `PPPP_MAIL_EVERY` (1 h), send one plain-text email listing them (DM text cut to 140 runes) with a link to `PPPP_PUBLIC_URL`, then stamp `alerts.emailed_at`. Reading the alert within 5 minutes means no email. CR/LF stripped from anything in headers. A failure is logged and retried next minute; `pppp_emails_total{result}`."
- Settings table: `PPPP_ALERTS_RETENTION` 720h; `PPPP_MAIL_ENABLED` "false in Go and `values-local.yaml`; true in `values.yaml`"; `PPPP_MAIL_HOST`, `PPPP_MAIL_PORT` "`smtp-relay.brevo.com`, 587"; `PPPP_MAIL_USERNAME` "`a39a49001@smtp-brevo.com`"; `PPPP_MAIL_FROM` "`PPPPv3 <pppp-v3@tomassir.io>`"; `PPPP_MAIL_EVERY` 1h; all ConfigMap (`brain.settings`) but `PPPP_MAIL_PASSWORD` (Secret). "Durations use Go's `time.ParseDuration`. Links in mail use the existing `PPPP_PUBLIC_URL`."
- HTTP: "`GET /api/v1/alerts?before=` newest first, with unread count", "`POST /api/v1/alerts/read` {upTo}", "`PUT /api/v1/me/email-alerts` {on}". Live: "`alert` | id, kind, text, ref, at".
- Data: "`pibs.email_alerts` | bool, default false"; "`alerts` | id, pib, kind (`dm`/`mention`/`flip`/`stain`), text, ref (message id, zone or stain id), at, read_at, emailed_at". "one migration per plan, numbers at merge".
- Errors: "Mail relay down or refusing | logged, retried next minute, metric; the bell is unaffected".
- Testing: "**alerts:** add/read/unread count; digest picks only opted-in, unread, older than 5 min, once per window (fake clock, fake sender); mail off logs only." "**turf:** `OnFlip` fires once per lost zone, not on a re-run tick; `runs.OnSide`."
- Parallel plans: plans 2 (chat), 4 (notes) and 5 (stains, footprints) are built at the same time. Stay inside plan 3. In shared files (`app/routes.go`, `app/brain.go`, the migration, `arch_test.go`, `chart/values.yaml`, `config.go`, `api.ts`, `live.svelte.ts`, `+layout.svelte`) add only this plan's rows; merge conflicts there are expected and trivial.

## Decisions this plan makes (spec gaps)

- **Hooks, exact signatures.**
  - Produced by `turf` (Task 3): `turf.Service.OnFlip func(ctx context.Context, z gen3.Zone, from, to runs.Side)`. It takes a context (app writes alerts) and the `gen3.Zone` (its `Name` makes the text, its `ID` the ref).
  - Produced by `runs` (Task 2): `func (s *runs.Service) OnSide(ctx context.Context, side runs.Side) ([]int64, error)`, Pib ids sorted.
  - Produced by `alerts` for plan 5 and app (Task 7): `func (s *alerts.Service) Add(ctx context.Context, pib int64, kind alerts.Kind, text, ref string) (alerts.Alert, error)` with `alerts.DM`, `alerts.Mention`, `alerts.Flip`, `alerts.Stain`. Plan 5 calls `alertsSvc.Add(ctx, owner, alerts.Stain, "LU reacted 😢 where you blacked out", stainID)` in `app`.
  - Consumed from plan 2 (Task 11, after plan 2 merges): `chat.Service.OnMention func(to int64, from, ch, text string, id int64)`: called once per Pib a DM or mention reaches, after the line is stored; `from` is the sender's handle as shown (`ANA`), `ch` is `dm`, `team`, `all` or `say`, `text` the line, `id` the message id. `app.mentionAlerts` (Task 9) is that function; it makes "ANA: rematch at 9?" for `dm` and "ANA mentioned you in Team|Everyone|Nearby" otherwise. Until plan 2 merges it is unused and nothing calls it.
- **A flip to nobody** reads "Magma lost Route 104". The spec's "Route 104 is contested" is not a holder change (contested is the 45–55% view of a held zone), so it gets no alert.
- **`hello` is not touched.** The unread count comes from `GET /api/v1/alerts`, which the frontend calls on every `hello` (first connect and each reconnect). Same effect, and no conflict with plans 2 and 5, who both edit `app/live.go`'s `hello`.
- **The bell is a page,** `/alerts`, reached from a nav slot with a badge (rail and phone drawer) and a bell icon in the phone top bar; opening it marks everything read up to the newest id. No dropdown to position on two layouts.
- **Bubbles:** the two-bubble stack (8 s, newest on top) shows on every page, except DMs and mentions on `/play`, where plan 2's edge bubbles already show them.
- **`/settings` is created here** with its nav slot and the email section. Plans 2 (handle) and 5 (Go dark) add their sections to it; whichever merges after this rebases onto the page.
- **`/api/v1/me` carries `emailAlerts`** (a `pibs.Pib` field), so Settings needs no extra GET. `alerts` asks `pibs.Mailable` for the opted-in addresses instead of reading `pibs`' table (architecture: "never query its tables").
- **"No email in the last hour"** is `max(alerts.emailed_at)` per Pib: no extra column.
- **Every line is cut to 140 runes** in the mail (only DMs get that long), each line `- <text>`; subject `PPPPv3: N unread alert(s)`; body links to `<PPPP_PUBLIC_URL>/alerts` and `/settings` (turning it off is the signed-in toggle; no unsubscribe token: Pibs are signed-in Google accounts).
- **Start check in a goroutine** so a slow relay never delays start; an empty password warns and skips the dial.
- **`PPPP_ALERTS_RETENTION=0` keeps alerts forever,** as chat's retention.
- **Mail off** logs `to`, `subject` and `body` at info and counts nothing as failed.
- ponytail: reading alerts in one tab does not clear the badge in the Pib's other tabs until their next `hello`; push a `read` message if anyone notices.
- **Config:** `duration(key, fallback)` in `platform/config` reads Go durations. Other social plans may add the same helper; at merge keep one.
- **Migration** `0007_alerts.sql` is the next free number today (`0006_turf.sql` is the last); at merge rename it to the next free number if another plan took 0007.

## Waves

Tasks in one wave touch disjoint files and can run in parallel; a wave starts when the previous one
is merged into the branch.

| Wave | Tasks | Needs |
| --- | --- | --- |
| 1 | 1 (migration, pibs opt-in), 2 (`runs.OnSide`), 3 (`turf.OnFlip`), 4 (mailer), 5 (config, chart), 6 (frontend logic, api) | nothing |
| 2 | 7 (alerts service, digest, HTTP), 8 (frontend bell, bubbles, pages) | 7: Tasks 1, 4. 8: Task 6 |
| 3 | 9 (app wiring, routes, docs) | 2, 3, 5, 7 |
| 4 | 10 (whole check, manual run, PR) | all above |
| after plan 2 merges | 11 (wire `chat.OnMention`) | 9 and plan 2 |

Files per task (no two tasks of a wave share one): 1 `migrations/0007_alerts.sql`, `pibs/pibs*.go`;
2 `runs/runs*.go`; 3 `turf/turf.go`, `turf/tick.go`, `turf/turf_test.go`; 4 `alerts/mail*.go`;
5 `platform/config/*`, `chart/values*.yaml`, `.env.example`; 6 `frontend/src/lib/alerts*.ts`, `api.ts`;
7 `alerts/alerts*.go`, `alerts/http.go`, `internal/arch_test.go`; 8 `frontend/src/lib/live.svelte.ts`,
`icons.ts`, `AlertBubbles.svelte`, `routes/+layout.svelte`, `routes/alerts/*`, `routes/settings/*`;
9 `app/alerts*.go`, `app/brain.go`, `app/routes.go`, `docs/architecture.md`; 11 `app/brain.go`.

## File Structure

Backend (`backend/`):

- `migrations/0007_alerts.sql` (create): `pibs.email_alerts`, table `alerts`.
- `internal/pibs/pibs.go` (modify): `Pib.EmailAlerts`, `SetEmailAlerts`, `Mailable`.
- `internal/runs/runs.go` (modify): `OnSide`.
- `internal/turf/turf.go`, `internal/turf/tick.go` (modify): `OnFlip`, the flips a tick collects.
- `internal/alerts/mail.go` (create): `Mailer` (`Check`, `LogCheck`, `Send`), `message`.
- `internal/alerts/alerts.go` (create): `Kind`, `Alert`, `Page`, `Service` (`New`, `Add`, `List`, `Read`, `Prune`, `Digest`, `Loop`), `pppp_emails_total`.
- `internal/alerts/http.go` (create): `Handlers` (`List`, `Read`, `EmailAlerts`).
- `internal/platform/config/config.go` (modify): the mail and alerts settings, `duration`.
- `internal/app/alerts.go` (create): `flipText`, `flipAlerts`, `mentionText`, `mentionAlerts`.
- `internal/app/brain.go`, `internal/app/routes.go` (modify): wiring, three routes.
- `internal/arch_test.go` (modify): the `alerts` row.

Frontend (`frontend/src/`):

- `lib/alerts.ts` (create): `badge`, `stack`, `bubblesOn`, `ago`. Pure, tested.
- `lib/api.ts` (modify): `Alert`, `Alerts`, `Pib.emailAlerts`; `alerts`, `readAlerts`, `setEmailAlerts`.
- `lib/live.svelte.ts` (modify): `unread`, `bubbles`, the `alert` message.
- `lib/AlertBubbles.svelte` (create): the two-bubble stack.
- `lib/icons.ts` (modify): `bell`, `settings`.
- `routes/+layout.svelte` (modify): Alerts and Settings slots, the badge, the phone bell, the bubbles.
- `routes/alerts/+page.svelte`, `routes/settings/+page.svelte` (create).

Chart and repo: `chart/values.yaml`, `chart/values-local.yaml`, `.env.example` (modify). Docs: `docs/architecture.md` (modify).

---

### Task 1: Migration and the email opt-in in pibs

**Files:**
- Create: `backend/migrations/0007_alerts.sql`
- Modify: `backend/internal/pibs/pibs.go` (`Pib`, `cols`, `scan`; two methods after `Seen`)
- Test: `backend/internal/pibs/pibs_test.go`

**Interfaces:**
- Consumes: nothing new.
- Produces: column `pibs.email_alerts`, table `alerts` (used by Task 7); `pibs.Pib.EmailAlerts bool` (JSON `emailAlerts`); `func (s *pibs.Service) SetEmailAlerts(ctx context.Context, id int64, on bool) error` (`pibs.ErrNotFound` for no such Pib); `func (s *pibs.Service) Mailable(ctx context.Context) (map[int64]string, error)` (id → email of every Pib with email alerts on).

- [ ] **Step 1: Write the failing test**

Append to `backend/internal/pibs/pibs_test.go`:

```go
func TestEmailAlerts(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "A")
	b, _ := s.Ensure(ctx, "b@x.io", "B")
	if a.EmailAlerts {
		t.Fatal("email alerts on by default")
	}
	if err := s.SetEmailAlerts(ctx, a.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := s.SetEmailAlerts(ctx, 999, true); !errors.Is(err, pibs.ErrNotFound) {
		t.Fatalf("unknown pib: %v", err)
	}
	if p, _ := s.ByID(ctx, a.ID); !p.EmailAlerts {
		t.Fatal("not stored")
	}
	m, err := s.Mailable(ctx)
	if err != nil || len(m) != 1 || m[a.ID] != "a@x.io" {
		t.Fatalf("mailable = %v %v", m, err)
	}
	if err := s.SetEmailAlerts(ctx, a.ID, false); err != nil {
		t.Fatal(err)
	}
	if m, _ := s.Mailable(ctx); len(m) != 0 {
		t.Fatalf("after off: %v (b %d never opted in)", m, b.ID)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/pibs -run EmailAlerts`
Expected: FAIL to build: `a.EmailAlerts undefined` and `s.SetEmailAlerts undefined`.

- [ ] **Step 3: Write the migration**

`backend/migrations/0007_alerts.sql` (the next free number today; renumber at merge if another social plan took 0007):

```sql
-- Social plan 3: the alerts bell and its email digest.
-- Email alerts are opt-in per Pib (Settings).
ALTER TABLE pibs ADD COLUMN email_alerts boolean NOT NULL DEFAULT false;

-- One row per alert a Pib gets: a DM, a mention, a zone their side lost, a reaction to their stain.
-- ref: the message id, zone id or stain id. emailed_at: the digest that carried it.
CREATE TABLE alerts (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pib        bigint NOT NULL REFERENCES pibs (id) ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('dm', 'mention', 'flip', 'stain')),
    text       text NOT NULL,
    ref        text NOT NULL DEFAULT '',
    at         timestamptz NOT NULL,
    read_at    timestamptz,
    emailed_at timestamptz
);
CREATE INDEX alerts_pib ON alerts (pib, id);
CREATE INDEX alerts_at ON alerts (at);
-- The digest's candidates: unread and not mailed yet.
CREATE INDEX alerts_unmailed ON alerts (pib, id) WHERE read_at IS NULL AND emailed_at IS NULL;
```

- [ ] **Step 4: Add the opt-in to pibs**

In `backend/internal/pibs/pibs.go`, replace the `Pib` struct with:

```go
type Pib struct {
	ID          int64      `json:"id"`
	Email       string     `json:"email"`
	Name        string     `json:"name"`
	Role        Role       `json:"role"`
	DefectedAt  *time.Time `json:"defectedAt,omitempty"` // last side switch: the Defector tag
	EmailAlerts bool       `json:"emailAlerts"`          // a digest of unread alerts by email (Settings)
}
```

Replace `cols` and the `Scan` line in `scan`:

```go
const cols = "id, email, name, role, defected_at, email_alerts"
```

```go
	err := row.Scan(&p.ID, &p.Email, &p.Name, &p.Role, &p.DefectedAt, &p.EmailAlerts)
```

After `func (s *Service) Seen(...)`, add:

```go
// SetEmailAlerts turns the Pib's email digest of unread alerts on or off.
func (s *Service) SetEmailAlerts(ctx context.Context, id int64, on bool) error {
	tag, err := s.db.Exec(ctx, "UPDATE pibs SET email_alerts = $2 WHERE id = $1", id, on)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// Mailable gives the email of every Pib with email alerts on, by id.
func (s *Service) Mailable(ctx context.Context) (map[int64]string, error) {
	rows, err := s.db.Query(ctx, "SELECT id, email FROM pibs WHERE email_alerts")
	if err != nil {
		return nil, err
	}
	out := map[int64]string{}
	var id int64
	var email string
	_, err = pgx.ForEachRow(rows, []any{&id, &email}, func() error { out[id] = email; return nil })
	return out, err
}
```

- [ ] **Step 5: Run the package's tests**

Run: `cd backend && gofmt -l ./internal/pibs && go test -count=1 ./internal/pibs`
Expected: no gofmt output; `ok` (Docker must run for testcontainers).

- [ ] **Step 6: Commit**

```bash
git add backend/migrations/0007_alerts.sql backend/internal/pibs/pibs.go backend/internal/pibs/pibs_test.go
git commit -m "pibs: email alerts opt-in; migration for alerts"
```

---

### Task 2: `runs.OnSide`

**Files:**
- Modify: `backend/internal/runs/runs.go` (after `ByID`)
- Test: `backend/internal/runs/runs_test.go`

**Interfaces:**
- Consumes: nothing new.
- Produces: `func (s *runs.Service) OnSide(ctx context.Context, side runs.Side) ([]int64, error)`: the ids of the Pibs whose active run is on `side`, ascending.

- [ ] **Step 1: Write the failing test**

Append to `backend/internal/runs/runs_test.go`:

```go
func TestOnSide(t *testing.T) {
	ctx := context.Background()
	s, ps, _ := newService(t, "ruby", "sapphire", "emerald")
	strength := fixed(s, 100, 100)
	a, _ := ps.Ensure(ctx, "a@x.io", "a")
	b, _ := ps.Ensure(ctx, "b@x.io", "b")
	c, _ := ps.Ensure(ctx, "c@x.io", "c")
	for _, st := range []struct {
		pib  int64
		side runs.Side
		game carts.Game
	}{{a.ID, "", carts.GameRuby}, {b.ID, "", carts.GameSapphire}, {c.ID, runs.Magma, carts.GameEmerald}} {
		if _, err := s.Start(ctx, st.pib, st.side, st.game); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := s.OnSide(ctx, runs.Magma); err != nil || len(got) != 2 || got[0] != a.ID || got[1] != c.ID {
		t.Fatalf("magma = %v %v", got, err)
	}
	// Only the active run counts: a switches to Sapphire (Aqua is weaker) and fights for Aqua now.
	strength[runs.Aqua] = 90
	if _, err := s.Switch(ctx, a.ID, carts.GameSapphire, ""); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.OnSide(ctx, runs.Magma); len(got) != 1 || got[0] != c.ID {
		t.Fatalf("magma after the switch = %v", got)
	}
	if got, _ := s.OnSide(ctx, runs.Aqua); len(got) != 2 || got[0] != a.ID || got[1] != b.ID {
		t.Fatalf("aqua = %v", got)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/runs -run OnSide`
Expected: FAIL to build: `s.OnSide undefined`.

- [ ] **Step 3: Write `OnSide`**

In `backend/internal/runs/runs.go`, after `func (s *Service) ByID(...)`:

```go
// OnSide is the Pibs whose active run fights for side, by id.
func (s *Service) OnSide(ctx context.Context, side Side) ([]int64, error) {
	rows, err := s.db.Query(ctx, "SELECT pib_id FROM runs WHERE active AND side = $1 ORDER BY pib_id", side)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}
```

- [ ] **Step 4: Run the package's tests**

Run: `cd backend && go test -count=1 ./internal/runs`
Expected: `ok`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/runs/runs.go backend/internal/runs/runs_test.go
git commit -m "runs: OnSide, the Pibs fighting for a side"
```

---

### Task 3: `turf.OnFlip`

**Files:**
- Modify: `backend/internal/turf/turf.go` (`Service`, after `OnLooks`)
- Modify: `backend/internal/turf/tick.go` (`tick`)
- Test: `backend/internal/turf/turf_test.go` (import `"slices"`; `TestFlip`)

**Interfaces:**
- Consumes: nothing new.
- Produces: `turf.Service.OnFlip func(ctx context.Context, z gen3.Zone, from, to runs.Side)`: called after a tick's transaction commits, once per zone whose holder was `from` (a side) and is now `to` (the other side, or `""` for nobody). Not called when the tick had already run.

- [ ] **Step 1: Write the failing test**

In `backend/internal/turf/turf_test.go`, add `"slices"` to the imports (after `"net/http/httptest"`) and append:

```go
func TestFlip(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	pa, ra := player(t, db, "tuvi", runs.Aqua)
	// Monday's tick, as if it ran: Magma held Route 101 and Route 102 (no points left), Aqua Route 103.
	mon, tue := ams(2026, 11, 30, 21, 0), ams(2026, 12, 1, 21, 0)
	if _, err := db.Exec(ctx, "INSERT INTO ticks (at) VALUES ($1)", mon); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO zone_days (zone, tick, magma, aqua, holder) VALUES
		('route-101', $1, 10, 0, 'magma'), ('route-102', $1, 0, 0, 'magma'), ('route-103', $1, 0, 5, 'aqua')`, mon); err != nil {
		t.Fatal(err)
	}
	add(t, db, pa, ra, runs.Aqua, "route-101", 20, tue.Add(-time.Hour))

	var got []string
	s.OnFlip = func(ctx context.Context, z gen3.Zone, from, to runs.Side) {
		var n int // called after the commit: the tick's rows are there
		if err := db.QueryRow(ctx, "SELECT count(*) FROM zone_days WHERE tick = $1", tue).Scan(&n); err != nil || n == 0 {
			t.Errorf("OnFlip before the commit: %d rows, %v", n, err)
		}
		got = append(got, fmt.Sprintf("%s %s>%s", z.Name, from, to))
	}
	run := func(now time.Time) {
		t.Helper()
		s.Now = func() time.Time { return now }
		if err := s.RunDue(ctx); err != nil {
			t.Fatal(err)
		}
	}
	run(tue.Add(time.Minute))
	slices.Sort(got)
	if want := []string{"Route 101 magma>aqua", "Route 102 magma>"}; !slices.Equal(got, want) {
		t.Fatalf("flips = %q, want %q", got, want)
	}
	run(tue.Add(2 * time.Minute)) // the tick does not run again, nothing flips again
	if len(got) != 2 {
		t.Fatalf("flips after a re-run = %q", got)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/turf -run Flip`
Expected: FAIL to build: `s.OnFlip undefined`.

- [ ] **Step 3: Add the hook**

In `backend/internal/turf/turf.go`, after the `OnLooks func(looks map[string]string)` field:

```go
	// OnFlip, if set, is called after a tick commits, once for every zone a side held before it and
	// does not now: to is the other side, or "" for nobody. Missed ticks run (and flip) in order.
	OnFlip func(ctx context.Context, z gen3.Zone, from, to runs.Side)
```

In `backend/internal/turf/tick.go`, replace the comment and first lines of `tick`:

```go
// tick decays every zone, adds the ledger rows no tick has counted yet, decides holders and, on
// Sunday, the week. All in one transaction with its ticks row, so it runs once.
func (s *Service) tick(ctx context.Context, at time.Time) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "INSERT INTO ticks (at) VALUES ($1) ON CONFLICT DO NOTHING", at)
```

with:

```go
// flip is a zone that changed hands at a tick, for OnFlip.
type flip struct {
	zone     string
	from, to runs.Side
}

// tick decays every zone, adds the ledger rows no tick has counted yet, decides holders and, on
// Sunday, the week. All in one transaction with its ticks row, so it runs once; then OnFlip hears
// of every zone a side lost.
func (s *Service) tick(ctx context.Context, at time.Time) error {
	var flips []flip
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		flips = nil
		tag, err := tx.Exec(ctx, "INSERT INTO ticks (at) VALUES ($1) ON CONFLICT DO NOTHING", at)
```

In the holders loop, replace:

```go
		for id, t := range z {
			t.holder = holder(t.magma, t.aqua, t.holder)
			if t.magma+t.aqua == 0 {
				t.holder = "" // holder(0, 0, prev) keeps prev: an empty zone is nobody's
			}
```

with:

```go
		for id, t := range z {
			prev := t.holder
			t.holder = holder(t.magma, t.aqua, t.holder)
			if t.magma+t.aqua == 0 {
				t.holder = "" // holder(0, 0, prev) keeps prev: an empty zone is nobody's
			}
			if prev != "" && t.holder != prev {
				flips = append(flips, flip{id, prev, t.holder})
			}
```

And replace the end of `tick`:

```go
		_, err = tx.Exec(ctx, "INSERT INTO weeks (tick, magma, aqua, winner) VALUES ($1, $2, $3, $4)",
			at, held[runs.Magma], held[runs.Aqua], sideOrNil(winner))
		return err
	})
}
```

with:

```go
		_, err = tx.Exec(ctx, "INSERT INTO weeks (tick, magma, aqua, winner) VALUES ($1, $2, $3, $4)",
			at, held[runs.Magma], held[runs.Aqua], sideOrNil(winner))
		return err
	})
	if err != nil || s.OnFlip == nil {
		return err
	}
	for _, f := range flips {
		s.OnFlip(ctx, zones[f.zone], f.from, f.to)
	}
	return nil
}
```

(`flips = nil` at the top of the closure: `pgx.BeginFunc` runs it once, but a retried closure must not keep a failed attempt's flips. The "already ran" return leaves `flips` empty.)

- [ ] **Step 4: Run the package's tests**

Run: `cd backend && gofmt -l ./internal/turf && go test -count=1 ./internal/turf`
Expected: no gofmt output; `ok` (`TestTick` unchanged, `TestFlip` passes).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/turf/turf.go backend/internal/turf/tick.go backend/internal/turf/turf_test.go
git commit -m "turf: OnFlip after a tick commits, for every zone a side lost"
```

---

### Task 4: The Brevo mailer

**Files:**
- Create: `backend/internal/alerts/mail.go`
- Test: `backend/internal/alerts/mail_test.go`

**Interfaces:**
- Consumes: nothing.
- Produces: `type alerts.Mailer struct { On bool; Host, Port, Username, Password, From string }`; `func (m Mailer) Check() error` (dial, STARTTLS, auth, quit; 10 s deadline); `func (m Mailer) LogCheck()` (the start check: logs, never fails); `func (m Mailer) Send(to, subject, body string) error` (off: logs and returns nil); unexported `message(from, to, subject, body string, at time.Time) []byte`.

- [ ] **Step 1: Write the failing test**

`backend/internal/alerts/mail_test.go`:

```go
package alerts

import (
	"io"
	"mime/quotedprintable"
	"net"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

func TestMessage(t *testing.T) {
	at := time.Date(2026, 12, 8, 21, 0, 0, 0, time.UTC)
	body := "You have 1 unread alert on PPPPv3:\n\n- ANA: ¿revancha a las 9? 😢\n"
	m := string(message("PPPPv3 <pppp-v3@tomassir.io>", "ana@x.io\r\nBcc: evil@x.io", "PPPPv3: 1 unread\nalert", body, at))
	head, enc, ok := strings.Cut(m, "\r\n\r\n")
	if !ok {
		t.Fatalf("no blank line after the headers:\n%s", m)
	}
	for _, want := range []string{
		"From: PPPPv3 <pppp-v3@tomassir.io>\r\n",
		"To: ana@x.ioBcc: evil@x.io\r\n", // CR/LF stripped: still one header
		"Subject: PPPPv3: 1 unreadalert\r\n",
		"Date: Tue, 08 Dec 2026 21:00:00 +0000\r\n",
		"Content-Type: text/plain; charset=utf-8\r\n",
	} {
		if !strings.Contains(head+"\r\n", want) {
			t.Errorf("headers lack %q:\n%s", want, head)
		}
	}
	if strings.Contains(head, "\nBcc:") {
		t.Fatal("header injection")
	}
	got, err := io.ReadAll(quotedprintable.NewReader(strings.NewReader(enc)))
	if err != nil || string(got) != strings.ReplaceAll(body, "\n", "\r\n") {
		t.Fatalf("body = %q %v", got, err)
	}
}

// fakeSMTP answers like a relay that offers no STARTTLS.
func fakeSMTP(t *testing.T) (host, port string) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		tp := textproto.NewConn(c)
		_ = tp.PrintfLine("220 fake ESMTP")
		for {
			line, err := tp.ReadLine()
			if err != nil {
				return
			}
			switch {
			case strings.HasPrefix(line, "EHLO"):
				_ = tp.PrintfLine("250-fake\r\n250 8BITMIME")
			case line == "QUIT":
				_ = tp.PrintfLine("221 bye")
				return
			default:
				_ = tp.PrintfLine("502 no")
			}
		}
	}()
	host, port, _ = net.SplitHostPort(ln.Addr().String())
	return host, port
}

func TestCheck(t *testing.T) {
	host, port := fakeSMTP(t)
	m := Mailer{On: true, Host: host, Port: port, Username: "u", Password: "p", From: "PPPPv3 <a@x.io>"}
	if err := m.Check(); err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatalf("no STARTTLS: %v", err)
	}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	_, closed, _ := net.SplitHostPort(ln.Addr().String())
	ln.Close()
	m.Port = closed
	if err := m.Check(); err == nil {
		t.Fatal("a closed port connected")
	}
	if err := m.Send("ana@x.io", "s", "b"); err == nil {
		t.Fatal("sent through a closed port")
	}
	m.On = false // off: logged, never dialled
	if err := m.Send("ana@x.io", "s", "b"); err != nil {
		t.Fatalf("mail off: %v", err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/alerts`
Expected: FAIL to build: `undefined: message`, `undefined: Mailer`.

- [ ] **Step 3: Write the mailer**

`backend/internal/alerts/mail.go`:

```go
package alerts

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

// dialFor bounds a whole SMTP conversation: net/smtp has no timeouts of its own.
const dialFor = 10 * time.Second

// brevoHint is added to a refused login: the usual mistake.
const brevoHint = "for Brevo the password is an SMTP key, not the account password"

// Mailer sends plain-text mail through an SMTP relay (Brevo's) with STARTTLS and PLAIN auth. Off,
// it logs each mail instead (local runs, tests).
type Mailer struct {
	On       bool   // PPPP_MAIL_ENABLED
	Host     string // PPPP_MAIL_HOST
	Port     string // PPPP_MAIL_PORT
	Username string // PPPP_MAIL_USERNAME
	Password string // PPPP_MAIL_PASSWORD (secret: never logged)
	From     string // PPPP_MAIL_FROM, "Name <address>"
}

func (m Mailer) addr() string { return net.JoinHostPort(m.Host, m.Port) }

// dial connects, requires STARTTLS and logs in.
func (m Mailer) dial() (*smtp.Client, error) {
	conn, err := net.DialTimeout("tcp", m.addr(), dialFor)
	if err != nil {
		return nil, err
	}
	_ = conn.SetDeadline(time.Now().Add(dialFor))
	c, err := smtp.NewClient(conn, m.Host)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if ok, _ := c.Extension("STARTTLS"); !ok {
		c.Close()
		return nil, errors.New("the server offers no STARTTLS")
	}
	if err := c.StartTLS(&tls.Config{ServerName: m.Host}); err != nil {
		c.Close()
		return nil, fmt.Errorf("starttls: %w", err)
	}
	if err := c.Auth(smtp.PlainAuth("", m.Username, m.Password, m.Host)); err != nil {
		c.Close()
		return nil, fmt.Errorf("login: %w (%s)", err, brevoHint)
	}
	return c, nil
}

// Check dials, logs in and quits: the brain's start check.
func (m Mailer) Check() error {
	c, err := m.dial()
	if err != nil {
		return err
	}
	return c.Quit()
}

// LogCheck runs Check with mail on and logs the outcome; it never stops anything.
func (m Mailer) LogCheck() {
	where := fmt.Sprintf("SMTP %s as %s", m.addr(), m.Username)
	switch {
	case !m.On:
		slog.Info("mail is off (PPPP_MAIL_ENABLED): alert emails are only logged")
	case m.Password == "":
		slog.Warn(where + ": PPPP_MAIL_PASSWORD is empty, alert emails will fail")
	default:
		if err := m.Check(); err != nil {
			slog.Error(where+": not connected", "err", err)
			return
		}
		slog.Info(where + ": connected")
	}
}

// Send mails body (plain text) to one address. Off, it logs the mail instead.
func (m Mailer) Send(to, subject, body string) error {
	if !m.On {
		slog.Info("mail off: not sent", "to", to, "subject", subject, "body", body)
		return nil
	}
	from, err := mail.ParseAddress(m.From)
	if err != nil {
		return fmt.Errorf("PPPP_MAIL_FROM: %w", err)
	}
	c, err := m.dial()
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Mail(from.Address); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(message(m.From, to, subject, body, time.Now())); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// noCRLF keeps anything that goes into a header on one line (no header injection).
var noCRLF = strings.NewReplacer("\r", "", "\n", "")

// message is the mail as sent: headers, then body as quoted-printable UTF-8 with CRLF lines.
func message(from, to, subject, body string, at time.Time) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\n"+
		"Content-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n",
		noCRLF.Replace(from), noCRLF.Replace(to), mime.QEncoding.Encode("utf-8", noCRLF.Replace(subject)),
		at.Format(time.RFC1123Z))
	qp := quotedprintable.NewWriter(&b)
	_, _ = qp.Write([]byte(body))
	_ = qp.Close()
	return b.Bytes()
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd backend && gofmt -l ./internal/alerts && go vet ./internal/alerts && go test -count=1 ./internal/alerts`
Expected: no output from gofmt or vet; `ok`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/alerts/mail.go backend/internal/alerts/mail_test.go
git commit -m "alerts: the Brevo mailer (net/smtp, STARTTLS) and its start check"
```

---

### Task 5: Settings: config, chart, .env.example

**Files:**
- Modify: `backend/internal/platform/config/config.go`
- Test: `backend/internal/platform/config/config_test.go` (create)
- Modify: `chart/values.yaml` (`brain.settings`), `chart/values-local.yaml` (`brain.settings`)
- Modify: `.env.example`

**Interfaces:**
- Consumes: nothing.
- Produces: `config.Config` fields `MailEnabled bool`, `MailHost, MailPort, MailUsername, MailPassword, MailFrom string`, `MailEvery, AlertsRetention time.Duration`; the ConfigMap keys `PPPP_ALERTS_RETENTION`, `PPPP_MAIL_ENABLED`, `PPPP_MAIL_HOST`, `PPPP_MAIL_PORT`, `PPPP_MAIL_USERNAME`, `PPPP_MAIL_FROM`, `PPPP_MAIL_EVERY`.

- [ ] **Step 1: Write the failing test**

`backend/internal/platform/config/config_test.go`:

```go
package config

import (
	"strings"
	"testing"
	"time"
)

func TestDurations(t *testing.T) {
	c, err := FromEnv()
	if err != nil || c.MailEvery != time.Hour || c.AlertsRetention != 720*time.Hour || c.MailEnabled {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	t.Setenv("PPPP_MAIL_EVERY", "30m")
	t.Setenv("PPPP_ALERTS_RETENTION", "0")
	if c, err := FromEnv(); err != nil || c.MailEvery != 30*time.Minute || c.AlertsRetention != 0 {
		t.Fatalf("set: %v %v %v", c.MailEvery, c.AlertsRetention, err)
	}
	t.Setenv("PPPP_MAIL_EVERY", "hourly")
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "PPPP_MAIL_EVERY") {
		t.Fatalf("bad duration: %v", err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/platform/config`
Expected: FAIL to build: `c.MailEvery undefined`.

- [ ] **Step 3: Read the settings**

In `backend/internal/platform/config/config.go`, add `"fmt"` and `"time"` to the imports. At the end of `type Config struct`, after `BrainURL`, add (a blank line first, so gofmt aligns the group on its own):

```go

	MailEnabled     bool          // PPPP_MAIL_ENABLED=true mails the alert digests; otherwise they are only logged
	MailHost        string        // PPPP_MAIL_HOST, the SMTP relay (STARTTLS)
	MailPort        string        // PPPP_MAIL_PORT
	MailUsername    string        // PPPP_MAIL_USERNAME, the relay login (not a secret)
	MailPassword    string        // PPPP_MAIL_PASSWORD, a Brevo SMTP key (secret, from ppppv3-backend-env)
	MailFrom        string        // PPPP_MAIL_FROM, "Name <address>"
	MailEvery       time.Duration // PPPP_MAIL_EVERY, at most one digest per Pib this often
	AlertsRetention time.Duration // PPPP_ALERTS_RETENTION, how long alerts are kept; 0 = forever
```

In `FromEnv`'s literal, after the `BrainURL:` line:

```go
		MailEnabled:        os.Getenv("PPPP_MAIL_ENABLED") == "true",
		MailHost:           env("PPPP_MAIL_HOST", "smtp-relay.brevo.com"),
		MailPort:           env("PPPP_MAIL_PORT", "587"),
		MailUsername:       os.Getenv("PPPP_MAIL_USERNAME"),
		MailPassword:       os.Getenv("PPPP_MAIL_PASSWORD"),
		MailFrom:           env("PPPP_MAIL_FROM", "PPPPv3 <pppp-v3@tomassir.io>"),
```

Replace the end of `FromEnv`:

```go
	if c.DatabaseURL == "" || c.RedisAddr == "" {
		return c, errors.New("PPPP_DATABASE_URL and PPPP_REDIS_ADDR must not be empty")
	}
	return c, nil
}
```

with:

```go
	if c.DatabaseURL == "" || c.RedisAddr == "" {
		return c, errors.New("PPPP_DATABASE_URL and PPPP_REDIS_ADDR must not be empty")
	}
	var err error
	if c.MailEvery, err = duration("PPPP_MAIL_EVERY", "1h"); err != nil {
		return c, err
	}
	if c.AlertsRetention, err = duration("PPPP_ALERTS_RETENTION", "720h"); err != nil {
		return c, err
	}
	return c, nil
}

// duration reads a Go duration (time.ParseDuration: 90s, 10m, 720h).
func duration(key, fallback string) (time.Duration, error) {
	d, err := time.ParseDuration(env(key, fallback))
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return d, nil
}
```

(If another social plan merged first with its own `duration` helper, keep one.)

- [ ] **Step 4: Run test to verify it passes**

Run: `cd backend && gofmt -l ./internal/platform && go test -count=1 ./internal/platform/config`
Expected: no gofmt output; `ok`.

- [ ] **Step 5: The chart's settings**

In `chart/values.yaml`, under `brain.settings`, after `PPPP_TURF_TZ`:

```yaml
    PPPP_ALERTS_RETENTION: 720h                      # alerts kept this long (0 = forever)
    # Email alerts: a digest of unread alerts, opt-in per Pib, through Brevo's SMTP relay (STARTTLS).
    # The password is PPPP_MAIL_PASSWORD (a Brevo SMTP key) in secretName; never here.
    PPPP_MAIL_ENABLED: "true"
    PPPP_MAIL_HOST: smtp-relay.brevo.com
    PPPP_MAIL_PORT: "587"
    PPPP_MAIL_USERNAME: a39a49001@smtp-brevo.com     # Brevo SMTP login (as v2's), not a secret
    PPPP_MAIL_FROM: PPPPv3 <pppp-v3@tomassir.io>     # tomassir.io is verified in Brevo
    PPPP_MAIL_EVERY: 1h                              # at most one digest per Pib this often
```

In `chart/values-local.yaml`, add to `brain.settings` (Helm merges maps, so `values.yaml`'s other settings stay). If `brain:` has no `settings:` yet, add it after `devLogin: true ...`; if it has one (`feat/social-live` since 8850043 sets `PPPP_DEV_TOOLS` there), add only the key line under it:

```yaml
  settings:
    PPPP_MAIL_ENABLED: "false" # no Brevo key in Docker Desktop: digests are only logged
```

Append to `.env.example`:

```sh
# Email alerts are off unless PPPP_MAIL_ENABLED=true (off, each digest is only logged). To send
# through Brevo locally, set these three; the password is a Brevo SMTP key, never committed.
# PPPP_MAIL_ENABLED=true
# PPPP_MAIL_USERNAME=a39a49001@smtp-brevo.com
# PPPP_MAIL_PASSWORD=
```

- [ ] **Step 6: Check the chart**

Run: `helm lint chart && helm template x chart | grep PPPP_MAIL && helm template x chart -f chart/values-local.yaml | grep PPPP_MAIL_ENABLED`
Expected: `1 chart(s) linted, 0 chart(s) failed`; the six `PPPP_MAIL_*` keys in `x-brain-config` with `PPPP_MAIL_ENABLED: "true"`; then `PPPP_MAIL_ENABLED: "false"` for local.

- [ ] **Step 7: Commit**

```bash
git add backend/internal/platform/config chart/values.yaml chart/values-local.yaml .env.example
git commit -m "config, chart: mail and alerts settings (Brevo relay; password from the secret)"
```

---

### Task 6: Frontend bell logic and API

**Files:**
- Create: `frontend/src/lib/alerts.ts`
- Test: `frontend/src/lib/alerts.test.ts`
- Modify: `frontend/src/lib/api.ts`

**Interfaces:**
- Consumes: nothing.
- Produces: `type Alert = { id: number; kind: 'dm' | 'mention' | 'flip' | 'stain'; text: string; ref: string; at: string; read: boolean }`; `type Alerts = { alerts: Alert[]; unread: number }`; `Pib.emailAlerts: boolean`; `alerts(before?: number): Promise<Alerts>`, `readAlerts(upTo: number): Promise<void>`, `setEmailAlerts(on: boolean): Promise<void>`; from `alerts.ts`: `badge(n: number): string`, `stack(bubbles: Alert[], a: Alert, max = 2): Alert[]`, `bubblesOn(a: Pick<Alert, 'kind'>, path: string): boolean`, `ago(at: string, now: number): string`.

- [ ] **Step 1: Write the failing test**

`frontend/src/lib/alerts.test.ts`:

```ts
// node --test (npm test): the bell's pure logic.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { badge, stack, bubblesOn, ago } from './alerts.ts';
import type { Alert } from './api.ts';

const alert = (id: number, kind: Alert['kind'] = 'flip'): Alert => ({ id, kind, text: `a${id}`, ref: '', at: '2026-12-08T12:00:00Z', read: false });

test('badge', () => {
	assert.equal(badge(0), '');
	assert.equal(badge(-1), '');
	assert.equal(badge(1), '1');
	assert.equal(badge(9), '9');
	assert.equal(badge(10), '9+');
});

test('stack: newest on top, two at most', () => {
	let s: Alert[] = [];
	s = stack(s, alert(1));
	s = stack(s, alert(2));
	s = stack(s, alert(3));
	assert.deepEqual(s.map((a) => a.id), [3, 2]);
});

test('bubbles: DMs and mentions stay off /play (the chat shows them there)', () => {
	assert.equal(bubblesOn(alert(1, 'dm'), '/play'), false);
	assert.equal(bubblesOn(alert(1, 'mention'), '/play'), false);
	assert.equal(bubblesOn(alert(1, 'flip'), '/play'), true);
	assert.equal(bubblesOn(alert(1, 'stain'), '/play'), true);
	assert.equal(bubblesOn(alert(1, 'dm'), '/turf'), true);
});

test('ago', () => {
	const now = Date.parse('2026-12-08T12:00:00Z');
	assert.equal(ago('2026-12-08T11:59:30Z', now), 'now');
	assert.equal(ago('2026-12-08T11:55:00Z', now), '5m');
	assert.equal(ago('2026-12-08T10:00:00Z', now), '2h');
	assert.equal(ago('2026-12-05T11:00:00Z', now), '3d');
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd frontend && npm test`
Expected: FAIL: `Cannot find module '.../src/lib/alerts.ts'`.

- [ ] **Step 3: Write the logic and the API**

`frontend/src/lib/alerts.ts`:

```ts
// The bell's pure logic: the badge, the two-bubble stack, where bubbles show, how long ago.
import type { Alert } from './api.ts';

/** The bell's badge: nothing at 0, the count up to 9, then 9+. */
export const badge = (n: number) => (n <= 0 ? '' : n > 9 ? '9+' : String(n));

/** The bubble stack with a new alert: newest on top, at most max. */
export const stack = (bubbles: Alert[], a: Alert, max = 2) => [a, ...bubbles].slice(0, max);

/** Whether an alert bubbles on this page: on /play, DMs and mentions are the chat's edge bubbles. */
export const bubblesOn = (a: Pick<Alert, 'kind'>, path: string) => !(path === '/play' && (a.kind === 'dm' || a.kind === 'mention'));

/** How long ago at was: now, 5m, 2h, 3d. */
export function ago(at: string, now: number): string {
	const m = Math.floor((now - Date.parse(at)) / 60_000);
	if (m < 1) return 'now';
	if (m < 60) return `${m}m`;
	if (m < 24 * 60) return `${Math.floor(m / 60)}h`;
	return `${Math.floor(m / (24 * 60))}d`;
}
```

In `frontend/src/lib/api.ts`, replace the `Pib` type:

```ts
export type Pib = { id: number; email: string; name: string; role: 'pib' | 'admin'; defectedAt?: string; emailAlerts: boolean };
```

Before `export class ApiError`:

```ts
/** A bell alert: a DM, a mention, a zone your side lost, a reaction to your stain. Also pushed live as {t: 'alert', ...}. */
export type Alert = { id: number; kind: 'dm' | 'mention' | 'flip' | 'stain'; text: string; ref: string; at: string; read: boolean };
export type Alerts = { alerts: Alert[]; unread: number };
```

Before `/** The Pib's own console: ...` (`playSocket`):

```ts
/** The bell: newest first, older than before (an alert id) when given, with the unread count. */
export const alerts = (before?: number) => api<Alerts>('GET', `/api/v1/alerts${before ? `?before=${before}` : ''}`);
/** Marks every alert up to upTo read. */
export const readAlerts = (upTo: number) => api<void>('POST', '/api/v1/alerts/read', { upTo });
/** Turns the email digest of unread alerts on or off. */
export const setEmailAlerts = (on: boolean) => api<void>('PUT', '/api/v1/me/email-alerts', { on });

```

- [ ] **Step 4: Run tests and the type check**

Run: `cd frontend && npm test && npm run check`
Expected: `# fail 0`; svelte-check `0 ERRORS 0 WARNINGS`.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/alerts.ts frontend/src/lib/alerts.test.ts frontend/src/lib/api.ts
git commit -m "frontend: bell logic (badge, bubble stack, ago) and the alerts API"
```

---

### Task 7: alerts: store, push, digest, HTTP

**Files:**
- Create: `backend/internal/alerts/alerts.go`, `backend/internal/alerts/http.go`
- Test: `backend/internal/alerts/alerts_test.go`
- Modify: `backend/internal/arch_test.go` (the `alerts` row)

**Interfaces:**
- Consumes: `pibs.Service.Mailable`, `pibs.Service.SetEmailAlerts`, `pibs.Pib.EmailAlerts` (Task 1); `alerts.Mailer.Send` (Task 4); table `alerts` (Task 1).
- Produces:
  - `type alerts.Kind string`; `alerts.DM`, `alerts.Mention`, `alerts.Flip`, `alerts.Stain`.
  - `type alerts.Alert struct { ID int64; Kind Kind; Text, Ref string; At time.Time; Read bool }` (JSON `id, kind, text, ref, at, read`); `type alerts.Page struct { Alerts []Alert; Unread int }` (JSON `alerts, unread`).
  - `func alerts.New(db *pgxpool.Pool, p *pibs.Service, push func(pib int64, v any)) *alerts.Service`; fields `Now func() time.Time`, `Send func(to, subject, body string) error` (default: a mail-off `Mailer`), `Link string`, `Every time.Duration` (default 1h), `Retention time.Duration` (default 720h; 0 keeps).
  - `func (s *Service) Add(ctx context.Context, pib int64, kind Kind, text, ref string) (Alert, error)`: stores, then `push(pib, {"t":"alert", id, kind, text, ref, at, read})`.
  - `func (s *Service) List(ctx context.Context, pib, before int64) (Page, error)`, `Read(ctx context.Context, pib, upTo int64) error`, `Prune(ctx context.Context) error`, `Digest(ctx context.Context) error`, `Loop(ctx context.Context)`.
  - `alerts.Handlers{S *Service; PibOf func(context.Context) int64}` with `List`, `Read`, `EmailAlerts` (`http.HandlerFunc`s).
  - Metric `pppp_emails_total{result="sent"|"failed"}`.

- [ ] **Step 1: Write the failing test**

`backend/internal/alerts/alerts_test.go`:

```go
package alerts_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// setup gives a service on a fresh database with a fixed clock (move it with *now), its pibs, and
// what it pushed live.
func setup(t *testing.T) (*alerts.Service, *pibs.Service, *time.Time, *[]string) {
	db := testkit.Postgres(t)
	ps := pibs.New(db)
	var pushed []string
	s := alerts.New(db, ps, func(pib int64, v any) {
		b, _ := json.Marshal(v)
		pushed = append(pushed, string(b))
	})
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	return s, ps, &now, &pushed
}

func TestAlerts(t *testing.T) {
	ctx := context.Background()
	s, ps, now, pushed := setup(t)
	ana, _ := ps.Ensure(ctx, "ana@x.io", "Ana")
	bo, _ := ps.Ensure(ctx, "bo@x.io", "Bo")

	dm, err := s.Add(ctx, ana.ID, alerts.DM, "BO: rematch at 9?", "7")
	if err != nil {
		t.Fatal(err)
	}
	if len(*pushed) != 1 || !strings.Contains((*pushed)[0], `"t":"alert"`) || !strings.Contains((*pushed)[0], `"kind":"dm"`) ||
		!strings.Contains((*pushed)[0], `"text":"BO: rematch at 9?"`) {
		t.Fatalf("pushed = %q", *pushed)
	}
	flip, _ := s.Add(ctx, ana.ID, alerts.Flip, "Aqua took Route 104", "route-104")
	s.Add(ctx, bo.ID, alerts.Mention, "ANA mentioned you in Team", "8")

	p, err := s.List(ctx, ana.ID, 0)
	if err != nil || p.Unread != 2 || len(p.Alerts) != 2 || p.Alerts[0].ID != flip.ID || p.Alerts[1].Ref != "7" || p.Alerts[0].Read {
		t.Fatalf("list = %+v %v", p, err)
	}
	if p, _ := s.List(ctx, ana.ID, flip.ID); len(p.Alerts) != 1 || p.Alerts[0].ID != dm.ID {
		t.Fatalf("before = %+v", p)
	}
	if err := s.Read(ctx, ana.ID, dm.ID); err != nil {
		t.Fatal(err)
	}
	if p, _ := s.List(ctx, ana.ID, 0); p.Unread != 1 || !p.Alerts[1].Read || p.Alerts[0].Read {
		t.Fatalf("after reading the dm = %+v", p)
	}
	if err := s.Read(ctx, bo.ID, flip.ID); err != nil { // bo's own only
		t.Fatal(err)
	}
	if p, _ := s.List(ctx, ana.ID, 0); p.Unread != 1 {
		t.Fatalf("bo read ana's: %+v", p)
	}

	// Retention: older than 30 days goes.
	s.Retention = 30 * 24 * time.Hour
	*now = now.Add(30*24*time.Hour + time.Second)
	recent, _ := s.Add(ctx, ana.ID, alerts.Stain, "LU reacted 😢 where you blacked out", "s1")
	if err := s.Prune(ctx); err != nil {
		t.Fatal(err)
	}
	if p, _ := s.List(ctx, ana.ID, 0); len(p.Alerts) != 1 || p.Alerts[0].ID != recent.ID {
		t.Fatalf("after prune = %+v", p)
	}
}

func TestDigest(t *testing.T) {
	ctx := context.Background()
	s, ps, now, _ := setup(t)
	type mail struct{ to, subject, body string }
	var sent []mail
	s.Send = func(to, subject, body string) error {
		sent = append(sent, mail{to, subject, body})
		return nil
	}
	s.Link = "https://pppp.test"
	ana, _ := ps.Ensure(ctx, "ana@x.io", "Ana")
	bo, _ := ps.Ensure(ctx, "bo@x.io", "Bo")
	cy, _ := ps.Ensure(ctx, "cy@x.io", "Cy") // never opts in
	for _, p := range []int64{ana.ID, bo.ID} {
		if err := ps.SetEmailAlerts(ctx, p, true); err != nil {
			t.Fatal(err)
		}
	}
	add := func(pib int64, text string) alerts.Alert {
		t.Helper()
		a, err := s.Add(ctx, pib, alerts.DM, text, "")
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	digest := func() {
		t.Helper()
		if err := s.Digest(ctx); err != nil {
			t.Fatal(err)
		}
	}
	add(ana.ID, "BO: "+strings.Repeat("a", 200))
	b := add(bo.ID, "Aqua took Route 104")
	add(cy.ID, "Magma lost Route 101")

	digest() // all younger than 5 minutes
	if len(sent) != 0 {
		t.Fatalf("too soon: %+v", sent)
	}
	if err := s.Read(ctx, bo.ID, b.ID); err != nil { // read within 5 minutes: never mailed
		t.Fatal(err)
	}
	*now = now.Add(6 * time.Minute)
	digest()
	if len(sent) != 1 || sent[0].to != "ana@x.io" || sent[0].subject != "PPPPv3: 1 unread alert" {
		t.Fatalf("sent = %+v", sent)
	}
	if !strings.Contains(sent[0].body, "- BO: "+strings.Repeat("a", 135)+"…\n") || strings.Contains(sent[0].body, strings.Repeat("a", 137)) ||
		!strings.Contains(sent[0].body, "https://pppp.test/alerts") {
		t.Fatalf("body = %q", sent[0].body)
	}
	digest() // carried once
	if len(sent) != 1 {
		t.Fatalf("mailed twice: %+v", sent)
	}

	// Within PPPP_MAIL_EVERY of the last mail, new alerts wait.
	*now = now.Add(10 * time.Minute)
	add(ana.ID, "CAMI mentioned you in Team")
	add(ana.ID, "Aqua took Route 104")
	*now = now.Add(6 * time.Minute)
	digest()
	if len(sent) != 1 {
		t.Fatalf("inside the hour: %+v", sent)
	}
	*now = now.Add(time.Hour)
	digest()
	if len(sent) != 2 || sent[1].subject != "PPPPv3: 2 unread alerts" || !strings.Contains(sent[1].body, "- CAMI mentioned you in Team\n- Aqua took Route 104\n") {
		t.Fatalf("after the hour: %+v", sent[1:])
	}

	// A failed mail is tried again at the next call.
	*now = now.Add(2 * time.Hour)
	add(ana.ID, "LU reacted where you blacked out")
	*now = now.Add(6 * time.Minute)
	ok := s.Send
	s.Send = func(string, string, string) error { return errors.New("relay down") }
	digest()
	s.Send = ok
	digest()
	if len(sent) != 3 || !strings.Contains(sent[2].body, "LU reacted") {
		t.Fatalf("retry: %+v", sent[2:])
	}
}

func TestHandlers(t *testing.T) {
	ctx := context.Background()
	s, ps, _, _ := setup(t)
	ana, _ := ps.Ensure(ctx, "ana@x.io", "Ana")
	a, _ := s.Add(ctx, ana.ID, alerts.Flip, "Aqua took Route 104", "route-104")
	h := alerts.Handlers{S: s, PibOf: func(context.Context) int64 { return ana.ID }}
	do := func(f http.HandlerFunc, method, target, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		f(rec, httptest.NewRequest(method, target, strings.NewReader(body)))
		return rec
	}
	if rec := do(h.List, "GET", "/alerts", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"unread":1`) ||
		!strings.Contains(rec.Body.String(), `"ref":"route-104"`) {
		t.Fatalf("list: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h.List, "GET", "/alerts?before=x", ""); rec.Code != 400 {
		t.Fatalf("bad before: %d", rec.Code)
	}
	if rec := do(h.List, "GET", "/alerts?before=1", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"alerts":[]`) {
		t.Fatalf("empty page: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h.Read, "POST", "/alerts/read", `{"to": 1}`); rec.Code != 400 {
		t.Fatalf("unknown field: %d", rec.Code)
	}
	if rec := do(h.Read, "POST", "/alerts/read", `{"upTo": `+itoa(a.ID)+`}`); rec.Code != 204 {
		t.Fatalf("read: %d %s", rec.Code, rec.Body)
	}
	if p, _ := s.List(ctx, ana.ID, 0); p.Unread != 0 {
		t.Fatalf("unread after read = %d", p.Unread)
	}
	if rec := do(h.EmailAlerts, "PUT", "/me/email-alerts", `{}`); rec.Code != 400 {
		t.Fatalf("no on: %d", rec.Code)
	}
	if rec := do(h.EmailAlerts, "PUT", "/me/email-alerts", `{"on": true}`); rec.Code != 204 {
		t.Fatalf("on: %d %s", rec.Code, rec.Body)
	}
	if p, _ := ps.ByID(ctx, ana.ID); !p.EmailAlerts {
		t.Fatal("email alerts not on")
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/alerts`
Expected: FAIL to build: `undefined: alerts.New`, `undefined: alerts.DM`, `undefined: alerts.Handlers`.

- [ ] **Step 3: Write the service**

`backend/internal/alerts/alerts.go`:

```go
// Package alerts owns the bell: what happened to a Pib while they looked away (a DM, a mention, a
// zone their side lost, a reaction to their stain), pushed live, kept in Postgres with a read mark,
// and mailed as a digest to the Pibs who opted in.
package alerts

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
)

type Kind string

const (
	DM      Kind = "dm"      // ref: the message id
	Mention Kind = "mention" // ref: the message id
	Flip    Kind = "flip"    // ref: the zone id
	Stain   Kind = "stain"   // ref: the stain id
)

type Alert struct {
	ID   int64     `json:"id"`
	Kind Kind      `json:"kind"`
	Text string    `json:"text"`
	Ref  string    `json:"ref"`
	At   time.Time `json:"at"`
	Read bool      `json:"read"`
}

// Page is a page of the bell, newest first, with the Pib's unread count.
type Page struct {
	Alerts []Alert `json:"alerts"`
	Unread int     `json:"unread"`
}

const (
	pageSize = 50
	quiet    = 5 * time.Minute // an alert read this soon is never mailed
	mailCut  = 140             // runes of an alert's text in a mail
)

var emailsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "pppp_emails_total", Help: "Alert digests mailed, by result (sent or failed).",
}, []string{"result"})

type Service struct {
	db   *pgxpool.Pool
	pibs *pibs.Service
	push func(pib int64, v any)

	Now       func() time.Time
	Send      func(to, subject, body string) error // the mailer; New sets one with mail off (logs)
	Link      string                               // PPPP_PUBLIC_URL, for links in mail
	Every     time.Duration                        // PPPP_MAIL_EVERY: at most one mail per Pib this often
	Retention time.Duration                        // PPPP_ALERTS_RETENTION; 0 keeps them forever
}

// New makes the service; push sends a Pib a live message (live.Hub.Send).
func New(db *pgxpool.Pool, p *pibs.Service, push func(pib int64, v any)) *Service {
	return &Service{db: db, pibs: p, push: push, Now: time.Now, Send: Mailer{}.Send,
		Every: time.Hour, Retention: 720 * time.Hour}
}

// Add stores an alert for pib and pushes it to their open tabs as {"t": "alert", ...}.
func (s *Service) Add(ctx context.Context, pib int64, kind Kind, text, ref string) (Alert, error) {
	a := Alert{Kind: kind, Text: text, Ref: ref, At: s.Now()}
	if err := s.db.QueryRow(ctx, "INSERT INTO alerts (pib, kind, text, ref, at) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		pib, kind, text, ref, a.At).Scan(&a.ID); err != nil {
		return a, fmt.Errorf("add alert: %w", err)
	}
	s.push(pib, struct {
		T string `json:"t"`
		Alert
	}{"alert", a})
	return a, nil
}

// List is a page of pib's alerts older than before (0: the newest), and their unread count.
func (s *Service) List(ctx context.Context, pib, before int64) (Page, error) {
	p := Page{Alerts: []Alert{}}
	rows, err := s.db.Query(ctx, `SELECT id, kind, text, ref, at, read_at IS NOT NULL FROM alerts
		WHERE pib = $1 AND ($2::bigint = 0 OR id < $2) ORDER BY id DESC LIMIT $3`, pib, before, pageSize)
	if err != nil {
		return p, err
	}
	if p.Alerts, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Alert]); err != nil {
		return p, err
	}
	err = s.db.QueryRow(ctx, "SELECT count(*) FROM alerts WHERE pib = $1 AND read_at IS NULL", pib).Scan(&p.Unread)
	return p, err
}

// Read marks every alert of pib up to id read.
func (s *Service) Read(ctx context.Context, pib, upTo int64) error {
	_, err := s.db.Exec(ctx, "UPDATE alerts SET read_at = $3 WHERE pib = $1 AND id <= $2 AND read_at IS NULL", pib, upTo, s.Now())
	return err
}

// Prune deletes alerts older than Retention.
func (s *Service) Prune(ctx context.Context) error {
	if s.Retention <= 0 {
		return nil
	}
	_, err := s.db.Exec(ctx, "DELETE FROM alerts WHERE at < $1", s.Now().Add(-s.Retention))
	return err
}

// Digest mails each opted-in Pib their unread alerts older than 5 minutes that no mail carried yet,
// unless they got a mail in the last Every; then stamps them. A failed mail is logged and tried
// again at the next call.
func (s *Service) Digest(ctx context.Context) error {
	to, err := s.pibs.Mailable(ctx)
	if err != nil || len(to) == 0 {
		return err
	}
	ids := make([]int64, 0, len(to))
	for id := range to {
		ids = append(ids, id)
	}
	now := s.Now()
	rows, err := s.db.Query(ctx, `SELECT a.pib, a.id, a.text FROM alerts a
		WHERE a.pib = ANY($1) AND a.read_at IS NULL AND a.emailed_at IS NULL AND a.at <= $2
		AND NOT EXISTS (SELECT 1 FROM alerts b WHERE b.pib = a.pib AND b.emailed_at > $3)
		ORDER BY a.pib, a.id`, ids, now.Add(-quiet), now.Add(-s.Every))
	if err != nil {
		return fmt.Errorf("digest: %w", err)
	}
	type digest struct {
		ids   []int64
		lines []string
	}
	by := map[int64]*digest{}
	var pib, id int64
	var text string
	if _, err := pgx.ForEachRow(rows, []any{&pib, &id, &text}, func() error {
		d := by[pib]
		if d == nil {
			d = &digest{}
			by[pib] = d
		}
		d.ids = append(d.ids, id)
		d.lines = append(d.lines, "- "+cut(text, mailCut))
		return nil
	}); err != nil {
		return fmt.Errorf("digest: %w", err)
	}
	for pib, d := range by {
		subject, body := s.mail(d.lines)
		if err := s.Send(to[pib], subject, body); err != nil {
			emailsTotal.WithLabelValues("failed").Inc()
			slog.Error("alert digest not mailed", "pib", pib, "err", err)
			continue
		}
		emailsTotal.WithLabelValues("sent").Inc()
		if _, err := s.db.Exec(ctx, "UPDATE alerts SET emailed_at = $2 WHERE id = ANY($1)", d.ids, now); err != nil {
			return fmt.Errorf("digest: %w", err)
		}
	}
	return nil
}

// mail is a digest's subject and plain-text body.
func (s *Service) mail(lines []string) (subject, body string) {
	n := fmt.Sprintf("%d unread alert", len(lines))
	if len(lines) > 1 {
		n += "s"
	}
	return "PPPPv3: " + n, fmt.Sprintf("You have %s on PPPPv3:\n\n%s\n\nRead them: %s/alerts\n\n"+
		"You get these because email alerts are on. Turn them off in Settings: %s/settings\n",
		n, strings.Join(lines, "\n"), s.Link, s.Link)
}

// cut keeps the first n runes of s, marking a cut with an ellipsis.
func cut(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// Loop mails digests every minute and prunes every hour until ctx ends.
func (s *Service) Loop(ctx context.Context) {
	minute, hour := time.NewTicker(time.Minute), time.NewTicker(time.Hour)
	defer minute.Stop()
	defer hour.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-minute.C:
			if err := s.Digest(ctx); err != nil {
				slog.Error("alerts", "err", err)
			}
		case <-hour.C:
			if err := s.Prune(ctx); err != nil {
				slog.Error("alerts", "err", err)
			}
		}
	}
}
```

- [ ] **Step 4: Write the handlers**

`backend/internal/alerts/http.go`:

```go
package alerts

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Handlers serve the bell and the email toggle. Their URLs and guards are in app/routes.go; PibOf
// gives the id of the Pib making the request.
type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64
}

// List serves ?before=<id>: a page of the Pib's alerts, newest first, with the unread count.
func (h Handlers) List(w http.ResponseWriter, r *http.Request) {
	var before int64
	if b := r.URL.Query().Get("before"); b != "" {
		var err error
		if before, err = strconv.ParseInt(b, 10, 64); err != nil {
			web.Error(w, http.StatusBadRequest, "before is an alert id")
			return
		}
	}
	p, err := h.S.List(r.Context(), h.PibOf(r.Context()), before)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

// Read takes {"upTo": id}: every alert up to it is read.
func (h Handlers) Read(w http.ResponseWriter, r *http.Request) {
	var b struct {
		UpTo int64 `json:"upTo"`
	}
	if err := web.Decode(r, &b); err != nil {
		web.Error(w, http.StatusBadRequest, "send {\"upTo\": id}")
		return
	}
	if err := h.S.Read(r.Context(), h.PibOf(r.Context()), b.UpTo); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// EmailAlerts takes {"on": bool}: the Pib's email digest of unread alerts.
func (h Handlers) EmailAlerts(w http.ResponseWriter, r *http.Request) {
	var b struct {
		On *bool `json:"on"`
	}
	if err := web.Decode(r, &b); err != nil || b.On == nil {
		web.Error(w, http.StatusBadRequest, "send {\"on\": true or false}")
		return
	}
	if err := h.S.pibs.SetEmailAlerts(r.Context(), h.PibOf(r.Context()), *b.On); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func fail(w http.ResponseWriter, err error) {
	if errors.Is(err, pibs.ErrNotFound) {
		web.Error(w, http.StatusNotFound, "no such pib")
		return
	}
	slog.Error("alerts", "err", err)
	web.Error(w, http.StatusInternalServerError, "something went wrong")
}
```

- [ ] **Step 5: Add the module rule**

In `backend/internal/arch_test.go`, after the `internal/ground` row:

```go
	{"internal/alerts", []string{"internal/platform/", "internal/pibs"}},
```

- [ ] **Step 6: Run the tests**

Run: `cd backend && gofmt -l ./internal && go vet ./internal/alerts && go test -count=1 ./internal/alerts ./internal`
Expected: no gofmt or vet output; both `ok` (the digest test logs one `alert digest not mailed ... relay down`: that is the retry case).

- [ ] **Step 7: Commit**

```bash
git add backend/internal/alerts/alerts.go backend/internal/alerts/http.go backend/internal/alerts/alerts_test.go backend/internal/arch_test.go
git commit -m "alerts: the bell (add, push, list, read, prune) and the email digest"
```

---

### Task 8: Frontend: the bell, the bubbles, /alerts and /settings

**Files:**
- Modify: `frontend/src/lib/live.svelte.ts`, `frontend/src/lib/icons.ts`, `frontend/src/routes/+layout.svelte`
- Create: `frontend/src/lib/AlertBubbles.svelte`, `frontend/src/routes/alerts/+page.svelte`, `frontend/src/routes/settings/+page.svelte`

**Interfaces:**
- Consumes: `Alert`, `alerts`, `readAlerts`, `setEmailAlerts`, `Pib.emailAlerts` (Task 6, `api.ts`); `badge`, `stack`, `bubblesOn`, `ago` (Task 6, `alerts.ts`); `live` (plan 1, `live.svelte.ts`).
- Produces: `live.unread: number`, `live.bubbles: Alert[]` (`$state`); the routes `/alerts` and `/settings` (plans 2 and 5 add their Settings sections to `routes/settings/+page.svelte`).

- [ ] **Step 1: The live socket counts alerts**

In `frontend/src/lib/live.svelte.ts`, replace the header comment and imports:

```ts
// The site-wide live socket (/ws/live): one per tab while signed in. It reconnects with backoff
// (1 s doubling to 30 s) and keeps the last message of each kind the pages read.
import { liveSocket, type Hello, type Here } from './api.ts';
```

with:

```ts
// The site-wide live socket (/ws/live): one per tab while signed in. It reconnects with backoff
// (1 s doubling to 30 s) and keeps the last message of each kind the pages read, the bell's unread
// count and its bubbles.
import { alerts, liveSocket, type Alert, type Hello, type Here } from './api.ts';
import { stack } from './alerts.ts';
```

After `here = $state<Here | null>(null);`:

```ts
	unread = $state(0);
	bubbles = $state<Alert[]>([]); // newest on top, two at most, 8 s each
```

In `stop()`, after `this.hello = this.here = null;`:

```ts
		this.unread = 0;
		this.bubbles = [];
```

In `#open()`'s `onmessage`, replace:

```ts
			if (m?.t === 'hello') {
				this.hello = m;
				this.#wait = 1000; // the brain took us, not just the TCP handshake
			} else if (m?.t === 'here') this.here = m;
```

with:

```ts
			if (m?.t === 'hello') {
				this.hello = m;
				this.#wait = 1000; // the brain took us, not just the TCP handshake
				alerts().then((p) => (this.unread = p.unread), () => {}); // what came while we were away
			} else if (m?.t === 'here') this.here = m;
			else if (m?.t === 'alert') {
				const { t: _, ...a } = m;
				this.unread++;
				this.bubbles = stack(this.bubbles, a);
				setTimeout(() => (this.bubbles = this.bubbles.filter((b) => b.id !== a.id)), 8000);
			}
```

- [ ] **Step 2: Icons**

In `frontend/src/lib/icons.ts`, before `admin:`:

```ts
	bell: 'M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9M10.3 21a1.94 1.94 0 0 0 3.4 0',
	settings: 'M4 6h9M17 6h3M4 12h3M11 12h9M4 18h11M19 18h1M15 4v4M9 10v4M17 16v4',
```

- [ ] **Step 3: The bubble stack**

`frontend/src/lib/AlertBubbles.svelte`:

```svelte
<script lang="ts">
	// New alerts as a two-bubble stack, top right, on every page (canvas NotifyDesk). A tap opens the bell.
	import { page } from '$app/state';
	import { live } from './live.svelte.ts';
	import { bubblesOn } from './alerts.ts';

	const shown = $derived(live.bubbles.filter((a) => bubblesOn(a, page.url.pathname)));
</script>

<div class="bubbles" aria-live="polite">
	{#each shown as a (a.id)}
		<a class="bubble {a.kind}" href="/alerts">{a.text}</a>
	{/each}
</div>

<style>
	.bubbles {
		position: fixed;
		top: 12px;
		right: 12px;
		z-index: 20;
		display: flex;
		flex-direction: column;
		gap: 8px;
		width: min(320px, calc(100vw - 24px));
		pointer-events: none;
	}
	.bubble {
		pointer-events: auto;
		padding: 10px 14px;
		border-radius: 14px;
		border: 1px solid var(--border);
		background: var(--raised);
		color: var(--text);
		font-size: 14px;
		text-decoration: none;
		box-shadow: 0 6px 20px rgb(0 0 0 / 0.4);
		animation: pop var(--in);
	}
	.bubble.flip {
		border-color: var(--alert);
	}
	@keyframes pop {
		from {
			opacity: 0;
			transform: translateY(-8px);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.bubble {
			animation: none;
		}
	}
	@media (max-width: 767px) {
		.bubbles {
			top: 64px; /* under the top bar */
		}
	}
</style>
```

- [ ] **Step 4: The /alerts page**

`frontend/src/routes/alerts/+page.svelte`:

```svelte
<script lang="ts">
	// The bell: every alert, newest first. Opening it marks them all read.
	import * as brain from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';
	import { ago } from '#lib/alerts.ts';

	const kindName: Record<brain.Alert['kind'], string> = { dm: 'DM', mention: 'Mention', flip: 'Turf', stain: 'Stain' };
	let list = $state<brain.Alert[]>([]);
	let more = $state(false);
	let error = $state('');

	async function load(before?: number) {
		try {
			const p = await brain.alerts(before);
			list = [...list, ...p.alerts];
			more = p.alerts.length === 50;
			if (!before && p.unread > 0 && p.alerts.length) {
				await brain.readAlerts(p.alerts[0].id);
				live.unread = 0;
			}
		} catch (e) {
			error = (e as Error).message;
		}
	}
	load();
</script>

<main>
	<h1>Alerts</h1>
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	<ul>
		{#each list as a (a.id)}
			<li class:unread={!a.read}>
				<span class="kind {a.kind}">{kindName[a.kind]}</span>
				<span class="text">{a.text}</span>
				<time class="muted" datetime={a.at}>{ago(a.at, Date.now())}</time>
			</li>
		{:else}
			{#if !error}<p class="muted">Nothing yet. DMs, mentions and zones your side loses show up here.</p>{/if}
		{/each}
	</ul>
	{#if more}<button class="button" onclick={() => load(list[list.length - 1].id)}>Older</button>{/if}
</main>

<style>
	ul {
		max-width: 40rem;
		margin: 1rem 0;
		padding: 0;
		list-style: none;
	}
	li {
		padding: 12px 0;
		border-bottom: 1px solid var(--rule);
		display: flex;
		align-items: baseline;
		gap: 12px;
	}
	li.unread .text {
		font-weight: 600;
	}
	.kind {
		flex-shrink: 0;
		width: 64px;
		font-family: var(--font-label);
		font-size: 11px;
		color: var(--muted);
	}
	.kind.flip {
		color: var(--alert);
	}
	.text {
		flex: 1;
		overflow-wrap: anywhere;
	}
	time {
		font-family: var(--font-num);
		font-size: 13px;
	}
</style>
```

- [ ] **Step 5: The /settings page**

`frontend/src/routes/settings/+page.svelte`:

```svelte
<script lang="ts">
	// Settings. Email alerts: a digest of unread alerts, at most one an hour, to the sign-in address.
	import * as brain from '#lib/api.ts';

	let pib = $state<brain.Pib | null>(null);
	let error = $state('');
	brain.me().then((p) => (pib = p), (e) => (error = e.message));

	async function toggle(e: Event) {
		const on = (e.currentTarget as HTMLInputElement).checked;
		error = '';
		try {
			await brain.setEmailAlerts(on);
			if (pib) pib.emailAlerts = on;
		} catch (err) {
			error = (err as Error).message;
			(e.currentTarget as HTMLInputElement).checked = !on;
		}
	}
</script>

<main>
	<h1>Settings</h1>
	{#if pib}
		<section>
			<h2>Email</h2>
			<label class="check">
				<input type="checkbox" checked={pib.emailAlerts} onchange={toggle} />
				Email me my unread alerts
			</label>
			<p class="muted">To {pib.email}, at most once an hour. Alerts you read within 5 minutes are never mailed.</p>
		</section>
	{/if}
	{#if error}<p class="down" role="alert">{error}</p>{/if}
</main>

<style>
	section {
		max-width: 40rem;
	}
	.check {
		min-height: 44px;
		display: flex;
		align-items: center;
		gap: 10px;
	}
	input[type='checkbox'] {
		width: 20px;
		height: 20px;
		accent-color: var(--accent);
	}
</style>
```

- [ ] **Step 6: The shell: slots, badge, phone bell, bubbles**

In `frontend/src/routes/+layout.svelte`, after `import { live } from '#lib/live.svelte.ts';`:

```ts
	import { badge } from '#lib/alerts.ts';
	import AlertBubbles from '#lib/AlertBubbles.svelte';
```

In `nav`, after the Team entry:

```ts
		{ href: '/alerts', label: 'Alerts', d: icons.bell },
		{ href: '/settings', label: 'Settings', d: icons.settings },
```

In the `links()` snippet, replace the link and the ponytail comment:

```svelte
		<a href={it.href} class:on={here(it.href)} aria-current={here(it.href) ? 'page' : undefined}>{@render icon(it.d)}<span>{it.label}</span></a>
	{/each}
	<!-- ponytail: Scores, Dex, Club, Live, Chat, Alerts and Settings get their slots with their items; no empty buttons until then. -->
```

with:

```svelte
		<a href={it.href} class:on={here(it.href)} aria-current={here(it.href) ? 'page' : undefined}
			>{@render icon(it.d)}<span>{it.label}</span>{#if it.href === '/alerts' && live.unread}<b class="badge">{badge(live.unread)}</b>{/if}</a
		>
	{/each}
	<!-- ponytail: Scores, Dex, Club, Live and Chat get their slots with their items; no empty buttons until then. -->
```

In the phone top bar, between `<span class="grow"></span>` and `{#if run}<span class="team">`:

```svelte
			<a class="bell" href="/alerts" aria-label="Alerts{live.unread ? `, ${live.unread} unread` : ''}"
				>{@render icon(icons.bell)}{#if live.unread}<b class="badge">{badge(live.unread)}</b>{/if}</a
			>
```

Replace `<div class="content">{@render children()}</div>` with:

```svelte
		<div class="content">{@render children()}</div>
		<AlertBubbles />
```

In `<style>`, before `.team {`:

```css
	.rail a,
	.rows a,
	.bell {
		position: relative;
	}
	.badge {
		position: absolute;
		top: 2px;
		left: calc(50% + 4px);
		min-width: 16px;
		height: 16px;
		padding: 0 4px;
		box-sizing: border-box;
		border-radius: 8px;
		background: var(--alert);
		color: var(--text);
		font-family: var(--font-num);
		font-size: 11px;
		line-height: 16px;
		text-align: center;
	}
	.rows .badge {
		position: static;
	}
	.bell {
		width: 44px;
		height: 44px;
		display: grid;
		place-items: center;
		color: var(--text-2);
	}
```

- [ ] **Step 7: Check**

Run: `cd frontend && npm run check && npm test`
Expected: svelte-check `0 ERRORS 0 WARNINGS`; `# fail 0`.

- [ ] **Step 8: Commit**

```bash
git add frontend/src/lib/live.svelte.ts frontend/src/lib/icons.ts frontend/src/lib/AlertBubbles.svelte frontend/src/routes/+layout.svelte frontend/src/routes/alerts frontend/src/routes/settings
git commit -m "frontend: the bell, alert bubbles, /alerts and the Settings email toggle"
```

---

### Task 9: Wiring in app, routes and docs

**Files:**
- Create: `backend/internal/app/alerts.go`
- Test: `backend/internal/app/alerts_test.go`
- Modify: `backend/internal/app/brain.go` (import; `hub` moves up; mailer, alerts, `OnFlip`; `handlers`)
- Modify: `backend/internal/app/routes.go` (import; `handlers`; three routes)
- Modify: `docs/architecture.md`

**Interfaces:**
- Consumes: `runs.Service.OnSide` (Task 2); `turf.Service.OnFlip` (Task 3); `alerts.Mailer`, `LogCheck`, `Send` (Task 4); `config.Config.Mail*`, `AlertsRetention` (Task 5); `alerts.New`, `Add`, `Loop`, `Handlers` (Task 7); `live.New`, `(*live.Hub).Send` (plan 1).
- Produces: `GET /api/v1/alerts`, `POST /api/v1/alerts/read`, `PUT /api/v1/me/email-alerts` (signed in); `app.flipAlerts(rs *runs.Service, as *alerts.Service) func(context.Context, gen3.Zone, runs.Side, runs.Side)`; `app.mentionAlerts(as *alerts.Service) func(to int64, from, ch, text string, id int64)` (the `chat.Service.OnMention` value, wired in Task 11); `alertsSvc` in `RunBrain` (plan 5 calls `alertsSvc.Add(ctx, owner, alerts.Stain, text, stainID)`).

- [ ] **Step 1: Write the failing test**

`backend/internal/app/alerts_test.go`:

```go
package app

import (
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func TestAlertTexts(t *testing.T) {
	z := gen3.Zone{ID: "route-104", Name: "Route 104"}
	if got := flipText(z, runs.Magma, runs.Aqua); got != "Aqua took Route 104" {
		t.Errorf("flip = %q", got)
	}
	if got := flipText(z, runs.Aqua, ""); got != "Aqua lost Route 104" {
		t.Errorf("lost = %q", got)
	}
	for _, c := range []struct {
		ch, text string
		kind     alerts.Kind
		want     string
	}{
		{"dm", "rematch at 9?", alerts.DM, "ANA: rematch at 9?"},
		{"team", "@JO look", alerts.Mention, "ANA mentioned you in Team"},
		{"all", "@all hi", alerts.Mention, "ANA mentioned you in Everyone"},
		{"say", "@JO here", alerts.Mention, "ANA mentioned you in Nearby"},
	} {
		if kind, got := mentionText("ANA", c.ch, c.text); kind != c.kind || got != c.want {
			t.Errorf("%s: %s %q", c.ch, kind, got)
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/app -run AlertTexts`
Expected: FAIL to build: `undefined: flipText`, `undefined: mentionText`.

- [ ] **Step 3: Write `app/alerts.go`**

`backend/internal/app/alerts.go`:

```go
package app

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

var sideWord = map[runs.Side]string{runs.Magma: "Magma", runs.Aqua: "Aqua"}

// flipText is a flip alert: "Aqua took Route 104", or "Magma lost Route 104" when nobody holds it now.
func flipText(z gen3.Zone, from, to runs.Side) string {
	if to == "" {
		return sideWord[from] + " lost " + z.Name
	}
	return sideWord[to] + " took " + z.Name
}

// flipAlerts is turf.OnFlip: every Pib whose active run is on the side that held the zone gets a
// flip alert.
func flipAlerts(rs *runs.Service, as *alerts.Service) func(context.Context, gen3.Zone, runs.Side, runs.Side) {
	return func(ctx context.Context, z gen3.Zone, from, to runs.Side) {
		pibs, err := rs.OnSide(ctx, from)
		if err != nil {
			slog.Error("flip alerts", "zone", z.ID, "err", err)
			return
		}
		text := flipText(z, from, to)
		for _, p := range pibs {
			if _, err := as.Add(ctx, p, alerts.Flip, text, z.ID); err != nil {
				slog.Error("flip alert", "pib", p, "zone", z.ID, "err", err)
			}
		}
	}
}

// chWord names a chat channel in a mention alert.
var chWord = map[string]string{"team": "Team", "all": "Everyone", "say": "Nearby"}

// mentionText is a DM or mention alert: "ANA: rematch at 9?" or "CAMI mentioned you in Team".
func mentionText(from, ch, text string) (alerts.Kind, string) {
	if ch == "dm" {
		return alerts.DM, from + ": " + text
	}
	return alerts.Mention, from + " mentioned you in " + chWord[ch]
}

// mentionAlerts is chat.Service.OnMention (social plan 2): to gets a dm or mention alert for line id.
func mentionAlerts(as *alerts.Service) func(to int64, from, ch, text string, id int64) {
	return func(to int64, from, ch, text string, id int64) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		kind, t := mentionText(from, ch, text)
		if _, err := as.Add(ctx, to, kind, t, strconv.FormatInt(id, 10)); err != nil {
			slog.Error("mention alert", "pib", to, "err", err)
		}
	}
}
```

- [ ] **Step 4: Wire the brain**

In `backend/internal/app/brain.go`, add the import `"github.com/tomassirio/PPPPv3/backend/internal/alerts"` (first of the module imports).

Replace:

```go
	turfSvc := turf.New(db, runsSvc, pibsSvc)
	runsSvc.Strength = turfSvc.Strength
```

with (the hub moves up: alerts push on it, and `OnFlip` must be set before `turfSvc.Loop` starts):

```go
	hub := live.New()
	mailer := alerts.Mailer{On: cfg.MailEnabled, Host: cfg.MailHost, Port: cfg.MailPort,
		Username: cfg.MailUsername, Password: cfg.MailPassword, From: cfg.MailFrom}
	go mailer.LogCheck() // the start check: logs, never stops the brain
	alertsSvc := alerts.New(db, pibsSvc, hub.Send)
	alertsSvc.Send, alertsSvc.Link, alertsSvc.Every, alertsSvc.Retention = mailer.Send, cfg.PublicURL, cfg.MailEvery, cfg.AlertsRetention
	go alertsSvc.Loop(ctx)
	turfSvc := turf.New(db, runsSvc, pibsSvc)
	runsSvc.Strength = turfSvc.Strength
	turfSvc.OnFlip = flipAlerts(runsSvc, alertsSvc) // "Aqua took Route 104" to the side that held it
```

Delete the later line `hub := live.New()` (just before `groundSvc := ground.New(hub.Send, cartsSvc)`).

In the `handlers{...}` literal, after `ground: ground.Handlers{S: groundSvc},`:

```go
		alerts: alerts.Handlers{S: alertsSvc, PibOf: pibOf},
```

- [ ] **Step 5: Add the routes**

In `backend/internal/app/routes.go`, add the import `"github.com/tomassirio/PPPPv3/backend/internal/alerts"`. In `type handlers struct`, after `live   http.HandlerFunc`:

```go
	alerts alerts.Handlers
```

After the sprites route:

```go

	// The bell and email alerts
	signedIn("GET /api/v1/alerts", h.alerts.List)                 // ?before=<id>: newest first, with the unread count
	signedIn("POST /api/v1/alerts/read", h.alerts.Read)           // {"upTo": id}
	signedIn("PUT /api/v1/me/email-alerts", h.alerts.EmailAlerts) // {"on": true}
```

- [ ] **Step 6: Document the module**

In `docs/architecture.md`, in the module table after the `ground` row:

```markdown
| `alerts` | The bell: alerts (DMs, mentions, zones a side lost, stain reactions) in Postgres with a read mark, pushed on the live socket; the Brevo mailer, its start check and the email digest | `platform`, `pibs` |
```

Replace the `turf` row with:

```markdown
| `turf` | Zones' points ledger, the daily tick (21:00 Buenos Aires by default; `PPPP_TURF_TICK`, `PPPP_TURF_TZ`) (decay, holders, the week), each zone's look at the tick, each side's strength and handicap, the turf and team APIs, `OnFlip` after a tick (each zone a side lost) | `platform`, `gen3`, `runs`, `pibs` |
```

Change the sentence under the table to: "`backend/internal/arch_test.go` enforces the "may import" column for `platform`, `emu`, `wire`, `fleet`, `worker`, `feed`, `turf`, `ground`, `alerts` and `gen3`, and that only `cmd/` imports `app`."

- [ ] **Step 7: Run the whole backend**

Run: `cd backend && gofmt -l . && go vet ./... && go test -count=1 ./...`
Expected: no gofmt or vet output; every package `ok` (ROM tests skip without `PPPP_TEST_ROMS`; Docker must run).

- [ ] **Step 8: Commit**

```bash
git add backend/internal/app/alerts.go backend/internal/app/alerts_test.go backend/internal/app/brain.go backend/internal/app/routes.go docs/architecture.md
git commit -m "app: wire alerts, zone flips and the mailer's start check"
```

---

### Task 10: Whole check, manual run, PR

**Files:** none new.

**Interfaces:**
- Consumes: everything above.
- Produces: a PR.

- [ ] **Step 1: Every test**

Run:

```bash
cd backend && gofmt -l . && go vet ./... && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./...
cd ../frontend && npm run check && npm test
cd .. && helm lint chart
```

Expected: no gofmt or vet output; every Go package `ok`; svelte-check `0 ERRORS`; `# fail 0`; `1 chart(s) linted, 0 chart(s) failed`.

- [ ] **Step 2: Run it locally, mail off**

```bash
docker compose up -d
cd backend && set -a && . ../.env && set +a && PPPP_DEV_LOGIN=true go run ./cmd/pppp3 brain
cd frontend && npm run dev -- --host 127.0.0.1 --port 5173
```

Expected in the brain's log: `mail is off (PPPP_MAIL_ENABLED): alert emails are only logged`.

Sign in as a Pib through the dev login (`http://127.0.0.1:5173/api/v1/auth/dev?email=a@x.io&admin=true`), start a run, open `/settings` and tick "Email me my unread alerts". Make a flip alert by hand (the tick does it for real at 21:00):

```bash
docker compose exec postgres psql -U pppp3 pppp3 -c "INSERT INTO alerts (pib, kind, text, ref, at) SELECT id, 'flip', 'Aqua took Route 104', 'route-104', now() - interval '6 minutes' FROM pibs WHERE email = 'a@x.io'"
```

Expected: after a page reload the bell shows `1` (rail and phone top bar); within a minute the brain logs `mail off: not sent to=a@x.io subject="PPPPv3: 1 unread alert" body=...`; opening `/alerts` lists it and the badge goes. A live alert (an `Add` from a flip or, after plan 2, a DM) pops a bubble top right for 8 s.

- [ ] **Step 3: The start check against Brevo (the user, with the key)**

The user (not Claude: the key is never handled by Claude) runs, with their Brevo SMTP key in their own shell:

```bash
cd backend && set -a && . ../.env && set +a && PPPP_MAIL_ENABLED=true PPPP_MAIL_USERNAME=a39a49001@smtp-brevo.com go run ./cmd/pppp3 brain
```

with `PPPP_MAIL_PASSWORD` set in `.env` (gitignored). Expected: `SMTP smtp-relay.brevo.com:587 as a39a49001@smtp-brevo.com: connected`. With a wrong key: `... not connected err="login: ... (for Brevo the password is an SMTP key, not the account password)"`, and the brain keeps running. Repeating Step 2's insert then mails the digest to the Pib's address.

- [ ] **Step 4: Before merging: the secret**

The user adds the key `PPPP_MAIL_PASSWORD` (the Brevo SMTP key) to the Secret `ppppv3-backend-env` in turing-pi-server (sops), and that change is deployed first. Without it the brain logs `PPPP_MAIL_PASSWORD is empty, alert emails will fail` and digests fail and retry (logged, `pppp_emails_total{result="failed"}`); nothing else breaks.

- [ ] **Step 5: Push and open the PR**

```bash
git push -u origin feat/social-alerts
gh pr create --title "Social 3: alerts and email" --body "$(cat <<'EOF'
Social plan 3 (docs/superpowers/plans/2026-12-08-social-3-alerts.md):

- alerts: the bell (dm, mention, flip, stain) in Postgres with a read mark, pushed on /ws/live; GET /api/v1/alerts, POST /api/v1/alerts/read, PUT /api/v1/me/email-alerts
- email digest: opt-in per Pib, every minute, unread alerts older than 5 min, at most one mail per PPPP_MAIL_EVERY; Brevo relay through net/smtp + STARTTLS; start check logs, never stops the brain; pppp_emails_total
- turf.OnFlip after a tick commits; runs.OnSide; "Aqua took Route 104" to every Pib of the side that held it
- frontend: bell slot with badge, phone top-bar bell, two-bubble stack, /alerts, /settings (email toggle)
- chart: mail and retention settings in brain.settings; mail off in values-local.yaml
- hooks for parallel plans: alerts.Service.Add for plan 5's stain alert; app.mentionAlerts for plan 2's chat.Service.OnMention (wired when plan 2 merges)

Needs before merge: PPPP_MAIL_PASSWORD (Brevo SMTP key) in ppppv3-backend-env (turing-pi-server sops).

🤖 Generated with [Claude Code](https://claude.com/claude-code)
EOF
)"
```

Do not merge: the `test` check must go green and the user merges.

---

### Task 11: After plan 2 merges: DMs and mentions ring the bell

Do this once plan 2 (chat) is on this branch's base (or in the PR that merges second). Plan 2
exposes `chat.Service.OnMention func(to int64, from, ch, text string, id int64)` and builds
`chatSvc` in `RunBrain`.

**Files:**
- Modify: `backend/internal/app/brain.go`

**Interfaces:**
- Consumes: `chat.Service.OnMention` (plan 2); `app.mentionAlerts` (Task 9).
- Produces: `dm` and `mention` alerts for every Pib a line reaches.

- [ ] **Step 1: Wire it**

In `backend/internal/app/brain.go`, on the line after plan 2's `chatSvc := chat.New(...)` (alertsSvc already exists above it):

```go
	chatSvc.OnMention = mentionAlerts(alertsSvc) // DMs and mentions ring the bell
```

- [ ] **Step 2: Run the whole backend**

Run: `cd backend && gofmt -l . && go vet ./... && go test -count=1 ./...`
Expected: no output from gofmt or vet; every package `ok`.

- [ ] **Step 3: Check by hand**

Two Pibs (dev login, two browser profiles): B sends A a DM, then `@A` in Everyone. Expected: A's bell counts 2, `/alerts` shows "B: ..." (DM) and "B mentioned you in Everyone"; off `/play` both pop as bubbles, on `/play` only plan 2's edge bubbles show.

- [ ] **Step 4: Commit**

```bash
git add backend/internal/app/brain.go
git commit -m "app: DMs and mentions ring the bell"
```
