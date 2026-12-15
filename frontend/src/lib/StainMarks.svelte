<script lang="ts" module>
	// The replay on screen: one at a time; n makes each showing a new URL, so the GIF starts over.
	let showing = $state<{ id: string; n: number } | null>(null);
	let shown = 0;
	/** Plays a stain's replay once over the game (the stain box's Replay). */
	export function playReplay(id: string) {
		showing = { id, n: ++shown };
	}

	// Reaction float (8d, canvas MotionDesk): lands squashed, stretches, drifts up with a sway and fades
	// (2.6 s). With a side it rides that side's starter (Torchic for Magma, Mudkip for Aqua).
	let floats = $state<{ face: Face; at: number; side?: Side; key: number }[]>([]);
	/** Floats face up from the bottom of the screen, at its place (0–5) among the six. */
	export function floatReaction(face: Face, at: number, side?: Side) {
		floats = [...floats, { face, at, side, key: ++shown }];
	}
</script>

<script lang="ts">
	// Bloodstains on your map (social spec, "Bloodstains", "On the screen"): a red splat on each tile
	// where a Pib blacked out, above the prints and under the note glows; a USOABDNTT party wipe is a
	// larger, darker pool with a skull. Stepping onto one with a replay plays
	// it once by itself: centred, red-tinted, rising out of and dissolving into a red haze (v2). In GBA
	// pixels on the 240x160 screen, sized in CSS.
	import { prefersReducedMotion } from 'svelte/motion';
	import { live } from '#lib/live.svelte.ts';
	import { dexSprite, replayGif, type Face, type Side } from '#lib/api.ts';
	import { type Scene, camOn, onTile, tileAt } from '#lib/ground.ts';

	/** Whose ground: /play's own by default, a watched Pib's on a watch screen. */
	let { scene = live }: { scene?: Scene } = $props();
	import { SCREEN_H, SCREEN_W } from '#lib/ghosts.ts';

	const marks = $derived.by(() => {
		const cam = camOn(scene.cam, scene.here);
		if (!cam) return [];
		return (scene.ground.stains ?? []).flatMap((s) => {
			const at = tileAt(s.x, s.y, cam);
			return at ? [{ s, at }] : [];
		});
	});

	// Stepping onto a stain's tile plays its newest replay; stepping off (or opening a menu) stops it.
	let stoodOn = '';
	$effect(() => {
		if (scene !== live) return; // the replay is /play's own: a watch wall would play it on every screen
		const here = scene.here;
		const onStain =
			here && here.you.free && scene.ground.map === here.map ? onTile(scene.ground.stains, here.you).at(-1) : undefined;
		if (!onStain) {
			stoodOn = '';
			showing = null;
			return;
		}
		const tile = `${here!.map}:${here!.you.x},${here!.you.y}`;
		if (tile === stoodOn) return;
		stoodOn = tile;
		if (onStain.replay && !prefersReducedMotion.current) playReplay(onStain.id);
	});

	const starter = { magma: 255, aqua: 258 } as const;
	const left = (x: number) => `${(x / SCREEN_W) * 100}%`;
	const top = (y: number) => `${(y / SCREEN_H) * 100}%`;
</script>

<div class="stains" aria-hidden="true">
	{#each marks as m (m.s.id)}
		<span class="mark" class:wipe={m.s.wipe} style:left={left(m.at.x)} style:top={top(m.at.y)}>
			{#if m.s.wipe}
				<svg viewBox="0 0 16 16" shape-rendering="crispEdges">
					<path fill="#3a0510" d="M6 3h3v1h3v1h1v2h1v3h-1v2h-2v1H8v-1H5v-1H3V9H2V6h2V4h2zM1 3h1v1H1zm13-1h1v1h-1zm0 11h1v1h-1zM0 9h1v1H0zm11 2h1v3h-1zM3 12h1v1H3zm3 2h1v1H6z" />
					<path fill="#7a0c1a" d="M6 4h3v1h3v2h1v3h-1v1h-2v1H8v-1H5v-1H4V9H3V6h2V5h1zM12 9h1v1h-1z" />
					<path fill="#e8dcc8" fill-rule="evenodd" d="M6 5h4v1h1v3h-1v1H9v1H7v-1H6V9H5V6h1zM6 7h1v1H6zM9 7h1v1H9z" />
				</svg>
			{:else}
				<svg viewBox="0 0 16 16" shape-rendering="crispEdges">
					<path fill="#5c0b16" d="M5 7h6v1h1v2h-1v1H4v-1H3V8h2zM2 6h1v1H2zm11 5h1v1h-1zM4 12h1v1H4z" />
					<path fill="#b81d2c" d="M5 8h6v2H4V8h1zm2-1h3v1H7zm4 2h1v1h-1zM6 10h4v1H6zM2 6h1v1H2zm10 1h1v1h-1zm1 4h1v1h-1z" />
					<path fill="#ef4452" d="M6 8h3v1H6zm2 1h2v1H8zM5 9h1v1H5z" />
				</svg>
			{/if}
		</span>
	{/each}
</div>
{#each scene === live ? floats : [] as f (f.key)}
	<span class="float" aria-hidden="true" style:left="{14 + f.at * 14}%" onanimationend={() => (floats = floats.filter((x) => x.key !== f.key))}>
		{#if f.side}<img class="mon" src={dexSprite(starter[f.side])} alt="" onerror={() => (f.side = undefined)} />{/if}
		<img class="face" src="/faces/{f.face}.png" alt="" />
	</span>
{/each}
{#if showing && scene === live}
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
	/* 16x16 pixel-art crimson bloodstain splatter with subtle dark-crimson glow. */
	.mark {
		position: absolute;
		width: calc(16 / 240 * 100%);
		height: calc(16 / 160 * 100%);
		filter: drop-shadow(0 0 calc(1.5 * var(--px)) rgb(190 24 44 / 0.55));
		animation: stain-pulse 2.8s ease-in-out infinite alternate;
	}
	/* A wipe: a 24px pool centred on its tile, darker, with a steady glow. */
	.mark.wipe {
		width: calc(24 / 240 * 100%);
		height: calc(24 / 160 * 100%);
		translate: calc(-4 * var(--px)) calc(-4 * var(--px));
		filter: drop-shadow(0 0 calc(2 * var(--px)) rgb(120 6 20 / 0.9));
		animation: none;
		opacity: 0.95;
	}
	.mark svg {
		display: block;
		width: 100%;
		height: 100%;
	}
	@keyframes stain-pulse {
		from {
			opacity: 0.72;
		}
		to {
			opacity: 0.94;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.mark {
			animation: none;
			opacity: 0.85;
		}
	}
	.float {
		position: absolute;
		bottom: 8%;
		width: 20%;
		max-width: 64px;
		aspect-ratio: 1;
		translate: -50% 0;
		z-index: 6; /* over the stain box */
		pointer-events: none;
		transform-origin: 50% 100%;
		animation: float 2.6s ease-out both;
	}
	.float .mon {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		image-rendering: pixelated;
	}
	.float .face {
		position: absolute;
		right: 0;
		bottom: 4%;
		width: 42%;
	}
	.float:not(:has(.mon)) .face {
		inset: 20%;
		width: 60%;
	}
	@keyframes float {
		0% {
			opacity: 0;
			transform: translateY(0) scale(1.35, 0.6);
		}
		7% {
			opacity: 1;
			transform: translateY(-4px) scale(0.85, 1.2);
		}
		14% {
			transform: translateY(-10px) scale(1);
		}
		45% {
			transform: translateY(-60px) translateX(6px);
		}
		70% {
			opacity: 1;
		}
		100% {
			opacity: 0;
			transform: translateY(-130px) translateX(-4px);
		}
	}
	@keyframes float-fade {
		0%,
		100% {
			opacity: 0;
		}
		10%,
		70% {
			opacity: 1;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.float {
			animation-name: float-fade;
		}
	}
	/* The replay: centred, red-tinted, translucent so the game stays readable underneath. */
	.replay {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		pointer-events: none;
		background: radial-gradient(closest-side, rgb(255 77 94 / 0.18), transparent);
		animation: haze 6s ease-in-out both;
	}
	.replay img {
		width: 68%;
		image-rendering: pixelated;
		filter: sepia(1) saturate(4) hue-rotate(-50deg) brightness(0.95);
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
			filter: sepia(1) saturate(4) hue-rotate(-50deg) blur(6px);
		}
		15%,
		85% {
			opacity: 0.5;
			transform: none;
			filter: sepia(1) saturate(4) hue-rotate(-50deg) brightness(0.95); /* sharp between the hazes */
		}
		100% {
			opacity: 0;
			transform: translateY(-8%) scale(1.05);
			filter: sepia(1) saturate(4) hue-rotate(-50deg) blur(8px);
		}
	}
	/* Reduced motion: no rise, no haze; it shows for the replay's length and goes. */
	.replay.still {
		animation: still 5.5s step-end both;
	}
	.replay.still img {
		opacity: 0.5;
		animation: still 5.5s step-end both;
	}
	@keyframes still {
		to {
			opacity: 0;
		}
	}
</style>
