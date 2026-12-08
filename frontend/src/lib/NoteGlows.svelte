<script lang="ts">
	// Notes on the ground, under the ghosts (social spec, "On the screen"): a glow on each note's tile,
	// public notes in --contested, team notes in their side's colour, pulsing. Hidden with your own
	// overlay while the overworld is not running.
	import { live } from '#lib/live.svelte.ts';
	import { tileAt } from '#lib/ground.ts';
	import { SCREEN_H, SCREEN_W } from '#lib/ghosts.ts';

	const glows = $derived.by(() => {
		const you = live.here?.you;
		if (!you?.ow) return [];
		return (live.ground.notes ?? []).flatMap((n) => {
			const t = tileAt(n.x - you.x, n.y - you.y);
			return t ? [{ id: n.id, ...t, colour: n.scope === 'team' ? n.side : 'public' }] : [];
		});
	});
</script>

<div class="layer" aria-hidden="true">
	{#each glows as g (g.id)}
		<span class="glow {g.colour}" style:left="{(g.x / SCREEN_W) * 100}%" style:top="{(g.y / SCREEN_H) * 100}%"></span>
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
	.glow.magma {
		--c: var(--magma);
	}
	.glow.aqua {
		--c: var(--aqua);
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
