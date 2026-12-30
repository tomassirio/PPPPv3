<script lang="ts">
	// The bell: every alert, newest first, grouped Now / Today / Earlier, with consecutive identical
	// alerts collapsed into a ×N count badge and distinct icons/accents per event kind.
	import { onMount } from 'svelte';
	import * as brain from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';
	import { tour } from '#lib/tour.svelte.ts';
	import { ago, card, group } from '#lib/alerts.ts';
	import { icons } from '#lib/icons.ts';
	import Empty from '#lib/Empty.svelte';
	import { handheld } from '#lib/handheld.svelte.ts';

	type Filter = 'all' | 'chat' | 'turf' | 'team' | 'achievements' | 'gifts';
	type Tone = 'achievement' | 'gift' | 'chat' | 'mention' | 'turf' | 'help' | 'team' | 'tier';

	const filters: { id: Filter; label: string }[] = [
		{ id: 'all', label: 'All' },
		{ id: 'chat', label: 'Chat' },
		{ id: 'turf', label: 'Turf' },
		{ id: 'team', label: 'Team' },
		{ id: 'achievements', label: 'Achievements' },
		{ id: 'gifts', label: 'Gifts' }
	];

	function isGift(a: brain.Alert): boolean {
		return a.kind === 'mentor' && (a.ref.startsWith('gift:') || /\b(?:sent you|gift|rare cand)/i.test(a.text));
	}

	const matches = (a: brain.Alert, f: Filter) => {
		if (f === 'all') return true;
		if (f === 'chat') return a.kind === 'dm' || a.kind === 'mention';
		if (f === 'turf') return a.kind === 'flip' || a.kind === 'stain';
		if (f === 'achievements') return a.kind === 'achievement' || a.kind === 'tier' || a.kind === 'champion';
		if (f === 'gifts') return isGift(a);
		return a.kind === 'help' || a.kind === 'mentor' || a.kind === 'champion' || a.kind === 'achievement' || a.kind === 'tier';
	};

	type Presented = {
		id: number;
		kind: brain.Alert['kind'];
		tone: Tone;
		title: string;
		line: string;
		pointsPill: string | null;
		action: string;
		href: string | null;
		side?: brain.Side;
		at: string;
		unread: boolean;
		count: number;
		dedupeKey: string;
	};

	function detectSide(text: string, fallback?: brain.Side): brain.Side | undefined {
		if (fallback) return fallback;
		if (/^Aqua\b/i.test(text)) return 'aqua';
		if (/^Magma\b/i.test(text)) return 'magma';
		return undefined;
	}

	function present(a: brain.Alert): Presented {
		const c = card(a);
		let title = c.title;
		let line = c.line;
		let pointsPill: string | null = null;
		let tone: Tone = 'team';
		let side = c.side;

		if (a.kind === 'achievement') {
			tone = 'achievement';
			// Extract "+XX points" / "+XX pts" into a gold pill on the right.
			const m =
				/\s*\((\+\d+\s*(?:points?|pts))\)\s*\.?$/i.exec(title) ??
				/\s*(?:[·—–:-]\s*)?(\+\d+\s*(?:points?|pts))\b\.?/i.exec(title);
			if (m) {
				pointsPill = m[1].replace(/points?/i, 'pts');
				title = title.replace(m[0], '').replace(/[·—–:,\s-]+$/, '').trim();
			}
			// Drop repetitive filler subtext.
			if (line === 'Your trainer card has it.') line = '';
		} else if (isGift(a)) {
			tone = 'gift';
			if (!line) line = 'Ready at any Pokémon Center PC';
		} else if (a.kind === 'dm') {
			tone = 'chat';
		} else if (a.kind === 'mention') {
			tone = 'mention';
		} else if (a.kind === 'flip' || a.kind === 'stain') {
			tone = 'turf';
			side = detectSide(a.text, c.side);
		} else if (a.kind === 'help') {
			tone = 'help';
		} else if (a.kind === 'tier' || a.kind === 'champion') {
			tone = 'tier';
		} else {
			tone = 'team';
		}

		const dedupeKey = `${a.kind}|${tone}|${side ?? ''}|${title}|${line}|${pointsPill ?? ''}`;
		return {
			id: a.id,
			kind: a.kind,
			tone,
			title,
			line,
			pointsPill,
			action: c.action,
			href: c.href,
			side,
			at: a.at,
			unread: !a.read,
			count: 1,
			dedupeKey
		};
	}

	let list = $state<brain.Alert[]>([]);
	let filter = $state<Filter>('all');
	let more = $state(false);
	let loading = $state(true);
	let error = $state('');
	let now = $state(Date.now());

	onMount(() => {
		const id = setInterval(() => (now = Date.now()), 30_000);
		return () => clearInterval(id);
	});

	const groups = $derived.by(() => {
		const g: { name: string; rows: Presented[] }[] = [];
		for (const a of list) {
			if (!matches(a, filter)) continue;
			const name = group(a.at, now);
			if (g.at(-1)?.name !== name) g.push({ name, rows: [] });
			const bucket = g.at(-1)!.rows;
			const item = present(a);
			const prev = bucket.at(-1);
			if (prev && prev.dedupeKey === item.dedupeKey) {
				prev.count += 1;
				if (item.unread) prev.unread = true;
			} else {
				bucket.push(item);
			}
		}
		return g;
	});

	// Now: how long ago; Today: the time; Earlier: the weekday this week, else the date.
	function stamp(at: string): string {
		const g = group(at, now);
		const d = new Date(at);
		if (g === 'Now') return ago(at, now);
		if (g === 'Today') return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
		return now - d.getTime() < 6 * 86_400_000 ? d.toLocaleDateString([], { weekday: 'short' }) : d.toLocaleDateString([], { day: 'numeric', month: 'short' });
	}

	async function load(before?: number) {
		loading = true;
		try {
			const p = await brain.alerts(before);
			const seen = new Set(list.map((a) => a.id));
			list = [...list, ...p.alerts.filter((a) => !seen.has(a.id))];
			more = p.alerts.length === 50;
			if (!before && p.unread > 0 && p.alerts.length && tour.phase !== 'tour') {
				await brain.readAlerts(p.alerts[0].id);
				live.unread = 0;
			}
		} catch (e) {
			error = (e as Error).message;
		} finally {
			loading = false;
		}
	}
	load();
</script>

<svelte:head><title>Alerts · PPPPv3</title></svelte:head>

{#snippet eventIcon(tone: Tone)}
	{#if tone === 'achievement'}
		<!-- Gold star / medal -->
		<svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
			<path d="M12 2l2.9 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l7.1-1.01L12 2z" />
		</svg>
	{:else if tone === 'gift'}
		<!-- Emerald gift box -->
		<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
			<rect x="3" y="8" width="18" height="4" rx="1" />
			<path d="M12 8v13" />
			<path d="M19 12v7a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2v-7" />
			<path d="M7.5 8a2.5 2.5 0 0 1 0-5A4.8 8 0 0 1 12 8a4.8 8 0 0 1 4.5-5 2.5 2.5 0 0 1 0 5" />
		</svg>
	{:else if tone === 'chat'}
		<!-- Speech bubble -->
		<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
			<path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" />
		</svg>
	{:else if tone === 'mention'}
		<!-- @ Mention -->
		<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
			<circle cx="12" cy="12" r="4" />
			<path d="M16 8v5a3 3 0 0 0 6 0v-1a10 10 0 1 0-4 8" />
		</svg>
	{:else if tone === 'turf'}
		<!-- Flag / shield -->
		<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
			<path d="M4 15s1-1 4-1 5 2 8 2 4-1 4-1V3s-1 1-4 1-5-2-8-2-4 1-4 1z" />
			<line x1="4" y1="22" x2="4" y2="15" />
		</svg>
	{:else if tone === 'help'}
		<!-- Urgent bolt -->
		<svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
			<path d="M13 2L3 14h7l-1 8 10-12h-7l1-8z" />
		</svg>
	{:else if tone === 'tier'}
		<!-- Crown / tier -->
		<svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
			<path d="M3 18h18v2H3v-2zm0-2L1 7l5.5 4L12 4l5.5 7L23 7l-2 9H3z" />
		</svg>
	{:else}
		<!-- Team / shield -->
		<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
			<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z" />
		</svg>
	{/if}
{/snippet}

<main>
	<header class="head">
		<div class="head-copy">
			<h1 class="poster-title">Alerts</h1>
		</div>
		<button type="button" class="again" onclick={() => handheld.report()}>Today's report</button>
		<div class="seg chips" role="group" aria-label="Filter alerts">
			{#each filters as f (f.id)}
				<button type="button" aria-pressed={filter === f.id} onclick={() => (filter = f.id)}>{f.label}</button>
			{/each}
		</div>
	</header>

	{#if error}<p class="down" role="alert">{error}</p>{/if}

	{#if loading && list.length === 0}
		<div class="win loading" role="status"><p class="muted">Loading alerts…</p></div>
	{:else if groups.length === 0}
		{#if !error}
			{#if list.length > 0}
				<div class="win loading"><p class="muted">No matching alerts.</p></div>
			{:else}
				<Empty icon={icons.bell} title="No alerts yet" line="DMs, mentions and the zones your side loses land here while you play." label="Back to Play" href="/play" />
			{/if}
		{/if}
	{:else}
		<div class="feed-win">
			{#each groups as g (g.name)}
				<section class="group">
					<h2 class="label">{g.name}</h2>
					<ul>
						{#each g.rows as item (item.id)}
							<li class:unread={item.unread} data-side={item.side} data-tone={item.tone}>
								<span class="dot" role={item.unread ? 'img' : undefined} aria-label={item.unread ? 'Unread' : undefined}></span>
								<span class="mark tone-{item.tone}" aria-hidden="true">
									{@render eventIcon(item.tone)}
								</span>
								<div class="words">
									<div class="title-row">
										<b>{item.title}</b>
										{#if item.count > 1}
											<span class="count-badge num" aria-label="{item.count} similar alerts">×{item.count}</span>
										{/if}
									</div>
									{#if item.line}<span class="sub">{item.line}</span>{/if}
								</div>
								{#if item.pointsPill}
									<span class="pts-pill num">{item.pointsPill}</span>
								{/if}
								<time datetime={item.at}>{stamp(item.at)}</time>
								{#if item.href}<a class="button act" href={item.href}>{item.action}</a>{:else}<span class="act"></span>{/if}
							</li>
						{/each}
					</ul>
				</section>
			{/each}
			{#if more}
				<div class="older-wrap">
					<button class="older" disabled={loading} onclick={() => load(list[list.length - 1].id)}>
						{loading ? 'Loading…' : 'Load older'}
					</button>
				</div>
			{/if}
		</div>
	{/if}
</main>

<style>
	main {
		max-width: 58rem;
		display: flex;
		flex-direction: column;
		gap: 0.9rem;
	}
	/* Viewport-locked desktop frame: header & filters anchored, alert list scrolls cleanly inside .feed-win */
	@media (min-width: 900px) and (min-height: 501px) {
		main {
			height: calc(100dvh - 48px);
			overflow: hidden;
			padding: 1.15rem 2rem 1.25rem;
		}
	}
	.head {
		flex-shrink: 0;
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		justify-content: space-between;
		gap: 0.75rem 1rem;
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 0.35rem;
	}
	.again {
		min-height: 40px;
		padding: 0 16px 2px;
		border: 0;
		border-radius: 0;
		background: var(--black);
		color: var(--cream);
		font: 400 0.85rem/1.2 var(--poster);
		letter-spacing: -0.02em;
		clip-path: polygon(7px 0, 100% 0, calc(100% - 7px) 100%, 0 100%);
	}
	.chips button {
		min-height: 32px;
		padding: 0 0.85rem;
		border: 0;
		font-size: 0.8rem;
	}
	@media (pointer: coarse) {
		.chips button {
			min-height: 44px;
			padding: 0 0.9rem;
		}
	}
	.loading {
		text-align: center;
		padding: 2.5rem 1.5rem;
	}
	.loading p {
		margin: 0;
	}

	/* Poster alert feed straight on Slateport's place */
	.feed-win {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding: 0 2px 0.5rem 0;
		display: flex;
		flex-direction: column;
		gap: 0.9rem;
		scrollbar-width: thin;
	}
	.group {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.group h2 {
		position: sticky;
		top: 0;
		z-index: 2;
		width: fit-content;
		margin: 0;
		padding: 0.35rem 0.95rem;
		font: 400 0.95rem/1 var(--poster);
		letter-spacing: -0.02em;
		text-transform: uppercase;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
	}
	@media (max-width: 899px), (max-height: 500px) and (max-width: 960px) {
		.feed-win {
			overflow: visible;
		}
		.group h2 {
			position: static;
		}
	}
	@media (max-width: 767px) and (min-height: 501px) {
		main {
			gap: 0.65rem;
		}
		.head {
			gap: 0.5rem;
		}
		.head-copy h1 {
			font-size: 1.2rem;
		}
		.chips {
			width: 100%;
			flex-wrap: wrap;
			overflow: visible;
			gap: 4px;
		}
		.chips button {
			flex-shrink: 0;
			min-height: 36px;
			padding: 0 0.7rem;
			font-size: 0.76rem;
		}
	}
	@media (max-height: 500px) and (max-width: 960px) {
		main {
			gap: 0.5rem;
		}
		.head {
			align-items: center;
			gap: 0.45rem 0.8rem;
		}
		.head-copy h1 {
			font-size: 1.1rem;
		}
		.chips button {
			min-height: 30px;
			padding: 0 0.65rem;
			font-size: 0.75rem;
		}
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	li {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 11px 16px;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(0 3px, 100% 0, 99.2% 98%, 0.5% 100%);
		transition: transform 120ms ease;
	}
	li:hover {
		transform: translateX(2px);
	}
	li.unread {
		background: var(--cream);
		color: var(--black);
		--text: var(--black);
		--muted: #5b4853;
	}
	.dot {
		flex-shrink: 0;
		width: 8px;
		height: 8px;
	}
	li.unread .dot {
		background: var(--alert);
	}

	/* Distinct event icons & sharp poster badges */
	.mark {
		flex-shrink: 0;
		width: 38px;
		height: 38px;
		box-sizing: border-box;
		background: var(--accent);
		color: var(--black);
		display: inline-flex;
		align-items: center;
		justify-content: center;
		rotate: -3deg;
	}
	.mark.tone-achievement,
	.mark.tone-tier {
		background: var(--gold);
		color: var(--black);
	}
	.mark.tone-gift {
		background: #6ee787;
		color: var(--black);
	}
	.mark.tone-help {
		background: #ffb85c;
		color: var(--black);
	}
	.mark.tone-chat,
	.mark.tone-mention,
	.mark.tone-turf {
		background: var(--accent);
		color: var(--black);
	}

	.words {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
		overflow-wrap: anywhere;
	}
	.title-row {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 0.45rem;
	}
	.title-row b {
		font-size: 0.94rem;
		font-weight: 800;
		line-height: 1.25;
	}
	.count-badge {
		display: inline-flex;
		align-items: center;
		padding: 1px 8px;
		font-size: 0.72rem;
		font-weight: 800;
		background: var(--accent);
		color: var(--black);
		clip-path: polygon(4px 0, 100% 0, calc(100% - 4px) 100%, 0 100%);
	}
	.sub {
		font-size: 0.82rem;
		color: color-mix(in srgb, var(--cream) 74%, transparent);
		line-height: 1.3;
	}
	li.unread .sub {
		color: #5b4853;
	}
	.pts-pill {
		flex-shrink: 0;
		padding: 0.22rem 0.65rem;
		font-size: 0.76rem;
		font-weight: 800;
		background: var(--gold);
		color: var(--black);
		clip-path: polygon(5px 0, 100% 0, calc(100% - 5px) 100%, 0 100%);
		white-space: nowrap;
	}
	time {
		flex-shrink: 0;
		width: 48px;
		text-align: right;
		font-size: 0.76rem;
		color: color-mix(in srgb, var(--cream) 68%, transparent);
	}
	li.unread time {
		color: #5b4853;
	}
	.act {
		flex-shrink: 0;
		min-width: 96px;
	}
	a.act {
		font-size: 0.8rem;
		font-weight: 800;
		min-height: 34px;
		padding: 0 0.85rem;
		border: 0;
		border-radius: 0;
		background: var(--cream);
		color: var(--black);
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
	}
	li.unread a.act {
		background: var(--black);
		color: var(--cream);
	}
	.older-wrap {
		padding: 0.5rem 0;
		display: flex;
		justify-content: center;
	}

	/* Phone layout: clean grid with the action aligned under the words. */
	@media (max-width: 600px) {
		li {
			display: grid;
			grid-template-columns: 7px 36px minmax(0, 1fr) auto;
			align-items: center;
			gap: 6px 10px;
			padding: 10px 12px;
		}
		.words {
			min-width: 0;
		}
		.pts-pill {
			grid-column: 3 / 4;
			justify-self: start;
		}
		time {
			width: auto;
			grid-column: 4 / 5;
			grid-row: 1;
		}
		.act {
			grid-column: 3 / -1;
			justify-self: start;
			min-width: 0;
		}
		span.act {
			display: none;
		}
	}
</style>
