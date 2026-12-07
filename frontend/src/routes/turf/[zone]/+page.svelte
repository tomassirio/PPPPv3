<script lang="ts">
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import { sparkline } from '#lib/turf.ts';
	import { sideName } from '#lib/names.ts';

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
</script>

<main>
	{#if error}<p class="down">{error}</p>{/if}
	{#if detail}
		{@const z = detail.zone}
		{@const any = z.magma + z.aqua > 0}
		<h1>{z.name}</h1>
		<p class="muted">
			Home ground: {#if z.sea}<span class="aqua">Aqua ×1.3</span> (sea){:else}<span class="magma">Magma ×1.15</span> (land){/if} ·
			{#if z.contested}contested{:else if z.holder}held by <span class={z.holder}>{sideName[z.holder]}</span>{:else}nobody yet{/if}
		</p>
		<p class="score">
			<b class="magma">Magma {z.magma.toFixed(1)}</b>{#if any} ({pct(z.share)}){/if} ·
			<b class="aqua">Aqua {z.aqua.toFixed(1)}</b>{#if any} ({pct(1 - z.share)}){/if}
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
