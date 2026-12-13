<script lang="ts">
	import { onMount } from 'svelte';
	import * as brain from './api.ts';
	import Graveyard from './Graveyard.svelte';
	import { live } from './live.svelte.ts';
	import { me } from './mode.svelte.ts';
	import { areaLine } from './nuzlocke.ts';

	// Never Taxi beside the screen: the area you are in (what you may catch there; hidden with the
	// Nuzlocke page's setting) and (not compact) the Graveyard. Nicknames are the patched game's job.
	// The brain pushes the panel on change (live.nuzlocke); this reads the start and the Graveyard.
	let { compact = false }: { compact?: boolean } = $props();

	let view = $state<brain.NuzlockeView | null>(null);

	const load = () => brain.nuzlocke().then((v) => (view = v), () => {});
	onMount(load);
	$effect(() => {
		if (live.graves) load(); // somebody fainted: the Graveyard grew
	});

	const panel = $derived(me.mode !== 'nuzlocke' ? null : (live.nuzlocke ?? (view?.run.active && !view.run.clearedAt ? { status: view.status } : null)));
	const line = $derived(panel && me.areaHints ? areaLine(panel.status) : '');
</script>

{#if panel && (line || !compact)}
	<section class="nuz" class:compact aria-label="Never Taxi">
		{#if line}
			<p class="area" data-kind={panel.status.kind}>
				<span class="place">{panel.status.area}</span>
				<b>{line}</b>
			</p>
		{/if}
		{#if !compact && view}
			<details class="grave">
				<summary>Graveyard <span class="num">{view.graves.length}</span></summary>
				<Graveyard graves={view.graves} />
			</details>
		{/if}
	</section>
{/if}

<style>
	.nuz {
		display: grid;
		gap: 0.6rem;
		padding: 0.85rem 1rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
		box-sizing: border-box;
	}
	.compact {
		padding: 0.55rem 0.7rem;
		gap: 0.45rem;
	}
	p {
		margin: 0;
	}
	.area {
		display: grid;
		gap: 0.1rem;
	}
	.place {
		color: var(--muted);
		font-size: 0.75rem;
		text-transform: uppercase;
		letter-spacing: 0.06em;
	}
	.area b {
		font-size: 1rem;
	}
	.area[data-kind='free'] b,
	.area[data-kind='encounter'] b,
	.area[data-kind='shiny'] b,
	.area[data-kind='static'] b {
		color: var(--accent);
	}
	.area[data-kind='used'] b,
	.area[data-kind='dupe'] b {
		color: var(--text-2);
	}
	.grave summary {
		cursor: pointer;
		font-weight: 600;
	}
	.grave summary .num {
		color: var(--muted);
		font-weight: 400;
	}
	.grave[open] summary {
		margin-bottom: 0.5rem;
	}
</style>
