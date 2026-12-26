<script lang="ts">
	import { live } from '#lib/live.svelte.ts';
	import { closeGuide } from '#lib/whatnow.svelte.ts';
	import { whatNowLine } from '#lib/hostline.ts';
	import HostCard from '#lib/HostCard.svelte';

	// What now?: the brain's next story step for this save (guide/steps.yaml), said by the Pib's
	// side's host in the daily report's compact panel (HostCard).
	// bare: inside /play's dynamic panel, which is its frame.
	let { bare = false }: { bare?: boolean } = $props();
	const w = $derived(live.whatNow);
	const line = $derived(whatNowLine(w, live.hello?.me.side));
</script>

<section class="whatnow" class:bare aria-live="polite" aria-label="What now?">
	<HostCard {line} inline dismiss="Close What now?" ondismiss={() => closeGuide(w?.step)} />
</section>

<style>
	/* A short phone's strip: the line scrolls, the close button stays. */
	.whatnow :global(.say) {
		overflow: auto;
		max-height: min(8rem, 30cqh);
	}
	.whatnow.bare :global(.hc) {
		padding: 0;
		border: 0;
		border-radius: 0;
		background: none;
	}
	.whatnow.bare :global(.say) {
		max-height: none;
	}
</style>
