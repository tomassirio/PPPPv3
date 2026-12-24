<script lang="ts">
	// Phones (portrait): the one zone card, under the pad. Where you are, what the next count does there,
	// the time left and the zone's bar.
	import type { Snippet } from 'svelte';
	import type { Zone } from './api.ts';
	import CountRing from './CountRing.svelte';
	import ZoneBar from './ZoneBar.svelte';
	import { countdown, holderChip, verdict } from './turf.ts';

	let {
		zone,
		label,
		off = false,
		tick,
		now,
		nuz = '',
		nuzKind = '',
		faces
	}: { zone: Zone | null; label: string; off?: boolean; tick: string | undefined; now: number; nuz?: string; nuzKind?: string; faces?: Snippet } = $props();

	const chip = $derived(zone && !off ? holderChip(zone) : null);
	const v = $derived(zone ? verdict(zone) : null);
	const pct = $derived(zone ? Math.round(zone.share * 100) : 0);
</script>

<svelte:element this={zone ? 'a' : 'div'} class="zone" data-side={!off ? (v?.side ?? undefined) : undefined} href={zone ? `/turf/${zone.id}` : undefined}>
	{#if chip?.side}<img src="/ui/{chip.side}-emblem.svg" alt={chip.text} width="34" height="34" />{/if}
	<span class="rows">
		<span class="row">
			<b class="name">{label}</b>
			{#if zone && !off && zone.weight > 1}<span class="weight" title="Counts as {zone.weight} zones in the map share">×{zone.weight}</span>{/if}
			{@render faces?.()}
			<span class="grow"></span>
			{#if nuz}<span class="end chip nuz" data-kind={nuzKind}>{nuz}</span>
			{:else if off}<span class="end muted">Not a turf zone</span>
			{:else if v}<b class="end ink" data-side={v.side}>{v.short}</b>{/if}
		</span>
		{#if zone && !off}
			<span class="row">
				<CountRing {tick} {now} size={18} />
				<span class="num left">{tick ? countdown(tick, now) : '…'}</span>
				{#if zone.magma + zone.aqua > 0}<b class="num ink" data-side="magma">{pct}%</b>{/if}
				<span class="bar"><ZoneBar {zone} /></span>
				{#if zone.magma + zone.aqua > 0}<b class="num ink" data-side="aqua">{100 - pct}%</b>{/if}
			</span>
		{/if}
	</span>
</svelte:element>

<style>
	.zone {
		box-sizing: border-box;
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 7px 12px;
		border-radius: 12px;
		background: var(--panel);
		border: 1px solid var(--border);
		color: var(--text);
		font-size: 0.78rem;
		text-decoration: none;
		white-space: nowrap;
	}
	/* The side ahead here colours the whole card. */
	.zone[data-side] {
		background: color-mix(in srgb, var(--accent) 24%, var(--panel));
		border-color: color-mix(in srgb, var(--accent) 60%, transparent);
	}
	.rows {
		flex: 1;
		min-width: 0;
		display: grid;
		gap: 4px;
	}
	.row {
		display: flex;
		align-items: center;
		gap: 7px;
		min-width: 0;
	}
	.name {
		font-size: 0.95rem;
	}
	.name,
	.end {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.end {
		flex: 0 1 auto;
	}
	.name {
		flex: 0 2 auto;
	}
	.grow,
	.bar {
		flex: 1;
	}
	.bar {
		--war-h: 10px;
		min-width: 40px;
	}
	.left {
		color: var(--text-2);
	}
	.nuz {
		flex-shrink: 20; /* the place's name stays whole */
		display: block; /* a flex chip cuts its text without the … */
		padding: 0.1rem 0.5rem;
		font-size: 0.7rem;
	}
	.nuz[data-kind='free'] {
		border-color: color-mix(in srgb, var(--ok) 55%, transparent);
		color: var(--ok);
	}
	.nuz[data-kind='used'],
	.nuz[data-kind='encounter'],
	.nuz[data-kind='dupe'],
	.nuz[data-kind='noballs'] {
		color: var(--muted);
	}
	.nuz[data-kind='shiny'] {
		border-color: color-mix(in srgb, var(--gold) 55%, transparent);
		color: var(--gold);
	}
	.weight {
		padding: 0 5px;
		border-radius: 5px;
		border: 1px solid var(--border-strong);
		font-size: 0.7rem;
		color: var(--text-2);
	}
	@media (max-height: 760px) {
		.row + .row {
			display: none;
		}
		.zone {
			padding-block: 0;
		}
		img {
			width: 28px;
			height: 28px;
		}
	}
</style>
