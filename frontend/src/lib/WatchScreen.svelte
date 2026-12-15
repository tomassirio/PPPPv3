<script lang="ts">
	// One watched screen (/watch, admin): live from /ws/watch while their player has the console open,
	// else the last frame kept, greyed, with when it was seen. Read only: no keys, no sound, ever. Over
	// the frame, the watched Pib's ground as their /play draws it (borders, prints, stains, note glows,
	// ghosts), from the parts the socket carries beside the frames.
	import * as brain from '#lib/api.ts';
	import { camOf, CAM_LEN, Frames, W, H } from '#lib/screen.ts';
	import { ago } from '#lib/alerts.ts';
	import { takePart, type Scene } from '#lib/ground.ts';
	import Borders from '#lib/Borders.svelte';
	import Prints from '#lib/Prints.svelte';
	import StainMarks from '#lib/StainMarks.svelte';
	import NoteGlows from '#lib/NoteGlows.svelte';
	import Ghosts from '#lib/Ghosts.svelte';

	let { pib, online, lastSeen, now }: { pib: number; online: boolean; lastSeen: string | null; now: number } = $props();

	const seen = $derived(lastSeen ? ago(lastSeen, now) : null);
	let canvas: HTMLCanvasElement | undefined = $state();
	let live = $state(false); // a frame came on the open socket
	let attempt = $state(0); // a socket that closed while the wall still says online opens again
	const scene = $state<Scene>({ cam: null, here: null, ground: { map: '' } });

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
		<Borders {scene} />
		<Prints {scene} />
		<StainMarks {scene} />
		<NoteGlows {scene} />
		<Ghosts {scene} />
	{/if}
	{#if !live}
		<div class="still">
			{#if lastSeen}<img src={brain.watchLast(pib, Date.parse(lastSeen))} alt="Last frame" width={W} height={H} />{/if}
			<span class="seen">{online ? 'Connecting…' : seen ? `Offline · seen ${seen === 'now' ? 'just now' : `${seen} ago`}` : 'Offline'}</span>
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
		background: #0b0d12;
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
	}
	.still img {
		position: absolute;
		inset: 0;
		filter: grayscale(1) brightness(0.55);
	}
	.seen {
		position: relative;
		padding: 4px 10px;
		border-radius: 999px;
		background: rgb(0 0 0 / 0.6);
		color: #e8e8e8;
		font-size: 0.75rem;
		font-weight: 600;
	}
</style>
