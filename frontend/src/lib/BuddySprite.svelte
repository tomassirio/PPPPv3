<script lang="ts">
	// A Pokémon walking on /play's map, from HeartGold's sprites: a 64x64 frame, filling its box, its feet at the
	// bottom middle. Two steps a side, always on the go, as there.
	import { followerURL } from './api.ts';
	import { effects } from './calm.svelte.ts';
	import type { Facing } from './ghosts.ts';
	let { dex, shiny = false, face }: { dex: number; shiny?: boolean; face: Facing } = $props();
	const side = $derived(['up', 'down', 'left', 'right'].indexOf(face));
</script>

<i class:still={effects.calm}><b style:background-image="url({followerURL(dex)})" style:left="{side * -200}%" style:top={shiny ? '-100%' : '0'}></b></i>

<style>
	i {
		position: relative;
		display: block;
		height: 100%;
		overflow: hidden;
	}
	/* The whole sheet behind a window a frame wide. */
	b {
		position: absolute;
		width: 800%;
		height: 200%;
		background-size: 100% 100%;
		image-rendering: pixelated;
		animation: step 0.5s steps(1) infinite;
	}
	.still b {
		animation: none;
	}
	@keyframes step {
		50% {
			translate: -12.5% 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		b {
			animation: none;
		}
	}
</style>
