<script lang="ts">
	import * as brain from '#lib/api.ts';
	import { grid, W } from '#lib/hoenn.ts';
	import { fightingOver, countdown, weatherMark } from '#lib/turf.ts';
	import { sideName } from '#lib/names.ts';

	let turf = $state<brain.Turf | null>(null);
	let error = $state('');
	let now = $state(Date.now());
	$effect(() => {
		const load = () => brain.turf().then((t) => ((turf = t), (error = '')), (e) => (error = e.message));
		load();
		const refresh = setInterval(load, 60_000);
		const tick = setInterval(() => (now = Date.now()), 1000);
		return () => {
			clearInterval(refresh);
			clearInterval(tick);
		};
	});
	const byId = $derived(new Map(turf?.zones.map((z) => [z.id, z]) ?? []));
	const cellClass = (id: string | undefined) => {
		const z = id ? byId.get(id) : undefined;
		if (!id) return 'cell none';
		const home = z ? (z.sea ? ' home-aqua' : ' home-magma') : '';
		if (z?.contested) return `cell contested${home}`;
		return `cell ${z?.holder ?? 'nobody'}${home}`;
	};
	const pct = (share: number) => `${Math.round(share * 100)}%`;
</script>

<main class="wide">
	<h1>Turf war</h1>
	{#if error}<p class="down">{error}</p>{/if}
	{#if turf}
		<p class="score">
			<b class="magma">{sideName.magma} {turf.held.magma}</b> ·
			<b class="aqua">{turf.held.aqua} {sideName.aqua}</b>
			<span class="muted">zones held</span>
		</p>
		<p class="muted">
			Weeks won: Magma {turf.weeks.magma} · Aqua {turf.weeks.aqua}{#if turf.weeks.draw} · {turf.weeks.draw} drawn{/if}
			· next count in {countdown(turf.nextTick, now)}
		</p>

		<!-- Decorative: the zone list below carries the same information for screen readers. -->
		<div class="map" style:--w={W} aria-hidden="true">
			{#each grid as row, y (y)}
				{#each row as id, x (x)}
					{#if id}
						{@const mark = weatherMark(byId.get(id))}
						<a class={cellClass(id)} href="/turf/{id}" title={byId.get(id)?.name ?? id} tabindex="-1">
							{#if mark}<span class="wx">{mark}</span>{/if}
						</a>
					{:else}
						<span class="cell none"></span>
					{/if}
				{/each}
			{/each}
		</div>
		<p class="legend muted">
			<span class="swatch magma-bg"></span> Magma <span class="swatch aqua-bg"></span> Aqua
			<span class="swatch contested"></span> Contested <span class="swatch nobody"></span> Nobody yet
			<br />
			<span class="swatch nobody home-aqua"></span> Aqua ×1.3 at sea
			<span class="swatch nobody home-magma"></span> Magma ×1.15 on land
			<br />
			<span class="wx-key">☀︎</span> Magma's drought · <span class="wx-key">☂︎</span> Aqua's rain, in the games on the zone's towns and routes
		</p>

		<h2>Fighting over</h2>
		<ul>
			{#each fightingOver(turf.zones) as z (z.id)}
				<li><a href="/turf/{z.id}">{z.name}</a> <span class="magma">{pct(z.share)}</span> / <span class="aqua">{pct(1 - z.share)}</span></li>
			{:else}
				<li class="muted">Nowhere yet: no zone has points from both sides.</li>
			{/each}
		</ul>

		<details>
			<summary>All zones</summary>
			<ul>
				{#each turf.zones as z (z.id)}
					<li>
						<a href="/turf/{z.id}">{z.name}</a>
						{#if z.contested}<span class="muted">contested</span>
						{:else if z.holder}<span class={z.holder}>{sideName[z.holder]}</span>
						{:else}<span class="muted">nobody</span>{/if}
						{#if z.weather}<span class="muted">· {z.weather === 'sun' ? 'drought' : 'rain'}</span>{/if}
					</li>
				{/each}
			</ul>
		</details>
	{/if}
	<p><a href="/team">Your team</a> · <a href="/">Home</a></p>
</main>

<style>
	.wide {
		max-width: 48rem;
	}
	.score {
		font-size: 1.25rem;
	}
	.map {
		display: grid;
		grid-template-columns: repeat(var(--w), 1fr);
		gap: 1px;
		margin: 1rem 0 0.5rem;
	}
	.cell {
		position: relative;
		aspect-ratio: 1;
	}
	/* Turf weather: bottom-right, so the home-ground dot (top-left) stays clear. */
	.wx {
		position: absolute;
		right: 6%;
		bottom: 0;
		font-size: 0.7rem;
		line-height: 1;
		color: #fff;
		text-shadow: 0 0 2px #000;
	}
	.none {
		background: none;
	}
	.nobody {
		background: var(--rule);
	}
	.cell.magma,
	.magma-bg {
		background: var(--magma);
	}
	.cell.aqua,
	.aqua-bg {
		background: var(--aqua);
	}
	.contested {
		background: repeating-linear-gradient(45deg, var(--magma) 0 3px, var(--aqua) 3px 6px);
	}
	/* Home ground: a dot in the bonus side's colour, ringed in ink so it reads on any holder colour. */
	.home-aqua,
	.home-magma {
		position: relative;
	}
	.home-aqua::after,
	.home-magma::after {
		content: '';
		position: absolute;
		top: 15%;
		left: 15%;
		width: 30%;
		height: 30%;
		border-radius: 50%;
		box-shadow: 0 0 0 1px var(--ink);
	}
	.home-aqua::after {
		background: var(--aqua);
	}
	.home-magma::after {
		background: var(--magma);
	}
	.swatch {
		display: inline-block;
		width: 0.8rem;
		height: 0.8rem;
		vertical-align: middle;
	}
	ul {
		padding-left: 1.2rem;
	}
	li {
		margin: 0.4rem 0;
	}
</style>
