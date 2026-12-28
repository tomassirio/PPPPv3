<script lang="ts">
	// Chat over the game (social spec, "Bubbles"): a line from a Pib whose ghost is on your screen
	// shows over their name tag for ~5 s, one per Pib, the newest replacing. In GBA pixels like
	// the ghosts: placed in percentages, sized with cqw, nothing measured.
	import { onDestroy, onMount } from 'svelte';
	import { live } from '#lib/live.svelte.ts';
	import type { Line } from '#lib/api.ts';
	import { bubbleOf } from '#lib/chat.ts';
	import { place, SCREEN_H, SCREEN_W, TILE } from '#lib/ghosts.ts';

	const GHOST_MS = 5000;
	let said = $state<Record<number, Line>>({}); // by Pib: the line over their ghost
	const timers = new Map<number, ReturnType<typeof setTimeout>>();

	onMount(() =>
		live.listen((m) => {
			if (m.t === 'del') {
				for (const [pib, l] of Object.entries(said)) if (l.id === m.id) delete said[+pib];
				return;
			}
			const me = live.hello?.me.pib;
			if (me === undefined) return;
			if (bubbleOf(m, me) === 'ghost' && live.here?.pibs.some((g) => g.pib === m.from.pib)) {
				said[m.from.pib] = m;
				clearTimeout(timers.get(m.from.pib));
				timers.set(
					m.from.pib,
					setTimeout(() => delete said[m.from.pib], GHOST_MS)
				);
			}
		})
	);
	onDestroy(() => timers.forEach(clearTimeout));

	// Over ghosts that are on screen, while your own overlay shows (the overworld).
	const over = $derived.by(() => {
		const here = live.here;
		if (!here?.you.ow) return [];
		return here.pibs.flatMap((g) => {
			const l = said[g.pib];
			const spot = l && place(g.x - here.you.x, g.y - here.you.y);
			return spot?.on ? [{ l, x: spot.x + TILE / 2, y: spot.y }] : [];
		});
	});
</script>

<div class="bubbles" aria-hidden="true">
	{#each over as b (b.l.from.pib)}
		<p class="over" style:left="{(b.x / SCREEN_W) * 100}%" style:top="{(b.y / SCREEN_H) * 100}%">{b.l.text}</p>
	{/each}
</div>


<style>
	.bubbles {
		--px: calc(100cqw / 240);
		position: absolute;
		inset: 0;
		container-type: size;
		overflow: hidden;
		pointer-events: none;
	}
	/* Over the ghost's head, above its 9 px name tag. */
	.over {
		position: absolute;
		translate: -50% calc(-100% - 11 * var(--px));
		max-width: calc(110 * var(--px));
		margin: 0;
		padding: calc(2 * var(--px)) calc(4 * var(--px));
		border-radius: calc(4 * var(--px));
		background: rgb(13 14 23 / 0.9);
		color: var(--text);
		font-size: calc(7 * var(--px));
		line-height: 1.3;
		overflow-wrap: anywhere;
		display: -webkit-box;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
</style>
