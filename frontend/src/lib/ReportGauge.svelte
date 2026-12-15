<script lang="ts">
	// The daily report's turf war gauge: tonight's count as the war bar (WarBar), Magma's ink from the
	// left, Aqua's from the right. It opens on the share after the tick before and fills to tonight's
	// as the line is spoken (the side that grew splashes); reduced motion: tonight's share, still.
	import type { Side } from './api.ts';
	import WarBar from './WarBar.svelte';
	import Odometer from './Odometer.svelte';

	let { from, to, zones, grew }: { from: Record<Side, number>; to: Record<Side, number>; zones: Record<Side, number>; grew: Side[] } = $props();

	const still = typeof matchMedia !== 'undefined' && matchMedia('(prefers-reduced-motion: reduce)').matches;
	// svelte-ignore state_referenced_locally
	let shown = $state(still ? to : from);
	let splash = $state<{ sides: Side[]; n: number }>({ sides: [], n: 0 });
	$effect(() => {
		if (still) return;
		const id = setTimeout(() => {
			shown = to;
			splash = { sides: grew, n: 1 };
		}, 450); // a beat after the bar shows: the count lands while the line is read
		return () => clearTimeout(id);
	});
	const zonesText = (n: number) => `${n} zone${n === 1 ? '' : 's'}`;
</script>

<div class="gauge" role="img" aria-label="Map share tonight: Magma {to.magma}%, {zonesText(zones.magma)}; Aqua {to.aqua}%, {zonesText(zones.aqua)}">
	<span class="side magma" aria-hidden="true"><b class="num"><Odometer value={shown.magma} gain={false} />%</b><small>{zonesText(zones.magma)}</small></span>
	<span class="bar" aria-hidden="true"><WarBar magma={shown.magma} aqua={shown.aqua} {splash} /></span>
	<span class="side aqua" aria-hidden="true"><b class="num"><Odometer value={shown.aqua} gain={false} />%</b><small>{zonesText(zones.aqua)}</small></span>
</div>

<style>
	.gauge {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 12px;
		padding: 10px 14px;
		border-radius: 14px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.bar {
		--war-h: 14px;
	}
	.side {
		display: flex;
		flex-direction: column;
		line-height: 1.1;
	}
	.side.aqua {
		align-items: flex-end;
	}
	.side b {
		font-family: var(--font-label);
		font-size: 1.05rem;
		font-variant-numeric: tabular-nums;
	}
	.magma b {
		color: var(--magma-tint);
	}
	.aqua b {
		color: var(--aqua-tint);
	}
	.side small {
		font-size: 0.72rem;
		color: var(--muted);
	}
	@media (max-width: 767px) {
		.gauge {
			gap: 8px;
			padding: 8px 10px;
		}
		.bar {
			--war-h: 12px;
		}
		.side b {
			font-size: 0.95rem;
		}
	}
</style>
