<script lang="ts">
	// The notes that fly off a singing host: one for each they sing, as it is heard.
	import { effects } from './calm.svelte.ts';
	import { music } from './music.svelte.ts';
	import type { Host } from './report.ts';

	let { host }: { host: Host } = $props();

	let flying = $state<number[]>([]); // when each began, by the choir's clock: its name and its look

	$effect(() => {
		if (effects.calm) return;
		let last = 0;
		let raf = requestAnimationFrame(function look() {
			const at = music.noteOf(host);
			if (at && at !== last) flying.push((last = at));
			raf = requestAnimationFrame(look);
		});
		return () => cancelAnimationFrame(raf);
	});
	const some = (at: number, n: number) => Math.floor(at * 97) % n;
</script>

<div class={host} aria-hidden="true">
	{#each flying as at (at)}
		<svg
			viewBox="-4 -4 40 40"
			style:--x="{60 + some(at, 7) * 16}%"
			style:--y="{-190 - some(at, 5) * 45}%"
			style:--r="{some(at, 9) * 6 - 24}deg"
			onanimationend={() => (flying = flying.filter((n) => n !== at))}
		>
			<path d={some(at, 3) ? 'M12 2v18a7 6 0 1 0 5 5.5V11c5 1 7 4 6 9 6-8 1-13-6-18z' : 'M9 5v16a6 5 0 1 0 4 4.7V11l13-3v9a6 5 0 1 0 4 4.7V0z'} />
		</svg>
	{/each}
</div>

<style>
	/* at the mouth, whatever the host's size */
	div {
		position: absolute;
		left: 50%;
		top: 21%;
		width: 15%;
		aspect-ratio: 1;
		--to: 1;
		--ink: #ffd6c9;
	}
	.reef {
		left: 36%;
		--to: -1;
		--ink: #c9ebff;
	}
	svg {
		position: absolute;
		inset: 0;
		overflow: visible;
		animation: fly 1.7s cubic-bezier(0.15, 0.6, 0.5, 1) both;
	}
	path {
		fill: var(--ink);
		stroke: #14090f;
		stroke-width: 5;
		stroke-linejoin: round;
		paint-order: stroke;
	}
	@keyframes fly {
		from {
			opacity: 0;
			transform: scale(0.2);
		}
		15% {
			opacity: 1;
		}
		65% {
			opacity: 1;
		}
		to {
			opacity: 0;
			transform: translate(calc(var(--x) * var(--to) * 1.6), var(--y)) rotate(var(--r)) scale(1.05);
		}
	}
</style>
