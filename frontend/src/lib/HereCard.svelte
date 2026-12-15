<script lang="ts">
	// /play's Here card: the zone you stand in, one line each for where you are, who holds it, how close
	// the next count is, and what playing here does (spec 2026-12-15-play-cards). The rules live on
	// /turf/rules; the zone's own page has its history and season points.
	import * as brain from '#lib/api.ts';
	import Badge from '#lib/Badge.svelte';
	import Odometer from '#lib/Odometer.svelte';
	import { countdown, direction, earnsHere, holderChip, lead, nearestAtRisk, verdict } from '#lib/turf.ts';

	let {
		turf,
		standing,
		run,
		share,
		nuz = '',
		nuzKind = '',
		now
	}: {
		turf: brain.Turf | null;
		standing: { zone: string; off: boolean } | null;
		run: brain.Run | null;
		share: brain.Shares | null;
		nuz?: string;
		nuzKind?: string;
		now: number;
	} = $props();

	const zone = $derived(turf && standing ? (turf.zones.find((z) => z.id === standing!.zone) ?? null) : null);
	const atRisk = $derived(turf && run ? nearestAtRisk(turf.zones, standing?.zone ?? null, run.side) : null);
	const sideName = (s: brain.Side) => (s === 'magma' ? 'Magma' : 'Aqua');
	const fmt = (n: number) => (Math.round(n * 10) / 10).toString();
</script>

<section class="card here" class:off={standing?.off} aria-label="Where you are">
	{#if zone && run}
		{@const chip = holderChip(zone)}
		{@const pct = Math.round(zone.share * 100)}
		{@const v = verdict(zone)}
		{@const earns = earnsHere(zone, run.side)}
		<div class="head">
			<a class="name" href="/turf/{zone.id}">{zone.name}</a>
			{#if zone.weight > 1}<span class="weight" title="Counts as {zone.weight} zones in the map share when the season closes">×{zone.weight}</span>{/if}
			<span class="holder" data-side={chip.side} class:contested={chip.text === 'Contested'}>{chip.text}</span>
		</div>
		{#if standing?.off}<p class="muted note">Not a turf zone · last in {zone.name}</p>{/if}
		{#if nuz}<p class="nuz" data-kind={nuzKind}>{nuz}</p>{/if}

		<div class="war">
			{#if zone.magma + zone.aqua > 0}
				<div class="split">
					<span class="ink" data-side="magma">Magma {pct}%</span>
					<span class="ink" data-side="aqua">{100 - pct}% Aqua</span>
				</div>
				<div class="bar" role="img" aria-label="Magma {pct}%, Aqua {100 - pct}%">
					<span class="m" style:width="{pct}%"></span><span class="a" style:width="{100 - pct}%"></span>
				</div>
			{/if}
			<p class="verdict">
				<b class="ink" data-side={v.side}>{v.short}</b>{#if v.count && turf}{' '}at the count <span class="muted">in {countdown(turf.nextTick, now)}</span>{/if}<span class="muted">, {v.rest}</span>
			</p>
		</div>

		<dl class="you">
			<dt>Playing here</dt>
			<dd>
				{#each earns.lines.filter((e) => e.pts) as e, i (e.label)}{#if i}<span class="dot">·</span>{/if}<span class="earn">{#if e.badge}<Badge n={e.badge} size={16} />{/if}{e.short} <b class="num">+{e.pts}</b></span>{/each}
				{#if earns.bonus}<span class="bonus" data-side={run.side} title="{earns.bonus.label}: every point you earn here">{earns.bonus.mult} {zone.sea ? 'at sea' : 'on land'}</span>{/if}
			</dd>
			<dt>You today</dt>
			<dd>
				{#if !share}<span class="muted">…</span>
				{:else if share.side === 0}<span class="muted">Nobody on {sideName(run.side)} has scored here today</span>
				{:else}<b class="num"><Odometer value={share.you} gain={false} /></b> <span class="muted">of {sideName(run.side)}'s {fmt(share.side)} here</span>{/if}
			</dd>
		</dl>
	{:else if standing?.off === true || (turf && !standing)}
		<p class="muted">{standing ? 'Not a turf zone' : 'Waiting for your game…'}</p>
	{:else}
		<p class="muted">Loading…</p>
	{/if}

	<div class="foot">
		{#if atRisk}
			{@const l = lead(atRisk)}
			{@const dir = standing ? direction(standing.zone, atRisk.id) : ''}
			<a class="risk" href="/turf/{atRisk.id}">
				<span class="muted">At risk nearby</span>
				<b>{atRisk.name}</b>
				<span class="ink" data-side={l.side}>{l.text}</span>{#if dir}<span class="muted">· {dir}</span>{/if}
				<span class="go" aria-hidden="true">→</span>
			</a>
		{:else if turf}
			<span class="muted">Nothing at risk near you.</span>
		{/if}
		<a class="rules" href="/turf/rules">How turf works</a>
	</div>
</section>

<style>
	.card {
		padding: 14px 16px;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.head {
		display: flex;
		align-items: center;
		gap: 8px;
		min-width: 0;
	}
	.name {
		flex: 1;
		min-width: 0;
		font-size: 1.3rem;
		font-weight: 700;
		color: var(--text);
		text-decoration: none;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.name:hover {
		text-decoration: underline;
	}
	.weight {
		flex: none;
		padding: 1px 7px;
		border-radius: 6px;
		border: 1px solid var(--border-strong);
		font-family: var(--font-label);
		font-size: 0.72rem;
		color: var(--text-2);
		cursor: help;
	}
	.holder {
		flex: none;
		padding: 2px 10px;
		border-radius: 999px;
		font-size: 0.75rem;
		font-weight: 700;
		color: var(--text-2);
		border: 1px solid var(--border-strong);
	}
	.holder[data-side] {
		color: var(--accent-tint);
		border-color: var(--accent);
		background: var(--accent-deep);
	}
	.holder.contested {
		color: var(--contested);
		border-color: var(--contested);
		background: var(--contested-deep);
	}
	.note,
	.nuz {
		margin: -6px 0 0;
		font-size: 0.8rem;
	}
	.nuz {
		font-weight: 600;
		color: var(--accent);
	}
	.nuz:is([data-kind='used'], [data-kind='encounter'], [data-kind='dupe'], [data-kind='noballs']) {
		color: var(--muted);
	}
	.nuz[data-kind='shiny'] {
		color: var(--gold);
	}
	.war {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.split {
		display: flex;
		justify-content: space-between;
		font-size: 0.85rem;
		font-weight: 700;
	}
	.bar {
		height: 8px;
		border-radius: 999px;
		overflow: hidden;
		display: flex;
		background: var(--sunk);
	}
	.bar .m {
		background: var(--magma);
	}
	.bar .a {
		background: var(--aqua);
	}
	.verdict {
		margin: 2px 0 0;
		font-size: 0.88rem;
		line-height: 1.35;
	}
	.verdict b:not([data-side]) {
		color: var(--text);
	}
	.you {
		margin: 0;
		padding-top: 12px;
		border-top: 1px solid var(--rule);
		display: grid;
		grid-template-columns: auto 1fr;
		gap: 8px 14px;
		font-size: 0.85rem;
		align-items: baseline;
	}
	.you dt {
		color: var(--muted);
	}
	.you dd {
		margin: 0;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 4px 6px;
		color: var(--text-2);
	}
	.you b {
		color: var(--text);
	}
	.earn {
		display: inline-flex;
		align-items: center;
		gap: 4px;
	}
	.dot {
		color: var(--muted);
	}
	.bonus {
		padding: 0 7px;
		border-radius: 999px;
		background: var(--accent-soft);
		color: var(--accent-tint);
		font-size: 0.75rem;
		font-weight: 700;
		cursor: help;
	}
	.foot {
		display: flex;
		align-items: center;
		gap: 10px;
		padding-top: 12px;
		border-top: 1px solid var(--rule);
		font-size: 0.8rem;
	}
	.risk {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 2px 6px;
		color: var(--text-2);
		text-decoration: none;
	}
	.risk b {
		color: var(--text);
	}
	.risk:hover b {
		text-decoration: underline;
	}
	.go {
		color: var(--accent-tint);
	}
	.foot > .muted {
		flex: 1;
	}
	.rules {
		flex: none;
		margin-left: auto;
		color: var(--accent-tint);
		font-weight: 600;
		text-decoration: none;
	}
	.rules:hover {
		text-decoration: underline;
	}
	/* Off a turf zone: the last zone dimmed by colour, not opacity, so its text keeps AA contrast. */
	.off :is(.name, .split span, .verdict b, .you dd, .you b) {
		color: var(--muted);
	}
	.off .bar {
		opacity: 0.5;
	}
</style>
