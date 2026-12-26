# Hoenn UI 1: the move, the tabs and Team. Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans (or superpowers:subagent-driven-development) to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Every change of screen is one move through Hoenn with the war seam as its edge, the phone's tabs join it, and Team is the first screen in the poster's look.

**Architecture:** `place.ts` says which way to move; `Seam.svelte` hooks SvelteKit's `onNavigate` to the browser's View Transitions and holds all the motion's CSS. The tabs and Team are changes to their own files.

**Tech Stack:** SvelteKit 3, Svelte 5 runes, TypeScript, View Transitions API. No new dependency.

Spec: `docs/superpowers/specs/2026-12-26-hoenn-ui-design.md`. Canvas: https://claude.ai/artifact/VkGP9t6UsxGPzoBuzdNQrZ

The code below was applied to a copy of the frontend on 2026-12-26: `npm run check`, `npm test` and the build passed. **It has never been seen running.** Task 4 is where the look and the motion get judged; expect to tune there.

## Global Constraints

- 440 ms, `cubic-bezier(0.32, 0.02, 0.12, 1)`, for everything that moves (`--go`).
- Cream `#fff8ee`, black `#14090f`, titles in `'Dela Gothic One'` (already loaded in `app.html`).
- Reduced motion: no move at all.
- Do not touch `Pad.svelte` or `Casing.svelte`. No helper or tip text. No new dependency.
- Never set `transform` beside `translate`, `rotate` or `scale` in one rule (`css.test.ts`).
- Never commit `openrouter-auth.mjs`, `.openidea/`, `ppppv3-trailer.mp4` or `frontend/static/_canvas.html`: they lie untracked in the checkout. Add files by name.
- `main` is protected: a PR with `test` green. Commit, push and open the PR only as the user asked.

---

### Task 1: The move

**Files:**
- Create: `frontend/src/lib/place.ts`, `frontend/src/lib/Seam.svelte`
- Test: `frontend/src/lib/place.test.ts`
- Modify: `frontend/src/app.css` (tokens), `frontend/src/routes/+layout.svelte` (mount)

**Interfaces:**
- Produces: `way(from: string, to: string): 'l' | 'r' | null`; CSS variables `--go` (time and curve), `--cream`, `--black`, `--poster` on `:root`.

- [ ] **Step 1: Branch from the current main** (the local `main` is behind)

```bash
git fetch origin && git switch -c feat/hoenn-move origin/main
```

If git refuses because of local changes, stop and ask: they are the user's.

- [ ] **Step 2: Write the failing test**, `frontend/src/lib/place.test.ts`

```ts
// node --test (npm test): which way the land moves between screens.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { way } from './place.ts';

test('way: as the tabs lie', () => {
	assert.equal(way('/team', '/scoreboard'), 'r');
	assert.equal(way('/scoreboard', '/team'), 'l');
	assert.equal(way('/play', '/dex'), 'r');
	assert.equal(way('/dex', '/nuzlocke'), 'l');
	assert.equal(way('/dex', '/hall'), 'r');
});

test('way: a page inside a place counts as that place', () => {
	assert.equal(way('/turf/route118', '/team'), 'r');
	assert.equal(way('/turf', '/turf/route118'), null);
	assert.equal(way('/team/watch', '/team'), null);
});

test('way: screens outside Hoenn do not move', () => {
	assert.equal(way('/', '/play'), null);
	assert.equal(way('/start', '/play'), null);
	assert.equal(way('/settings', '/admin'), null);
});
```

- [ ] **Step 3: See it fail**

Run: `cd frontend && node --test src/lib/place.test.ts`
Expected: FAIL, `Cannot find module` for `place.ts`.

- [ ] **Step 4: Write `frontend/src/lib/place.ts`**

```ts
/** The screens left to right, as the tabs lie. Not here (sign-in, /start, admin): no move. */
const places = ['play', 'nuzlocke', 'turf', 'team', 'scoreboard', 'dex', 'hall', 'veterans', 'alerts', 'settings', 'trainer'];
const at = (path: string) => places.indexOf(path.split('/')[1]);

/** Which side the next screen comes from, or null: the same place, or one that is not in Hoenn. */
export function way(from: string, to: string): 'l' | 'r' | null {
	const a = at(from);
	const b = at(to);
	if (a < 0 || b < 0 || a === b) return null;
	return b > a ? 'r' : 'l';
}
```

- [ ] **Step 5: See it pass**

Run: `cd frontend && node --test src/lib/place.test.ts`
Expected: 3 pass, 0 fail.

- [ ] **Step 6: Add the poster's tokens to `frontend/src/app.css`**

```diff
diff --git a/frontend/src/app.css b/frontend/src/app.css
--- a/frontend/src/app.css
+++ b/frontend/src/app.css
@@ -41,6 +41,10 @@
 	--accent-deep: #221f16;
 	--accent-ink: #1b180e;
 	--accent-soft: color-mix(in srgb, var(--accent) 13%, transparent);
+	/* The poster's own colours and letters (sign-in, the seam, titles): the same in light and dark. */
+	--cream: #fff8ee;
+	--black: #14090f;
+	--poster: 'Dela Gothic One', var(--font-display);
 	--font-display: 'Inter', system-ui, sans-serif;
 	--font-pixel: 'Silkscreen', monospace;
 	--font-body: 'Inter', system-ui, sans-serif;
```

- [ ] **Step 7: Write `frontend/src/lib/Seam.svelte`**

```svelte
<script lang="ts">
	// Moving between screens: one land, the war seam is the edge of the next place. The browser's view
	// transition holds the last screen; this picks the way, measures, and lends it the seam. The bars
	// have names of their own (view-transition-name), so they stay put.
	import { onNavigate } from '$app/navigation';
	import { way } from './place.ts';

	let moves = 0;
	onNavigate((nav) => {
		const dir = nav.from && nav.to && way(nav.from.url.pathname, nav.to.url.pathname);
		if (!dir || !document.startViewTransition || matchMedia('(prefers-reduced-motion: reduce)').matches) return;
		if (nav.type === 'popstate' && nav.event.hasUAVisualTransition) return; // the phone's own back swipe already moved it
		const root = document.documentElement;
		const box = document.querySelector('.content')?.getBoundingClientRect();
		if (!box) return;
		const n = ++moves;
		const y = scrollY;
		root.dataset.go = dir;
		root.style.setProperty('--go-x', `${box.left}px`);
		root.style.setProperty('--go-w', `${box.width}px`);
		return new Promise<void>((resolve) => {
			const move = document.startViewTransition(async () => {
				resolve();
				await nav.complete.catch(() => {});
				root.style.setProperty('--go-y', `${scrollY - y}px`); // the last screen stays where it was scrolled to
				root.dataset.seam = '';
			});
			move.ready.catch(() => {}); // skipped: a newer move, or a hidden page
			move.finished.finally(() => {
				if (n !== moves) return;
				delete root.dataset.go;
				delete root.dataset.seam;
			});
		});
	});
</script>

<div class="seam" aria-hidden="true"><i></i><i></i><i></i><i></i></div>

<style>
	.seam {
		display: none;
		position: fixed;
		inset: 0 auto 0 var(--go-x);
		width: 58px;
		pointer-events: none;
	}
	:global(:root[data-seam]) .seam {
		display: block;
		view-transition-name: seam;
	}
	:global(:root[data-go='l']) .seam {
		scale: -1 1;
	}
	i {
		--e: 0px;
		position: absolute;
		inset: 0;
		background: var(--black);
		clip-path: polygon(
			calc(var(--e) + 14px) 0,
			calc(var(--e) + 2px) 9%,
			calc(var(--e) + 17px) 17%,
			var(--e) 29%,
			calc(var(--e) + 13px) 38%,
			calc(var(--e) + 3px) 47%,
			calc(var(--e) + 18px) 58%,
			calc(var(--e) + 1px) 69%,
			calc(var(--e) + 15px) 79%,
			calc(var(--e) + 4px) 90%,
			calc(var(--e) + 16px) 100%,
			100% 100%,
			100% 0
		);
	}
	i:nth-child(2) {
		--e: 13px;
		background: var(--cream);
	}
	i:nth-child(3) {
		--e: 24px;
		background: var(--accent);
	}
	i:nth-child(4) {
		--e: 34px;
	}

	/* Names only while moving: a name makes a stacking context. */
	:global {
		:root[data-go] {
			.content {
				view-transition-name: place;
				background: var(--bg);
			}
			.rail-col {
				view-transition-name: rail;
			}
			.top {
				view-transition-name: top;
			}
			.war-strip {
				view-transition-name: war;
			}
			.mob-tabs {
				view-transition-name: tabs;
			}
		}
		:root[data-go]::view-transition {
			pointer-events: none;
		}
		:root[data-go]::view-transition-group(*) {
			animation: none;
			z-index: 3;
		}
		:root[data-go]::view-transition-group(root) {
			z-index: 0;
		}
		:root[data-go]::view-transition-group(place) {
			z-index: 1;
			overflow: clip;
		}
		:root[data-go]::view-transition-group(seam) {
			z-index: 2;
		}
		/* What stays put is simply the new one. */
		:root[data-go]::view-transition-old(*) {
			animation: none;
			opacity: 0;
			mix-blend-mode: normal;
		}
		:root[data-go]::view-transition-new(*) {
			animation: none;
			mix-blend-mode: normal;
		}
		:root[data-go]::view-transition-old(place) {
			opacity: 1;
			animation: place-out var(--go) both;
		}
		:root[data-go]::view-transition-new(place) {
			animation: place-in var(--go) both;
		}
		:root[data-go]::view-transition-new(seam) {
			animation: seam var(--go) both;
		}
		/* /play has no tabs: they leave and come back in the same move. */
		:root[data-go]::view-transition-old(tabs):only-child {
			opacity: 1;
			animation: tabs-out var(--go) both;
		}
		:root[data-go]::view-transition-new(tabs):only-child {
			animation: tabs-in var(--go) both;
		}
		:root {
			--go: 440ms cubic-bezier(0.32, 0.02, 0.12, 1);
			--go-in: calc(var(--go-w) + 58px);
			--go-out: -34%;
			--seam-from: var(--go-w);
			--seam-to: -58px;
		}
		:root[data-go='l'] {
			--go-in: calc(var(--go-w) * -1 - 58px);
			--go-out: 34%;
			--seam-from: -58px;
			--seam-to: var(--go-w);
		}
		@keyframes place-in {
			from {
				translate: var(--go-in) 0;
			}
		}
		@keyframes place-out {
			from {
				translate: 0 var(--go-y, 0px);
			}
			to {
				translate: var(--go-out) var(--go-y, 0px);
			}
		}
		@keyframes seam {
			from {
				translate: var(--seam-from) 0;
			}
			to {
				translate: var(--seam-to) 0;
			}
		}
		@keyframes tabs-out {
			to {
				translate: 0 100%;
			}
		}
		@keyframes tabs-in {
			from {
				translate: 0 100%;
			}
		}
	}
</style>
```

- [ ] **Step 8: Mount it in `frontend/src/routes/+layout.svelte`**: the import after `Confirm`'s, and the tag just before `<AlertBubbles />`. It must be inside `.shell`, whose `data-side` gives the seam its colour.

```svelte
	import Seam from '#lib/Seam.svelte';
```
```svelte
		<Seam />
		<AlertBubbles />
```

- [ ] **Step 9: Check** (side by side)

Run: `cd frontend && (npm run check & npm test & npx vite build & wait)`
Expected: 0 errors, 0 warnings; 0 fail; built.

- [ ] **Step 10: Commit**

```bash
git add frontend/src/lib/place.ts frontend/src/lib/place.test.ts frontend/src/lib/Seam.svelte frontend/src/app.css frontend/src/routes/+layout.svelte docs/superpowers/specs/2026-12-26-hoenn-ui-design.md docs/superpowers/plans/2026-12-26-hoenn-ui-1-move-and-team.md
git commit -m "Move between screens as one land, with the war seam as the edge"
```

---

### Task 2: The tabs

**Files:**
- Modify: `frontend/src/routes/+layout.svelte` (script near `moreNav`; `.mob-tabs` markup and styles)

**Interfaces:**
- Consumes: `--go`, `--cream`, `--black` (Task 1); the layout's own `mainNav`, `moreNav`, `moreOpen`, `inMore`, `here`.
- Produces: `tabs`, `tabAt` in the layout; `<i class="mark">` in the bar.

The six written-out links become one loop, the bar gets a torn edge, and a cream marker slides under the open tab.

- [ ] **Step 1: Apply** (line numbers may drift; the surrounding lines are exact). The `<Seam />` and import lines are already there from Task 1.

```diff
diff --git a/frontend/src/routes/+layout.svelte b/frontend/src/routes/+layout.svelte
--- a/frontend/src/routes/+layout.svelte
+++ b/frontend/src/routes/+layout.svelte
@@ -239,9 +240,13 @@
 		...(vet ? [{ href: '/veterans', label: 'Veterans', d: icons.veterans }] : []),
 		...menuNav
 	]);
+	/** The phone's bottom bar: what More does not have. */
+	const tabs = $derived(mainNav.filter((it) => !moreNav.some((m) => m.href === it.href)));
 	// /turf/littleroot lights Turf too.
 	const here = (href: string) => page.url.pathname === href || page.url.pathname.startsWith(href + '/');
 	const inMore = $derived(moreNav.some((it) => here(it.href)) || (!!pib && here(`/trainer/${pib.id}`)));
+	/** The tab the marker is on (More is the last one); -1 on a screen no tab leads to. */
+	const tabAt = $derived(moreOpen || inMore ? tabs.length : tabs.findIndex((it) => here(it.href)));
 	// On a phone, /play is one screen: the war rides in the top bar (or nowhere, in landscape).
 	const playing = $derived(page.url.pathname === '/play');
 	// Settings, the team and its watch, Nuzlocke, the turf map and its zones never scroll on desktop.
@@ -581,32 +586,19 @@
 					</div>
 				</div>
 			{/if}
-			<nav class="mob-tabs" class:nuz={me.mode === 'nuzlocke'} aria-label="Primary mobile navigation">
-				<a href="/play" class:on={here('/play')} aria-current={here('/play') ? 'page' : undefined}>
-					{@render icon(icons.play)}<span>Play</span>
-				</a>
-				{#if me.mode === 'nuzlocke'}
-					<a href="/nuzlocke" class:on={here('/nuzlocke')} aria-current={here('/nuzlocke') ? 'page' : undefined}>
-						{@render icon(icons.nuzlocke)}<span>Nuzlocke</span>
+			<nav class="mob-tabs" class:nuz={me.mode === 'nuzlocke'} style:--n={tabs.length + 1} style:--at={tabAt} aria-label="Primary mobile navigation">
+				{#if tabAt >= 0}<i class="mark" aria-hidden="true"></i>{/if}
+				{#each tabs as it (it.href)}
+					<a href={it.href} class:on={tabAt < tabs.length && here(it.href)} aria-current={here(it.href) ? 'page' : undefined}>
+						{@render icon(it.d)}<span>{it.label}</span>
 					</a>
-				{/if}
-				<a href="/turf" class:on={here('/turf')} aria-current={here('/turf') ? 'page' : undefined}>
-					{@render icon(icons.turf)}<span>Turf</span>
-				</a>
-				<a href="/team" class:on={here('/team')} aria-current={here('/team') ? 'page' : undefined}>
-					{@render icon(icons.team)}<span>Team</span>
-				</a>
-				<a href="/scoreboard" class:on={here('/scoreboard')} aria-current={here('/scoreboard') ? 'page' : undefined}>
-					{@render icon(icons.scores)}<span>Scores</span>
-				</a>
-				<a href="/dex" class:on={here('/dex')} aria-current={here('/dex') ? 'page' : undefined}>
-					{@render icon(icons.dex)}<span>Dex</span>
-				</a>
+				{/each}
 				<button type="button" class="tab-more" class:on={moreOpen || inMore} aria-expanded={moreOpen} aria-label="More screens" onclick={toggleMore}>
 					{@render icon(icons.more)}<span>More</span>
 				</button>
 			</nav>
 		{/if}
 		<Seam />
 		<AlertBubbles />
 		{#if pib}<RecordBroken pib={pib.id} />{/if}
 		<Konami />
@@ -1218,10 +1210,40 @@
 			grid-auto-flow: column;
 			grid-auto-columns: minmax(0, 1fr);
 			padding: 4px max(2px, env(safe-area-inset-right)) max(6px, env(safe-area-inset-bottom)) max(2px, env(safe-area-inset-left));
-			background: color-mix(in srgb, var(--rail) 94%, transparent);
-			backdrop-filter: blur(12px);
-			-webkit-backdrop-filter: blur(12px);
-			border-top: 1px solid var(--border);
+			background: var(--black);
+		}
+		/* The bar's torn edge: the side's colour, then the bar's black over it. */
+		.mob-tabs::before,
+		.mob-tabs::after {
+			content: '';
+			position: absolute;
+			z-index: -1;
+			inset: -9px 0 auto;
+			height: 10px;
+			background: var(--accent);
+			clip-path: polygon(0 60%, 9% 10%, 21% 70%, 34% 20%, 47% 80%, 58% 0, 71% 60%, 83% 15%, 92% 70%, 100% 30%, 100% 100%, 0 100%);
+		}
+		.mob-tabs::after {
+			inset-block-start: -6px;
+			height: 7px;
+			background: var(--black);
+		}
+		.mark {
+			--w: calc((100% - 4px) / var(--n));
+			position: absolute;
+			top: 4px;
+			left: 2px;
+			width: var(--w);
+			height: 48px;
+			translate: calc(100% * var(--at)) 0;
+			transition: translate var(--go);
+		}
+		.mark::before {
+			content: '';
+			position: absolute;
+			inset: 0 2px;
+			background: var(--cream);
+			rotate: -3deg;
 		}
 		.mob-tabs a,
 		.mob-tabs button {
@@ -1236,10 +1258,11 @@
 			align-items: center;
 			justify-content: center;
 			gap: 2px;
-			color: var(--muted);
+			color: var(--cream);
 			font-size: 10px;
 			font-weight: 600;
 			text-decoration: none;
+			transition: color var(--go);
 		}
 		.mob-tabs a span,
 		.mob-tabs button span {
@@ -1256,7 +1279,7 @@
 		}
 		.mob-tabs a.on,
 		.mob-tabs button.on {
-			color: var(--accent-tint);
+			color: var(--black);
 		}
 		.more-scrim {
 			display: block;
@@ -1351,6 +1374,11 @@
 		.more-sheet {
 			animation: none;
 		}
+		.mark,
+		.mob-tabs a,
+		.mob-tabs button {
+			transition: none;
+		}
 	}
 	@media (max-width: 767px), (max-height: 500px) and (max-width: 960px) {
 		.shell {
```

- [ ] **Step 2: Check**

Run: `cd frontend && (npm run check & npm test & npx vite build & wait)`
Expected: 0 errors, 0 warnings (an unused CSS selector is a warning); 0 fail; built.

- [ ] **Step 3: Commit**

```bash
git add frontend/src/routes/+layout.svelte
git commit -m "Phone tabs: torn edge, and a marker that slides with the move"
```

---

### Task 3: Team in the poster's look

**Files:**
- Modify: `frontend/src/routes/team/+page.svelte`

**Interfaces:**
- Consumes: `--cream`, `--black`, `--poster` (Task 1); `HostFullBody` (`host`, `mood`, `active`); `needs`, `call`, `painted` from `turf.ts`; `brain.zoneScene`.

The header loses its card: the side's name as a poster title over the zone that needs you most, with Cinder or Reef beside it (upset when a zone is urgent). The three zones become black slanted slabs. Roster, talk and mentoring keep their panels, so a picked window frame still works there.

- [ ] **Step 1: Apply**

```diff
diff --git a/frontend/src/routes/team/+page.svelte b/frontend/src/routes/team/+page.svelte
--- a/frontend/src/routes/team/+page.svelte
+++ b/frontend/src/routes/team/+page.svelte
@@ -16,6 +16,7 @@
 	import { ago } from '#lib/alerts.ts';
 	import { call, claimed, clock, ink, needs, oneMore, painted, said } from '#lib/turf.ts';
 	import Empty from '#lib/Empty.svelte';
+	import HostFullBody from '#lib/HostFullBody.svelte';
 	import { icons } from '#lib/icons.ts';
 	import { whereLine } from '#lib/score.ts';
 	import MentorPanel from '#lib/MentorPanel.svelte';
@@ -78,8 +79,10 @@
 		{@const magma = power ? Math.round((t.strength.magma / power) * 100) : 50}
 		{@const rate = t.handicap[t.side]}
 		{@const mentoring = mv?.can === ''}
-		<header class="win" data-side={t.side}>
-			<span class="emb hero-crest" data-side={t.side} aria-hidden="true"></span>
+		{@const front = needs(turf.zones, t.side, here)}
+		{#if front[0]}<div class="scene" style:background-image="url({brain.zoneScene(front[0].zone.id, painted(front[0].zone))})" aria-hidden="true"></div>{/if}
+		<header data-side={t.side}>
+			<div class="host" aria-hidden="true"><HostFullBody host={t.side === 'magma' ? 'cinder' : 'reef'} mood={front.some((f) => call(f.zone, t.side, rules?.contested).urgent) ? 'salty' : 'happy'} active /></div>
 			<nav class="seg" aria-label="Team">
 				<a href="/team" aria-current="page">Members</a>
 				<a href="/team/watch">Watch</a>
@@ -115,7 +118,7 @@
 				<section aria-labelledby="needs-h">
 					<h2 id="needs-h">Where {short[t.side]} needs you</h2>
 					<div class="needs">
-						{#each needs(turf.zones, t.side, here) as { zone: z } (z.id)}
+						{#each front as { zone: z } (z.id)}
 							{@const i = ink(z, rules?.contested)}
 							{@const c = call(z, t.side, rules?.contested)}
 							{@const one = rules ? oneMore(z, rules, t.side)[0] : null}
@@ -223,6 +226,8 @@
 
 <style>
 	.room {
+		position: relative;
+		isolation: isolate;
 		display: flex;
 		flex-direction: column;
 		gap: 0.85rem;
@@ -250,31 +255,41 @@
 		align-items: center;
 		gap: 0.6rem 1.75rem;
 		padding: 0.82rem 1.2rem 0.75rem;
-		border-color: color-mix(in srgb, var(--accent) 44%, var(--border));
-		background:
-			radial-gradient(ellipse 62% 145% at 8% 12%, color-mix(in srgb, var(--accent) 24%, transparent), transparent 68%),
-			linear-gradient(180deg, color-mix(in srgb, var(--accent) 8%, var(--panel)), var(--panel) 65%);
+		color: var(--cream);
 	}
-	header::before {
+	/* The place that needs you most, under everything. */
+	.scene {
+		position: absolute;
+		z-index: -1;
+		inset: 0;
+		background: center top / cover no-repeat;
+		image-rendering: pixelated;
+		mask-image: linear-gradient(#000 40%, transparent);
+	}
+	.scene::after {
 		content: '';
 		position: absolute;
-		inset: 0 0 auto 0;
-		height: 3px;
-		background: linear-gradient(90deg, var(--accent) 0%, color-mix(in srgb, var(--accent-tint) 65%, transparent) 68%, transparent 100%);
-		pointer-events: none;
+		inset: 0;
+		background: color-mix(in srgb, var(--black) 62%, transparent);
 	}
-	header > :not(.hero-crest) {
+	header > :not(.host) {
 		position: relative;
 		z-index: 1;
 	}
-	.hero-crest {
-		--s: 112px;
+	header .muted,
+	header dt {
+		color: color-mix(in srgb, var(--cream) 80%, transparent);
+	}
+	header .clock b,
+	header .power p b {
+		color: var(--cream);
+	}
+	.host {
 		position: absolute;
-		right: -14px;
-		bottom: -24px;
-		opacity: 0.08;
+		right: 0;
+		top: 0;
+		width: 150px;
 		pointer-events: none;
-		filter: saturate(1.2);
 	}
 	.name,
 	.clock {
@@ -289,8 +304,12 @@
 		font-size: 0.85rem;
 	}
 	h1 {
-		font-size: 1.4rem;
-		line-height: 1.2;
+		font: 400 clamp(1.7rem, 7.5vw, 2.6rem) / 1.1 var(--poster);
+		color: var(--cream);
+		-webkit-text-stroke: 0.2em var(--black);
+		paint-order: stroke fill;
+		text-transform: uppercase;
+		rotate: -3deg;
 		white-space: nowrap;
 	}
 	.ends {
@@ -363,23 +382,17 @@
 		display: grid;
 		gap: 2px;
 		padding: 0 0.9rem 0.75rem;
-		border-radius: 14px;
-		border: 1px solid color-mix(in srgb, var(--accent) 55%, var(--border));
-		background: var(--panel);
-		color: var(--text);
+		border: 0;
+		clip-path: polygon(0 1.5%, 100% 0, 98.5% 99%, 1% 100%);
+		background: var(--black);
+		color: var(--cream);
 		font-size: 0.85rem;
 		text-decoration: none;
 		overflow: hidden;
-		transition:
-			transform 160ms ease,
-			border-color 160ms ease;
-	}
-	.need:not([data-side]) {
-		border-color: var(--border);
+		transition: transform 160ms ease;
 	}
 	.need:hover {
 		transform: translateY(-2px);
-		border-color: var(--accent);
 	}
 	.pic {
 		height: clamp(84px, 15dvh, 170px);
@@ -399,9 +412,9 @@
 		left: 10px;
 		top: 10px;
 		padding: 3px 11px;
-		border-radius: 999px;
-		background: rgb(8 13 22 / 0.9);
-		color: #fff;
+		rotate: -3deg;
+		background: var(--cream);
+		color: var(--black);
 	}
 	.call.urgent {
 		background: var(--contested);
@@ -416,11 +429,12 @@
 	.need .bar {
 		--war-h: 10px;
 	}
+	.need .muted,
 	.one {
-		color: var(--text-2);
+		color: color-mix(in srgb, var(--cream) 80%, transparent);
 	}
 	.one b {
-		color: var(--text);
+		color: var(--cream);
 	}
 
 	.panel {
@@ -754,8 +768,9 @@
 		.name .emb {
 			--s: 36px;
 		}
-		h1 {
-			font-size: 1.15rem;
+		.host {
+			top: 40px;
+			width: 118px;
 		}
 		.clock :global(svg) {
 			width: 30px;
```

- [ ] **Step 2: Check**

Run: `cd frontend && (npm run check & npm test & npx vite build & wait)`
Expected: 0 errors, 0 warnings; 0 fail; built.

- [ ] **Step 3: Commit**

```bash
git add frontend/src/routes/team/+page.svelte
git commit -m "Team: the poster's look, its place and its host"
```

---

### Task 4: See it move

**Files:** whatever the look needs, in the files above.

- [ ] **Step 1: Run it** beside the user's own servers, never on their :8080 or :5173. An isolated brain needs `PPPP_BRAIN_URL` pointing at itself. Headless Chrome always gets `--mute-audio`.

- [ ] **Step 2: Go through this at 390x844 and at 1440x900**, as Magma and as Aqua

- Team to Scores comes from the right, Scores to Team from the left; the seam is in the side's colour and has no gap to the page it leads.
- War bar, rail and tabs do not move or blink; the marker arrives with the page.
- Scroll Team down, then change tab: the old page does not jump. Browser back: the same, and the scroll comes back.
- /play and back: the tabs leave and return in the same move; the game's picture and sound carry on; the gamepad looks as before.
- Tap three tabs quickly: it ends on the last one, and `<html>` has no `data-go` left.
- /turf to a zone, and Members to Watch: no move.
- Reduced motion: screens just change.
- Team: the host covers no text or button (long side name, 390 wide, and 844x390 landscape); the title is not cut; the text reads in Light and in Dark, over a pale scene too; the page still fits one screen on desktop; a window frame from Settings still draws on the roster.
- A 7-tab bar (Nuzlocke run) still fits; the marker sits under More on /hall and is gone on /alerts.

- [ ] **Step 3: Fix what fails**, then run the checks again

Run: `cd frontend && (npm run check & npm test & npx vite build & wait)`
Expected: 0 errors, 0 warnings; 0 fail; built.

- [ ] **Step 4: Show the user**: screenshots, and ask them to try it on their phone. What to ask: does the move feel like one place, and is 440 ms right? Only then the PR, and the next plan in the spec's order.
