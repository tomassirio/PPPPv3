<script lang="ts">
	// Turf points you just won, slammed across its parent (positioned, overflow hidden) in your side's colour: how many,
	// what for and where. It lifts off the zone's own bar, which has moved meanwhile.
	import type { Side } from './api.ts';
	import Badge from './Badge.svelte';
	import EarnIcon from './EarnIcon.svelte';
	import { won } from './turf.ts';

	let { points, source, zone, side, small = false }: { points: number; source: string; zone: string; side: Side; small?: boolean } = $props();
	const w = $derived(won(source));
</script>

<div class="earned" class:small data-side={side} role="status">
	<span class="icon" aria-hidden="true">
		{#if w.icon === 'badge'}<Badge n={1} size={small ? 24 : 34} />{:else}<EarnIcon kind={w.icon} size={small ? 24 : 34} />{/if}
	</span>
	<b class="sum num">+{points.toFixed(1)}</b>
	<span class="why"><b>{w.text}</b><span>{zone}</span></span>
	<img src="/ui/{side}-emblem.svg" alt="" />
</div>

<style>
	.earned {
		position: absolute;
		inset: 0;
		z-index: 4;
		box-sizing: border-box;
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 0 14px;
		overflow: hidden;
		background: radial-gradient(#14090f38 1.4px, transparent 1.8px) 0 0 / 11px 11px, #c8412b;
		color: var(--cream);
		clip-path: polygon(0 4px, 100% 0, 98.5% 97%, 1% 100%);
		white-space: nowrap;
		pointer-events: none;
		animation: slam 3s cubic-bezier(0.2, 1.2, 0.35, 1) both;
	}
	.earned[data-side='aqua'] {
		background: radial-gradient(#14090f38 1.4px, transparent 1.8px) 0 0 / 11px 11px, #1673c4;
	}
	.icon {
		display: grid;
		flex: none;
		animation: stamp 0.5s cubic-bezier(0.3, 1.8, 0.5, 1) 0.2s backwards;
	}
	.sum {
		flex: none;
		display: inline-flex;
		font: 400 1.7rem/1 var(--poster);
		paint-order: stroke fill;
		-webkit-text-stroke: 5px var(--black);
	}
	.why {
		min-width: 0;
		display: grid;
		line-height: 1.2;
		font-size: 0.78rem;
	}
	.why > * {
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.why b {
		font: 400 0.92rem/1.2 var(--poster);
		letter-spacing: -0.02em;
	}
	img {
		width: 62px;
		height: 62px;
		flex: none;
		margin: -8px -4px -8px auto;
		rotate: 8deg;
	}
	.small .sum {
		font-size: 1.2rem;
	}
	.small .why {
		display: flex;
		align-items: baseline;
		gap: 8px;
	}
	/* A short phone's strip is one line high. */
	@media (max-height: 760px) and (min-height: 501px) {
		.sum {
			font-size: 1.2rem;
		}
		.why span {
			display: none;
		}
	}
	@keyframes slam {
		0% {
			opacity: 0;
			translate: -104% 0;
		}
		12%,
		86% {
			opacity: 1;
			translate: 0 0;
		}
		100% {
			opacity: 0;
			translate: 0 -100%;
		}
	}
	@keyframes stamp {
		from {
			scale: 2.4;
			rotate: -40deg;
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.earned,
		.icon {
			animation: none;
		}
	}
	:global(:root:is([data-effects='calm'], [data-effects='low'])) :is(.earned, .icon) {
		animation: none;
	}
</style>
