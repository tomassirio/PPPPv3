<script lang="ts">
	// The first day tour (canvas TourDesk, TourPhone): each step goes to its real screen and lights up
	// its control; the card says what it is. Done or skipped, the brain remembers (ev:player's toured).
	import { tick, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import * as brain from './api.ts';
	import { steps } from './tour.ts';
	import { tour } from './tour.svelte.ts';
	import { guide } from './whatnow.svelte.ts';

	let { side, game, rookie }: { side: brain.Side; game: brain.Game; rookie: boolean } = $props();
	const all = $derived(steps(side, game, rookie));
	const s = $derived(all[tour.step] ?? all[0]);
	const last = $derived(tour.step === all.length - 1);
	let spot = $state<{ x: number; y: number; w: number; h: number } | null>(null);
	let next: HTMLButtonElement | undefined = $state();

	// The step's control's box on screen (where the light goes; nothing measures the page's height).
	function measure() {
		for (const el of s.spot.flatMap((sel) => [...document.querySelectorAll(sel)])) {
			const r = el.getBoundingClientRect();
			if (r.width && r.height && r.bottom > 0 && r.top < innerHeight && el.checkVisibility({ visibilityProperty: true })) {
				spot = { x: r.left - 4, y: r.top - 4, w: r.width + 8, h: r.height + 8 };
				return;
			}
		}
		spot = null;
	}

	$effect(() => {
		const step = s;
		let gone = false;
		let late: ReturnType<typeof setTimeout>;
		untrack(async () => {
			spot = null;
			if (step.whatNow) guide.open = true;
			if (page.url.pathname !== step.href) await goto(step.href);
			await tick();
			if (gone) return;
			measure();
			next?.focus();
			// ponytail: one look again for controls a page draws after its data comes; a MutationObserver if one shows later.
			late = setTimeout(measure, 400);
		});
		return () => {
			gone = true;
			clearTimeout(late);
		};
	});

	function go(by: number) {
		const n = tour.step + by;
		if (n >= all.length) finish();
		else if (n >= 0) tour.step = n;
	}

	function finish() {
		tour.open = false;
		brain.toured().catch(() => {}); // seen on this device anyway: tour.started holds it for the tab
		if (page.url.pathname !== '/play') goto('/play');
	}

	function key(e: KeyboardEvent) {
		if (e.key === 'Escape') finish();
		else if (e.key === 'ArrowRight') go(1);
		else if (e.key === 'ArrowLeft') go(-1);
		else return;
		e.preventDefault();
	}
</script>

<svelte:window onresize={measure} />

<!-- The layer takes every click: the tour moves only by its own buttons (or Esc and the arrows). -->
<div class="layer" class:dim={!spot}>
	{#if spot}<div class="hole" aria-hidden="true" style:left="{spot.x}px" style:top="{spot.y}px" style:width="{spot.w}px" style:height="{spot.h}px"></div>{/if}
	<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
	<div class="tour-card" role="dialog" aria-modal="true" aria-labelledby="tour-h" aria-describedby="tour-p" tabindex="-1" onkeydown={key}>
		<div class="head">
			<h2 id="tour-h">{s.title}</h2>
			<span class="n" aria-label="Step {tour.step + 1} of {all.length}">{tour.step + 1} / {all.length}</span>
		</div>
		<p id="tour-p">{s.text}</p>
		<ol class="list" aria-hidden="true">
			{#each all as st, i (i)}
				<li class:now={i === tour.step} class:done={i < tour.step}><span>{i === tour.step ? '▶' : i < tour.step ? '✓' : ''}</span>{st.title}</li>
			{/each}
		</ol>
		<div class="dots" aria-hidden="true">
			{#each all as _, i (i)}<i class:now={i === tour.step} class:done={i < tour.step}></i>{/each}
		</div>
		<div class="btns">
			<button type="button" class="skip" onclick={finish}>Skip tour</button>
			<button type="button" class="back" disabled={tour.step === 0} onclick={() => go(-1)}>Back</button>
			<button type="button" class="next" bind:this={next} onclick={() => go(1)}>{last ? 'Done' : 'Next'}</button>
		</div>
	</div>
</div>

<style>
	.layer {
		position: fixed;
		inset: 0;
		z-index: 1000;
	}
	.layer.dim {
		background: rgb(6 7 12 / 0.35);
	}
	.hole {
		position: fixed;
		border-radius: 14px;
		box-shadow:
			0 0 0 3px var(--gold, #f2c94c),
			0 0 0 200vmax rgb(6 7 12 / 0.74);
		transition:
			left var(--in),
			top var(--in),
			width var(--in),
			height var(--in);
	}
	.tour-card {
		position: fixed;
		left: 96px;
		bottom: 24px;
		width: 420px;
		box-sizing: border-box;
		padding: 4px 6px;
		display: flex;
		flex-direction: column;
		gap: 12px;
		border: 24px solid transparent;
		border-image: url('/ui/frame.png') 8 fill / 24px round;
		image-rendering: pixelated;
		color: #303030;
		outline: none;
	}
	.head {
		display: flex;
		align-items: baseline;
		gap: 10px;
	}
	h2 {
		flex: 1;
		margin: 0;
		font-family: var(--font-pixel);
		font-size: 20px;
		color: #303030;
	}
	.n {
		font-family: var(--font-pixel);
		font-size: 14px;
		color: #686870;
	}
	p {
		margin: 0;
		font-size: 15px;
		line-height: 1.5;
	}
	.list {
		margin: 0;
		padding: 10px 0 0;
		list-style: none;
		border-top: 2px solid #e0e0d8;
		display: flex;
		flex-direction: column;
		gap: 2px;
		font-size: 14px;
	}
	.list li {
		display: flex;
		gap: 8px;
		padding: 2px 4px;
	}
	.list li span {
		width: 14px;
		font-family: var(--font-pixel);
	}
	.list li.now {
		background: #f8e8a8;
	}
	.list li.done {
		color: #686870;
	}
	.dots {
		display: none;
		gap: 6px;
	}
	.dots i {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: #d8d4c4;
	}
	.dots i.done {
		background: #303030;
	}
	.dots i.now {
		background: var(--accent, #c8361e);
	}
	.btns {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.btns button {
		min-height: 40px;
		padding: 0 14px;
		border: 0;
		border-radius: 6px;
		background: transparent;
		color: #303030;
		font-size: 14px;
		cursor: pointer;
	}
	.btns .skip {
		margin-right: auto;
		padding: 0;
		color: #686870;
		font-size: 13px;
	}
	.btns .back:disabled {
		opacity: 0.4;
		cursor: default;
	}
	.btns .next {
		background: #303030;
		color: #f8f8f8;
		font-weight: 700;
	}
	@media (max-width: 767px) {
		.tour-card {
			left: 8px;
			right: 8px;
			bottom: max(8px, env(safe-area-inset-bottom));
			width: auto;
			border-width: 16px;
			border-image-width: 16px;
		}
		.list {
			display: none;
		}
		.dots {
			display: flex;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.hole {
			transition: none;
		}
	}
</style>
