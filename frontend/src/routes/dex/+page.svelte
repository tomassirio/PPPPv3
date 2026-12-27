<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	// The Pibs' Pokédex: one for the server. Tabs Hoenn (default) and National, chips and a search,
	// jump links by fifty, a dense grid of sprite-only tiles, the Pokédex device panel on desktop
	// (with Entry | Top Hunters tabs, auto-selecting the first species so it's never empty) and a
	// bottom sheet on phones/tablets. ?n=359 opens a card. A server-first catch (live) reads it all again.
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import type { DexCard, DexWho, Game, Side } from '#lib/api.ts';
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
	let myGame = $state<Game | null>(null);
	let whereIdx = $state(0);
	let whereDir = $state<1 | -1>(1);
	let panelTab = $state<'entry' | 'hunters'>('entry');
	let now = $state(Date.now());
	let sheet: HTMLDialogElement | undefined = $state();
	const picked = $derived(Number(page.url.searchParams.get('n')) || 0);
	const sheetMode = () => matchMedia('(max-width: 1023px) and (min-height: 501px)').matches;

	brain.run().then((r) => (myGame = r?.game ?? null), () => {});

	function orderWhere<T extends { game: Game }>(list: T[] | null | undefined, mine: Game | null): T[] {
		if (!list?.length) return [];
		if (!mine) return list;
		const hit = list.find((w) => w.game === mine);
		return hit ? [hit, ...list.filter((w) => w.game !== mine)] : list;
	}

	function stepWhere(delta: 1 | -1, len: number) {
		if (len <= 1) return;
		whereDir = delta;
		whereIdx = (whereIdx + delta + len) % len;
	}

	function pickWhere(i: number) {
		whereDir = i >= whereIdx ? 1 : -1;
		whereIdx = i;
	}

	const list = $derived(data ? inTab(data.species, tab) : []);
	const grid = $derived(list.filter((e) => shown(e, filter, query, tab)));
	const sum = $derived(totals(list));
	const sides = $derived(race(list));
	const seenPct = $derived(sum.of ? (sum.seen / sum.of) * 100 : 0);
	const caughtPct = $derived(sum.of ? (sum.caught / sum.of) * 100 : 0);

	// Never show an empty Pokédex screen: default to the first caught/available species in view.
	const defaultN = $derived(grid.find((e) => stateOf(e) === 'caught')?.n ?? grid[0]?.n ?? list[0]?.n ?? 0);
	const inspected = $derived(picked || defaultN);

	$effect(() => {
		void live.dexFirsts; // a server-first catch: read again
		brain.dex().then(
			(d) => ((data = d), (error = ''), (now = Date.now())),
			(e) => (error = e.message)
		);
	});
	$effect(() => {
		void live.dexFirsts;
		const n = inspected;
		const explicit = picked;
		if (!n) {
			card = null;
			return;
		}
		brain.dexCard(n).then(
			(c) => {
				if (n !== inspected) return;
				card = c;
				whereIdx = 0;
				whereDir = 1;
				if (explicit && sheetMode() && sheet && !sheet.open) sheet.showModal();
			},
			() => {
				if (n === inspected) card = null;
			}
		);
	});

	const tabs: { key: DexTab; label: string; count: number }[] = [
		{ key: 'hoenn', label: 'Hoenn', count: 202 },
		{ key: 'national', label: 'National', count: 386 }
	];
	const bothSides: Side[] = ['magma', 'aqua'];
	const sideWord: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };

	// The card's frame: its tier's colours once seen; F and unseen ones keep the Pokédex red.
	const frame = (c: DexCard) => (stateOf(c) !== 'missing' && c.tier && c.tier !== 'F' ? `t-${c.tier}` : '');
	function open(n: number) {
		panelTab = 'entry';
		goto(`/dex?n=${n}`, { replace: true, reset: false });
	}
	const close = () => goto('/dex', { replace: true, reset: false });
	function jumpTo(from: number) {
		const el = document.getElementById(`dex-${from}`);
		el?.scrollIntoView({
			behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth',
			block: 'start'
		});
	}
	function arrows(e: KeyboardEvent) {
		if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
		tab = tab === 'hoenn' ? 'national' : 'hoenn';
		document.getElementById(`dex-tab-${tab}`)?.focus();
	}
</script>

<svelte:head><title>Pibs' Pokédex · PPPPv3</title></svelte:head>

{#snippet who(w: DexWho)}
	<a class="who" href="/trainer/{w.pib}" data-side={w.side}>
		<span style:color={inkOf(w)}>{w.name}</span>
		<span class="team">{sideWord[w.side]}</span>
	</a>
	<small class="muted">{when(w.at, now)}</small>
{/snippet}

{#snippet cardBody(c: DexCard)}
	{@const s = stateOf(c)}
	{@const tier = s !== 'missing' ? c.tier : ''}
	{@const totalOwners = c.owners.magma.length + c.owners.aqua.length}
	{@const magmaShare = totalOwners ? (c.owners.magma.length / totalOwners) * 100 : 50}
	<div class="band">
		<span class="band-no">{cardNumber(c)}</span>
		<h2>{s === 'missing' ? '???' : c.name || `No. ${c.n}`}</h2>
		{#if tier}<span class="tier-tag tier-{tier}" title="{tier} tier · {tierName[tier]}">{tier}</span>{/if}
	</div>
	<div class="card-scroll">
		<div class="stage" class:is-missing={s === 'missing'} class:is-seen={s === 'seen'}>
			<div class="stage-glow" aria-hidden="true"></div>
			{#if s === 'missing'}
				<span class="ball big" aria-hidden="true"></span>
				<span class="stage-q" aria-hidden="true">?</span>
			{:else}
				<img
					class="pi stage-sprite"
					class:sil={s === 'seen'}
					src={brain.dexSprite(c.n)}
					width="128"
					height="128"
					alt={s === 'seen' ? `${c.name}, a silhouette: seen, not caught` : c.name}
				/>
			{/if}
			{#if tier}
				<div class="stage-meta">
					<span class="tier-pill t-{tier}">{tier} · {tierName[tier]}</span>
					<span class="pts-pill"><b class="num">{c.points}</b> pts</span>
				</div>
			{/if}
		</div>

		{#if s === 'missing'}
			<p class="muted missing-note">No Pib has spotted this species yet. Be the first to log it in Hoenn.</p>
		{:else}
			<dl class="firsts">
				<div class="first-row">
					<dt class="label">First caught</dt>
					<dd>
						{#if c.firstCaught}{@render who(c.firstCaught)}{:else}<span class="muted">Seen, never caught · up for grabs</span>{/if}
					</dd>
				</div>
				<div class="first-row">
					<dt class="label">First seen</dt>
					<dd>{#if c.firstSeen}{@render who(c.firstSeen)}{:else}<span class="muted">—</span>{/if}</dd>
				</div>
			</dl>

			<section class="split-box" aria-label="Faction catch split">
				<div class="split-head">
					<h3 class="label">Faction Split</h3>
					<span class="num split-counts">
						<span class="m-ink">{c.owners.magma.length}</span>
						<span class="muted">/</span>
						<span class="a-ink">{c.owners.aqua.length}</span>
					</span>
				</div>
				{#if totalOwners > 0}
					<div class="split-bar" aria-hidden="true">
						<span class="split-m" style:width="{magmaShare}%"></span>
						<span class="split-a" style:width="{100 - magmaShare}%"></span>
					</div>
				{/if}
				<div class="owners">
					{#each bothSides as sd (sd)}
						<div class="owner-col" data-side={sd}>
							<b class="side-name">{sideWord[sd]} <span class="num">{c.owners[sd].length}</span></b>
							<p>
								{#each c.owners[sd] as o, i (o.pib)}<a href="/trainer/{o.pib}">{o.name}</a>{i < c.owners[sd].length - 1 ? ', ' : ''}{:else}<span class="muted">None</span>{/each}
							</p>
						</div>
					{/each}
				</div>
			</section>

			{@const whereList = orderWhere(c.where, myGame)}
			{@const safeIdx = whereList.length ? Math.min(whereIdx, whereList.length - 1) : 0}
			{@const current = whereList[safeIdx]}
			<section class="where-box" aria-label="Where to find">
				<h3 class="label">Where to find</h3>
				{#if current}
					<div class="where-viewport">
						{#key `${c.n}-${current.game}`}
							<div class="game" data-game={current.game} data-dir={whereDir} class:mine={current.game === myGame}>
								<div class="game-head">
									<img class="cart-sprite" src="/cartridges/{current.game}.png" alt="{gameName[current.game]} cartridge" width="28" height="28" />
									<div class="game-title">
										<b>{gameName[current.game]}</b>
										{#if current.game === myGame}<span class="mine-tag">Your game</span>{/if}
									</div>
									{#if current.only}<span class="chip only">{gameName[current.game]} only</span>{/if}
								</div>
								{#if current.slots.length}
									<ul class="slots">
										{#each current.slots as sl, i (i)}<li>{slotLine(sl)}</li>{/each}
									</ul>
								{:else}
									<p class="muted evolve-note">Evolve / trade / event</p>
								{/if}
							</div>
						{/key}
					</div>
					{#if whereList.length > 1}
						<div class="carousel-nav" aria-label="Switch game">
							<button type="button" class="nav-arrow" aria-label="Previous game" onclick={() => stepWhere(-1, whereList.length)}>
								<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M10 3.5 5.5 8 10 12.5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
							</button>
							<div class="carousel-dots" role="tablist" aria-label="Games">
								{#each whereList as w, i (w.game)}
									<button
										type="button"
										role="tab"
										class="dot"
										data-game={w.game}
										aria-selected={i === safeIdx}
										aria-label={gameName[w.game]}
										title={gameName[w.game]}
										onclick={() => pickWhere(i)}
									></button>
								{/each}
							</div>
							<button type="button" class="nav-arrow" aria-label="Next game" onclick={() => stepWhere(1, whereList.length)}>
								<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M6 3.5 10.5 8 6 12.5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
							</button>
						</div>
					{/if}
				{:else}
					<p class="muted">No cartridge read yet.</p>
				{/if}
			</section>
		{/if}
	</div>
{/snippet}

{#snippet huntersList()}
	<ol class="hunters-list">
		{#each data?.leaders ?? [] as l, i (l.pib)}
			<li data-side={l.side}>
				<span class="rank num" class:top1={i === 0} class:top2={i === 1} class:top3={i === 2}>{i + 1}</span>
				<a href="/trainer/{l.pib}">
					<span style:color={inkOf(l)}>{l.name}</span>
					<span class="team">{sideWord[l.side]}</span>
				</a>
				<b class="num firsts-count">{l.firsts}</b>
			</li>
		{:else}
			<li class="muted empty-row">No first catches yet.</li>
		{/each}
	</ol>
{/snippet}

<main>
	<header class="dex-top poster-head">
		<svg class="dex-mark" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
			<circle cx="12" cy="12" r="9" /><path d="M3 12h6.5M14.5 12H21" /><circle cx="12" cy="12" r="2.5" />
		</svg>
		<div class="top-row">
			<div class="title-block">
				<div class="dex-brand">
					<span class="dex-lens" aria-hidden="true"></span>
					<span class="dex-leds" aria-hidden="true"><i class="r"></i><i class="y"></i><i class="g"></i></span>
					<h1 class="poster-title">Dex</h1>
				</div>
				<p class="tally" aria-hidden="true"><b>{sum.caught}</b><span>of {sum.of} caught</span></p>
				<div class="progress-meter" aria-label="Pokédex progress: {sum.caught} caught, {sum.seen} seen of {sum.of}">
					<div class="meter-track" aria-hidden="true">
						<span class="meter-seen" style:width="{seenPct}%"></span>
						<span class="meter-caught" style:width="{caughtPct}%"></span>
					</div>
					<span class="meter-text num">
						<span class="muted">{sum.seen} seen</span>
					</span>
				</div>
			</div>

			<div class="race" aria-label="Species caught, by side">
				{#each bothSides as sd (sd)}
					<div class="race-row" data-side={sd}>
						<span class="side-name">{sideWord[sd]}</span>
						<span class="track"><span style:width="{sum.of ? (sides[sd] / sum.of) * 100 : 0}%"></span></span>
						<b class="num">{sides[sd]}</b>
					</div>
				{/each}
			</div>
		</div>

		<div class="controls">
			<div class="seg dex-seg" role="tablist" aria-label="Pokédex">
				{#each tabs as t (t.key)}
					<button
						id="dex-tab-{t.key}"
						role="tab"
						aria-selected={tab === t.key}
						aria-controls="dex-panel"
						tabindex={tab === t.key ? 0 : -1}
						onclick={() => (tab = t.key)}
						onkeydown={arrows}
					>
						{t.label} <span class="num muted">{t.count}</span>
					</button>
				{/each}
			</div>
			<div class="seg filter-seg" role="group" aria-label="Show">
				{#each filters as f (f.key)}
					<button aria-pressed={filter === f.key} onclick={() => (filter = f.key)}>{f.label}</button>
				{/each}
			</div>
			<input type="search" placeholder="Search name or #…" aria-label="Search by name or number" bind:value={query} />
		</div>
	</header>

	<div class="layout">
		<div id="dex-panel" class="framed edge grid-pane" role="tabpanel" aria-labelledby="dex-tab-{tab}">
			{#if error}
				<p class="down pane-msg" role="alert">{error}</p>
			{:else if !data}
				<p class="muted pane-msg">Loading the Pokédex…</p>
			{:else}
				{#if filter === 'all' && !query.trim()}
					<nav class="jumps" aria-label="Jump to numbers">
						{#each ranges(list.length) as r (r.from)}
							<button type="button" class="jump-btn num" onclick={() => jumpTo(r.from)}>{r.label}</button>
						{/each}
					</nav>
				{/if}
				<div class="grid-scroll">
					<ul class="grid">
						{#each grid as e (e.n)}
							{@const s = stateOf(e)}
							{@const no = numberOf(e, tab)}
							{@const tip = s !== 'missing' ? `#${no}${e.name ? ` ${e.name}` : ''}` : `#${no}`}
							<li id={Number(no) % 50 === 1 ? `dex-${Number(no)}` : undefined}>
								<button
									class="tile {s} {s !== 'missing' && e.tier ? `tier-card tier-${e.tier}` : ''}"
									class:on={inspected === e.n}
									class:mine={e.mine === 'caught'}
									data-n={tip}
									aria-label={tileLabel(e, tab)}
									onclick={() => open(e.n)}
								>
									{#if s !== 'missing' && (e.tier === 'S+' || e.tier === 'M')}<i class="tier-ring" aria-hidden="true"></i>{/if}
									{#if s === 'missing'}
										<span class="q-mark" aria-hidden="true">?</span>
										<span class="no num" aria-hidden="true">{no}</span>
									{:else}
										<img class="pi" class:sil={s === 'seen'} src={brain.dexSprite(e.n)} alt="" width="64" height="64" loading="lazy" />
										<span class="tag num" data-side={e.firstCaught?.side} aria-hidden="true">{no}</span>
									{/if}
								</button>
							</li>
						{:else}
							<li class="none">
								<Empty
									icon={icons.dex}
									title="Nothing here"
									line="No Pokémon in this tab matches the filter or the search."
									label="Show all"
									onclick={() => ((filter = 'all'), (query = ''))}
								/>
							</li>
						{/each}
					</ul>
				</div>
			{/if}
		</div>

		<aside class="device-pane" aria-label="Pokédex inspector">
			<div class="device-tabs seg" role="tablist" aria-label="Inspector view">
				<button role="tab" aria-selected={panelTab === 'entry'} onclick={() => (panelTab = 'entry')}>Entry</button>
				<button role="tab" aria-selected={panelTab === 'hunters'} onclick={() => (panelTab = 'hunters')}>Top Hunters</button>
			</div>

			{#if panelTab === 'entry'}
				{#if card}
					<article class="framed edge panel dexcard {frame(card)}" aria-label="Species card">{@render cardBody(card)}</article>
				{:else}
					<div class="win panel loading-card"><p class="muted">Scanning species…</p></div>
				{/if}
			{:else}
				<div class="win leaders-panel">
					<div class="leaders-head">
						<h2>Most first catches</h2>
						<span class="label">SERVER FIRSTS</span>
					</div>
					<div class="leaders-scroll">
						{@render huntersList()}
					</div>
				</div>
			{/if}

			<!-- Mobile/tablet fallback: Top Hunters shown below the grid when desktop device panel is hidden -->
			<div class="win leaders-mobile">
				<h2>Most first catches</h2>
				{@render huntersList()}
			</div>
		</aside>
	</div>

	<!-- Phones & tablets: the card as a bottom sheet. Esc and the backdrop close it; closing drops ?n. -->
	<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
	<dialog class="sheet" bind:this={sheet} aria-label="Species card" onclose={close} onclick={(e) => e.target === sheet && sheet.close()}>
		{#if card}
			<article class="framed edge dexcard {frame(card)}">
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
		gap: 0.75rem;
		max-width: 1360px;
	}
	@media (min-width: 1024px) {
		main {
			height: calc(100dvh - 48px);
			overflow: hidden;
			padding: 1rem 1.5rem;
			gap: 0.75rem;
		}
	}
	p,
	dl,
	dd {
		margin: 0;
	}

	/* Distinctive Gen 3 Pokédex Scanner Bezel */
	.dex-top {
		position: relative;
		overflow: hidden;
		flex: none;
		display: flex;
		flex-direction: column;
		gap: 0.6rem;
		padding: 0.78rem 1rem 0.72rem;
		border-radius: 14px;
		border: 1px solid color-mix(in srgb, #e04248 34%, var(--border));
		background:
			radial-gradient(ellipse 52% 140% at 4% 0%, rgb(224 66 72 / 0.2), transparent 65%),
			radial-gradient(ellipse 35% 110% at 22% 0%, rgb(56 182 255 / 0.1), transparent 60%),
			var(--panel);
	}
	.dex-top::before {
		content: '';
		position: absolute;
		inset: 0 0 auto 0;
		height: 3px;
		background: linear-gradient(90deg, #e04248 0%, #f59e0b 48%, #38b6ff 100%);
		pointer-events: none;
	}
	.dex-top > :not(.dex-mark) {
		position: relative;
		z-index: 1;
	}
	.dex-mark {
		position: absolute;
		right: 6px;
		top: 2px;
		width: 96px;
		height: 96px;
		color: #e04248;
		opacity: 0.08;
		pointer-events: none;
		transform: rotate(14deg);
	}
	.dex-brand {
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
	}
	.dex-lens {
		width: 22px;
		height: 22px;
		flex: none;
		border-radius: 50%;
		background: radial-gradient(circle at 32% 30%, #d8f6ff 0%, #38b6ff 42%, #0d5e96 100%);
		border: 2px solid color-mix(in srgb, #fff 82%, var(--border));
		box-shadow: 0 0 10px rgb(56 182 255 / 0.55);
	}
	.dex-leds {
		display: inline-flex;
		align-items: center;
		gap: 3px;
		align-self: flex-start;
		margin-top: 2px;
	}
	.dex-leds i {
		width: 6px;
		height: 6px;
		border-radius: 50%;
		box-shadow: 0 0 4px currentColor;
	}
	.dex-leds .r {
		background: #ef4444;
		color: #ef4444;
	}
	.dex-leds .y {
		background: #facc15;
		color: #facc15;
	}
	.dex-leds .g {
		background: #4ade80;
		color: #4ade80;
	}
	.top-row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem 1.25rem;
	}
	.title-block {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem 1rem;
	}
	.title-block h1 {
		font-size: clamp(1.25rem, 2vw, 1.55rem);
		line-height: 1.1;
	}
	.progress-meter {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		padding: 0.25rem 0.65rem;
		border-radius: 999px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.meter-track {
		position: relative;
		width: 84px;
		height: 7px;
		border-radius: 999px;
		background: color-mix(in srgb, var(--border) 60%, var(--bg));
		overflow: hidden;
	}
	.meter-seen {
		position: absolute;
		inset: 0 auto 0 0;
		background: color-mix(in srgb, var(--accent) 32%, var(--muted));
		transition: width 300ms ease;
	}
	.meter-caught {
		position: absolute;
		inset: 0 auto 0 0;
		background: var(--accent);
		transition: width 300ms ease;
	}
	.meter-text {
		font-size: 0.78rem;
		font-weight: 600;
		white-space: nowrap;
	}

	.race {
		box-sizing: border-box;
		display: flex;
		align-items: center;
		gap: 0.9rem;
		padding: 0.28rem 0.75rem;
		border-radius: 999px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.race-row {
		display: grid;
		grid-template-columns: auto 72px auto;
		align-items: center;
		gap: 0.45rem;
		font-size: 0.78rem;
	}
	.side-name {
		color: var(--accent-tint);
		font-weight: 700;
	}
	.track {
		height: 6px;
		border-radius: 999px;
		background: color-mix(in srgb, var(--border) 60%, var(--bg));
		overflow: hidden;
	}
	.track span {
		display: block;
		height: 100%;
		background: var(--accent);
		transition: width 300ms ease;
	}
	.race b {
		min-width: 1.6rem;
		text-align: right;
	}

	.controls {
		display: flex;
		flex-wrap: wrap;
		gap: 0.55rem;
		align-items: center;
	}
	input[type='search'] {
		box-sizing: border-box;
		min-height: 36px;
		flex: 1;
		min-width: 11rem;
		max-width: 18rem;
		margin-left: auto;
		padding: 0 0.8rem;
		border-radius: 9px;
		border: 1px solid var(--border);
		background: var(--sunk);
		color: var(--text);
		font: inherit;
		font-size: 0.85rem;
	}
	@media (pointer: coarse), (max-width: 767px) {
		input[type='search'] {
			min-height: 44px;
			max-width: none;
			margin-left: 0;
			font-size: 16px;
		}
	}

	/* Main 2-column workspace */
	.layout {
		flex: 1;
		min-height: 0;
		display: grid;
		grid-template-columns: minmax(0, 1fr) 360px;
		gap: 1rem;
	}

	/* Left: Sprite Grid container */
	.grid-pane {
		height: 100%;
		min-height: 0;
		display: flex;
		flex-direction: column;
		border-radius: 14px;
		background: color-mix(in srgb, var(--sunk) 70%, var(--panel));
		border: 1px solid var(--border);
		overflow: hidden;
	}
	.pane-msg {
		padding: 1.5rem;
	}
	.jumps {
		flex: none;
		display: flex;
		flex-wrap: wrap;
		gap: 0.3rem;
		padding: 0.5rem 0.7rem;
		background: var(--panel);
		border-bottom: 1px solid var(--rule);
	}
	.jump-btn {
		min-height: 24px;
		padding: 0 0.5rem;
		border-radius: 6px;
		border: 1px solid transparent;
		background: var(--sunk);
		color: var(--text-2);
		font-size: 0.72rem;
		font-weight: 600;
	}
	.jump-btn:hover {
		color: var(--text);
		border-color: var(--border-strong);
		background: var(--raised);
	}
	.grid-scroll {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding: 0.65rem 0.7rem 0.85rem;
		scrollbar-width: thin;
		scrollbar-color: var(--border-strong) transparent;
	}
	.grid {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(58px, 1fr));
		gap: 7px;
	}
	.grid li {
		scroll-margin-top: 0.65rem;
	}

	/* Tactile, alive sprite tiles */
	.tile {
		--frame-bg: var(--panel);
		position: relative;
		width: 100%;
		min-height: 0;
		aspect-ratio: 1;
		padding: 0;
		border-radius: 11px;
		background: linear-gradient(160deg, color-mix(in srgb, var(--raised) 55%, var(--panel)), var(--sunk));
		border: 1px solid var(--border);
		display: grid;
		place-items: center;
		transition: transform 130ms cubic-bezier(0.22, 1, 0.36, 1), box-shadow 130ms ease, border-color 130ms ease, background 130ms ease;
	}
	.tile:hover {
		transform: translateY(-2px) scale(1.045);
		z-index: 2;
		border-color: var(--border-strong);
		box-shadow: 0 6px 16px -6px rgb(0 0 0 / 0.65);
	}
	/* Caught: vibrant sprite + subtle recessed sheen */
	.tile.caught {
		--frame-bg: color-mix(in srgb, var(--panel) 85%, var(--raised));
		box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.04);
	}
	.tile.caught img {
		filter: drop-shadow(0 2px 3px rgb(0 0 0 / 0.45));
	}
	.tile.mine {
		--frame-bg: var(--raised);
		background: linear-gradient(160deg, color-mix(in srgb, var(--accent) 10%, var(--raised)), var(--panel));
	}
	/* Seen only: clearly muted silhouette */
	.tile.seen {
		--frame-bg: var(--sunk);
		background: var(--sunk);
		border-style: dashed;
		border-color: color-mix(in srgb, var(--border-strong) 70%, transparent);
	}
	.tile.seen.tier-card {
		filter: saturate(0.25);
		opacity: 0.72;
		box-shadow: none;
	}
	/* Missing: dark recessed slot with subtle ? watermark */
	.tile.missing {
		background: color-mix(in srgb, var(--bg) 55%, var(--sunk));
		border-color: color-mix(in srgb, var(--border) 60%, transparent);
		box-shadow: inset 0 2px 6px rgb(0 0 0 / 0.25);
	}
	.tile.missing:hover {
		border-color: var(--border-strong);
		background: var(--sunk);
	}
	.q-mark {
		position: absolute;
		font-family: var(--font-pixel);
		font-size: 1.35rem;
		color: color-mix(in srgb, var(--muted) 16%, transparent);
		line-height: 1;
		pointer-events: none;
	}
	.no {
		position: relative;
		font-size: 0.72rem;
		color: color-mix(in srgb, var(--muted) 72%, transparent);
	}

	/* Selected tile: crisp glowing ring */
	.tile.on {
		outline: 2px solid var(--accent);
		outline-offset: 2px;
		box-shadow: 0 0 16px -4px color-mix(in srgb, var(--accent) 65%, transparent);
		z-index: 2;
	}
	.grid .tier-ring::before {
		animation-play-state: paused;
	}
	.grid .tier-card:is(:hover, :focus-visible) .tier-ring::before {
		animation-play-state: running;
	}
	/* First catcher faction indicator dot */
	.tile img {
		width: 88%;
		max-width: 56px;
		height: auto;
	}
	.tile:not(.missing):hover::after,
	.tile:not(.missing):focus-visible::after {
		content: attr(data-n);
		position: absolute;
		bottom: calc(100% + 5px);
		left: 50%;
		translate: -50% 0;
		z-index: 5;
		padding: 2px 7px;
		border-radius: 6px;
		background: var(--bg);
		border: 1px solid var(--border-strong);
		color: var(--text);
		font: 700 0.72rem var(--font-num);
		white-space: nowrap;
		pointer-events: none;
		box-shadow: 0 4px 12px rgb(0 0 0 / 0.5);
	}
	.sil {
		filter: brightness(0);
		opacity: 0.48;
	}
	.ball {
		width: 40px;
		height: 40px;
		border-radius: 50%;
		box-sizing: border-box;
		border: 2px solid var(--border-strong);
		background: linear-gradient(var(--raised) 0 46%, var(--border-strong) 46% 54%, var(--sunk) 54%);
	}
	.ball.big {
		width: 84px;
		height: 84px;
		opacity: 0.45;
	}
	.none {
		grid-column: 1 / -1;
	}

	/* Right: Pokédex Device Panel */
	.device-pane {
		height: 100%;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 0.6rem;
	}
	.device-tabs {
		flex: none;
		display: grid;
		grid-template-columns: 1fr 1fr;
		width: 100%;
		box-sizing: border-box;
	}
	.device-tabs button {
		width: 100%;
	}
	.loading-card {
		flex: 1;
		display: grid;
		place-items: center;
	}
	.leaders-mobile {
		display: none;
	}

	:global(:root[data-frame]) .framed.dexcard {
		background: var(--panel); /* the frame instead of the coloured edge */
	}
	/* Species card: modern Pokédex screen */
	.dexcard {
		--edge: #c8281e;
		--head-ink: #fff;
		--stage-tint: var(--accent);
		position: relative;
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		border: 3px solid transparent;
		border-radius: 14px;
		background:
			linear-gradient(var(--panel), var(--panel)) padding-box,
			var(--edge) border-box;
		overflow: hidden;
	}
	.dexcard.t-E {
		--edge: #4caf50;
		--stage-tint: #4caf50;
	}
	.dexcard.t-D {
		--edge: #3d8bfd;
		--stage-tint: #3d8bfd;
	}
	.dexcard.t-C {
		--edge: #9b5de5;
		--stage-tint: #9b5de5;
	}
	.dexcard.t-B {
		--edge: linear-gradient(135deg, #8a959e, #eef2f5 45%, #a7b1b9 60%, #e3e8ec);
		--head-ink: #1d1f1c;
		--stage-tint: #c9d1d8;
	}
	.dexcard.t-A {
		--edge: linear-gradient(135deg, #b8860b, #f7d774 45%, #d9a520 60%, #fff0b3);
		--head-ink: #1d1f1c;
		--stage-tint: #f7d774;
	}
	.dexcard.t-S {
		--edge: linear-gradient(135deg, #9e1c12, #e0452a 30%, #f7a531 55%, #ffe08a 75%, #c8281e);
		--stage-tint: #f07a3c;
		box-shadow: 0 0 22px -4px rgb(240 100 40 / 0.55);
	}
	.dexcard:is(.t-S\+, .t-M) {
		isolation: isolate;
		border: 0;
		padding: 3px;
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
		width: 300%;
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
		border-radius: 11px 11px 0 0;
	}
	.dexcard.t-S\+ {
		--turn: conic-gradient(#3a0f5c, #9d4edd 14%, #ffd166 27%, #fff6d5 33%, #ffd166 39%, #9d4edd 52%, #3a0f5c 64%, #c77dff 82%, #3a0f5c);
		--head-ink: #ffd166;
		--stage-tint: #c38bff;
		--band: linear-gradient(135deg, #1a0826, #4a1673);
		box-shadow: 0 0 22px -4px rgb(123 44 191 / 0.65);
	}
	.dexcard.t-M {
		--turn: var(--turn-m);
		--head-ink: #1d1f1c;
		--stage-tint: #b58cff;
		--band: linear-gradient(90deg, #ff9ccc, #ffe39c, #9cffc8, #9ce4ff, #cbb0ff);
		box-shadow: 0 0 22px -4px rgb(181 140 255 / 0.55);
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
		flex: none;
		display: flex;
		align-items: center;
		gap: 0.55rem;
		padding: 0.55rem 0.95rem;
		background: var(--band, var(--edge));
		color: var(--head-ink);
	}
	.band h2 {
		margin: 0;
		font-size: 1.05rem;
		color: inherit;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.band-no {
		font-family: var(--font-pixel);
		font-size: 0.72rem;
		opacity: 0.88;
		white-space: nowrap;
	}
	.band .tier-tag {
		flex: none;
		margin-left: auto;
	}

	.card-scroll {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding: 0.85rem 0.95rem 1rem;
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
		scrollbar-width: thin;
		scrollbar-color: var(--border-strong) transparent;
	}
	.card-scroll > * {
		flex-shrink: 0;
	}

	/* Habitat stage */
	.stage {
		flex: none;
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		padding: 0.85rem 0.75rem 0.7rem;
		border-radius: 12px;
		background:
			radial-gradient(circle at 50% 48%, color-mix(in srgb, var(--stage-tint) 22%, transparent), transparent 65%),
			repeating-linear-gradient(0deg, transparent 0 11px, rgb(255 255 255 / 0.018) 11px 12px),
			var(--sunk);
		border: 1px solid color-mix(in srgb, var(--stage-tint) 22%, var(--border));
		overflow: hidden;
	}
	.stage.is-missing {
		background: var(--sunk);
		border-color: var(--border);
	}
	.stage-glow {
		position: absolute;
		bottom: 34px;
		width: 96px;
		height: 18px;
		border-radius: 50%;
		background: radial-gradient(closest-side, rgb(0 0 0 / 0.42), transparent);
		pointer-events: none;
	}
	.stage-sprite {
		position: relative;
		width: 112px;
		height: 112px;
		filter: drop-shadow(0 6px 10px rgb(0 0 0 / 0.45));
	}
	.stage-sprite.sil {
		filter: brightness(0);
		opacity: 0.45;
	}
	.stage-q {
		position: absolute;
		font-family: var(--font-pixel);
		font-size: 2rem;
		color: var(--muted);
	}
	.stage-meta {
		display: flex;
		align-items: center;
		gap: 0.45rem;
		margin-top: 0.45rem;
	}
	.tier-pill,
	.pts-pill {
		display: inline-flex;
		align-items: center;
		gap: 0.25rem;
		padding: 0.16rem 0.55rem;
		border-radius: 999px;
		background: color-mix(in srgb, var(--panel) 85%, transparent);
		border: 1px solid var(--border);
		font-size: 0.74rem;
		font-weight: 700;
	}
	.pts-pill {
		color: var(--text-2);
		font-weight: 600;
	}
	.pts-pill b {
		color: var(--text);
	}
	.tier-pill.t-S {
		color: #f07a3c;
	}
	.tier-pill.t-S\+ {
		color: #c38bff;
	}
	.tier-pill.t-A {
		color: #e7b84a;
	}
	.tier-pill.t-B {
		color: #c9d1d8;
	}
	.tier-pill.t-C {
		color: #b78cf0;
	}
	.tier-pill.t-D {
		color: #7fb0ff;
	}
	.tier-pill.t-E {
		color: #78c97b;
	}
	.tier-pill.t-M {
		background: linear-gradient(90deg, #ff6fb5, #e0a923, #2fbf71, #3aa7e0, #9b6ad6);
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
	}
	.missing-note {
		font-size: 0.85rem;
		line-height: 1.45;
		text-align: center;
		padding: 0.5rem 0.25rem;
	}

	/* First finder credit */
	.firsts {
		display: grid;
		gap: 0.45rem;
		padding: 0.6rem 0.75rem;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.first-row {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 0.5rem;
		font-size: 0.82rem;
	}
	.first-row dt {
		flex: none;
		font-size: 0.66rem;
	}
	.first-row dd {
		text-align: right;
	}
	.who {
		color: var(--accent-tint);
		font-weight: 700;
		text-decoration: none;
	}
	.who:hover {
		text-decoration: underline;
	}

	/* Faction catch split */
	.split-box {
		display: flex;
		flex-direction: column;
		gap: 0.45rem;
	}
	.split-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.split-head h3,
	.where-box h3 {
		margin: 0;
		font-size: 0.68rem;
		font-weight: 400;
	}
	.split-counts {
		font-size: 0.78rem;
	}
	.m-ink {
		color: var(--magma-tint);
	}
	.a-ink {
		color: var(--aqua-tint);
	}
	.split-bar {
		display: flex;
		height: 6px;
		border-radius: 999px;
		overflow: hidden;
		background: var(--sunk);
	}
	.split-m {
		background: var(--magma);
		transition: width 260ms ease;
	}
	.split-a {
		background: var(--aqua);
		transition: width 260ms ease;
	}
	.owners {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.5rem;
		font-size: 0.8rem;
	}
	.owner-col {
		padding: 0.45rem 0.6rem;
		border-radius: 8px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.owner-col p {
		margin-top: 0.2rem;
		line-height: 1.35;
	}
	.owner-col a {
		text-decoration: none;
	}
	.owner-col a:hover {
		text-decoration: underline;
	}

	/* Encounters — cartridge carousel (arrows + pagination dots) */
	.where-box {
		display: flex;
		flex-direction: column;
		gap: 0.45rem;
	}
	.where-viewport {
		overflow: hidden;
		border-radius: 11px;
	}
	.game[data-game='ruby'],
	.dot[data-game='ruby'] {
		--g-accent: #e44b4b;
	}
	.game[data-game='sapphire'],
	.dot[data-game='sapphire'] {
		--g-accent: #3d93f5;
	}
	.game[data-game='emerald'],
	.dot[data-game='emerald'] {
		--g-accent: #34c77b;
	}
	.game {
		box-sizing: border-box;
		padding: 0.6rem 0.75rem;
		border-radius: 11px;
		background:
			radial-gradient(ellipse 80% 55% at 8% 0%, color-mix(in srgb, var(--g-accent, transparent) 14%, transparent), transparent 70%),
			var(--sunk);
		border: 1px solid color-mix(in srgb, var(--g-accent, var(--border)) 30%, var(--border));
		border-top: 2px solid color-mix(in srgb, var(--g-accent, var(--border)) 75%, var(--border));
		font-size: 0.8rem;
		animation: card-slide-next 180ms cubic-bezier(0.22, 1, 0.36, 1) both;
	}
	.game[data-dir='-1'] {
		animation-name: card-slide-prev;
	}
	@keyframes card-slide-next {
		from {
			opacity: 0.35;
			transform: translateX(14px);
		}
		to {
			opacity: 1;
			transform: translateX(0);
		}
	}
	@keyframes card-slide-prev {
		from {
			opacity: 0.35;
			transform: translateX(-14px);
		}
		to {
			opacity: 1;
			transform: translateX(0);
		}
	}
	.game-head {
		display: flex;
		align-items: center;
		gap: 0.52rem;
	}
	.cart-sprite {
		width: 28px;
		height: 28px;
		object-fit: contain;
		flex: none;
		filter: drop-shadow(0 2px 4px rgb(0 0 0 / 0.45));
	}
	.game-title {
		display: flex;
		align-items: center;
		gap: 0.42rem;
		min-width: 0;
		flex: 1;
	}
	.mine-tag {
		font-family: var(--font-label);
		font-size: 0.58rem;
		font-weight: 800;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		padding: 1px 6px;
		border-radius: 999px;
		color: var(--g-accent);
		background: color-mix(in srgb, var(--g-accent) 14%, var(--panel));
		border: 1px solid color-mix(in srgb, var(--g-accent) 36%, transparent);
	}
	.carousel-nav {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 0.7rem;
		padding-top: 0.1rem;
	}
	.nav-arrow {
		width: 26px;
		height: 26px;
		min-height: 26px;
		padding: 0;
		border-radius: 999px;
		border: 1px solid var(--border);
		background: var(--sunk);
		color: var(--text-2);
		display: grid;
		place-items: center;
		cursor: pointer;
		transition: color 140ms ease, border-color 140ms ease, background 140ms ease;
	}
	.nav-arrow:hover {
		color: var(--text);
		border-color: var(--border-strong);
		background: color-mix(in srgb, var(--panel) 70%, var(--sunk));
	}
	.nav-arrow svg {
		width: 14px;
		height: 14px;
	}
	.carousel-dots {
		display: inline-flex;
		align-items: center;
		gap: 0.42rem;
	}
	.dot {
		width: 7px;
		height: 7px;
		min-height: 7px;
		padding: 0;
		border: 0;
		border-radius: 999px;
		background: color-mix(in srgb, var(--text-2) 32%, transparent);
		cursor: pointer;
		transition: width 160ms ease, background 160ms ease, box-shadow 160ms ease;
	}
	.dot:hover {
		background: color-mix(in srgb, var(--g-accent, var(--text)) 65%, transparent);
	}
	.dot[aria-selected='true'] {
		width: 20px;
		background: var(--g-accent, var(--text));
		box-shadow: 0 0 8px color-mix(in srgb, var(--g-accent, var(--text)) 55%, transparent);
	}
	@media (pointer: coarse) {
		.nav-arrow {
			width: 40px;
			height: 40px;
			min-height: 40px;
		}
		.dot {
			padding: 12px 4px;
			margin: -12px -4px;
			box-sizing: content-box;
			background-clip: content-box;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.game {
			animation: none;
		}
	}
	.only {
		padding: 0.1rem 0.45rem;
		font-size: 0.7rem;
		color: var(--gold);
	}
	.slots {
		margin: 0.4rem 0 0;
		padding: 0;
		list-style: none;
		max-height: 8.5rem;
		overflow-y: auto;
		color: var(--text-2);
		scrollbar-width: thin;
	}
	.slots li {
		padding: 0.24rem 0;
		border-top: 1px solid var(--rule);
	}
	.evolve-note {
		margin-top: 0.3rem;
	}

	/* Top Hunters tab */
	.leaders-panel {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		padding: 0.9rem 1rem;
		overflow: hidden;
	}
	.leaders-head {
		flex: none;
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		padding-bottom: 0.6rem;
		border-bottom: 1px solid var(--rule);
	}
	.leaders-head .label {
		font-size: 0.65rem;
	}
	.leaders-scroll {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		scrollbar-width: thin;
	}
	.hunters-list {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.hunters-list li {
		display: grid;
		grid-template-columns: 1.6rem 1fr auto;
		align-items: center;
		gap: 0.5rem;
		padding: 0.5rem 0;
		border-bottom: 1px solid var(--rule);
		font-size: 0.88rem;
	}
	.hunters-list li:last-child {
		border-bottom: 0;
	}
	.hunters-list .empty-row {
		grid-template-columns: 1fr;
	}
	.rank {
		display: inline-grid;
		place-items: center;
		width: 22px;
		height: 22px;
		border-radius: 6px;
		background: var(--sunk);
		font-size: 0.72rem;
		color: var(--muted);
	}
	.rank.top1 {
		background: color-mix(in srgb, #f7d774 22%, var(--sunk));
		color: #f7d774;
	}
	.rank.top2 {
		background: color-mix(in srgb, #d7dfe6 18%, var(--sunk));
		color: #d7dfe6;
	}
	.rank.top3 {
		background: color-mix(in srgb, #e3a26b 20%, var(--sunk));
		color: #e3a26b;
	}
	.hunters-list a {
		color: var(--accent-tint);
		font-weight: 700;
		text-decoration: none;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.hunters-list a:hover {
		text-decoration: underline;
	}
	.firsts-count {
		font-size: 0.9rem;
	}
	.team {
		font-size: 0.78em;
		font-weight: 600;
		opacity: 0.75;
		margin-left: 0.25rem;
	}

	/* Mobile & tablet bottom sheet */
	.sheet {
		display: none;
	}
	@media (max-width: 1023px) and (min-height: 501px) {
		.layout {
			grid-template-columns: minmax(0, 1fr);
		}
		.grid-pane {
			height: auto;
			overflow: visible;
		}
		.grid-scroll {
			overflow-y: visible;
		}
		.device-pane {
			height: auto;
		}
		.device-tabs,
		.panel,
		.leaders-panel {
			display: none;
		}
		.leaders-mobile {
			display: block;
		}
		.leaders-mobile h2 {
			margin-bottom: 0.5rem;
		}
		.sheet[open] {
			display: block;
			box-sizing: border-box;
			margin: auto auto 0;
			width: min(100%, 540px);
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
		.sheet .band {
			padding-right: 3rem;
		}
		.sheet .dexcard {
			border-radius: 16px 16px 0 0;
			border-bottom: 0;
		}
		.sheet .card-scroll {
			overflow-y: visible;
			padding-bottom: max(1.5rem, env(safe-area-inset-bottom));
		}
		.x {
			position: absolute;
			top: 0.2rem;
			right: 0.4rem;
			z-index: 2;
			width: 44px;
			min-height: 44px;
			padding: 0;
			border: 0;
			background: none;
			color: var(--head-ink);
			font-size: 1.5rem;
		}
	}
	@media (max-width: 767px) and (min-height: 501px) {
		main {
			gap: 0.55rem;
		}
		.dex-top {
			gap: 0.45rem;
			padding: 0.68rem 0.75rem 0.65rem;
		}
		.dex-lens {
			width: 18px;
			height: 18px;
		}
		.dex-leds i {
			width: 5px;
			height: 5px;
		}
		.top-row {
			gap: 0.4rem;
		}
		.title-block {
			width: 100%;
			justify-content: space-between;
			gap: 0.4rem;
		}
		.title-block h1 {
			font-size: 1.15rem;
		}
		.progress-meter {
			gap: 0.4rem;
			padding: 0.2rem 0.5rem;
		}
		.meter-track {
			width: 48px;
			height: 6px;
		}
		.meter-text {
			font-size: 0.72rem;
		}
		.race {
			width: 100%;
			justify-content: space-between;
			gap: 0.65rem;
			padding: 0.25rem 0.65rem;
			border-radius: 10px;
		}
		.race-row {
			flex: 1;
			grid-template-columns: auto minmax(28px, 1fr) auto;
			font-size: 0.74rem;
		}
		.controls {
			display: grid;
			grid-template-columns: auto minmax(0, 1fr);
			gap: 0.4rem;
		}
		.controls .seg button {
			min-height: 36px;
			padding: 0 0.62rem;
			font-size: 0.76rem;
		}
		.dex-seg {
			grid-column: 1;
			grid-row: 1;
		}
		.controls input[type='search'] {
			grid-column: 2;
			grid-row: 1;
			min-width: 0;
			width: 100%;
			min-height: 40px;
			padding: 0 0.65rem;
			font-size: 14px;
		}
		.filter-seg {
			grid-column: 1 / -1;
			grid-row: 2;
			width: 100%;
			flex-wrap: wrap;
			overflow: visible;
			gap: 4px;
			padding-right: 0;
		}
		.filter-seg button {
			padding: 0 0.56rem;
			font-size: 0.74rem;
		}
		.jumps {
			flex-wrap: nowrap;
			overflow-x: auto;
			scrollbar-width: none;
			padding: 0.35rem 0.55rem;
		}
		.jumps::-webkit-scrollbar {
			display: none;
		}
		.jump-btn {
			flex-shrink: 0;
			min-height: 40px;
			padding: 0 0.7rem;
			font-size: 0.76rem;
			white-space: nowrap;
		}
		.grid-scroll {
			padding: 0.5rem 0.5rem 0.7rem;
		}
		.grid {
			grid-template-columns: repeat(6, minmax(0, 1fr));
			gap: 5px;
		}
		.sheet[open] {
			width: 100%;
			margin: auto 0 0;
		}
	}
	/* Landscape phones: 2-column Pokédex workspace (scrollable sprite grid left, live species card right). */
	@media (max-height: 500px) and (max-width: 960px) {
		main {
			height: calc(100dvh - 41px);
			overflow: hidden;
			gap: 0.4rem;
			padding: 0.45rem max(0.75rem, env(safe-area-inset-right)) 0.45rem max(0.75rem, env(safe-area-inset-left));
		}
		.dex-top {
			gap: 0.35rem;
		}
		.top-row {
			gap: 0.4rem 0.75rem;
		}
		.title-block h1 {
			font-size: 1.05rem;
		}
		.progress-meter {
			padding: 0.16rem 0.5rem;
		}
		.meter-track {
			width: 56px;
		}
		.race {
			padding: 0.16rem 0.55rem;
			gap: 0.6rem;
		}
		.race-row {
			grid-template-columns: auto 44px auto;
			font-size: 0.72rem;
		}
		.controls {
			flex-wrap: nowrap;
			gap: 0.35rem;
		}
		.controls .seg button {
			min-height: 28px;
			padding: 0 0.55rem;
			font-size: 0.74rem;
		}
		.controls input[type='search'] {
			min-height: 32px;
			min-width: 7.5rem;
			max-width: 12rem;
			font-size: 0.78rem;
			padding: 0 0.6rem;
		}
		.layout {
			grid-template-columns: minmax(0, 1fr) minmax(240px, 38%);
			gap: 0.6rem;
		}
		.jumps {
			flex-wrap: nowrap;
			overflow-x: auto;
			scrollbar-width: none;
			padding: 0.3rem 0.5rem;
		}
		.jumps::-webkit-scrollbar {
			display: none;
		}
		.jump-btn {
			flex-shrink: 0;
		}
		.grid-scroll {
			padding: 0.45rem 0.5rem;
		}
		.grid {
			grid-template-columns: repeat(auto-fill, minmax(48px, 1fr));
			gap: 5px;
		}
		.device-pane {
			gap: 0.4rem;
		}
		.device-tabs button {
			min-height: 28px;
			font-size: 0.74rem;
		}
		.leaders-mobile {
			display: none;
		}
		.stage {
			padding: 0.5rem;
		}
		.stage-sprite {
			width: 84px;
			height: 84px;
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
	/* The grass: caught stands in light grass, seen is a shape in the dark, missing a question. */
	.grid-pane {
		background: none;
	}
	.tile {
		border-radius: 0;
	}
	.tile:not(.tier-card) {
		border: 0;
	}
	/* The tier's frame stays; the grass is what it holds. */
	.tile.caught {
		--frame-bg: #9bd977;
		background: #9bd977;
	}
	.tile.seen {
		--frame-bg: #1c5a35;
		background: #1c5a35;
	}
	.tile.missing {
		background: #123f26;
	}
	.tile .no {
		color: #7fc293;
	}
	.tile .tag {
		position: absolute;
		bottom: 2px;
		left: 50%;
		translate: -50% 0;
		padding: 0 4px;
		background: var(--black);
		color: var(--cream);
		font-size: 0.62rem;
		font-weight: 700;
		line-height: 1.35;
	}
	.tile .tag[data-side] {
		background: var(--accent);
		color: var(--black);
	}
	.tally {
		display: grid;
		justify-items: end;
		gap: 5px;
		margin: 0;
		rotate: -3deg;
	}
	.tally b {
		font: 400 clamp(2rem, 9vw, 3rem) / 1 var(--poster);
		letter-spacing: -0.03em;
		-webkit-text-stroke: 0.2em var(--black);
		paint-order: stroke fill;
	}
	.tally span {
		padding: 3px 8px;
		background: var(--black);
		font-size: 0.74rem;
		font-weight: 800;
	}
	.sheet[open] {
		animation: entry 440ms cubic-bezier(0.32, 0.02, 0.12, 1);
	}
	@keyframes entry {
		from {
			translate: 0 100%;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.sheet[open] {
			animation: none;
		}
	}
</style>
