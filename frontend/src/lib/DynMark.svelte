<script lang="ts">
	// What rides the dynamic panel's ink: a Poké Ball for a battle, the holder's emblem here, else the kind's icon.
	import Ball from './Ball.svelte';

	let { kind, holder, small = false }: { kind: string; holder: string | null; small?: boolean } = $props();
	const k = $derived(small ? 0.42 : 1);
</script>

{#if kind === 'foe' || kind === 'advice'}<Ball id={4} size={Math.round(84 * k)} />
{:else if kind === 'here' && holder}<img src="/ui/{holder}-emblem.svg" alt="" width={Math.round(96 * k)} height={Math.round(96 * k)} />
{:else}
	<svg width={Math.round(72 * k)} height={Math.round(72 * k)} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
		{#if kind === 'learn'}<path d="M12 3l2.7 5.6 6.1.8-4.5 4.2 1.2 6.1L12 16.7l-5.5 3 1.2-6.1L3.2 9.4l6.1-.8Z" />
		{:else if kind === 'whatnow'}<circle cx="12" cy="12" r="9" /><path d="M9.5 9a2.5 2.5 0 0 1 4.8.8c0 1.7-2.3 2.2-2.3 3.7" /><circle cx="12" cy="17.5" r="0.6" fill="currentColor" />
		{:else if kind === 'link'}<path d="M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7" />
		{:else}<path d="M12 21s7-5.5 7-11a7 7 0 1 0-14 0c0 5.5 7 11 7 11Z" /><circle cx="12" cy="10" r="2.5" />{/if}
	</svg>
{/if}
