<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	// The Pibs' Pokédex: one for the server. Tabs Hoenn (default) and National, chips and a search,
	// jump links by fifty, a dense grid of sprite-only tiles (one label rule: caught, the sprite with the
	// first catcher's side; seen, its silhouette; unknown, the number; the number on hover or focus,
	// the name only in the card), the species card (a sticky panel on desktop, a bottom sheet on phones) and the
	// top first catchers. ?n=359 opens a card. A server-first catch (live) reads it all again.
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import type { DexCard, DexWho, Side } from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';
	import { gameName } from '#lib/names.ts';
	import { tierColour } from '#lib/score.ts';
	import Empty from '#lib/Empty.svelte';
	import { icons } from '#lib/icons.ts';
	import { cardNumber, filters, inTab, numberOf, race, ranges, shown, slotLine, stateOf, tileLabel, totals, when, type DexFilter, type DexTab } from '#lib/dex.ts';

	let data = $state<brain.Dex | null>(null);
	let error = $state('');
	let tab = $state<DexTab>('hoenn');
	let filter = $state<DexFilter>('all');
	let query = $state('');
	let card = $state<DexCard | null>(null);
	let now = $state(Date.now());
	let sheet: HTMLDialogElement | undefined = $state();
	const picked = $derived(Number(page.url.searchParams.get('n')) || 0);
	const phone = () => matchMedia('(max-width: 767px)').matches; // which card to open, not the page's height

	$effect(() => {
		void live.dexFirsts; // a server-first catch: read again
		brain.dex().then(
			(d) => ((data = d), (error = ''), (now = Date.now())),
			(e) => (error = e.message)
		);
	});
	$effect(() => {
		void live.dexFirsts;
		const n = picked;
		if (!n) {
			card = null;
			return;
		}
		brain.dexCard(n).then(
			(c) => {
				if (n !== picked) return;
				card = c;
				if (phone() && sheet && !sheet.open) sheet.showModal();
			},
			() => (card = null)
		);
	});

	const list = $derived(data ? inTab(data.species, tab) : []);
	const grid = $derived(list.filter((e) => shown(e, filter, query, tab)));
	const sum = $derived(totals(list));
	const sides = $derived(race(list));
	const tabs: { key: DexTab; label: string; count: number }[] = [
		{ key: 'hoenn', label: 'Hoenn', count: 202 },
		{ key: 'national', label: 'National', count: 386 }
	];
	const bothSides: Side[] = ['magma', 'aqua'];
	const sideWord: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };

	const open = (n: number) => goto(`/dex?n=${n}`, { replace: true, reset: false });
	const close = () => goto('/dex', { replace: true, reset: false });
	function arrows(e: KeyboardEvent) {
		if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
		tab = tab === 'hoenn' ? 'national' : 'hoenn';
		document.getElementById(`dex-tab-${tab}`)?.focus();
	}
</script>

<svelte:head><title>Pibs' Pokédex · PPPPv3</title></svelte:head>

{#snippet who(w: DexWho)}
	<a class="who" href="/trainer/{w.pib}" data-side={w.side}>{sideWord[w.side]} <span style:color={inkOf(w)}>{w.name}</span></a>
	<small class="muted">{when(w.at, now)}</small>
{/snippet}

{#snippet cardBody(c: DexCard)}
	{@const s = stateOf(c)}
	<div class="card-head">
		{#if s === 'missing'}
			<span class="ball big" aria-hidden="true"></span>
		{:else}
			<img class="pi" class:sil={s === 'seen'} src={brain.dexSprite(c.n)} width="128" height="128"
				alt={s === 'seen' ? `${c.name}, a silhouette: seen, not caught` : c.name} />
		{/if}
		<div>
			<span class="muted num nowrap">{cardNumber(c)}</span>
			<h2>{s === 'missing' ? '???' : c.name || `No. ${c.n}`}</h2>
			{#if s !== 'missing' && c.tier}
				<p><span class="tier" style:background={tierColour[c.tier]}>{c.tier}</span> <span class="muted">{c.points} points</span></p>
			{/if}
		</div>
	</div>
	{#if s === 'missing'}
		<p class="muted">No Pib has seen it yet.</p>
	{:else}
		<dl class="firsts">
			<dt class="label">First seen</dt>
			<dd>{#if c.firstSeen}{@render who(c.firstSeen)}{/if}</dd>
			<dt class="label">First caught</dt>
			<dd>{#if c.firstCaught}{@render who(c.firstCaught)}{:else}<span class="muted">Seen, never caught. Up for grabs.</span>{/if}</dd>
		</dl>
		<h3 class="label">Owners</h3>
		<div class="owners">
			{#each bothSides as sd (sd)}
				<div data-side={sd}>
					<b class="side-name">{sideWord[sd]} <span class="num">{c.owners[sd].length}</span></b>
					<p>
						{#each c.owners[sd] as o, i (o.pib)}<a href="/trainer/{o.pib}">{o.name}</a>{i < c.owners[sd].length - 1 ? ', ' : ''}{:else}<span class="muted">Nobody yet</span>{/each}
					</p>
				</div>
			{/each}
		</div>
		<h3 class="label">Where to find</h3>
		{#each c.where ?? [] as w (w.game)}
			<div class="game">
				<b>{gameName[w.game]}</b>
				{#if w.only}<span class="chip only">{gameName[w.game]} only</span>{/if}
				{#if w.slots.length}
					<ul class="slots">
						{#each w.slots as sl, i (i)}<li>{slotLine(sl)}</li>{/each}
					</ul>
				{:else}
					<p class="muted">Evolve / trade / event</p>
				{/if}
			</div>
		{:else}
			<p class="muted">No cartridge read yet.</p>
		{/each}
	{/if}
{/snippet}

<main>
	<header>
		<div class="title">
			<h1>Pibs' Pokédex</h1>
			<p class="muted num">Seen {sum.seen} · Caught {sum.caught} / {sum.of}</p>
		</div>
		<div class="race" aria-label="Species caught, by side">
			<span class="race-label muted">caught, by side</span>
			{#each bothSides as sd (sd)}
				<div data-side={sd}>
					<span class="side-name">{sideWord[sd]}</span>
					<span class="track"><span style:width="{sum.of ? (sides[sd] / sum.of) * 100 : 0}%"></span></span>
					<b class="num">{sides[sd]}</b>
				</div>
			{/each}
		</div>
	</header>

	<div class="controls">
		<div class="seg" role="tablist" aria-label="Pokédex">
			{#each tabs as t (t.key)}
				<button id="dex-tab-{t.key}" role="tab" aria-selected={tab === t.key} aria-controls="dex-panel" tabindex={tab === t.key ? 0 : -1}
					onclick={() => (tab = t.key)} onkeydown={arrows}>{t.label} <span class="num muted">{t.count}</span></button>
			{/each}
		</div>
		<div class="seg" role="group" aria-label="Show">
			{#each filters as f (f.key)}
				<button aria-pressed={filter === f.key} onclick={() => (filter = f.key)}>{f.label}</button>
			{/each}
		</div>
		<input type="search" placeholder="Name or number" aria-label="Search by name or number" bind:value={query} />
	</div>

	<div class="layout">
		<div id="dex-panel" role="tabpanel" aria-labelledby="dex-tab-{tab}">
			{#if error}
				<p class="down" role="alert">{error}</p>
			{:else if !data}
				<p class="muted">Loading the Pokédex…</p>
			{:else}
				<nav class="jumps" aria-label="Jump to numbers">
					{#each ranges(list.length) as r (r.from)}<a href="#dex-{r.from}">{r.label}</a>{/each}
				</nav>
				<ul class="grid">
					{#each grid as e (e.n)}
						{@const s = stateOf(e)}
						{@const no = numberOf(e, tab)}
						<li id={Number(no) % 50 === 1 ? `dex-${Number(no)}` : undefined}>
							<button class="tile {s}" class:on={picked === e.n} class:mine={e.mine === 'caught'} data-side={e.firstCaught?.side} data-n={no} aria-label={tileLabel(e, tab)} onclick={() => open(e.n)}>
								{#if s === 'missing'}
									<span class="no num" aria-hidden="true">{no}</span>
								{:else}
									<img class="pi" class:sil={s === 'seen'} src={brain.dexSprite(e.n)} alt="" width="64" height="64" loading="lazy" />
								{/if}
							</button>
						</li>
					{:else}
						<li class="none">
							<Empty icon={icons.dex} title="Nothing here" line="No Pokémon in this tab matches the filter or the search." label="Show all" onclick={() => ((filter = 'all'), (query = ''))} />
						</li>
					{/each}
				</ul>
			{/if}
		</div>

		<aside>
			<div class="win panel">
				{#if card}
					{@render cardBody(card)}
				{:else}
					<p class="muted">Pick a Pokémon to see who found it first.</p>
				{/if}
			</div>
			<div class="win leaders">
				<h2>Most first catches</h2>
				<ol>
					{#each data?.leaders ?? [] as l (l.pib)}
						<li data-side={l.side}><a href="/trainer/{l.pib}">{sideWord[l.side]} <span style:color={inkOf(l)}>{l.name}</span></a><b class="num">{l.firsts}</b></li>
					{:else}
						<li class="muted">No first catches yet.</li>
					{/each}
				</ol>
			</div>
		</aside>
	</div>

	<!-- Phones: the card as a bottom sheet. Esc and the backdrop close it; closing drops ?n. -->
	<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
	<dialog class="sheet" bind:this={sheet} aria-label="Species card" onclose={close} onclick={(e) => e.target === sheet && sheet.close()}>
		<button class="x" aria-label="Close" onclick={() => sheet?.close()}>×</button>
		{#if card}{@render cardBody(card)}{/if}
	</dialog>
</main>

<style>
	main {
		display: flex;
		flex-direction: column;
		gap: 1.25rem;
	}
	p,
	dl,
	dd {
		margin: 0;
	}
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		justify-content: space-between;
		gap: 1rem;
	}
	.title p {
		margin-top: 0.3rem;
		font-size: 0.9rem;
	}
	.race {
		display: grid;
		gap: 6px;
		min-width: min(320px, 100%);
	}
	.race div {
		display: grid;
		grid-template-columns: 4rem 1fr 2.5rem;
		align-items: center;
		gap: 0.6rem;
		font-size: 0.85rem;
	}
	.side-name {
		color: var(--accent-tint);
		font-weight: 700;
	}
	.track {
		height: 8px;
		border-radius: 999px;
		background: var(--sunk);
		overflow: hidden;
	}
	.track span {
		display: block;
		height: 100%;
		background: var(--accent);
		transition: width 300ms ease;
	}
	.race b {
		text-align: right;
	}
	.race-label {
		font-size: 0.8rem;
	}
	.nowrap {
		white-space: nowrap;
	}
	.controls {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: center;
	}
	input[type='search'] {
		box-sizing: border-box;
		min-height: 36px;
		flex: 1;
		min-width: 12rem;
		max-width: 20rem;
		padding: 0 0.8rem;
		border-radius: 9px;
		border: 1px solid var(--border);
		background: var(--sunk);
		color: var(--text);
		font: inherit;
		font-size: 0.875rem;
	}
	@media (pointer: coarse), (max-width: 767px) {
		input[type='search'] {
			min-height: 44px;
			font-size: 16px;
		}
	}
	.layout {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 340px;
		gap: 1.25rem;
		align-items: start;
	}
	.jumps {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem 0.75rem;
		margin-bottom: 0.75rem;
		font-size: 0.8rem;
	}
	.jumps a {
		color: var(--text-2);
	}
	.grid {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(54px, 1fr));
		gap: 6px;
	}
	.grid li {
		scroll-margin-top: 4.5rem;
	}
	.tile {
		position: relative;
		width: 100%;
		min-height: 0;
		aspect-ratio: 1;
		padding: 0;
		border-radius: 10px;
		background: var(--panel);
		border: 1px solid var(--border);
		display: grid;
		place-items: center;
	}
	.tile.on {
		border-color: var(--accent);
		box-shadow: 0 0 0 1px var(--accent);
	}
	.tile.mine {
		background: var(--raised);
	}
	.tile.caught::before {
		content: '';
		position: absolute;
		left: 0;
		top: 8px;
		bottom: 8px;
		width: 3px;
		border-radius: 0 2px 2px 0;
		background: var(--accent);
	}
	.tile img {
		width: 100%;
		max-width: 64px;
		height: auto;
	}
	/* The number shows on hover or focus; the name only in the card. */
	.tile:not(.missing):hover::after,
	.tile:not(.missing):focus-visible::after {
		content: attr(data-n);
		position: absolute;
		bottom: calc(100% + 4px);
		left: 50%;
		translate: -50% 0;
		z-index: 3;
		padding: 2px 6px;
		border-radius: 6px;
		background: var(--bg);
		border: 1px solid var(--border-strong);
		color: var(--text);
		font: 700 0.75rem var(--font-num);
		pointer-events: none;
	}
	.sil {
		filter: brightness(0);
		opacity: 0.55;
	}
	.ball {
		width: 40px;
		height: 40px;
		margin: 12px 0;
		border-radius: 50%;
		box-sizing: border-box;
		border: 2px solid var(--border-strong);
		background: linear-gradient(var(--raised) 0 46%, var(--border-strong) 46% 54%, var(--sunk) 54%);
	}
	.ball.big {
		width: 96px;
		height: 96px;
		margin: 16px;
	}
	.no {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.tier {
		display: inline-block;
		padding: 0 0.45rem;
		border-radius: 6px;
		color: var(--bg);
		font-weight: 700;
		font-size: 0.75rem;
	}
	.none {
		grid-column: 1 / -1;
	}
	aside {
		position: sticky;
		top: 64px;
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}
	.card-head {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		margin-bottom: 1rem;
	}
	.card-head img {
		width: 128px;
		height: 128px;
	}
	.card-head h2 {
		font-size: 1.3rem;
		margin: 0.15rem 0 0.35rem;
	}
	.firsts {
		display: grid;
		grid-template-columns: auto 1fr;
		gap: 0.5rem 0.75rem;
		align-items: baseline;
		margin-bottom: 1rem;
	}
	.who {
		color: var(--accent-tint);
		font-weight: 700;
		text-decoration: none;
	}
	h3 {
		margin: 1rem 0 0.5rem;
		font-weight: 400;
	}
	.owners {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.75rem;
		font-size: 0.85rem;
	}
	.owners p {
		margin-top: 0.25rem;
	}
	.game {
		margin-bottom: 0.75rem;
		font-size: 0.85rem;
	}
	.only {
		margin-left: 0.4rem;
		color: var(--gold);
	}
	.slots {
		margin: 0.35rem 0 0;
		padding: 0;
		list-style: none;
		max-height: 10rem;
		overflow-y: auto;
		color: var(--text-2);
	}
	.slots li {
		padding: 0.2rem 0;
		border-top: 1px solid var(--rule);
	}
	.leaders ol {
		margin: 0.75rem 0 0;
		padding: 0;
		list-style: none;
	}
	.leaders li {
		display: flex;
		justify-content: space-between;
		padding: 0.4rem 0;
		border-top: 1px solid var(--rule);
	}
	.leaders a {
		color: var(--accent-tint);
		font-weight: 700;
		text-decoration: none;
	}
	.sheet {
		display: none;
	}
	@media (max-width: 1023px) {
		.layout {
			grid-template-columns: minmax(0, 1fr);
		}
		aside {
			position: static;
		}
	}
	@media (max-width: 767px) {
		.grid {
			grid-template-columns: repeat(6, minmax(0, 1fr));
			gap: 4px;
		}
		.panel {
			display: none;
		}
		.sheet[open] {
			display: block;
			box-sizing: border-box;
			margin: auto 0 0;
			width: 100%;
			max-width: none;
			max-height: 85svh;
			max-height: 85dvh;
			overflow-y: auto;
			padding: 1.25rem 1rem 1.5rem;
			border: 0;
			border-top: 1px solid var(--border);
			border-radius: 16px 16px 0 0;
			background: var(--panel);
			color: var(--text);
			animation: rise var(--in);
		}
		.sheet::backdrop {
			background: var(--scrim);
		}
		.x {
			float: right;
			width: 40px;
			padding: 0;
			font-size: 1.4rem;
		}
	}
	@keyframes rise {
		from {
			transform: translateY(100%);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.sheet[open] {
			animation: none;
		}
	}
</style>
