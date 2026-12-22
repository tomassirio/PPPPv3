<script lang="ts">
	// What needs an answer on /play (spec 2026-12-22-play-notifications): a call for help, a full PC, and
	// the Cable Club's invites and invasions, which LinkPanel puts in dock. They stay until answered or
	// dismissed. On a desktop they head the right column and push its panels down; on a phone they slide
	// up over the pad, and a swipe down puts an alert away.
	import { slide } from 'svelte/transition';
	import { prefersReducedMotion } from 'svelte/motion';
	import { asks } from './alerts.ts';
	import { toastLine } from './hostline.ts';
	import { live } from './live.svelte.ts';
	import { swipe } from './swipe.ts';
	import HostCard from './HostCard.svelte';

	let { phone = false, dock = $bindable() }: { phone?: boolean; dock?: HTMLElement } = $props();
</script>

<div class="asks" class:phone aria-live="assertive">
	<div bind:this={dock}></div>
	{#each live.bubbles.filter(asks) as b (b.key)}
		{@const l = toastLine(b, live.hello?.me.side)}
		<div class="ask" role="status" transition:slide={{ duration: prefersReducedMotion.current ? 0 : 320 }} {@attach phone && swipe(() => live.drop(b.key), 'down')}>
			<HostCard line={l} small={l.small} inline={!phone} ondismiss={() => live.drop(b.key)}>
				{#snippet actions()}
					{#if b.href && b.action}<a class="button primary act" href={b.href} onclick={() => live.drop(b.key)}>{b.action}</a>{/if}
				{/snippet}
			</HostCard>
		</div>
	{/each}
</div>

<style>
	.asks {
		flex-shrink: 0;
		display: flex;
		flex-direction: column;
	}
	/* Space as padding, so a card's slide opens and closes it too. */
	.ask {
		padding-bottom: 12px;
	}
	.phone {
		position: fixed;
		left: 50%;
		bottom: calc(68px + env(safe-area-inset-bottom)); /* over the tab bar */
		translate: -50% 0;
		z-index: 40;
		width: min(440px, calc(100vw - 16px));
		pointer-events: none;
	}
	/* A thumb already tapping A must not press the card's button as it lands. */
	.phone .ask {
		padding-bottom: 8px;
		animation: guard 0.7s;
		pointer-events: auto;
	}
	@keyframes guard {
		from,
		99% {
			pointer-events: none;
		}
	}
	/* On its side the pad is beside the game: the cards go under the top edge. */
	@media (max-height: 500px) {
		.phone {
			top: max(6px, env(safe-area-inset-top));
			bottom: auto;
			width: min(340px, 52vw);
		}
	}
</style>
