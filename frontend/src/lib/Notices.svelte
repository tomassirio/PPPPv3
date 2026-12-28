<script lang="ts">
	// Where notices show (2026-12-28-notices-design.md). A desktop: the bottom right corner; on /play the
	// right column has what needs you (Asks), the foot of the game the answers, the chat log the news. A
	// phone: one at a time in the top bar, over the war bar, so the game, the pad and the page stay clear.
	// An installed app has the camera there: on /play over the party, elsewhere under the bar. The Cable
	// Club's invites and invasions (LinkPanel) come into the dock on a phone, before the rest.
	import { page } from '$app/state';
	import { MediaQuery } from 'svelte/reactivity';
	import { rank } from './alerts.ts';
	import { HANDHELD } from './handheld.svelte.ts';
	import { live } from './live.svelte.ts';
	import BubbleNotice from './BubbleNotice.svelte';

	const phone = new MediaQuery(HANDHELD);
	const playing = $derived(page.url.pathname === '/play');
	const shown = $derived(playing && !phone.current ? live.bubbles.filter((b) => rank(b) === 2) : live.bubbles);
</script>

<div class="notices" class:playing aria-live="polite">
	<div class="dock" bind:this={live.noticeDock}></div>
	{#each shown as b (b.key)}<div class="one"><BubbleNotice {b} /></div>{/each}
</div>

<style>
	.notices {
		position: fixed;
		right: 24px;
		bottom: 24px;
		z-index: 30;
		display: flex;
		flex-direction: column;
		gap: 8px;
		width: min(400px, calc(100vw - 48px));
		pointer-events: none;
	}
	.dock:not(:has(:global([role='alert']))) {
		display: none;
	}
	/* A phone upright: the top bar's middle, all of the war bar. */
	@media (min-height: 501px) and (max-width: 767px) {
		.notices {
			top: env(safe-area-inset-top);
			right: 42px;
			bottom: auto;
			left: 42px;
			width: auto;
		}
	}
	@media (min-height: 501px) and (pointer: coarse) and (max-width: 1024px) {
		.notices.playing {
			top: env(safe-area-inset-top);
			right: 42px;
			bottom: auto;
			left: 42px;
			width: auto;
			max-width: 460px;
			margin: 0 auto;
		}
	}
	/* Two buttons need the whole width. */
	@media (max-width: 767px) {
		.notices:has(.dock :global([role='alert'])) {
			right: 4px;
			left: 4px;
		}
	}
	@media (display-mode: fullscreen) and (min-height: 501px) and ((max-width: 767px) or ((pointer: coarse) and (max-width: 1024px))) {
		.notices,
		.notices.playing {
			top: calc(var(--bar, 46px) + 4px);
			right: 8px;
			left: 8px;
		}
		.notices.playing {
			position-anchor: --party-tray;
			top: anchor(top, calc(var(--bar, 46px) + 4px));
		}
	}
	/* On its side: the GBA's rim over the game, or the bar's right end on the other screens. */
	@media (max-height: 500px) and (max-width: 960px) {
		.notices {
			top: max(3px, env(safe-area-inset-top));
			right: calc(52px + env(safe-area-inset-right));
			bottom: auto;
			width: min(340px, 42vw);
		}
		.notices.playing {
			right: auto;
			left: 50%;
			translate: -50% 0;
			width: min(440px, 52vw);
		}
	}
	/* A phone shows one; the rest wait, and so does their count (Notice: out of sight holds it). */
	@media (max-width: 767px), (max-height: 500px) and (max-width: 960px), (pointer: coarse) and (max-width: 1024px) {
		.one ~ .one,
		.dock:has(:global([role='alert'])) ~ .one {
			display: none;
		}
	}
</style>
