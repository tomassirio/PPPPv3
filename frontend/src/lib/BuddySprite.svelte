<script lang="ts">
	// A Pokémon walking on /play's map, from HeartGold's sprites: a 64x64 frame, filling its box, its feet at the
	// bottom middle, scaled by its height category and gently colour-matched to Hoenn's palette. Two frames a side:
	// step is the second.
	import { followerURL } from './api.ts';
	import { buddyScale, shadowWidth } from './heights.ts';
	import type { Facing } from './ghosts.ts';
	let {
		dex,
		shiny = false,
		face,
		step = false,
		bob = false,
		frozen = false,
		shadow = true
	}: {
		dex: number;
		shiny?: boolean;
		face: Facing;
		step?: boolean;
		bob?: boolean;
		frozen?: boolean;
		shadow?: boolean;
	} = $props();
	const side = $derived(['up', 'down', 'left', 'right'].indexOf(face));
	const zoom = $derived(buddyScale(dex));
</script>

{#if shadow}<span class="shadow" style:width="{shadowWidth(dex)}%"></span>{/if}
<i class:bob class:frozen style:scale={zoom === 1 ? undefined : zoom}><b style:background-image="url({followerURL(dex)})" style:left="{side * -200 - (step ? 100 : 0)}%" style:top={shiny ? '-100%' : '0'}></b></i>

<style>
	.shadow {
		position: absolute;
		left: 50%;
		bottom: calc(1 / 64 * 100%);
		height: calc(5 / 64 * 100%);
		translate: -50% 0;
		border-radius: 50%;
		background: rgb(16 20 28 / 0.34);
		pointer-events: none;
	}
	i {
		position: relative;
		display: block;
		width: 100%;
		height: 100%;
		overflow: hidden;
		transform-origin: 50% 100%;
	}
	i.bob {
		translate: 0 calc(-1 * var(--px, 2px));
	}
	/* The whole sheet behind a window a frame wide, softened slightly to blend with Hoenn's GBA palette. */
	b {
		position: absolute;
		width: 800%;
		height: 200%;
		background-size: 100% 100%;
		background-repeat: no-repeat;
		image-rendering: pixelated;
		filter: contrast(0.94) saturate(0.92) sepia(0.06);
	}
	i.frozen b {
		filter: contrast(0.94) saturate(0.65) hue-rotate(175deg) brightness(1.08);
	}
	@media (prefers-reduced-motion: reduce) {
		i.bob {
			translate: none;
		}
	}
</style>
