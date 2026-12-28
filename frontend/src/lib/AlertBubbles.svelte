<script lang="ts">
	// The bubbles on screen (spec 2026-12-22-play-notifications): alerts, server-first catches, records,
	// gifts and chat lines that pinged you, newest on top. Each is the daily report's panel, compact
	// (HostCard): the viewer's side's host says the news (hostline.ts), the card's line as small print,
	// one action; an 8 s fuse along the bottom that hover or focus holds (CSS: its animationend drops the
	// bubble, so no timers to clear). What needs you (asks) has no fuse, and on /play its own place
	// (Asks); news on a desktop's /play is a line in the chat log instead. Top right on a desktop; on a
	// phone a slim pill under the top bar that a swipe puts away.
	import { page } from '$app/state';
	import { asks } from './alerts.ts';
	import { live } from './live.svelte.ts';
	import { toastLine } from './hostline.ts';
	import { swipe } from './swipe.ts';
	import HostCard from './HostCard.svelte';

	const shown = $derived(page.url.pathname === '/play' ? live.bubbles.filter((b) => !asks(b)) : live.bubbles);
</script>

<div class="bubbles" aria-live="polite">
	{#each shown as b (b.key)}
		{@const l = toastLine(b, live.hello?.me.side)}
		<div class="bubble" role="status" {@attach swipe(() => live.drop(b.key), 'up')}>
			<HostCard line={l} small={l.small} fuse={!asks(b)} onfuse={() => live.drop(b.key)} ondismiss={() => live.drop(b.key)}>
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
	/* A phone: slim, single-line pill anchored at the top bar so it never blocks the GBA screen. */
	@media (max-width: 767px), (pointer: coarse) and (max-height: 500px) {
		.bubbles {
			top: calc(54px + env(safe-area-inset-top)); /* the top bar (46px under the safe area) and a gap */
			left: 50%;
			right: auto;
			translate: -50% 0;
			width: min(380px, calc(100vw - 16px));
			gap: 5px;
		}
		.bubbles :global(.hc) {
			padding: 7px 10px 9px;
			border-radius: 12px;
			gap: 6px;
		}
		.bubbles :global(.hc .row) {
			align-items: center;
			gap: 8px;
		}
		.bubbles :global(.hc .frame) {
			width: 32px;
			height: 32px;
			border-radius: 8px;
		}
		.bubbles :global(.hc .say) {
			padding: 0;
			border: 0;
			background: none;
			gap: 2px;
		}
		.bubbles :global(.hc .pointer),
		.bubbles :global(.hc .head .who),
		.bubbles :global(.hc .small) {
			display: none;
		}
		.bubbles :global(.hc .text) {
			font-size: 0.8rem;
			line-height: 1.25;
		}
		.bubbles :global(.hc .acts) {
			padding-left: 40px;
		}
		.bubbles :global(.hc .acts .button) {
			min-height: 32px;
			padding: 0 10px;
			font-size: 0.76rem;
		}
	}
	/* Fullscreen: the top bar sits on the cutout instead of under it (+layout.svelte), so no inset. */
	@media (display-mode: fullscreen) and (max-width: 767px) {
		.bubbles {
			top: calc(var(--bar, 46px) + 8px);
		}
	}
	@media (pointer: coarse) and (max-height: 500px) {
		.bubbles {
			top: max(6px, env(safe-area-inset-top));
			width: min(340px, 52vw);
		}
	}
</style>
