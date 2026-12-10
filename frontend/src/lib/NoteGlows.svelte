<script lang="ts">
	// Notes on the ground, under the ghosts (social spec, "On the screen"): a glow on each note's tile,
	// public notes in --contested, team notes in their side's colour, pulsing. On the frame's camera,
	// so a glow stays on its tile while you walk; hidden while the overworld is not running.
	import { live } from '#lib/live.svelte.ts';
	import { camOn, tileAt } from '#lib/ground.ts';
	import { SCREEN_H, SCREEN_W } from '#lib/ghosts.ts';

	const glows = $derived.by(() => {
		const cam = camOn(live.cam, live.here);
		if (!cam) return [];
		return (live.ground.notes ?? []).flatMap((n) => {
			const t = tileAt(n.x, n.y, cam);
			return t ? [{ id: n.id, ...t, side: n.scope === 'team' ? n.side : undefined }] : [];
		});
	});
</script>

<div class="layer" aria-hidden="true">
	{#each glows as g (g.id)}
		<span class="glow" data-side={g.side} style:left="{(g.x / SCREEN_W) * 100}%" style:top="{(g.y / SCREEN_H) * 100}%"></span>
	{/each}
</div>

<style>
	.layer {
		position: absolute;
		inset: 0;
		overflow: hidden;
		border-radius: 4px;
		pointer-events: none;
	}
	/* 16x16 on its tile: a 6 px core fading out to the tile edge. */
	.glow {
		--c: var(--contested);
		position: absolute;
		width: calc(16 / 240 * 100%);
		height: calc(16 / 160 * 100%);
		background: radial-gradient(closest-side, var(--c) 37.5%, transparent 100%);
		animation: pulse 2s ease-in-out infinite alternate;
	}
	.glow[data-side] {
		--c: var(--accent);
	}
	@keyframes pulse {
		from {
			opacity: 0.5;
		}
		to {
			opacity: 0.9;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.glow {
			animation: none;
			opacity: 0.9;
		}
	}
</style>
