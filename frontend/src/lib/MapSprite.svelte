<script lang="ts">
	// A sprite off the cartridge, standing on a map of Hoenn (HoennMap says how large a game pixel is, --gb): a
	// character (its walking sheet: nine frames of 16x32) or a Pokémon (its party icon: two of 32x32).
	import { dexIcon, spriteSheet } from './api.ts';

	let {
		id,
		dex,
		face = 'down',
		does,
		far = 1,
		delay = 0
	}: {
		/** A character, by its sprite's name. */
		id?: string;
		/** Or a Pokémon, by its number. */
		dex?: number;
		face?: 'down' | 'left' | 'right';
		/** Always on the move: marches on the spot, or walks there and back, across or up and down. */
		does?: 'marches' | 'across' | 'along';
		/** How far it walks: this many times the walk's four frames, 32 game pixels. */
		far?: number;
		/** Seconds into that or its bob, so that a crowd is not in step. */
		delay?: number;
	} = $props();
	// ponytail: Emerald's sheets for everyone (it alone has every character), as the brain draws the map from it.
	const url = $derived(dex ? dexIcon(dex) : spriteSheet('emerald', id || 'brendan'));
</script>

<!-- The sheet slides behind a window a frame wide: a transform, so that the feet keep up with the body when the page is busy. -->
<span class="on {does}" style:--far={far} style:--delay="{-delay}s">
	{#if dex}
		<i class="mon"><b style:background-image="url({url})"></b></i>
	{:else if does === 'along'}
		<i class="one down"><b style:background-image="url({url})"></b></i>
		<i class="one up"><b style:background-image="url({url})"></b></i>
	{:else}
		<i class="one {does === 'across' || face !== 'down' ? 'side' : 'down'}" data-face={face}><b style:background-image="url({url})"></b></i>
	{/if}
</span>

<style>
	.on {
		display: grid;
		pointer-events: none;
	}
	i {
		grid-area: 1 / 1;
		display: block;
		overflow: hidden;
		filter: drop-shadow(0 calc(var(--gb) * 1px) 0 rgb(20 9 15 / 0.55));
	}
	b {
		display: block;
		height: 100%;
		background-size: 100% 100%;
		image-rendering: pixelated;
	}
	.one {
		width: calc(16px * var(--gb));
		height: calc(32px * var(--gb));
	}
	.mon {
		width: calc(32px * var(--gb));
		height: calc(32px * var(--gb));
	}
	/* The sheet: 0 down, 1 up, 2 left; then two steps each: 3 and 4 down, 5 and 6 up, 7 and 8 left. */
	.one b {
		width: 900%;
		transform: translateX(calc(var(--stand) * -100% / 9));
	}
	.down {
		--stand: 0;
		--step: 3;
	}
	.up {
		--stand: 1;
		--step: 5;
	}
	.side {
		--stand: 2;
		--step: 7;
	}
	[data-face='right'] {
		transform: scaleX(-1);
	}
	.mon b {
		width: 200%;
		animation: bob 0.5s steps(1) var(--delay) infinite;
	}
	@keyframes bob {
		50% {
			transform: translateX(-50%);
		}
	}
	/* The games' walk: a new frame every 8 pixels. Feet, way and turn share a delay, and every way is a whole
	   number of walks, so they never part. */
	:is(.marches, .across, .along) .one b {
		animation: feet 0.8s steps(1) var(--delay) infinite;
	}
	@keyframes feet {
		0% {
			transform: translateX(calc(var(--step) * -100% / 9));
		}
		25%,
		75% {
			transform: translateX(calc(var(--stand) * -100% / 9));
		}
		50% {
			transform: translateX(calc((var(--step) + 1) * -100% / 9));
		}
	}
	.across,
	.along {
		--there: calc(var(--far) * var(--gb) * 16px);
		animation: across calc(var(--far) * 1.6s) linear var(--delay) infinite;
	}
	.along {
		animation-name: along;
	}
	@keyframes across {
		0%,
		100% {
			transform: translateX(calc(var(--there) * -1));
		}
		50% {
			transform: translateX(var(--there));
		}
	}
	@keyframes along {
		0%,
		100% {
			transform: translateY(calc(var(--there) * -1));
		}
		50% {
			transform: translateY(var(--there));
		}
	}
	/* The sheet faces left: mirrored on the way there. */
	.across .one {
		animation: turn calc(var(--far) * 1.6s) steps(1) var(--delay) infinite;
	}
	@keyframes turn {
		0% {
			transform: scaleX(-1);
		}
		50%,
		100% {
			transform: none;
		}
	}
	.along .one {
		animation: shown calc(var(--far) * 1.6s) steps(1) var(--delay) infinite;
	}
	.along .up {
		animation-name: hidden;
	}
	@keyframes shown {
		0% {
			opacity: 1;
		}
		50%,
		100% {
			opacity: 0;
		}
	}
	@keyframes hidden {
		0% {
			opacity: 0;
		}
		50%,
		100% {
			opacity: 1;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.across,
		.along,
		.across .one,
		.along .one,
		.mon b,
		:is(.marches, .across, .along) .one b {
			animation: none;
		}
		.along .up {
			display: none;
		}
	}
</style>
