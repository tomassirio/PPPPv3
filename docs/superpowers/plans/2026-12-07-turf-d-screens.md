# Turf war 2a, plan D: turf screens — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The frontend half of turf war 2a: the turf map `/turf` (with each zone's home-ground bonus marked), the zone page `/turf/[zone]`, the team page `/team`, and on `/play` the earning toasts and today's points against the cap.

**Architecture:** Pure data and logic in `src/lib/hoenn.ts` (the drawing grid) and `src/lib/turf.ts` (closest zones, countdown, sparkline), tested with `node --test`. Every brain call is a named function in `src/lib/api.ts`. Pages are plain Svelte 5 components that poll the brain; no stores, no new dependencies. Styling stays plain (item 8 does the look).

**Tech Stack:** SvelteKit 3 static SPA, Svelte 5 runes, TypeScript, `node --test`.

## Global Constraints

- Contract: `docs/superpowers/plans/2026-12-07-turf-war.md`, section "C → D: HTTP", is binding for field names and shapes. Paths carry the brain's existing `/api/v1` prefix (see Notes).
- Every call to the brain is a named function in `src/lib/api.ts`; no URL anywhere else (CLAUDE.md / docs/architecture.md).
- Imports use `#lib/*` with the `.ts` extension, as the existing pages do.
- Svelte 5 runes only (`$state`, `$derived`, `$effect`, `$props`).
- Phones: page height from `100dvh`/`100svh` in CSS, never measured in JS.
- Colours: the existing tokens `var(--magma)` and `var(--aqua)` from `src/app.css`; no new colour values.
- No new npm dependencies.
- Zone ids are `gen3.Zones` ids: towns `littleroot oldale petalburg rustboro dewford slateport mauville verdanturf fallarbor lavaridge fortree lilycove mossdeep sootopolis pacifidlog ever-grande`, routes `route-101` … `route-134` (50 in all).
- `share` is always Magma's share (0–1).
- Home ground (user request): sea zones (`zone.sea`) give Aqua ×1.3, land zones give Magma ×1.15. The map marks it on every zone cell, the legend says "Aqua ×1.3 at sea" and "Magma ×1.15 on land", the zone page says "Home ground: Aqua ×1.3" (or Magma ×1.15). It comes from `sea` in the existing contract; no contract change.
- Tests: `cd frontend && npm run check && npm test` must pass after every task.

## Notes

- The contract writes paths as `/api/turf`, `/api/team`, …; the brain serves everything under `/api/v1` (`backend/internal/app/routes.go`, `src/lib/api.ts`), so this plan calls `/api/v1/turf`, `/api/v1/turf/zones/{id}`, `/api/v1/team`, `/api/v1/turf/today`. Plan C must register the same.
- The play socket already sends JSON text messages (`{"status":"restarting"}`); toasts arrive as `{"toast":"+2.3 Route 110"}` on the same channel.
- The map grid is decorative (`aria-hidden`); the "All zones" list carries the same information for screen readers.

## File Structure

| File | Responsibility |
| --- | --- |
| `frontend/src/lib/hoenn.ts` (new) | 26×16 drawing grid: one character per cell → zone id |
| `frontend/src/lib/hoenn.test.ts` (new) | Grid covers all 50 zones, no stray characters |
| `frontend/src/lib/turf.ts` (new) | `fightingOver`, `countdown`, `sparkline` |
| `frontend/src/lib/turf.test.ts` (new) | Tests for the above |
| `frontend/src/lib/api.ts` (modify) | Turf types and `turf`, `zone`, `team`, `today` calls |
| `frontend/src/routes/turf/+page.svelte` (new) | Turf map |
| `frontend/src/routes/turf/[zone]/+page.svelte` (new) | Zone page |
| `frontend/src/routes/team/+page.svelte` (new) | Team page |
| `frontend/src/routes/play/+page.svelte` (modify) | Toasts and today's points |
| `frontend/src/routes/+page.svelte` (modify) | Links to Turf map and Team |

---

### Task 1: The Hoenn drawing grid

**Files:**
- Create: `frontend/src/lib/hoenn.ts`
- Test: `frontend/src/lib/hoenn.test.ts`

**Interfaces:**
- Consumes: nothing.
- Produces: `W = 26`, `H = 16`, `rows: string[]`, `zoneOfChar(ch: string): string | undefined`, `zoneIds: string[]` (50 ids, towns first), `grid: (string | undefined)[][]` (`grid[y][x]`).

The map is drawn as text so it can be read and edited at a glance: towns are capitals, Routes 101–126 are `a`–`z`, Routes 127–134 are `B G H I J K N Q`. One character per cell means no cell can belong to two zones.

- [ ] **Step 1: Write the failing test**

`frontend/src/lib/hoenn.test.ts`:
```ts
// node --test (npm test): the drawing grid covers every zone, and nothing else.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { grid, rows, zoneIds, W, H } from './hoenn.ts';

test('grid is W×H', () => {
	assert.equal(grid.length, H);
	for (const row of grid) assert.equal(row.length, W);
});

test('every zone has a cell, and every cell is a known zone', () => {
	assert.equal(new Set(zoneIds).size, 50);
	const drawn = new Set(grid.flat().filter((z) => z !== undefined));
	assert.deepEqual([...drawn].sort(), [...zoneIds].sort());
});

test('no stray characters: only "." draws nothing', () => {
	rows.forEach((r, y) => [...r].forEach((ch, x) => assert.equal(grid[y][x] === undefined, ch === '.', `${ch} at ${x},${y}`)));
});
```

- [ ] **Step 2: Run it to see it fail**

Run: `cd frontend && node --test src/lib/hoenn.test.ts`
Expected: FAIL, `Cannot find module` for `./hoenn.ts`.

- [ ] **Step 3: Write the grid**

`frontend/src/lib/hoenn.ts`:
```ts
// Hoenn as the turf map draws it: a 26×16 grid, one character per cell, '.' = no zone. Zone ids are
// gen3.Zones' ids (backend/internal/gen3); towns are capitals, Routes 101–126 are a–z, 127–134 the
// remaining capitals. Drawing only: the brain never sees cells.

export const W = 26;
export const H = 16;

// prettier-ignore
export const rows = [
	'..........................',
	'....FFmmmmk..TTttt...xxxyy',
	'...nn.....k.s..ttt.YYxxxyy',
	'...nn..AA.k.s...uuuYYxxxyy',
	'..oo....llk.s....vv...XX..',
	'..oo....llk.swwwwvv...XX..',
	'..RRpppV..k.s....zz..zBBBB',
	'..RR...VqqMMrrr..zzZZzBBBB',
	'.dd.......MM.....zzZZzGG..',
	'.dd....ccc.j.....zzzzzGGEE',
	'.ddPPbbO...j..........GGEE',
	'.ee....a...j............EE',
	'.ee....LL..SS..........HH.',
	'.ff......iii......CJJIIHH.',
	'.DDggghhhiii.QQNNKC.......',
	'..........................'
];

const towns: Record<string, string> = {
	L: 'littleroot', O: 'oldale', P: 'petalburg', R: 'rustboro', D: 'dewford', S: 'slateport',
	M: 'mauville', V: 'verdanturf', F: 'fallarbor', A: 'lavaridge', T: 'fortree', Y: 'lilycove',
	X: 'mossdeep', Z: 'sootopolis', C: 'pacifidlog', E: 'ever-grande'
};
const late = 'BGHIJKNQ'; // Routes 127–134

/** Zone id of a grid character, or undefined for '.' and unknown characters. */
export function zoneOfChar(ch: string): string | undefined {
	if (towns[ch]) return towns[ch];
	if (ch >= 'a' && ch <= 'z') return `route-${101 + ch.charCodeAt(0) - 97}`;
	const i = late.indexOf(ch);
	return i >= 0 ? `route-${127 + i}` : undefined;
}

/** Every zone id on the map, towns first then routes 101–134 (the same 50 as gen3.Zones). */
export const zoneIds = [
	...Object.values(towns),
	...Array.from({ length: 34 }, (_, i) => `route-${101 + i}`)
];

/** The grid as zone ids: grid[y][x], undefined where no zone is. */
export const grid: (string | undefined)[][] = rows.map((r) => [...r].map(zoneOfChar));
```

- [ ] **Step 4: Run the tests**

Run: `cd frontend && npm test`
Expected: all pass (3 new tests in `hoenn.test.ts`).

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/hoenn.ts frontend/src/lib/hoenn.test.ts
git commit -m "feat(frontend): Hoenn drawing grid for the turf map"
```

### Task 2: Turf API calls and page logic

**Files:**
- Modify: `frontend/src/lib/api.ts` (types after `Cartridge`; calls before `accessRequests`)
- Create: `frontend/src/lib/turf.ts`
- Test: `frontend/src/lib/turf.test.ts`

**Interfaces:**
- Consumes: the HTTP contract (C → D).
- Produces: types `Zone`, `Turf`, `Earning`, `ZoneDetail`, `Team`, `Today`; calls `turf()`, `zone(id)`, `team()`, `today()`; helpers `fightingOver(zones: Zone[], n = 5): Zone[]`, `countdown(to: string, now: number): string`, `sparkline(shares: number[], w: number, h: number): string`.

- [ ] **Step 1: Add the types to `api.ts`**, right after the `Cartridge` type:

```ts
/** A zone on the turf map. share is always Magma's share (0–1). */
export type Zone = {
	id: string;
	name: string;
	sea: boolean;
	magma: number;
	aqua: number;
	share: number;
	holder: Side | null;
	contested: boolean;
};
export type Turf = {
	zones: Zone[];
	held: Record<Side, number>;
	weeks: { magma: number; aqua: number; draw: number };
	nextTick: string;
};
export type Earning = { pib: number; name: string; side: Side; source: string; points: number; at: string };
export type ZoneDetail = {
	zone: Zone;
	days: { tick: string; share: number; holder: Side | null }[];
	top: { pib: number; name: string; side: Side; points: number }[];
	feed: Earning[];
};
export type Team = {
	side: Side;
	roster: { pib: number; name: string; game: Game; strength: number; active: boolean; defector: boolean }[];
	strength: Record<Side, number>;
	handicap: Record<Side, number>;
	closed: Record<Side, boolean>;
	needYou: { id: string; name: string; share: number }[];
};
export type Today = { used: number; cap: number };
```

- [ ] **Step 2: Add the calls to `api.ts`**, right before `export const accessRequests`:

```ts
export const turf = () => api<Turf>('GET', '/api/v1/turf');
export const zone = (id: string) => api<ZoneDetail>('GET', `/api/v1/turf/zones/${encodeURIComponent(id)}`);
export const team = () => api<Team>('GET', '/api/v1/team');
/** Points the Pib earned since the last daily tick, against the daily cap. */
export const today = () => api<Today>('GET', '/api/v1/turf/today');
```

- [ ] **Step 3: Write the failing test**

`frontend/src/lib/turf.test.ts`:
```ts
// node --test (npm test): the turf pages' pure logic.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fightingOver, countdown, sparkline } from './turf.ts';
import type { Zone } from './api.ts';

const zone = (id: string, magma: number, aqua: number): Zone => ({
	id, name: id, sea: false, magma, aqua,
	share: magma + aqua ? magma / (magma + aqua) : 0,
	holder: null, contested: false
});

test('fighting over: both sides present, closest to 50% first, at most n', () => {
	const zs = [zone('a', 10, 0), zone('b', 6, 4), zone('c', 5, 5), zone('d', 1, 9), zone('e', 0, 0)];
	assert.deepEqual(fightingOver(zs, 2).map((z) => z.id), ['c', 'b']);
	assert.deepEqual(fightingOver(zs).map((z) => z.id), ['c', 'b', 'd']);
});

test('countdown', () => {
	const now = Date.parse('2026-12-07T10:00:00Z');
	assert.equal(countdown('2026-12-07T10:00:00Z', now), 'now');
	assert.equal(countdown('2026-12-07T09:00:00Z', now), 'now');
	assert.equal(countdown('2026-12-07T10:04:09Z', now), '4m 09s');
	assert.equal(countdown('2026-12-07T13:05:00Z', now), '3h 05m');
	assert.equal(countdown('2026-12-08T12:00:00Z', now), '1d 2h');
});

test('sparkline', () => {
	assert.equal(sparkline([1, 0.5, 0], 100, 40), '0.0,0.0 50.0,20.0 100.0,40.0');
	assert.equal(sparkline([0.5], 100, 40), '0,20.0 100,20.0');
});
```

- [ ] **Step 4: Run it to see it fail**

Run: `cd frontend && node --test src/lib/turf.test.ts`
Expected: FAIL, `Cannot find module` for `./turf.ts`.

- [ ] **Step 5: Write the helpers**

`frontend/src/lib/turf.ts`:
```ts
// Turf page logic, kept out of the components so node --test can reach it.
import type { Zone } from './api.ts';

/** The n zones closest to flipping: points on both sides, nearest to 50% first. */
export function fightingOver(zones: Zone[], n = 5): Zone[] {
	return zones
		.filter((z) => z.magma > 0 && z.aqua > 0)
		.sort((a, b) => Math.abs(a.share - 0.5) - Math.abs(b.share - 0.5))
		.slice(0, n);
}

/** Time left until `to`: "1d 2h", "3h 05m", "4m 09s"; "now" once it has passed. */
export function countdown(to: string, now: number): string {
	let s = Math.max(0, Math.floor((Date.parse(to) - now) / 1000));
	if (s === 0) return 'now';
	const d = Math.floor(s / 86400);
	const h = Math.floor(s / 3600) % 24;
	const m = Math.floor(s / 60) % 60;
	s %= 60;
	const two = (n: number) => String(n).padStart(2, '0');
	if (d) return `${d}d ${h}h`;
	if (h) return `${h}h ${two(m)}m`;
	return `${m}m ${two(s)}s`;
}

/** SVG polyline points for Magma's shares (0–1) across a w×h box, 100% at the top. */
export function sparkline(shares: number[], w: number, h: number): string {
	const y = (s: number) => ((1 - s) * h).toFixed(1);
	if (shares.length === 1) return `0,${y(shares[0])} ${w},${y(shares[0])}`;
	return shares.map((s, i) => `${((i * w) / (shares.length - 1)).toFixed(1)},${y(s)}`).join(' ');
}
```

- [ ] **Step 6: Run the checks**

Run: `cd frontend && npm run check && npm test`
Expected: `0 ERRORS 0 WARNINGS`; all tests pass.

- [ ] **Step 7: Commit**

```bash
git add frontend/src/lib/api.ts frontend/src/lib/turf.ts frontend/src/lib/turf.test.ts
git commit -m "feat(frontend): turf API calls and page logic"
```

### Task 3: Turf map `/turf`

**Files:**
- Create: `frontend/src/routes/turf/+page.svelte`

**Interfaces:**
- Consumes: `turf()` and `Turf`, `Zone` (Task 2); `grid`, `W` (Task 1); `fightingOver`, `countdown` (Task 2); `sideName` from `#lib/names.ts`.
- Produces: the page at `/turf`, linking each zone to `/turf/{id}`.

Each zone cell carries `home-aqua` (sea) or `home-magma` (land): a dot in the bonus side's colour in the cell's top-left, ringed in `var(--ink)` so it stays readable on a cell of the same colour.

- [ ] **Step 1: Write the page**

```svelte
<script lang="ts">
	import * as brain from '#lib/api.ts';
	import { grid, W } from '#lib/hoenn.ts';
	import { fightingOver, countdown } from '#lib/turf.ts';
	import { sideName } from '#lib/names.ts';

	let turf = $state<brain.Turf | null>(null);
	let error = $state('');
	let now = $state(Date.now());
	$effect(() => {
		const load = () => brain.turf().then((t) => (turf = t), (e) => (error = e.message));
		load();
		const refresh = setInterval(load, 60_000);
		const tick = setInterval(() => (now = Date.now()), 1000);
		return () => {
			clearInterval(refresh);
			clearInterval(tick);
		};
	});
	const byId = $derived(new Map(turf?.zones.map((z) => [z.id, z]) ?? []));
	const cellClass = (id: string | undefined) => {
		const z = id ? byId.get(id) : undefined;
		if (!id) return 'cell none';
		const home = z ? (z.sea ? ' home-aqua' : ' home-magma') : '';
		if (z?.contested) return `cell contested${home}`;
		return `cell ${z?.holder ?? 'nobody'}${home}`;
	};
	const pct = (share: number) => `${Math.round(share * 100)}%`;
</script>

<main class="wide">
	<h1>Turf war</h1>
	{#if error}<p class="down">{error}</p>{/if}
	{#if turf}
		<p class="score">
			<b class="magma">{sideName.magma} {turf.held.magma}</b> ·
			<b class="aqua">{turf.held.aqua} {sideName.aqua}</b>
			<span class="muted">zones held</span>
		</p>
		<p class="muted">
			Weeks won: Magma {turf.weeks.magma} · Aqua {turf.weeks.aqua}{#if turf.weeks.draw} · {turf.weeks.draw} drawn{/if}
			· next count in {countdown(turf.nextTick, now)}
		</p>

		<!-- Decorative: the zone list below carries the same information for screen readers. -->
		<div class="map" style:--w={W} aria-hidden="true">
			{#each grid as row, y (y)}
				{#each row as id, x (x)}
					{#if id}
						<a class={cellClass(id)} href="/turf/{id}" title={byId.get(id)?.name ?? id} tabindex="-1"></a>
					{:else}
						<span class="cell none"></span>
					{/if}
				{/each}
			{/each}
		</div>
		<p class="legend muted">
			<span class="swatch magma-bg"></span> Magma <span class="swatch aqua-bg"></span> Aqua
			<span class="swatch contested"></span> Contested <span class="swatch nobody"></span> Nobody yet
			<br />
			<span class="swatch nobody home-aqua"></span> Aqua ×1.3 at sea
			<span class="swatch nobody home-magma"></span> Magma ×1.15 on land
		</p>

		<h2>Fighting over</h2>
		<ul>
			{#each fightingOver(turf.zones) as z (z.id)}
				<li><a href="/turf/{z.id}">{z.name}</a> <span class="magma">{pct(z.share)}</span> / <span class="aqua">{pct(1 - z.share)}</span></li>
			{:else}
				<li class="muted">Nowhere yet: no zone has points from both sides.</li>
			{/each}
		</ul>

		<details>
			<summary>All zones</summary>
			<ul>
				{#each turf.zones as z (z.id)}
					<li>
						<a href="/turf/{z.id}">{z.name}</a>
						{#if z.contested}<span class="muted">contested</span>
						{:else if z.holder}<span class={z.holder}>{sideName[z.holder]}</span>
						{:else}<span class="muted">nobody</span>{/if}
					</li>
				{/each}
			</ul>
		</details>
	{/if}
	<p><a href="/team">Your team</a> · <a href="/">Home</a></p>
</main>

<style>
	.wide {
		max-width: 48rem;
	}
	.score {
		font-size: 1.25rem;
	}
	.map {
		display: grid;
		grid-template-columns: repeat(var(--w), 1fr);
		gap: 1px;
		margin: 1rem 0 0.5rem;
	}
	.cell {
		aspect-ratio: 1;
	}
	.none {
		background: none;
	}
	.nobody {
		background: var(--rule);
	}
	.cell.magma,
	.magma-bg {
		background: var(--magma);
	}
	.cell.aqua,
	.aqua-bg {
		background: var(--aqua);
	}
	.contested {
		background: repeating-linear-gradient(45deg, var(--magma) 0 3px, var(--aqua) 3px 6px);
	}
	/* Home ground: a dot in the bonus side's colour, ringed in ink so it reads on any holder colour. */
	.home-aqua,
	.home-magma {
		position: relative;
	}
	.home-aqua::after,
	.home-magma::after {
		content: '';
		position: absolute;
		top: 15%;
		left: 15%;
		width: 30%;
		height: 30%;
		border-radius: 50%;
		box-shadow: 0 0 0 1px var(--ink);
	}
	.home-aqua::after {
		background: var(--aqua);
	}
	.home-magma::after {
		background: var(--magma);
	}
	.swatch {
		display: inline-block;
		width: 0.8rem;
		height: 0.8rem;
		vertical-align: middle;
	}
	ul {
		padding-left: 1.2rem;
	}
	li {
		margin: 0.4rem 0;
	}
</style>
```

- [ ] **Step 2: Check it**

Run: `cd frontend && npm run check && npm test`
Expected: `0 ERRORS 0 WARNINGS`; tests pass.

- [ ] **Step 3: Look at it** (needs plan C's `/api/v1/turf`; until then the page shows the brain's 404 message in red, which is the expected failure)

Run the stack as in CLAUDE.md ("Run locally"), open `http://127.0.0.1:5173/turf`. Expected: held counts, weeks won, a countdown that ticks every second, the grid with grey "nobody" cells and coloured held zones, every zone cell with an ink-ringed dot (Aqua blue on sea zones such as Routes 105–109, Mossdeep, Sootopolis, Pacifidlog; Magma red on land), a legend with "Aqua ×1.3 at sea" and "Magma ×1.15 on land", "Fighting over" and "All zones".

- [ ] **Step 4: Commit**

```bash
git add frontend/src/routes/turf/+page.svelte
git commit -m "feat(frontend): turf map"
```

### Task 4: Zone page `/turf/[zone]`

**Files:**
- Create: `frontend/src/routes/turf/[zone]/+page.svelte`

**Interfaces:**
- Consumes: `zone(id)` and `ZoneDetail` (Task 2); `sparkline` (Task 2); `page` from `$app/state`.
- Produces: the page at `/turf/{id}`.

- [ ] **Step 1: Write the page**

```svelte
<script lang="ts">
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import { sparkline } from '#lib/turf.ts';
	import { sideName } from '#lib/names.ts';

	let detail = $state<brain.ZoneDetail | null>(null);
	let error = $state('');
	$effect(() => {
		const id = page.params.zone ?? '';
		const load = () => brain.zone(id).then((d) => (detail = d), (e) => (error = e.message));
		load();
		const t = setInterval(load, 30_000);
		return () => clearInterval(t);
	});
	const pct = (share: number) => `${Math.round(share * 100)}%`;
	const time = (at: string) => new Date(at).toLocaleString([], { weekday: 'short', hour: '2-digit', minute: '2-digit' });
</script>

<main>
	{#if error}<p class="down">{error}</p>{/if}
	{#if detail}
		{@const z = detail.zone}
		<h1>{z.name}</h1>
		<p class="muted">
			Home ground: {#if z.sea}<span class="aqua">Aqua ×1.3</span> (sea){:else}<span class="magma">Magma ×1.15</span> (land){/if} ·
			{#if z.contested}contested{:else if z.holder}held by <span class={z.holder}>{sideName[z.holder]}</span>{:else}nobody yet{/if}
		</p>
		<p class="score">
			<b class="magma">Magma {z.magma.toFixed(1)}</b> ({pct(z.share)}) ·
			<b class="aqua">Aqua {z.aqua.toFixed(1)}</b> ({pct(1 - z.share)})
		</p>

		{#if detail.days.length}
			<h2>Magma's share, last {detail.days.length} days</h2>
			<svg viewBox="0 0 280 80" role="img" aria-label="Magma's share by day, 55% and 45% marked">
				<line x1="0" x2="280" y1={0.45 * 80} y2={0.45 * 80} class="held" />
				<line x1="0" x2="280" y1={0.55 * 80} y2={0.55 * 80} class="held" />
				<polyline points={sparkline(detail.days.map((d) => d.share), 280, 80)} />
			</svg>
		{/if}

		<h2>Top this week</h2>
		<ol>
			{#each detail.top as t, i (t.pib)}
				<li><span class={t.side}>{t.name}</span> {t.points.toFixed(1)}{#if i === 0} <span class="muted">captain</span>{/if}</li>
			{:else}
				<li class="muted">Nobody has earned here this week.</li>
			{/each}
		</ol>

		<h2>Latest</h2>
		<ul class="feed">
			{#each detail.feed as e, i (i)}
				<li><span class={e.side}>{e.name}</span> {e.source} +{e.points.toFixed(1)} <span class="muted">{time(e.at)}</span></li>
			{:else}
				<li class="muted">Nothing yet.</li>
			{/each}
		</ul>
	{/if}
	<p><a href="/turf">Turf map</a> · <a href="/">Home</a></p>
</main>

<style>
	.score {
		font-size: 1.15rem;
	}
	svg {
		width: 100%;
		height: auto;
		background: var(--rule);
	}
	polyline {
		fill: none;
		stroke: var(--magma);
		stroke-width: 2;
	}
	.held {
		stroke: var(--muted);
		stroke-dasharray: 4 4;
	}
	.feed {
		list-style: none;
		padding: 0;
	}
	li {
		margin: 0.3rem 0;
	}
</style>
```

- [ ] **Step 2: Check it**

Run: `cd frontend && npm run check && npm test`
Expected: `0 ERRORS 0 WARNINGS`; tests pass.

- [ ] **Step 3: Look at it**: open `http://127.0.0.1:5173/turf/route-101`. Expected: name, "Home ground: Aqua ×1.3 (sea)" or "Home ground: Magma ×1.15 (land)" in the side's colour, points and shares, the share line between the dashed 45% and 55% marks (once there are daily ticks), top this week with the captain, latest earnings. An unknown id (`/turf/nowhere`) shows the brain's 404 message.

- [ ] **Step 4: Commit**

```bash
git add "frontend/src/routes/turf/[zone]/+page.svelte"
git commit -m "feat(frontend): zone page"
```

### Task 5: Team page `/team` and home links

**Files:**
- Create: `frontend/src/routes/team/+page.svelte`
- Modify: `frontend/src/routes/+page.svelte` (the Play link line)

**Interfaces:**
- Consumes: `team()` and `Team`, `Side` (Task 2); `gameName`, `sideName` from `#lib/names.ts`.
- Produces: the page at `/team`; home links to `/turf` and `/team`.

- [ ] **Step 1: Write the page**

```svelte
<script lang="ts">
	import * as brain from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';

	const team = brain.team();
	const other = (s: brain.Side): brain.Side => (s === 'magma' ? 'aqua' : 'magma');
	const pct = (share: number) => `${Math.round(share * 100)}%`;
</script>

<main>
	{#await team then t}
		<h1 class={t.side}>{sideName[t.side]}</h1>
		<p>
			Strength <b class={t.side}>{t.strength[t.side].toFixed(0)}</b> against
			<b class={other(t.side)}>{t.strength[other(t.side)].toFixed(0)}</b>.
			Your points count ×{t.handicap[t.side].toFixed(2)}.
		</p>
		{#if t.closed[t.side]}<p class="muted">Your side is closed to newcomers: it is 15% or more stronger.</p>{/if}

		<h2>Where we need you</h2>
		<ul>
			{#each t.needYou as z (z.id)}
				<li><a href="/turf/{z.id}">{z.name}</a> <span class="muted">{pct(t.side === 'magma' ? z.share : 1 - z.share)} ours</span></li>
			{:else}
				<li class="muted">Nowhere contested is going against us.</li>
			{/each}
		</ul>

		<h2>Roster</h2>
		<table>
			<thead><tr><th>Pib</th><th>Game</th><th>Strength</th></tr></thead>
			<tbody>
				{#each t.roster as p (p.pib)}
					<tr class:muted={!p.active}>
						<td>{p.name}{#if p.defector} <span class="muted">Defector</span>{/if}{#if !p.active} <span class="muted">(inactive)</span>{/if}</td>
						<td>{gameName[p.game]}</td>
						<td>{p.strength.toFixed(0)}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	{:catch e}
		<p class="down">{e.message}</p>
	{/await}
	<p><a href="/turf">Turf map</a> · <a href="/">Home</a></p>
</main>

<style>
	table {
		width: 100%;
		border-collapse: collapse;
	}
	th,
	td {
		text-align: left;
		padding: 0.4rem 0.25rem;
		border-bottom: 1px solid var(--rule);
	}
	td:last-child,
	th:last-child {
		text-align: right;
	}
</style>
```

- [ ] **Step 2: Link it from home.** In `frontend/src/routes/+page.svelte` replace

```svelte
					<p><a class="button" href="/play">Play</a></p>
```

with

```svelte
					<p><a class="button" href="/play">Play</a> <a href="/turf">Turf map</a> · <a href="/team">Team</a></p>
```

- [ ] **Step 3: Check it**

Run: `cd frontend && npm run check && npm test`
Expected: `0 ERRORS 0 WARNINGS`; tests pass.

- [ ] **Step 4: Look at it**: open `http://127.0.0.1:5173/team`. Expected: your side's name in its colour, both strengths, your handicap (×0.80–×1.25), "Where we need you" with your side's share, the roster with inactive Pibs dimmed and Defectors tagged.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/routes/team/+page.svelte frontend/src/routes/+page.svelte
git commit -m "feat(frontend): team page, home links to turf and team"
```

### Task 6: Toasts and today's points on `/play`

**Files:**
- Modify: `frontend/src/routes/play/+page.svelte`

**Interfaces:**
- Consumes: `today()` and `Today` (Task 2); play socket text message `{"toast": string}` (plan A's `fleet.Notify`).
- Produces: nothing for later tasks.

- [ ] **Step 1: Import the call.** Replace

```ts
	import { playSocket } from '#lib/api.ts';
```

with

```ts
	import { playSocket, today as fetchToday, type Today } from '#lib/api.ts';
```

- [ ] **Step 2: Add the state.** After `const speaker = new Speaker();` add:

```ts
	let toasts = $state<{ id: number; text: string }[]>([]);
	let today = $state<Today | null>(null);
	let toastId = 0;

	const loadToday = () => fetchToday().then((t) => (today = t), () => {});
	function toast(text: string) {
		const id = ++toastId;
		toasts.push({ id, text });
		setTimeout(() => (toasts = toasts.filter((t) => t.id !== id)), 4000);
		loadToday();
	}
```

- [ ] **Step 3: Handle the message.** In `ws.onmessage` replace

```ts
				if (JSON.parse(e.data).status === 'restarting') status = 'restarting';
```

with

```ts
				const m = JSON.parse(e.data);
				if (m.status === 'restarting') status = 'restarting';
				if (m.toast) toast(m.toast);
```

- [ ] **Step 4: Load today on mount.** In `onMount`, replace

```ts
		connect();
		const offKeys
```

with

```ts
		connect();
		loadToday();
		const offKeys
```

- [ ] **Step 5: Render.** Replace the end of the `.screen` div and the start of the pad:

```svelte
		{/if}
	</div>

	<div class="pad"
```

with

```svelte
		{/if}
		<div class="toasts" aria-live="polite">
			{#each toasts as t (t.id)}<p>{t.text}</p>{/each}
		</div>
	</div>
	{#if today}<p class="today muted">{Math.round(today.used)} of {today.cap} today</p>{/if}

	<div class="pad"
```

- [ ] **Step 6: Style.** In `<style>`, right before the `.pad {` rule, add:

```css
	.toasts {
		position: absolute;
		top: 0.5rem;
		right: 0.5rem;
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		gap: 0.25rem;
		pointer-events: none;
	}
	.toasts p {
		margin: 0;
		padding: 0.25rem 0.6rem;
		background: rgb(0 0 0 / 0.75);
		border-radius: 4px;
		font-family: var(--font-display);
	}
	.today {
		margin: 0;
		font-size: 0.85rem;
	}
```

- [ ] **Step 7: Check it**

Run: `cd frontend && npm run check && npm test && npx vite build`
Expected: `0 ERRORS 0 WARNINGS`; tests pass; `Wrote site to "build"`.

- [ ] **Step 8: Look at it** (needs plans A and C): play, catch a Pokémon or beat a trainer. Expected: a toast like "+2.3 Route 110" in the screen's top-right for 4 s, and the "N of 60 today" line under the screen going up.

- [ ] **Step 9: Commit**

```bash
git add frontend/src/routes/play/+page.svelte
git commit -m "feat(frontend): earning toasts and today's points on the play page"
```
