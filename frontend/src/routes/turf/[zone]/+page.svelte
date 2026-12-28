<script lang="ts">
	// A zone's own page: you stand in the place, a screen of its map off the cartridge in its
	// holder's colours; tonight's count and who led at each one before; what you can do there; who has.
	import { inkOf } from '#lib/tones.svelte.ts';
	import { page } from '$app/state';
	import Badge from '#lib/Badge.svelte';
	import EarnIcon from '#lib/EarnIcon.svelte';
	import FlipBanner from '#lib/FlipBanner.svelte';
	import WarBar from '#lib/WarBar.svelte';
	import ZoneActs from '#lib/ZoneActs.svelte';
	import * as brain from '#lib/api.ts';
	import { parallax } from '#lib/parallax.svelte.ts';
	import { H, W } from '#lib/hoenn.ts';
	import { centreOf } from '#lib/marks.ts';
	import { atCount, clock, earnsHere, ink, oneMore, painted, said, shapes, shortDate, weightMark } from '#lib/turf.ts';

	let detail = $state<brain.ZoneDetail | null>(null);
	let rules = $state<brain.Rules | null>(null);
	let error = $state('');
	let mine = $state<brain.Shares | null>(null);
	let run = $state<brain.Run | null>(null);
	let older = $state<brain.Earning[]>([]); // Live lines paged in with Load older
	let more = $state(true);
	let loading = $state(false);
	let turf = $state<brain.Turf | null>(null); // the count's ink, the nights held and the next count
	let now = $state(Date.now());
	$effect(() => {
		const t = setInterval(() => (now = Date.now()), 1000);
		return () => clearInterval(t);
	});
	brain.run().then((r) => (run = r), () => {});
	brain.rules().then((r) => (rules = r), () => {});
	const band = $derived<[number, number]>(rules?.contested ?? [0.45, 0.55]);
	$effect(() => {
		const id = page.params.zone ?? '';
		detail = null;
		error = '';
		mine = null;
		older = [];
		more = true;
		brain.zoneToday(id).then((m) => (mine = m), () => {});
		let live = true; // a reply for the zone we just left is ignored
		const load = () => {
			brain.turf().then((t) => live && (turf = t), () => {});
			return brain.zone(id).then(
				(d) => {
					if (!live) return;
					detail = d;
					error = '';
				},
				(e) => {
					if (live) error = e.message;
				}
			);
		};
		load();
		const t = setInterval(load, 30_000);
		return () => {
			live = false;
			clearInterval(t);
		};
	});
	const pct = (share: number) => `${Math.round(share * 100)}%`;
	// The newest page refreshes every 30 s; the older pages stay as they came.
	const feed = $derived(detail ? [...detail.feed, ...older.filter((e) => !detail!.feed.some((f) => f.id === e.id))] : []);
	async function loadOlder() {
		const last = feed.at(-1);
		if (!last || loading) return;
		loading = true;
		try {
			const rows = await brain.zoneFeed(page.params.zone ?? '', last.id);
			older = [...older, ...rows];
			more = rows.length === 50;
		} catch (e) {
			error = (e as Error).message;
		} finally {
			loading = false;
		}
	}
	const time = (at: string) => new Date(at).toLocaleString([], { weekday: 'short', hour: '2-digit', minute: '2-digit' });
	const name = (x: brain.Side) => (x === 'magma' ? 'Magma' : 'Aqua');
	const pts = (n: number) => String(Math.round(n * 10) / 10);
	const z = $derived(detail && (turf?.zones.find((x) => x.id === detail!.zone.id) ?? detail.zone));
	const zi = $derived(z ? ink(z, band) : null);
	const v = $derived(z ? atCount(z) : null);
	const acts = $derived(z && rules && run ? oneMore(z, rules, run.side) : []);
	const earns = $derived(z && run ? earnsHere(z, run.side) : null);
	const badge = $derived(earns?.lines.find((l) => l.badge));
</script>

<svelte:head><title>{detail ? `${detail.zone.name} · Turf` : 'Zone · Turf'} · PPPPv3</title></svelte:head>

<main class="zone">
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	{#if detail && z && zi && v}
		{@const pin = centreOf(z.id)}
		{@const shape = shapes[z.id]}
		{#key z.id + painted(z)}<div class="bg parallax" style:--scene="url({brain.zoneScene(z.id, painted(z))})" aria-hidden="true" {@attach parallax}></div>{/key}
		<header class="head">
			<a class="back" href="/turf">‹ Turf map</a>
			{#if z.holder}<span class="emb" data-side={z.holder} aria-hidden="true"></span>{/if}
			<div class="name" style:--len={Math.max(z.name.length, 8)}>
				<h1 class="poster-title">{z.name}</h1>
				<p class="tag">{#if z.holder}{name(z.holder)} holds{#if z.nights}, {z.nights} {z.nights === 1 ? 'night' : 'nights'}{/if}{:else}Nobody holds it{/if}</p>
			</div>
			{#if weightMark(z)}<b class="burst" class:jackpot={z.jackpot} aria-label="Counts {weightMark(z)}">{weightMark(z)}</b>{/if}
			{#if shape}
				<a class="mini" href="/turf" aria-label="{z.name} on the turf map">
					<img src={brain.regionMap} alt="" />
					<svg viewBox="0 0 {W} {H}" aria-hidden="true">
						<path d={shape.outline} />
						{#if pin}<circle cx={pin.x + 0.5} cy={pin.y + 0.5} r="1.6" />{/if}
					</svg>
				</a>
			{/if}
		</header>

		<div class="fight">
			<section class="paper tonight" aria-label="Tonight's count">
				{#if zi.flips && z.holder}<FlipBanner from={z.holder} to={zi.next} />{/if}
				<div class="now">
					<p class="verdict">
						<b class="ink" data-side={v.side ?? undefined}>{v.short}</b>
						<span>{v.rest}</span>
						{#if zi.contested}<span class="chip">Contested</span>{/if}
					</p>
					{#if turf}<p class="clock"><span>Count in</span><b class="num">{clock(turf.nextTick, now)}</b></p>{/if}
				</div>
				<div class="front" role="img" aria-label="At the count Magma {pts(zi.magma)} points, Aqua {pts(zi.aqua)} points">
					<WarBar magma={zi.share === null ? 0 : zi.share * 100} aqua={zi.share === null ? 0 : (1 - zi.share) * 100} splash={{ sides: [], n: 0 }} />
				</div>
				<div class="ends" aria-hidden="true">
					<b class="ink" data-side="magma">{pts(zi.magma)}</b>
					<b class="ink" data-side="aqua">{pts(zi.aqua)}</b>
				</div>
			</section>

			{#if detail.days.length}
				<ol class="nights" aria-label="Last {detail.days.length} counts">
					{#each detail.days as d (d.tick)}
						<li title="{shortDate(d.tick)}: Magma {pct(d.share)}, Aqua {pct(1 - d.share)}. {d.holder ? `${name(d.holder)} took it` : 'Nobody took it'}">
							<span class="col" aria-hidden="true">
								<i data-side="aqua" style:flex-grow={1 - d.share}></i><i data-side="magma" style:flex-grow={d.share}></i>
								{#if d.holder}<span class="emb" data-side={d.holder}></span>{/if}
							</span>
							<small aria-hidden="true">{shortDate(d.tick)}</small>
							<span class="sr-only">{shortDate(d.tick)}: Magma {pct(d.share)}, {d.holder ? `${name(d.holder)} took it` : 'nobody took it'}</span>
						</li>
					{/each}
				</ol>
			{/if}

			{#if earns && run}
				<!-- .paper: ZoneActs' slanted black tiles, straight on the place. -->
				<section class="paper do" aria-label="One more for {name(run.side)}">
					<ZoneActs {acts} side={run.side} />
					{#if badge || earns.bonus}
						<ul class="extra">
							{#if badge}<li><Badge n={badge.badge!} size={24} /><span>{badge.label}</span><b>+{badge.pts}</b></li>{/if}
							{#if earns.bonus}<li><EarnIcon kind={z.sea ? 'sea' : 'land'} size={24} /><span>{earns.bonus.label}, all points</span><b>{earns.bonus.mult}</b></li>{/if}
						</ul>
					{/if}
				</section>
				{#if mine}
					<dl class="you" data-side={run.side} aria-label="What you earned here">
						{#each [['You today', mine.you, mine.side], ['This week', mine.weekYou, mine.weekSide]] as [label, you, team] (label)}
							<div><dt>{label}</dt><dd><b>{pts(+you)}</b> of {name(run.side)}'s {pts(+team)}</dd></div>
						{/each}
					</dl>
				{/if}
			{/if}
		</div>

		<div class="people">
			{#if detail.top.length}
				<ol class="top" aria-label="Top this week">
					{#each detail.top.slice(0, 3) as t (t.side + t.pib)}<!-- a Pib who changed sides is there once for each -->
						<li>
							<a href="/trainer/{t.pib}" data-side={t.side}>
								<i aria-hidden="true">{t.name[0]}</i>
								<span>{t.name} <b>+{pts(t.points)}</b></span>
							</a>
						</li>
					{/each}
				</ol>
			{/if}
			{#if feed.length}
				<ol class="log" aria-label="Activity">
					{#each feed as e (e.id)}
						<li>
							<b class="got" data-side={e.side}>+{pts(e.points)}</b>
							<span class="what"><b class="ink" data-side={e.side} style:color={inkOf(e)}>{e.name}</b> {said(e.source)}</span>
							<small>{time(e.at)}</small>
						</li>
					{/each}
					{#if more && feed.length >= 50}
						<li class="older"><button type="button" onclick={loadOlder} disabled={loading}>{loading ? 'Loading…' : 'Load older'}</button></li>
					{/if}
				</ol>
			{:else}
				<p class="tag quiet">Nobody has done anything here yet.</p>
			{/if}
		</div>
	{:else if !error}
		<p class="muted" role="status">Loading zone…</p>
	{/if}
</main>

<style>
	.zone {
		--slant: polygon(9px 0, 100% 0, calc(100% - 9px) 100%, 0 100%);
		display: grid;
		grid-template-columns: minmax(0, 1.55fr) minmax(0, 1fr);
		grid-template-rows: auto minmax(0, 1fr);
		gap: 1.1rem 2.2rem;
		max-width: 1640px;
		padding: 0.9rem 1.6rem 1.2rem 2.4rem;
		isolation: isolate; /* .bg goes under the page, over the layout's own place */
	}
	.down {
		grid-column: 1 / -1;
	}
	p,
	ul,
	ol,
	dl,
	dd {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.bg {
		position: fixed;
		z-index: -1;
		inset: var(--bar, 0px) 0 0;
		animation: in 400ms ease-out;
	}
	.bg::after {
		content: '';
		position: absolute;
		inset: 0;
		background: color-mix(in srgb, var(--black) 52%, transparent);
	}
	@keyframes in {
		from {
			opacity: 0;
		}
	}

	/* The name across the place, whose it is, what it weighs, where it is. */
	.head {
		grid-column: 1 / -1;
		position: relative;
		display: flex;
		align-items: center;
		gap: 1rem;
		padding-top: 2.4rem;
	}
	.back,
	.tag {
		background: var(--black);
		color: var(--cream);
		font-weight: 800;
		font-size: 0.88rem;
		white-space: nowrap;
	}
	.back {
		position: absolute;
		left: 0;
		top: 0;
		padding: 0.5rem 0.85rem;
		text-decoration: none;
	}
	.back:hover {
		background: var(--raised);
	}
	.head > .emb {
		--s: clamp(3rem, 8vw, 7rem);
		flex: none;
	}
	.name {
		flex: 1;
		min-width: 0;
		container-type: inline-size;
	}
	/* As big as the longest name lets it: Dela's capitals are about 0.8em wide. */
	.zone h1.poster-title {
		--title: min(7rem, 15dvh, calc(100cqw / (var(--len) * 0.84)));
		margin: 0.1em 0 0;
	}
	.tag {
		width: fit-content;
		padding: 0.45rem 0.75rem;
		rotate: -4deg;
		transform-origin: left center;
	}
	.burst {
		flex: none;
		width: 7rem;
		aspect-ratio: 1;
		display: grid;
		place-items: center;
		rotate: 8deg;
		background: #ffd24a;
		color: var(--black);
		font: 400 2rem/1 var(--poster);
		clip-path: polygon(50% 0, 61% 14%, 78% 7%, 81% 25%, 98% 30%, 90% 47%, 100% 62%, 83% 69%, 82% 88%, 64% 84%, 52% 100%, 40% 85%, 21% 91%, 19% 73%, 1% 67%, 11% 50%, 0 34%, 18% 28%, 21% 9%, 39% 15%);
	}
	.burst.jackpot {
		background: var(--cream);
	}
	.mini {
		flex: none;
		position: relative;
		width: 13rem;
		aspect-ratio: 28 / 15;
		overflow: hidden;
		rotate: 3deg;
		border: 6px solid var(--cream);
		outline: 4px solid var(--black);
	}
	.mini > * {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
	}
	.mini img {
		image-rendering: pixelated;
	}
	.mini path {
		fill: rgb(255 255 255 / 0.55);
		stroke: #fff;
		stroke-width: 0.2;
	}
	.mini circle {
		fill: none;
		stroke: #ffd24a;
		stroke-width: 0.6;
	}

	.fight,
	.people {
		display: flex;
		flex-direction: column;
		gap: 1.1rem;
		min-width: 0;
		min-height: 0;
	}
	.tonight {
		display: grid;
		gap: 0.8rem;
		padding: 1.5rem 2rem 1.1rem;
		background: var(--cream);
		clip-path: polygon(0 6px, 100% 0, 98.6% 100%, 1% calc(100% - 4px));
	}
	.now,
	.ends {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		justify-content: space-between;
		gap: 0.3rem 1rem;
	}
	.verdict,
	.clock {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0 0.7rem;
		font-weight: 700;
	}
	.verdict b {
		font: 400 clamp(1.3rem, 2.3vw, 2rem) / 1.1 var(--poster);
		letter-spacing: -0.03em;
	}
	.clock b {
		font: 400 1.6rem/1.1 var(--poster);
	}
	.chip {
		padding: 2px 10px;
		background: var(--black);
		color: #ffd24a;
		font-size: 0.8rem;
	}
	.front {
		--war-h: 26px;
		border: 4px solid var(--black);
	}
	.front :global(.track) {
		border-radius: 0;
	}
	.ends b {
		font: 400 clamp(2.1rem, 4vw, 3.5rem) / 1 var(--poster);
		letter-spacing: -0.03em;
	}

	/* Each count a flag in both inks, its taker's emblem on it. */
	.nights {
		display: flex;
		gap: 5px;
	}
	.nights li {
		flex: 1;
		min-width: 0;
		display: grid;
		grid-template-columns: 100%;
		justify-items: center;
		gap: 5px;
	}
	.col {
		position: relative;
		width: 100%;
		height: clamp(3.4rem, 10dvh, 6.5rem);
		box-sizing: border-box;
		display: flex;
		flex-direction: column;
		border: 3px solid var(--black);
		background: var(--black);
		clip-path: polygon(5px 0, 100% 0, calc(100% - 5px) 100%, 0 100%);
	}
	.col i {
		flex: 0 0 0;
		background: var(--accent);
	}
	.col .emb {
		--s: min(26px, 80%);
		position: absolute;
		left: 50%;
		bottom: 5px;
		translate: -50% 0;
	}
	.nights small {
		padding: 2px 5px;
		background: var(--black);
		font-size: 0.72rem;
		font-weight: 800;
		white-space: nowrap;
	}

	.do {
		display: grid;
		gap: 0.6rem;
	}
	.do :global(.acts b) {
		font: 400 1.5rem/1.1 var(--poster);
	}
	.extra {
		display: grid;
		gap: 0.4rem;
	}
	.extra li,
	.you {
		background: var(--black);
		color: var(--cream);
		clip-path: var(--slant);
	}
	.extra li {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		padding: 0.5rem 1.4rem;
		font-weight: 700;
		font-size: 0.9rem;
	}
	.extra b {
		margin-left: auto;
		font: 400 1.2rem/1 var(--poster);
	}
	.you {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: 0.3rem 1.5rem;
		padding: 0.7rem 1.6rem;
		font-size: 0.9rem;
	}
	.you div {
		display: flex;
		align-items: baseline;
		gap: 0.6rem;
	}
	.you dt {
		font-weight: 800;
	}
	.you b {
		font: 400 1.4rem/1 var(--poster);
	}

	/* The week's three, then who did what: slabs straight on the place. */
	.top {
		display: flex;
		align-items: end;
		gap: 1rem;
	}
	.top li {
		flex: 1;
		min-width: 0;
	}
	.top li:nth-child(odd) {
		rotate: -3deg;
	}
	.top li:nth-child(even) {
		rotate: 3deg;
	}
	.top a {
		display: grid;
		justify-items: center;
		gap: 0.5rem;
		color: var(--cream);
		text-decoration: none;
	}
	.top i {
		width: 4.4rem;
		aspect-ratio: 1;
		display: grid;
		place-items: center;
		border: 5px solid var(--black);
		border-radius: 50%;
		outline: 4px solid var(--cream);
		background: var(--accent);
		color: var(--black);
		font: 400 2rem/1 var(--poster);
		text-transform: uppercase;
	}
	.top li:first-child i {
		width: 5.6rem;
		font-size: 2.6rem;
	}
	.top span {
		max-width: 100%;
		box-sizing: border-box;
		padding: 0.35rem 0.6rem;
		background: var(--black);
		font-size: 0.88rem;
		font-weight: 700;
		overflow-wrap: anywhere;
	}
	.log {
		display: grid;
		align-content: start;
		gap: 8px;
		min-height: 0;
	}
	.log li {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		min-height: 46px;
		padding-right: 1.2rem;
		background: var(--black);
		clip-path: var(--slant);
		font-size: 0.92rem;
	}
	.log li:nth-child(even) {
		margin-left: 10px;
	}
	.log li:nth-child(odd) {
		margin-right: 10px;
	}
	.got {
		align-self: stretch;
		flex: none;
		width: 4.6rem;
		display: grid;
		place-items: center;
		background: var(--accent);
		color: var(--black);
		font: 400 1.15rem/1 var(--poster);
	}
	.what {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.log small {
		color: var(--muted);
		font-size: 0.8rem;
		white-space: nowrap;
	}
	.log .older {
		justify-content: center;
		padding: 0;
		background: none;
	}
	.quiet {
		rotate: none;
	}

	/* Desktop: one screen; only the lists scroll. */
	@media (min-width: 1151px) {
		.zone {
			height: 100%;
			min-height: 0;
			box-sizing: border-box;
		}
		.fight {
			overflow-y: auto;
			scrollbar-width: none;
		}
		.fight > * {
			flex: none;
		}
		.log {
			flex: 1;
			overflow-y: auto;
			scrollbar-width: thin;
			scrollbar-color: var(--border-strong) transparent;
		}
		.top {
			padding-top: 6px;
		}
	}
	@media (max-width: 1150px) {
		.zone {
			grid-template-columns: minmax(0, 1fr);
			grid-template-rows: none;
		}
	}
	@media (max-width: 767px) and (min-height: 501px) {
		.zone {
			gap: 0.8rem;
			padding: 0.65rem max(0.65rem, env(safe-area-inset-right)) max(1rem, env(safe-area-inset-bottom)) max(0.65rem, env(safe-area-inset-left));
		}
		.fight,
		.people {
			gap: 0.8rem;
		}
		.head {
			flex-wrap: wrap;
			gap: 0 0.6rem;
			padding-top: 5.2rem;
		}
		.head > .emb {
			display: none;
		}
		.name {
			flex-basis: 100%;
		}
		.mini {
			position: absolute;
			right: 0.3rem;
			top: 0.1rem;
			width: 6rem;
			border-width: 4px;
			outline-width: 3px;
		}
		.burst {
			position: absolute;
			right: 0;
			bottom: -0.9rem;
			width: 4.8rem;
			font-size: 1.4rem;
			z-index: 1;
		}
		.tonight {
			padding: 1.1rem 1.2rem 0.8rem;
			gap: 0.6rem;
		}
		.clock span,
		.verdict span:not(.chip) {
			display: none;
		}
		.clock b {
			font-size: 1.15rem;
		}
		.nights {
			gap: 3px;
		}
		.nights small {
			display: none;
		}
		.nights li:is(:first-child, :last-child) small {
			display: block;
			justify-self: start;
		}
		.nights li:last-child small {
			justify-self: end;
		}
		.you {
			padding: 0.6rem 1.1rem;
			font-size: 0.82rem;
		}
		.log li {
			gap: 0.6rem;
			font-size: 0.86rem;
		}
		.got {
			width: 3.8rem;
			font-size: 1rem;
		}
	}
	/* A phone on its side: the fight beside the people. */
	@media (max-height: 500px) and (max-width: 960px) {
		.zone {
			grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr);
			gap: 0.7rem 1rem;
			padding: 0.5rem max(0.8rem, env(safe-area-inset-right)) max(0.85rem, env(safe-area-inset-bottom)) max(0.8rem, env(safe-area-inset-left));
		}
		.burst {
			width: 4.4rem;
			font-size: 1.25rem;
		}
		.mini {
			width: 7rem;
			border-width: 4px;
		}
		.tonight {
			padding: 0.9rem 1.2rem 0.7rem;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.bg {
			animation: none;
		}
	}
</style>
