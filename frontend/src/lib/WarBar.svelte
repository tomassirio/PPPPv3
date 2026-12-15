<script lang="ts">
	// The war bar as a turf meter (season flow spec): Magma's ink flows in from the left, Aqua's from
	// the right, the unclaimed middle stays the bare track. Each front is a wave sliding forever and
	// each ink carries streaks flowing toward it: transform animations only, so the compositor runs
	// them (no layout or paint per frame), paused while the tab is hidden. A push (splash.n moves)
	// makes each side in splash.sides surge and throw droplets; the width springs to a new share.
	// Reduced motion: a still bar that just changes.
	import type { Side } from './api.ts';

	let { magma, aqua, splash }: { magma: number; aqua: number; splash: { sides: Side[]; n: number } } = $props();

	let hidden = $state(typeof document !== 'undefined' && document.hidden);
	$effect(() => {
		const on = () => (hidden = document.hidden);
		document.addEventListener('visibilitychange', on);
		return () => document.removeEventListener('visibilitychange', on);
	});
	// Each side's own count of splashes: its front and droplets play again on each.
	let hits = $state<Record<Side, number>>({ magma: 0, aqua: 0 });
	let seen = 0;
	$effect(() => {
		const { n, sides } = splash;
		if (n === seen) return;
		seen = n;
		for (const s of sides) hits[s]++;
	});
</script>

{#snippet ink(side: Side, share: number)}
	<span class="ink {side}" style:width="{share}%">
		<span class="body"><span class="streaks"></span></span>
		{#if share > 0}
			{#key hits[side]}<span class="front" class:surge={hits[side] > 0}></span>{/key}
		{/if}
	</span>
{/snippet}

<span class="meter" class:paused={hidden} aria-hidden="true">
	<span class="track">
		{@render ink('magma', magma)}
		{@render ink('aqua', aqua)}
	</span>
	{#each ['magma', 'aqua'] as const as side (side)}
		{#key hits[side]}
			{#if hits[side] > 0}
				<span class="splash {side}" style:left="{side === 'magma' ? magma : 100 - aqua}%">
					<i></i><i></i><i></i><i></i>
				</span>
			{/if}
		{/key}
	{/each}
</span>

<style>
	.meter {
		--h: var(--war-h, 10px);
		position: relative;
		display: block;
		width: 100%;
		height: var(--h);
	}
	.track {
		position: absolute;
		inset: 0;
		border-radius: 999px;
		background: var(--border);
		box-shadow: inset 0 1px 2px rgb(0 0 0 / 0.35);
		overflow: hidden;
	}
	.ink {
		position: absolute;
		top: 0;
		bottom: 0;
		/* fast in, slow out, with a little give: ink settling */
		transition: width 900ms cubic-bezier(0.22, 1.2, 0.36, 1);
	}
	.ink.magma {
		left: 0;
		z-index: 1; /* where the two meet, Magma's wave lies over Aqua */
		color: var(--magma);
	}
	.ink.aqua {
		right: 0;
		color: var(--aqua);
	}
	.body {
		position: absolute;
		inset: 0;
		overflow: hidden;
		background: currentColor;
		box-shadow:
			inset 0 1px 0 rgb(255 255 255 / 0.28),
			inset 0 -1px 0 rgb(0 0 0 / 0.18); /* a wet top edge */
	}
	/* Faint streaks flowing toward the front: one 12px period slid forever. */
	.streaks {
		position: absolute;
		top: 0;
		bottom: 0;
		left: -24px;
		right: -24px;
		background: repeating-linear-gradient(90deg, transparent 0 8px, rgb(255 255 255 / 0.16) 8px 12px);
		animation: flow-m 1.4s linear infinite;
	}
	.aqua .streaks {
		animation-name: flow-a;
	}
	@keyframes flow-m {
		from {
			transform: skewX(-24deg) translateX(-12px);
		}
		to {
			transform: skewX(-24deg) translateX(0);
		}
	}
	@keyframes flow-a {
		from {
			transform: skewX(24deg) translateX(12px);
		}
		to {
			transform: skewX(24deg) translateX(0);
		}
	}
	/* The front: a 5px strip past the ink's end, masked to a ripple (two crests per bar height), twice
	   the bar's height, rising one crest at a time so the ripples roll along the boundary. */
	.front {
		position: absolute;
		top: 0;
		width: 5px;
		height: calc(var(--h) * 2);
		background: currentColor;
		mask: var(--wave) 0 0 / 100% calc(var(--h) / 2) repeat-y;
		animation: wave 1.6s linear infinite;
	}
	.magma .front {
		--wave: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 5 10' preserveAspectRatio='none'%3E%3Cpath d='M0 0H2.5C5 2.5 5 2.5 2.5 5S0 7.5 2.5 10H0Z'/%3E%3C/svg%3E");
		right: -4px;
		transform-origin: left;
	}
	.aqua .front {
		--wave: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 5 10' preserveAspectRatio='none'%3E%3Cpath d='M5 0H2.5C0 2.5 0 2.5 2.5 5S5 7.5 2.5 10H5Z'/%3E%3C/svg%3E");
		left: -4px;
		transform-origin: right;
		animation-duration: 1.9s; /* out of step with Magma's: the meeting line never looks mechanical */
	}
	@keyframes wave {
		from {
			transform: translateY(0);
		}
		to {
			transform: translateY(calc(var(--h) / -2));
		}
	}
	/* A splash: the front bulges into the neutral middle and settles, while it keeps rolling. */
	.front.surge {
		animation:
			wave 1.6s linear infinite,
			surge 700ms cubic-bezier(0.2, 0.8, 0.2, 1);
	}
	.aqua .front.surge {
		animation-duration: 1.9s, 700ms;
	}
	@keyframes surge {
		0% {
			scale: 1 1;
		}
		25% {
			scale: 3.4 1;
		}
		100% {
			scale: 1 1;
		}
	}
	/* Droplets thrown off the boundary, outside the track's clip. */
	.splash {
		position: absolute;
		top: 50%;
		width: 0;
		height: 0;
		pointer-events: none;
		color: var(--magma-tint);
	}
	.splash.aqua {
		color: var(--aqua-tint);
	}
	.splash i {
		position: absolute;
		left: -2.5px;
		top: -2.5px;
		width: 5px;
		height: 5px;
		border-radius: 50%;
		background: currentColor;
		opacity: 0;
		animation: drop 800ms cubic-bezier(0.2, 0.8, 0.2, 1) forwards;
		--x: 1;
	}
	.splash.aqua i {
		--x: -1;
	}
	.splash i:nth-child(1) {
		--dx: 6px;
		--dy: -12px;
	}
	.splash i:nth-child(2) {
		--dx: 12px;
		--dy: -6px;
		width: 4px;
		height: 4px;
	}
	.splash i:nth-child(3) {
		--dx: 10px;
		--dy: 10px;
		width: 4px;
		height: 4px;
	}
	.splash i:nth-child(4) {
		--dx: 3px;
		--dy: 13px;
		width: 3px;
		height: 3px;
	}
	@keyframes drop {
		0% {
			opacity: 1;
			transform: translate(0, 0) scale(1.3);
		}
		60% {
			opacity: 1;
		}
		100% {
			opacity: 0;
			transform: translate(calc(var(--dx) * var(--x)), var(--dy)) scale(0.5);
		}
	}
	.paused .streaks,
	.paused .front {
		animation-play-state: paused;
	}
	@media (prefers-reduced-motion: reduce) {
		.ink {
			transition: none;
		}
		.streaks {
			display: none;
		}
		.front,
		.front.surge {
			animation: none;
		}
		.front {
			height: var(--h);
		}
		.splash {
			display: none;
		}
	}
</style>
