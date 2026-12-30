<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	// Other Pibs on your map, over the game in GBA pixels (social spec, "Ghosts"): their game's player
	// sprite, translucent, a name tag above; pinned to the edge with an arrow when off screen. Placed in
	// percentages of the 240x160 screen and sized with cqw: nothing is measured in JS.
	import { onDestroy, untrack } from 'svelte';
	import BuddySprite from '#lib/BuddySprite.svelte';
	import { looksAt } from '#lib/buddy.ts';
	import { effects } from '#lib/calm.svelte.ts';
	import { live } from '#lib/live.svelte.ts';
	import { spriteSheet, type Ghost } from '#lib/api.ts';
	import { type Scene, camOn, camShift, popupClip } from '#lib/ground.ts';
	import { facingOf, frameOf, ME_X, ME_Y, place, SCREEN_H, SCREEN_W, TILE, type Facing, type Spot } from '#lib/ghosts.ts';

	// scene: whose ground (/play's own by default, a watched Pib's on a watch screen); oninvade only on /play.
	let { oninvade, scene = live, buddies = true }: { oninvade?: (g: Ghost) => void; scene?: Scene; buddies?: boolean } = $props();

	type Walk = { x: number; y: number; facing: Facing; step: number; walking: boolean };
	let walks = $state<Record<number, Walk>>({});
	const timers = new Map<number, ReturnType<typeof setTimeout>>();

	// Each here: a ghost one tile from where it was faces that way and walks for ~200 ms.
	$effect(() => {
		const pibs = scene.here?.pibs ?? [];
		untrack(() => {
			for (const key of Object.keys(walks)) if (!pibs.some((g) => g.pib === +key)) delete walks[+key];
			for (const g of pibs) {
				const w = walks[g.pib];
				if (!w) {
					walks[g.pib] = { x: g.x, y: g.y, facing: 'down', step: 0, walking: false };
					continue;
				}
				const dx = g.x - w.x;
				const dy = g.y - w.y;
				if (!dx && !dy) continue;
				w.facing = facingOf(dx, dy, w.facing);
				w.x = g.x;
				w.y = g.y;
				if (Math.abs(dx) + Math.abs(dy) > 4) continue; // reads every 250 ms: a run or a bike covers 2-4 tiles
				w.step++;
				w.walking = true;
				clearTimeout(timers.get(g.pib));
				timers.set(g.pib, setTimeout(() => (w.walking = false), 200));
			}
		});
	});
	onDestroy(() => timers.forEach(clearTimeout));

	// Your own overlay hides while the overworld is not running (a battle, a menu screen).
	const cam = $derived(camOn(scene.cam, scene.here));
	function shown(): { g: Ghost; spot: Spot; frame: number; flip: boolean }[] {
		const here = scene.here;
		if (!here || !cam) return [];
		return here.pibs.flatMap((g) => {
			const spot = place(g.x - cam.x, g.y - cam.y);
			const w = walks[g.pib];
			return spot ? [{ g, spot, ...frameOf(w?.facing ?? 'down', (w?.walking ?? false) && !effects.calm, w?.step ?? 0) }] : [];
		});
	}
	const ghosts = $derived(shown());
	const left = (x: number) => `${(x / SCREEN_W) * 100}%`;
	const top = (y: number) => `${(y / SCREEN_H) * 100}%`;
	// On screen, a ghost sits in map pixels in .world, which the frame's camera shifts with no delay:
	// the ghost's own 200 ms walk between its reads never smears the picture's scroll.
	const shift = $derived(cam ? camShift(cam) : { x: 0, y: 0 });
</script>

<div class="ghosts" style:clip-path={popupClip(cam)}>
	<div class="world" style:translate="{left(-shift.x)} {top(-shift.y)}">
		{#each ghosts as s (s.g.pib)}
			{#if s.spot.on}
				{#if buddies && s.g.buddy}
					{@const b = s.g.buddy}
					<div class="buddy" style:z-index={b.y * 2} style:left={left(ME_X - 24 + b.x * TILE)} style:top={top(ME_Y + (b.y - 3) * TILE)}><BuddySprite dex={b.dex} shiny={b.shiny} face={looksAt(b.x, b.y, s.g.x, s.g.y)} step={!effects.calm && walks[s.g.pib]?.walking} /></div>
				{/if}
				<div class="ghost" style:z-index={s.g.y * 2 + 1} data-side={s.g.side} style:left={left(ME_X + s.g.x * TILE)} style:top={top(ME_Y + (s.g.y - 1) * TILE)}>
					<span
						class="sprite"
						class:flip={s.flip}
						style:background-image="url({spriteSheet(s.g.game, s.g.sprite || s.g.gender)})"
						style:background-position="{(s.frame / 8) * 100}% 0"
					></span>
					{#if oninvade}
						<button type="button" class="tag clickable" title={s.g.side === live.hello?.me.side ? `Cable Club with ${s.g.handle}` : `Invade ${s.g.handle}`} onclick={() => oninvade(s.g)} style:color={inkOf(s.g)}>{s.g.handle}</button>
					{:else}
						<span class="tag" style:color={inkOf(s.g)}>{s.g.handle}</span>
					{/if}
				</div>
			{/if}
		{/each}
	</div>
	{#each ghosts as s (s.g.pib)}
		{#if !s.spot.on}
			<div class="pin" data-side={s.g.side} style:left={left(s.spot.x)} style:top={top(s.spot.y)}>
				<span class="arrow" style:rotate="{s.spot.angle}deg"></span>
				<span class="tag" style:color={inkOf(s.g)}>{s.g.handle}</span>
			</div>
		{/if}
	{/each}
</div>

<style>
	/* The GBA screen: 1 GBA px = 100cqw / 240. */
	.ghosts {
		--px: calc(100cqw / 240);
		position: absolute;
		inset: 0;
		container-type: size;
		overflow: hidden;
		border-radius: 4px;
		pointer-events: none;
	}
	.world {
		position: absolute;
		inset: 0;
	}
	.ghost {
		position: absolute;
		width: calc(16 / 240 * 100%);
		height: calc(32 / 160 * 100%);
		transition:
			left 200ms linear,
			top 200ms linear;
	}
	.buddy {
		position: absolute;
		width: calc(64 / 240 * 100%);
		height: calc(64 / 160 * 100%);
		opacity: 0.75;
		transition:
			left 200ms linear,
			top 200ms linear;
	}
	.sprite {
		position: absolute;
		inset: 0;
		background-size: 900% 100%;
		background-repeat: no-repeat;
		image-rendering: pixelated;
		opacity: 0.75;
	}
	.sprite.flip {
		transform: scaleX(-1);
	}
	.tag {
		position: absolute;
		bottom: 100%;
		left: 50%;
		translate: -50% 0;
		box-sizing: border-box;
		height: calc(9 * var(--px));
		padding: 0 calc(2 * var(--px));
		border: var(--px) solid;
		font-family: var(--font-label);
		font-size: calc(7 * var(--px));
		line-height: calc(7 * var(--px));
		text-transform: uppercase;
		white-space: nowrap;
	}
	[data-side] .tag {
		background: color-mix(in srgb, var(--accent-deep) 85%, transparent);
		color: var(--accent-tint);
		border-color: var(--accent);
	}
	.tag.clickable {
		pointer-events: auto;
		cursor: pointer;
	}
	@media (pointer: coarse) {
		.tag.clickable::after {
			content: '';
			position: absolute;
			inset: -14px -10px;
		}
	}
	/* Off screen within 20 tiles: the tag at the edge, an arrow pointing at them. */
	.pin {
		position: absolute;
		translate: -50% -50%;
	}
	.pin .tag {
		position: static;
		display: block;
		translate: none;
	}
	/* A point at the tag's centre, turned toward the ghost; the 6 px triangle rides 12 px out on it.
	   ponytail: a wide tag can cover the arrow's base; offset by the tag's width if it reads badly. */
	.arrow {
		position: absolute;
		left: 50%;
		top: 50%;
		width: 0;
		height: 0;
	}
	.arrow::after {
		content: '';
		position: absolute;
		left: calc(12 * var(--px));
		top: calc(-3 * var(--px));
		width: calc(6 * var(--px));
		height: calc(6 * var(--px));
		clip-path: polygon(0 0, 100% 50%, 0 100%);
	}
	[data-side] .arrow::after {
		background: var(--accent);
	}
	@media (prefers-reduced-motion: reduce) {
		.ghost,
		.buddy {
			transition: none;
		}
	}
</style>
