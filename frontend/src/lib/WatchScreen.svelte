<script lang="ts">
	// One watched screen (/watch, admin): live from /ws/watch while their player has the console open,
	// else the last frame kept, greyed, with when it was seen. Read only: no keys, no sound, ever. Over
	// the frame, the watched Pib's ground as their /play draws it (borders, prints, stains, note glows,
	// ghosts), from the parts the socket carries beside the frames.
	import * as brain from '#lib/api.ts';
	import { camOf, CAM_LEN, Frames, W, H } from '#lib/screen.ts';
	import { ago } from '#lib/alerts.ts';
	import { takePart, type Scene } from '#lib/ground.ts';
	import { loadPrefs } from '#lib/prefs.ts';
	import Borders from '#lib/Borders.svelte';
	import Prints from '#lib/Prints.svelte';
	import StainMarks from '#lib/StainMarks.svelte';
	import NoteGlows from '#lib/NoteGlows.svelte';
	import Buddy from '#lib/Buddy.svelte';
	import Ghosts from '#lib/Ghosts.svelte';

	// place: where they last stood (the scoreboard's), when; its game screen stands in for a last frame.
	type Place = { id?: string; name?: string; at: string; look: brain.Side | null };
	let { pib, online, lastSeen, now, place = null }: { pib: number; online: boolean; lastSeen: string | null; now: number; place?: Place | null } = $props();
	let noFrame = $state(false); // the last frame is gone (404)
	const when = $derived.by(() => {
		const at = lastSeen ?? place?.at;
		const a = at ? ago(at, now) : '';
		return a && `Last seen ${a === 'now' ? 'just now' : `${a} ago`}${place?.name ? ` in ${place.name}` : ''}`;
	});

	let canvas: HTMLCanvasElement | undefined = $state();
	let live = $state(false); // a frame came on the open socket
	let attempt = $state(0); // a socket that closed while the wall still says online opens again
	const scene = $state<Scene>({ cam: null, here: null, ground: { map: '' } });
	let overlays = $state(loadPrefs().overlays);

	$effect(() => {
		const sync = () => (overlays = loadPrefs().overlays);
		addEventListener('storage', sync);
		addEventListener('pppp:audio-prefs', sync);
		return () => {
			removeEventListener('storage', sync);
			removeEventListener('pppp:audio-prefs', sync);
		};
	});

	$effect(() => {
		void attempt;
		if (!online || !canvas) return;
		const ctx = canvas.getContext('2d')!;
		const image = ctx.createImageData(W, H);
		const frames = new Frames();
		let chain = Promise.resolve(); // frames are deltas: decode strictly in order
		let retry: ReturnType<typeof setTimeout> | undefined;
		let camKey = ''; // the last frame's camera bytes: scene.cam changes only when they do
		const ws = brain.watchSocket(pib);
		ws.binaryType = 'arraybuffer';
		ws.onmessage = (e) => {
			if (typeof e.data === 'string') {
				try {
					takePart(scene, JSON.parse(e.data) ?? {});
				} catch {
					// not ours: ignore, never break the socket
				}
				return;
			}
			const msg = new Uint8Array(e.data);
			if (msg[0] !== 0x56 /* V */) return;
			const v = msg.subarray(1);
			chain = chain
				.then(() => frames.apply(v))
				.then((px) => {
					image.data.set(px);
					ctx.putImageData(image, 0, 0);
					live = true;
					const k = v.subarray(1, 1 + CAM_LEN).join();
					if (k !== camKey) {
						camKey = k;
						scene.cam = camOf(v); // with the picture: the ground layers redraw in the same paint
					}
				});
		};
		ws.onclose = () => {
			live = false;
			scene.cam = null;
			scene.here = null;
			scene.ground = { map: '' };
			retry = setTimeout(() => attempt++, 10_000); // the wall's next read stops this once offline
		};
		return () => {
			clearTimeout(retry);
			ws.onclose = null;
			ws.close();
			live = false;
			scene.cam = null;
		};
	});
</script>

<div class="screen" class:live>
	<canvas bind:this={canvas} width={W} height={H} aria-label="Live screen"></canvas>
	{#if live}
		{#if overlays.borders}<Borders {scene} />{/if}
		{#if overlays.prints}<Prints {scene} />{/if}
		{#if overlays.stains}<StainMarks {scene} />{/if}
		{#if overlays.notes}<NoteGlows {scene} />{/if}
		{#if overlays.buddy}<Buddy {scene} />{/if}
		{#if overlays.ghosts}<Ghosts {scene} buddies={overlays.buddy} />{/if}
	{/if}
	{#if !live}
		<div class="still">
			{#if lastSeen && !noFrame}<img src={brain.watchLast(pib, Date.parse(lastSeen))} alt="Last frame" width={W} height={H} onerror={() => (noFrame = true)} />
			{:else if place?.id}<img class="place" src={brain.zoneScene(place.id, place.look)} alt="" width={W} height={H} />{/if}
			<span class="seen">{online ? 'Connecting…' : when || 'Offline'}</span>
		</div>
	{/if}
</div>

<style>
	.screen {
		position: relative;
		container-type: inline-size; /* the ground layers size from it (cqw) */
		aspect-ratio: 3 / 2;
		border-radius: 8px;
		overflow: hidden;
		background:
			radial-gradient(ellipse 85% 75% at 50% 42%, #151e2e 0%, #0b0f18 75%),
			#0b0d12;
	}
	canvas,
	img {
		display: block;
		width: 100%;
		height: 100%;
		image-rendering: pixelated;
	}
	.screen:not(.live) canvas {
		visibility: hidden;
	}
	.still {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		background:
			repeating-linear-gradient(
				0deg,
				rgb(255 255 255 / 0.025) 0 1px,
				transparent 1px 4px
			);
	}
	.still img {
		position: absolute;
		inset: 0;
		filter: grayscale(0.85) brightness(0.48) contrast(1.06);
	}
	.still .place {
		filter: saturate(0.6) brightness(0.55);
	}
	.seen {
		position: relative;
		z-index: 1;
		padding: 4px 11px;
		border-radius: 999px;
		background: rgb(8 12 20 / 0.78);
		border: 1px solid rgb(255 255 255 / 0.12);
		color: #d8e1ee;
		font-size: 0.72rem;
		font-weight: 650;
		letter-spacing: 0.02em;
		backdrop-filter: blur(4px);
	}
</style>
