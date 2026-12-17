<script lang="ts">
	// Footprints in the game (social spec, "Prints by gait"): the tiles other Pibs walked in the last
	// hour, in their side's colour, turned the way they went, fading from 0.6 to 0.1. Under the stains,
	// no motion. Drawn as small CSS shapes in GBA pixels on the 240x160 screen; nothing is measured in JS.
	import { live } from '#lib/live.svelte.ts';
	import { type Scene, camOn, popupClip, tileAt } from '#lib/ground.ts';

	/** Whose ground: /play's own by default, a watched Pib's on a watch screen. */
	let { scene = live }: { scene?: Scene } = $props();
	import { printOpacity, STEPS_WINDOW, turn } from '#lib/marks.ts';
	import { SCREEN_H, SCREEN_W } from '#lib/ghosts.ts';

	let now = $state(Date.now());
	$effect(() => {
		const t = setInterval(() => (now = Date.now()), 30_000);
		return () => clearInterval(t);
	});
	const cam = $derived(camOn(scene.cam, scene.here));
	const prints = $derived.by(() => {
		if (!cam) return [];
		return (scene.ground.steps ?? []).flatMap((s) => {
			const at = tileAt(s.x, s.y, cam);
			const o = printOpacity(now - s.at, STEPS_WINDOW);
			return at && o > 0 ? [{ s, at, o }] : [];
		});
	});
	const left = (x: number) => `${(x / SCREEN_W) * 100}%`;
	const top = (y: number) => `${(y / SCREEN_H) * 100}%`;
</script>

<div class="prints" style:clip-path={popupClip(cam)} aria-hidden="true">
	{#each prints as p (`${p.s.x},${p.s.y},${p.s.pib}`)}
		<div class="print {p.s.gait}" data-side={p.s.side} style:left={left(p.at.x)} style:top={top(p.at.y)} style:opacity={p.o} style:rotate="{turn[p.s.dir]}deg">
			<i></i><i></i>
		</div>
	{/each}
</div>

<style>
	/* 1 GBA px = 100cqw / 240 (.screen is the container). Each print is its 16x16 tile, drawn pointing up. */
	.prints {
		--px: calc(100cqw / 240);
		position: absolute;
		inset: 0;
		overflow: hidden;
		border-radius: 4px;
		pointer-events: none;
	}
	.print {
		position: absolute;
		width: calc(16 / 240 * 100%);
		height: calc(16 / 160 * 100%);
		--c: var(--magma);
	}
	.print[data-side='aqua'] {
		--c: var(--aqua);
	}
	i {
		position: absolute;
		background: var(--c);
	}
	/* walk: two 4x6 shoe prints side by side */
	.walk i {
		top: calc(5 * var(--px));
		width: calc(4 * var(--px));
		height: calc(6 * var(--px));
		border-radius: calc(2 * var(--px)) calc(2 * var(--px)) var(--px) var(--px);
	}
	.walk i:first-child {
		left: calc(3 * var(--px));
	}
	.walk i:last-child {
		left: calc(9 * var(--px));
	}
	/* run: staggered and 2 px longer, a 1 px dust dash behind each */
	.run i {
		width: calc(4 * var(--px));
		height: calc(8 * var(--px));
		border-radius: calc(2 * var(--px)) calc(2 * var(--px)) var(--px) var(--px);
		box-shadow: 0 calc(2 * var(--px)) 0 calc(-1 * var(--px)) var(--c);
	}
	.run i:first-child {
		left: calc(3 * var(--px));
		top: calc(1 * var(--px));
	}
	.run i:last-child {
		left: calc(9 * var(--px));
		top: calc(5 * var(--px));
	}
	/* bike: one 2 px tyre line through the tile */
	.bike i:first-child {
		left: calc(7 * var(--px));
		width: calc(2 * var(--px));
		height: 100%;
	}
	/* mach: the line 1 px wider, plus two thin speed streaks */
	.mach i:first-child {
		left: calc(6.5 * var(--px));
		width: calc(3 * var(--px));
		height: 100%;
	}
	.mach i:last-child {
		left: calc(3 * var(--px));
		top: calc(4 * var(--px));
		width: var(--px);
		height: calc(8 * var(--px));
		box-shadow: calc(9 * var(--px)) 0 0 var(--c);
	}
	/* jump: a 6x6 ring where the wheels landed, no line into the tile */
	.jump i:first-child {
		left: calc(5 * var(--px));
		top: calc(5 * var(--px));
		width: calc(6 * var(--px));
		height: calc(6 * var(--px));
		box-sizing: border-box;
		border: var(--px) solid var(--c);
		border-radius: 50%;
		background: none;
	}
	.bike i:last-child,
	.jump i:last-child {
		display: none;
	}
</style>
