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
	import { tierName } from '#lib/score.ts';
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

	// The card's frame: its tier's colours once seen; F and unseen ones keep the Pokédex red.
	const frame = (c: DexCard) => (stateOf(c) !== 'missing' && c.tier && c.tier !== 'F' ? `t-${c.tier}` : '');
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
	<a class="who" href="/trainer/{w.pib}" data-side={w.side}><span style:color={inkOf(w)}>{w.name}</span> <span class="team">{sideWord[w.side]}</span></a>
	<small class="muted">{when(w.at, now)}</small>
{/snippet}

{#snippet cardBody(c: DexCard)}
	{@const s = stateOf(c)}
	{@const tier = s !== 'missing' ? c.tier : ''}
	<div class="band">
		<span class="num band-no">{cardNumber(c)}</span>
		<h2>{s === 'missing' ? '???' : c.name || `No. ${c.n}`}</h2>
		{#if tier}<span class="tier-tag tier-{tier}" title="{tier} tier · {tierName[tier]}">{tier}</span>{/if}
	</div>
	<div class="card-head">
		<div class="pic">
			{#if s === 'missing'}
				<span class="ball big" aria-hidden="true"></span>
			{:else}
				<img class="pi" class:sil={s === 'seen'} src={brain.dexSprite(c.n)} width="128" height="128"
					alt={s === 'seen' ? `${c.name}, a silhouette: seen, not caught` : c.name} />
			{/if}
		</div>
		{#if tier}
			<dl class="facts">
				<dt class="label">Tier</dt>
				<dd><b class="tier-name t-{tier}">{tier} · {tierName[tier]}</b></dd>
				<dt class="label">Worth</dt>
				<dd><b class="num">{c.points}</b> <span class="muted">points</span></dd>
			</dl>
		{/if}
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
							<button class="tile {s} {s !== 'missing' && e.tier ? `tier-card tier-${e.tier}` : ''}" class:on={picked === e.n} class:mine={e.mine === 'caught'} data-n={no} aria-label={tileLabel(e, tab)} onclick={() => open(e.n)}>
								{#if s !== 'missing' && (e.tier === 'S+' || e.tier === 'M')}<i class="tier-ring" aria-hidden="true"></i>{/if}
								{#if e.firstCaught}<i class="flag" data-side={e.firstCaught.side} aria-hidden="true"></i>{/if}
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
			{#if card}
				<article class="panel dexcard {frame(card)}" aria-label="Species card">{@render cardBody(card)}</article>
			{:else}
				<div class="win panel"><p class="muted">Pick a Pokémon to see who found it first.</p></div>
			{/if}
			<div class="win leaders">
				<h2>Most first catches</h2>
				<ol>
					{#each data?.leaders ?? [] as l (l.pib)}
						<li data-side={l.side}><a href="/trainer/{l.pib}"><span style:color={inkOf(l)}>{l.name}</span> <span class="team">{sideWord[l.side]}</span></a><b class="num">{l.firsts}</b></li>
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
		{#if card}
			<article class="dexcard {frame(card)}">
				<button class="x" aria-label="Close" onclick={() => sheet?.close()}>×</button>
				{@render cardBody(card)}
			</article>
		{/if}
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
	.tile {
		--frame-bg: var(--panel);
	}
	/* Picked: an outline outside the tier frame, so the frame keeps its colours and glow. */
	.tile.on {
		outline: 2px solid var(--accent);
		outline-offset: 2px;
	}
	.tile.mine {
		--frame-bg: var(--raised);
		background: var(--raised);
	}
	/* Seen only: the frame faded with the silhouette; caught ones wear it in full. */
	.tile.seen.tier-card {
		filter: saturate(0.35);
		opacity: 0.8;
		box-shadow: none;
	}
	/* The turning frames (S+, M) stand still in the grid and turn only under the pointer or focus (the
	   picked one turns on its card): one tile repainting at a time, never the grid's. */
	.grid .tier-ring::before {
		animation-play-state: paused;
	}
	.grid .tier-card:is(:hover, :focus-visible) .tier-ring::before {
		animation-play-state: running;
	}
	/* The first catcher's side: a dot in the top-left corner, inside the frame, ringed so it reads on any tier. */
	.flag {
		position: absolute;
		top: 4px;
		left: 4px;
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--accent);
		box-shadow: 0 0 0 1.5px var(--frame-bg);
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
	/* The species card, after PPPPv2's DexCard: a Pokédex-red frame and band, in the tier's colours once
	   seen (E green, D blue, C violet; B silver, A gold, S phoenix, S+ obsidian with a turning gold flare,
	   M a turning rainbow). */
	.dexcard {
		--edge: #c8281e;
		--head-ink: #fff;
		position: relative;
		border: 3px solid transparent;
		border-radius: 14px;
		background:
			linear-gradient(var(--panel), var(--panel)) padding-box,
			var(--edge) border-box;
		overflow: hidden;
		padding: 0 1.1rem 1.1rem;
	}
	.dexcard.t-E {
		--edge: #4caf50;
	}
	.dexcard.t-D {
		--edge: #3d8bfd;
	}
	.dexcard.t-C {
		--edge: #9b5de5;
	}
	.dexcard.t-B {
		--edge: linear-gradient(135deg, #8a959e, #eef2f5 45%, #a7b1b9 60%, #e3e8ec);
		--head-ink: #1d1f1c;
	}
	.dexcard.t-A {
		--edge: linear-gradient(135deg, #b8860b, #f7d774 45%, #d9a520 60%, #fff0b3);
		--head-ink: #1d1f1c;
	}
	.dexcard.t-S {
		--edge: linear-gradient(135deg, #9e1c12, #e0452a 30%, #f7a531 55%, #ffe08a 75%, #c8281e);
		box-shadow: 0 0 22px -4px rgb(240 100 40 / 0.6);
	}
	/* S+ and M turn: a big conic square rotating behind the card (a transform: the compositor's work, not
	   a repaint a frame), the card's inside painted over it 3px in. */
	.dexcard:is(.t-S\+, .t-M) {
		isolation: isolate;
		border: 0;
		padding: 3px calc(1.1rem + 3px) calc(1.1rem + 3px);
		background: none;
	}
	.dexcard:is(.t-S\+, .t-M)::before,
	.dexcard:is(.t-S\+, .t-M)::after {
		content: '';
		position: absolute;
		z-index: -1;
	}
	.dexcard:is(.t-S\+, .t-M)::before {
		z-index: -2;
		left: 50%;
		top: 50%;
		width: 300%; /* covers the corners of a card up to ~2.8 times as tall as wide (the phone sheet) */
		aspect-ratio: 1;
		translate: -50% -50%;
		background: var(--turn);
		animation: dex-spin 4s linear infinite;
	}
	.dexcard:is(.t-S\+, .t-M)::after {
		inset: 3px;
		border-radius: 11px;
		background: var(--panel);
	}
	.dexcard:is(.t-S\+, .t-M) .band {
		margin: 0 -1.1rem 1rem;
		border-radius: 11px 11px 0 0;
	}
	.dexcard.t-S\+ {
		--turn: conic-gradient(#3a0f5c, #9d4edd 14%, #ffd166 27%, #fff6d5 33%, #ffd166 39%, #9d4edd 52%, #3a0f5c 64%, #c77dff 82%, #3a0f5c);
		--head-ink: #ffd166;
		--band: linear-gradient(135deg, #1a0826, #4a1673); /* the flare turns round the frame, not under the name */
		box-shadow: 0 0 22px -4px rgb(123 44 191 / 0.7);
	}
	.dexcard.t-M {
		--turn: var(--turn-m);
		--head-ink: #1d1f1c;
		--band: linear-gradient(90deg, #ff9ccc, #ffe39c, #9cffc8, #9ce4ff, #cbb0ff);
		box-shadow: 0 0 22px -4px rgb(181 140 255 / 0.6);
	}
	@keyframes dex-spin {
		to {
			rotate: 360deg;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.dexcard::before {
			animation: none !important;
		}
	}
	.band {
		display: flex;
		align-items: baseline;
		gap: 0.6rem;
		margin: 0 -1.1rem 1rem;
		padding: 0.55rem 1.1rem;
		background: var(--band, var(--edge));
		color: var(--head-ink);
	}
	.band h2 {
		margin: 0;
		font-size: 1.15rem;
		color: inherit;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.band-no {
		font-size: 0.8rem;
		opacity: 0.85;
		white-space: nowrap;
	}
	.card-head {
		display: flex;
		align-items: center;
		gap: 1rem;
		margin-bottom: 1rem;
	}
	.pic {
		position: relative;
		flex: none;
		width: 128px;
		height: 128px;
		display: grid;
		place-items: center;
		border-radius: 10px;
		background: color-mix(in srgb, var(--text) 5%, transparent);
	}
	.pic img {
		width: 128px;
		height: 128px;
	}
	/* The tier letter is set in the band, after the name: on the frame, never over the picture. */
	.band .tier-tag {
		flex: none;
		align-self: center;
		margin-left: auto;
	}
	.facts {
		display: grid;
		grid-template-columns: auto 1fr;
		gap: 0.4rem 0.75rem;
		align-items: baseline;
		font-size: 0.9rem;
	}
	.tier-name.t-S {
		color: #f07a3c;
	}
	.tier-name.t-S\+ {
		color: #c38bff;
	}
	.tier-name.t-A {
		color: #e7b84a;
	}
	.tier-name.t-B {
		color: #c9d1d8;
	}
	.tier-name.t-C {
		color: #b78cf0;
	}
	.tier-name.t-D {
		color: #7fb0ff;
	}
	.tier-name.t-E {
		color: #78c97b;
	}
	.tier-name.t-M {
		background: linear-gradient(90deg, #ff6fb5, #e0a923, #2fbf71, #3aa7e0, #9b6ad6);
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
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
	.team {
		font-size: 0.8em;
		font-weight: 600;
		opacity: 0.75;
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
			padding: 0;
			border: 0;
			border-radius: 16px 16px 0 0;
			background: transparent;
			color: var(--text);
			animation: rise var(--in);
		}
		.sheet::backdrop {
			background: var(--scrim);
		}
		/* On a phone the card is the sheet: square at the bottom, the close button on its band. */
		.sheet .band {
			padding-right: 3rem; /* the tier letter clear of the × */
		}
		.sheet .dexcard {
			border-radius: 16px 16px 0 0;
			border-bottom: 0;
			padding-bottom: 1.5rem;
		}
		.x {
			position: absolute;
			top: 0.2rem;
			right: 0.4rem;
			z-index: 1;
			width: 40px;
			min-height: 40px;
			padding: 0;
			border: 0;
			background: none;
			color: var(--head-ink);
			font-size: 1.5rem;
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
