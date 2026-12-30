<script lang="ts">
	// A Pokémon walking on /play's map: its party icon, two frames of 32x32, filling its box. The icons look left.
	import { dexIcon } from './api.ts';
	import { effects } from './calm.svelte.ts';
	let { dex, flip = false }: { dex: number; flip?: boolean } = $props();
</script>

<i class:flip class:still={effects.calm}><b style:background-image="url({dexIcon(dex)})"></b></i>

<style>
	i {
		display: block;
		height: 100%;
		overflow: hidden;
	}
	.flip {
		scale: -1 1;
	}
	b {
		display: block;
		width: 200%;
		height: 100%;
		background-size: 100% 100%;
		image-rendering: pixelated;
		animation: bob 0.5s steps(1) infinite;
	}
	.still b {
		animation: none;
	}
	@keyframes bob {
		50% {
			translate: -50% 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		b {
			animation: none;
		}
	}
</style>
