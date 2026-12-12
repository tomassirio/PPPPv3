# Rookie Mode Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A Pib is a Rookie or Normal: stored, picked once after the side pick, changeable in Settings, shown as a chip.

**Architecture:** A nullable `pibs.mode` column, read in `pibs.Pib.Mode` ("" = not chosen) and set by `PUT /api/v1/me/mode`. The frontend keeps the mode in a shared rune (`#lib/mode.svelte.ts`) so the layout's redirect and chip see a change made on `/mode` or Settings at once.

**Tech Stack:** Go 1.x, pgx, Postgres; SvelteKit SPA, Svelte 5 runes, TypeScript.

## Global Constraints

- Spec: `docs/superpowers/specs/2026-12-11-rookie-mode-design.md`.
- Modes are exactly `rookie` and `normal`; NULL in the DB, `""` in JSON, means not chosen.
- Pick screen copy: title "How do you want to start?"; Rookie "What now? shows up when you are stuck, and battle advice beside the screen."; Normal "Just the game. What now? and advice are in the menu if you want them."; button "Pick one" (disabled) / "Start as a Rookie" / "Start as Normal"; footer "Change any time in Settings".
- Redirect to `/mode` from every route but `/`, `/pending`, `/start`, `/mode`.
- No buddy offer, no v2 suggestion.
- Page height from CSS dvh/svh only. Never commit ROMs, saves, secrets.
- Commits end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

---

### Task 1: Backend mode

**Files:**
- Create: `backend/migrations/0023_pib_mode.sql`
- Modify: `backend/internal/pibs/pibs.go` (Pib struct, `cols`, `scan`, errors, new `SetMode`)
- Modify: `backend/internal/pibs/http.go` (new `Handlers.SetMode`)
- Modify: `backend/internal/app/routes.go` (beside `PUT /api/v1/me/sprite`, line ~181)
- Test: `backend/internal/pibs/pibs_test.go`, `backend/internal/pibs/http_test.go`

**Interfaces:**
- Produces: `GET /api/v1/me` JSON gains `"mode": "" | "rookie" | "normal"`; `PUT /api/v1/me/mode` `{"mode":"rookie"}` returns 200 with the Pib, 400 otherwise.

- [ ] **Step 1: Write the failing tests**

Append to `backend/internal/pibs/pibs_test.go`:

```go
func TestMode(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "A")
	if a.Mode != "" {
		t.Fatalf("new pib mode = %q", a.Mode)
	}
	for _, m := range []string{"rookie", "normal"} {
		p, err := s.SetMode(ctx, a.ID, m)
		if err != nil || p.Mode != m {
			t.Fatalf("set %s = %q %v", m, p.Mode, err)
		}
	}
	if _, err := s.SetMode(ctx, a.ID, "pro"); !errors.Is(err, pibs.ErrBadMode) {
		t.Fatalf("bad mode: %v", err)
	}
	if _, err := s.SetMode(ctx, 999, "rookie"); !errors.Is(err, pibs.ErrNotFound) {
		t.Fatalf("unknown pib: %v", err)
	}
	if p, _ := s.ByID(ctx, a.ID); p.Mode != "normal" {
		t.Fatalf("stored = %q", p.Mode)
	}
}
```

Append to `backend/internal/pibs/http_test.go`:

```go
func TestSetModeHandler(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "Ana")
	h := pibs.Handlers{S: s, PibOf: func(context.Context) int64 { return a.ID }}
	for body, code := range map[string]int{`{"mode":"rookie"}`: 200, `{"mode":"pro"}`: 400, `{}`: 400, `nope`: 400} {
		w := httptest.NewRecorder()
		h.SetMode(w, httptest.NewRequest("PUT", "/", strings.NewReader(body)))
		if w.Code != code {
			t.Errorf("mode %s = %d %s, want %d", body, w.Code, w.Body, code)
		}
	}
	if p, _ := s.ByID(ctx, a.ID); p.Mode != "rookie" {
		t.Fatalf("stored = %q", p.Mode)
	}
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `cd backend && go test -count=1 -run 'TestMode|TestSetModeHandler' ./internal/pibs/`
Expected: build failure, `s.SetMode undefined`.

- [ ] **Step 3: Implement**

`backend/migrations/0023_pib_mode.sql`:

```sql
-- Rookie mode (roadmap 5): NULL until the Pib picks on /mode.
ALTER TABLE pibs ADD COLUMN IF NOT EXISTS mode text CHECK (mode IN ('rookie', 'normal'));
```

`backend/internal/pibs/pibs.go`:

```go
// in Pib, after EmailAlerts:
	Mode        string     `json:"mode"`                 // "rookie" or "normal"; "" until picked on /mode
```

```go
// in the var block:
	ErrBadMode     = errors.New("a mode is rookie or normal")
```

```go
const cols = "id, email, name, picture, sprite, role, defected_at, handle, muted_until, email_alerts, coalesce(mode, '')"

// in scan:
	err := row.Scan(&p.ID, &p.Email, &p.Name, &p.Picture, &p.Sprite, &p.Role, &p.DefectedAt, &p.Handle, &p.MutedUntil, &p.EmailAlerts, &p.Mode)
```

Before `SetEmailAlerts`:

```go
// SetMode sets the Pib's play mode: rookie or normal.
func (s *Service) SetMode(ctx context.Context, id int64, mode string) (Pib, error) {
	if mode != "rookie" && mode != "normal" {
		return Pib{}, ErrBadMode
	}
	return scan(s.db.QueryRow(ctx, "UPDATE pibs SET mode = $2 WHERE id = $1 RETURNING "+cols, id, mode))
}
```

Check with `grep -n "cols\|RETURNING" backend/internal/pibs/pibs.go` that every query listing columns uses `cols` (a hand-written column list would now miss `mode`); fix any that do not.

`backend/internal/pibs/http.go`, after `SetSprite`:

```go
// SetMode takes {"mode": "rookie"} or {"mode": "normal"}: 400 for anything else.
func (h Handlers) SetMode(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Mode string `json:"mode"`
	}
	if err := web.Decode(r, &in); err != nil {
		web.Error(w, http.StatusBadRequest, ErrBadMode.Error())
		return
	}
	p, err := h.S.SetMode(r.Context(), h.PibOf(r.Context()), in.Mode)
	switch {
	case errors.Is(err, ErrBadMode):
		web.Error(w, http.StatusBadRequest, err.Error())
	case err != nil:
		fail(w, err)
	default:
		web.JSON(w, http.StatusOK, p)
	}
}
```

`backend/internal/app/routes.go`, after the sprite line:

```go
	signedIn("PUT /api/v1/me/mode", h.me.SetMode)       // {"mode": "rookie"} or "normal"
```

- [ ] **Step 4: Run the tests**

Run: `cd backend && gofmt -l . && go vet ./... && go test -count=1 ./internal/pibs/ ./internal/app/`
Expected: no gofmt output, PASS.

- [ ] **Step 5: Confirm reset-world keeps the mode**

Run: `grep -rn "pibs" backend/internal/*/reset*.go backend/cmd/pppp3/*.go | grep -i "update\|truncate\|delete"`
Expected: nothing touches `pibs.mode`. If reset-world clears pibs columns, leave `mode` out of it.

- [ ] **Step 6: Commit**

```bash
git add backend
git commit -m "feat(pibs): rookie or normal mode, PUT /api/v1/me/mode

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 2: Frontend pick screen, redirect, Settings, chip

**Files:**
- Create: `frontend/src/lib/mode.svelte.ts`
- Create: `frontend/src/routes/mode/+page.svelte`
- Modify: `frontend/src/lib/api.ts` (`Pib.mode`, `setMode`)
- Modify: `frontend/src/routes/+layout.svelte` (load mode, redirect, chips)
- Modify: `frontend/src/routes/+page.svelte` (home routing)
- Modify: `frontend/src/routes/start/+page.svelte` (after the side, `/mode`)
- Modify: `frontend/src/routes/settings/+page.svelte` (Play mode section)

**Interfaces:**
- Consumes: Task 1's `mode` on `GET /api/v1/me` and `PUT /api/v1/me/mode`.

- [ ] **Step 1: API and shared state**

`frontend/src/lib/api.ts`: in `Pib`, after `emailAlerts: boolean;`:

```ts
	/** Rookie mode: '' until picked on /mode. */
	mode: Mode | '';
```

Above `export type Pib`:

```ts
export type Mode = 'rookie' | 'normal';
```

After `setSprite`:

```ts
export const setMode = (mode: Mode) => api<Pib>('PUT', '/api/v1/me/mode', { mode });
```

`frontend/src/lib/mode.svelte.ts`:

```ts
import type { Mode } from './api.ts';

// The signed-in Pib's play mode, shared so the layout's redirect and chip see a pick at once.
// undefined while loading or signed out; '' until picked on /mode.
export const me = $state<{ mode: Mode | '' | undefined }>({ mode: undefined });
```

- [ ] **Step 2: Layout**

`frontend/src/routes/+layout.svelte`:

Import: `import { me } from '#lib/mode.svelte.ts';`

Replace line 27 with:

```ts
	brain.me().then((p) => ((pib = p), (me.mode = p?.mode)), () => (pib = null)); // 403 "coming soon": nobody, here
```

After the signed-out redirect effect (line ~45), add:

```ts
	// No mode yet: pick one first (/start sends here after the side; /mode sends to /start without a run).
	const pickFree = ['/', '/pending', '/start', '/mode'];
	$effect(() => {
		if (gated || me.mode !== '' || pickFree.includes(page.url.pathname)) return;
		goto('/mode', { replaceState: true });
	});
```

Mobile header, after the side chip (line ~199):

```svelte
			{#if me.mode === 'rookie'}<span class="chip rookie">Rookie</span>{/if}
```

Desktop avatar menu head (line ~169), after `{/if}` of `myCard` inside the `<span>`:

```svelte
{#if me.mode === 'rookie'}<small class="muted">Rookie mode</small>{/if}
```

Drawer `.me` line (~213): change `<small>{sideName[run.side]} · {gameName[run.game]}</small>` to
`<small>{sideName[run.side]} · {gameName[run.game]}{me.mode === 'rookie' ? ' · Rookie' : ''}</small>`.

- [ ] **Step 3: Home and /start**

`frontend/src/routes/+page.svelte`, replace the `goto` line with:

```ts
		await goto(!(await brain.run()) ? '/start' : p.mode ? '/play' : '/mode', { replaceState: true });
```

and update the comment: `// Signed in: to the game, or first to picking a side, then a mode. Signed out: the sign-in page.`

`frontend/src/routes/start/+page.svelte`, in `go()`: `await goto('/play');` becomes `await goto('/mode');`. The `load` redirect for a Pib with a run stays `/play` (the layout sends on to `/mode` when needed).

- [ ] **Step 4: The pick screen**

`frontend/src/routes/mode/+page.svelte`:

```svelte
<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import type { Mode } from '#lib/api.ts';
	import { me } from '#lib/mode.svelte.ts';

	// Right after the side pick (canvas ModePickDesk). No run yet: the side comes first.
	brain.run().then((r) => r || goto('/start', { replaceState: true }), () => {});

	const modes: { id: Mode; name: string; text: string }[] = [
		{ id: 'rookie', name: 'Rookie', text: 'What now? shows up when you are stuck, and battle advice beside the screen.' },
		{ id: 'normal', name: 'Normal', text: 'Just the game. What now? and advice are in the menu if you want them.' }
	];
	let picked = $state<Mode>();
	let error = $state('');

	async function go() {
		if (!picked) return;
		error = '';
		try {
			me.mode = (await brain.setMode(picked)).mode;
			await goto('/play');
		} catch (e) {
			error = (e as Error).message;
		}
	}
</script>

<main>
	<h1>How do you want to start?</h1>
	<div class="modes" role="radiogroup" aria-label="Play mode">
		{#each modes as m (m.id)}
			<button class="panel mode" role="radio" aria-checked={picked === m.id} onclick={() => (picked = m.id)}>
				<h2>{m.name}</h2>
				<p class="muted">{m.text}</p>
			</button>
		{/each}
	</div>
	<button class="primary pill" disabled={!picked} onclick={go}>
		{picked === 'rookie' ? 'Start as a Rookie' : picked === 'normal' ? 'Start as Normal' : 'Pick one'}
	</button>
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	<p class="muted small">Change any time in Settings</p>
</main>

<style>
	main {
		display: grid;
		justify-items: center;
		align-content: center;
		gap: 1.25rem;
		min-height: 80dvh;
		padding: 1.5rem;
		text-align: center;
	}
	h1,
	h2,
	p {
		margin: 0;
	}
	.modes {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 18rem));
		gap: 1rem;
	}
	.mode {
		display: grid;
		gap: 0.5rem;
		padding: 1.25rem;
		text-align: left;
		cursor: pointer;
		border: 2px solid transparent;
	}
	.mode[aria-checked='true'] {
		border-color: var(--accent);
	}
	.small {
		font-size: 0.85rem;
	}
	@media (max-width: 600px) {
		.modes {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
```

- [ ] **Step 5: Settings**

`frontend/src/routes/settings/+page.svelte`:

Import `import { me } from '#lib/mode.svelte.ts';` and `type Mode` from api.

Add beside `toggleEmail`:

```ts
	async function pickMode(mode: Mode) {
		error = '';
		try {
			me.mode = (await brain.setMode(mode)).mode;
			if (pib) pib.mode = me.mode;
		} catch (err) {
			error = (err as Error).message;
		}
	}
```

Before the Alerts section (inside `{#if pib}`, so one `{#if pib}` holds both):

```svelte
				<section class="panel mode">
					<h2>Play mode</h2>
					<label class="check">
						<input type="radio" name="mode" checked={pib.mode === 'rookie'} onchange={() => pickMode('rookie')} />
						Rookie: What now? when you are stuck, and battle advice beside the screen
					</label>
					<label class="check">
						<input type="radio" name="mode" checked={pib.mode === 'normal'} onchange={() => pickMode('normal')} />
						Normal: just the game, help in the menu
					</label>
				</section>
```

- [ ] **Step 6: Check and test**

Run: `cd frontend && npm run check && npm test`
Expected: 0 errors, tests PASS.

- [ ] **Step 7: Browser check (isolated stack, never the user's ports)**

Start an isolated Postgres/Redis and brain (`PPPP_BRAIN_URL` pointing at itself, `PPPP_DEV_TOOLS=true`, dev login) and a Vite on a free port proxying to it; headless Chrome with `--mute-audio`. Walk: dev sign in, pick a side, land on `/mode` with "Pick one" disabled, pick Rookie, button reads "Start as a Rookie", go to `/play`, Rookie chip shows; open `/settings`, switch to Normal, chip gone; set `mode = NULL` in the DB for that Pib, open `/turf`: redirected to `/mode`. Screenshot `/mode` desktop and phone width. Stop only your own processes, drop your containers.

- [ ] **Step 8: Commit**

```bash
git add frontend
git commit -m "feat: rookie mode pick screen, Settings, chip

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```
