<script lang="ts">
	// Turf borders (docs/superpowers/specs/2026-12-15-turf-borders-design.md): round the trees and
	// along the closed edges of a held zone's towns and routes, a 2 GBA px line in the holder's
	// colour with a soft glow, hugging the tree art; the connected maps' lines carry on across the
	// seam in their own zone's colour. The bottom ground layer: one canvas per map, in map pixels,
	// shifted by the frame's camera so it scrolls with the picture mid-step; hidden while the
	// overworld is not free (battles, menus, dialogues, warps).
	import { live } from '#lib/live.svelte.ts';
	import { type Scene, camOn, camShift } from '#lib/ground.ts';
	import { ME_X, ME_Y, SCREEN_H, SCREEN_W, TILE } from '#lib/ghosts.ts';
	import type { BorderPart } from '#lib/api.ts';

	/** Whose ground: /play's own by default, a watched Pib's on a watch screen. */
	let { scene = live }: { scene?: Scene } = $props();

	const parts = $derived(scene.ground.borders ?? []);
	const cam = $derived(camOn(scene.cam, scene.here));
	const shift = $derived(cam ? camShift(cam) : null);

	/** Paints the part's white PNG in the canvas's CSS colour (its side's). */
	function tint(canvas: HTMLCanvasElement, part: BorderPart) {
		const paint = (p: BorderPart) => {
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
			};
			img.src = `data:image/png;base64,${p.png}`;
		};
		paint(part);
		return { update: paint };
	}
</script>

{#if parts.length && shift}
	<div class="layer" aria-hidden="true">
		<div class="world" style:translate="{(-shift.x / SCREEN_W) * 100}% {(-shift.y / SCREEN_H) * 100}%">
			{#each parts as p (`${p.x},${p.y}`)}
				<canvas
					data-side={p.look}
					use:tint={p}
					style:left="{((ME_X + p.x * TILE) / SCREEN_W) * 100}%"
					style:top="{((ME_Y + p.y * TILE) / SCREEN_H) * 100}%"
					style:width="{((p.w * TILE) / SCREEN_W) * 100}%"
					style:height="{((p.h * TILE) / SCREEN_H) * 100}%"
				></canvas>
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
	canvas[data-side='magma'] {
		color: var(--magma-tint);
	}
	canvas[data-side='aqua'] {
		color: var(--aqua-tint);
	}
</style>
