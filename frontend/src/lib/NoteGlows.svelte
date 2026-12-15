<script lang="ts">
	// Notes on the ground, under the ghosts (social spec, "On the screen"): a glow on each note's tile,
	// public notes in --contested, team notes in their side's colour, pulsing. On the frame's camera,
	// so a glow stays on its tile while you walk; hidden while the overworld is not running.
	import { live } from '#lib/live.svelte.ts';
	import { type Scene, camOn, tileAt } from '#lib/ground.ts';

	/** Whose ground: /play's own by default, a watched Pib's on a watch screen. */
	let { scene = live }: { scene?: Scene } = $props();
	import { SCREEN_H, SCREEN_W } from '#lib/ghosts.ts';

	const glows = $derived.by(() => {
		const cam = camOn(scene.cam, scene.here);
		if (!cam) return [];
		return (scene.ground.notes ?? []).flatMap((n) => {
			const t = tileAt(n.x, n.y, cam);
			return t ? [{ id: n.id, ...t, side: n.scope === 'team' ? n.side : undefined }] : [];
		});
	});
</script>

<div class="layer" aria-hidden="true">
	{#each glows as g (g.id)}
		<span class="glow" data-side={g.side} style:left="{(g.x / SCREEN_W) * 100}%" style:top="{(g.y / SCREEN_H) * 100}%">
			<svg viewBox="0 0 16 16" shape-rendering="crispEdges">
				<path class="rim" d="M3 5h10v6H3z" />
				<path class="bar" d="M4 6h5v1H4zm6 0h2v1h-2zM4 8h2v1H4zm3 0h5v1H7zM5 10h4v1H5zm5 0h2v1h-2z" />
				<path class="core" d="M5 6h3v1H5zm3 2h3v1H8zm-2 2h2v1H6z" />
			</svg>
		</span>
	{/each}
</div>

<style>
	.layer {
		--px: calc(100cqw / 240);
		position: absolute;
		inset: 0;
		overflow: hidden;
		border-radius: 4px;
		pointer-events: none;
	}
	/* 16x16 pixel-art glowing floor inscription (Souls-style rune script) with soft aura. */
	.glow {
		--c: var(--contested);
		position: absolute;
		width: calc(16 / 240 * 100%);
		height: calc(16 / 160 * 100%);
		filter: drop-shadow(0 0 calc(2 * var(--px)) color-mix(in srgb, var(--c) 85%, transparent));
		animation: pulse 2.2s ease-in-out infinite alternate;
	}
	.glow[data-side] {
		--c: var(--accent);
	}
	.glow svg {
		display: block;
		width: 100%;
		height: 100%;
	}
	.glow .rim {
		fill: color-mix(in srgb, var(--c) 18%, #0c1014);
		opacity: 0.55;
	}
	.glow .bar {
		fill: var(--c);
	}
	.glow .core {
		fill: color-mix(in srgb, var(--c) 45%, #fff);
	}
	@keyframes pulse {
		from {
			opacity: 0.65;
		}
		to {
			opacity: 1;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.glow {
			animation: none;
			opacity: 0.9;
		}
	}
</style>
