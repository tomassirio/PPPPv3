<script lang="ts">
	// The first day tour, told by the Pib's side's host: each step goes to its real screen and lights
	// up its control; the card (the daily report's panel, compact: header chips, progress, portrait and
	// speech bubble, Back / Next) sits beside it, pointing at it, the line typed out with the host's
	// voice, then the other host chips in (the lead reacting). Ends with ondone (the layout plays the
	// season briefing next).
	import { tick, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import type { Game, Mode, Side } from './api.ts';
	import { place, steps, type Box } from './tour.ts';
	import { tour } from './tour.svelte.ts';
	import { guide } from './whatnow.svelte.ts';
	import { hostName, hostOf, type Host } from './report.ts';
	import { loadPrefs } from './prefs.ts';
	import { VoiceSynth } from './voice.ts';
	import { typewriter } from './typing.svelte.ts';
	import HostPortrait from './HostPortrait.svelte';
	import KineticText from './KineticText.svelte';
	import { formatWelcome } from './welcome.ts';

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
		data-host={part ? tease : host}
		data-arrow={at?.arrow}
		style:--at="{at?.at ?? 0}px"
	>
		<header>
			<span class="label">The tour</span>
			<h2 id="tour-h" class="seg-pill">{s.title}</h2>
			<button type="button" class="skip" onclick={finish}>Skip</button>
		</header>
		<div class="progress" aria-hidden="true">
			{#each all as _, i (i)}<i class:now={i === tour.step} class:done={i < tour.step}></i>{/each}
		</div>
		<!-- The untyped rest keeps its room, so the card never grows under its pointer while they talk. -->
		<div class="row" class:on={!part} data-host={host}>
			<span class="frame"><HostPortrait {host} mood={part ? s.aside.react : 'happy'} active={!part} speaking={!part && t.typing} /></span>
			<p class="say" id="tour-p" aria-live="polite">
				<span class="pointer" aria-hidden="true"></span>
				<b class="who">{hostName[host]}</b>
				<span class="text">
					<KineticText tokens={formatWelcome(s.text)} shown={part ? s.text.length : t.shown} mood="happy" />{#if !part}<span class="rest" aria-hidden="true">{s.text.slice(t.shown)}</span>{/if}
				</span>
			</p>
		</div>
		<div class="row aside" class:on={part === 1} data-host={tease}>
			<span class="frame"><HostPortrait host={tease} mood={part ? s.aside.mood : 'happy'} active={part === 1} speaking={part === 1 && t.typing} /></span>
			<p class="say" aria-live="polite">
				<span class="pointer" aria-hidden="true"></span>
				<b class="who">{hostName[tease]}</b>
				<span class="text">
					{#if part}<KineticText tokens={formatWelcome(s.aside.text)} shown={t.shown} mood={s.aside.mood} /><span class="rest" aria-hidden="true">{s.aside.text.slice(t.shown)}</span>{:else}<span class="rest" aria-hidden="true">{s.aside.text}</span>{/if}
				</span>
			</p>
		</div>
		<footer>
			<span class="dots" aria-label="Stop {tour.step + 1} of {all.length}">{tour.step + 1} / {all.length}</span>
			{#if tour.step > 0}<button type="button" class="button nav-btn" onclick={() => go(-1)}>‹ Back</button>{/if}
			<button type="button" class="button nav-btn" class:primary={last} bind:this={next} onclick={() => go(1)}>{last ? 'Done' : 'Next →'}</button>
		</footer>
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
	/* The daily report's panel, compact (HostDialogue's look). Placed by tour.ts's place once measured;
	   until then out of sight. */
	.card {
		position: fixed;
		left: 0;
		top: 0;
		visibility: hidden;
		width: 420px;
		box-sizing: border-box;
		padding: 14px 16px;
		border-radius: 16px;
		background:
			radial-gradient(ellipse 90% 45% at 50% 0%, color-mix(in srgb, var(--host-c) 14%, transparent), transparent 70%),
			var(--panel);
		border: 1px solid color-mix(in srgb, var(--host-c) 45%, var(--border-strong));
		box-shadow:
			0 28px 70px -18px rgb(0 0 0 / 0.85),
			0 0 0 1px rgb(255 255 255 / 0.04) inset;
		color: var(--text);
		display: flex;
		flex-direction: column;
		gap: 10px;
		outline: none;
		transition:
			left var(--in),
			top var(--in),
			border-color var(--in);
		--host-c: var(--magma);
	}
	.card[data-host='reef'] {
		--host-c: var(--aqua);
	}
	.card.placed {
		visibility: visible;
	}
	/* The pointer toward the spotlight, out of the panel's edge. */
	.card[data-arrow]::before {
		content: '';
		position: absolute;
		border: 11px solid transparent;
	}
	.card[data-arrow='left']::before {
		left: -23px;
		top: calc(var(--at) - 11px);
		border-right-color: color-mix(in srgb, var(--host-c) 45%, var(--border-strong));
	}
	.card[data-arrow='right']::before {
		right: -23px;
		top: calc(var(--at) - 11px);
		border-left-color: color-mix(in srgb, var(--host-c) 45%, var(--border-strong));
	}
	.card[data-arrow='up']::before {
		top: -23px;
		left: calc(var(--at) - 11px);
		border-bottom-color: color-mix(in srgb, var(--host-c) 45%, var(--border-strong));
	}
	.card[data-arrow='down']::before {
		bottom: -23px;
		left: calc(var(--at) - 11px);
		border-top-color: color-mix(in srgb, var(--host-c) 45%, var(--border-strong));
	}
	header,
	footer {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.seg-pill {
		margin: 0 auto 0 0;
		padding: 2px 9px;
		border-radius: 999px;
		font-size: 0.72rem;
		font-weight: 700;
		letter-spacing: 0.02em;
		color: var(--gold);
		border: 1px solid color-mix(in srgb, var(--gold) 45%, var(--border));
		background: color-mix(in srgb, var(--gold) 12%, var(--sunk));
	}
	.skip {
		min-height: 32px;
		padding: 0 12px;
		border-radius: 999px;
		border: 1px solid var(--border-strong);
		background: var(--sunk);
		color: var(--text-2);
		font-size: 0.8rem;
	}
	.progress {
		display: flex;
		gap: 5px;
	}
	.progress i {
		flex: 1;
		height: 5px;
		border-radius: 999px;
		background: var(--border);
	}
	.progress i.done {
		background: color-mix(in srgb, var(--host-c) 55%, var(--border));
	}
	.progress i.now {
		background: var(--host-c);
	}
	/* A host and their bubble: the speaker lit, the other dimmed until their turn. */
	.row {
		display: flex;
		align-items: flex-start;
		gap: 12px;
		opacity: 0.52;
		transition: opacity 220ms ease;
		--accent: var(--magma);
		--line: color-mix(in srgb, var(--magma) 75%, var(--border));
	}
	.row[data-host='reef'] {
		--accent: var(--aqua);
		--line: color-mix(in srgb, var(--aqua) 75%, var(--border));
	}
	.row.on {
		opacity: 1;
	}
	.frame {
		flex-shrink: 0;
		width: 60px;
		aspect-ratio: 1;
		border-radius: 14px;
		padding: 3px;
		box-sizing: border-box;
		background:
			radial-gradient(circle at 50% 60%, color-mix(in srgb, var(--accent) 22%, transparent), transparent 72%),
			var(--sunk);
		border: 1.5px solid var(--border);
		display: grid;
		place-items: center;
		transition: border-color var(--in), box-shadow var(--in);
	}
	.row.on .frame {
		border-color: color-mix(in srgb, var(--accent) 85%, #ffffff);
		box-shadow: 3px 4px 0 color-mix(in srgb, var(--accent) 45%, #0c0d12);
	}
	.aside .frame {
		width: 44px;
		border-radius: 11px;
	}
	.say {
		position: relative;
		flex: 1;
		margin: 0;
		padding: 9px 12px;
		border-radius: 12px;
		border: 1.5px solid var(--line);
		background: var(--sunk);
		display: flex;
		flex-direction: column;
		gap: 3px;
		font-size: 0.95rem;
		line-height: 1.5;
	}
	.aside .say {
		font-size: 0.88rem;
	}
	.pointer {
		position: absolute;
		left: -8px;
		top: 18px;
		width: 12px;
		height: 12px;
		background: var(--sunk);
		border-left: 1.5px solid var(--line);
		border-bottom: 1.5px solid var(--line);
		transform: rotate(45deg);
	}
	.who {
		font-family: var(--font-label);
		font-size: 0.72rem;
		color: var(--magma-tint);
	}
	.row[data-host='reef'] .who {
		color: var(--aqua-tint);
	}
	.text {
		color: var(--text-2);
	}
	.rest {
		visibility: hidden;
	}
	footer {
		justify-content: flex-end;
	}
	.dots {
		margin-right: auto;
		font-size: 0.78rem;
		font-variant-numeric: tabular-nums;
		color: var(--muted);
	}
	.nav-btn {
		padding: 0 12px;
	}
	@media (max-width: 767px) {
		.card {
			width: calc(100vw - 24px);
			padding: 12px;
		}
		.frame {
			width: 48px;
		}
		.aside .frame {
			width: 38px;
		}
		.say {
			font-size: 0.9rem;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.hole,
		.card,
		.row {
			transition: none;
		}
	}
</style>
