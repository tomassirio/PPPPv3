<script lang="ts">
	// One side's percentage on the main war bar. A moment (war.svelte.ts) punches it up or sinks it, and
	// its change flies in or drops off (--fx, --fy: which way, from the number). pixel: Game Boy digits with a
	// hard dark edge, to stand on the ink; the font is sharp at 8px and its multiples.
	import type { Side } from './api.ts';
	import Odometer from './Odometer.svelte';
	import { war } from './war.svelte.ts';

	let { side, value, emblem = false, pixel = false }: { side: Side; value: number; emblem?: boolean; pixel?: boolean } = $props();
	const m = $derived(war.moment);
	// Your gain punches your number up; a number that fell sinks, whoever's it is; theirs going up gets no show.
	const feel = $derived(m?.on !== side ? undefined : m.delta < 0 ? 'loss' : m.kind === 'gain' ? 'gain' : undefined);
</script>

<span class="wn" class:pixel data-side={side} data-kind={feel} class:low={war.low && war.side === side}>
	{#if emblem}<span class="emb" data-side={side} aria-hidden="true"></span>{/if}
	<span class="pct"><Odometer {value} gain={false} />%</span>
	{#if m?.on === side}
		{#key m.n}<b class="fly {feel ?? 'loss'}" aria-hidden="true">{m.delta > 0 ? '+' : pixel ? '-' : '−'}{Math.abs(m.delta)}</b>{/key}
	{/if}
</span>

<style>
	.wn {
		position: relative;
		display: inline-flex;
		align-items: center;
		gap: 0.3em;
		color: var(--magma-tint);
		line-height: 1.2;
		white-space: nowrap;
		font-variant-numeric: tabular-nums;
		transition: filter 0.6s;
	}
	.wn[data-side='aqua'] {
		flex-direction: row-reverse;
		color: var(--aqua-tint);
	}
	.emb {
		--s: var(--emb, 16px);
	}
	.pct {
		display: inline-flex;
		align-items: center;
	}
	.low {
		filter: saturate(0.45) brightness(0.72);
	}
	.wn[data-kind='gain'] .emb {
		transform-origin: right;
	}
	.wn[data-side='aqua'][data-kind='gain'] .emb {
		transform-origin: left;
	}
	.wn[data-kind='gain'] .pct {
		transform-origin: left;
	}
	.wn[data-side='aqua'][data-kind='gain'] .pct {
		transform-origin: right;
	}
	.wn[data-kind='gain'] .pct,
	.wn[data-kind='gain'] .emb {
		animation: punch 900ms cubic-bezier(0.2, 0.9, 0.2, 1) 180ms both;
	}
	.wn[data-kind='loss'] .pct,
	.wn[data-kind='loss'] .emb {
		animation: sink 2.6s ease-in-out both;
	}
	@keyframes punch {
		0% {
			transform: scale(1);
			filter: brightness(1);
		}
		18% {
			transform: scale(var(--punch, 1.35));
			filter: brightness(1.9);
		}
		40% {
			transform: scale(0.94);
		}
		60% {
			transform: scale(1.12);
			filter: brightness(1.3);
		}
		100% {
			transform: scale(1);
			filter: brightness(1);
		}
	}
	@keyframes sink {
		0%,
		100% {
			transform: translateY(0) scale(1);
			filter: grayscale(0) brightness(1);
		}
		30%,
		65% {
			transform: translateY(2px) scale(0.9);
			filter: grayscale(0.9) brightness(0.8);
		}
	}
	.fly {
		position: absolute;
		left: 50%;
		top: 50%;
		z-index: 5;
		margin: -0.6em 0 0 -0.7em;
		font-weight: 900;
		pointer-events: none;
		text-shadow:
			0 0 3px #000,
			0 1px 2px #000;
	}
	.pixel {
		font-family: var(--font-pixel);
		font-weight: 400;
		letter-spacing: 0;
		--line: 1.25em; /* whole pixels at 16 and 24px, or its digits sit a pixel apart */
		--pop: 1;
	}
	.pixel .pct,
	.pixel .fly {
		font-weight: 400;
		text-shadow:
			1px 0 var(--edge),
			-1px 0 var(--edge),
			0 1px var(--edge),
			0 -1px var(--edge),
			1px 1px var(--edge),
			-1px 1px var(--edge),
			1px -1px var(--edge),
			-1px -1px var(--edge),
			0 2px var(--edge),
			1px 2px var(--edge),
			-1px 2px var(--edge);
		--edge: #0d1117;
	}
	.pixel .pct {
		line-height: var(--line);
	}
	.pixel .fly {
		margin: -0.62em 0 0 -0.88em;
	}
	/* A gain leaps out of the number; a loss lets go of it and falls. */
	.fly.gain {
		color: #fff;
		animation: leap 1.45s cubic-bezier(0.15, 0.9, 0.25, 1) 200ms both;
	}
	.fly.loss {
		color: #e3e6ec;
		animation: fall 2.3s ease-in 200ms both;
	}
	@keyframes leap {
		0% {
			opacity: 0;
			transform: translate(0, 0) scale(0.4);
		}
		25% {
			opacity: 1;
			transform: translate(var(--fx, 0), var(--fy, 17px)) scale(calc(var(--pop, 1.2) * 1.25));
		}
		75% {
			opacity: 1;
			transform: translate(var(--fx, 0), var(--fy, 17px)) scale(var(--pop, 1.2));
		}
		100% {
			opacity: 0;
			transform: translate(0, 0) scale(0.6);
		}
	}
	@keyframes fall {
		0% {
			opacity: 0;
			transform: translate(0, 0);
		}
		20% {
			opacity: 1;
			transform: translate(var(--fx, 0), calc(var(--fy, 17px) * 0.9));
		}
		60% {
			opacity: 0.9;
		}
		100% {
			opacity: 0;
			transform: translate(var(--fx, 0), calc(var(--fy, 17px) + 7px)) rotate(10deg);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.wn[data-kind] .pct,
		.wn[data-kind] .emb {
			animation: none;
		}
		.fly.gain,
		.fly.loss {
			animation: show 1.6s linear both;
			transform: translate(var(--fx, 0), var(--fy, 17px));
		}
	}
	@keyframes show {
		0%,
		100% {
			opacity: 0;
		}
		20%,
		75% {
			opacity: 1;
		}
	}
</style>
