<script module lang="ts">
	import { untrack } from 'svelte';
	import { prefersReducedMotion } from 'svelte/motion';

	export const INK_COVERS = 400;

	/** For a component's init: shown follows kind() a wave late (sweep counts the waves), at once without motion. */
	export function inkSwap<K>(kind: () => K) {
		const s = $state({ shown: untrack(kind), sweep: 0 });
		$effect(() => {
			const next = kind();
			if (next === untrack(() => s.shown)) return;
			if (prefersReducedMotion.current) {
				s.shown = next;
				return;
			}
			untrack(() => s.sweep++);
			const t = setTimeout(() => (s.shown = next), INK_COVERS);
			return () => clearTimeout(t);
		});
		return s;
	}
</script>

<script lang="ts">
	// A wave of ink in its parent's --tint across its parent (positioned, overflow hidden): each new sweep
	// sends one (back: from the right), with the mark on it. It covers all of it from INK_COVERS ms on,
	// for about 80 ms: swap what it hides then (inkSwap).
	import type { Snippet } from 'svelte';

	let { sweep = 0, back = false, mark }: { sweep?: number; back?: boolean; mark?: Snippet } = $props();
</script>

{#if sweep}
	{#key sweep}
		<div class="ink" class:back aria-hidden="true">
			{#each ['pale', 'deep', 'full'] as layer (layer)}
				<svg class={layer} viewBox="0 0 200 100" preserveAspectRatio="none"><path d="M20 0C8 16 34 30 20 49S6 82 22 100H182C196 84 168 70 184 50S170 18 186 0Z" /></svg>
			{/each}
			{#if mark}<span class="mark">{@render mark()}</span>{/if}
		</div>
	{/key}
{/if}

<style>
	/* Three sheets with wavy edges, one behind the other coming in and going out; the last one covers. */
	.ink {
		position: absolute;
		inset: 0;
		z-index: 3;
		pointer-events: none;
		overflow: hidden;
	}
	.ink.back {
		transform: scaleX(-1);
	}
	.ink svg {
		position: absolute;
		top: -2%;
		left: -50%;
		width: 200%;
		height: 104%;
		fill: var(--tint);
		transform: translateX(-100%);
		animation: wave 620ms 90ms;
	}
	.ink .pale {
		fill: color-mix(in srgb, var(--tint) 55%, #fff);
		animation-duration: 800ms;
		animation-delay: 0ms;
	}
	.ink .deep {
		fill: color-mix(in srgb, var(--tint) 65%, #000);
		animation-duration: 710ms;
		animation-delay: 45ms;
	}
	@keyframes wave {
		0% {
			transform: translateX(-100%);
			animation-timing-function: cubic-bezier(0.3, 0.6, 0.25, 1);
		}
		46%,
		60% {
			transform: translateX(0);
			animation-timing-function: cubic-bezier(0.65, 0, 0.75, 0.4);
		}
		100% {
			transform: translateX(100%);
		}
	}
	.mark {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		color: #fff;
		opacity: 0;
		animation: mark 420ms 210ms;
	}
	.back .mark {
		scale: -1 1; /* the wave is mirrored, its mark is not */
	}
	@keyframes mark {
		0% {
			opacity: 0;
			transform: scale(0.4) rotate(-25deg);
			animation-timing-function: cubic-bezier(0.3, 1.5, 0.5, 1);
		}
		45%,
		60% {
			opacity: 1;
			transform: none;
		}
		100% {
			opacity: 0;
			transform: translateX(60px) scale(0.9);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.ink {
			display: none;
		}
	}
</style>
