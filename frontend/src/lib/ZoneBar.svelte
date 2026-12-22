<script lang="ts">
	// A zone's own war bar: it splashes for the side whose points there just grew.
	import { untrack } from 'svelte';
	import type { Side, Zone } from './api.ts';
	import WarBar from './WarBar.svelte';

	let { zone }: { zone: Zone } = $props();
	const pct = $derived(Math.round(zone.share * 100));
	const any = $derived(zone.magma + zone.aqua > 0);
	let splash = $state<{ sides: Side[]; n: number }>({ sides: [], n: 0 });
	let last: Zone | undefined;
	$effect(() => {
		const [z, was] = [zone, last];
		last = z;
		const sides = was?.id === z.id ? (['magma', 'aqua'] as const).filter((s) => z[s] > was[s]) : [];
		if (sides.length) untrack(() => (splash = { sides, n: splash.n + 1 }));
	});
</script>

<WarBar magma={any ? pct : 0} aqua={any ? 100 - pct : 0} {splash} />
