<script lang="ts">
	// Every bubble on screen (canvas SlateNotifyDesk, SlateNotifyPhone): alerts, titles, server-first
	// catches, records, and on /play the earnings toasts and chat lines that pinged you. Two at most in
	// total, newest on top. Each is the daily report's panel, compact (HostCard): the viewer's side's
	// host says the news (hostline.ts), the card's line as small print, one action; an 8 s fuse along
	// the bottom that hover or focus holds (CSS: its animationend drops the bubble, so no timers to
	// clear). Top right on a desktop; on a phone over the top of the game, never over the pad.
	import { live } from './live.svelte.ts';
	import { toastLine } from './hostline.ts';
	import HostCard from './HostCard.svelte';
</script>

<div class="bubbles" aria-live="polite">
	{#each live.bubbles as b (b.key)}
		{@const l = toastLine(b, live.hello?.me.side)}
		<div class="bubble" role="status">
			<HostCard line={l} small={l.small} fuse onfuse={() => live.drop(b.key)} ondismiss={() => live.drop(b.key)}>
				{#snippet actions()}
					{#if b.href && b.action}<a class="button primary act" href={b.href} onclick={() => live.drop(b.key)}>{b.action}</a>{/if}
				{/snippet}
			</HostCard>
		</div>
	{/each}
</div>

<style>
	.bubbles {
		position: fixed;
		top: 56px;
		right: 24px;
		z-index: 30;
		display: flex;
		flex-direction: column;
		gap: 8px;
		width: min(400px, calc(100vw - 24px));
		pointer-events: none;
	}
	.bubble {
		pointer-events: auto;
	}
	/* A phone: under the top bar, which on /play is the top of the game. */
	@media (max-width: 767px) {
		.bubbles {
			top: calc(62px + env(safe-area-inset-top));
			right: max(12px, env(safe-area-inset-right));
		}
	}
	/* A landscape phone: over the top of the game in the middle, never over the pad's columns. */
	@media (pointer: coarse) and (max-height: 500px) {
		.bubbles {
			top: max(6px, env(safe-area-inset-top));
			left: 50%;
			right: auto;
			translate: -50% 0;
			width: min(320px, 46vw);
		}
	}
</style>
