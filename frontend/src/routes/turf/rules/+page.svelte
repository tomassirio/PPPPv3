<script lang="ts">
	// The rules, learn by doing (rules-interactive spec): one toy a rule, every number from the brain's
	// own constants (GET /api/v1/turf/rules), the zones and holders from the live map (GET /api/v1/turf).
	import * as brain from '#lib/api.ts';
	import type { Mode, Side } from '#lib/api.ts';
	import Odometer from '#lib/Odometer.svelte';
	import { grid, W, H } from '#lib/hoenn.ts';
	import { centreOf } from '#lib/marks.ts';
	import HostPortrait from '#lib/HostPortrait.svelte';
	import { hostName } from '#lib/report.ts';
	import { quip } from '#lib/rulestalk.ts';
	import { gyms } from '#lib/turf.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { modes } from '#lib/modes.ts';
	import RulesButton from '#lib/RulesButton.svelte';
	import TurfLesson from '#lib/TurfLesson.svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { tick } from 'svelte';
	import { actions, decayed, earn, fair, hold, jackpotLine, pct, round1, season, x, type Action } from '#lib/rules.ts';

	// Two tabs (Cinder and Reef tell how it works: the book), the open one in the URL (?tab=calculator) so links and Back work.
	const tabs = [
		{ id: 'calculator', name: 'Calculator' },
		{ id: 'details', name: 'Details' }
	] as const;
	type Tab = (typeof tabs)[number]['id'];
	const tab = $derived<Tab>(tabs.find((t) => t.id === page.url.searchParams.get('tab'))?.id ?? 'calculator');
	const pick = (t: Tab) => goto(t === 'calculator' ? page.url.pathname : `?tab=${t}`, { reset: false });
	async function tabKey(e: KeyboardEvent) {
		const d = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0;
		if (!d) return;
		e.preventDefault();
		const next = tabs[(tabs.findIndex((t) => t.id === tab) + d + tabs.length) % tabs.length].id;
		await pick(next);
		await tick();
		document.getElementById(`tab-${next}`)?.focus();
	}

	let r = $state<brain.Rules | null>(null);
	let zones = $state<brain.Zone[]>([]);
	let today = $state<brain.Today | null>(null);
	let error = $state('');
	const holders = (zs: brain.Zone[]) => Object.fromEntries(zs.map((z) => [z.id, z.holder]));
	Promise.all([brain.rules(), brain.turf()]).then(
		([v, t]) => {
			r = v;
			zones = t.zones;
			side = mySide ?? v.example.side;
			zoneId = t.zones.find((z) => z.name === v.example.zone)?.id ?? t.zones[0]?.id ?? '';
			held = holders(t.zones);
		},
		(e) => (error = e.message)
	);
	brain.today().then((t) => (today = t), () => {});
	let lesson = $state(false);
	let mySide = $state<Side | null>(null);
	brain.run().then((v) => v && ((mySide = v.side), (side = v.side)), () => {});
	const sideName = (s: Side | null) => (s === 'magma' ? 'Magma' : s === 'aqua' ? 'Aqua' : 'Nobody');

	// 1. What a move is worth.
	let action = $state<Action>('trainer');
	let side = $state<Side>('magma');
	let zoneId = $state('');
	let mode = $state<Mode>(me.mode || 'experienced');
	let cleared = $state(false);
	let level = $state(30);
	const byId = $derived(new Map(zones.map((z) => [z.id, z])));
	// A badge counts in its gym's town.
	const choices = $derived(action === 'badge' ? zones.filter((z) => gyms.includes(z.id)) : zones);
	$effect(() => {
		if (choices.length && !choices.some((z) => z.id === zoneId)) zoneId = choices[0].id;
	});
	const zone = $derived(byId.get(zoneId));
	const modeName = (m: Mode) => modes.find((o) => o.id === m)?.short ?? m;
	const paid = $derived(r ? earn(r, { action, sea: zone?.sea ?? false, side, mode, cleared, level }, zone?.name, modeName(mode)) : null);
	const word = $derived(paid && zone ? quip(side, paid.total, zone.sea) : null);
	let explain = $state(-1); // the chip whose meaning shows under the sum
	let pinned = $state(-1); // clicked chip stays open until clicked again
	const sumKey = $derived(`${action}|${side}|${zone?.sea}|${mode}|${cleared}`);
	$effect(() => {
		void sumKey;
		explain = -1;
		pinned = -1;
	});

	// 2. Holding a zone.
	let magmaPts = $state(52);
	let aquaPts = $state(48);
	let before = $state<Side | null>('aqua');
	const count = $derived(r ? hold(r, magmaPts, aquaPts, before) : null);

	// 3. Decay: your side's points in a zone, night by night (the last 7).
	const start = 40;
	let nights = $state([start]);
	const nextNight = () => (nights = [...nights, decayed(nights.at(-1)!, r!.decay, 1)].slice(-7));
	const playHere = () => (nights = [...nights.slice(0, -1), nights.at(-1)! + 10]);
	const peak = $derived(Math.max(...nights, 1));

	// 4. Keeping it fair.
	let magmaStr = $state(100);
	let aquaStr = $state(100);
	const odds = $derived(r ? fair(r, magmaStr, aquaStr) : null);

	// 5. Seasons: the live map's holders, yours to flip.
	let held = $state<Record<string, Side | null>>({});
	let picked = $state('');
	const flip = (id: string) => {
		const h = held[id] ?? null;
		held[id] = h === null ? 'magma' : h === 'magma' ? 'aqua' : null;
		picked = id;
	};
	const close = $derived(r ? season(zones.map((z) => ({ weight: z.weight, holder: held[z.id] ?? null })), r.mapWeight) : null);
	// One tab stop a zone: its first cell.
	const firstCell = (() => {
		const seen = new Set<string>();
		return grid.map((row) => row.map((id) => (id && !seen.has(id) ? (seen.add(id), true) : false)));
	})();
	const pills = $derived(zones.filter((z) => z.weight > 1).flatMap((z) => (centreOf(z.id) ? [{ z, c: centreOf(z.id)! }] : [])));
</script>

{#snippet strength(s: Side, v: number, set: (n: number) => void)}
	<div class="strength" data-side={s}>
		<div class="top">
			<label class="label" for="str-{s}">{sideName(s)} {v}</label>
			<span class="out" aria-live="polite">
				{#if odds!.closed === s}<span class="chip shut">No new Pibs</span>{/if}
				<span class="muted small">trainer +{x(round1(r!.points.trainer * odds![s]))}</span>
				<b class="chip" data-side={s}>×{x(odds![s])}</b>
			</span>
		</div>
		<input id="str-{s}" type="range" min="10" max="200" value={v} oninput={(e) => set(Number(e.currentTarget.value))} />
	</div>
{/snippet}

<main>
	{#if r}
		<RulesButton onclick={() => (lesson = true)} />
		{#if lesson}<TurfLesson {r} {zones} side={mySide} onclose={() => (lesson = false)} />{/if}
	{/if}
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	<header>
		<div>
			<p class="crumb"><a href="/turf">‹ Turf</a></p>
			<h1 class="poster-title">Rules</h1>
		</div>
		{#if r}
			<div class="seg tabs" role="tablist" aria-label="Turf rules" tabindex="-1" onkeydown={tabKey}>
				{#each tabs as t (t.id)}
					<button type="button" role="tab" id="tab-{t.id}" aria-selected={tab === t.id} aria-controls="panel" tabindex={tab === t.id ? 0 : -1} onclick={() => pick(t.id)}>{t.name}</button>
				{/each}
			</div>
		{/if}
		{#if today}<p class="today">You earned <b class="num">{x(today.used)}</b> today</p>{/if}
	</header>

	{#if r && paid && count && odds && close}
		<div id="panel" role="tabpanel" aria-labelledby="tab-{tab}">
		{#if tab === 'calculator'}
		<section class="win calc" id="calc" aria-labelledby="h-earn">
			<h2 id="h-earn">Try it: what a move is worth</h2>
			<div class="seg wrap" role="group" aria-label="Action">
				{#each actions as a (a.id)}
					<button type="button" aria-pressed={action === a.id} onclick={() => (action = a.id)}>{a.name}</button>
				{/each}
			</div>
			<div class="row">
				<label class="field">
					<span class="label">Where</span>
					<select bind:value={zoneId}>
						{#each [false, true] as sea (sea)}
							{@const group = choices.filter((z) => z.sea === sea)}
							{#if group.length}
								<optgroup label={sea ? 'Sea' : 'Land'}>
									{#each group as z (z.id)}<option value={z.id}>{z.name}{z.weight > 1 ? ` ×${z.weight}` : ''}</option>{/each}
								</optgroup>
							{/if}
						{/each}
					</select>
				</label>
				<div class="field">
					<span class="label" id="l-side">Side</span>
					<div class="seg sides" role="group" aria-labelledby="l-side">
						{#each ['magma', 'aqua'] as const as s (s)}
							<button type="button" data-side={s} aria-pressed={side === s} onclick={() => (side = s)}>{sideName(s)}</button>
						{/each}
					</div>
				</div>
				<label class="field">
					<span class="label">Mode</span>
					<select bind:value={mode}>
						{#each modes as m (m.id)}<option value={m.id}>{m.short}</option>{/each}
					</select>
				</label>
				<label class="check"><input type="checkbox" bind:checked={cleared} /> Beat the Champion</label>
				{#if action === 'presence'}
					<label class="field level">
						<span class="label">Top level {level}</span>
						<input type="range" min="1" max="100" bind:value={level} />
					</label>
				{/if}
			</div>
			<div class="sum">
				{#key sumKey}
					{#each paid.parts as c, i (i)}
						{#if i}<span class="op" style:--i={i}>×</span>{/if}
						<span class="part" style:--i={i}>
							<button
								type="button"
								class="box"
								class:off={!c.on}
								aria-expanded={explain === i}
								aria-controls="why"
								onclick={() => ((pinned = pinned === i ? -1 : i), (explain = pinned))}
								onpointerenter={(e) => e.pointerType === 'mouse' && pinned < 0 && (explain = i)}
								onpointerleave={(e) => e.pointerType === 'mouse' && pinned < 0 && (explain = -1)}
								onblur={() => pinned < 0 && (explain = -1)}>{c.label}</button
							>
							<small>{c.caption}</small>
						</span>
					{/each}
				{/key}
				<span class="op">=</span>
				<span class="part">
					<span class="box total" data-side={side}><span>+<Odometer value={paid.total} fixed={1} gain={false} /></span><span>{sideName(side)}</span></span>
					<small>tonight in {zone?.name}</small>
				</span>
			</div>
			{#if explain >= 0 && paid.parts[explain]}<p class="why" id="why" role="note">{paid.parts[explain].why}</p>{/if}
			{#if word}
				<div class="word" data-side={side}>
					<span class="face"><HostPortrait host={word.host} mood={word.mood} speaking={false} /></span>
					<p><b>{hostName[word.host]}</b> {word.text}</p>
				</div>
			{/if}
			<p class="reading" aria-live="polite">{paid.reading}</p>
			<p class="goes">
				These points go to {sideName(side)} in {zone?.name}, toward tonight's {r.tick} count. <a href="?tab=details">How a zone is held →</a>
			</p>
			<p class="note">No daily limit, but just playing pays at most {x(r.presenceCap)} a day in each zone.</p>
			<p class="note">In Emerald you fight both teams: beating your own team's trainers is sparring (×{x(r.teams[0])}), the other team's pays ×{x(r.teams[1])}.</p>
		</section>

		{:else}
		<div class="toys">
			<section class="win" id="hold" aria-labelledby="h-hold">
				<h2 id="h-hold">More points holds the zone</h2>
				<div class="rope" style:--m={count.share * 100} class:none={magmaPts + aquaPts === 0} aria-hidden="true">
					<i class="band" style:left={pct(r.contested[0])} style:width={pct(r.contested[1] - r.contested[0])}></i>
					<i class="knot" style:left="{count.share * 100}%"></i>
				</div>
				<div class="sliders">
					<label class="field" data-side="magma">
						<span class="label">Magma {magmaPts}</span>
						<input type="range" min="0" max="100" bind:value={magmaPts} />
					</label>
					<label class="field" data-side="aqua">
						<span class="label">Aqua {aquaPts}</span>
						<input type="range" min="0" max="100" bind:value={aquaPts} />
					</label>
				</div>
				<div class="row center">
					<span class="label" id="l-before">Held before</span>
					<div class="seg" role="group" aria-labelledby="l-before">
						{#each ['magma', 'aqua', null] as const as s (s)}
							<button type="button" aria-pressed={before === s} onclick={() => (before = s)}>{sideName(s)}</button>
						{/each}
					</div>
				</div>
				<p class="verdict" aria-live="polite">
					<span class="label">At {r.tick}</span>
					<span class="chip" data-side={count.holder ?? undefined}>{count.holder ? `${sideName(count.holder)} holds` : 'Nobody holds'}</span>
					{#if count.contested}<span class="chip contested">Contested</span>{/if}
				</p>
				<p class="note">A tie keeps the holder. {pct(r.contested[0])}–{pct(r.contested[1])} is contested: still held, but stays unpainted.</p>
			</section>

			<section class="win" aria-labelledby="h-decay" data-side={side}>
				<h2 id="h-decay">Points fade every night</h2>
				<ol class="nights" aria-label="Your points, night by night">
					{#each nights as n, i (i)}
						<li class:now={i === nights.length - 1}>
							<i style:height="{(n / peak) * 100}%"></i>
							<span>{round1(n)}</span>
						</li>
					{/each}
					{#each Array(7 - nights.length) as _, i (i)}<li class="later" aria-hidden="true"><i></i><span>&nbsp;</span></li>{/each}
				</ol>
				<div class="row">
					<button type="button" class="primary" onclick={nextNight}>Next night ×{x(r.decay)}</button>
					<button type="button" onclick={playHere}>Play here +10</button>
					<button type="button" onclick={() => (nights = [start])}>Start over</button>
				</div>
				<p class="note">Leave a zone alone and it drifts away.</p>
			</section>

			<section class="win" aria-labelledby="h-fair">
				<h2 id="h-fair">The smaller side counts more</h2>
				<div class="scale" aria-hidden="true" style:--tilt="{Math.max(-12, Math.min(12, ((aquaStr - magmaStr) / (aquaStr + magmaStr)) * 40))}deg">
					<div class="beam">
						{#each ['magma', 'aqua'] as const as s (s)}
							<span class="pan" data-side={s} style:--size="{18 + ((s === 'magma' ? magmaStr : aquaStr) / 200) * 26}px"><i></i></span>
						{/each}
					</div>
					<span class="post"></span>
				</div>
				{@render strength('magma', magmaStr, (n) => (magmaStr = n))}
				{@render strength('aqua', aquaStr, (n) => (aquaStr = n))}
				<p class="note">
					Strength: active Pibs' Trainer Scores. {pct(r.closedAt - 1)} stronger closes a side. Now Magma ×{x(r.handicap.magma)}, Aqua ×{x(r.handicap.aqua)}.
				</p>
			</section>

			<section class="win season" aria-labelledby="h-season">
				{#if r.seasons}
					<h2 id="h-season">The bigger share of the map wins</h2>
					<div class="split">
					<div class="map" style:--w={W}>
						{#each grid as row, y (y)}
							{#each row as id, cx (cx)}
								{@const z = id ? byId.get(id) : undefined}
								{#if z}
									<button
										type="button"
										class="cell"
										class:picked={picked === z.id}
										data-side={held[z.id] ?? undefined}
										tabindex={firstCell[y][cx] ? 0 : -1}
										aria-label="{z.name}, weight {z.weight}, {sideName(held[z.id] ?? null)}"
										onclick={() => flip(z.id)}
									></button>
								{:else}
									<span class="cell none"></span>
								{/if}
							{/each}
						{/each}
						{#each pills as p (p.z.id)}
							<span class="weight" class:jackpot={p.z.jackpot || p.z.weight >= 10} data-side={held[p.z.id] ?? undefined} style:left="{((p.c.x + 0.5) / W) * 100}%" style:top="{((p.c.y + 0.5) / H) * 100}%">×{p.z.jackpot ? Math.max(p.z.weight, 10) : p.z.weight}</span>
						{/each}
					</div>
					<div class="side-panel">
					<p class="picked-line label" aria-live="polite">
						{#if picked}{byId.get(picked)?.name} · ×{byId.get(picked)?.weight} · {sideName(held[picked] ?? null)}{:else}Tap a zone to flip it{/if}
					</p>
					<p class="jackpot-line"><b class="weight jackpot">×10</b> {jackpotLine(zones)}</p>
					<div class="bar share" style:--m={close.magma * 100} style:--a={close.aqua * 100}></div>
					<p class="verdict spread" aria-live="polite">
						<span class="ink" data-side="magma">Magma {pct(close.magma)}</span>
						<span class="chip" data-side={close.winner ?? undefined}>{close.winner ? `${sideName(close.winner)} wins` : 'A draw'}</span>
						<span class="ink" data-side="aqua">{pct(close.aqua)} Aqua</span>
					</p>
					<div class="row">
						<button type="button" onclick={() => ((held = holders(zones)), (picked = ''))}>Map now</button>
						<button type="button" onclick={() => ((held = {}), (picked = ''))}>Empty map</button>
					</div>
					<p class="note">{r.seasonTicks} nights a season from an empty map; its last count decides it.</p>
					</div>
					</div>
				{:else}
					<h2 id="h-season">Sunday's count wins the week</h2>
					<p class="note">The map carries on from week to week; Trainer Score, Pokémon and records always do.</p>
				{/if}
			</section>
		</div>
		{/if}
		</div>
	{/if}
</main>

<style>
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: 0.6rem 1.5rem;
		margin-bottom: 0.9rem;
	}
	main {
		position: relative;
		padding-top: 1.25rem;
	}
	.crumb {
		margin: 0 0 2px;
		font-size: 0.85rem;
		color: var(--muted);
	}
	.crumb a {
		color: var(--text-2);
	}
	.today {
		margin: 0 0 6px auto;
		font-size: 0.9rem;
		color: var(--text-2);
	}
	@media (max-width: 767px) {
		main {
			padding-top: 0.75rem;
		}
		header {
			margin-bottom: 0.6rem;
		}
		.crumb,
		.today {
			display: none;
		}
	}
	/* What the side's host makes of it. */
	.word {
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}
	.word .face {
		width: 64px;
		flex: none;
	}
	.word p {
		margin: 0;
		padding: 0.6rem 1rem;
		border-left: 4px solid var(--accent);
		background: var(--sunk);
	}
	.word b {
		color: var(--accent-tint);
	}
	.tabs button {
		font-size: 0.9rem;
	}
	.toys {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 330px), 1fr));
		gap: 1rem;
	}
	.win {
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
		min-width: 0;
		border-radius: 0;
		border-left: 5px solid var(--accent);
		clip-path: polygon(0 4px, 100% 0, 99.4% 99%, 0.4% 100%);
	}
	.win h2 {
		margin: 0;
		font: 400 1.25rem/1.1 var(--poster);
		letter-spacing: -0.02em;
	}
	.note {
		margin: auto 0 0;
		font-size: 0.85rem;
		color: var(--muted);
	}
	.small {
		font-size: 0.75rem;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: 0.6rem 1rem;
	}
	.row.center {
		align-items: center;
	}
	.field {
		display: flex;
		flex-direction: column;
		gap: 0.3rem;
		min-width: 0;
	}
	.field select {
		appearance: none;
		-webkit-appearance: none;
		min-height: 38px;
		max-width: 100%;
		padding: 0 2.1rem 0 0.8rem;
		border: 2px solid var(--border-strong);
		border-radius: 0;
		background-color: var(--sunk);
		background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='8' viewBox='0 0 12 8'%3E%3Cpath d='M1 1l5 5 5-5' fill='none' stroke='%23999' stroke-width='2' stroke-linecap='square'/%3E%3C/svg%3E");
		background-repeat: no-repeat;
		background-position: right 0.7rem center;
		color: var(--text);
		font: 700 0.88rem/1.2 var(--font-body);
		cursor: pointer;
	}
	.field select:focus-visible {
		outline: 2px solid var(--accent);
		outline-offset: 2px;
	}
	.level {
		flex: 1 1 180px;
	}
	.check {
		display: flex;
		align-items: center;
		gap: 0.4rem;
		min-height: 36px;
		font-size: 0.9rem;
	}
	.seg.wrap {
		flex-wrap: wrap;
		align-self: flex-start;
	}
	.sides button[data-side][aria-pressed='true'] {
		background: var(--accent);
		color: var(--accent-ink);
	}
	input[type='range'] {
		width: 100%;
		margin: 0;
		accent-color: var(--accent);
		min-height: 32px;
	}
	@media (pointer: coarse) {
		.field select {
			min-height: 44px;
			font-size: 16px;
		}
		.check,
		input[type='range'] {
			min-height: 44px;
		}
	}

	/* The sum: chips land one after another, each with what it is under it. */
	.sum {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		gap: 0.5rem;
		min-height: 2.75rem;
	}
	.part {
		display: grid;
		justify-items: center;
		gap: 0.25rem;
		animation: land 320ms var(--in) both;
		animation-delay: calc(var(--i, 0) * 110ms);
	}
	.part small {
		font-family: var(--font-label);
		font-size: 0.68rem;
		color: var(--muted);
	}
	.op {
		align-self: flex-start;
		line-height: 2.4rem;
	}
	.why,
	.reading,
	.goes {
		margin: 0;
		max-width: 70ch;
	}
	.why {
		padding: 0.55rem 0.85rem;
		border-left: 4px solid var(--accent);
		background: var(--sunk);
		font-size: 0.9rem;
	}
	.reading {
		font-size: 1rem;
		line-height: 1.5;
	}
	.goes {
		font-size: 0.9rem;
		color: var(--text-2);
	}
	.goes a {
		color: var(--accent-tint);
		white-space: nowrap;
	}
	.box {
		padding: 0.45rem 0.85rem;
		border-radius: 0;
		background: var(--sunk);
		border: 2px solid var(--border-strong);
		clip-path: polygon(5px 0, 100% 0, calc(100% - 5px) 100%, 0 100%);
		font-weight: 800;
		font-size: 0.95rem;
		white-space: nowrap;
		min-height: 2.4rem;
		color: var(--text);
	}
	button.box {
		cursor: pointer;
		text-decoration: underline dotted var(--border-strong);
		text-underline-offset: 3px;
		transition: border-color 150ms ease, background 150ms ease;
	}
	button.box:hover,
	button.box[aria-expanded='true'] {
		border-color: var(--accent);
		text-decoration-color: var(--accent-tint);
	}
	.box.off {
		color: var(--muted);
		font-weight: 500;
		border-style: dashed;
	}
	.op {
		color: var(--accent-tint);
		font-weight: 800;
		animation: land 320ms var(--in) both;
		animation-delay: calc(var(--i, 0) * 110ms - 50ms);
	}
	.total {
		display: inline-flex;
		align-items: center;
		gap: 0.35em;
		background: var(--accent);
		border: 0;
		color: var(--black);
		font: 400 1.25rem/1 var(--poster);
	}
	@keyframes land {
		from {
			opacity: 0;
			transform: translateY(-8px) scale(0.9);
		}
	}

	/* Tug of war: Magma's share from the left, the contested band in gold. */
	.rope {
		position: relative;
		height: 18px;
		margin: 6px 0;
		border: 2px solid var(--black);
		background: linear-gradient(90deg, var(--magma) calc(var(--m) * 1%), var(--aqua) 0);
	}
	.rope.none {
		background: var(--nobody);
	}
	.band {
		position: absolute;
		top: -5px;
		bottom: -5px;
		border: 2px dashed var(--contested);
	}
	.knot {
		position: absolute;
		top: 50%;
		width: 12px;
		height: 28px;
		background: var(--cream);
		border: 2px solid var(--black);
		transform: translate(-50%, -50%);
		transition: left 200ms var(--in);
	}
	.rope.none .knot {
		display: none;
	}
	.sliders {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.6rem 1rem;
	}
	.verdict {
		margin: 0;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
	}
	.verdict.spread {
		justify-content: space-between;
		font-weight: 700;
	}

	/* Decay: a bar a night. */
	.nights {
		margin: 0;
		padding: 0;
		list-style: none;
		display: grid;
		grid-template-columns: repeat(7, 1fr);
		gap: 6px;
		height: 130px;
	}
	.nights li {
		display: flex;
		flex-direction: column;
		justify-content: flex-end;
		align-items: center;
		gap: 4px;
		min-height: 0;
	}
	.nights i {
		width: 100%;
		max-height: calc(100% - 18px);
		background: color-mix(in srgb, var(--accent) 42%, var(--sunk));
		transition: height 300ms var(--in);
	}
	.nights li.later i {
		height: 100%;
		background: none;
		border: 1px dashed var(--border);
		border-bottom: 0;
	}
	.nights li.now i {
		background: var(--accent);
	}
	.nights span {
		font-family: var(--font-label);
		font-size: 0.7rem;
		color: var(--muted);
	}
	.nights li.now span {
		color: var(--text);
	}

	/* Keeping it fair. */
	.strength .top {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.4rem;
	}
	.out {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		min-height: 32px;
	}
	/* A balance: the stronger side sinks, its weight grows. */
	.scale {
		position: relative;
		height: 92px;
		margin: 0 1.5rem;
	}
	.beam {
		position: absolute;
		left: 0;
		right: 0;
		top: 34px;
		height: 4px;
		border-radius: 2px;
		background: var(--border-strong);
		transform: rotate(var(--tilt));
		transition: transform 300ms var(--in);
	}
	.pan {
		position: absolute;
		bottom: 4px;
		display: grid;
		place-items: end center;
		width: 48px;
		transform: translateX(-50%) rotate(calc(var(--tilt) * -1));
		transform-origin: bottom center;
		transition: transform 300ms var(--in);
	}
	.pan:last-child {
		left: 100%;
	}
	.pan i {
		width: var(--size);
		height: var(--size);
		border-radius: 4px;
		background: var(--accent);
		transition: width 200ms var(--in), height 200ms var(--in);
	}
	.post {
		position: absolute;
		left: 50%;
		top: 34px;
		bottom: 0;
		width: 4px;
		transform: translateX(-50%);
		background: var(--border-strong);
		border-radius: 2px 2px 0 0;
	}
	.post::after {
		content: '';
		position: absolute;
		bottom: 0;
		left: 50%;
		width: 44px;
		height: 4px;
		transform: translateX(-50%);
		background: var(--border-strong);
		border-radius: 2px;
	}
	.shut {
		color: var(--alert);
		border-color: color-mix(in srgb, var(--alert) 45%, transparent);
	}

	/* Seasons: Hoenn's cells, a tap flips one; the count beside them. */
	.season {
		grid-column: 1 / -1;
	}
	.split {
		display: grid;
		grid-template-columns: minmax(0, 640px) minmax(240px, 1fr);
		gap: 1.25rem 2rem;
		align-items: start;
	}
	.side-panel {
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
		height: 100%;
	}
	@media (max-width: 900px) {
		.split {
			grid-template-columns: 1fr;
		}
	}
	.map {
		position: relative;
		display: grid;
		grid-template-columns: repeat(var(--w), 1fr);
		gap: 2px;
		max-width: 640px;
	}
	.cell {
		aspect-ratio: 1;
		min-height: 0;
		padding: 0;
		border: 0;
		border-radius: 2px;
		background: var(--nobody);
		transition: background 150ms ease;
	}
	.cell.none {
		background: transparent;
	}
	button.cell[data-side] {
		background: var(--accent);
	}
	button.cell:hover:not(:disabled) {
		background: var(--border-strong);
		border: 0;
	}
	button.cell[data-side]:hover:not(:disabled) {
		background: var(--accent-tint);
	}
	button.cell:active:not(:disabled) {
		transform: none;
	}
	.cell.picked {
		outline: 2px solid var(--text);
		outline-offset: 0;
	}
	.map .weight {
		position: absolute;
		transform: translate(-50%, -50%);
		pointer-events: none;
	}
	.map .weight.jackpot,
	.jackpot-line .jackpot {
		background: var(--gold);
		border-color: #fff3c4;
		color: var(--accent-ink);
		font-weight: 700;
	}
	.jackpot-line {
		margin: 0;
		font-size: 0.9rem;
		color: var(--text-2);
	}
	.picked-line {
		margin: 0;
		color: var(--text-2);
	}
	@media (max-width: 767px) {
		.map {
			gap: 1px;
		}
		.map .weight {
			font-size: 8px;
			padding: 0 3px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.part,
		.op {
			animation: none;
		}
		.knot,
		.beam,
		.pan,
		.pan i,
		.nights i,
		.cell {
			transition: none;
		}
	}
</style>
