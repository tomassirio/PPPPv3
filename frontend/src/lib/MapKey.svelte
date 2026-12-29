<script lang="ts">
	// One mark of a map's key, drawn as the map draws it: the zone's colour and who stands on it.
	import { gravestone, noteItemIcon } from './api.ts';
	import MapSprite from './MapSprite.svelte';

	let { mark }: { mark: 'magma' | 'aqua' | 'rival' | 'close' | 'flips' | 'nobody' | 'caught' | 'dead' | 'away' | 'open' } = $props();
	const who = { magma: ['magma_m'], aqua: ['aqua_m'], rival: ['magma_m'], close: ['magma_m', 'aqua_m'], flips: ['archie'] };
	const people = $derived(mark in who ? who[mark as keyof typeof who] : []);
</script>

<span class="key" data-mark={mark} style:--gb="1" aria-hidden="true">
	{#each people as id, i (id)}<MapSprite {id} face={mark === 'close' ? (i ? 'left' : 'right') : 'down'} />{/each}
	{#if mark === 'dead'}<img src={gravestone} alt="" width="32" height="32" />{/if}
	{#if mark === 'caught'}<img src={noteItemIcon('Poké Ball')} alt="" width="36" height="36" />{/if}
</span>

<style>
	.key {
		--a: var(--map-magma);
		flex: none;
		display: inline-flex;
		align-items: flex-end;
		justify-content: center;
		width: 40px;
		height: 26px;
		overflow: hidden;
		box-sizing: border-box;
		border: 2px solid #14090f;
		background: var(--a);
	}
	[data-mark='aqua'] {
		--a: var(--map-aqua);
	}
	[data-mark='nobody'] {
		--a: var(--map-nobody);
	}
	[data-mark='rival'],
	[data-mark='flips'],
	[data-mark='close'] {
		background: linear-gradient(100deg, var(--map-magma) 48%, #14090f 48% 53%, var(--map-aqua) 53%);
	}
	[data-mark='close'] {
		border: 2px dashed var(--map-gold);
	}
	[data-mark='flips'] {
		border-color: var(--map-gold);
	}
	/* On a count that has the colour already. */
	:is([data-mark='caught'], [data-mark='dead'], [data-mark='away'], [data-mark='open']) {
		border: 0;
		background: none;
		overflow: visible;
	}
	img {
		image-rendering: pixelated;
	}
</style>
