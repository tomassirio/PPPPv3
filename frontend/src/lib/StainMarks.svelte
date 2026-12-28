<script lang="ts" module>
	import { underYou } from '#lib/ground.ts';
	// The replay on screen: one at a time; n makes each showing a new URL, so the GIF starts over.
	let showing = $state<{ id: string; n: number } | null>(null);
	let shown = 0;
	// leaving: fading out after you stepped off the stain (a cut looked abrupt), then gone.
	let leaving = $state(false);
	let leaveTimer: ReturnType<typeof setTimeout> | undefined;
	// Track mounted live StainMarks so playReplay/floatReaction are safe no-ops when stains are off.
	let liveMounted = 0;
	/** Plays a stain's replay once over the game (the stain box's Replay). */
	export function playReplay(id: string) {
		if (liveMounted <= 0) return;
		clearTimeout(leaveTimer);
		leaving = false;
		showing = { id, n: ++shown };
	}
	/** Fades the replay out (0.6 s), then takes it away. */
	function fadeReplay() {
		if (!showing || leaving) return;
		leaving = true;
		leaveTimer = setTimeout(() => {
			showing = null;
			leaving = false;
		}, 600);
	}
	/** Whether a replay is on screen: the stain's caption waits for it (souls-marks spec). */
	export const replaying = () => showing !== null;

	// Reaction float (8d, canvas MotionDesk): lands squashed, stretches, drifts up with a sway and fades
	// (2.6 s). With a side it rides that side's starter (Torchic for Magma, Mudkip for Aqua).
	let floats = $state<{ face: Face; at: number; side?: Side; key: number }[]>([]);
	/** Floats face up from the bottom of the screen, at its place (0–5) among the six. */
	export function floatReaction(face: Face, at: number, side?: Side) {
		if (liveMounted <= 0) return;
		floats = [...floats, { face, at, side, key: ++shown }];
	}
</script>

<script lang="ts">
	// Bloodstains on your map (social spec, "Bloodstains", "On the screen"): a red splat on each tile
	// where a Pib blacked out, above the prints and under the note glows; a USOABDNTT party wipe is a
	// larger, darker pool with a skull. Stepping onto one with a replay plays
	// it once by itself: centred, red-tinted, rising out of and dissolving into a red haze (v2). In GBA
	// pixels on the 240x160 screen, sized in CSS.
	import { effects } from '#lib/calm.svelte.ts';
	import { live } from '#lib/live.svelte.ts';
	import { dexSprite, replayGif, type Face, type Side } from '#lib/api.ts';
	import { type Scene, camOn, onTile, popupClip, tileAt } from '#lib/ground.ts';

	/** Whose ground: /play's own by default, a watched Pib's on a watch screen. */
	let { scene = live }: { scene?: Scene } = $props();
	import { SCREEN_H, SCREEN_W } from '#lib/ghosts.ts';

	const cam = $derived(camOn(scene.cam, scene.here));
	const marks = $derived.by(() => {
		if (!cam) return [];
		return (scene.ground.stains ?? []).flatMap((s) => {
			const at = tileAt(s.x, s.y, cam);
			return at ? [{ s, at }] : [];
		});
	});

	$effect(() => {
		if (scene !== live) return;
		liveMounted++;
		return () => {
			if (--liveMounted <= 0) {
				clearTimeout(leaveTimer);
				showing = null;
				leaving = false;
				floats = [];
			}
		};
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
			fadeReplay();
			return;
		}
		const tile = `${here!.map}:${here!.you.x},${here!.you.y}`;
		if (tile === stoodOn) return;
		stoodOn = tile;
		if (onStain.replay && !effects.calm) playReplay(onStain.id);
	});

	// Who blacked out where the replay plays: you, or their handle.
	const fallen = $derived.by(() => {
		const s = showing && live.ground.stains?.find((x) => x.id === showing!.id);
		return s ? (s.mine ? 'You' : s.handle) : '';
	});

	const starter = { magma: 255, aqua: 258 } as const;
	const left = (x: number) => `${(x / SCREEN_W) * 100}%`;
	const top = (y: number) => `${(y / SCREEN_H) * 100}%`;
</script>

<div class="stains" style:clip-path={popupClip(cam)} aria-hidden="true">
	{#each marks as m (m.s.id)}
		<span class="mark" class:wipe={m.s.wipe} class:under={underYou(m.at)} style:left={left(m.at.x)} style:top={top(m.at.y)} style:--beat="{((m.s.x * 7 + m.s.y * 3) % 11) * 0.7}s">
			{#if m.s.wipe}
				<svg viewBox="0 0 16 16" shape-rendering="crispEdges">
					<path fill="#2a030a" d="M5 4h5v1h2v1h2v2h1v3h-1v1h-2v1H9v1H5v-1H3v-1H2v-1H1V7h1V6h1V5h2zM0 9h1v1H0zm15-4h1v1h-1zM2 14h1v1H2zm11 0h1v1h-1z" />
					<path fill="#5e0714" d="M5 5h5v1h2v1h2v4h-2v1H9v1H5v-1H3v-1H2V7h1V6h2z" />
					<path fill="#e8dcc8" fill-rule="evenodd" d="M6 5h4v1h1v3h-1v1H9v1H7v-1H6V9H5V6h1zM6 7h1v1H6zM9 7h1v1H9z" />
				</svg>
			{:else}
				<svg class="shade" viewBox="0 0 16 16" shape-rendering="crispEdges">
					<path d="M7 1h2v1h1v2H9v1h2v1h1v3h-1V7h-1v4H9v1H7v-1H6V7H5v2H4V6h1V5h2V4H6V2h1z" />
				</svg>
				<svg viewBox="0 0 16 16" shape-rendering="crispEdges">
					<path fill="#3d040d" d="M4 9h3V8h4v1h2v1h1v3h-1v1h-3v1H6v-1H3v-1H2v-3h2zM0 11h1v1H0zm15-2h1v1h-1zM5 15h1v1H5z" />
					<path fill="#6e0a18" d="M4 10h3V9h4v1h2v3h-3v1H6v-1H3v-3h1z" />
					<path fill="#9a1424" d="M6 10h5v1h1v1H9v1H6v-1H4v-1h2z" />
					<path fill="#e05a68" d="M8 10h2v1H8z" />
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
		<div class="replay-wrap" class:leaving>
			<div
				class="replay"
				class:still={effects.calm}
				onanimationend={(e) => e.target === e.currentTarget && (showing = null)}
				role="img"
				aria-label={fallen ? `Replay of ${fallen} blacking out` : 'Replay of a blackout'}
			>
				<div class="shot">
					{#if fallen}<p class="who"><b>{fallen}</b> blacked out here</p>{/if}
					<img src={replayGif(showing.id, showing.n)} alt="" />
				</div>
			</div>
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
	/* A pool of blood on the tile (souls-marks spec): dark, wet, a ring rippling out of it and a pale
	   figure standing in it for a moment now and then, each stain on its own beat (--beat). */
	.mark {
		position: absolute;
		width: calc(16 / 240 * 100%);
		height: calc(16 / 160 * 100%);
		filter: drop-shadow(0 0 calc(1.5 * var(--px)) rgb(150 10 30 / 0.6));
	}
	.mark::after {
		content: '';
		position: absolute;
		left: 10%;
		right: 10%;
		top: 52%;
		height: 36%;
		border: max(1px, calc(0.6 * var(--px))) solid rgb(220 60 80 / 0.7);
		border-radius: 50%;
		opacity: 0;
		animation: ripple 3.6s ease-out infinite;
		animation-delay: var(--beat, 0s);
	}
	/* A wipe: a 24px pool centred on its tile, darker, its ripple wider. */
	.mark.wipe {
		width: calc(24 / 240 * 100%);
		height: calc(24 / 160 * 100%);
		translate: calc(-4 * var(--px)) calc(-4 * var(--px));
		filter: drop-shadow(0 0 calc(2 * var(--px)) rgb(120 6 20 / 0.9));
	}
	.mark.wipe::after {
		inset: 25% 0 10%;
		height: auto;
	}
	.mark.under {
		opacity: 0.6;
	}
	.mark.under .shade {
		display: none;
	}
	.mark svg {
		position: absolute;
		inset: 0;
		display: block;
		width: 100%;
		height: 100%;
	}
	.mark .shade {
		fill: #ffc2c8;
		opacity: 0;
		filter: blur(calc(0.3 * var(--px))) drop-shadow(0 0 var(--px) rgb(255 90 110 / 0.8));
		animation: shade 7.7s linear infinite;
		animation-delay: var(--beat, 0s);
	}
	@keyframes ripple {
		0% {
			opacity: 0;
			scale: 0.35;
		}
		15% {
			opacity: 0.8;
		}
		70%,
		100% {
			opacity: 0;
			scale: 1.25;
		}
	}
	/* Mostly nothing; a flicker in, a held moment, a flicker out. */
	@keyframes shade {
		0%,
		60%,
		100% {
			opacity: 0;
		}
		62% {
			opacity: 0.3;
		}
		63% {
			opacity: 0.08;
		}
		65%,
		74% {
			opacity: 0.35;
		}
		75% {
			opacity: 0.1;
		}
		76% {
			opacity: 0.28;
		}
		80% {
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.mark::after,
		.mark .shade {
			display: none;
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
	/* The replay: centred, red-tinted, over a dark vignette; nothing covers it (the caption waits). */
	.replay-wrap {
		position: absolute;
		inset: 0;
		z-index: 4; /* over the ground, under the box */
		pointer-events: none;
		transition: opacity 0.6s ease-out;
	}
	.replay-wrap.leaving {
		opacity: 0;
	}
	.replay {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		pointer-events: none;
		background: radial-gradient(closest-side, rgb(120 8 24 / 0.2), rgb(8 2 4 / 0.32) 75%, rgb(8 2 4 / 0.45));
		animation: haze 6s ease-in-out both;
	}
	.shot {
		width: 72%;
		display: grid;
		gap: 0.4em;
		justify-items: center;
		animation: rise 6s ease-in-out both;
	}
	/* The caption's serif and warm off-white (souls-marks spec), over the replay. */
	.who {
		margin: 0;
		font-family: 'Iowan Old Style', 'Palatino Linotype', Palatino, Georgia, serif;
		font-size: clamp(0.8rem, 3.4cqw, 1.15rem);
		letter-spacing: 0.02em;
		color: rgb(240 228 210 / 0.92);
		text-shadow: 0 1px 6px rgb(0 0 0 / 0.85);
	}
	.who b {
		font-weight: 600;
		color: rgb(232 120 110);
	}
	.replay img {
		width: 100%;
		image-rendering: pixelated;
		box-shadow: 0 0 24px rgb(160 16 36 / 0.55);
		filter: sepia(0.55) saturate(2.2) hue-rotate(-28deg);
		opacity: 0.68; /* the game shows through */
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
			filter: blur(6px);
		}
		15%,
		85% {
			opacity: 1;
			transform: none;
			filter: none; /* sharp between the hazes */
		}
		100% {
			opacity: 0;
			transform: translateY(-8%) scale(1.05);
			filter: blur(8px);
		}
	}
	/* Reduced motion: no rise, no haze; it shows for the replay's length and goes. */
	.replay.still {
		animation: still 5.5s step-end both;
	}
	.replay.still .shot {
		animation: still 5.5s step-end both;
	}
	@keyframes still {
		to {
			opacity: 0;
		}
	}
</style>
