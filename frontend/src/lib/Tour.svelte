<script lang="ts">
	// The first day tour (canvas TourDesk, TourPhone), told by the Pib's side's host: each step goes to
	// its real screen and lights up its control; the card sits beside it, pointing at it, the line typed
	// out with the host's voice, then the other host chips in (the lead reacting). Ends with ondone (the
	// layout plays the season briefing next).
	import { tick, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { frameURL, type Game, type Mode, type Side } from './api.ts';
	import { place, steps, type Box } from './tour.ts';
	import { tour } from './tour.svelte.ts';
	import { guide } from './whatnow.svelte.ts';
	import { hostName, hostOf, type Host } from './report.ts';
	import { loadPrefs } from './prefs.ts';
	import { VoiceSynth } from './voice.ts';
	import { typewriter } from './typing.svelte.ts';
	import HostPortrait from './HostPortrait.svelte';
	import KineticText from './KineticText.svelte';

	let { side, game, mode, ondone }: { side: Side; game: Game; mode: Mode | ''; ondone: () => void } = $props();
	const all = $derived(steps(side, game, mode));
	const s = $derived(all[tour.step] ?? all[0]);
	const last = $derived(tour.step === all.length - 1);
	const host = $derived(hostOf[side]);
	const tease: Host = $derived(host === 'cinder' ? 'reef' : 'cinder');
	// 0: the lead's line types; 1: the aside does (it starts a beat after the line ends).
	let part = $state(0);
	let spot = $state<Box | null>(null);
	let cardW = $state(0);
	let cardH = $state(0);
	let vw = $state(0);
	let vh = $state(0);
	let next: HTMLButtonElement | undefined = $state();
	const prefs = loadPrefs();
	const voice = new VoiceSynth(prefs.muted, prefs.volume);
	const t = typewriter(voice, () => (part ? { text: s.aside.text, host: tease, mood: s.aside.mood } : { text: s.text, host, mood: 'happy' }));
	$effect(() => {
		if (part || t.typing) return;
		const id = setTimeout(() => (part = 1), 350);
		return () => clearTimeout(id);
	});
	const at = $derived(cardW && vw ? place(spot, { w: cardW, h: cardH }, { w: vw, h: vh }, vw < 768) : null);

	// The step's control's box on screen (where the light goes; nothing measures the page's height).
	function measure() {
		for (const el of s.spot.flatMap((sel) => [...document.querySelectorAll(sel)])) {
			const r = el.getBoundingClientRect();
			if (r.width && r.height && r.bottom > 0 && r.top < innerHeight && el.checkVisibility({ visibilityProperty: true })) {
				spot = { x: r.left - 6, y: r.top - 6, w: r.width + 12, h: r.height + 12 };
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
			part = 0;
			guide.open = !!step.whatNow;
			if (page.url.pathname !== step.href) await goto(step.href);
			await tick();
			if (gone) return;
			document.querySelector(step.spot.join(','))?.scrollIntoView({ block: 'nearest' });
			measure();
			next?.focus();
			// ponytail: one look again for controls a page draws after its data comes; a MutationObserver if one shows later.
			late = setTimeout(measure, 450);
		});
		return () => {
			gone = true;
			clearTimeout(late);
		};
	});
	$effect(() => () => voice.close());

	function go(by: number) {
		voice.unlock();
		const n = tour.step + by;
		if (n >= all.length) finish();
		else if (n >= 0) tour.step = n;
	}

	function finish() {
		guide.open = false;
		if (page.url.pathname !== '/play') goto('/play');
		ondone();
	}

	function key(e: KeyboardEvent) {
		if (e.key === 'Escape') finish();
		else if (e.key === 'ArrowRight') go(1);
		else if (e.key === 'ArrowLeft') go(-1);
		else return;
		e.preventDefault();
	}
</script>

<svelte:window onresize={measure} bind:innerWidth={vw} bind:innerHeight={vh} />

<!-- The layer takes every click: the tour moves only by its own buttons (or Esc and the arrows). -->
<div class="layer" class:dim={!spot} onpointerdown={() => voice.unlock()} role="presentation">
	{#if spot}<div class="hole" aria-hidden="true" style:left="{spot.x}px" style:top="{spot.y}px" style:width="{spot.w}px" style:height="{spot.h}px"></div>{/if}
	<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
	<div
		class="card"
		class:placed={!!at}
		role="dialog"
		aria-modal="true"
		aria-labelledby="tour-h"
		aria-describedby="tour-p"
		tabindex="-1"
		onkeydown={key}
		bind:offsetWidth={cardW}
		bind:offsetHeight={cardH}
		style:left={at ? `${at.x}px` : null}
		style:top={at ? `${at.y}px` : null}
		style:--frame-default="url('{frameURL(1)}')"
		data-arrow={at?.arrow}
		style:--at="{at?.at ?? 0}px"
	>
		<div class="head">
			<span class="face" data-side={side}><HostPortrait {host} mood={part ? s.aside.react : 'happy'} active={!part} speaking={!part && t.typing} /></span>
			<div class="title">
				<span class="who">{hostName[host]}</span>
				<h2 id="tour-h">{s.title}</h2>
			</div>
			<span class="n" aria-label="Stop {tour.step + 1} of {all.length}">{tour.step + 1}/{all.length}</span>
		</div>
		<p id="tour-p" aria-live="polite">
			{#if part}<KineticText text={s.text} mood="happy" />{:else}<KineticText text={s.text.slice(0, t.shown)} mood="happy" /><span class="rest" aria-hidden="true">{s.text.slice(t.shown)}</span>{/if}
		</p>
		<!-- The other host's aside: room kept from the start, so the card never grows under its pointer. -->
		<div class="aside" class:on={part === 1} data-side={side === 'magma' ? 'aqua' : 'magma'}>
			<span class="face small"><HostPortrait host={tease} mood={part ? s.aside.mood : 'happy'} active={part === 1} speaking={part === 1 && t.typing} /></span>
			<p aria-live="polite">
				<b class="who">{hostName[tease]}</b>
				{#if part}<KineticText text={s.aside.text.slice(0, t.shown)} mood={s.aside.mood} /><span class="rest" aria-hidden="true">{s.aside.text.slice(t.shown)}</span>{:else}<span class="rest" aria-hidden="true">{s.aside.text}</span>{/if}
			</p>
		</div>
		<div class="foot">
			<div class="dots" aria-hidden="true">
				{#each all as _, i (i)}<i class:now={i === tour.step} class:done={i < tour.step}></i>{/each}
			</div>
			<button type="button" class="skip" onclick={finish}>Skip</button>
			{#if tour.step > 0}<button type="button" class="back" onclick={() => go(-1)}>Back</button>{/if}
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
		background: rgb(6 7 12 / 0.55);
	}
	.hole {
		position: fixed;
		border-radius: 14px;
		box-shadow:
			0 0 0 3px var(--gold, #f2c94c),
			0 0 22px 4px rgb(242 201 76 / 0.35),
			0 0 0 200vmax rgb(6 7 12 / 0.62);
		transition:
			left var(--in),
			top var(--in),
			width var(--in),
			height var(--in);
	}
	/* The Emerald window (as the hosts' scene): Settings' frame, else the cartridge's first, else a plain
	   thick border. Placed by tour.ts's place once measured; until then out of sight. */
	.card {
		position: fixed;
		left: 0;
		top: 0;
		visibility: hidden;
		width: 400px;
		box-sizing: border-box;
		padding: 2px 4px;
		display: flex;
		flex-direction: column;
		gap: 10px;
		border: 24px solid #b5ae9d;
		border-image: var(--frame, var(--frame-default)) 8 fill / 24px round;
		background: #f8f8f4;
		color: #22262b;
		outline: none;
		transition:
			left var(--in),
			top var(--in);
	}
	.card.placed {
		visibility: visible;
	}
	/* The pointer: a paper triangle out of the frame's edge toward the spotlight. */
	.card[data-arrow]::before {
		content: '';
		position: absolute;
		border: 11px solid transparent;
	}
	.card[data-arrow='left']::before {
		left: -46px;
		top: calc(var(--at) - 35px);
		border-right-color: #f8f8f4;
	}
	.card[data-arrow='right']::before {
		right: -46px;
		top: calc(var(--at) - 35px);
		border-left-color: #f8f8f4;
	}
	.card[data-arrow='up']::before {
		top: -46px;
		left: calc(var(--at) - 35px);
		border-bottom-color: #f8f8f4;
	}
	.card[data-arrow='down']::before {
		bottom: -46px;
		left: calc(var(--at) - 35px);
		border-top-color: #f8f8f4;
	}
	.head {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.face {
		width: 52px;
		height: 52px;
		flex-shrink: 0;
		border-radius: 12px;
		background: color-mix(in srgb, var(--accent) 18%, #ebe9e2);
		display: grid;
		place-items: center;
		overflow: hidden;
	}
	.title {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
	}
	.who {
		font-family: var(--font-label);
		font-size: 11px;
		color: #5e656d;
	}
	h2 {
		margin: 0;
		font-family: var(--font-pixel);
		font-weight: 400;
		font-size: 20px;
		line-height: 1.2;
		color: #22262b;
	}
	.n {
		align-self: flex-start;
		font-family: var(--font-label);
		font-size: 12px;
		color: #5e656d;
	}
	/* The untyped rest keeps its room, so the card never grows while the host talks. */
	p {
		margin: 0;
		font-size: 15px;
		line-height: 1.5;
	}
	.rest {
		visibility: hidden;
	}
	/* The other host, a smaller face and a speech line, faded until their turn. */
	.aside {
		display: flex;
		align-items: flex-start;
		gap: 8px;
		padding: 8px 10px;
		border-radius: 10px;
		background: #ebe9e2;
		opacity: 0.55;
		transition: opacity var(--out);
	}
	.aside.on {
		opacity: 1;
	}
	.aside p {
		font-size: 14px;
		font-style: italic;
	}
	.aside .who {
		font-style: normal;
		margin-right: 4px;
	}
	.face.small {
		width: 36px;
		height: 36px;
		border-radius: 9px;
	}
	.foot {
		display: flex;
		align-items: center;
		gap: 4px;
	}
	.dots {
		flex: 1;
		display: flex;
		gap: 5px;
	}
	.dots i {
		width: 14px;
		height: 6px;
		background: #d8d4c4;
	}
	.dots i.done {
		background: #5e656d;
	}
	.dots i.now {
		background: var(--accent, #c8361e);
	}
	.foot button {
		min-height: 40px;
		padding: 0 12px;
		border: 0;
		border-radius: 6px;
		background: transparent;
		color: #22262b;
		font-size: 14px;
		cursor: pointer;
	}
	.foot .skip {
		color: #5e656d;
	}
	.foot button:hover {
		background: #ebe9e2;
	}
	.foot .next {
		background: #22262b;
		color: #f8f8f4;
		font-weight: 700;
		padding: 0 16px;
	}
	.foot .next:hover {
		background: #3a4047;
	}
	.foot button:focus-visible {
		outline: 2px solid var(--accent, #22262b);
		outline-offset: 2px;
	}
	@media (max-width: 767px) {
		.card {
			width: calc(100vw - 24px);
			border-width: 16px;
			border-image-width: 16px;
		}
		.card[data-arrow='up']::before {
			top: -38px;
			left: calc(var(--at) - 27px);
		}
		.card[data-arrow='down']::before {
			bottom: -38px;
			left: calc(var(--at) - 27px);
		}
		.face {
			width: 44px;
			height: 44px;
		}
		.face.small {
			width: 32px;
			height: 32px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.hole,
		.card,
		.aside {
			transition: none;
		}
	}
</style>
