# Social 2: Chat Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Pibs talk to each other in four channels (team, all, dm, say) from a chat panel on `/play`,
with handles, `@mentions`, admin mutes and deletes, bubbles over the ghosts and edge bubbles for DMs
and mentions.

**Architecture:** A new `chat` module stores lines in Postgres (`messages`), works out who each line
reaches (the side's Pibs from `runs.ActiveSides`, everyone, the DM pair, or the map's Pibs from
`ground.Near`) and pushes it to them on plan 1's `/ws/live` hub; mentions are parsed on the server
and only ping Pibs who receive the line. Each ping (a DM's receiver, a mentioned Pib) goes out
through `chat.Service.OnPing`, the hook plan 3 (alerts) consumes in `app`. Handles live in `pibs`
(made by a database trigger at insert, changed in Settings), and so do admin mutes. The frontend
gains one pure module (`chat.ts`: commands, mentions, the @ list, which lines bubble), the panel, the
bubbles overlay, a Settings page and the admin's mute list.

**Tech Stack:** Go 1.26 (pgx, go-redis `SET NX PX`, testcontainers via `internal/testkit`), SvelteKit
3 / Svelte 5 runes (TS, `node --test`), Helm.

Spec: `docs/superpowers/specs/2026-12-08-social-design.md` (plan 2 of its "Plans" section: "handles,
`chat`, mentions, mute and delete, chat panel, bubbles and edge bubbles. Exposes a mention/DM hook;
plan 3 consumes it through `app`"). Plan 1 (`2026-12-08-social-1-live.md`) is built on this branch:
`platform/live`, `ground` positions, ghosts, `hello`, the chart's settings ConfigMap.

## Global Constraints

Copied from the spec and CLAUDE.md; every task's requirements include these.

- Lazy rules (CLAUDE.md): stdlib before a dependency, no interface with one implementation, no config before it varies; deliberate shortcuts carry a `ponytail:` comment naming the ceiling.
- Module rules: `docs/architecture.md`, enforced by `backend/internal/arch_test.go`. `chat` may import `platform`, `pibs`, `runs` (spec, "Modules"). It never imports `ground` or `platform/live` state directly: `app` hands it functions.
- Storage rule: "lose it and it hurts → Postgres; rebuildable → Redis". Lines in Postgres; rate limits in Redis (`rl:chat:<pib>`, `rl:mass:<pib>`).
- Channels: "`team` (your side, the default), `all`, `dm` (any two Pibs, across sides too) and `say` (nearby: everyone on your map, both sides)."
- | Channel | Who reads it | History |
  | --- | --- | --- |
  | `team` | Pibs whose active run is on that side | kept |
  | `all` | everyone | kept |
  | `dm` | the two Pibs | kept |
  | `say` | Pibs on the sender's map key at that moment | stored for moderation, never replayed: you heard it or you didn't |
- "**Text:** 1 to `PPPP_CHAT_MAX_LEN` runes (300), UTF-8, emoji fine, control characters stripped. The client turns `/all …`, `/say …` and `/dm @handle …` into the channel; the server only takes `{ch, to, text}`."
- "**Handles:** mentions need a unique, spaceless name. `pibs.handle`: `[A-Za-z0-9_]{2,16}`, unique case-insensitively, made from the Google first name at sign-up (a digit appended on clashes), backfilled the same way. A Pib changes it in Settings (`PUT /api/v1/me/handle`, same rules). `team` and `all` are reserved. Shown uppercase like the canvas (`@JO`)."
- "**Mentions** are parsed on the server. A mention alerts only Pibs who receive the line: `@all` in the team channel reaches the team, `@JOSE` (Magma) in Aqua's team channel alerts nobody, `@x` in `say` alerts x only if x is on the map. Any Pib may use `@team` and `@all`, at most once per `PPPP_MASS_MENTION_EVERY` (10 m); past that the line is sent without the pings."
- "**Rate limit:** one line per Pib per `PPPP_CHAT_EVERY` (1 s), Redis `SET NX PX`."
- "**Delete:** own lines, or any line by an admin: soft delete (`deleted_at`, `deleted_by`), gone from reads, pushed live as `del`. The row stays until retention." No editing.
- "**Mute:** admins mute a Pib for 10 m, 1 h or 1 d (presets, as in v2; `pibs.muted_until`). A muted Pib reads everything and plays on; sending lines and leaving notes answer `403 muted until …`."
- "**Retention:** an hourly job hard-deletes lines older than `PPPP_CHAT_RETENTION` (180 d; 0 = forever)."
- "**Bubbles (frontend, `/play`).** A line from a Pib with a ghost: a bubble over their name tag, one per Pib, the newest replaces, ~5 s. A DM or a mention: an edge bubble with the name, two at most, 8 s, newest on top (canvas NotifyDesk)."
- Settings: "All tunables are flat `PPPP_*` variables read once in `platform/config`"; the chart's `brain.settings` holds them. Plan 2 reads `PPPP_CHAT_MAX_LEN` (300), `PPPP_CHAT_EVERY` (1s), `PPPP_MASS_MENTION_EVERY` (10m), `PPPP_CHAT_RETENTION` (4320h; 0 = forever). "Durations use Go's `time.ParseDuration`." "The browser gets the limits it needs (chat length) in the live socket's `hello`."
- Data: "`pibs.handle` text, unique on `lower(handle)`; `pibs.muted_until` timestamptz, nullable; `messages`: id, pib, ch (`team`/`all`/`dm`/`say`), side (team), to_pib (dm), map (say), text, at, deleted_at, deleted_by; indexes per channel by id". "One migration per plan, numbers at merge."
- HTTP: `GET /api/v1/chat?ch=team|all|dm&with=&before=` "50 lines, newest first (no `say`)"; `GET /api/v1/chat/dms`; `POST /api/v1/chat {ch, to, text} → 201 the line`; `DELETE /api/v1/chat/{id}` "own line, or admin"; `GET /api/v1/people` "[{pib, handle, name, side, online}] for @ and DMs"; `PUT /api/v1/me/handle {handle}`; `POST /api/v1/admin/pibs/{pib}/mute` "admin; {for: "10m"|"1h"|"24h"}, "0" unmutes".
- `/ws/live` out: `line` "id, ch, from {pib, handle, side}, to, text, mentions, at"; `del` "id"; `hello` gains the limits and `muted_until`. "Sending stays on HTTP (CSRF, status codes); the socket only listens."
- Errors: "Empty, too long, unknown channel, unknown DM target → `400`"; "Handle taken or malformed → `409` / `400`"; "Muted → `403` with the end time"; "Too fast → `429` with when"; "Reading another side's team; deleting someone else's line → `403`".
- Testing: "**chat** (testcontainers): channel read rules (DM pair, `say` not listed), mention reach (team-only, `say` on map, mass-mention limit), handle change, rate limit, mute, delete, retention." "**frontend** (`node --test`): command parsing (`/all`, `/say`, `/dm @x`), mention highlighting."
- "Motion stops with `prefers-reduced-motion`." Phones: page height from `100dvh`/`100svh` in CSS, never measured in JS; the overlay is placed in percentages and sized with `cqw`.
- Frontend: every call to the brain is a named function in `src/lib/api.ts`; URLs live in `backend/internal/app/routes.go`.
- Chart workloads are StatefulSets, never Deployments (this plan adds only settings keys).
- Stay inside plan 2: no alerts table, bell, email, notes, stains, footprints or going dark. Plans 3, 4 and 5 are built in parallel on their own branches.

## Decisions this plan makes (spec gaps)

- **Handles are made by the database.** Migration 0007 adds `pib_handle(name)` (first word of the
  name, ASCII letters, digits and `_`, cut to 14 so a number fits; `Pib` when under 2 characters;
  `2`, `3`, ... appended while the handle is taken or reserved) and a `BEFORE INSERT` trigger that
  fills `handle` when it is NULL. Every way a Pib is born (`Approve`, the dev login's `Ensure`,
  `SeedAdmins`) gets one without Go changes, and the backfill uses the same function. `ponytail:` two
  sign-ups with the same first name in the same instant: the second insert fails once.
- **The ghost's tag** is the handle from now on (`ground.Who.Handle = pib.Handle`); plan 1's
  `app.tagOf` and its test go. A changed handle shows on your ghost after your next `/play` open
  (`ground.Who` is set when the play socket opens).
- **`messages.side` is the sender's side when sent, on every line** (NULL without a run), not only on
  team lines: team reads filter on it and every line shows its sender's colour in history without
  asking `runs` for old sides.
- **`line.to` is `{pib, handle}` or null;** `POST /api/v1/chat`'s `to` is a handle (what `/dm @x`
  gives), `GET /api/v1/chat`'s `with` is a Pib id (stable across renames).
- **`line.mentions` is the ids of the Pibs the line pinged** (after reach and the mass limit), so the
  client knows when to show an edge bubble. History lines carry `[]`; the panel highlights mentions
  from the text (`chat.ts` `namesMe`).
- **`GET /api/v1/chat/dms` has no `unread`.** The spec's Data has no read marks for DMs; unread DMs are
  plan 3's bell (each DM is an alert with `read_at`). The list is the other Pib and the last line.
- **Wait answers are JSON `{"error", "until"}`**: `403 {"error": "you are muted", "until": ...}` and
  `429 {"error": "slow down", "until": ...}`. The browser formats the time in the Pib's zone.
- **`say` with no position** (not playing, a map with no key, a link room) is `409 "stand somewhere
  first"`, the notes' answer for the same case. **`team` without a run** is `403 "pick a side first"`
  for reading and sending. Team reads always read the reader's current side, so "another side's team"
  cannot be asked for.
- **Validation before the rate limit:** a refused line does not use up the second.
- **`del` goes to every Pib** with the site open; the id means nothing to those who never got the line.
- **`/api/v1/people` also carries `mutedUntil`** while a mute runs: the admin page's mute list reads it.
- **`hello`'s new fields are camelCase** like the rest of the API: `me.mutedUntil`, `limits.chatMaxLen`.
- **Where the panel lives:** in `/play`'s side panel, above the trainer card (on narrow screens the
  side panel already goes under the Game Boy). No `/chat` route.
- **Edge bubbles sit top left** of the screen: the top right already holds the earnings toasts.
  Plan 3 builds the site-wide alert bubbles; these are `/play`'s.
- **Settings page:** plan 2 creates `/settings` with one component per section (`HandleForm`). Plans 3
  (email toggle) and 5 (Go dark) add one line each; whoever merges second keeps both.
- **Migration number:** `0007_chat.sql`. `postgres.Migrate` records file names, so two plans both
  using 0007 still apply; renumber to the next free number at merge if the order matters to anyone.

## Interfaces other plans use

Exposed by plan 2 (exact signatures):

- `chat.Service.OnPing func(ctx context.Context, pib int64, kind string, l chat.Line)`: set by `app`
  (plan 3: `chatSvc.OnPing = func(ctx context.Context, pib int64, kind string, l chat.Line) { ... alerts.Add ... }`).
  Called synchronously in `Post` after the line is stored and pushed; `kind` is `"dm"` (the DM's
  receiver) or `"mention"` (each Pib the mentions reach); one call per Pib and line (a DM's receiver
  mentioned in it gets only `"dm"`); never the sender. `chat.Line` carries everything an alert's text
  needs: `l.ID`, `l.Ch` (`chat.Team`, `chat.All`, `chat.DM`, `chat.Say`), `l.From.Handle`, `l.Text`.
- `pibs.Pib.Handle string`, `pibs.Pib.MutedUntil *time.Time`, `func (p pibs.Pib) Muted(now time.Time) bool`
  (plan 4: muted Pibs leave no notes; plans 3 and 5: handles in alert texts).
- `func (s *pibs.Service) All(ctx context.Context) ([]pibs.Pib, error)`.
- `func (s *runs.Service) ActiveSides(ctx context.Context) (map[int64]runs.Side, error)`: every Pib's
  side by active run (plan 3's `runs.OnSide` can be a filter over it).
- `func (h *live.Hub) Online(pib int64) bool`.
- `func (s *ground.Service) Near(pib int64) (key string, pibs []int64)`.
- Frontend: `live.listen(fn: (m: Line | Del) => void): () => void` in `live.svelte.ts`; `WaitError`
  (`status`, `until`) thrown by `api.ts` for any answer with an `until` (plan 5's dark `429` too);
  `routes/settings/+page.svelte` (one `<section class="win">` per setting).

Consumed from plan 1: `live.Hub.Send`, `live.Hub.Handler`, `ground.Service` (`Playing`, `Who`),
`app.hello`, `brain.settings` in `chart/values.yaml`, `Ghosts.svelte`'s screen maths in `ghosts.ts`.

## Shared files: the rows this plan adds

- `backend/internal/app/routes.go`: fields `chat chat.Handlers`, `me pibs.Handlers`; six `signedIn`
  rows under "// Chat" and one `admin` row (mute).
- `backend/internal/app/brain.go`: the `chatSvc` block after `consoles.OnWhere`, `ground.Who{Handle: me.Handle}`,
  `hello(..., cfg.ChatMaxLen)`, the `chat`/`me` handlers, `meOf`.
- `backend/internal/app/live.go`: `hello` gains `chatMaxLen`, `me.handle` from `pibs`, `me.mutedUntil`,
  `limits`; `tagOf` goes (and `live_test.go`).
- `backend/migrations/0007_chat.sql` (new; see above).
- `backend/internal/arch_test.go`: the `internal/chat` row.
- `backend/internal/platform/config/config.go`: a "Chat (social plan 2)" block of four fields after a
  blank line (so the existing fields keep their alignment) and their four reads.
- `chart/values.yaml` `brain.settings`: `PPPP_CHAT_MAX_LEN`, `PPPP_CHAT_EVERY`,
  `PPPP_MASS_MENTION_EVERY`, `PPPP_CHAT_RETENTION`.
- `docs/architecture.md`: the `chat` row, `pibs` row, the hub's `Online`, the arch test sentence.
- Frontend: `src/lib/api.ts` (types and functions), `src/lib/live.svelte.ts` (`listen`),
  `src/routes/+layout.svelte` (Settings link), `src/routes/play/+page.svelte` (`<Chat />`, `<Bubbles />`),
  `src/routes/admin/+page.svelte` (the Pibs section).

## Waves

Tasks in one wave touch disjoint files and can run in parallel; a wave starts when the previous one
is merged into the branch.

| Wave | Tasks | Needs |
| --- | --- | --- |
| 1 | 1 (migration, handles, mute), 2 (`runs.ActiveSides`), 3 (`live.Online`, `ground.Near`), 4 (settings), 5 (`chat.ts`), 6 (`api.ts`, `live.listen`) | nothing |
| 2 | 7 (chat: sending), 8 (chat panel), 9 (Settings, admin mute) | 7: Tasks 1, 2. 8, 9: Tasks 5, 6 |
| 3 | 10 (chat: reading, HTTP), 11 (bubbles) | 10: Task 7. 11: Tasks 5, 6, 8 |
| 4 | 12 (app wiring, docs) | 1, 3, 4, 10 |
| 5 | 13 (whole check, by hand, PR) | all |

Files per task (no two tasks of a wave share one): 1 `migrations/0007_chat.sql`, `pibs/*`;
2 `runs/sides*.go`; 3 `platform/live/*`, `ground/near*.go`; 4 `platform/config/*`, `chart/values.yaml`;
5 `frontend/src/lib/chat*.ts`; 6 `frontend/src/lib/api.ts`, `live.svelte.ts`;
7 `chat/chat*.go`, `internal/arch_test.go`; 8 `frontend/src/lib/Chat.svelte`, `routes/play/+page.svelte`;
9 `frontend/src/lib/HandleForm.svelte`, `icons.ts`, `routes/settings/*`, `routes/+layout.svelte`, `routes/admin/*`;
10 `chat/read*.go`, `chat/http*.go`; 11 `frontend/src/lib/Bubbles.svelte`, `routes/play/+page.svelte`;
12 `app/*`, `docs/architecture.md`.

## File Structure

Backend (`backend/`):

- `migrations/0007_chat.sql` (create): `pib_handle`, the handle trigger and backfill, `pibs.muted_until`, `messages`.
- `internal/pibs/pibs.go` (modify): `Pib.Handle`, `Pib.MutedUntil`, `Pib.Muted`, `All`, `SetHandle`, `Mute`, `ErrBadHandle`, `ErrHandleTaken`.
- `internal/pibs/http.go` (modify): `Handlers.SetHandle`, `AdminHandlers.Mute`.
- `internal/runs/sides.go` (create): `ActiveSides`.
- `internal/platform/live/live.go` (modify): `Online`.
- `internal/ground/near.go` (create): `Near`.
- `internal/platform/config/config.go` (modify): the four chat settings.
- `internal/chat/chat.go` (create): channels, `Line`, `Post`, mentions, rate limits, `Delete`, `Prune`, `Loop`, `OnPing`.
- `internal/chat/read.go` (create): `History`, `DMs`, `People`.
- `internal/chat/http.go` (create): `Handlers` and the one error mapping.
- `internal/arch_test.go` (modify): the `chat` row.
- `internal/app/brain.go`, `routes.go`, `live.go` (modify); `live_test.go` (delete).

Frontend (`frontend/src/`):

- `lib/chat.ts` (create): `parseCommand`, `segments`, `namesMe`, `completions`, `complete`, `bubbleOf`. Pure, tested.
- `lib/api.ts` (modify): `Line`, `Del`, `Person`, `Conversation`, `Channel`, `WaitError`, the chat calls.
- `lib/live.svelte.ts` (modify): `listen`.
- `lib/Chat.svelte` (create): the panel. `lib/Bubbles.svelte` (create): ghost and edge bubbles.
- `lib/HandleForm.svelte`, `routes/settings/+page.svelte` (create); `routes/+layout.svelte`, `lib/icons.ts`, `routes/admin/+page.svelte`, `routes/play/+page.svelte` (modify).

Chart: `chart/values.yaml` (modify). Docs: `docs/architecture.md` (modify).

---

### Task 1: Handles and mutes in `pibs`, and the migration

**Files:**
- Create: `backend/migrations/0007_chat.sql`
- Modify: `backend/internal/pibs/pibs.go`, `backend/internal/pibs/http.go`
- Test: `backend/internal/pibs/pibs_test.go`, `backend/internal/pibs/http_test.go`

**Interfaces:**
- Consumes: nothing new.
- Produces:
  - `pibs.Pib` gains `Handle string` (`json:"handle"`) and `MutedUntil *time.Time` (`json:"mutedUntil,omitempty"`); `func (p Pib) Muted(now time.Time) bool`
  - `var ErrBadHandle, ErrHandleTaken error`
  - `func (s *Service) All(ctx context.Context) ([]Pib, error)`: every Pib, by `lower(handle)`
  - `func (s *Service) SetHandle(ctx context.Context, id int64, handle string) (Pib, error)`: `ErrBadHandle` (shape or `team`/`all`), `ErrHandleTaken`
  - `func (s *Service) Mute(ctx context.Context, id int64, d time.Duration) (Pib, error)`: `d == 0` lifts it; `ErrNotFound`
  - `type Handlers struct { S *Service; PibOf func(context.Context) int64 }`, `func (h Handlers) SetHandle(w, r)`: `PUT {handle}` → 200 the Pib, 400, 409
  - `func (h AdminHandlers) Mute(w, r)`: path value `pib`, body `{"for": "10m"|"1h"|"24h"|"0"}` → 200 the Pib, 400, 404
  - Tables: `pibs.handle` (NOT NULL, unique on `lower(handle)`), `pibs.muted_until`, `messages` (used from Task 7).

- [ ] **Step 1: Write the failing tests**

Add to `backend/internal/pibs/pibs_test.go` (imports gain `"slices"` and `"time"`):

```go
func TestHandles(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	made := map[string]string{}
	for email, name := range map[string]string{
		"a@x.io": "Ana López", "b@x.io": "ana maría", "c@x.io": "Tomás Sirio", "d@x.io": "Ñ", "e@x.io": "Team Rocket",
		"f@x.io": "Maximiliano-Augustus Long",
	} {
		p, err := s.Ensure(ctx, email, name)
		if err != nil {
			t.Fatal(err)
		}
		made[email] = p.Handle
	}
	if made["a@x.io"] == made["b@x.io"] || !strings.EqualFold(made["a@x.io"][:3], "ana") || !strings.EqualFold(made["b@x.io"][:3], "ana") {
		t.Fatalf("clash not numbered: %v", made)
	}
	for email, want := range map[string]string{"c@x.io": "Toms", "d@x.io": "Pib", "e@x.io": "Team2", "f@x.io": "MaximilianoAug"} {
		if made[email] != want {
			t.Errorf("%s: handle %q, want %q", email, made[email], want)
		}
	}
	if again, _ := s.Ensure(ctx, "a@x.io", "Ana López"); again.Handle != made["a@x.io"] {
		t.Fatalf("signing in again changed the handle: %q", again.Handle)
	}

	a, _ := s.ByEmail(ctx, "a@x.io")
	for _, bad := range []string{"x", "has space", "seventeen_chars_x", "ALL", "team", "jö"} {
		if _, err := s.SetHandle(ctx, a.ID, bad); !errors.Is(err, pibs.ErrBadHandle) {
			t.Errorf("SetHandle(%q) = %v", bad, err)
		}
	}
	if _, err := s.SetHandle(ctx, a.ID, strings.ToUpper(made["b@x.io"])); !errors.Is(err, pibs.ErrHandleTaken) {
		t.Fatalf("taken, other case: %v", err)
	}
	if p, err := s.SetHandle(ctx, a.ID, "JO_99"); err != nil || p.Handle != "JO_99" {
		t.Fatalf("set: %+v %v", p, err)
	}
	all, err := s.All(ctx)
	byHandle := func(a, b pibs.Pib) int { return strings.Compare(strings.ToLower(a.Handle), strings.ToLower(b.Handle)) }
	if err != nil || len(all) != 6 || !slices.IsSortedFunc(all, byHandle) {
		t.Fatalf("all: %+v %v", all, err)
	}
}

func TestMute(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "A")
	if a.Muted(time.Now()) {
		t.Fatal("new Pib muted")
	}
	p, err := s.Mute(ctx, a.ID, time.Hour)
	if err != nil || !p.Muted(time.Now()) || p.Muted(time.Now().Add(61*time.Minute)) {
		t.Fatalf("mute 1h: %+v %v", p, err)
	}
	if p, _ := s.Mute(ctx, a.ID, 0); p.Muted(time.Now()) || p.MutedUntil != nil {
		t.Fatalf("unmute: %+v", p)
	}
	if _, err := s.Mute(ctx, 999, time.Hour); !errors.Is(err, pibs.ErrNotFound) {
		t.Fatalf("unknown: %v", err)
	}
}
```

Add to `backend/internal/pibs/http_test.go` (imports gain `"strconv"`):

```go
func TestSetHandleAndMute(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "Ana")
	b, _ := s.Ensure(ctx, "b@x.io", "Bea")
	call := func(f http.HandlerFunc, pib, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("PUT", "/", strings.NewReader(body))
		r.SetPathValue("pib", pib)
		w := httptest.NewRecorder()
		f(w, r)
		return w
	}
	h := pibs.Handlers{S: s, PibOf: func(context.Context) int64 { return a.ID }}
	for body, code := range map[string]int{`{"handle":"JO"}`: 200, `{"handle":"Bea"}`: 409, `{"handle":"x"}`: 400, `{"nope":1}`: 400} {
		if w := call(h.SetHandle, "", body); w.Code != code {
			t.Errorf("handle %s = %d %s, want %d", body, w.Code, w.Body, code)
		}
	}
	ah := pibs.AdminHandlers{S: s}
	id := strconv.FormatInt(b.ID, 10)
	for _, c := range []struct {
		pib, body string
		code      int
	}{
		{id, `{"for":"1h"}`, 200}, {id, `{"for":"2h"}`, 400}, {"x", `{"for":"1h"}`, 400}, {"999", `{"for":"10m"}`, 404}, {id, `{"for":"0"}`, 200},
	} {
		if w := call(ah.Mute, c.pib, c.body); w.Code != c.code {
			t.Errorf("mute %s %s = %d %s, want %d", c.pib, c.body, w.Code, w.Body, c.code)
		}
	}
	if p, _ := s.ByID(ctx, b.ID); p.MutedUntil != nil {
		t.Fatalf("still muted: %+v", p)
	}
}
```

- [ ] **Step 2: Run them to verify they fail**

Run: `cd backend && go test -count=1 ./internal/pibs`
Expected: FAIL to build: `p.Handle undefined`, `s.SetHandle undefined`, `s.Mute undefined`, `undefined: pibs.Handlers`.

- [ ] **Step 3: Write the migration**

`backend/migrations/0007_chat.sql`:

```sql
-- Social plan 2 (chat). Renumber to the next free number at merge if 0007 is taken by then: names,
-- not numbers, are what schema_migrations records, so only the order among unshipped files matters.

-- Handles: what @mentions and name tags use. Made from the first word of the name (ASCII letters,
-- digits, _), a number appended on a clash; a Pib changes theirs in Settings (pibs.SetHandle).
CREATE FUNCTION pib_handle(name text) RETURNS text LANGUAGE plpgsql AS $$
DECLARE
    base text := left(regexp_replace(split_part(btrim(name), ' ', 1), '[^A-Za-z0-9_]', '', 'g'), 14);
    h    text;
    n    int := 1;
BEGIN
    IF length(base) < 2 THEN
        base := 'Pib';
    END IF;
    h := base;
    WHILE lower(h) IN ('team', 'all') OR EXISTS (SELECT 1 FROM pibs WHERE lower(handle) = lower(h)) LOOP
        n := n + 1;
        h := base || n;
    END LOOP;
    RETURN h;
END $$;

ALTER TABLE pibs
    ADD COLUMN handle text,
    ADD COLUMN muted_until timestamptz;

DO $$
DECLARE r record;
BEGIN
    FOR r IN SELECT id, name FROM pibs ORDER BY id LOOP
        UPDATE pibs SET handle = pib_handle(r.name) WHERE id = r.id;
    END LOOP;
END $$;

ALTER TABLE pibs
    ALTER COLUMN handle SET NOT NULL,
    ADD CONSTRAINT pibs_handle_check CHECK (handle ~ '^[A-Za-z0-9_]{2,16}$' AND lower(handle) NOT IN ('team', 'all'));
CREATE UNIQUE INDEX pibs_handle_key ON pibs (lower(handle));

-- Every new Pib gets one, whoever inserts it (sign-up, the dev login, seeded admins).
-- ponytail: two sign-ups with the same first name at the same instant: the second fails its insert
-- on the unique index and signs in again; a retry loop if it ever happens.
CREATE FUNCTION pibs_handle() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.handle IS NULL THEN
        NEW.handle := pib_handle(NEW.name);
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER pibs_handle BEFORE INSERT ON pibs FOR EACH ROW EXECUTE FUNCTION pibs_handle();

-- Chat lines. side: the sender's side when sent (NULL without a run); team lines are read by it.
-- to_pib: a DM's receiver. map: where a say was said (kept for moderation, never read back).
CREATE TABLE messages (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pib_id     bigint NOT NULL REFERENCES pibs (id),
    ch         text NOT NULL CHECK (ch IN ('team', 'all', 'dm', 'say')),
    side       text CHECK (side IN ('magma', 'aqua')),
    to_pib     bigint REFERENCES pibs (id),
    map        text,
    text       text NOT NULL,
    at         timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    deleted_by bigint REFERENCES pibs (id),
    CHECK (ch <> 'team' OR side IS NOT NULL),
    CHECK ((ch = 'dm') = (to_pib IS NOT NULL)),
    CHECK ((ch = 'say') = (map IS NOT NULL))
);
CREATE INDEX messages_team ON messages (side, id) WHERE ch = 'team';
CREATE INDEX messages_all ON messages (id) WHERE ch = 'all';
CREATE INDEX messages_dm ON messages (least(pib_id, to_pib), greatest(pib_id, to_pib), id) WHERE ch = 'dm';
CREATE INDEX messages_at ON messages (at);
```

- [ ] **Step 4: Handles and mutes in `pibs.go`**

In `backend/internal/pibs/pibs.go`, the imports gain `"regexp"` and `"github.com/jackc/pgx/v5/pgconn"`.
`Pib` and the errors become:

```go
type Pib struct {
	ID         int64      `json:"id"`
	Email      string     `json:"email"`
	Name       string     `json:"name"`
	Role       Role       `json:"role"`
	DefectedAt *time.Time `json:"defectedAt,omitempty"` // last side switch: the Defector tag
	Handle     string     `json:"handle"`               // for @mentions and name tags; unique, case-blind
	MutedUntil *time.Time `json:"mutedUntil,omitempty"` // an admin's mute: no chat lines, no notes
}

// Muted says whether the Pib may not send lines or leave notes at now.
func (p Pib) Muted(now time.Time) bool { return p.MutedUntil != nil && now.Before(*p.MutedUntil) }
```

```go
var (
	ErrNotFound    = errors.New("pib not found")
	ErrBadHandle   = errors.New("a handle is 2 to 16 letters, digits or _")
	ErrHandleTaken = errors.New("that handle is taken")
)
```

`cols` and `scan` read the two new columns:

```go
const cols = "id, email, name, role, defected_at, handle, muted_until"

func scan(row pgx.Row) (Pib, error) {
	var p Pib
	err := row.Scan(&p.ID, &p.Email, &p.Name, &p.Role, &p.DefectedAt, &p.Handle, &p.MutedUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}
```

and, right after `ByEmail`, add:

```go
// All is every Pib, by handle.
func (s *Service) All(ctx context.Context) ([]Pib, error) {
	rows, err := s.db.Query(ctx, "SELECT "+cols+" FROM pibs ORDER BY lower(handle)")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Pib, error) { return scan(r) })
}

var handleRe = regexp.MustCompile(`^[A-Za-z0-9_]{2,16}$`)

// validHandle says whether h may be a handle: the shape, and not a mass mention's name.
func validHandle(h string) bool {
	return handleRe.MatchString(h) && !strings.EqualFold(h, "team") && !strings.EqualFold(h, "all")
}

// SetHandle changes a Pib's handle (new Pibs get one from their name, in the database).
func (s *Service) SetHandle(ctx context.Context, id int64, handle string) (Pib, error) {
	if !validHandle(handle) {
		return Pib{}, ErrBadHandle
	}
	p, err := scan(s.db.QueryRow(ctx, "UPDATE pibs SET handle = $2 WHERE id = $1 RETURNING "+cols, id, handle))
	if pe := (*pgconn.PgError)(nil); errors.As(err, &pe) && pe.Code == "23505" {
		return p, ErrHandleTaken
	}
	return p, err
}

// Mute keeps a Pib from sending lines and leaving notes for d from now; 0 lifts it.
func (s *Service) Mute(ctx context.Context, id int64, d time.Duration) (Pib, error) {
	var until *time.Time
	if d > 0 {
		t := time.Now().Add(d)
		until = &t
	}
	return scan(s.db.QueryRow(ctx, "UPDATE pibs SET muted_until = $2 WHERE id = $1 RETURNING "+cols, id, until))
}
```

- [ ] **Step 5: The two handlers in `http.go`**

In `backend/internal/pibs/http.go`, the imports gain `"context"`, `"strconv"` and `"time"`; append:

```go
// mutes are the admin's presets (PPPPv2's), by the "for" an admin sends; "0" lifts a mute.
var mutes = map[string]time.Duration{"10m": 10 * time.Minute, "1h": time.Hour, "24h": 24 * time.Hour, "0": 0}

// Mute takes {"for": "10m" | "1h" | "24h" | "0"} for the Pib in path value "pib".
func (h AdminHandlers) Mute(w http.ResponseWriter, r *http.Request) {
	var in struct {
		For string `json:"for"`
	}
	id, err := strconv.ParseInt(r.PathValue("pib"), 10, 64)
	if err == nil {
		err = web.Decode(r, &in)
	}
	d, ok := mutes[in.For]
	if err != nil || !ok {
		web.Error(w, http.StatusBadRequest, `mute for "10m", "1h" or "24h"; "0" unmutes`)
		return
	}
	p, err := h.S.Mute(r.Context(), id, d)
	if errors.Is(err, ErrNotFound) {
		web.Error(w, http.StatusNotFound, "no such Pib")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

// Handlers serve the signed-in Pib's own settings. PibOf gives the id of the Pib asking.
type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64
}

// SetHandle takes {"handle": "JO"}: 400 for a malformed one, 409 for a taken one.
func (h Handlers) SetHandle(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Handle string `json:"handle"`
	}
	if err := web.Decode(r, &in); err != nil {
		web.Error(w, http.StatusBadRequest, ErrBadHandle.Error())
		return
	}
	p, err := h.S.SetHandle(r.Context(), h.PibOf(r.Context()), in.Handle)
	switch {
	case errors.Is(err, ErrBadHandle):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrHandleTaken):
		web.Error(w, http.StatusConflict, err.Error())
	case err != nil:
		fail(w, err)
	default:
		web.JSON(w, http.StatusOK, p)
	}
}
```

- [ ] **Step 6: Run the tests to verify they pass**

Run: `cd backend && go test -count=1 ./internal/pibs ./internal/auth ./internal/runs ./internal/turf`
Expected: four `ok` lines (auth, runs and turf insert Pibs too: the trigger gives them handles).

- [ ] **Step 7: Commit**

```bash
git add backend/migrations/0007_chat.sql backend/internal/pibs
git commit -m "pibs: handles and admin mutes; the chat migration"
```

---

### Task 2: Every Pib's side, for chat

**Files:**
- Create: `backend/internal/runs/sides.go`
- Test: `backend/internal/runs/sides_test.go`

**Interfaces:**
- Consumes: nothing new.
- Produces: `func (s *Service) ActiveSides(ctx context.Context) (map[int64]Side, error)`: every Pib's side by their active run; a Pib with no run is absent.

- [ ] **Step 1: Write the failing test**

`backend/internal/runs/sides_test.go`:

```go
package runs_test

import (
	"context"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func TestActiveSides(t *testing.T) {
	ctx := context.Background()
	s, ps, _ := newService(t, "ruby", "sapphire")
	a, _ := ps.Ensure(ctx, "a@x.io", "a")
	b, _ := ps.Ensure(ctx, "b@x.io", "b")
	c, _ := ps.Ensure(ctx, "c@x.io", "c") // no run
	if _, err := s.Start(ctx, a.ID, "", carts.GameRuby); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Start(ctx, b.ID, "", carts.GameSapphire); err != nil {
		t.Fatal(err)
	}
	got, err := s.ActiveSides(ctx)
	if err != nil || len(got) != 2 || got[a.ID] != runs.Magma || got[b.ID] != runs.Aqua || got[c.ID] != "" {
		t.Fatalf("active sides = %v %v", got, err)
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `cd backend && go test -count=1 -run ActiveSides ./internal/runs`
Expected: FAIL to build: `s.ActiveSides undefined`.

- [ ] **Step 3: Write the implementation**

`backend/internal/runs/sides.go`:

```go
package runs

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// ActiveSides is every Pib's side by their active run; a Pib with no run is absent. Chat reads it to
// know who a team line reaches.
func (s *Service) ActiveSides(ctx context.Context) (map[int64]Side, error) {
	rows, err := s.db.Query(ctx, "SELECT pib_id, side FROM runs WHERE active")
	if err != nil {
		return nil, err
	}
	out := map[int64]Side{}
	var pib int64
	var side Side
	_, err = pgx.ForEachRow(rows, []any{&pib, &side}, func() error { out[pib] = side; return nil })
	return out, err
}
```

- [ ] **Step 4: Run it to verify it passes**

Run: `cd backend && go test -count=1 -run ActiveSides ./internal/runs`
Expected: `ok  	github.com/tomassirio/PPPPv3/backend/internal/runs`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/runs/sides.go backend/internal/runs/sides_test.go
git commit -m "runs: every Pib's active side"
```

---

### Task 3: Who is online, who is near

**Files:**
- Modify: `backend/internal/platform/live/live.go`
- Create: `backend/internal/ground/near.go`
- Test: `backend/internal/platform/live/live_test.go`, `backend/internal/ground/near_test.go`

**Interfaces:**
- Consumes: plan 1's `live.Hub` (`join`, `leave`), `ground.Service` (`Playing`, `move`, `at`, `spot.key`), the `ground` test helpers `newOutbox`, `route101`.
- Produces:
  - `func (h *Hub) Online(pib int64) bool`: pib has a live socket open.
  - `func (s *Service) Near(pib int64) (key string, pibs []int64)`: pib's map key and every Pib on it, pib included, sorted; `"", nil` without a position or on a map with no key.

- [ ] **Step 1: Write the failing tests**

Append to `backend/internal/platform/live/live_test.go`:

```go
func TestOnline(t *testing.T) {
	h := New()
	ch := h.join(7)
	if !h.Online(7) || h.Online(8) {
		t.Fatal("online wrong while joined")
	}
	h.leave(7, ch)
	if h.Online(7) {
		t.Fatal("online after leaving")
	}
}
```

`backend/internal/ground/near_test.go`:

```go
package ground

import (
	"slices"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

func TestNear(t *testing.T) {
	s := New(newOutbox().send, nil)
	now := time.Now()
	for pib, g := range map[int64]gen3.Game{1: gen3.Ruby, 2: gen3.Emerald, 3: gen3.Sapphire} {
		s.Playing(pib, Who{"P", "magma", g})
	}
	if key, pibs := s.Near(1); key != "" || pibs != nil {
		t.Fatalf("no position: %q %v", key, pibs)
	}
	s.move(1, route101, now)
	s.move(2, route101, now) // Emerald on the same route: the same key
	elsewhere := route101
	elsewhere.Num = 17
	s.move(3, elsewhere, now)
	if key, pibs := s.Near(1); key != "MAP_ROUTE101" || !slices.Equal(pibs, []int64{1, 2}) {
		t.Fatalf("near 1: %q %v", key, pibs)
	}
	if _, pibs := s.Near(3); !slices.Equal(pibs, []int64{3}) {
		t.Fatalf("near 3: %v", pibs)
	}
}
```

- [ ] **Step 2: Run them to verify they fail**

Run: `cd backend && go test -count=1 ./internal/platform/live ./internal/ground`
Expected: FAIL to build: `h.Online undefined`, `s.Near undefined`.

- [ ] **Step 3: Write the implementations**

In `backend/internal/platform/live/live.go`, before `func (h *Hub) join`:

```go
// Online says whether pib has a live socket open: a tab on the site.
func (h *Hub) Online(pib int64) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.socks[pib]) > 0
}
```

`backend/internal/ground/near.go`:

```go
package ground

import "slices"

// Near is pib's map key and every Pib on it, pib included, sorted: who a "say" line reaches. key is
// "" when pib has no position or stands on a map with no key (a link room); then pibs is nil.
func (s *Service) Near(pib int64) (key string, pibs []int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	me := s.at[pib]
	if me == nil || me.key == "" {
		return "", nil
	}
	for p, sp := range s.at {
		if sp.key == me.key {
			pibs = append(pibs, p)
		}
	}
	slices.Sort(pibs)
	return me.key, pibs
}
```

- [ ] **Step 4: Run them to verify they pass**

Run: `cd backend && go test -count=1 -race ./internal/platform/live ./internal/ground`
Expected: two `ok` lines.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/platform/live backend/internal/ground/near.go backend/internal/ground/near_test.go
git commit -m "live: Online; ground: Near, who a say reaches"
```

---

### Task 4: The chat settings

**Files:**
- Modify: `backend/internal/platform/config/config.go`, `chart/values.yaml`
- Test: `backend/internal/platform/config/config_test.go` (create)

**Interfaces:**
- Consumes: plan 1's `brain.settings` map in `chart/values.yaml`.
- Produces: `config.Config` fields `ChatMaxLen int`, `ChatEvery time.Duration`, `MassMentionEvery time.Duration`, `ChatRetention time.Duration`; `FromEnv` refuses bad values (`errors.Join` of every bad key).

- [ ] **Step 1: Write the failing test**

`backend/internal/platform/config/config_test.go`:

```go
package config

import (
	"strings"
	"testing"
	"time"
)

func TestChatSettings(t *testing.T) {
	c, err := FromEnv()
	if err != nil || c.ChatMaxLen != 300 || c.ChatEvery != time.Second || c.MassMentionEvery != 10*time.Minute || c.ChatRetention != 4320*time.Hour {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	t.Setenv("PPPP_CHAT_RETENTION", "0")
	t.Setenv("PPPP_CHAT_MAX_LEN", "120")
	if c, err := FromEnv(); err != nil || c.ChatRetention != 0 || c.ChatMaxLen != 120 {
		t.Fatalf("set: %+v %v", c, err)
	}
	t.Setenv("PPPP_CHAT_EVERY", "soon")
	t.Setenv("PPPP_CHAT_MAX_LEN", "0")
	_, err = FromEnv()
	if err == nil || !strings.Contains(err.Error(), "PPPP_CHAT_EVERY") || !strings.Contains(err.Error(), "PPPP_CHAT_MAX_LEN") {
		t.Fatalf("bad values: %v", err)
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `cd backend && go test -count=1 ./internal/platform/config`
Expected: FAIL to build: `c.ChatMaxLen undefined`.

- [ ] **Step 3: Read the settings**

In `backend/internal/platform/config/config.go`, the imports become:

```go
import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)
```

`Config` gains, after `BrainURL` and a blank line (the blank line keeps gofmt from realigning the
fields above, which other plans also extend):

```go
	BrainURL           string   // PPPP_BRAIN_URL, where workers reach the brain (ws://host:port)

	// Chat (social plan 2)
	ChatMaxLen       int           // PPPP_CHAT_MAX_LEN, the longest chat line in runes
	ChatEvery        time.Duration // PPPP_CHAT_EVERY, at most one line per Pib this often
	MassMentionEvery time.Duration // PPPP_MASS_MENTION_EVERY, at most one @team or @all per Pib this often
	ChatRetention    time.Duration // PPPP_CHAT_RETENTION, how long lines are kept; 0 keeps them forever
}
```

and the end of `FromEnv`, from the closing `}` of the `Config{...}` literal on, becomes:

```go
	var errs []error
	num := func(key string, fallback int) int {
		n, err := strconv.Atoi(env(key, strconv.Itoa(fallback)))
		if err != nil || n < 1 {
			errs = append(errs, fmt.Errorf("%s: want a whole number of at least 1", key))
		}
		return n
	}
	dur := func(key string, fallback time.Duration) time.Duration {
		d, err := time.ParseDuration(env(key, fallback.String()))
		if err != nil || d < 0 {
			errs = append(errs, fmt.Errorf("%s: want a duration such as 1s, 10m or 4320h", key))
		}
		return d
	}
	c.ChatMaxLen = num("PPPP_CHAT_MAX_LEN", 300)
	c.ChatEvery = dur("PPPP_CHAT_EVERY", time.Second)
	c.MassMentionEvery = dur("PPPP_MASS_MENTION_EVERY", 10*time.Minute)
	c.ChatRetention = dur("PPPP_CHAT_RETENTION", 180*24*time.Hour)
	if c.DatabaseURL == "" || c.RedisAddr == "" {
		errs = append(errs, errors.New("PPPP_DATABASE_URL and PPPP_REDIS_ADDR must not be empty"))
	}
	return c, errors.Join(errs...)
}
```

- [ ] **Step 4: The chart's keys**

In `chart/values.yaml`, `brain.settings` gains, under `PPPP_TURF_TZ`:

```yaml
    PPPP_CHAT_MAX_LEN: "300"                         # the longest chat line, in runes
    PPPP_CHAT_EVERY: 1s                              # one line per Pib this often
    PPPP_MASS_MENTION_EVERY: 10m                     # one @team or @all per Pib this often
    PPPP_CHAT_RETENTION: 4320h                       # chat history kept 180 days; "0" keeps it forever
```

- [ ] **Step 5: Run the checks**

Run: `cd backend && go test -count=1 ./internal/platform/config && cd .. && helm lint chart && helm template ppppv3 chart -n ppppv3 | grep -A7 'name: ppppv3-brain-config$'`
Expected: `ok  	github.com/tomassirio/PPPPv3/backend/internal/platform/config`; `1 chart(s) linted, 0 chart(s) failed`;
the ConfigMap lists `PPPP_CHAT_EVERY: "1s"`, `PPPP_CHAT_MAX_LEN: "300"`, `PPPP_CHAT_RETENTION: "4320h"`,
`PPPP_MASS_MENTION_EVERY: "10m"` next to the two turf keys.

- [ ] **Step 6: Commit**

```bash
git add backend/internal/platform/config chart/values.yaml
git commit -m "config: the chat settings, from the chart"
```

---

### Task 5: Chat in the browser, the pure part

**Files:**
- Create: `frontend/src/lib/chat.ts`
- Test: `frontend/src/lib/chat.test.ts`

**Interfaces:**
- Consumes: nothing.
- Produces:
  - `type Channel = 'team' | 'all' | 'dm' | 'say'`, `type Outgoing = { ch: Channel; to: string; text: string }`
  - `parseCommand(input: string, ch: Channel, to = ''): Outgoing | { error: string }`
  - `segments(text: string): { text: string; at: boolean }[]`
  - `namesMe(text: string, fromSide: string | undefined | null, me: { handle: string; side: string | null }): boolean`
  - `completions<P extends { handle: string }>(input: string, people: P[]): (P | { handle: 'team' | 'all' })[]`
  - `complete(input: string, handle: string): string`
  - `bubbleOf(l: { ch; from: { pib }; to: { pib } | null; mentions: number[] }, me: number): 'edge' | 'ghost' | null`

- [ ] **Step 1: Write the failing test**

`frontend/src/lib/chat.test.ts`:

```ts
// node --test (npm test): slash commands, mentions, the @ list and bubbles.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { bubbleOf, complete, completions, namesMe, parseCommand, segments } from './chat.ts';

test('commands', () => {
	assert.deepEqual(parseCommand('hi all', 'team'), { ch: 'team', to: '', text: 'hi all' });
	assert.deepEqual(parseCommand('hey', 'dm', 'JO'), { ch: 'dm', to: 'JO', text: 'hey' });
	assert.deepEqual(parseCommand('/all  gg everyone ', 'team'), { ch: 'all', to: '', text: 'gg everyone' });
	assert.deepEqual(parseCommand('/say hello there', 'team'), { ch: 'say', to: '', text: 'hello there' });
	assert.deepEqual(parseCommand('/team back to base', 'all'), { ch: 'team', to: '', text: 'back to base' });
	assert.deepEqual(parseCommand('/dm @ana rematch at 9?', 'team'), { ch: 'dm', to: 'ana', text: 'rematch at 9?' });
	assert.deepEqual(parseCommand('/dm ana hi', 'all'), { ch: 'dm', to: 'ana', text: 'hi' });
	assert.ok('error' in parseCommand('/dm @ana', 'team'));
	assert.ok('error' in parseCommand('/dm', 'team'));
	assert.ok('error' in parseCommand('/shout hi', 'team'));
	assert.ok('error' in parseCommand('/all   ', 'team'));
	assert.ok('error' in parseCommand('   ', 'team'));
	assert.deepEqual(parseCommand('😀 /all', 'all'), { ch: 'all', to: '', text: '😀 /all' }); // only at the start
});

test('mention segments', () => {
	assert.deepEqual(segments('@JO wanna 2v2?'), [
		{ text: '@JO', at: true },
		{ text: ' wanna 2v2?', at: false }
	]);
	assert.deepEqual(segments('mail a@b.io or @x, @ok!'), [
		{ text: 'mail a@b.io or @x, ', at: false },
		{ text: '@ok', at: true },
		{ text: '!', at: false }
	]);
	assert.deepEqual(segments('plain'), [{ text: 'plain', at: false }]);
});

test('names me', () => {
	const me = { handle: 'Ana', side: 'magma' };
	assert.ok(namesMe('hey @ANA', 'aqua', me));
	assert.ok(namesMe('@all go', 'aqua', me));
	assert.ok(namesMe('@team go', 'magma', me));
	assert.ok(!namesMe('@team go', 'aqua', me));
	assert.ok(!namesMe('hey @anabel', 'magma', me));
	assert.ok(!namesMe('@team go', null, { handle: 'Ana', side: null }));
});

test('the @ list', () => {
	const people = [{ handle: 'JO' }, { handle: 'JOSE' }, { handle: 'ana' }, { handle: 'Tuvi' }];
	assert.deepEqual(completions('yes! @jo', people), [{ handle: 'JO' }, { handle: 'JOSE' }]);
	assert.deepEqual(completions('@t', people), [{ handle: 'Tuvi' }, { handle: 'team' }]);
	assert.equal(completions('@', people).length, 6);
	assert.deepEqual(completions('mail a@jo', people), []);
	assert.deepEqual(completions('@jo done', people), []);
	assert.equal(complete('yes! @jo', 'JOSE'), 'yes! @JOSE ');
});

test('bubbles', () => {
	const line = (ch: 'team' | 'all' | 'dm' | 'say', from: number, to: number | null, mentions: number[] = []) => ({
		ch,
		from: { pib: from },
		to: to === null ? null : { pib: to },
		mentions
	});
	assert.equal(bubbleOf(line('dm', 2, 1), 1), 'edge');
	assert.equal(bubbleOf(line('team', 2, null, [1]), 1), 'edge');
	assert.equal(bubbleOf(line('say', 2, null), 1), 'ghost');
	assert.equal(bubbleOf(line('all', 2, null), 1), 'ghost');
	assert.equal(bubbleOf(line('dm', 1, 2), 1), null);
	assert.equal(bubbleOf(line('all', 1, null, [1]), 1), null);
});
```

- [ ] **Step 2: Run it to verify it fails**

Run: `cd frontend && npm test`
Expected: FAIL: `Cannot find module '.../src/lib/chat.ts'`.

- [ ] **Step 3: Write the implementation**

`frontend/src/lib/chat.ts`:

```ts
// Chat on the client (social spec, "Chat"): the slash commands, mention highlighting, the @ list and
// which lines bubble. Pure, so node --test checks it; the server re-checks everything.

export type Channel = 'team' | 'all' | 'dm' | 'say';
/** What the composer sends: POST /api/v1/chat {ch, to, text}. to is a DM's receiver by handle. */
export type Outgoing = { ch: Channel; to: string; text: string };

/** Turns what the Pib typed into a line. /all, /team, /say and /dm @handle pick the channel; without
 * one the line goes to the open tab's channel (ch, and to for a DM). */
export function parseCommand(input: string, ch: Channel, to = ''): Outgoing | { error: string } {
	const s = input.trim();
	const m = /^\/(\w+)\s*([\s\S]*)$/.exec(s);
	if (!m) return s ? { ch, to: ch === 'dm' ? to : '', text: s } : { error: 'Say something' };
	const [, cmd, rest] = m;
	let out: Outgoing;
	if (cmd === 'all' || cmd === 'team' || cmd === 'say') out = { ch: cmd, to: '', text: rest.trim() };
	else if (cmd === 'dm') {
		const d = /^@?([A-Za-z0-9_]{2,16})(?:\s+([\s\S]*))?$/.exec(rest);
		if (!d) return { error: 'Use /dm @handle your message' };
		out = { ch: 'dm', to: d[1], text: (d[2] ?? '').trim() };
	} else return { error: `No /${cmd}: try /all, /team, /say or /dm @handle` };
	return out.text ? out : { error: 'Say something' };
}

/** A line's text in pieces, the @mentions marked (as the server reads them: @ and 2 to 16 letters,
 * digits or _, alone in their word). */
export function segments(text: string): { text: string; at: boolean }[] {
	const out: { text: string; at: boolean }[] = [];
	const re = /(?<![A-Za-z0-9_@])@[A-Za-z0-9_]{2,16}(?![A-Za-z0-9_@])/g;
	let last = 0;
	for (const m of text.matchAll(re)) {
		if (m.index > last) out.push({ text: text.slice(last, m.index), at: false });
		out.push({ text: m[0], at: true });
		last = m.index + m[0].length;
	}
	if (last < text.length) out.push({ text: text.slice(last), at: false });
	return out;
}

type Me = { handle: string; side: string | null };
/** Whether a line names you: @you, @all, or @team from your side. Highlighting only; whether it
 * pinged you (the mass-mention limit) is the server's line.mentions. */
export function namesMe(text: string, fromSide: string | undefined | null, me: Me): boolean {
	return segments(text).some(({ text: t, at }) => {
		if (!at) return false;
		const h = t.slice(1).toLowerCase();
		return h === me.handle.toLowerCase() || h === 'all' || (h === 'team' && !!me.side && fromSide === me.side);
	});
}

type Who = { handle: string };
/** The @ list for what is typed: when the last word is @ and the start of a handle, the Pibs whose
 * handle starts with it (and team, all), at most 6. */
export function completions<P extends Who>(input: string, people: P[]): (P | { handle: 'team' | 'all' })[] {
	const m = /(?:^|\s)@([A-Za-z0-9_]{0,16})$/.exec(input);
	if (!m) return [];
	const start = m[1].toLowerCase();
	const mass = (['team', 'all'] as const).filter((h) => h.startsWith(start)).map((handle) => ({ handle }));
	return [...people.filter((p) => p.handle.toLowerCase().startsWith(start)), ...mass].slice(0, 6);
}

/** input with its last word replaced by @handle and a space. */
export function complete(input: string, handle: string): string {
	return input.replace(/@[A-Za-z0-9_]{0,16}$/, `@${handle} `);
}

type LineLike = { ch: Channel; from: { pib: number }; to: { pib: number } | null; mentions: number[] };
/** Where a live line shows on /play besides the panel: "edge" for a DM to you or a line that pinged
 * you (the edge bubbles), "ghost" for anything else said by someone else (a bubble over their ghost,
 * if they have one on your map), null for your own. */
export function bubbleOf(l: LineLike, me: number): 'edge' | 'ghost' | null {
	if (l.from.pib === me) return null;
	if ((l.ch === 'dm' && l.to?.pib === me) || l.mentions.includes(me)) return 'edge';
	return l.ch === 'dm' ? null : 'ghost';
}
```

- [ ] **Step 4: Run it to verify it passes**

Run: `cd frontend && npm test`
Expected: `✔ commands`, `✔ mention segments`, `✔ names me`, `✔ the @ list`, `✔ bubbles`; `ℹ fail 0`.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/chat.ts frontend/src/lib/chat.test.ts
git commit -m "frontend: chat commands, mentions, the @ list, bubbles"
```

---

### Task 6: The chat calls and the live socket's lines

**Files:**
- Modify: `frontend/src/lib/api.ts`, `frontend/src/lib/live.svelte.ts`

**Interfaces:**
- Consumes: plan 1's `api.ts` (`api`, `Hello`, `liveSocket`) and `live.svelte.ts`.
- Produces:
  - `api.ts`: `Pib` gains `handle: string`, `mutedUntil?: string`; `Hello` gains `me.mutedUntil: string | null` and `limits: { chatMaxLen: number }`; types `Channel`, `Line`, `Del`, `Person`, `Conversation`; `class WaitError extends Error { status: number; until: string }` (thrown for any answer carrying `until`); `chatHistory(ch: 'team' | 'all' | 'dm', before = 0, withPib = 0): Promise<Line[]>`, `chatDMs(): Promise<Conversation[]>`, `postLine(ch: Channel, to: string, text: string): Promise<Line>`, `deleteLine(id: number): Promise<void>`, `people(): Promise<Person[]>`, `setHandle(handle: string): Promise<Pib>`, `mutePib(pib: number, length: '10m' | '1h' | '24h' | '0'): Promise<Pib>`.
  - `live.svelte.ts`: `live.listen(fn: (m: Line | Del) => void): () => void`.

- [ ] **Step 1: Run the check to see the gap**

Run: `cd frontend && grep -c "postLine\|listen(" src/lib/api.ts src/lib/live.svelte.ts`
Expected: `src/lib/api.ts:0` and `src/lib/live.svelte.ts:0`.

- [ ] **Step 2: Types and calls in `api.ts`**

In `frontend/src/lib/api.ts`, `Pib` becomes:

```ts
export type Pib = {
	id: number;
	email: string;
	name: string;
	role: 'pib' | 'admin';
	defectedAt?: string;
	/** For @mentions and name tags: 2 to 16 letters, digits or _, unique ignoring case. */
	handle: string;
	/** Set while an admin's mute runs. */
	mutedUntil?: string;
};
```

Replace the `Hello` type (and its comment) with:

```ts
/** The live socket's first message. Later plans add unread alerts and the dark end. */
export type Hello = {
	t: 'hello';
	me: { pib: number; handle: string; side: Side | null; mutedUntil: string | null };
	limits: { chatMaxLen: number };
};
export type Channel = 'team' | 'all' | 'dm' | 'say';
/** A chat line (/ws/live "line", and history). mentions: the Pibs it pinged (live lines only). */
export type Line = {
	t: 'line';
	id: number;
	ch: Channel;
	from: { pib: number; handle: string; side?: Side };
	to: { pib: number; handle: string } | null;
	text: string;
	mentions: number[];
	at: string;
};
/** /ws/live "del": a line was deleted. */
export type Del = { t: 'del'; id: number };
/** A Pib as chat lists them: the @ list, DMs, the admin's mute list. */
export type Person = { pib: number; handle: string; name: string; side?: Side; online: boolean; mutedUntil?: string };
export type Conversation = { with: Person; last: Line };
/** A refusal that ends: muted (403) or too fast (429). */
export class WaitError extends Error {
	constructor(
		message: string,
		readonly status: number,
		readonly until: string
	) {
		super(message);
	}
}
```

In `api()`, the line `if (!r.ok) throw new ApiError(...)` becomes:

```ts
	if (!r.ok) {
		const e = await r.json().catch(() => null);
		if (e?.until) throw new WaitError(e.error, r.status, e.until);
		throw new ApiError(e?.error ?? `HTTP ${r.status}`, r.status);
	}
```

Before `export const accessRequests`, add:

```ts
/** 50 lines of a channel before line id before (0: the newest), newest first; with: the other Pib of a DM. */
export const chatHistory = (ch: 'team' | 'all' | 'dm', before = 0, withPib = 0) =>
	api<Line[]>('GET', `/api/v1/chat?ch=${ch}&before=${before}${ch === 'dm' ? `&with=${withPib}` : ''}`);
export const chatDMs = () => api<Conversation[]>('GET', '/api/v1/chat/dms');
/** Sends a line; to is a DM's receiver by handle. Throws WaitError when muted or too fast. */
export const postLine = (ch: Channel, to: string, text: string) => api<Line>('POST', '/api/v1/chat', { ch, to, text });
export const deleteLine = (id: number) => api<void>('DELETE', `/api/v1/chat/${id}`);
export const people = () => api<Person[]>('GET', '/api/v1/people');
/** 400 malformed, 409 taken. */
export const setHandle = (handle: string) => api<Pib>('PUT', '/api/v1/me/handle', { handle });
export const mutePib = (pib: number, length: '10m' | '1h' | '24h' | '0') => api<Pib>('POST', `/api/v1/admin/pibs/${pib}/mute`, { for: length });
```

and the `liveSocket` comment becomes `/** The site-wide live socket: out only, text {"t": ...} (hello, here, line, del). */`.

- [ ] **Step 3: Lines to listeners in `live.svelte.ts`**

In `frontend/src/lib/live.svelte.ts`, the head becomes:

```ts
// The site-wide live socket (/ws/live): one per tab while signed in. It reconnects with backoff
// (1 s doubling to 30 s), keeps the last hello and here, and hands every chat line and delete to
// whoever listens (the chat panel, the bubbles).
import { liveSocket, type Del, type Hello, type Here, type Line } from './api.ts';

class Live {
	hello = $state<Hello | null>(null);
	here = $state<Here | null>(null);
	#listeners = new Set<(m: Line | Del) => void>();
```

before `stop()`, add:

```ts
	/** Calls fn with every line and del from now on; the returned function stops it. */
	listen(fn: (m: Line | Del) => void): () => void {
		this.#listeners.add(fn);
		return () => this.#listeners.delete(fn);
	}
```

and in `onmessage`, after `} else if (m?.t === 'here') this.here = m;`:

```ts
			else if (m?.t === 'line' || m?.t === 'del') for (const fn of this.#listeners) fn(m);
```

- [ ] **Step 4: Run the checks**

Run: `cd frontend && npm run check && npm test`
Expected: `0 ERRORS 0 WARNINGS`; `ℹ fail 0`.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/api.ts frontend/src/lib/live.svelte.ts
git commit -m "frontend: chat calls, lines on the live socket"
```

---

### Task 7: `chat`, sending lines

**Files:**
- Create: `backend/internal/chat/chat.go`
- Modify: `backend/internal/arch_test.go`
- Test: `backend/internal/chat/chat_test.go`

**Interfaces:**
- Consumes: `pibs.Service.All`, `pibs.Pib.Handle`, `pibs.Pib.Muted`, `pibs.Service.Mute` (tests) (Task 1); `runs.Service.ActiveSides` (Task 2); `testkit.Postgres`, `testkit.Redis`.
- Produces:
  - `type Channel string`; `const Team, All, DM, Say Channel`
  - `type Limits struct { MaxLen int; Every, MassEvery, Retention time.Duration }`
  - `type Line struct { T string; ID int64; Ch Channel; From From; To *To; Text string; Mentions []int64; At time.Time }` (JSON `t`, `id`, `ch`, `from`, `to`, `text`, `mentions`, `at`); `type From struct { Pib int64; Handle string; Side runs.Side }`; `type To struct { Pib int64; Handle string }`; `type Del struct { T string; ID int64 }`
  - `type Person struct { Pib int64; Handle, Name string; Side runs.Side; Online bool; MutedUntil *time.Time }`
  - `var ErrBadText, ErrBadChan, ErrNoTarget, ErrNoSide, ErrNowhere, ErrNotFound, ErrNotYours, ErrTooLong error`; `type WaitError struct { Muted bool; Until time.Time }`
  - `func New(db *pgxpool.Pool, rdb *redis.Client, p *pibs.Service, r *runs.Service, lim Limits) *Service`
  - fields `Send func(pib int64, v any)`, `Online func(pib int64) bool`, `Near func(pib int64) (string, []int64)`, `OnPing func(ctx context.Context, pib int64, kind string, l Line)`
  - `func (s *Service) Post(ctx context.Context, from pibs.Pib, ch Channel, to, text string) (Line, error)`
  - `func (s *Service) Delete(ctx context.Context, by pibs.Pib, id int64) error`
  - `func (s *Service) Prune(ctx context.Context, now time.Time) (int64, error)`, `func (s *Service) Loop(ctx context.Context)`
  - `func Clean(text string) string`, `func Mentions(text string) []string`

- [ ] **Step 1: Write the failing test**

`backend/internal/chat/chat_test.go` (Task 10's tests reuse its `world`):

```go
package chat_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/chat"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

type ping struct {
	pib  int64
	kind string
	line int64
}

// world is a chat service on real Postgres and Redis, with live sends, map positions and pings
// recorded.
type world struct {
	t     *testing.T
	s     *chat.Service
	db    *pgxpool.Pool
	pibs  *pibs.Service
	mu    sync.Mutex
	sent  map[int64][]any
	pings []ping
	maps  map[int64]string // pib → map key, for Near
}

var limits = chat.Limits{MaxLen: 300, Every: time.Second, MassEvery: 10 * time.Minute, Retention: 180 * 24 * time.Hour}

func newWorld(t *testing.T, lim chat.Limits) *world {
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ps := pibs.New(db)
	w := &world{t: t, db: db, pibs: ps, sent: map[int64][]any{}, maps: map[int64]string{}}
	w.s = chat.New(db, testkit.Redis(t), ps, runs.New(db, cs, ps), lim)
	w.s.Send = func(pib int64, v any) {
		w.mu.Lock()
		defer w.mu.Unlock()
		w.sent[pib] = append(w.sent[pib], v)
	}
	w.s.Online = func(pib int64) bool { return pib%2 == 1 }
	w.s.Near = func(pib int64) (string, []int64) {
		key := w.maps[pib]
		if key == "" {
			return "", nil
		}
		var on []int64
		for p, k := range w.maps {
			if k == key {
				on = append(on, p)
			}
		}
		slices.Sort(on)
		return key, on
	}
	w.s.OnPing = func(_ context.Context, pib int64, kind string, l chat.Line) {
		w.pings = append(w.pings, ping{pib, kind, l.ID})
	}
	return w
}

// pib makes a Pib named name, on side ("" for no run).
func (w *world) pib(name string, side runs.Side) pibs.Pib {
	ctx := context.Background()
	p, err := w.pibs.Ensure(ctx, name+"@x.io", name)
	if err != nil {
		w.t.Fatal(err)
	}
	if side != "" {
		var cart int64
		if err := w.db.QueryRow(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ('emerald', '1.0', $1) RETURNING id", name).Scan(&cart); err != nil {
			w.t.Fatal(err)
		}
		if _, err := w.db.Exec(ctx, "INSERT INTO runs (pib_id, cartridge_id, game, side) VALUES ($1, $2, 'emerald', $3)", p.ID, cart, side); err != nil {
			w.t.Fatal(err)
		}
	}
	return p
}

// got is the ids of the lines pib was sent, in order; reset clears sends and pings.
func (w *world) got(pib int64) []int64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	var ids []int64
	for _, v := range w.sent[pib] {
		if l, ok := v.(chat.Line); ok {
			ids = append(ids, l.ID)
		}
	}
	return ids
}

func (w *world) reset() {
	w.mu.Lock()
	defer w.mu.Unlock()
	clear(w.sent)
	w.pings = nil
}

// post sends a line (worlds that post fast have Every: 0, no rate limit).
func (w *world) post(from pibs.Pib, ch chat.Channel, to, text string) (chat.Line, error) {
	return w.s.Post(context.Background(), from, ch, to, text)
}

func TestMentionsParse(t *testing.T) {
	for text, want := range map[string][]string{
		"@JO wanna 2v2?":         {"jo"},
		"hi @ana, @Jo and @ANA!": {"ana", "jo"},
		"mail me a@b.io":         nil,
		"@x too short, @ok":      {"ok"},
		"@seventeen_chars_x no":  nil,
		"@team go! @all":         {"team", "all"},
		"ñ@jo (@cami)":           {"jo", "cami"},
		"@jo@ana":                nil,
		"nothing here":           nil,
	} {
		if got := chat.Mentions(text); !slices.Equal(got, want) {
			t.Errorf("Mentions(%q) = %v, want %v", text, got, want)
		}
	}
	if got := chat.Clean(" hi\x00 there\n​😀 \xff"); got != "hi there​😀" {
		t.Errorf("Clean = %q", got)
	}
}

func TestReach(t *testing.T) {
	w := newWorld(t, chat.Limits{MaxLen: 10, MassEvery: 10 * time.Minute})
	ana, jo, cami, lu := w.pib("ana", runs.Magma), w.pib("jo", runs.Magma), w.pib("cami", runs.Aqua), w.pib("lu", "")

	l, err := w.post(ana, chat.Team, "", "hi team")
	if err != nil || l.From.Handle != "ana" || l.From.Side != runs.Magma || l.To != nil {
		t.Fatalf("team: %+v %v", l, err)
	}
	if !slices.Equal(w.got(ana.ID), []int64{l.ID}) || !slices.Equal(w.got(jo.ID), []int64{l.ID}) || w.got(cami.ID) != nil || w.got(lu.ID) != nil {
		t.Fatalf("team reached %v", w.sent)
	}
	if _, err := w.post(lu, chat.Team, "", "hi"); !errors.Is(err, chat.ErrNoSide) {
		t.Fatalf("team without a side: %v", err)
	}

	w.reset()
	l, _ = w.post(lu, chat.All, "", "hello all")
	for _, p := range []pibs.Pib{ana, jo, cami, lu} {
		if !slices.Equal(w.got(p.ID), []int64{l.ID}) {
			t.Fatalf("all: %s got %v", p.Handle, w.got(p.ID))
		}
	}

	w.reset()
	l, err = w.post(ana, chat.DM, "@CAMI", "rematch?")
	if err != nil || l.To == nil || l.To.Pib != cami.ID || w.got(jo.ID) != nil || w.got(cami.ID) == nil || w.got(ana.ID) == nil {
		t.Fatalf("dm: %+v %v %v", l, err, w.sent)
	}
	if !slices.Equal(w.pings, []ping{{cami.ID, "dm", l.ID}}) {
		t.Fatalf("dm pings: %v", w.pings)
	}
	for _, to := range []string{"nobody", "ana", ""} {
		if _, err := w.post(ana, chat.DM, to, "hi"); !errors.Is(err, chat.ErrNoTarget) {
			t.Fatalf("dm to %q: %v", to, err)
		}
	}

	w.reset()
	if _, err := w.post(ana, chat.Say, "", "hey"); !errors.Is(err, chat.ErrNowhere) {
		t.Fatalf("say from nowhere: %v", err)
	}
	w.maps[ana.ID], w.maps[cami.ID], w.maps[jo.ID] = "MAP_ROUTE101", "MAP_ROUTE101", "MAP_ROUTE102"
	l, err = w.post(ana, chat.Say, "", "hey")
	if err != nil || w.got(cami.ID) == nil || w.got(jo.ID) != nil {
		t.Fatalf("say: %v %v", err, w.sent)
	}

	for _, c := range []struct {
		ch   chat.Channel
		text string
		want error
	}{
		{chat.All, " \n ", chat.ErrBadText}, {chat.All, "12345678901", chat.ErrTooLong}, {"shout", "hi", chat.ErrBadChan},
	} {
		if _, err := w.post(ana, c.ch, "", c.text); !errors.Is(err, c.want) {
			t.Errorf("%s %q: %v, want %v", c.ch, c.text, err, c.want)
		}
	}
	if _, err := w.post(ana, chat.All, "", "😀😀😀😀😀😀😀😀😀😀"); err != nil {
		t.Errorf("10 emoji are 10 runes: %v", err)
	}
}

func TestMentionReach(t *testing.T) {
	w := newWorld(t, chat.Limits{MaxLen: 300, MassEvery: 10 * time.Minute})
	ana, jo, jose, cami := w.pib("ana", runs.Magma), w.pib("jo", runs.Magma), w.pib("jose", runs.Aqua), w.pib("cami", runs.Aqua)
	pinged := func(l chat.Line) []int64 { s := slices.Clone(l.Mentions); slices.Sort(s); return s }

	// In Aqua's team channel, Magma's JO hears nothing, so is not pinged; @cami is.
	l, _ := w.post(jose, chat.Team, "", "@jo @cami @jose look")
	if !slices.Equal(pinged(l), []int64{cami.ID}) || !slices.Equal(w.pings, []ping{{cami.ID, "mention", l.ID}}) {
		t.Fatalf("team mentions: %v %v", l.Mentions, w.pings)
	}
	// @all in a team channel reaches the team only.
	w.reset()
	l, _ = w.post(ana, chat.Team, "", "@all regroup")
	if !slices.Equal(pinged(l), []int64{jo.ID}) {
		t.Fatalf("@all in team: %v", l.Mentions)
	}
	// Ana's mass mention slot is used: @team in all now goes without pings; JO's own is free.
	l, _ = w.post(ana, chat.All, "", "@team now")
	if len(l.Mentions) != 0 {
		t.Fatalf("over the mass limit: %v", l.Mentions)
	}
	l, _ = w.post(jo, chat.All, "", "@team now")
	if !slices.Equal(pinged(l), []int64{ana.ID}) {
		t.Fatalf("@team in all: %v", l.Mentions)
	}
	// say: x is pinged only on the map.
	w.maps[ana.ID], w.maps[cami.ID] = "MAP_ROUTE101", "MAP_ROUTE101"
	l, _ = w.post(ana, chat.Say, "", "@cami @jo here")
	if !slices.Equal(pinged(l), []int64{cami.ID}) {
		t.Fatalf("say mentions: %v", l.Mentions)
	}
	// A DM's receiver mentioned in it gets one ping, the dm.
	w.reset()
	l, _ = w.post(ana, chat.DM, "jo", "@jo hi")
	if !slices.Equal(w.pings, []ping{{jo.ID, "dm", l.ID}}) {
		t.Fatalf("dm + mention: %v", w.pings)
	}
}

func TestLimits(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, limits)
	ana := w.pib("ana", runs.Magma)
	if _, err := w.post(ana, chat.All, "", "one"); err != nil {
		t.Fatal(err)
	}
	var wait chat.WaitError
	if _, err := w.post(ana, chat.All, "", "two"); !errors.As(err, &wait) || wait.Muted || time.Until(wait.Until) > time.Second {
		t.Fatalf("too fast: %v", err)
	}
	if _, err := w.post(ana, chat.All, "", ""); !errors.Is(err, chat.ErrBadText) {
		t.Fatalf("a bad line is refused before the rate limit: %v", err)
	}
	muted, _ := w.pibs.Mute(ctx, ana.ID, time.Hour)
	if _, err := w.post(muted, chat.All, "", "three"); !errors.As(err, &wait) || !wait.Muted || !strings.Contains(err.Error(), "muted until") {
		t.Fatalf("muted: %v", err)
	}
}

func TestDeleteAndPrune(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, chat.Limits{MaxLen: 300, Retention: 24 * time.Hour})
	ana, jo := w.pib("ana", runs.Magma), w.pib("jo", runs.Magma)
	admin := w.pib("boss", "")
	if err := w.pibs.SeedAdmins(ctx, []string{"boss@x.io"}); err != nil {
		t.Fatal(err)
	}
	admin, _ = w.pibs.ByID(ctx, admin.ID)
	l1, _ := w.post(ana, chat.All, "", "one")
	l2, _ := w.post(ana, chat.All, "", "two")
	if err := w.s.Delete(ctx, jo, l1.ID); !errors.Is(err, chat.ErrNotYours) {
		t.Fatalf("someone else's: %v", err)
	}
	w.reset()
	if err := w.s.Delete(ctx, ana, l1.ID); err != nil {
		t.Fatal(err)
	}
	if got := w.sent[jo.ID]; len(got) != 1 || got[0] != (chat.Del{T: "del", ID: l1.ID}) {
		t.Fatalf("del sent: %v", got)
	}
	if err := w.s.Delete(ctx, ana, l1.ID); !errors.Is(err, chat.ErrNotFound) {
		t.Fatalf("deleted twice: %v", err)
	}
	if err := w.s.Delete(ctx, admin, l2.ID); err != nil {
		t.Fatalf("admin: %v", err)
	}
	var by int64
	if err := w.db.QueryRow(ctx, "SELECT deleted_by FROM messages WHERE id = $1", l2.ID).Scan(&by); err != nil || by != admin.ID {
		t.Fatalf("deleted_by %d %v", by, err)
	}

	if _, err := w.db.Exec(ctx, "UPDATE messages SET at = now() - interval '25 hours' WHERE id = $1", l1.ID); err != nil {
		t.Fatal(err)
	}
	if n, err := w.s.Prune(ctx, time.Now()); err != nil || n != 1 {
		t.Fatalf("prune: %d %v", n, err)
	}
	forever := chat.New(w.db, nil, w.pibs, nil, chat.Limits{})
	if n, err := forever.Prune(ctx, time.Now().Add(1000*time.Hour)); err != nil || n != 0 {
		t.Fatalf("retention 0 prunes nothing: %d %v", n, err)
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `cd backend && go test -count=1 ./internal/chat`
Expected: FAIL to build: `no non-test Go files` / `undefined: chat.New`.

- [ ] **Step 3: Write the implementation**

`backend/internal/chat/chat.go`:

```go
// Package chat is the four channels (team, all, dm, say): sending lines, who reads them, mentions,
// deleting, history and its retention. Lines go out on the live socket; app wires where.
package chat

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

type Channel string

const (
	Team Channel = "team" // the sender's side
	All  Channel = "all"  // everyone
	DM   Channel = "dm"   // two Pibs
	Say  Channel = "say"  // everyone on the sender's map at that moment; never read back
)

// Limits are the chart's settings (platform/config).
type Limits struct {
	MaxLen    int           // runes in a line
	Every     time.Duration // one line per Pib this often
	MassEvery time.Duration // one @team or @all per Pib this often
	Retention time.Duration // lines older than this are deleted; 0 keeps them
}

// From is who sent a line.
type From struct {
	Pib    int64     `json:"pib"`
	Handle string    `json:"handle"`
	Side   runs.Side `json:"side,omitempty"` // when sent; "" without a run
}

// To is a DM's receiver.
type To struct {
	Pib    int64  `json:"pib"`
	Handle string `json:"handle"`
}

// Line is one chat line, as the live socket's "line" and as history.
type Line struct {
	T        string    `json:"t"` // "line"
	ID       int64     `json:"id"`
	Ch       Channel   `json:"ch"`
	From     From      `json:"from"`
	To       *To       `json:"to"`
	Text     string    `json:"text"`
	Mentions []int64   `json:"mentions"` // the Pibs this line pinged (live only; history has none)
	At       time.Time `json:"at"`
}

// Del is the live socket's "del": a line was deleted.
type Del struct {
	T  string `json:"t"` // "del"
	ID int64  `json:"id"`
}

// Person is a Pib as chat shows them (the @ list, DMs).
type Person struct {
	Pib    int64     `json:"pib"`
	Handle string    `json:"handle"`
	Name   string    `json:"name"`
	Side   runs.Side `json:"side,omitempty"`
	Online bool      `json:"online"`
	// MutedUntil is set while an admin's mute runs (the admin page shows it).
	MutedUntil *time.Time `json:"mutedUntil,omitempty"`
}

var (
	ErrBadText  = errors.New("say something")
	ErrBadChan  = errors.New("no such channel")
	ErrNoTarget = errors.New("no Pib with that handle")
	ErrNoSide   = errors.New("pick a side first")
	ErrNowhere  = errors.New("stand somewhere first")
	ErrNotFound = errors.New("no such line")
	ErrNotYours = errors.New("that line is not yours")
	ErrTooLong  = errors.New("too long")
)

// WaitError is a refusal with an end: muted until, or too fast until.
type WaitError struct {
	Muted bool
	Until time.Time
}

func (e WaitError) Error() string {
	if e.Muted {
		return "muted until " + e.Until.UTC().Format(time.RFC3339)
	}
	return "slow down"
}

type Service struct {
	db   *pgxpool.Pool
	rdb  *redis.Client
	pibs *pibs.Service
	runs *runs.Service
	lim  Limits

	// Send pushes a live message to a Pib (live.Hub.Send); it must not block.
	Send func(pib int64, v any)
	// Online says whether a Pib has the site open (live.Hub.Online).
	Online func(pib int64) bool
	// Near is pib's map key and every Pib on it, pib included (ground.Service.Near); "" for nowhere.
	Near func(pib int64) (key string, pibs []int64)
	// OnPing, if set, is told each Pib a line pings: kind "dm" for a DM's receiver, "mention" for a
	// mentioned Pib who receives the line. Called after the line is stored and sent; one call per Pib
	// and line (a DM's receiver mentioned in it gets only "dm"); never for the sender. Social plan 3
	// (alerts) consumes it.
	OnPing func(ctx context.Context, pib int64, kind string, l Line)
}

func New(db *pgxpool.Pool, rdb *redis.Client, p *pibs.Service, r *runs.Service, lim Limits) *Service {
	return &Service{db: db, rdb: rdb, pibs: p, runs: r, lim: lim}
}

// Clean strips control characters and spaces at the ends, and makes the text valid UTF-8.
func Clean(text string) string {
	text = strings.ToValidUTF8(text, "")
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, text)
	return strings.TrimSpace(text)
}

// Mentions gives the handles a text mentions, lowercased, once each, in order: every word that is
// "@" and 2 to 16 letters, digits or _ ("team" and "all" included). A word is what lies between
// characters other than letters, digits, _ and @.
func Mentions(text string) []string {
	var out []string
	words := strings.FieldsFunc(text, func(r rune) bool {
		return !(r == '@' || r == '_' || r < utf8.RuneSelf && (unicode.IsLetter(r) || unicode.IsDigit(r)))
	})
	for _, w := range words {
		h, ok := strings.CutPrefix(w, "@")
		if !ok || !handleLike(h) {
			continue
		}
		h = strings.ToLower(h)
		if !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	return out
}

func handleLike(h string) bool {
	if len(h) < 2 || len(h) > 16 {
		return false
	}
	for _, r := range h {
		if !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// people is every Pib with their active side, by id.
//
// ponytail: two queries per line sent or read; cache for a few seconds if chat gets busy.
func (s *Service) people(ctx context.Context) (map[int64]Person, error) {
	all, err := s.pibs.All(ctx)
	if err != nil {
		return nil, fmt.Errorf("people: %w", err)
	}
	sides, err := s.runs.ActiveSides(ctx)
	if err != nil {
		return nil, fmt.Errorf("people: %w", err)
	}
	out := make(map[int64]Person, len(all))
	now := time.Now()
	for _, p := range all {
		person := Person{Pib: p.ID, Handle: p.Handle, Name: p.Name, Side: sides[p.ID]}
		if p.Muted(now) {
			person.MutedUntil = p.MutedUntil
		}
		out[p.ID] = person
	}
	return out, nil
}

// Post sends a line from a Pib: checks it, stores it, pushes it to everyone it reaches and pings
// the DM's receiver and the mentioned. to is a DM's receiver by handle; ignored on other channels.
func (s *Service) Post(ctx context.Context, from pibs.Pib, ch Channel, to, text string) (Line, error) {
	now := time.Now()
	if from.Muted(now) {
		return Line{}, WaitError{Muted: true, Until: *from.MutedUntil}
	}
	text = Clean(text)
	if text == "" {
		return Line{}, ErrBadText
	}
	if utf8.RuneCountInString(text) > s.lim.MaxLen {
		return Line{}, fmt.Errorf("%w: %d characters at most", ErrTooLong, s.lim.MaxLen)
	}
	if ch != Team && ch != All && ch != DM && ch != Say {
		return Line{}, ErrBadChan
	}
	people, err := s.people(ctx)
	if err != nil {
		return Line{}, err
	}
	me := people[from.ID]
	line := Line{T: "line", Ch: ch, From: From{from.ID, me.Handle, me.Side}, Text: text, Mentions: []int64{}}
	var reach []int64 // everyone who receives the line, the sender included
	var side, place *string
	var toPib *int64
	switch ch {
	case Team:
		if me.Side == "" {
			return Line{}, ErrNoSide
		}
		for id, p := range people {
			if p.Side == me.Side {
				reach = append(reach, id)
			}
		}
	case All:
		for id := range people {
			reach = append(reach, id)
		}
	case DM:
		other, ok := byHandle(people, strings.TrimPrefix(to, "@"))
		if !ok || other.Pib == from.ID {
			return Line{}, ErrNoTarget
		}
		line.To = &To{other.Pib, other.Handle}
		toPib = &other.Pib
		reach = []int64{from.ID, other.Pib}
	case Say:
		key, on := s.Near(from.ID)
		if key == "" {
			return Line{}, ErrNowhere
		}
		place, reach = &key, on
	}
	if me.Side != "" {
		v := string(me.Side)
		side = &v
	}
	if until, ok, err := s.slot(ctx, "rl:chat:", from.ID, s.lim.Every); err != nil {
		return Line{}, err
	} else if !ok {
		return Line{}, WaitError{Until: until}
	}
	if err := s.db.QueryRow(ctx, `INSERT INTO messages (pib_id, ch, side, to_pib, map, text)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, at`, from.ID, ch, side, toPib, place, text).Scan(&line.ID, &line.At); err != nil {
		return Line{}, fmt.Errorf("post: %w", err)
	}
	pinged, err := s.mentioned(ctx, from.ID, me.Side, text, reach, people)
	if err != nil {
		slog.Warn("chat: mentions dropped", "line", line.ID, "err", err)
	}
	line.Mentions = pinged
	for _, pib := range reach {
		s.Send(pib, line)
	}
	if s.OnPing != nil {
		if toPib != nil {
			s.OnPing(ctx, *toPib, "dm", line)
		}
		for _, pib := range pinged {
			if toPib == nil || pib != *toPib {
				s.OnPing(ctx, pib, "mention", line)
			}
		}
	}
	return line, nil
}

func byHandle(people map[int64]Person, h string) (Person, bool) {
	for _, p := range people {
		if strings.EqualFold(p.Handle, h) {
			return p, true
		}
	}
	return Person{}, false
}

// mentioned is who a line's mentions ping: only Pibs in reach, never the sender. @all pings all of
// reach, @team the sender's side in reach; both at most once per MassEvery per sender, past which
// the line goes without them.
func (s *Service) mentioned(ctx context.Context, sender int64, side runs.Side, text string, reach []int64, people map[int64]Person) ([]int64, error) {
	out := []int64{}
	add := func(pib int64) {
		if pib != sender && !slices.Contains(out, pib) {
			out = append(out, pib)
		}
	}
	hs := Mentions(text)
	mass := slices.Contains(hs, "all") || slices.Contains(hs, "team")
	var err error
	if mass {
		var ok bool
		_, ok, err = s.slot(ctx, "rl:mass:", sender, s.lim.MassEvery)
		mass = ok && err == nil
	}
	for _, pib := range reach {
		p := people[pib]
		switch {
		case mass && slices.Contains(hs, "all"):
			add(pib)
		case mass && slices.Contains(hs, "team") && side != "" && p.Side == side:
			add(pib)
		case slices.Contains(hs, strings.ToLower(p.Handle)):
			add(pib)
		}
	}
	return out, err
}

// slot takes a once-per-every slot for pib under prefix (Redis SET NX PX): ok, or when it frees.
func (s *Service) slot(ctx context.Context, prefix string, pib int64, every time.Duration) (time.Time, bool, error) {
	if every <= 0 {
		return time.Time{}, true, nil
	}
	key := prefix + strconv.FormatInt(pib, 10)
	ok, err := s.rdb.SetNX(ctx, key, 1, every).Result()
	if err != nil || ok {
		return time.Time{}, ok, err
	}
	left, err := s.rdb.PTTL(ctx, key).Result()
	return time.Now().Add(max(left, 0)), false, err
}

// Delete soft-deletes a line: its sender's own, or any by an admin. Everyone with the site open is
// told (the id means nothing to those who never got the line).
func (s *Service) Delete(ctx context.Context, by pibs.Pib, id int64) error {
	var owner int64
	err := s.db.QueryRow(ctx, "SELECT pib_id FROM messages WHERE id = $1 AND deleted_at IS NULL", id).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	if owner != by.ID && by.Role != pibs.RoleAdmin {
		return ErrNotYours
	}
	if _, err := s.db.Exec(ctx, "UPDATE messages SET deleted_at = now(), deleted_by = $2 WHERE id = $1", id, by.ID); err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	people, err := s.people(ctx)
	if err != nil {
		return err
	}
	for pib := range people {
		s.Send(pib, Del{T: "del", ID: id})
	}
	return nil
}

// Prune hard-deletes lines older than the retention (none with retention 0).
func (s *Service) Prune(ctx context.Context, now time.Time) (int64, error) {
	if s.lim.Retention <= 0 {
		return 0, nil
	}
	tag, err := s.db.Exec(ctx, "DELETE FROM messages WHERE at < $1", now.Add(-s.lim.Retention))
	return tag.RowsAffected(), err
}

// Loop prunes every hour until ctx ends.
func (s *Service) Loop(ctx context.Context) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			if n, err := s.Prune(ctx, now); err != nil {
				slog.Error("chat retention", "err", err)
			} else if n > 0 {
				slog.Info("chat retention", "deleted", n)
			}
		}
	}
}
```

- [ ] **Step 4: The module rule**

In `backend/internal/arch_test.go`, after the `internal/ground` row:

```go
	{"internal/chat", []string{"internal/platform/", "internal/pibs", "internal/runs"}},
```

- [ ] **Step 5: Run the tests to verify they pass**

Run: `cd backend && gofmt -l internal/chat; go vet ./internal/chat && go test -count=1 ./internal/chat && go test -count=1 ./internal -run ModuleRules`
Expected: no gofmt output; `ok  	github.com/tomassirio/PPPPv3/backend/internal/chat`; `ok  	github.com/tomassirio/PPPPv3/backend/internal`.

- [ ] **Step 6: Commit**

```bash
git add backend/internal/chat backend/internal/arch_test.go
git commit -m "chat: lines, reach, mentions, rate limits, mute, delete, retention"
```

---

### Task 8: The chat panel on `/play`

**Files:**
- Create: `frontend/src/lib/Chat.svelte`
- Modify: `frontend/src/routes/play/+page.svelte`

**Interfaces:**
- Consumes: `parseCommand`, `segments`, `namesMe`, `completions`, `complete` (Task 5); `chatHistory`, `chatDMs`, `postLine`, `deleteLine`, `people`, `me`, `WaitError`, `Line`, `Person`, `Conversation` and `live.listen`, `live.hello` (Task 6).
- Produces: `<Chat />`, mounted first in `/play`'s side panel.

- [ ] **Step 1: Write the panel**

`frontend/src/lib/Chat.svelte`:

```svelte
<script lang="ts">
	// The chat panel (social spec, "Chat"; canvas ChatPhone): tabs Team / Everyone / DMs, the history
	// of the open one, live lines from /ws/live, an @ list while typing a mention, delete for your own
	// lines (any line for an admin). The list's scroll sits at the newest line by CSS
	// (column-reverse), never measured.
	import { onMount } from 'svelte';
	import * as brain from '#lib/api.ts';
	import { WaitError, type Conversation, type Line, type Person } from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';
	import { complete, completions, namesMe, parseCommand, segments } from '#lib/chat.ts';

	type Tab = 'team' | 'all' | 'dm';
	let tab = $state<Tab>('team');
	let thread = $state<Person | null>(null); // the open DM
	let lines = $state<Line[]>([]); // the open view, newest first
	let more = $state(false); // older lines may exist
	let convs = $state<Conversation[]>([]);
	let people = $state<Person[]>([]);
	let admin = $state(false);
	let text = $state('');
	let error = $state('');
	let picked = $state(0); // the @ list's highlighted row

	const me = $derived(live.hello?.me ?? null);
	const maxLen = $derived(live.hello?.limits.chatMaxLen ?? 300);
	const list = $derived(completions(text, people));
	const short = { magma: 'Magma', aqua: 'Aqua' } as const;

	brain.me().then((p) => (admin = p?.role === 'admin'), () => {});
	brain.people().then((p) => (people = p), () => {});

	// Loads the open view from the start; older pages come with "Older".
	async function load(older = false) {
		const before = older ? (lines.at(-1)?.id ?? 0) : 0;
		error = '';
		try {
			if (tab === 'dm' && !thread) {
				convs = await brain.chatDMs();
				return;
			}
			if (tab === 'team' && !me?.side) {
				lines = [];
				more = false;
				return;
			}
			const page = await brain.chatHistory(tab, before, thread?.pib ?? 0);
			lines = older ? [...lines, ...page] : page;
			more = page.length === 50;
		} catch (e) {
			error = (e as Error).message;
		}
	}
	function open(t: Tab, with_: Person | null = null) {
		tab = t;
		thread = with_;
		lines = [];
		load();
	}
	onMount(() => {
		load();
		return live.listen((m) => {
			if (m.t === 'del') {
				lines = lines.filter((l) => l.id !== m.id);
				return;
			}
			const dmWith = m.ch === 'dm' ? (m.from.pib === me?.pib ? m.to?.pib : m.from.pib) : undefined;
			const shows =
				(m.ch === 'say' && tab !== 'dm') || (m.ch === tab && (m.ch !== 'dm' || (thread !== null && dmWith === thread.pib)));
			if (shows) lines = [m, ...lines];
			if (m.ch === 'dm' && tab === 'dm' && !thread) load(); // the conversation list moves
		});
	});

	async function send(e: SubmitEvent) {
		e.preventDefault();
		const out = parseCommand(text, tab === 'dm' ? (thread ? 'dm' : 'all') : tab, thread?.handle ?? '');
		if ('error' in out) {
			error = out.error;
			return;
		}
		try {
			await brain.postLine(out.ch, out.to, out.text); // the line comes back on /ws/live
			text = '';
			error = '';
		} catch (err) {
			error =
				err instanceof WaitError && err.status === 403
					? `Muted until ${new Date(err.until).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}`
					: err instanceof WaitError
						? 'Slow down a second'
						: (err as Error).message;
		}
	}

	function pick(handle: string) {
		text = complete(text, handle);
		picked = 0;
	}
	function keys(e: KeyboardEvent) {
		if (!list.length) return;
		if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
			e.preventDefault();
			picked = (picked + (e.key === 'ArrowDown' ? 1 : list.length - 1)) % list.length;
		} else if (e.key === 'Tab' || (e.key === 'Enter' && list.length)) {
			e.preventDefault();
			pick(list[Math.min(picked, list.length - 1)].handle);
		}
	}

	async function remove(l: Line) {
		try {
			await brain.deleteLine(l.id); // the del comes back on /ws/live
		} catch (err) {
			error = (err as Error).message;
		}
	}
	const placeholder = $derived(
		tab === 'dm' ? (thread ? `Message @${thread.handle}` : '/dm @handle to start one') : tab === 'team' ? 'Message your team' : 'Message everyone'
	);
</script>

<section class="chat" aria-label="Chat">
	<div class="head">
		<h2>Chat</h2>
		<div class="tabs" role="tablist">
			<button role="tab" aria-selected={tab === 'team'} onclick={() => open('team')}>{me?.side ? short[me.side] : 'Team'}</button>
			<button role="tab" aria-selected={tab === 'all'} onclick={() => open('all')}>Everyone</button>
			<button role="tab" aria-selected={tab === 'dm'} onclick={() => open('dm')}>DMs</button>
		</div>
	</div>

	{#if tab === 'dm' && !thread}
		<div class="lines">
			{#each convs as c (c.with.pib)}
				<button class="conv" onclick={() => open('dm', c.with)}>
					<b class={c.with.side}>{c.with.handle}</b>{#if c.with.online}<i class="on" aria-label="online"></i>{/if}
					<span class="muted">{c.last.text}</span>
				</button>
			{:else}
				<p class="muted">No DMs yet. Write <code>/dm @handle hi</code> to start one.</p>
			{/each}
		</div>
	{:else}
		{#if thread}<button class="back" onclick={() => open('dm')}>‹ DMs · <b class={thread.side}>{thread.handle}</b></button>{/if}
		<div class="lines" aria-live="polite">
			{#each lines as l (l.id)}
				<div class="line" class:say={l.ch === 'say'} class:me={me && namesMe(l.text, l.from.side, me)}>
					<b class={l.from.side}>{l.from.handle}</b>
					{#if l.ch === 'say'}<span class="muted">nearby</span>{/if}
					{#each segments(l.text) as s, i (i)}{#if s.at}<span class="at">{s.text}</span>{:else}{s.text}{/if}{/each}
					{#if l.from.pib === me?.pib || admin}<button class="del" aria-label="Delete" onclick={() => remove(l)}>×</button>{/if}
				</div>
			{:else}
				<p class="muted">{tab === 'team' && !me?.side ? 'Pick a side to talk to your team.' : 'Nothing said yet.'}</p>
			{/each}
			{#if more}<button class="older" onclick={() => load(true)}>Older</button>{/if}
		</div>
	{/if}

	{#if list.length}
		<div class="at-list" role="listbox" aria-label="Mention">
			{#each list as p, i (p.handle)}
				<button role="option" aria-selected={i === picked} onclick={() => pick(p.handle)}>
					@{p.handle}
					{#if 'pib' in p}<span class="muted">· {p.side ? short[p.side] : 'no side'}{p.online ? ' · online' : ''}</span>{/if}
				</button>
			{/each}
		</div>
	{/if}
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	{#if [...text].length > maxLen * 0.8}<p class="muted" class:down={[...text].length > maxLen}>{[...text].length} / {maxLen}</p>{/if}
	<form onsubmit={send}>
		<input type="text" bind:value={text} onkeydown={keys} {placeholder} aria-label={placeholder} enterkeyhint="send" />
		<button class="primary" disabled={!text.trim()}>Send</button>
	</form>
</section>

<style>
	.chat {
		padding: 14px;
		border-radius: 18px;
		background: var(--surface);
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.head {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.head h2 {
		flex: 1;
		font-family: var(--font-display);
		font-weight: 400;
		font-size: 18px;
	}
	.tabs {
		display: flex;
		gap: 2px;
		padding: 3px;
		border-radius: 10px;
		background: var(--bg);
	}
	.tabs button {
		min-height: 30px;
		padding: 0 10px;
		border: 0;
		border-radius: 8px;
		color: var(--text-2);
		font-size: 12px;
	}
	.tabs button[aria-selected='true'] {
		background: var(--accent);
		color: var(--accent-ink);
		font-weight: 700;
	}
	/* Newest first in the DOM, shown bottom up: the scroll starts at the newest line. */
	.lines {
		height: 18rem;
		overflow-y: auto;
		display: flex;
		flex-direction: column-reverse;
		gap: 8px;
		font-size: 14px;
		line-height: 1.4;
		overflow-wrap: anywhere;
	}
	.lines p {
		margin: 0;
	}
	.line {
		position: relative;
		padding-right: 24px;
	}
	.line.me {
		padding: 8px 24px 8px 10px;
		border-radius: 10px;
		background: color-mix(in srgb, var(--accent) 14%, transparent);
	}
	.line.say {
		color: var(--muted);
		font-size: 13px;
	}
	.at {
		color: var(--accent-tint);
		font-weight: 700;
	}
	.del {
		position: absolute;
		top: 0;
		right: 0;
		min-height: 24px;
		width: 24px;
		padding: 0;
		border: 0;
		color: var(--muted);
		opacity: 0;
	}
	.line:hover .del,
	.del:focus-visible {
		opacity: 1;
	}
	@media (pointer: coarse) {
		.del {
			opacity: 1;
		}
	}
	.conv,
	.back,
	.older {
		justify-content: flex-start;
		border: 0;
		padding: 0 4px;
		text-align: left;
	}
	.conv {
		flex-shrink: 0;
		overflow: hidden;
		white-space: nowrap;
	}
	.conv .muted {
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.on {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--ok);
	}
	.older {
		align-self: center;
		color: var(--muted);
	}
	.at-list {
		padding: 6px;
		border-radius: 12px;
		background: var(--bg);
		border: 1px solid var(--border);
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.at-list button {
		justify-content: flex-start;
		border: 0;
		border-radius: 8px;
		padding: 0 10px;
		font-size: 14px;
	}
	.at-list button[aria-selected='true'] {
		background: color-mix(in srgb, var(--accent) 14%, transparent);
	}
	.chat > p {
		margin: 0;
		font-size: 13px;
	}
	form {
		display: flex;
		gap: 6px;
	}
	input {
		flex: 1;
		min-width: 0;
		height: 44px;
		box-sizing: border-box;
		padding: 0 12px;
		border-radius: 12px;
		border: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		font: inherit;
		font-size: 15px;
	}
	input:focus {
		outline: none;
		border-color: var(--accent);
	}
</style>
```

- [ ] **Step 2: Mount it**

In `frontend/src/routes/play/+page.svelte`, after `import Ghosts from '#lib/Ghosts.svelte';` add
`import Chat from '#lib/Chat.svelte';`, and make the panel's first child the chat:

```svelte
	<aside class="side">
		<Chat />
```

- [ ] **Step 3: Run the checks**

Run: `cd frontend && npm run check && npm test`
Expected: `0 ERRORS 0 WARNINGS`; `ℹ fail 0`. (The game keys ignore the chat's input: `listenKeyboard`
already skips events from `input`.)

- [ ] **Step 4: Commit**

```bash
git add frontend/src/lib/Chat.svelte frontend/src/routes/play/+page.svelte
git commit -m "play: the chat panel"
```

---

### Task 9: Settings (handle) and the admin's mutes

**Files:**
- Create: `frontend/src/lib/HandleForm.svelte`, `frontend/src/routes/settings/+page.svelte`
- Modify: `frontend/src/lib/icons.ts`, `frontend/src/routes/+layout.svelte`, `frontend/src/routes/admin/+page.svelte`

**Interfaces:**
- Consumes: `me`, `setHandle`, `people`, `mutePib`, `Person` (Task 6); `live.hello`.
- Produces: `/settings` (one `<section class="win">` per setting: plans 3 and 5 add theirs); `icons.settings`; the admin page's Pibs section.

- [ ] **Step 1: The handle form**

`frontend/src/lib/HandleForm.svelte`:

```svelte
<script lang="ts">
	// Settings: the Pib's handle, what @mentions and name tags use (social spec, "Handles").
	import * as brain from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';

	let handle = $state('');
	let saved = $state('');
	let error = $state('');
	brain.me().then((p) => p && (handle = saved = p.handle), () => {});

	async function save(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		try {
			const p = await brain.setHandle(handle);
			handle = saved = p.handle;
			if (live.hello) live.hello.me.handle = p.handle; // mentions of the new handle light up at once
		} catch (err) {
			error = (err as Error).message;
		}
	}
</script>

<form class="handle" onsubmit={save}>
	<label for="handle"><h2>Handle</h2></label>
	<p class="muted">How others @mention you and the tag over your ghost. 2 to 16 letters, digits or _.</p>
	<div class="row">
		<span class="at">@</span>
		<input id="handle" bind:value={handle} required minlength="2" maxlength="16" pattern="[A-Za-z0-9_]+" autocomplete="off" spellcheck="false" />
		<button class="primary" disabled={handle === saved}>Save</button>
	</div>
	{#if error}<p class="down" role="alert">{error}</p>{/if}
</form>

<style>
	.handle {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.handle p {
		margin: 0;
		font-size: 0.85rem;
	}
	.row {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.at {
		font-family: var(--font-label);
		color: var(--muted);
	}
	input {
		width: 12rem;
		height: 44px;
		box-sizing: border-box;
		padding: 0 12px;
		border-radius: 12px;
		border: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		font: inherit;
		text-transform: uppercase;
	}
</style>
```

- [ ] **Step 2: The Settings page and its link**

`frontend/src/routes/settings/+page.svelte`:

```svelte
<script lang="ts">
	// One section per setting, each its own component (alerts and going dark join with their plans).
	import HandleForm from '#lib/HandleForm.svelte';
</script>

<main class="settings">
	<h1>Settings</h1>
	<section class="win"><HandleForm /></section>
</main>

<style>
	.settings {
		max-width: 40rem;
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
	}
</style>
```

In `frontend/src/lib/icons.ts`, before `menu:` (the canvas's sliders):

```ts
	settings: 'M4 6h9M17 6h3M4 12h3M11 12h9M4 18h11M19 18h1M15 4v4M9 10v4M17 16v4',
```

In `frontend/src/routes/+layout.svelte`, `nav` gains after the Team entry:

```ts
		{ href: '/settings', label: 'Settings', d: icons.settings },
```

and the `ponytail:` comment in `links()` becomes:

```svelte
	<!-- ponytail: Scores, Dex, Club, Live and Alerts get their slots with their items; no empty buttons until then. Chat lives on /play. -->
```

- [ ] **Step 3: Mutes on the admin page**

In `frontend/src/routes/admin/+page.svelte`, the type import gains `Person`; after `loadConsoles();` add:

```ts
	let people = $state<Person[]>([]);
	brain.people().then((p) => (people = p), fail);

	// Mutes (PPPPv2's presets): a muted Pib reads and plays on, but sends no lines and leaves no notes.
	async function mute(p: Person, length: '10m' | '1h' | '24h' | '0') {
		try {
			await brain.mutePib(p.pib, length);
			people = await brain.people();
		} catch (e) {
			fail(e);
		}
	}
```

and after the consoles' `<button onclick={loadConsoles}>Refresh</button>`, before `</main>`:

```svelte
	<h2>Pibs</h2>
	<ul>
		{#each people as p (p.pib)}
			<li>
				<span><b>@{p.handle}</b> <span class="muted">{p.name}</span>
					{#if p.mutedUntil}<span class="down"> · muted until {new Date(p.mutedUntil).toLocaleString()}</span>{/if}</span>
				{#if p.mutedUntil}<button onclick={() => mute(p, '0')}>Unmute</button>
				{:else}
					<button onclick={() => mute(p, '10m')}>Mute 10 m</button>
					<button onclick={() => mute(p, '1h')}>1 h</button>
					<button onclick={() => mute(p, '24h')}>1 d</button>
				{/if}
			</li>
		{/each}
	</ul>
```

- [ ] **Step 4: Run the checks**

Run: `cd frontend && npm run check && npm test`
Expected: `0 ERRORS 0 WARNINGS`; `ℹ fail 0`.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/HandleForm.svelte frontend/src/routes/settings frontend/src/lib/icons.ts frontend/src/routes/+layout.svelte frontend/src/routes/admin/+page.svelte
git commit -m "settings: the handle; admin: mutes"
```

---

### Task 10: `chat`, reading and HTTP

**Files:**
- Create: `backend/internal/chat/read.go`, `backend/internal/chat/http.go`
- Test: `backend/internal/chat/read_test.go`, `backend/internal/chat/http_test.go`

**Interfaces:**
- Consumes: Task 7's `Service`, `Line`, `Person`, errors, `WaitError`, `people`, and the test `world` (`newWorld`, `pib`, `post`, `maps`, `limits`).
- Produces:
  - `func (s *Service) History(ctx context.Context, reader int64, ch Channel, with, before int64) ([]Line, error)`: 50, newest first; `ErrNoSide` (team without a run), `ErrNoTarget` (dm with nobody or yourself), `ErrBadChan` (say or unknown)
  - `type Conversation struct { With Person; Last Line }`; `func (s *Service) DMs(ctx context.Context, pib int64) ([]Conversation, error)`
  - `func (s *Service) People(ctx context.Context) ([]Person, error)`: by handle, with `Online`
  - `type Handlers struct { S *Service; Me func(context.Context) pibs.Pib }` with `History`, `DMs`, `People`, `Post`, `Delete` (`http.HandlerFunc`s; `Delete` reads path value `id`)

- [ ] **Step 1: Write the failing tests**

`backend/internal/chat/read_test.go`:

```go
package chat_test

import (
	"context"
	"errors"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/chat"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func TestHistory(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, chat.Limits{MaxLen: 300})
	ana, jo, cami, lu := w.pib("ana", runs.Magma), w.pib("jo", runs.Magma), w.pib("cami", runs.Aqua), w.pib("lu", "")
	texts := func(ls []chat.Line) (out []string) {
		for _, l := range ls {
			out = append(out, l.Text)
		}
		return out
	}
	w.post(ana, chat.Team, "", "magma 1")
	w.post(cami, chat.Team, "", "aqua 1")
	w.post(jo, chat.Team, "", "magma 2")
	w.post(lu, chat.All, "", "all 1")
	dm, _ := w.post(ana, chat.DM, "cami", "dm ana-cami")
	w.post(jo, chat.DM, "cami", "dm jo-cami")
	w.post(cami, chat.DM, "ana", "dm cami-ana")
	w.maps[ana.ID] = "MAP_ROUTE101"
	w.post(ana, chat.Say, "", "said")

	got, err := w.s.History(ctx, jo.ID, chat.Team, 0, 0)
	if err != nil || len(got) != 2 || got[0].Text != "magma 2" || got[1].Text != "magma 1" || got[0].From.Handle != "jo" {
		t.Fatalf("magma team: %v %v", texts(got), err)
	}
	if got, _ := w.s.History(ctx, cami.ID, chat.Team, 0, 0); len(got) != 1 || got[0].Text != "aqua 1" {
		t.Fatalf("aqua team: %v", texts(got))
	}
	if _, err := w.s.History(ctx, lu.ID, chat.Team, 0, 0); !errors.Is(err, chat.ErrNoSide) {
		t.Fatalf("team without a side: %v", err)
	}
	if got, _ := w.s.History(ctx, lu.ID, chat.All, 0, 0); len(got) != 1 || got[0].Text != "all 1" {
		t.Fatalf("all: %v", texts(got))
	}
	got, _ = w.s.History(ctx, cami.ID, chat.DM, ana.ID, 0)
	if len(got) != 2 || got[0].Text != "dm cami-ana" || got[1].ID != dm.ID || got[1].To.Handle != "cami" {
		t.Fatalf("dm cami-ana: %+v", got)
	}
	if got, _ := w.s.History(ctx, cami.ID, chat.DM, ana.ID, got[0].ID); len(got) != 1 || got[0].ID != dm.ID {
		t.Fatalf("dm before: %v", texts(got))
	}
	if _, err := w.s.History(ctx, cami.ID, chat.DM, cami.ID, 0); !errors.Is(err, chat.ErrNoTarget) {
		t.Fatalf("dm with yourself: %v", err)
	}
	if _, err := w.s.History(ctx, ana.ID, chat.Say, 0, 0); !errors.Is(err, chat.ErrBadChan) {
		t.Fatalf("say is never read back: %v", err)
	}
	if err := w.s.Delete(ctx, lu, mustFirst(t, w, lu.ID).ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := w.s.History(ctx, lu.ID, chat.All, 0, 0); len(got) != 0 {
		t.Fatalf("deleted line still read: %v", texts(got))
	}

	convs, err := w.s.DMs(ctx, cami.ID)
	if err != nil || len(convs) != 2 || convs[0].With.Handle != "ana" || convs[0].Last.Text != "dm cami-ana" || convs[1].With.Handle != "jo" {
		t.Fatalf("cami's dms: %+v %v", convs, err)
	}
	if convs[0].With.Online != (ana.ID%2 == 1) { // the world's Online: odd ids
		t.Fatalf("online in dms: %+v", convs[0].With)
	}
	people, err := w.s.People(ctx)
	if err != nil || len(people) != 4 || people[0].Handle != "ana" || people[0].Side != runs.Magma || people[3].Handle != "lu" || people[3].Side != "" {
		t.Fatalf("people: %+v %v", people, err)
	}
	if people[0].Online != (ana.ID%2 == 1) {
		t.Fatalf("online: %+v", people[0])
	}
}

// mustFirst is pib's newest line in all.
func mustFirst(t *testing.T, w *world, pib int64) chat.Line {
	got, err := w.s.History(context.Background(), pib, chat.All, 0, 0)
	if err != nil || len(got) == 0 {
		t.Fatalf("no line: %v", err)
	}
	return got[0]
}
```

`backend/internal/chat/http_test.go`:

```go
package chat_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/chat"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func TestHandlers(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, limits)
	ana, cami := w.pib("ana", runs.Magma), w.pib("cami", runs.Aqua)
	as := ana
	h := chat.Handlers{S: w.s, Me: func(context.Context) pibs.Pib { return as }}
	call := func(f http.HandlerFunc, method, target, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, target, strings.NewReader(body))
		if i := strings.LastIndexByte(target, '/'); method == "DELETE" {
			r.SetPathValue("id", target[i+1:])
		}
		rec := httptest.NewRecorder()
		f(rec, r)
		return rec
	}

	rec := call(h.Post, "POST", "/", `{"ch":"dm","to":"@cami","text":"hi"}`)
	var l chat.Line
	if rec.Code != 201 || json.Unmarshal(rec.Body.Bytes(), &l) != nil || l.To == nil || l.To.Pib != cami.ID {
		t.Fatalf("post = %d %s", rec.Code, rec.Body)
	}
	if rec := call(h.Post, "POST", "/", `{"ch":"all","text":"again"}`); rec.Code != 429 || !strings.Contains(rec.Body.String(), `"until"`) {
		t.Fatalf("too fast = %d %s", rec.Code, rec.Body)
	}
	for body, code := range map[string]int{
		`{"ch":"all","text":""}`: 400, `{"ch":"yell","text":"x"}`: 400, `{"ch":"dm","to":"nobody","text":"x"}`: 400,
		`{"ch":"say","text":"x"}`: 409, `{"nope":1}`: 400,
	} {
		if rec := call(h.Post, "POST", "/", body); rec.Code != code {
			t.Errorf("post %s = %d %s, want %d", body, rec.Code, rec.Body, code)
		}
	}
	muted, _ := w.pibs.Mute(ctx, ana.ID, time.Hour)
	as = muted
	if rec := call(h.Post, "POST", "/", `{"ch":"all","text":"x"}`); rec.Code != 403 || !strings.Contains(rec.Body.String(), "muted") {
		t.Fatalf("muted = %d %s", rec.Code, rec.Body)
	}

	if rec := call(h.History, "GET", "/?ch=dm&with="+strconv.FormatInt(cami.ID, 10), ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"hi"`) {
		t.Fatalf("history = %d %s", rec.Code, rec.Body)
	}
	if rec := call(h.History, "GET", "/?ch=say", ""); rec.Code != 400 {
		t.Fatalf("history say = %d", rec.Code)
	}
	if rec := call(h.DMs, "GET", "/", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"handle":"cami"`) {
		t.Fatalf("dms = %d %s", rec.Code, rec.Body)
	}
	if rec := call(h.People, "GET", "/", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"handle":"ana"`) || !strings.Contains(rec.Body.String(), `"mutedUntil"`) {
		t.Fatalf("people = %d %s", rec.Code, rec.Body)
	}

	as = cami
	id := strconv.FormatInt(l.ID, 10)
	if rec := call(h.Delete, "DELETE", "/"+id, ""); rec.Code != 403 {
		t.Fatalf("delete someone else's = %d", rec.Code)
	}
	as = ana
	if rec := call(h.Delete, "DELETE", "/"+id, ""); rec.Code != 204 {
		t.Fatalf("delete own = %d %s", rec.Code, rec.Body)
	}
	if rec := call(h.Delete, "DELETE", "/x", ""); rec.Code != 404 {
		t.Fatalf("delete bad id = %d", rec.Code)
	}
}
```

- [ ] **Step 2: Run them to verify they fail**

Run: `cd backend && go test -count=1 ./internal/chat`
Expected: FAIL to build: `w.s.History undefined`, `undefined: chat.Handlers`.

- [ ] **Step 3: Reading**

`backend/internal/chat/read.go`:

```go
package chat

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Conversation is one of a Pib's DMs: the other Pib and the newest line.
type Conversation struct {
	With Person `json:"with"`
	Last Line   `json:"last"`
}

const lineCols = "id, pib_id, ch, side, to_pib, text, at"

// lines reads lineCols rows into Lines, naming Pibs by their handle now.
func lines(rows pgx.Rows, people map[int64]Person) ([]Line, error) {
	out := []Line{}
	for rows.Next() {
		var l Line
		var side *string
		var to *int64
		if err := rows.Scan(&l.ID, &l.From.Pib, &l.Ch, &side, &to, &l.Text, &l.At); err != nil {
			return nil, err
		}
		l.T, l.Mentions, l.From.Handle = "line", []int64{}, people[l.From.Pib].Handle
		if side != nil {
			l.From.Side = runs.Side(*side)
		}
		if to != nil {
			l.To = &To{*to, people[*to].Handle}
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// History is up to 50 lines of a channel before the line id before (0: the newest), newest
// first, as reader may read them: team is reader's side's; dm is reader's with the Pib with; say is
// never read back.
func (s *Service) History(ctx context.Context, reader int64, ch Channel, with, before int64) ([]Line, error) {
	people, err := s.people(ctx)
	if err != nil {
		return nil, err
	}
	if before <= 0 {
		before = math.MaxInt64
	}
	const tail = " AND id < $1 AND deleted_at IS NULL ORDER BY id DESC LIMIT 50"
	var rows pgx.Rows
	switch ch {
	case Team:
		side := people[reader].Side
		if side == "" {
			return nil, ErrNoSide
		}
		rows, err = s.db.Query(ctx, "SELECT "+lineCols+" FROM messages WHERE ch = 'team' AND side = $2"+tail, before, side)
	case All:
		rows, err = s.db.Query(ctx, "SELECT "+lineCols+" FROM messages WHERE ch = 'all'"+tail, before)
	case DM:
		if _, ok := people[with]; !ok || with == reader {
			return nil, ErrNoTarget
		}
		rows, err = s.db.Query(ctx, "SELECT "+lineCols+` FROM messages WHERE ch = 'dm'
			AND least(pib_id, to_pib) = least($2::bigint, $3::bigint) AND greatest(pib_id, to_pib) = greatest($2::bigint, $3::bigint)`+tail,
			before, reader, with)
	default:
		return nil, ErrBadChan
	}
	if err != nil {
		return nil, fmt.Errorf("history: %w", err)
	}
	defer rows.Close()
	return lines(rows, people)
}

// DMs is every conversation pib has, the most recent first.
func (s *Service) DMs(ctx context.Context, pib int64) ([]Conversation, error) {
	people, err := s.people(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `SELECT DISTINCT ON (least(pib_id, to_pib), greatest(pib_id, to_pib)) `+lineCols+`
		FROM messages WHERE ch = 'dm' AND deleted_at IS NULL AND (pib_id = $1 OR to_pib = $1)
		ORDER BY least(pib_id, to_pib), greatest(pib_id, to_pib), id DESC`, pib)
	if err != nil {
		return nil, fmt.Errorf("dms: %w", err)
	}
	defer rows.Close()
	last, err := lines(rows, people)
	if err != nil {
		return nil, fmt.Errorf("dms: %w", err)
	}
	out := make([]Conversation, 0, len(last))
	for _, l := range last {
		other := l.From.Pib
		if other == pib {
			other = l.To.Pib
		}
		p := people[other]
		p.Online = s.Online(other)
		out = append(out, Conversation{p, l})
	}
	slices.SortFunc(out, func(a, b Conversation) int { return cmp.Compare(b.Last.ID, a.Last.ID) })
	return out, nil
}

// People is every Pib, by handle, with whether they have the site open: the @ list and new DMs.
func (s *Service) People(ctx context.Context) ([]Person, error) {
	people, err := s.people(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Person, 0, len(people))
	for _, p := range people {
		p.Online = s.Online(p.Pib)
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b Person) int { return strings.Compare(strings.ToLower(a.Handle), strings.ToLower(b.Handle)) })
	return out, nil
}
```

- [ ] **Step 4: HTTP**

`backend/internal/chat/http.go`:

```go
package chat

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Handlers serve chat. Their URLs and guards are in app/routes.go; Me is the Pib asking.
type Handlers struct {
	S  *Service
	Me func(context.Context) pibs.Pib
}

// History takes ?ch=team|all|dm&with=<pib, for dm>&before=<line id>.
func (h Handlers) History(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	with, _ := strconv.ParseInt(q.Get("with"), 10, 64)
	before, _ := strconv.ParseInt(q.Get("before"), 10, 64)
	ls, err := h.S.History(r.Context(), h.Me(r.Context()).ID, Channel(q.Get("ch")), with, before)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, ls)
}

func (h Handlers) DMs(w http.ResponseWriter, r *http.Request) {
	cs, err := h.S.DMs(r.Context(), h.Me(r.Context()).ID)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, cs)
}

func (h Handlers) People(w http.ResponseWriter, r *http.Request) {
	ps, err := h.S.People(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, ps)
}

// Post takes {"ch": "team", "to": "", "text": "hi"}; to is a DM's receiver by handle.
func (h Handlers) Post(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Ch   Channel `json:"ch"`
		To   string  `json:"to"`
		Text string  `json:"text"`
	}
	if err := web.Decode(r, &in); err != nil {
		web.Error(w, http.StatusBadRequest, "send {ch, to, text}")
		return
	}
	l, err := h.S.Post(r.Context(), h.Me(r.Context()), in.Ch, in.To, in.Text)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusCreated, l)
}

// Delete deletes the line in path value "id".
func (h Handlers) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		err = ErrNotFound
	} else {
		err = h.S.Delete(r.Context(), h.Me(r.Context()), id)
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func fail(w http.ResponseWriter, err error) {
	var wait WaitError
	switch {
	case errors.As(err, &wait) && wait.Muted:
		web.JSON(w, http.StatusForbidden, map[string]any{"error": "you are muted", "until": wait.Until})
	case errors.As(err, &wait):
		web.JSON(w, http.StatusTooManyRequests, map[string]any{"error": "slow down", "until": wait.Until})
	case errors.Is(err, ErrBadText), errors.Is(err, ErrTooLong), errors.Is(err, ErrBadChan), errors.Is(err, ErrNoTarget):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNoSide), errors.Is(err, ErrNotYours):
		web.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, ErrNowhere):
		web.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrNotFound):
		web.Error(w, http.StatusNotFound, err.Error())
	default:
		slog.Error("chat", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}
```

- [ ] **Step 5: Run the tests to verify they pass**

Run: `cd backend && gofmt -l internal/chat; go vet ./internal/chat && go test -count=1 ./internal/chat`
Expected: no gofmt output; `ok  	github.com/tomassirio/PPPPv3/backend/internal/chat`.

- [ ] **Step 6: Commit**

```bash
git add backend/internal/chat
git commit -m "chat: history, DMs, people, HTTP"
```

---

### Task 11: Bubbles over the game

**Files:**
- Create: `frontend/src/lib/Bubbles.svelte`
- Modify: `frontend/src/routes/play/+page.svelte`

**Interfaces:**
- Consumes: `bubbleOf` (Task 5); `live.listen`, `live.here`, `live.hello`, `Line` (Task 6); plan 1's `place`, `SCREEN_W`, `SCREEN_H`, `TILE` from `ghosts.ts`.
- Produces: `<Bubbles />` in `/play`'s `.screen`, right over `<Ghosts />`.

- [ ] **Step 1: Write the overlay**

`frontend/src/lib/Bubbles.svelte`:

```svelte
<script lang="ts">
	// Chat over the game (social spec, "Bubbles"): a line from a Pib whose ghost is on your screen
	// shows over their name tag for ~5 s, one per Pib, the newest replacing; a DM to you or a line
	// that pinged you shows as an edge bubble with the name, two at most, 8 s each (hover holds),
	// newest on top (canvas NotifyDesk). In GBA pixels like the ghosts: placed in percentages, sized
	// with cqw, nothing measured.
	import { onDestroy, onMount } from 'svelte';
	import { live } from '#lib/live.svelte.ts';
	import type { Line } from '#lib/api.ts';
	import { bubbleOf } from '#lib/chat.ts';
	import { place, SCREEN_H, SCREEN_W, TILE } from '#lib/ghosts.ts';

	const GHOST_MS = 5000;
	let said = $state<Record<number, Line>>({}); // by Pib: the line over their ghost
	let edge = $state<Line[]>([]); // newest first, two at most
	const timers = new Map<number, ReturnType<typeof setTimeout>>();

	onMount(() =>
		live.listen((m) => {
			if (m.t === 'del') {
				for (const [pib, l] of Object.entries(said)) if (l.id === m.id) delete said[+pib];
				edge = edge.filter((l) => l.id !== m.id);
				return;
			}
			const me = live.hello?.me.pib;
			if (me === undefined) return;
			const kind = bubbleOf(m, me);
			if (kind === 'edge') edge = [m, ...edge].slice(0, 2);
			else if (kind === 'ghost' && live.here?.pibs.some((g) => g.pib === m.from.pib)) {
				said[m.from.pib] = m;
				clearTimeout(timers.get(m.from.pib));
				timers.set(
					m.from.pib,
					setTimeout(() => delete said[m.from.pib], GHOST_MS)
				);
			}
		})
	);
	onDestroy(() => timers.forEach(clearTimeout));

	// Over ghosts that are on screen, while your own overlay shows (the overworld).
	const over = $derived.by(() => {
		const here = live.here;
		if (!here?.you.ow) return [];
		return here.pibs.flatMap((g) => {
			const l = said[g.pib];
			const spot = l && place(g.x - here.you.x, g.y - here.you.y);
			return spot?.on ? [{ l, x: spot.x + TILE / 2, y: spot.y }] : [];
		});
	});
	const drop = (id: number) => (edge = edge.filter((l) => l.id !== id));
	const where = (l: Line) => (l.ch === 'dm' ? 'DM' : l.ch === 'team' ? 'Team' : l.ch === 'all' ? 'Everyone' : 'nearby');
</script>

<div class="bubbles" aria-hidden="true">
	{#each over as b (b.l.from.pib)}
		<p class="over" style:left="{(b.x / SCREEN_W) * 100}%" style:top="{(b.y / SCREEN_H) * 100}%">{b.l.text}</p>
	{/each}
</div>
<div class="edge" aria-live="polite">
	{#each edge as l (l.id)}
		<p class="bubble" data-side={l.from.side} onanimationend={(e) => e.target === e.currentTarget && drop(l.id)}>
			<b>{l.from.handle}</b> <span class="muted">· {where(l)}</span><br />{l.text}
		</p>
	{/each}
</div>

<style>
	.bubbles {
		--px: calc(100cqw / 240);
		position: absolute;
		inset: 0;
		container-type: size;
		overflow: hidden;
		pointer-events: none;
	}
	/* Over the ghost's head, above its 9 px name tag. */
	.over {
		position: absolute;
		translate: -50% calc(-100% - 11 * var(--px));
		max-width: calc(110 * var(--px));
		margin: 0;
		padding: calc(2 * var(--px)) calc(4 * var(--px));
		border-radius: calc(4 * var(--px));
		background: rgb(13 14 23 / 0.9);
		color: var(--text);
		font-size: calc(7 * var(--px));
		line-height: 1.3;
		overflow-wrap: anywhere;
		display: -webkit-box;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	/* Top left: the top right holds the earnings toasts. */
	.edge {
		position: absolute;
		top: 0.5rem;
		left: 0.5rem;
		width: min(300px, 60%);
		display: flex;
		flex-direction: column;
		gap: 0.4rem;
		pointer-events: none;
	}
	.bubble {
		margin: 0;
		padding: 8px 12px;
		border: 2px solid var(--accent-tint); /* the sender's side, from data-side */
		border-radius: 16px 16px 16px 4px;
		background: rgb(13 14 23 / 0.92);
		box-shadow: 0 4px 0 rgb(0 0 0 / 0.35);
		font-size: 0.8rem;
		line-height: 1.35;
		overflow-wrap: anywhere;
		pointer-events: auto;
		animation: edge 8s both;
	}
	.bubble:hover {
		animation-play-state: paused;
	}
	@keyframes edge {
		0% {
			opacity: 0;
			transform: translateX(-12px);
		}
		3%,
		94% {
			opacity: 1;
			transform: none;
		}
		100% {
			opacity: 0;
		}
	}
	@keyframes fade {
		0%,
		100% {
			opacity: 0;
		}
		3%,
		94% {
			opacity: 1;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.bubble {
			animation-name: fade;
		}
	}
</style>
```

- [ ] **Step 2: Mount it**

In `frontend/src/routes/play/+page.svelte`, add `import Bubbles from '#lib/Bubbles.svelte';` after the
`Ghosts` import; put `<Bubbles />` on the line after `<Ghosts />`; the stacking comment becomes:

```svelte
				<!-- Stacking inside .screen bottom up: canvas, turf tint, ghosts, chat bubbles, fast badge, overlay, toasts, today. Keep it. -->
```

- [ ] **Step 3: Run the checks**

Run: `cd frontend && npm run check && npm test && npm run build`
Expected: `0 ERRORS 0 WARNINGS`; `ℹ fail 0`; `✔ done`.

- [ ] **Step 4: Commit**

```bash
git add frontend/src/lib/Bubbles.svelte frontend/src/routes/play/+page.svelte
git commit -m "play: chat bubbles over ghosts, edge bubbles for DMs and mentions"
```

---

### Task 12: Wiring in `app`, routes and docs

**Files:**
- Modify: `backend/internal/app/brain.go`, `backend/internal/app/routes.go`, `backend/internal/app/live.go`, `docs/architecture.md`
- Delete: `backend/internal/app/live_test.go`

**Interfaces:**
- Consumes: `chat.New`, `chat.Limits`, `chat.Handlers`, `Service.Send/Online/Near/Loop` (Tasks 7, 10); `pibs.Handlers`, `pibs.AdminHandlers.Mute`, `pibs.Pib.Handle/MutedUntil` (Task 1); `live.Hub.Online` (Task 3); `ground.Service.Near` (Task 3); `config.Config` chat fields (Task 4).
- Produces: the routes below; `hello`'s `me.handle` (the real handle), `me.mutedUntil`, `limits.chatMaxLen`; `app.meOf(ctx) pibs.Pib`. `chatSvc.OnPing` stays nil here: plan 3 sets it.

- [ ] **Step 1: Find plan 1's stand-in**

Run: `cd backend && grep -n "tagOf" internal/app/*.go`
Expected: `brain.go`, `live.go` and `live_test.go` use `tagOf`, the name tag until handles existed.

- [ ] **Step 2: `hello` with the handle, the mute and the limits**

Run `git rm backend/internal/app/live_test.go` (it tested only `tagOf`); `backend/internal/app/live.go` becomes:

```go
package app

import (
	"context"
	"errors"
	"log/slog"

	"github.com/tomassirio/PPPPv3/backend/internal/auth"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// hello is what a new /ws/live socket gets first: who the Pib is (with their mute's end) and the
// chat's limits, then their map if they stand on one. Later plans add unread alerts and the dark end.
func hello(rs *runs.Service, g *ground.Service, chatMaxLen int) func(context.Context, int64) []any {
	return func(ctx context.Context, pib int64) []any {
		p, _ := auth.Current(ctx)
		me := map[string]any{"pib": pib, "handle": p.Handle, "side": nil, "mutedUntil": p.MutedUntil}
		r, err := rs.Current(ctx, pib)
		if err == nil {
			me["side"] = r.Side
		} else if !errors.Is(err, runs.ErrNoRun) {
			slog.Warn("live hello: run", "pib", pib, "err", err)
		}
		out := []any{map[string]any{"t": "hello", "me": me, "limits": map[string]any{"chatMaxLen": chatMaxLen}}}
		if h, ok := g.Here(pib); ok {
			out = append(out, h)
		}
		return out
	}
}
```

- [ ] **Step 3: Build the chat service**

In `backend/internal/app/brain.go`, the imports gain `"github.com/tomassirio/PPPPv3/backend/internal/chat"`.
After `consoles.OnWhere = groundSvc.Move ...`:

```go
	chatSvc := chat.New(db, rdb, pibsSvc, runsSvc, chat.Limits{MaxLen: cfg.ChatMaxLen, Every: cfg.ChatEvery,
		MassEvery: cfg.MassMentionEvery, Retention: cfg.ChatRetention})
	chatSvc.Send, chatSvc.Online, chatSvc.Near = hub.Send, hub.Online, groundSvc.Near // lines out on /ws/live; say reaches the map
	go chatSvc.Loop(ctx)
```

In the `play` handler, the ghost's tag is the handle:

```go
				groundSvc.Playing(me.ID, ground.Who{Handle: me.Handle, Side: string(run.Side), Game: cart.Game})
```

and the `live:` line of `handlers{...}` becomes three:

```go
		live:   hub.Handler(pibOf, hello(runsSvc, groundSvc, cfg.ChatMaxLen)),
		chat:   chat.Handlers{S: chatSvc, Me: meOf},
		me:     pibs.Handlers{S: pibsSvc, PibOf: pibOf},
```

Before `// cartOf is what`, add:

```go
// meOf is the signed-in Pib; only used behind auth.Required.
func meOf(ctx context.Context) pibs.Pib {
	p, _ := auth.Current(ctx)
	return p
}
```

- [ ] **Step 4: The routes**

In `backend/internal/app/routes.go`, the imports gain `"github.com/tomassirio/PPPPv3/backend/internal/chat"`;
`handlers` gains, after `live`:

```go
	chat   chat.Handlers
	me     pibs.Handlers
```

before `// Workers: in-cluster only`:

```go
	// Chat (sending is HTTP; lines arrive on /ws/live)
	signedIn("GET /api/v1/chat", h.chat.History)        // ?ch=team|all|dm&with=<pib>&before=<id>: 50, newest first
	signedIn("GET /api/v1/chat/dms", h.chat.DMs)        // conversations: the other Pib and the last line
	signedIn("POST /api/v1/chat", h.chat.Post)          // {"ch": "dm", "to": "JO", "text": "hi"} → 201 the line
	signedIn("DELETE /api/v1/chat/{id}", h.chat.Delete) // own line, or any by an admin
	signedIn("GET /api/v1/people", h.chat.People)       // every Pib: handle, name, side, online (@ list, DMs)
	signedIn("PUT /api/v1/me/handle", h.me.SetHandle)   // {"handle": "JO"}

```

and after the snapshot restore row:

```go
	admin("POST /api/v1/admin/pibs/{pib}/mute", h.pibs.Mute) // {"for": "10m" | "1h" | "24h" | "0"}
```

- [ ] **Step 5: The docs**

In `docs/architecture.md`:

- the `platform/...` row's hub becomes `the live socket hub (live: /ws/live, Send(pib, v), Online(pib), out only)`;
- the `pibs` row's "Owns" becomes `Pibs, allowlist, access requests, handles (made in the database at insert, changed in Settings), admin mutes`;
- after the `turf`... rows, before `emu`, add:

```markdown
| `chat` | The four channels (team, all, dm, say): lines, who they reach, mentions and the pings they make (`OnPing`), rate limits, mute checks, delete, history and its retention, the people list | `platform`, `pibs`, `runs` |
```

- the arch test sentence lists `` `ground`, `chat` and `gen3` ``.

- [ ] **Step 6: Run everything**

Run: `cd backend && gofmt -l . ; go vet ./... && go test -count=1 ./...`
Expected: no gofmt output, no vet output; every package `ok` (ROM tests skip without `PPPP_TEST_ROMS`).

- [ ] **Step 7: Commit**

```bash
git add backend/internal/app docs/architecture.md
git commit -m "app: wire chat, handles and mutes; hello with limits"
```

---

### Task 13: Whole check, by hand, PR

**Files:** none (fixes found here go in the task that owns the file).

**Interfaces:**
- Consumes: everything above.
- Produces: a PR.

- [ ] **Step 1: Every test**

```bash
cd backend && gofmt -l . && go vet ./... && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./...
cd ../frontend && npm run check && npm test
cd .. && helm lint chart
```

Expected: no gofmt or vet output; every Go package `ok`; `0 ERRORS 0 WARNINGS`; `ℹ fail 0`;
`1 chart(s) linted, 0 chart(s) failed`.

- [ ] **Step 2: Run it with three Pibs**

```bash
docker compose up -d
cd backend && set -a && . ../.env && set +a && PPPP_DEV_LOGIN=true go run ./cmd/pppp3 brain
cd frontend && npm run dev -- --host 127.0.0.1 --port 5173
```

Sign in through the dev login in three browser profiles: `a@x.io` (admin) and `b@x.io` on Magma
(Ruby), `c@x.io` on Aqua (Sapphire), e.g.
`http://127.0.0.1:5173/api/v1/auth/dev?email=a@x.io&admin=true`. Open `/play` in all three and walk
a and c onto the same route.

Expected:
- ghost tags show handles. The dev login names a Pib after the email's local part, and `a` is too
  short for a handle, so they start as `PIB`, `PIB2`, `PIB3`: set them in `/settings` to `ANA`,
  `BEA`, `CAMI` (a taken one says "that handle is taken"), then reopen `/play` for the tags;
- a Team line from ANA reaches BEA, not CAMI; an Everyone line reaches all three;
- `@cami hi` from ANA in Team pings nobody (CAMI does not read Magma's team); in Everyone it shows
  an edge bubble on CAMI's screen, top left, gone after 8 s;
- `/say hello` from ANA shows a bubble over ANA's ghost on CAMI's screen for ~5 s, and "nearby" in
  CAMI's panel; BEA, elsewhere, gets nothing; `/say` from BEA answers "stand somewhere first";
- `/dm @cami rematch?` appears under DMs for both; CAMI gets an edge bubble;
- two lines within a second: "Slow down a second"; `@all` twice within 10 minutes: the second
  pings nobody;
- ANA's × deletes her line everywhere at once; BEA has no × on ANA's lines; the admin page mutes
  BEA for 10 m, after which BEA's sends answer "Muted until HH:MM" and BEA still reads;
- DevTools → Network → WS on `/ws/live`: `hello` carries `limits.chatMaxLen: 300` and `me.mutedUntil`.

- [ ] **Step 3: Push and open the PR**

```bash
git push -u origin feat/social-chat
gh pr create --title "Social 2: chat" --body "$(cat <<'EOF'
Social plan 2 (docs/superpowers/plans/2026-12-08-social-2-chat.md):

- pibs: handles (made by a trigger at insert, backfilled; PUT /api/v1/me/handle), admin mutes
- chat: team / all / dm / say, reach, server-side mentions (@team and @all rate-limited), 1 s rate limit, soft delete, hourly retention; history, DMs, people
- chat.Service.OnPing: the DM/mention hook social plan 3 (alerts) consumes
- /ws/live: line and del; hello with the handle, mutedUntil and chatMaxLen
- /play: the chat panel, bubbles over ghosts, edge bubbles; /settings (handle); admin mutes
- chart: PPPP_CHAT_MAX_LEN, PPPP_CHAT_EVERY, PPPP_MASS_MENTION_EVERY, PPPP_CHAT_RETENTION in brain.settings

Migration 0007_chat.sql: renumber at merge if another social plan took 0007 first.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
EOF
)"
```

Do not merge: the `test` check must go green and the user merges.

