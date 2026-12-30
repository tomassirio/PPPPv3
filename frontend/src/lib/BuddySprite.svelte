<script lang="ts">
	// A Pokémon walking on /play's map, from HeartGold's sprites: a 64x64 frame, filling its box, its feet at the
	// bottom middle. Two frames a side: step is the second.
	import { followerURL } from './api.ts';
	import type { Facing } from './ghosts.ts';
	let { dex, shiny = false, face, step = false }: { dex: number; shiny?: boolean; face: Facing; step?: boolean } = $props();
	const side = $derived(['up', 'down', 'left', 'right'].indexOf(face));
</script>

<i><b style:background-image="url({followerURL(dex)})" style:left="{side * -200 - (step ? 100 : 0)}%" style:top={shiny ? '-100%' : '0'}></b></i>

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
	}
</style>
