<script lang="ts">
	// Turf borders (docs/superpowers/specs/2026-12-15-turf-borders-design.md): round the trees and
	// along the closed edges of a held zone's towns and routes, a 2 GBA px line in the holder's
	// colour with a soft glow, hugging the tree art; the connected maps' lines carry on across the
	// seam in their own zone's colour. The bottom ground layer: one canvas per map, in map pixels,
	// shifted by the frame's camera so it scrolls with the picture mid-step; hidden while the
	// overworld is not free (battles, menus, dialogues, warps).
	import { untrack } from 'svelte';
	import { live } from '#lib/live.svelte.ts';
	import { type HeldBorders, type Scene, bordersOn, camShift, popupClip } from '#lib/ground.ts';
	import { ME_X, ME_Y, SCREEN_H, SCREEN_W, TILE } from '#lib/ghosts.ts';
	import type { BorderPart } from '#lib/api.ts';

	/** Whose ground: /play's own by default, a watched Pib's on a watch screen. */
	let { scene = live }: { scene?: Scene } = $props();

	// The outlines as they came, newest last: at most two. Crossing into the next map, the last one
	// stays on screen, moved into the new map's tiles (bordersOn), until the new one has painted
	// every canvas; then the old one goes. So the lines never blink at a seam.
	type Kept = { id: number; held: HeldBorders; ready: Set<string> };
	let kept = $state<Kept[]>([]);
	let lastSeen: unknown = undefined;
	let made = 0;
	$effect(() => {
		const g = scene.ground;
		const here = scene.here;
		if (!here || g.map !== here.map || g.borders === undefined || g.borders === lastSeen) return;
		lastSeen = g.borders;
		const held = { group: here.you.group, num: here.you.num, parts: g.borders ?? [] };
		untrack(() => (kept = [...kept.slice(-1), { id: ++made, held, ready: new Set() }]));
	});
	// A part's key holds wherever it is moved (its place in its own map), so a crossing keeps its canvas.
	const keyOf = (p: BorderPart) => `${p.group}.${p.num}:${p.x - p.mx},${p.y - p.my}`;
	const drawn = (k: Kept) => k.held.parts.filter((p) => p.look && p.png);
	// The newest outline with every canvas painted is the one shown; a newer one paints unseen.
	const shown = $derived(kept.findLast((k) => drawn(k).every((p) => k.ready.has(keyOf(p)))));

	// Drawn while the overworld is free: the camera may already be on the next map (before "here" says
	// so); bordersOn moves the outline there, or hides it after a warp.
	const cam = $derived(scene.here?.you.free ? scene.cam : null);
	const shift = $derived(cam ? camShift(cam) : null);

	/** Paints the part's white PNG in the canvas's CSS colour (its side's), then says so. */
	function tint(canvas: HTMLCanvasElement, arg: { p: BorderPart; done: () => void }) {
		let png = '';
		const paint = ({ p, done }: { p: BorderPart; done: () => void }) => {
			if (p.png === png) return; // moved, not changed: the canvas has it
			png = p.png ?? '';
			const img = new Image();
			img.onload = () => {
				const g = canvas.getContext('2d');
				if (!g) return;
				canvas.width = img.width;
				canvas.height = img.height;
				g.drawImage(img, 0, 0);
				g.globalCompositeOperation = 'source-in';
				g.fillStyle = getComputedStyle(canvas).color;
				g.fillRect(0, 0, img.width, img.height);
				done();
			};
			img.src = `data:image/png;base64,${p.png}`;
		};
		paint(arg);
		return { update: paint };
	}

	function ready(k: Kept, key: string) {
		k.ready.add(key);
		const whole = drawn(k).every((p) => k.ready.has(keyOf(p)));
		kept = kept.filter((x) => !whole || x.id >= k.id); // the older one goes once this one is whole
	}
</script>

{#if cam && shift && kept.length}
	<div class="layer" style:clip-path={popupClip(cam)} aria-hidden="true">
		<div class="world" style:translate="{(-shift.x / SCREEN_W) * 100}% {(-shift.y / SCREEN_H) * 100}%">
			{#each kept as k (k.id)}
				{#each bordersOn(cam, k.held) ?? [] as p (keyOf(p))}
					<canvas
						data-side={p.look}
						class:unseen={k !== shown}
						use:tint={{ p, done: () => ready(k, keyOf(p)) }}
						style:left="{((ME_X + p.x * TILE) / SCREEN_W) * 100}%"
						style:top="{((ME_Y + p.y * TILE) / SCREEN_H) * 100}%"
						style:width="{((p.w * TILE) / SCREEN_W) * 100}%"
						style:height="{((p.h * TILE) / SCREEN_H) * 100}%"
					></canvas>
				{/each}
			{/each}
		</div>
	</div>
{/if}

<style>
	.layer {
		--px: calc(100cqw / 240);
		position: absolute;
		inset: 0;
		overflow: hidden;
		border-radius: 4px;
		pointer-events: none;
		/* Cut out the player sprite (16x24 px at 112,64) so border lines and glow go behind the player. */
		mask-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 240 160'%3E%3Cpath fill='%23fff' fill-rule='evenodd' d='M0 0h240v160H0zM112 64h16v24h-16z'/%3E%3C/svg%3E");
		-webkit-mask-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 240 160'%3E%3Cpath fill='%23fff' fill-rule='evenodd' d='M0 0h240v160H0zM112 64h16v24h-16z'/%3E%3C/svg%3E");
		mask-size: 100% 100%;
		-webkit-mask-size: 100% 100%;
	}
	.world {
		position: absolute;
		inset: 0;
		opacity: 0.85;
	}
	canvas {
		position: absolute;
		image-rendering: pixelated;
		filter: drop-shadow(0 0 calc(1.5 * var(--px)) currentColor);
	}
	canvas.unseen {
		visibility: hidden;
	}
	canvas[data-side='magma'] {
		color: var(--magma-tint);
	}
	canvas[data-side='aqua'] {
		color: var(--aqua-tint);
	}
</style>
