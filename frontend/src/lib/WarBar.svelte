<script lang="ts">
	// The war bar as a Splatoon-inspired turf ink meter: glossy Magma ink flows in from the left,
	// Aqua ink from the right, unclaimed territory stays bare track. Each front is a rolling ink wave
	// with flowing streaks and halftone bubbles (transform-only for smooth compositor rendering, paused
	// when the tab is hidden). A surge throws ink droplets from the front, and when both inks meet,
	// a subtle clash spark pulses at the boundary.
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

	const clashing = $derived(magma > 4 && aqua > 4 && magma + aqua >= 96);
</script>

{#snippet ink(side: Side, share: number)}
	<span class="ink {side}" style:width="{share}%">
		<span class="body">
			<span class="streaks"></span>
			<span class="gloss"></span>
		</span>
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
	{#if clashing}
		<span class="clash" style:left="{magma}%"></span>
	{/if}
	{#each ['magma', 'aqua'] as const as side (side)}
		{#key hits[side]}
			{#if hits[side] > 0}
				<span class="splash {side}" style:left="{side === 'magma' ? magma : 100 - aqua}%">
					<i></i><i></i><i></i><i></i><i></i><i></i>
				</span>
			{/if}
		{/key}
	{/each}
</span>

<style>
	.meter {
		--h: var(--war-h, 11px);
		position: relative;
		display: block;
		width: 100%;
		height: var(--h);
	}
	.track {
		position: absolute;
		inset: 0;
		border-radius: 999px;
		background: color-mix(in srgb, var(--border) 85%, #070a10);
		box-shadow:
			inset 0 1.5px 3px rgb(0 0 0 / 0.5),
			0 0 0 1px rgb(255 255 255 / 0.06);
		overflow: hidden;
	}
	.ink {
		position: absolute;
		top: 0;
		bottom: 0;
		/* Splatoon ink surge: punchy overshoot, juicy settle */
		transition: width 920ms cubic-bezier(0.22, 1.24, 0.36, 1);
	}
	.ink.magma {
		left: 0;
		z-index: 1; /* where the two meet, Magma's wave lies over Aqua */
		color: var(--magma);
		--ink-bg: linear-gradient(90deg, #d93622 0%, #ff5e3a 65%, #ff8552 100%);
	}
	.ink.aqua {
		right: 0;
		color: var(--aqua);
		--ink-bg: linear-gradient(270deg, #0e72bf 0%, #22b8f5 65%, #62e0ff 100%);
	}
	.body {
		position: absolute;
		inset: 0;
		overflow: hidden;
		background: var(--ink-bg);
		box-shadow:
			inset 0 1px 0 rgb(255 255 255 / 0.36),
			inset 0 -1.5px 0 rgb(0 0 0 / 0.24);
	}
	/* Wet Splatoon liquid top sheen */
	.gloss {
		position: absolute;
		left: 0;
		right: 0;
		top: 0;
		height: 46%;
		background: linear-gradient(180deg, rgb(255 255 255 / 0.32), transparent);
		pointer-events: none;
	}
	/* Flowing ink streaks + comic ink-bubble highlights rushing toward the front.
	   Every layer's period divides 24px evenly (24px bubbles, 12px stripes) so the 24px loop is
	   mathematically seamless with zero stutter. */
	.streaks {
		position: absolute;
		top: 0;
		bottom: 0;
		left: -28px;
		right: -28px;
		background-image:
			radial-gradient(circle at 6px 38%, rgb(255 255 255 / 0.28) 1.4px, transparent 1.7px),
			radial-gradient(circle at 18px 68%, rgb(255 255 255 / 0.2) 1.1px, transparent 1.4px),
			repeating-linear-gradient(90deg, transparent 0 8px, rgb(255 255 255 / 0.16) 8px 12px);
		background-size: 24px 100%, 24px 100%, 12px 100%;
		will-change: transform;
		animation: flow-m 1.3s linear infinite;
	}
	.aqua .streaks {
		animation-name: flow-a;
	}
	@keyframes flow-m {
		from {
			transform: skewX(-24deg) translate3d(-24px, 0, 0);
		}
		to {
			transform: skewX(-24deg) translate3d(0, 0, 0);
		}
	}
	@keyframes flow-a {
		from {
			transform: skewX(24deg) translate3d(24px, 0, 0);
		}
		to {
			transform: skewX(24deg) translate3d(0, 0, 0);
		}
	}
	/* Rolling splat-wave boundary front: fixed integer 8px period avoids subpixel seam jitter on odd bar heights. */
	.front {
		position: absolute;
		top: 0;
		width: 6px;
		height: calc(var(--h) + 16px);
		background: currentColor;
		mask: var(--wave) 0 0 / 100% 8px repeat-y;
		-webkit-mask: var(--wave) 0 0 / 100% 8px repeat-y;
		will-change: transform;
		animation: wave 1.4s linear infinite;
	}
	.magma .front {
		--wave: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 5 10' preserveAspectRatio='none'%3E%3Cpath d='M0 0H2.5C5 2.5 5 2.5 2.5 5S0 7.5 2.5 10H0Z'/%3E%3C/svg%3E");
		right: -5px;
		background: #ff8552;
		transform-origin: left;
	}
	.aqua .front {
		--wave: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 5 10' preserveAspectRatio='none'%3E%3Cpath d='M5 0H2.5C0 2.5 0 2.5 2.5 5S5 7.5 2.5 10H5Z'/%3E%3C/svg%3E");
		left: -5px;
		background: #62e0ff;
		transform-origin: right;
		animation-duration: 1.7s; /* out of step with Magma's: organic clash */
	}
	@keyframes wave {
		from {
			transform: translate3d(0, 0, 0);
		}
		to {
			transform: translate3d(0, -8px, 0);
		}
	}
	/* A surge: the ink front bulges dramatically and rebounds while still rolling */
	.front.surge {
		animation:
			wave 1.45s linear infinite,
			surge 720ms cubic-bezier(0.2, 0.85, 0.2, 1);
	}
	.aqua .front.surge {
		animation-duration: 1.75s, 720ms;
	}
	@keyframes surge {
		0% {
			scale: 1 1;
		}
		24% {
			scale: 3.8 1;
		}
		100% {
			scale: 1 1;
		}
	}

	/* Subtle pulsing ink-clash spark where Magma & Aqua collide */
	.clash {
		position: absolute;
		top: 50%;
		width: 4px;
		height: calc(var(--h) + 4px);
		margin-left: -2px;
		border-radius: 999px;
		background: linear-gradient(180deg, #fff8d6, #ffd152, #fff8d6);
		box-shadow: 0 0 10px 2px rgb(255 215 96 / 0.72);
		transform: translateY(-50%);
		transition: left 920ms cubic-bezier(0.22, 1.24, 0.36, 1);
		animation: clash-pulse 1.3s ease-in-out infinite alternate;
		pointer-events: none;
		z-index: 2;
	}
	@keyframes clash-pulse {
		from {
			opacity: 0.65;
			transform: translateY(-50%) scaleY(0.85);
		}
		to {
			opacity: 1;
			transform: translateY(-50%) scaleY(1.12);
		}
	}

	/* Splatoon ink-splatter droplets thrown off the boundary */
	.splash {
		position: absolute;
		top: 50%;
		width: 0;
		height: 0;
		pointer-events: none;
		z-index: 3;
		color: var(--magma-tint);
	}
	.splash.aqua {
		color: var(--aqua-tint);
	}
	.splash i {
		position: absolute;
		left: -3px;
		top: -3px;
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: currentColor;
		box-shadow: 0 0 6px currentColor;
		opacity: 0;
		animation: drop 820ms cubic-bezier(0.18, 0.88, 0.24, 1) forwards;
		--x: 1;
	}
	.splash.aqua i {
		--x: -1;
	}
	.splash i:nth-child(1) {
		--dx: 7px;
		--dy: -14px;
	}
	.splash i:nth-child(2) {
		--dx: 14px;
		--dy: -7px;
		width: 4.5px;
		height: 4.5px;
	}
	.splash i:nth-child(3) {
		--dx: 11px;
		--dy: 11px;
		width: 4.5px;
		height: 4.5px;
	}
	.splash i:nth-child(4) {
		--dx: 4px;
		--dy: 14px;
		width: 3.5px;
		height: 3.5px;
	}
	.splash i:nth-child(5) {
		--dx: -4px;
		--dy: -11px;
		width: 3.5px;
		height: 3.5px;
	}
	.splash i:nth-child(6) {
		--dx: 17px;
		--dy: 2px;
		width: 3px;
		height: 3px;
	}
	@keyframes drop {
		0% {
			opacity: 1;
			transform: translate(0, 0) scale(1.35);
		}
		55% {
			opacity: 1;
		}
		100% {
			opacity: 0;
			transform: translate(calc(var(--dx) * var(--x)), var(--dy)) scale(0.45);
		}
	}
	.paused .streaks,
	.paused .front,
	.paused .clash {
		animation-play-state: paused;
	}
	@media (prefers-reduced-motion: reduce) {
		.ink,
		.clash {
			transition: none;
		}
		.streaks {
			display: none;
		}
		.front,
		.front.surge,
		.clash {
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
