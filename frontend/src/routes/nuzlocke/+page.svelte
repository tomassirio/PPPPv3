<script lang="ts">
	import { untrack } from 'svelte';
	import * as brain from '#lib/api.ts';
	import Graveyard from '#lib/Graveyard.svelte';
	import { grid, W, H } from '#lib/hoenn.ts';
	import { centreOf } from '#lib/marks.ts';
	import { live } from '#lib/live.svelte.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { areaNames, areaState, areaWords, areaZone, championLine, hereAt, pins } from '#lib/nuzlocke.ts';

	// A Never Taxi run at a glance: every area with wild Pokémon on the region map (caught, fainted,
	// got away, not met yet; shinies starred), the same as a list, the Graveyard, the rules.
	// Kept after the Hall of Fame, as history.
	let view = $state<brain.NuzlockeView | null>();
	let pic = $state(false); // the region map loaded
	let sel = $state<number | null>(null); // tapped; until then the area you are in
	const load = () =>
		brain.nuzlocke().then(
			(v) => (view = v),
			() => (view = null)
		);
	load();
	// A new game started the run's Nuzlocke over, or the Graveyard grew: what the page shows is stale.
	$effect(() => {
		if (live.nuzlocke?.newGame || live.nuzlocke?.died) untrack(load);
	});

	const rows = $derived(areaNames(view?.areas ?? []));
	const byZone = $derived(new Map(rows.flatMap((r) => (areaZone(r.name) ? [[areaZone(r.name)!, r] as const] : []))));
	const offGrid = $derived(pins(rows));
	const shinyAt = $derived(
		rows.flatMap((r) => {
			if (!r.shinies?.length) return [];
			const c = areaZone(r.name) ? centreOf(areaZone(r.name)!) : offGrid.find((p) => p.row === r);
			return c ? [{ r, x: c.x + (areaZone(r.name) ? 0.5 : 0), y: c.y + (areaZone(r.name) ? 0.5 : 0) }] : [];
		})
	);
	// You are here: the live Nuzlocke panel's section as you move (sent when it changes), else the page's
	// (the last report's map, after a restart too). Any section: a town without wild Pokémon gets the pin.
	const here = $derived(live.nuzlocke?.status.here ?? view?.status.here); // a report with no position keeps the last known
	const youAt = $derived(hereAt(here, rows));
	const cur = $derived(sel ?? here?.id ?? null);
	const picked = $derived(rows.find((r) => r.id === cur));
	const used = $derived(rows.filter((r) => r.species).length);
	const shinies = $derived(rows.reduce((n, r) => n + (r.shinies?.length ?? 0), 0));
	const stateLine = $derived(!view ? '' : view.run.endedAt ? 'Game over: no living Pokémon were left' : view.run.clearedAt ? championLine(view.run) : 'Rules active');
	const ruled = $derived(!!view?.run.active && !view.run.clearedAt && !view.run.endedAt);
	const legend = [
		['caught', 'Caught'],
		['dead', 'In the Graveyard'],
		['away', 'Got away'],
		['open', 'Not met yet']
	] as const;
</script>

<main>
	{#if me.mode !== undefined && me.mode !== 'nuzlocke'}
		<p class="muted only">Only for Never Taxi players.</p>
	{:else if view}
		<header>
			<div class="title">
				<p class="label">NEVER TAXI · {view.run.game.toUpperCase()}</p>
				<h1>Your Nuzlocke</h1>
			</div>
			<span class="chip state" class:on={ruled} class:over={!!view.run.endedAt} class:contested={!!view.run.clearedAt}>{stateLine}</span>
		</header>

		<dl class="stats">
			{#if view.alive}
				<div><dt>In your party</dt><dd>{view.alive.party}</dd></div>
				<div><dt>In the PC</dt><dd>{view.alive.pc + view.alive.daycare}</dd>{#if view.alive.daycare}<small>{view.alive.daycare} at the Day Care</small>{/if}</div>
			{/if}
			<div><dt>Fainted</dt><dd class:dead={view.graves.length > 0}>{view.graves.length}</dd></div>
			<div><dt>Areas used</dt><dd>{used}<small> / {rows.length}</small></dd>{#if shinies}<small>★ {shinies} shiny</small>{/if}</div>
		</dl>

		<div class="body">
			<div class="left">
				<section class="map-wrap" aria-label="Your encounters on the map">
					<div class="legend">
						{#each legend as [k, text] (k)}<span><i class="cell" data-state={k}></i>{text}</span>{/each}
						<span><i class="star">★</i>Shiny</span>
						<span><i class="you-dot"></i>You are here</span>
					</div>
					<div class="map" class:pic style:--w={W} style:--h={H}>
						<img class="region" src={brain.regionMap} alt="" onload={() => (pic = true)} onerror={() => (pic = false)} />
						{#each grid as line, y (y)}
							{#each line as zone, x (x)}
								{@const r = zone ? byZone.get(zone) : undefined}
								{#if r}
									<button class="cell" data-state={areaState(r)} class:sel={cur === r.id} title="{r.name}: {areaWords(r)}" tabindex="-1" onclick={() => (sel = r.id)}></button>
								{:else}
									<span class="cell" class:land={!!zone}></span>
								{/if}
							{/each}
						{/each}
						{#each offGrid as p (p.row.id)}
							<button
								class="pin"
								data-state={areaState(p.row)}
								class:sel={cur === p.row.id}
								style:left="{(p.x / W) * 100}%"
								style:top="{(p.y / H) * 100}%"
								title="{p.row.name}: {areaWords(p.row)}"
								tabindex="-1"
								onclick={() => (sel = p.row.id)}
							></button>
						{/each}
						{#each shinyAt as s (s.r.id)}
							<span class="star on-map" style:left="{(s.x / W) * 100}%" style:top="{(s.y / H) * 100}%">★</span>
						{/each}
						{#if youAt}
							<span class="you" style:left="{(youAt.x / W) * 100}%" style:top="{(youAt.y / H) * 100}%" title="You are here: {youAt.name}">
								<i aria-hidden="true"></i><b>YOU</b>
							</span>
						{/if}
					</div>
					<p class="muted hint">Squares are towns and routes; dots are caves, woods and the sea floor. Tap one for its encounter.</p>
				</section>

				<section class="panel areas">
					<h2>Areas <small class="label">{used} OF {rows.length} USED</small></h2>
					<ul>
						{#each rows as r (r.id)}
							<li>
								<button class:sel={cur === r.id} data-state={areaState(r)} onclick={() => (sel = r.id)}>
									<i class="cell" data-state={areaState(r)}></i>
									<span class="name">{r.name}</span>
									<span class="what">{r.caught ? `${r.speciesName}${r.nickname ? ` · ${r.nickname}` : ''}` : areaWords(r)}{#each r.shinies ?? [] as s (s.nickname)}<span class="shiny">{` · ★ ${s.speciesName}`}</span>{/each}</span>
								</button>
							</li>
						{/each}
					</ul>
				</section>
			</div>

			<aside>
				<section class="panel detail" aria-live="polite">
					{#if picked}
						<p class="label">{picked.name.toUpperCase()}</p>
						<div class="mon" data-state={areaState(picked)}>
							{#if picked.species}<img src={brain.dexSprite(picked.species)} alt="" width="64" height="64" />{:else}<span class="blank">?</span>{/if}
							<span>
								<b>{areaWords(picked)}</b>
								<small class="muted">
									{#if areaState(picked) === 'open'}Your first wild encounter here counts.{:else if areaState(picked) === 'away'}The area's encounter is used: nothing else may be caught here.{:else if picked.dead}In the Graveyard.{:else}Your encounter for this area.{/if}
								</small>
							</span>
						</div>
						{#each picked.shinies ?? [] as s (s.nickname)}
							<div class="mon shiny">
								<img src={brain.dexSprite(s.species)} alt="" width="48" height="48" />
								<span><b>★ {s.nickname}</b><small class="muted">A shiny {s.speciesName}: free under the shiny clause.</small></span>
							</div>
						{/each}
					{:else if here && cur === here.id}
						<p class="label">{here.name.toUpperCase()}</p>
						<p class="muted">You are here. No wild Pokémon here: nothing to catch.</p>
					{:else}
						<p class="muted">Tap an area on the map or in the list to see its encounter.</p>
					{/if}
				</section>

				<section class="panel graves">
					<h2>Graveyard <small class="label">{view.graves.length} FAINTED</small></h2>
					<Graveyard graves={view.graves} />
				</section>

				<section class="panel rules">
					<h2>The rules</h2>
					<ol>
						<li><b>Fainted is dead.</b> It leaves your party for good and goes to the Graveyard.</li>
						<li><b>One per area.</b> Only your first wild encounter in each area counts. If it flees, faints or you run, the area is used.</li>
						<li><b>Poké Balls first.</b> Encounters count once you have Poké Balls.</li>
						<li><b>Dupe clause.</b> A first encounter from an evolution family you already caught doesn't count; the next new one does.</li>
						<li><b>Shiny clause.</b> A shiny may always be caught and never uses an area.</li>
						<li><b>Nicknames.</b> Your game asks for one after every catch and gift.</li>
						<li><b>Party wiped?</b> Up to six living Pokémon come up from your PC. None left anywhere is game over: a new run on your side, in any mode.</li>
					</ol>
					<p class="muted">
						Free: gifts and special Pokémon (your starter, fossils, Castform, Beldum, the Wynaut egg, legendaries) use no area, but they need a name and can die.
						Invasions, live and link battles, and the Battle Tents and Frontier never kill.
					</p>
					<p class="muted">Beat the Champion and the rules end: your turf keeps counting ×1.6.</p>
				</section>
			</aside>
		</div>
	{:else if view === null}
		<p class="muted only">No Never Taxi run yet.</p>
	{/if}
</main>

<style>
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		justify-content: space-between;
		gap: 0.75rem 1.5rem;
		margin-bottom: 1.25rem;
	}
	.title p {
		margin: 0 0 0.3rem;
	}
	.state.on {
		color: var(--ok);
		border-color: color-mix(in srgb, var(--ok) 45%, transparent);
		background: color-mix(in srgb, var(--ok) 12%, var(--sunk));
	}
	.state.over {
		color: var(--alert);
	}
	.only {
		margin: 3rem 0;
		text-align: center;
	}

	.stats {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr));
		gap: 0.75rem;
		margin: 0 0 1.5rem;
	}
	.stats div {
		display: grid;
		align-content: start;
		gap: 0.2rem;
		padding: 0.75rem 1rem;
		border-radius: 12px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	dt {
		color: var(--muted);
		font-size: 0.75rem;
		text-transform: uppercase;
		letter-spacing: 0.06em;
	}
	dd {
		margin: 0;
		font-size: 1.6rem;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
	}
	dd small {
		color: var(--muted);
		font-size: 1rem;
		font-weight: 500;
	}
	dd.dead {
		color: var(--hp-low);
	}
	.stats > div > small {
		color: var(--muted);
		font-size: 0.8rem;
	}

	.body {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 22rem;
		gap: 1.5rem;
		align-items: start;
	}
	.left,
	aside {
		display: grid;
		gap: 1.25rem;
		min-width: 0;
	}
	.panel {
		display: grid;
		gap: 0.75rem;
		padding: 1rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	h2 small {
		margin-left: 0.4rem;
		font-weight: 400;
	}
	p {
		margin: 0;
	}
	.hint {
		font-size: 0.8rem;
	}

	/* The colours of an area's state: the map, the legend and the list. */
	[data-state='caught'] {
		--c: var(--ok);
	}
	[data-state='dead'] {
		--c: var(--hp-low);
	}
	[data-state='away'] {
		--c: #ff8a1c; /* amber: apart from caught green, fainted red, the gold star and pin */
	}
	[data-state='open'] {
		--c: transparent;
	}

	.map-wrap {
		display: grid;
		gap: 0.75rem;
		padding: 14px;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: 0.4rem 1rem;
		color: var(--text-2);
		font-size: 0.82rem;
	}
	.legend span {
		display: inline-flex;
		align-items: center;
		gap: 0.4rem;
	}
	.legend .cell,
	.areas .cell {
		width: 12px;
		height: 12px;
		aspect-ratio: auto;
		flex: none;
	}
	.map {
		position: relative;
		display: grid;
		grid-template-columns: repeat(var(--w), 1fr);
		gap: 2px;
	}
	.region {
		display: none;
	}
	.cell {
		position: relative; /* over the region map */
		display: block;
		aspect-ratio: 1;
		min-height: 0;
		padding: 0;
		border: 0;
		border-radius: 3px;
		background: var(--c, transparent);
		box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--c, var(--border-strong)) 70%, var(--text) 10%);
	}
	.cell[data-state='open'] {
		background: rgb(255 255 255 / 0.04);
		box-shadow: inset 0 0 0 1px rgb(255 255 255 / 0.28);
	}
	/* Got away: solid amber struck through by one dark slash, on cells, dots and swatches alike. */
	.cell[data-state='away'],
	.pin[data-state='away'] {
		background: linear-gradient(135deg, var(--c) 0 38%, #1a0e04 38% 62%, var(--c) 62%) padding-box;
	}
	span.cell {
		box-shadow: none;
		background: var(--sunk);
		opacity: 0.5;
	}
	span.cell.land {
		background: var(--nobody);
		opacity: 0.6;
	}
	button.cell,
	.pin {
		cursor: pointer;
		transition: transform var(--in), filter var(--in);
	}
	button.cell:hover,
	.pin:hover {
		transform: scale(1.15);
		filter: brightness(1.2);
		z-index: 2;
	}
	.cell.sel,
	.pin.sel {
		outline: 2px solid var(--text);
		outline-offset: 1px;
		z-index: 3;
	}
	.map.pic {
		gap: 0;
		border-radius: 6px;
		overflow: hidden;
	}
	.pic .region {
		display: block;
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		image-rendering: pixelated;
		filter: saturate(0.4) brightness(0.55);
		pointer-events: none;
	}
	.pic .cell {
		border: 1px solid transparent;
		border-radius: 2px;
		background-clip: padding-box;
	}
	.pic button.cell:not([data-state='open']):not([data-state='away']) {
		background: color-mix(in srgb, var(--c) 75%, transparent);
		background-clip: padding-box;
	}
	.pic span.cell {
		background: none;
	}
	.pin {
		position: absolute;
		width: max(9px, 2.4%);
		height: auto;
		min-height: 0;
		aspect-ratio: 1;
		padding: 0;
		translate: -50% -50%;
		border-radius: 50%;
		border: 2px solid var(--bg);
		background: var(--c);
		box-shadow: 0 0 0 1.5px color-mix(in srgb, var(--c) 60%, var(--text) 40%), 0 1px 4px rgb(0 0 0 / 0.7);
	}
	.pin[data-state='open'] {
		width: max(7px, 1.7%);
		border-color: transparent;
		background: rgb(0 0 0 / 0.35);
		box-shadow: inset 0 0 0 1.5px rgb(255 255 255 / 0.6);
	}
	.star {
		color: var(--gold);
		font-style: normal;
		text-shadow: 0 0 3px var(--bg);
	}
	.star.on-map {
		position: absolute;
		translate: -10% -90%;
		font-size: clamp(0.6rem, 1.2vw, 0.95rem);
		line-height: 1;
		pointer-events: none;
		z-index: 4;
	}

	/* You are here: a gold ring (the turf map's own pin colour) pulsing over your area. */
	.you {
		position: absolute;
		z-index: 5;
		translate: -50% -50%;
		display: grid;
		place-items: center;
		pointer-events: none;
	}
	.you i,
	.you-dot {
		width: 14px;
		height: 14px;
		border-radius: 50%;
		background: #facc15;
		box-shadow: 0 0 0 2px var(--bg), 0 2px 6px rgb(0 0 0 / 0.8);
	}
	.you-dot {
		width: 10px;
		height: 10px;
	}
	.you i::after {
		content: '';
		position: absolute;
		left: 50%;
		top: 50%;
		width: 14px;
		height: 14px;
		translate: -50% -50%;
		border-radius: 50%;
		border: 2px solid #facc15;
		animation: you-pulse 1.6s ease-out infinite;
	}
	.you b {
		position: absolute;
		top: calc(100% + 1px);
		padding: 0 4px;
		border-radius: 4px;
		background: rgb(0 0 0 / 0.75);
		color: #facc15;
		font-size: 9px;
		letter-spacing: 0.06em;
		line-height: 1.4;
	}
	@keyframes you-pulse {
		from {
			opacity: 0.9;
			scale: 1;
		}
		to {
			opacity: 0;
			scale: 2.6;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.you i::after {
			animation: none;
			opacity: 0.5;
			scale: 1.6;
		}
	}

	.areas ul {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(17rem, 1fr));
		gap: 0.3rem 0.75rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.areas li button {
		display: grid;
		grid-template-columns: 12px minmax(0, 10rem) minmax(0, 1fr);
		align-items: center;
		gap: 0.6rem;
		width: 100%;
		min-height: 0;
		padding: 0.4rem 0.55rem;
		border: 1px solid transparent;
		border-radius: 8px;
		background: none;
		box-shadow: none;
		color: var(--text);
		font: inherit;
		font-size: 0.88rem;
		text-align: left;
		cursor: pointer;
	}
	.areas li button:hover {
		background: var(--sunk);
	}
	.areas li button.sel {
		border-color: var(--border-strong);
		background: var(--sunk);
	}
	.areas .name {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.areas .what {
		color: var(--text-2);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.areas [data-state='open'] .what {
		color: var(--muted);
	}
	.shiny {
		color: var(--gold);
	}

	.detail .mon {
		display: grid;
		grid-template-columns: 64px minmax(0, 1fr);
		align-items: center;
		gap: 0.75rem;
	}
	.detail .mon > span {
		display: grid;
		gap: 0.2rem;
	}
	.detail .mon b {
		color: var(--c, var(--text));
	}
	.detail .mon[data-state='open'] b,
	.detail .mon[data-state='away'] b {
		color: var(--text);
	}
	.detail img {
		image-rendering: pixelated;
		border-radius: 10px;
		background: var(--sunk);
	}
	.detail .mon[data-state='dead'] img {
		filter: grayscale(1);
		opacity: 0.7;
	}
	.detail .shiny {
		grid-template-columns: 48px minmax(0, 1fr);
	}
	.detail .shiny b {
		color: var(--gold);
	}
	.blank {
		display: grid;
		place-items: center;
		width: 64px;
		height: 64px;
		border-radius: 10px;
		background: var(--sunk);
		color: var(--muted);
		font-size: 1.5rem;
	}
	.rules ol {
		display: grid;
		gap: 0.45rem;
		margin: 0;
		padding-left: 1.2rem;
		color: var(--text-2);
		font-size: 0.9rem;
	}
	.rules b {
		color: var(--text);
	}
	.rules p {
		font-size: 0.85rem;
	}

	/* One column: the map, then what you tapped, the Graveyard, the list, the rules. */
	@media (max-width: 1023px) {
		.body {
			grid-template-columns: minmax(0, 1fr);
			gap: 1rem;
		}
		.left,
		aside {
			display: contents;
		}
		.detail {
			order: 1;
		}
		.graves {
			order: 2;
		}
		.areas {
			order: 3;
		}
		.rules {
			order: 4;
		}
	}
	@media (max-width: 767px) {
		.stats {
			grid-template-columns: repeat(2, 1fr);
			gap: 0.5rem;
			margin-bottom: 1rem;
		}
		.stats div {
			padding: 0.6rem 0.75rem;
		}
		dd {
			font-size: 1.35rem;
		}
		.map-wrap {
			padding: 8px;
		}
		.map {
			gap: 1px;
		}
		/* You are here: a gold ring (the turf map's own pin colour) pulsing over your area. */
	.you {
		position: absolute;
		z-index: 5;
		translate: -50% -50%;
		display: grid;
		place-items: center;
		pointer-events: none;
	}
	.you i,
	.you-dot {
		width: 14px;
		height: 14px;
		border-radius: 50%;
		background: #facc15;
		box-shadow: 0 0 0 2px var(--bg), 0 2px 6px rgb(0 0 0 / 0.8);
	}
	.you-dot {
		width: 10px;
		height: 10px;
	}
	.you i::after {
		content: '';
		position: absolute;
		left: 50%;
		top: 50%;
		width: 14px;
		height: 14px;
		translate: -50% -50%;
		border-radius: 50%;
		border: 2px solid #facc15;
		animation: you-pulse 1.6s ease-out infinite;
	}
	.you b {
		position: absolute;
		top: calc(100% + 1px);
		padding: 0 4px;
		border-radius: 4px;
		background: rgb(0 0 0 / 0.75);
		color: #facc15;
		font-size: 9px;
		letter-spacing: 0.06em;
		line-height: 1.4;
	}
	@keyframes you-pulse {
		from {
			opacity: 0.9;
			scale: 1;
		}
		to {
			opacity: 0;
			scale: 2.6;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.you i::after {
			animation: none;
			opacity: 0.5;
			scale: 1.6;
		}
	}

	.areas ul {
			grid-template-columns: minmax(0, 1fr);
		}
		.areas li button {
			grid-template-columns: 12px minmax(0, 7.5rem) minmax(0, 1fr);
			white-space: normal;
		}
		.areas .what {
			white-space: normal;
		}
	}
</style>
