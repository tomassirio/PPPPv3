<script lang="ts">
	// A Pokémon walking on /play's map, from HeartGold's sprites: a 64x64 frame, filling its box, its feet at the
	// bottom middle, scaled by its height category. Two frames a side: step is the second.
	import { followerURL } from './api.ts';
	import { buddyScale } from './heights.ts';
	import type { Facing } from './ghosts.ts';
	let { dex, shiny = false, face, step = false }: { dex: number; shiny?: boolean; face: Facing; step?: boolean } = $props();
	const side = $derived(['up', 'down', 'left', 'right'].indexOf(face));
	const zoom = $derived(buddyScale(dex));
</script>

<i style:scale={zoom === 1 ? undefined : zoom}><b style:background-image="url({followerURL(dex)})" style:left="{side * -200 - (step ? 100 : 0)}%" style:top={shiny ? '-100%' : '0'}></b></i>

<style>
	i {
		position: relative;
		display: block;
		width: 100%;
		height: 100%;
		overflow: hidden;
		transform-origin: 50% 100%;
	}
	/* The whole sheet behind a window a frame wide. */
	b {
		position: absolute;
		width: 800%;
		height: 200%;
		background-size: 100% 100%;
		background-repeat: no-repeat;
		image-rendering: pixelated;
	}
</style>
