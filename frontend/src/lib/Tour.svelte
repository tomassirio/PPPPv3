<script lang="ts">
	// The first-day tour: each stop goes to its real screen and lights up what it is about. The card beside it is a
	// small HostShow: Cinder and Reef on their torn ground, which leans to whoever speaks; the side's host tells, the
	// other chips in.
	import { tick, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import type { Game, Mode, Side } from './api.ts';
	import { effects } from './calm.svelte.ts';
	import { place, steps, type Box } from './tour.ts';
	import { tour } from './tour.svelte.ts';
	import { guide } from './whatnow.svelte.ts';
	import { hostName, hostOf, type Host, type Mood } from './report.ts';
	import { VoiceSynth } from './voice.ts';
	import { typewriter } from './typing.svelte.ts';
	import HostStage from './hosts/HostStage.svelte';
	import KineticText from './KineticText.svelte';
	import { formatWelcome } from './welcome.ts';
	import { music } from './music.svelte.ts';

	let { side, game, mode, ondone }: { side: Side; game: Game; mode: Mode | ''; ondone: (whole: boolean) => void } = $props();
	const all = $derived(steps(side, game, mode));
	const s = $derived(all[tour.step] ?? all[0]);
	const last = $derived(tour.step === all.length - 1);
	const host = $derived(hostOf[side]);
	const tease: Host = $derived(host === 'cinder' ? 'reef' : 'cinder');
	// 0: the lead's line types; 1: the aside does (it starts a beat after the line ends).
	let part = $state(0);
	let spot = $state<Box | null>(null);
	let traveling = $state<string | null>(null);
	let cardW = $state(0);
	let cardH = $state(0);
	let vw = $state(0);
	let vh = $state(0);
	let next: HTMLButtonElement | undefined = $state();
	const voice = new VoiceSynth();
	$effect(() => () => music.releaseShow()); // the welcome's song, held for the tour
	let muted = $state(voice.isMuted());
	const t = typewriter(voice, () =>
		traveling
			? { text: '', host, mood: 'happy' }
			: part
				? { text: s.aside.text, host: tease, mood: s.aside.mood }
				: { text: s.text, host, mood: 'happy' }
	);

	$effect(() => {
		if (traveling || part || t.typing) return;
		const id = setTimeout(() => (part = 1), 320);
		return () => clearTimeout(id);
	});
	const moodOf = (h: Host): Mood => (!part ? 'happy' : h === tease ? s.aside.mood : s.aside.react);
	const talks = (h: Host) => t.typing && !traveling && h === (part ? tease : host);
	const at = $derived(cardW && vw ? place(spot, { w: cardW, h: cardH }, { w: vw, h: vh }, vw < 768) : null);

	function toggleMute() {
		muted = !muted;
		voice.setMuted(muted);
		if (!muted) voice.unlock();
	}

	// The step's control's box on screen (where the light goes; nothing measures the page's height).
	function findSpot(selectors: string[]): Box | null {
		for (const el of selectors.flatMap((sel) => [...document.querySelectorAll(sel)])) {
			const r = el.getBoundingClientRect();
			if (r.width && r.height && r.bottom > 0 && r.top < innerHeight && el.checkVisibility({ visibilityProperty: true })) {
				const x = Math.max(4, r.left - 6);
				const y = Math.max(4, r.top - 6);
				const w = Math.min(innerWidth - 4, r.right + 6) - x;
				const h = Math.min(innerHeight - 4, r.bottom + 6) - y;
				return { x, y, w, h };
			}
		}
		return null;
	}

	function measure() {
		spot = findSpot(s.spot);
	}

	const sleep = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms));

	$effect(() => {
		// Track only the step index so parent prop refreshes (e.g. afterNavigate re-fetching `run`)
		// never cancel an in-flight screen transition.
		void tour.step;
		const step = untrack(() => s);
		let gone = false;
		untrack(async () => {
			part = 0;
			guide.open = !!step.whatNow;
			const changingScreen = page.url.pathname !== step.href;
			if (changingScreen) {
				spot = null;
				traveling = step.screen;
				try {
					const reduced = effects.calm;
					const minWait = reduced ? Promise.resolve() : sleep(480);
					await goto(step.href);
					await tick();
					// Wait for the destination's target element to mount (e.g. after page data loads) so the
					// spotlight lands directly on it without jumping from the sidebar.
					const deadline = Date.now() + 700;
					while (!gone && !findSpot(step.spot) && Date.now() < deadline) {
						await sleep(50);
					}
					await minWait;
				} finally {
					if (!gone) traveling = null;
				}
				if (gone) return;
			} else {
				traveling = null;
				await tick();
				if (gone) return;
			}
			document.querySelector(step.spot.join(','))?.scrollIntoView({ block: 'nearest' });
			measure();
			next?.focus();
		});
		return () => {
			gone = true;
		};
	});

	function go(by: number) {
		voice.unlock();
		const n = tour.step + by;
		if (n >= all.length) finish(true);
		else if (n >= 0) tour.step = n;
	}

	function tapAdvance() {
		voice.unlock();
		if (t.typing) {
			t.finish();
			return;
		}
		if (part === 0) {
			part = 1;
			return;
		}
		go(1);
	}

	/** whole: to its last stop, not skipped. */
	function finish(whole = false) {
		guide.open = false;
		if (page.url.pathname !== '/play') goto('/play');
		ondone(whole);
	}

	function key(e: KeyboardEvent) {
		if (e.key === 'Escape') finish();
		else if (e.key === 'ArrowRight') go(1);
		else if (e.key === 'ArrowLeft') go(-1);
		else if (e.key === ' ' && (e.target as HTMLElement)?.tagName !== 'BUTTON') tapAdvance();
		else return;
		e.preventDefault();
	}
</script>

{#snippet line(h: Host, text: string, mood: Mood, shown: number, on: boolean)}
	<div class="line {h}" class:on class:second={h === tease}>
		<b class="who">{hostName[h]}</b>
		<p class="say" aria-hidden="true">
			<span class="rest"><KineticText tokens={formatWelcome(text)} shown={text.length} {mood} /></span>
			<!-- words come in whole -->
			<span><KineticText tokens={formatWelcome(text)} shown={shown && (text.indexOf(' ', shown - 1) + 1 || text.length)} {mood} /></span>
		</p>
		<p class="heard" id={h === host ? 'tour-p' : undefined} aria-live="polite">{on ? text : ''}</p>
	</div>
{/snippet}

<!-- transitionend: the menu slides out for its stop -->
<svelte:window onresize={measure} ontransitionend={(e) => (e.target as Element).closest?.('.layer') || traveling || measure()} bind:innerWidth={vw} bind:innerHeight={vh} />

<!-- The layer takes every click: the tour moves only by its own controls (or Esc / arrows / Space). -->
<div class="layer" class:dim={!spot || Boolean(traveling)} onpointerdown={() => voice.unlock()} role="presentation">
	{#if traveling}
		<div class="pokeball-wipe" role="status" aria-live="polite">
			<div class="ball-wrap" aria-hidden="true">
				<span class="ball-ring"></span>
				<svg class="pokeball" viewBox="0 0 64 64" width="60" height="60">
					<circle cx="32" cy="32" r="28" fill="#f7f8fc" stroke="#101826" stroke-width="4" />
					<path d="M4 32 A28 28 0 0 1 60 32 Z" fill={side === 'magma' ? '#ff5a36' : '#22c7ff'} stroke="#101826" stroke-width="4" />
					<path d="M12 24 A22 22 0 0 1 32 10" fill="none" stroke="rgb(255 255 255 / 0.45)" stroke-width="3.5" stroke-linecap="round" />
					<line x1="4" y1="32" x2="60" y2="32" stroke="#101826" stroke-width="5" />
					<circle cx="32" cy="32" r="9.5" fill="#ffffff" stroke="#101826" stroke-width="4" />
					<circle cx="32" cy="32" r="4" fill="#ffd152" />
				</svg>
			</div>
			<b class="wipe-label">{traveling}</b>
		</div>
	{:else}
		{#if spot}<div class="hole" aria-hidden="true" style:left="{spot.x}px" style:top="{spot.y}px" style:width="{spot.w}px" style:height="{spot.h}px"></div>{/if}
	{/if}
	<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
	<div
		class="card"
		class:placed={!!at && !traveling}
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
		data-arrow={at?.arrow}
		style:--at="{at?.at ?? 0}px"
	>
		<div class="stage" style:--cut="{(part ? tease : host) === 'cinder' ? 60 : 40}%">
			<div class="ground" aria-hidden="true"><i></i></div>
			<div class="room" aria-hidden="true">
				{#each ['cinder', 'reef'] as const as h (h)}
					<div class="host {h}" class:front={h === (part ? tease : host)}>
						<HostStage host={h} mood={moodOf(h)} speaking={talks(h)} said={talks(h) ? (part ? s.aside.text : s.text).slice(0, t.shown) : undefined} />
					</div>
				{/each}
			</div>
			<div class="bars" role="img" aria-label="Stop {tour.step + 1} of {all.length}">
				{#each all as _, i (i)}<i class:now={i === tour.step} class:done={i < tour.step}></i>{/each}
			</div>
			{#key tour.step}<h2 id="tour-h">{s.title}</h2>{/key}
		</div>

		<!-- the keyboard has Next, the arrows and Space -->
		<!-- svelte-ignore a11y_click_events_have_key_events -->
		<div class="said" role="presentation" onclick={tapAdvance}>
			<!-- Both lines keep their room from the start, so the card never jumps under its pointer while they talk. -->
			{#key tour.step}
				{@render line(host, s.text, 'happy', part ? s.text.length : t.shown, true)}
				{@render line(tease, s.aside.text, s.aside.mood, part ? t.shown : 0, part === 1)}
			{/key}
		</div>

		<footer>
			<button type="button" class="slab mute" aria-label="Mute host voices" aria-pressed={muted} onclick={toggleMute}>
				<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
					<path d="M11 5 6 9H2v6h4l5 4z" />
					<path d={muted ? 'm23 9-6 6m0-6 6 6' : 'M15.5 8.5a5 5 0 0 1 0 7m3.5-10.5a10 10 0 0 1 0 14'} />
				</svg>
			</button>
			<button type="button" class="slab" onclick={() => finish()}>Skip</button>
			<span></span>
			{#if tour.step > 0}<button type="button" class="slab" onclick={() => go(-1)}>Back</button>{/if}
			<button type="button" class="slab next" class:gold={last} bind:this={next} onclick={() => go(1)}>{last ? 'Done' : 'Next'}</button>
		</footer>
	</div>
</div>

<style>
	.layer {
		position: fixed;
		inset: 0;
		z-index: 1000;
		animation: layer-in 240ms ease-out both;
	}
	@keyframes layer-in {
		from {
			opacity: 0;
		}
	}
	.layer.dim {
		background: rgb(6 7 12 / 0.62);
		backdrop-filter: blur(4px);
		-webkit-backdrop-filter: blur(4px);
	}
	/* Pokéball transition between screens */
	.pokeball-wipe {
		position: fixed;
		inset: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 14px;
		pointer-events: none;
		animation: wipe-in 180ms ease-out both;
	}
	@keyframes wipe-in {
		from {
			opacity: 0;
		}
	}
	.ball-wrap {
		position: relative;
		width: 84px;
		height: 84px;
		display: grid;
		place-items: center;
	}
	.ball-ring {
		position: absolute;
		inset: 0;
		border-radius: 50%;
		border: 2px solid color-mix(in srgb, var(--gold, #f2c94c) 75%, transparent);
		animation: ring-pulse 480ms cubic-bezier(0.22, 1, 0.36, 1) infinite;
	}
	@keyframes ring-pulse {
		0% {
			transform: scale(0.7);
			opacity: 0.9;
		}
		100% {
			transform: scale(1.38);
			opacity: 0;
		}
	}
	.pokeball {
		filter: drop-shadow(0 8px 22px rgb(0 0 0 / 0.65));
		animation: ball-spin 480ms cubic-bezier(0.34, 1.56, 0.64, 1) infinite;
	}
	@keyframes ball-spin {
		0% {
			transform: translateY(4px) scale(0.92) rotate(-28deg);
		}
		50% {
			transform: translateY(-8px) scale(1.08) rotate(185deg);
		}
		100% {
			transform: translateY(4px) scale(0.92) rotate(360deg);
		}
	}
	.wipe-label {
		padding: 8px 20px 11px;
		background: #14090f;
		color: #fff8ee;
		font: 400 24px / 1.1 var(--poster);
		clip-path: polygon(7px 0, 100% 0, calc(100% - 7px) 100%, 0 100%);
	}

	.hole {
		position: fixed;
		box-shadow:
			0 0 0 4px #f2c14e,
			0 0 0 8px #14090f,
			0 0 0 200vmax rgb(20 9 15 / 0.7);
		transition:
			left 340ms cubic-bezier(0.22, 1, 0.36, 1),
			top 340ms cubic-bezier(0.22, 1, 0.36, 1),
			width 340ms cubic-bezier(0.22, 1, 0.36, 1),
			height 340ms cubic-bezier(0.22, 1, 0.36, 1);
	}

	.card {
		--ink: #14090f;
		--paper: #fff8ee;
		--red: #c8412b;
		--sky: #1673c4;
		--sun: #f2c14e;
		position: fixed;
		left: 0;
		top: 0;
		visibility: hidden;
		width: 460px;
		box-sizing: border-box;
		color: var(--paper);
		outline: none;
		transition:
			left 340ms cubic-bezier(0.22, 1, 0.36, 1),
			top 340ms cubic-bezier(0.22, 1, 0.36, 1);
	}
	.card.placed {
		visibility: visible;
		animation: slam 320ms cubic-bezier(0.2, 1.5, 0.4, 1) both;
	}
	@keyframes slam {
		from {
			opacity: 0;
			transform: scale(1.12) rotate(-2deg);
		}
	}
	/* The pointer toward the spotlight, out of the card's edge. */
	.card[data-arrow]::before {
		content: '';
		position: absolute;
		border: 12px solid transparent;
	}
	.card[data-arrow='left']::before {
		left: -23px;
		top: calc(var(--at) - 12px);
		border-right-color: var(--ink);
	}
	.card[data-arrow='right']::before {
		right: -23px;
		top: calc(var(--at) - 12px);
		border-left-color: var(--ink);
	}
	.card[data-arrow='up']::before {
		top: -23px;
		left: calc(var(--at) - 12px);
		border-bottom-color: var(--ink);
	}
	.card[data-arrow='down']::before {
		bottom: -23px;
		left: calc(var(--at) - 12px);
		border-top-color: var(--ink);
	}

	/* Their stage: the report's torn ground, small. */
	.stage {
		--h: 168px;
		position: relative;
		height: var(--h);
		border: 4px solid var(--ink);
		border-bottom: 0;
		background: var(--ink);
	}
	.ground,
	.ground i {
		position: absolute;
		inset: 0;
		background: radial-gradient(#14090f38 1.4px, transparent 1.8px) 0 0 / 11px 11px, #0f3f73;
	}
	.ground i {
		background: radial-gradient(#14090f38 1.4px, transparent 1.8px) 0 0 / 11px 11px, var(--red);
		clip-path: polygon(0 0, calc(var(--cut) + 8%) 0, calc(var(--cut) + 3%) 34%, calc(var(--cut) + 7%) 37%, calc(var(--cut) - 6%) 100%, 0 100%);
		transition: clip-path 0.6s cubic-bezier(0.3, 1.35, 0.5, 1);
	}
	.room {
		position: absolute;
		inset: 0;
		clip-path: inset(-20px 0 0);
	}
	.host {
		position: absolute;
		top: 16%;
		width: calc(var(--h) * 1.1);
		translate: -50% 0;
		transform-origin: 50% 0;
		scale: 0.86;
		transition: scale 0.4s cubic-bezier(0.2, 1, 0.3, 1);
	}
	.host.front {
		scale: 1.08;
	}
	.host.cinder {
		left: 16%;
	}
	.host.reef {
		left: 85%;
	}
	.bars {
		position: absolute;
		top: 8px;
		left: 10px;
		right: 10px;
		display: flex;
		gap: 5px;
	}
	.bars i {
		flex: 1;
		height: 6px;
		background: #14090f66;
	}
	.bars .done {
		background: var(--paper);
	}
	.bars .now {
		background: var(--sun);
	}
	h2 {
		position: absolute;
		left: 50%;
		top: 54%;
		width: 42%;
		margin: 0;
		translate: -50% -50%;
		rotate: -3deg;
		text-align: center;
		text-wrap: balance;
		font: 400 26px / 1 var(--poster);
		color: var(--paper);
		text-shadow: 0.06em 0.07em 0 var(--ink);
		animation: slam 0.42s cubic-bezier(0.2, 1.5, 0.4, 1) both;
	}

	.said {
		padding: 16px 12px 12px;
		display: grid;
		gap: 18px;
		background: var(--ink);
		cursor: pointer;
	}
	.line {
		position: relative;
		rotate: -0.6deg;
	}
	.second {
		margin-left: 34px;
		rotate: 0.6deg;
		visibility: hidden;
	}
	.second.on {
		visibility: visible;
		animation: slam 0.32s cubic-bezier(0.2, 1.5, 0.4, 1) both;
	}
	.who {
		position: absolute;
		z-index: 1;
		left: 10px;
		top: -11px;
		padding: 1px 10px 3px;
		background: var(--red);
		box-shadow: 0 0 0 2px var(--paper);
		color: var(--paper);
		font: 400 14px / 1.3 var(--poster);
		rotate: -2deg;
	}
	.reef .who {
		background: var(--sky);
	}
	.say {
		/* the highlights, on paper (HostShow) */
		--magma: #c8412b;
		--aqua: #1673c4;
		--magma-tint: #b0331f;
		--aqua-tint: #0f5599;
		--gold: #855600;
		--ok: #1d6b34;
		--alert: #a8271a;
		--text: var(--ink);
		display: grid;
		margin: 0;
		padding: 16px 16px 12px;
		background: var(--paper);
		color: var(--ink);
		font-size: 16px;
		font-weight: 800;
		line-height: 1.32;
		clip-path: polygon(0 5%, 99% 0, 100% 95%, 1% 100%);
	}
	.second .say {
		font-size: 15px;
	}
	.say :global(.tok) {
		padding: 0 2px;
	}
	.say > span {
		grid-area: 1 / 1;
	}
	.rest {
		visibility: hidden;
	}
	.heard {
		position: absolute;
		width: 1px;
		height: 1px;
		margin: 0;
		overflow: hidden;
		clip-path: inset(50%);
	}

	footer {
		display: flex;
		align-items: center;
		gap: 6px;
		padding: 0 12px 12px;
		background: var(--ink);
	}
	footer span {
		flex: 1;
	}
	.slab {
		display: grid;
		place-items: center;
		min-height: 44px;
		padding: 0 16px;
		border: 0;
		border-radius: 0;
		background: #3a2430;
		color: var(--paper);
		font: 400 15px / 1 var(--poster);
		cursor: pointer;
		clip-path: polygon(7px 0, 100% 0, calc(100% - 7px) 100%, 0 100%);
	}
	.slab:hover {
		background: #553646;
	}
	.mute {
		padding: 0 14px;
	}
	.next {
		min-width: 96px;
		background: var(--paper);
		color: var(--ink);
	}
	.next:hover {
		background: #fff;
	}
	.next.gold {
		background: var(--sun);
	}
	.next.gold:hover {
		background: #ffd978;
	}
	.slab:focus-visible {
		outline: 3px solid var(--sun);
		outline-offset: -7px; /* the slant would cut it */
	}
	.next:focus-visible {
		outline-color: var(--red);
	}

	@media (max-width: 767px) {
		.card {
			width: calc(100vw - 24px);
		}
		.stage {
			--h: 128px;
		}
		h2 {
			font-size: 23px;
		}
		.say,
		.second .say {
			font-size: 14.5px;
		}
	}
	/* A phone on its side: the words need the height. */
	@media (max-height: 500px) {
		.card {
			max-height: calc(100dvh - 24px);
			overflow-y: auto;
		}
		.stage {
			--h: 84px;
			overflow: hidden;
		}
		h2 {
			font-size: 20px;
		}
		.said {
			padding-top: 14px;
			gap: 14px;
		}
		.say,
		.second .say {
			padding: 12px 14px 8px;
			font-size: 13.5px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.layer,
		.hole,
		.card,
		.card.placed,
		.host,
		.ground i,
		h2,
		.second.on,
		.pokeball-wipe,
		.ball-ring,
		.pokeball {
			animation: none;
			transition: none;
		}
	}
</style>
