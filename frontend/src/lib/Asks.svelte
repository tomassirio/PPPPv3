<script lang="ts">
	// What needs an answer, on a desktop's /play: a call for help, a full PC, and the Cable Club's invites
	// and invasions, which LinkPanel puts in dock. They head the right column and push its panels down.
	import { slide } from 'svelte/transition';
	import { asks } from './alerts.ts';
	import { effects } from './calm.svelte.ts';
	import { live } from './live.svelte.ts';
	import BubbleNotice from './BubbleNotice.svelte';

	let { dock = $bindable() }: { dock?: HTMLElement } = $props();
</script>

<div class="asks" aria-live="polite">
	<div bind:this={dock}></div>
	{#each live.bubbles.filter(asks) as b (b.key)}
		<div class="ask" transition:slide={{ duration: effects.calm ? 0 : 320 }}><BubbleNotice {b} /></div>
	{/each}
</div>

<style>
	.asks {
		flex-shrink: 0;
		display: flex;
		flex-direction: column;
	}
	/* Space as padding, so a notice's slide opens and closes it too. */
	.ask {
		padding-bottom: 12px;
	}
</style>
