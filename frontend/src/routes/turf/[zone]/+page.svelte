<script lang="ts">
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import { said, sparkline } from '#lib/turf.ts';

	let detail = $state<brain.ZoneDetail | null>(null);
	let error = $state('');
	$effect(() => {
		const id = page.params.zone ?? '';
		detail = null;
		error = '';
		let live = true; // a reply for the zone we just left is ignored
		const load = () =>
			brain.zone(id).then(
				(d) => {
					if (!live) return;
					detail = d;
					error = '';
				},
				(e) => {
					if (live) error = e.message;
				}
			);
		load();
		const t = setInterval(load, 30_000);
		return () => {
			live = false;
			clearInterval(t);
		};
	});
	const pct = (share: number) => `${Math.round(share * 100)}%`;
	const time = (at: string) => new Date(at).toLocaleString([], { weekday: 'short', hour: '2-digit', minute: '2-digit' });
	const chip = { contested: 'Contested', magma: 'Magma holds it', aqua: 'Aqua holds it', nobody: 'Nobody yet' };
</script>

<main>
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	{#if detail}
		{@const z = detail.zone}
		{@const state = z.contested ? 'contested' : (z.holder ?? 'nobody')}
		{@const shares = detail.days.map((d) => d.share)}
		{@const best = detail.top[0]?.points || 1}
		<header>
			<p class="crumb"><a href="/turf">Turf</a> › {z.name} · {z.sea ? 'sea, Aqua ×1.3' : 'land, Magma ×1.15'}</p>
			<div class="title">
				<h1>{z.name}</h1>
				<span class="chip {state === 'nobody' ? '' : state}">{chip[state]}</span>
			</div>
		</header>

		<!-- The frame takes the zone's state: Magma, Aqua, gold while contested. -->
		<section class="share" data-state={state}>
			{#if z.magma + z.aqua > 0}
				<div class="score">
					<span class="num ink" data-side="magma">{pct(z.share)}</span>
					<span class="label">MAGMA {z.magma.toFixed(1)} · AQUA {z.aqua.toFixed(1)}</span>
					<span class="num ink" data-side="aqua">{pct(1 - z.share)}</span>
				</div>
				<span class="bar" style:--m={z.share * 100}></span>
			{:else}
				<div class="score"><span class="num ink" data-side="magma">0%</span><span class="num ink" data-side="aqua">0%</span></div>
				<span class="bar empty"></span>
				<p class="muted">Nobody has played here yet. The first catch claims it.</p>
			{/if}
			{#if detail.days.length}
				<h2>Share, last {detail.days.length} days</h2>
				<svg viewBox="0 0 800 200" role="img" aria-label="Magma's and Aqua's share by day; between 45% and 55% the zone is contested">
					<rect x="0" y="90" width="800" height="20" class="band" />
					<line x1="0" x2="800" y1="90" y2="90" />
					<line x1="0" x2="800" y1="110" y2="110" />
					<text x="6" y="84">55% held</text>
					<text x="6" y="126">45%</text>
					<polyline class="m" points={sparkline(shares, 800, 200)} />
					<polyline class="a" points={sparkline(shares.map((s) => 1 - s), 800, 200)} />
				</svg>
			{/if}
		</section>

		<div class="lists">
			<section>
				<h2>Top this week</h2>
				{#each detail.top as t (t.pib)}
					<div class="top">
						<span class="who ink" data-side={t.side}>{t.name}</span>
						<span class="track"><span data-side={t.side} style:width="{(t.points / best) * 100}%"></span></span>
						<span class="num">{t.points.toFixed(1)}</span>
					</div>
				{:else}
					<p class="muted">Nobody has earned here this week.</p>
				{/each}
				{#if detail.top.length}<p class="muted small">Captain: {detail.top[0].name}</p>{/if}
			</section>
			<section>
				<h2>Live</h2>
				{#each detail.feed as e, i (i)}
					<div class="log">
						<span class="num muted">{time(e.at)}</span>
						<span><b class="ink" data-side={e.side}>{e.name}</b> {said(e.source)}</span>
						<span class="ink" data-side={e.side}>+{e.points.toFixed(1)}</span>
					</div>
				{:else}
					<p class="muted">Nothing yet.</p>
				{/each}
			</section>
		</div>
	{/if}
</main>

<style>
	main {
		max-width: 64rem;
		display: flex;
		flex-direction: column;
		gap: 1.25rem;
	}
	p {
		margin: 0;
	}
	.crumb {
		margin-bottom: 6px;
		font-size: 0.85rem;
		color: var(--muted);
	}
	.crumb a {
		color: var(--text-2);
	}
	.title {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 12px;
	}
	.share {
		padding: 1.25rem 1.4rem;
		border-radius: 14px;
		border: 1px solid var(--border);
		background: var(--panel);
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.share[data-state='magma'] {
		border-color: color-mix(in srgb, var(--magma) 50%, var(--border));
	}
	.share[data-state='aqua'] {
		border-color: color-mix(in srgb, var(--aqua) 50%, var(--border));
	}
	.share[data-state='contested'] {
		border-color: color-mix(in srgb, var(--contested) 50%, var(--border));
	}
	.score {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: 1rem;
	}
	.score .num {
		font-size: 1.75rem;
	}
	.bar.empty {
		background: var(--border);
	}
	svg {
		width: 100%;
		height: auto;
	}
	.band {
		fill: var(--contested);
		opacity: 0.12;
	}
	line {
		stroke: #4a4c6a;
		stroke-dasharray: 4 6;
	}
	text {
		fill: var(--muted);
		font: 12px var(--font-body);
	}
	polyline {
		fill: none;
		stroke-width: 4;
		stroke-linejoin: round;
	}
	polyline.m {
		stroke: var(--magma);
	}
	polyline.a {
		stroke: var(--aqua);
	}
	.lists {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 28px;
		padding-top: 14px;
		border-top: 1px solid var(--rule);
	}
	.lists section {
		display: flex;
		flex-direction: column;
		gap: 10px;
		min-width: 0;
	}
	.top {
		display: grid;
		grid-template-columns: 6rem 1fr 3rem;
		align-items: center;
		gap: 10px;
		font-size: 0.85rem;
	}
	.who {
		white-space: nowrap;
		font-weight: 700;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.track {
		height: 8px;
		border-radius: 4px;
		overflow: hidden;
		background: var(--bg);
	}
	.track span {
		display: block;
		height: 100%;
	}
	.track span {
		background: var(--accent);
	}
	.top .num {
		text-align: right;
		color: var(--text-2);
	}
	.small {
		font-size: 0.8rem;
	}
	.log {
		display: grid;
		grid-template-columns: 6.5rem 1fr auto;
		gap: 8px;
		font-size: 0.85rem;
		line-height: 1.4;
	}
	@media (max-width: 767px) {
		.lists {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
