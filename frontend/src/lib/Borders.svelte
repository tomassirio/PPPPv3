<script lang="ts">
	// Turf borders (docs/superpowers/specs/2026-12-15-turf-borders-design.md): on a held zone's town or
	// route, the walkable ground outlined in the holder's colour, 1 GBA pixel with a soft glow. The
	// bottom ground layer: one SVG in map pixels, shifted by the frame's camera so it scrolls with the
	// picture mid-step; hidden while the overworld is not free (battles, menus, dialogues, warps).
	import { live } from '#lib/live.svelte.ts';
	import { type Scene, camOn, camShift } from '#lib/ground.ts';
	import { ME_X, ME_Y, SCREEN_H, SCREEN_W, TILE } from '#lib/ghosts.ts';
	import { borderPath } from '#lib/borders.ts';

	/** Whose ground: /play's own by default, a watched Pib's on a watch screen. */
	let { scene = live }: { scene?: Scene } = $props();

	const borders = $derived(scene.ground.borders ?? null);
	const path = $derived(borders ? borderPath(borders.edges) : '');
	// The map's size in pixels, as far as its runs reach (+1 tile: a run's line may sit past it).
	const size = $derived.by(() => {
		let w = 1;
		let h = 1;
		for (const [x, y, n, side] of borders?.edges ?? []) {
			w = Math.max(w, x + (side === 'u' || side === 'd' ? n : 1));
			h = Math.max(h, y + (side === 'u' || side === 'd' ? 1 : n));
		}
		return { w: w * TILE, h: h * TILE };
	});
	const cam = $derived(camOn(scene.cam, scene.here));
	const shift = $derived(cam ? camShift(cam) : null);
</script>

{#if borders && path && shift}
	<div class="layer" aria-hidden="true">
		<div class="world" style:translate="{(-shift.x / SCREEN_W) * 100}% {(-shift.y / SCREEN_H) * 100}%">
			<svg
				data-side={borders.look}
				viewBox="0 0 {size.w} {size.h}"
				shape-rendering="crispEdges"
				style:left="{(ME_X / SCREEN_W) * 100}%"
				style:top="{(ME_Y / SCREEN_H) * 100}%"
				style:width="{(size.w / SCREEN_W) * 100}%"
				style:height="{(size.h / SCREEN_H) * 100}%"
			>
				<path d={path} />
			</svg>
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
	}
	svg {
		position: absolute;
		overflow: visible;
		opacity: 0.85;
		filter: drop-shadow(0 0 calc(1.5 * var(--px)) var(--c));
	}
	svg[data-side='magma'] {
		--c: var(--magma-tint);
	}
	svg[data-side='aqua'] {
		--c: var(--aqua-tint);
	}
	path {
		fill: var(--c);
	}
</style>
