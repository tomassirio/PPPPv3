<script lang="ts">
	// Turf borders (docs/superpowers/specs/2026-12-15-turf-borders-design.md): on a held zone's town or
	// route, the walkable ground outlined in the holder's colour, 1 GBA pixel with a dark rim past it.
	// The bottom ground layer: one SVG in map pixels, shifted by the frame's camera so it scrolls with
	// the picture mid-step; hidden while the overworld is not free (battles, menus, dialogues, warps).
	import { live } from '#lib/live.svelte.ts';
	import { camOn, camShift } from '#lib/ground.ts';
	import { ME_X, ME_Y, SCREEN_H, SCREEN_W, TILE } from '#lib/ghosts.ts';
	import { borderPaths } from '#lib/borders.ts';

	const borders = $derived(live.ground.borders ?? null);
	const paths = $derived(borders ? borderPaths(borders.edges) : null);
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
	const cam = $derived(camOn(live.cam, live.here));
	const shift = $derived(cam ? camShift(cam) : null);
</script>

{#if borders && paths && shift}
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
				<path class="edge" d={paths.edge} />
				<path class="line" d={paths.line} />
			</svg>
		</div>
	</div>
{/if}

<style>
	.layer {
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
		opacity: 0.9;
	}
	svg[data-side='magma'] {
		--c: var(--magma);
		--rim: var(--magma-ink);
	}
	svg[data-side='aqua'] {
		--c: var(--aqua);
		--rim: var(--aqua-ink);
	}
	.line {
		fill: var(--c);
	}
	.edge {
		fill: var(--rim);
		opacity: 0.85;
	}
</style>
