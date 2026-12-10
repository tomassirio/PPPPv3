<script lang="ts" module>
	// The replay on screen: one at a time; n makes each showing a new URL, so the GIF starts over.
	let showing = $state<{ id: string; n: number } | null>(null);
	let shown = 0;
	/** Plays a stain's replay once over the game (the stain box's Replay). */
	export function playReplay(id: string) {
		showing = { id, n: ++shown };
	}
</script>

<script lang="ts">
	// Bloodstains on your map (social spec, "Bloodstains", "On the screen"): a red splat on each tile
	// where a Pib blacked out, above the prints and under the note glows. Stepping onto one with a replay plays
	// it once by itself: centred, red-tinted, rising out of and dissolving into a red haze (v2). In GBA
	// pixels on the 240x160 screen, sized in CSS.
	import { prefersReducedMotion } from 'svelte/motion';
	import { live } from '#lib/live.svelte.ts';
	import { replayGif } from '#lib/api.ts';
	import { camOn, onTile, tileAt } from '#lib/ground.ts';
	import { SCREEN_H, SCREEN_W } from '#lib/ghosts.ts';

	const marks = $derived.by(() => {
		const cam = camOn(live.cam, live.here);
		if (!cam) return [];
		return (live.ground.stains ?? []).flatMap((s) => {
			const at = tileAt(s.x, s.y, cam);
			return at ? [{ s, at }] : [];
		});
	});

	// Stepping onto a stain's tile (not standing there already) plays its newest replay, motion allowed.
	let stoodOn = '';
	$effect(() => {
		const here = live.here;
		const tile = here && live.ground.map === here.map ? `${here.map}:${here.you.x},${here.you.y}` : '';
		if (tile === stoodOn) return;
		stoodOn = tile;
		const s = here && tile ? onTile(live.ground.stains, here.you).at(-1) : undefined;
		if (s?.replay && here?.you.free && !prefersReducedMotion.current) playReplay(s.id);
	});

	const left = (x: number) => `${(x / SCREEN_W) * 100}%`;
	const top = (y: number) => `${(y / SCREEN_H) * 100}%`;
</script>

<div class="stains" aria-hidden="true">
	{#each marks as m (m.s.id)}
		<span class="mark" style:left={left(m.at.x)} style:top={top(m.at.y)}><i></i></span>
	{/each}
</div>
{#if showing}
	{#key showing.n}
		<div class="replay" class:still={prefersReducedMotion.current} onanimationend={() => (showing = null)} role="img" aria-label="Replay of a blackout">
			<img src={replayGif(showing.id, showing.n)} alt="" />
		</div>
	{/key}
{/if}

<style>
	.stains {
		--px: calc(100cqw / 240); /* .screen is the container */
		position: absolute;
		inset: 0;
		overflow: hidden;
		border-radius: 4px;
		pointer-events: none;
	}
	/* 16x16 on its tile, a centred 12x8 splat: --alert at 0.8, a 1 px --magma-shade rim; no motion. */
	.mark {
		position: absolute;
		width: calc(16 / 240 * 100%);
		height: calc(16 / 160 * 100%);
	}
	.mark i {
		position: absolute;
		left: calc(2 * var(--px));
		top: calc(4 * var(--px));
		width: calc(12 * var(--px));
		height: calc(8 * var(--px));
		box-sizing: border-box;
		border: var(--px) solid var(--magma-shade);
		border-radius: 55% 45% 60% 40% / 50% 60% 40% 50%;
		background: color-mix(in srgb, var(--alert) 80%, transparent);
	}
	/* The replay: centred, red-tinted, rising out of a red haze and dissolving back into it. */
	.replay {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		pointer-events: none;
		background: radial-gradient(closest-side, rgb(255 77 94 / 0.35), transparent);
		animation: haze 6s ease-in-out both;
	}
	.replay img {
		width: 70%;
		image-rendering: pixelated;
		filter: sepia(1) saturate(5) hue-rotate(-50deg) brightness(0.9);
		mix-blend-mode: screen;
		animation: rise 6s ease-in-out both;
	}
	@keyframes haze {
		0%,
		100% {
			opacity: 0;
		}
		12%,
		85% {
			opacity: 1;
		}
	}
	@keyframes rise {
		0% {
			opacity: 0;
			transform: translateY(12%) scale(0.9);
			filter: sepia(1) saturate(5) hue-rotate(-50deg) blur(6px);
		}
		15%,
		85% {
			opacity: 1;
			transform: none;
			filter: sepia(1) saturate(5) hue-rotate(-50deg) brightness(0.9); /* sharp between the hazes */
		}
		100% {
			opacity: 0;
			transform: translateY(-8%) scale(1.05);
			filter: sepia(1) saturate(5) hue-rotate(-50deg) blur(8px);
		}
	}
	/* Reduced motion: no rise, no haze; it shows for the replay's length and goes. */
	.replay.still,
	.replay.still img {
		animation: still 5.5s step-end both;
	}
	@keyframes still {
		to {
			opacity: 0;
		}
	}
</style>
