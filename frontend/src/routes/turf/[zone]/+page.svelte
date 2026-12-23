<script lang="ts">
	// A zone's own page (turf-screens spec): the place itself, a screen of its map off the cartridge in
	// its holder's colours; tonight's count and who led at each one before; what you can do there; who has.
	import { inkOf } from '#lib/tones.svelte.ts';
	import { page } from '$app/state';
	import Badge from '#lib/Badge.svelte';
	import CountRing from '#lib/CountRing.svelte';
	import EarnIcon from '#lib/EarnIcon.svelte';
	import WarBar from '#lib/WarBar.svelte';
	import ZoneActs from '#lib/ZoneActs.svelte';
	import * as brain from '#lib/api.ts';
	import { H, W } from '#lib/hoenn.ts';
	import { centreOf } from '#lib/marks.ts';
	import { atCount, clock, earnsHere, ink, oneMore, painted, said, shapes, shortDate } from '#lib/turf.ts';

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
	let scene = $state(true); // the picture loaded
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
		scene = true;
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
	const kinds = { catch: 'catch', trainer: 'trainer', invasion: 'trainer', ghost: 'ghost' } as const;
	const kindOf = (source: string) => (source in kinds ? kinds[source as keyof typeof kinds] : null);
</script>

<svelte:head><title>{detail ? `${detail.zone.name} · Turf` : 'Zone · Turf'} · PPPPv3</title></svelte:head>

<main class="zone">
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	{#if detail && z && zi && v}
		{@const pin = centreOf(z.id)}
		{@const shape = shapes[z.id]}
		{@const best = detail.top[0]?.points || 1}
		<div class="side frame-room">
			<section class="framed edge place" data-side={z.holder ?? undefined} aria-labelledby="zone-name">
				<div class="scene" class:none={!scene}>
					{#key z.id + painted(z)}<img src={brain.zoneScene(z.id, painted(z))} alt="{z.name} in the game" onerror={() => (scene = false)} />{/key}
					<a class="back" href="/turf">‹ Turf map</a>
					{#if shape}
						<a class="mini" href="/turf" aria-label="{z.name} on the turf map">
							<img src={brain.regionMap} alt="" />
							<svg viewBox="0 0 {W} {H}" aria-hidden="true">
								<path d={shape.outline} />
								{#if pin}<circle cx={pin.x + 0.5} cy={pin.y + 0.5} r="1.6" />{/if}
							</svg>
						</a>
					{/if}
				</div>
				<div class="who">
					{#if z.holder}<span class="emb" data-side={z.holder} aria-hidden="true"></span>{/if}
					<div>
						<h1 id="zone-name">{z.name}</h1>
						<p>
							{#if z.holder}<b class="ink" data-side={z.holder}>{name(z.holder)} holds</b>{#if z.nights}<span class="muted">for {z.nights} {z.nights === 1 ? 'night' : 'nights'}</span>{/if}
							{:else}<b class="muted">Nobody holds it</b>{/if}
						</p>
					</div>
					{#if z.weight > 1 || z.jackpot}<span class="weight" class:jackpot={z.jackpot}>Counts ×{z.weight}</span>{/if}
				</div>
			</section>

			{#if earns && run}
				<section class="framed panel do" aria-label="What you can do here">
					<h2>One more for {name(run.side)}</h2>
					<ZoneActs {acts} side={run.side} />
					{#if badge || earns.bonus}
						<ul class="extra">
							{#if badge}<li><Badge n={badge.badge!} size={24} /><span>{badge.label}</span><b class="num">+{badge.pts}</b></li>{/if}
							{#if earns.bonus}<li data-side={run.side}><EarnIcon kind={z.sea ? 'sea' : 'land'} size={24} /><span>{earns.bonus.label}, all points</span><b class="num ink" data-side={run.side}>{earns.bonus.mult}</b></li>{/if}
						</ul>
					{/if}
				</section>
				{#if mine}
					<section class="framed panel you" data-side={run.side} aria-label="What you earned here">
						<h2>You here</h2>
						{#each [['Today', mine.you, mine.side], ['This week', mine.weekYou, mine.weekSide]] as [label, you, team] (label)}
							<div class="part">
								<span class="muted">{label}</span>
								<i aria-hidden="true"><i style:width="{+team ? Math.min(100, (+you / +team) * 100) : 0}%"></i></i>
								<span><b class="num">{pts(+you)}</b> <span class="muted">of {name(run.side)}'s {pts(+team)}</span></span>
							</div>
						{/each}
					</section>
				{/if}
			{/if}
		</div>

		<div class="main">
			<section class="framed panel tonight" class:contested={zi.contested} aria-label="Tonight's count">
				<div class="now">
					<div class="verdict">
						<b class="ink" data-side={v.side ?? undefined}>{v.short}</b>
						<span class="muted">{v.rest}</span>
						{#if zi.contested}<span class="chip">Contested</span>{/if}
					</div>
					{#if turf}
						<div class="clock"><CountRing tick={turf.nextTick} {now} size={38} /><p><b class="num">{clock(turf.nextTick, now)}</b><span class="muted">to the count</span></p></div>
					{/if}
				</div>
				<div class="ends num">
					<b class="ink" data-side="magma">Magma {pts(zi.magma)}</b>
					<b class="ink" data-side="aqua">{pts(zi.aqua)} Aqua</b>
				</div>
				<div class="bar" role="img" aria-label="At the count Magma {pts(zi.magma)} points, Aqua {pts(zi.aqua)} points">
					<WarBar magma={zi.share === null ? 0 : zi.share * 100} aqua={zi.share === null ? 0 : (1 - zi.share) * 100} splash={{ sides: [], n: 0 }} />
				</div>

				{#if detail.days.length}
					<h2>Last {detail.days.length} {detail.days.length === 1 ? 'count' : 'counts'}</h2>
					<ol class="nights">
						{#each detail.days as d (d.tick)}
							<li title="{shortDate(d.tick)}: Magma {pct(d.share)}, Aqua {pct(1 - d.share)}. {d.holder ? `${name(d.holder)} took it` : 'Nobody took it'}">
								<span class="col" aria-hidden="true"><i data-side="aqua" style:flex-grow={1 - d.share}></i><i data-side="magma" style:flex-grow={d.share}></i></span>
								{#if d.holder}<span class="emb" data-side={d.holder} aria-hidden="true"></span>{:else}<span class="nobody" aria-hidden="true">–</span>{/if}
								<small class="muted">{shortDate(d.tick)}</small>
								<span class="sr-only">Magma {pct(d.share)}, {d.holder ? `${name(d.holder)} took it` : 'nobody took it'}</span>
							</li>
						{/each}
					</ol>
				{/if}
			</section>

			<div class="pair">
				<section class="framed panel log" aria-label="Activity">
					<h2>Activity</h2>
					{#if feed.length}
						<ul>
							{#each feed as e (e.id)}
								{@const kind = kindOf(e.source)}
								<li>
									<span class="ico" aria-hidden="true">{#if kind}<EarnIcon {kind} size={22} />{:else}<i class="dot" data-side={e.side}></i>{/if}</span>
									<span class="what"><b class="ink" data-side={e.side} style:color={inkOf(e)}>{e.name}</b> {said(e.source)}</span>
									<span class="muted when">{time(e.at)}</span>
									<b class="num ink" data-side={e.side}>+{pts(e.points)}</b>
								</li>
							{/each}
							{#if more && feed.length >= 50}
								<li><button type="button" onclick={loadOlder} disabled={loading}>{loading ? 'Loading…' : 'Load older'}</button></li>
							{/if}
						</ul>
					{:else}
						<p class="muted">Nobody has done anything here yet.</p>
					{/if}
				</section>
				<section class="framed panel top" aria-label="Top this week">
					<h2>Top this week</h2>
					{#if detail.top.length}
						<ol>
							{#each detail.top as t, n (t.pib)}
								<li>
									<span class="num rank" class:first={n === 0}>{n + 1}</span>
									<a class="ink" href="/trainer/{t.pib}" data-side={t.side} style:color={inkOf(t)}>{t.name}</a>
									<b class="num">{pts(t.points)}</b>
									<i class="track" aria-hidden="true"><i data-side={t.side} style:width="{(t.points / best) * 100}%"></i></i>
								</li>
							{/each}
						</ol>
					{:else}
						<p class="muted">No points here this week. The first catch puts you on top.</p>
					{/if}
				</section>
			</div>
		</div>
	{:else if !error}
		<p class="muted" role="status">Loading zone…</p>
	{/if}
</main>

<style>
	.zone {
		display: grid;
		grid-template-columns: 27rem minmax(0, 1fr);
		gap: 0.85rem;
		max-width: 1640px;
		padding: 1rem 1.25rem 1.1rem;
	}
	.down {
		grid-column: 1 / -1;
	}
	p,
	ul,
	ol {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	h2 {
		margin: 0;
		font-size: 1rem;
	}
	.side,
	.main {
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
		min-width: 0;
		min-height: 0;
	}
	.panel {
		display: flex;
		flex-direction: column;
		gap: 0.7rem;
		padding: 0.95rem 1.1rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
	}

	/* The place: a game screen of it, its corner of Hoenn, whose it is. */
	.place {
		border-radius: 16px;
		border: 1px solid color-mix(in srgb, var(--accent) 60%, var(--border));
		background: linear-gradient(0deg, var(--panel), color-mix(in srgb, var(--accent) 26%, var(--panel)));
		overflow: hidden;
	}
	.place:not([data-side]) {
		border-color: var(--border);
		background: var(--panel);
	}
	.scene {
		position: relative;
		aspect-ratio: 3 / 2;
		background: var(--sunk);
	}
	:global(:root[data-frame]) .scene {
		aspect-ratio: 5 / 3; /* gives back the height the frame takes */
	}
	.scene.none {
		aspect-ratio: 3 / 1.1;
	}
	.scene.none > img {
		display: none;
	}
	.scene > img {
		display: block;
		width: 100%;
		height: 100%;
		image-rendering: pixelated;
		animation: in 400ms ease-out;
	}
	@keyframes in {
		from {
			opacity: 0;
		}
	}
	.back {
		position: absolute;
		left: 10px;
		top: 10px;
		padding: 5px 13px;
		border-radius: 999px;
		background: rgb(8 13 22 / 0.88);
		color: #fff;
		font-size: 0.85rem;
		font-weight: 600;
		text-decoration: none;
	}
	.back:hover {
		background: rgb(8 13 22);
	}
	.mini {
		position: absolute;
		right: 10px;
		bottom: 10px;
		width: 34%;
		aspect-ratio: 28 / 15;
		border-radius: 8px;
		overflow: hidden;
		border: 2px solid rgb(8 13 22 / 0.9);
		box-shadow: 0 4px 14px rgb(0 0 0 / 0.5);
	}
	.mini > * {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
	}
	.mini img {
		image-rendering: pixelated;
		filter: brightness(0.75);
	}
	.mini path {
		fill: rgb(255 255 255 / 0.55);
		stroke: #fff;
		stroke-width: 0.2;
	}
	.mini circle {
		fill: none;
		stroke: var(--gold);
		stroke-width: 0.45;
	}
	.who {
		display: flex;
		align-items: center;
		gap: 0.8rem;
		padding: 0.8rem 1.1rem 0.9rem;
	}
	.who > div {
		flex: 1;
		min-width: 0;
	}
	.who .emb {
		--s: 46px;
	}
	.who p {
		display: flex;
		gap: 0.4rem;
		font-size: 0.92rem;
		white-space: nowrap;
	}
	h1 {
		font-size: 1.55rem;
		line-height: 1.2;
	}
	.weight {
		font-family: inherit;
		font-size: 0.78rem;
		font-weight: 700;
		padding: 3px 9px;
	}

	.extra {
		display: grid;
		gap: 0.45rem;
		font-size: 0.86rem;
	}
	.extra li {
		display: flex;
		align-items: center;
		gap: 0.6rem;
	}
	.extra b {
		margin-left: auto;
		font-size: 1rem;
	}
	.part {
		display: grid;
		grid-template-columns: 4.6rem minmax(0, 1fr) auto;
		align-items: center;
		gap: 0.75rem;
		font-size: 0.86rem;
	}
	.part b {
		font-size: 1.05rem;
	}
	.part i,
	.track {
		display: block;
		height: 7px;
		border-radius: 999px;
		background: var(--border);
		overflow: hidden;
	}
	.part i i,
	.track i {
		display: block;
		height: 100%;
		border-radius: inherit;
		background: var(--accent);
	}

	.now {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
	}
	.verdict {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0 0.6rem;
	}
	.verdict b {
		font-size: 1.5rem;
		letter-spacing: -0.02em;
	}
	.chip {
		padding: 1px 10px;
		border-radius: 999px;
		border: 1px dashed var(--contested);
		color: var(--contested);
		font-size: 0.78rem;
		font-weight: 700;
	}
	.clock {
		display: flex;
		align-items: center;
		gap: 0.6rem;
	}
	.clock p {
		display: grid;
		font-size: 0.78rem;
	}
	.clock b {
		font-size: 1.25rem;
		line-height: 1.15;
	}
	.ends {
		display: flex;
		justify-content: space-between;
		margin-bottom: -0.35rem;
	}
	.bar {
		--war-h: 18px;
		margin-bottom: 0.5rem;
	}

	/* Each count a column in both inks, its taker's emblem under it. */
	.nights {
		display: flex;
		gap: 6px;
	}
	.nights li {
		flex: 1;
		min-width: 0;
		display: grid;
		justify-items: center;
		align-content: start;
		gap: 4px;
	}
	.nights .emb {
		--s: 18px;
	}
	.nights small {
		font-size: 0.72rem;
		white-space: nowrap;
	}
	.nobody {
		height: 18px;
		line-height: 18px;
		color: var(--muted);
	}
	.col {
		width: 100%;
		height: clamp(70px, 13dvh, 130px);
		display: flex;
		flex-direction: column;
		gap: 2px;
		border-radius: 7px;
		overflow: hidden;
		background: var(--sunk);
	}
	.col i {
		flex: 0 0 0;
		background: var(--accent);
	}

	.pair {
		display: grid;
		grid-template-columns: minmax(0, 1.7fr) minmax(0, 1fr);
		gap: 0.85rem;
		min-height: 0;
	}
	.log li {
		display: flex;
		align-items: center;
		gap: 0.7rem;
		min-height: 38px;
		font-size: 0.88rem;
		border-bottom: 1px solid var(--rule);
	}
	.log li:last-child {
		border: 0;
	}
	.ico {
		width: 22px;
		display: grid;
		place-items: center;
		flex: none;
	}
	.dot {
		width: 9px;
		height: 9px;
		border-radius: 50%;
		background: var(--accent);
	}
	.what {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.when {
		font-size: 0.8rem;
		white-space: nowrap;
	}
	.log li > b {
		min-width: 2.6rem;
		text-align: right;
	}
	.top ol {
		display: grid;
		gap: 0.7rem;
	}
	.top li {
		display: grid;
		grid-template-columns: 1.2rem minmax(0, 1fr) auto;
		gap: 4px 0.5rem;
		font-size: 0.9rem;
	}
	.top a {
		font-weight: 600;
		text-decoration: none;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.top a:hover {
		text-decoration: underline;
	}
	.rank {
		color: var(--muted);
	}
	.rank.first {
		color: var(--gold);
	}
	.track {
		grid-column: 2 / -1;
	}

	/* Desktop: one screen; only the lists scroll. */
	@media (min-width: 1151px) {
		.zone {
			height: 100%;
			min-height: 0;
			box-sizing: border-box;
			grid-template-rows: minmax(0, 1fr);
		}
		.side {
			overflow-y: auto;
			scrollbar-width: none;
		}
		.side > * {
			flex: none;
		}
		.pair {
			flex: 1;
		}
		.pair .panel {
			min-height: 0;
		}
		.pair :is(ul, ol) {
			min-height: 0;
			overflow-y: auto;
			padding-right: 0.4rem;
			scrollbar-width: thin;
			scrollbar-color: var(--border-strong) transparent;
		}
	}
	@media (min-width: 1151px) and (max-height: 880px) {
		.zone {
			grid-template-columns: 21rem minmax(0, 1fr);
		}
		h1 {
			font-size: 1.25rem;
		}
		.who .emb {
			--s: 38px;
		}
		.who {
			gap: 0.6rem;
			padding-inline: 0.8rem;
		}
		.who p {
			font-size: 0.8rem;
		}
	}
	@media (max-width: 1150px) {
		.zone {
			grid-template-columns: minmax(0, 1fr);
		}
		/* One column: the place, tonight, then what you can do about it. */
		.side,
		.main {
			display: contents;
		}
		.tonight {
			order: 1;
		}
		.do {
			order: 2;
		}
		.you {
			order: 3;
		}
		.pair {
			order: 4;
		}
	}
	@media (max-width: 767px) and (min-height: 501px) {
		.zone {
			gap: 0.65rem;
			padding: 0.65rem max(0.75rem, env(safe-area-inset-right)) max(1rem, env(safe-area-inset-bottom)) max(0.75rem, env(safe-area-inset-left));
		}
		.pair {
			grid-template-columns: minmax(0, 1fr);
		}
		.top {
			order: -1;
		}
		.verdict b {
			font-size: 1.2rem;
		}
		.nights {
			gap: 4px;
		}
		.nights small {
			display: none;
		}
		.nights li:is(:first-child, :last-child) small {
			display: block;
		}
		.nights li {
			justify-items: stretch;
		}
		.nights li > :not(.col) {
			justify-self: center;
		}
	}
	@media (max-height: 500px) and (max-width: 960px) {
		.zone {
			grid-template-columns: minmax(14rem, 0.85fr) minmax(0, 1.25fr);
			gap: 0.65rem;
			padding: 0.5rem max(0.8rem, env(safe-area-inset-right)) max(0.85rem, env(safe-area-inset-bottom)) max(0.8rem, env(safe-area-inset-left));
		}
		.side,
		.main {
			display: flex;
		}
		.tonight,
		.do,
		.you,
		.pair {
			order: 0;
		}
		.panel {
			padding: 0.7rem 0.85rem;
			gap: 0.55rem;
		}
		.pair {
			grid-template-columns: minmax(0, 1fr);
		}
		h1 {
			font-size: 1.2rem;
		}
		.who {
			padding: 0.6rem 0.8rem;
			gap: 0.6rem;
		}
		.who .emb {
			--s: 36px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.scene > img {
			animation: none;
		}
	}
</style>
