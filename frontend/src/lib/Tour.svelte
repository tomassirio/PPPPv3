<script lang="ts">
	// The first-day interactive tour, hosted by Cinder & Reef: each stop navigates to its real screen,
	// spotlights its control with a pulsing golden beacon, and animates the lead host + co-host
	// chime-in with natural-rhythm typing and voices.
	import { tick, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import type { Game, Mode, Side } from './api.ts';
	import { place, steps, type Box } from './tour.ts';
	import { tour } from './tour.svelte.ts';
	import { guide } from './whatnow.svelte.ts';
	import { hostName, hostOf, type Host } from './report.ts';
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
	let railSpot = $state<Box | null>(null);
	let traveling = $state<string | null>(null);
	let cardW = $state(0);
	let cardH = $state(0);
	let vw = $state(0);
	let vh = $state(0);
	let next: HTMLButtonElement | undefined = $state();
	const voice = new VoiceSynth();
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
		// Highlight the corresponding sidebar icon on desktop (skip when Alerts is already the main spotlight).
		railSpot = s.screen === 'Alerts' ? null : findSpot([`.rail > a:not(.p3)[href="${s.href}"]`]);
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
					const reduced = typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;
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
		if (n >= all.length) finish();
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

	function finish() {
		guide.open = false;
		if (page.url.pathname !== '/play') goto('/play');
		ondone();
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

<svelte:window onresize={measure} bind:innerWidth={vw} bind:innerHeight={vh} />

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
			<span class="wipe-label">Heading to <b>{traveling}</b>…</span>
		</div>
	{:else}
		{#if spot}<div class="hole" aria-hidden="true" style:left="{spot.x}px" style:top="{spot.y}px" style:width="{spot.w}px" style:height="{spot.h}px"></div>{/if}
		{#if railSpot}
			<div
				class="rail-ping"
				aria-hidden="true"
				style:left="{railSpot.x + 2}px"
				style:top="{railSpot.y + 2}px"
				style:width="{railSpot.w - 4}px"
				style:height="{railSpot.h - 4}px"
			>
				<span class="rail-dot"></span>
				<span class="rail-arrow">›</span>
			</div>
		{/if}
	{/if}
	<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
	<div
		class="framed card"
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
		data-host={part ? tease : host}
		data-side={side}
		data-arrow={at?.arrow}
		style:--at="{at?.at ?? 0}px"
	>
		<span class="top-bar" aria-hidden="true"></span>
		<header>
			<div class="head-left">
				<span class="on-air">
					<span class="air-dot" aria-hidden="true"></span>
					<span class="label">Guided tour</span>
				</span>
				<h2 id="tour-h" class="seg-pill">{s.title}</h2>
			</div>
			<div class="head-actions">
				<button
					type="button"
					class="icon-btn"
					aria-label={muted ? 'Unmute host voices' : 'Mute host voices'}
					aria-pressed={muted}
					title={muted ? 'Unmute voices' : 'Mute voices'}
					onclick={toggleMute}
				>
					{#if muted}
						<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
							<path d="M11 5L6 9H2v6h4l5 4V5z" />
							<line x1="23" y1="9" x2="17" y2="15" />
							<line x1="17" y1="9" x2="23" y2="15" />
						</svg>
					{:else}
						<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
							<path d="M11 5L6 9H2v6h4l5 4V5z" />
							<path d="M15.54 8.46a5 5 0 0 1 0 7.07" />
							<path d="M19.07 4.93a10 10 0 0 1 0 14.14" />
						</svg>
					{/if}
				</button>
				<button type="button" class="skip" onclick={finish}>Skip</button>
			</div>
		</header>
		<div class="progress" aria-hidden="true">
			{#each all as _, i (i)}<i class:now={i === tour.step} class:done={i < tour.step}></i>{/each}
		</div>
		{#key s.screen}
			<div class="screen-ind" aria-label="Current screen: {s.screen}">
				<svg class="mini-ball" viewBox="0 0 24 24" width="14" height="14" aria-hidden="true">
					<circle cx="12" cy="12" r="10" fill="#f5f8fc" stroke="#0d1522" stroke-width="2" />
					<path d="M2 12 A10 10 0 0 1 22 12 Z" fill={side === 'magma' ? '#ff5a36' : '#22c7ff'} stroke="#0d1522" stroke-width="2" />
					<line x1="2" y1="12" x2="22" y2="12" stroke="#0d1522" stroke-width="2.2" />
					<circle cx="12" cy="12" r="3.4" fill="#ffffff" stroke="#0d1522" stroke-width="1.8" />
				</svg>
				<span class="ind-k">Screen</span>
				<strong class="ind-v">{s.screen}</strong>
				<span class="ind-sep" aria-hidden="true">›</span>
				<span class="ind-topic">{s.title}</span>
			</div>
		{/key}

		<!-- svelte-ignore a11y_click_events_have_key_events -->
		<div class="dialogue-stack" role="presentation" onclick={tapAdvance}>
			<!-- The untyped rest keeps its room, so the card never jumps under its pointer while they talk. -->
			{#key tour.step}
				<div class="row lead-in" class:on={!part} data-host={host}>
					<span class="frame"><HostPortrait {host} mood={part ? s.aside.react : 'happy'} active={!part} speaking={!part && t.typing} /></span>
					<p class="say" id="tour-p" aria-live="polite">
						<span class="pointer" aria-hidden="true"></span>
						<span class="who-row">
							<b class="who">{hostName[host]}</b>
							{#if !part && t.typing}<span class="eq" aria-hidden="true"><i></i><i></i><i></i></span>{/if}
						</span>
						<span class="text">
							<KineticText tokens={formatWelcome(s.text)} shown={part ? s.text.length : t.shown} mood="happy" typing={!part && t.typing} />{#if !part}<span class="rest" aria-hidden="true">{s.text.slice(t.shown)}</span>{/if}
						</span>
					</p>
				</div>
				<div class="row aside" class:on={part === 1} class:chime={part === 1} data-host={tease}>
					<span class="frame"><HostPortrait host={tease} mood={part ? s.aside.mood : 'happy'} active={part === 1} speaking={part === 1 && t.typing} /></span>
					<p class="say" aria-live="polite">
						<span class="pointer" aria-hidden="true"></span>
						<span class="who-row">
							<b class="who">{hostName[tease]}</b>
							{#if part === 1 && t.typing}<span class="eq" aria-hidden="true"><i></i><i></i><i></i></span>{/if}
						</span>
						<span class="text">
							{#if part}<KineticText tokens={formatWelcome(s.aside.text)} shown={t.shown} mood={s.aside.mood} typing={t.typing} /><span class="rest" aria-hidden="true">{s.aside.text.slice(t.shown)}</span>{:else}<span class="rest" aria-hidden="true">{s.aside.text}</span>{/if}
						</span>
					</p>
				</div>
			{/key}
		</div>

		<footer>
			<div class="foot-meta">
				<span class="dots" aria-label="Stop {tour.step + 1} of {all.length}">Stop {tour.step + 1} / {all.length}</span>
				<span class="kbd-hint" aria-hidden="true">← / → or Esc</span>
			</div>
			{#if tour.step > 0}<button type="button" class="button nav-btn nav-back" onclick={() => go(-1)}>‹ Back</button>{/if}
			<button type="button" class="button nav-btn nav-next" class:primary={last} bind:this={next} onclick={() => go(1)}>{last ? 'Done' : 'Next →'}</button>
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
		padding: 5px 14px;
		border-radius: 999px;
		background: color-mix(in srgb, var(--panel) 92%, #0a1019);
		border: 1px solid color-mix(in srgb, var(--gold) 50%, var(--border-strong));
		box-shadow: 0 10px 28px -8px rgb(0 0 0 / 0.8);
		font-family: var(--font-label);
		font-size: 0.78rem;
		letter-spacing: 0.04em;
		color: var(--text-2);
	}
	.wipe-label b {
		color: var(--gold);
	}

	/* Screen indicator breadcrumb inside the tour card */
	.screen-ind {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		align-self: flex-start;
		padding: 4px 10px 4px 7px;
		border-radius: 999px;
		background: color-mix(in srgb, var(--sunk) 88%, #070d16);
		border: 1px solid color-mix(in srgb, var(--host-c) 32%, var(--border));
		font-size: 0.74rem;
		line-height: 1;
		animation: ind-pop 280ms cubic-bezier(0.34, 1.56, 0.64, 1) both;
	}
	@keyframes ind-pop {
		from {
			opacity: 0;
			transform: translateX(-6px) scale(0.94);
		}
	}
	.mini-ball {
		flex-shrink: 0;
	}
	.ind-k {
		font-family: var(--font-label);
		font-size: 0.64rem;
		letter-spacing: 0.07em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.ind-v {
		font-family: var(--font-label);
		font-weight: 800;
		color: var(--gold);
	}
	.ind-sep {
		color: var(--muted);
		opacity: 0.6;
	}
	.ind-topic {
		color: var(--text-2);
		font-weight: 600;
	}
	.hole {
		position: fixed;
		border-radius: 14px;
		box-shadow:
			0 0 0 3px var(--gold, #f2c94c),
			0 0 28px 6px rgb(242 201 76 / 0.42),
			0 0 0 200vmax rgb(5 7 12 / 0.66);
		transition:
			left 340ms cubic-bezier(0.22, 1, 0.36, 1),
			top 340ms cubic-bezier(0.22, 1, 0.36, 1),
			width 340ms cubic-bezier(0.22, 1, 0.36, 1),
			height 340ms cubic-bezier(0.22, 1, 0.36, 1);
		animation: beacon 1.9s ease-in-out infinite;
	}
	/* Glowing indicator over the sidebar icon for the screen currently being toured */
	.rail-ping {
		position: fixed;
		z-index: 2;
		border-radius: 14px;
		border: 2px solid color-mix(in srgb, var(--gold, #f2c94c) 90%, #fff);
		background: color-mix(in srgb, var(--gold, #f2c94c) 14%, transparent);
		box-shadow:
			0 0 18px 2px rgb(242 201 76 / 0.45),
			0 0 0 1px rgb(255 244 196 / 0.3) inset;
		pointer-events: none;
		transition:
			top 320ms cubic-bezier(0.22, 1, 0.36, 1),
			left 320ms cubic-bezier(0.22, 1, 0.36, 1),
			width 320ms cubic-bezier(0.22, 1, 0.36, 1),
			height 320ms cubic-bezier(0.22, 1, 0.36, 1);
		animation: rail-glow 1.6s ease-in-out infinite alternate;
	}
	@keyframes rail-glow {
		from {
			box-shadow:
				0 0 14px 1px rgb(242 201 76 / 0.35),
				0 0 0 1px rgb(255 244 196 / 0.22) inset;
		}
		to {
			box-shadow:
				0 0 24px 4px rgb(242 201 76 / 0.62),
				0 0 0 1px rgb(255 244 196 / 0.45) inset;
		}
	}
	.rail-dot {
		position: absolute;
		top: -4px;
		right: -4px;
		width: 10px;
		height: 10px;
		border-radius: 50%;
		background: var(--gold, #f2c94c);
		box-shadow: 0 0 0 2px #0b111b, 0 0 10px var(--gold, #f2c94c);
		animation: rail-dot-pulse 1.2s ease-in-out infinite;
	}
	@keyframes rail-dot-pulse {
		0%,
		100% {
			transform: scale(0.88);
		}
		50% {
			transform: scale(1.22);
		}
	}
	.rail-arrow {
		position: absolute;
		right: -14px;
		top: 50%;
		transform: translateY(-50%);
		font-family: var(--font-label);
		font-size: 1rem;
		font-weight: 900;
		line-height: 1;
		color: var(--gold, #f2c94c);
		text-shadow: 0 0 10px rgb(242 201 76 / 0.85);
		animation: rail-nudge 850ms ease-in-out infinite alternate;
	}
	@keyframes rail-nudge {
		from {
			transform: translate(0, -50%);
		}
		to {
			transform: translate(4px, -50%);
		}
	}
	@keyframes beacon {
		0%,
		100% {
			box-shadow:
				0 0 0 3px var(--gold, #f2c94c),
				0 0 24px 4px rgb(242 201 76 / 0.36),
				0 0 0 200vmax rgb(5 7 12 / 0.66);
		}
		50% {
			box-shadow:
				0 0 0 4px #ffe899,
				0 0 36px 9px rgb(242 201 76 / 0.55),
				0 0 0 200vmax rgb(5 7 12 / 0.66);
		}
	}

	.card {
		position: fixed;
		left: 0;
		top: 0;
		visibility: hidden;
		width: 444px;
		box-sizing: border-box;
		padding: 15px 17px;
		border-radius: 18px;
		background:
			radial-gradient(ellipse 92% 48% at 50% -4%, color-mix(in srgb, var(--host-c) 17%, transparent), transparent 70%),
			linear-gradient(180deg, color-mix(in srgb, var(--panel) 96%, #162233) 0%, var(--panel) 100%);
		border: 1px solid color-mix(in srgb, var(--host-c) 48%, var(--border-strong));
		box-shadow:
			0 30px 76px -18px rgb(0 0 0 / 0.88),
			0 0 0 1px rgb(255 255 255 / 0.05) inset;
		color: var(--text);
		display: flex;
		flex-direction: column;
		gap: 11px;
		outline: none;
		overflow: visible;
		transition:
			left 340ms cubic-bezier(0.22, 1, 0.36, 1),
			top 340ms cubic-bezier(0.22, 1, 0.36, 1),
			border-color 220ms ease;
		--host-c: var(--magma);
	}
	.card[data-host='reef'] {
		--host-c: var(--aqua);
	}
	.card.placed {
		visibility: visible;
		animation: card-pop 320ms cubic-bezier(0.22, 1, 0.36, 1) both;
	}
	@keyframes card-pop {
		from {
			opacity: 0;
			transform: scale(0.95) translateY(8px);
		}
	}
	.top-bar {
		position: absolute;
		top: 0;
		left: 14px;
		right: 14px;
		height: 3px;
		border-radius: 0 0 3px 3px;
		background: linear-gradient(90deg, transparent, var(--host-c) 25%, color-mix(in srgb, var(--host-c) 70%, #fff) 50%, var(--host-c) 75%, transparent);
		pointer-events: none;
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
		border-right-color: color-mix(in srgb, var(--host-c) 48%, var(--border-strong));
	}
	.card[data-arrow='right']::before {
		right: -23px;
		top: calc(var(--at) - 11px);
		border-left-color: color-mix(in srgb, var(--host-c) 48%, var(--border-strong));
	}
	.card[data-arrow='up']::before {
		top: -23px;
		left: calc(var(--at) - 11px);
		border-bottom-color: color-mix(in srgb, var(--host-c) 48%, var(--border-strong));
	}
	.card[data-arrow='down']::before {
		bottom: -23px;
		left: calc(var(--at) - 11px);
		border-top-color: color-mix(in srgb, var(--host-c) 48%, var(--border-strong));
	}
	header,
	footer {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	header {
		justify-content: space-between;
	}
	.head-left,
	.head-actions {
		display: flex;
		align-items: center;
		gap: 7px;
	}
	.on-air {
		display: inline-flex;
		align-items: center;
		gap: 5px;
	}
	.air-dot {
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: var(--host-c);
		box-shadow: 0 0 8px var(--host-c);
		animation: air-pulse 1.5s ease-in-out infinite;
	}
	@keyframes air-pulse {
		0%,
		100% {
			opacity: 0.5;
		}
		50% {
			opacity: 1;
		}
	}
	.seg-pill {
		margin: 0;
		padding: 2px 10px;
		border-radius: 999px;
		font-size: 0.72rem;
		font-weight: 700;
		letter-spacing: 0.02em;
		color: var(--gold);
		border: 1px solid color-mix(in srgb, var(--gold) 45%, var(--border));
		background: color-mix(in srgb, var(--gold) 12%, var(--sunk));
	}
	.icon-btn {
		width: 32px;
		height: 32px;
		padding: 0;
		border-radius: 999px;
		border: 1px solid var(--border-strong);
		background: var(--sunk);
		color: var(--text-2);
		display: grid;
		place-items: center;
		cursor: pointer;
	}
	.icon-btn[aria-pressed='true'] {
		opacity: 0.6;
	}
	.skip {
		min-height: 32px;
		padding: 0 12px;
		border-radius: 999px;
		border: 1px solid var(--border-strong);
		background: var(--sunk);
		color: var(--text-2);
		font-size: 0.78rem;
		cursor: pointer;
	}
	@media (pointer: coarse) {
		.icon-btn {
			width: 44px;
			height: 44px;
		}
		.skip {
			min-height: 44px;
			padding: 0 14px;
		}
	}
	@media (max-width: 767px), (max-height: 500px) {
		.card {
			max-height: calc(100dvh - 24px - env(safe-area-inset-top) - env(safe-area-inset-bottom));
			overflow-y: auto;
			padding-bottom: max(15px, env(safe-area-inset-bottom));
		}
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
		transition: background 200ms ease;
	}
	.progress i.done {
		background: color-mix(in srgb, var(--host-c) 55%, var(--border));
	}
	.progress i.now {
		background: var(--host-c);
		box-shadow: 0 0 8px -1px color-mix(in srgb, var(--host-c) 75%, transparent);
	}

	.dialogue-stack {
		display: flex;
		flex-direction: column;
		gap: 10px;
		cursor: pointer;
	}
	/* A host and their bubble: the speaker lit, the other dimmed until their turn. */
	.row {
		display: flex;
		align-items: flex-start;
		gap: 12px;
		opacity: 0.48;
		transition: opacity 240ms ease, transform 260ms cubic-bezier(0.34, 1.56, 0.64, 1);
		--accent: var(--magma);
		--line: color-mix(in srgb, var(--magma) 75%, var(--border));
	}
	.row.lead-in {
		animation: lead-slide 320ms cubic-bezier(0.22, 1, 0.36, 1) both;
	}
	@keyframes lead-slide {
		from {
			opacity: 0;
			transform: translateX(-10px);
		}
	}
	.row.aside {
		opacity: 0.3;
		transform: translateY(4px) scale(0.98);
	}
	.row.aside.chime {
		opacity: 1;
		transform: translateY(0) scale(1);
		animation: chime-pop 340ms cubic-bezier(0.34, 1.56, 0.64, 1) both;
	}
	@keyframes chime-pop {
		from {
			opacity: 0.35;
			transform: translateY(8px) scale(0.95);
		}
		to {
			opacity: 1;
			transform: translateY(0) scale(1);
		}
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
		width: 62px;
		aspect-ratio: 1;
		border-radius: 15px;
		padding: 3px;
		box-sizing: border-box;
		background:
			radial-gradient(circle at 50% 60%, color-mix(in srgb, var(--accent) 24%, transparent), transparent 72%),
			var(--sunk);
		border: 1.5px solid var(--border);
		display: grid;
		place-items: center;
		transition: border-color 200ms ease, box-shadow 200ms ease, transform 240ms cubic-bezier(0.34, 1.56, 0.64, 1);
	}
	.row.on .frame {
		border-color: color-mix(in srgb, var(--accent) 88%, #ffffff);
		box-shadow: 3px 4px 0 color-mix(in srgb, var(--accent) 45%, #0c0d12);
		transform: rotate(-1.5deg);
	}
	.row[data-host='reef'].on .frame {
		transform: rotate(1.5deg);
	}
	.aside .frame {
		width: 46px;
		border-radius: 12px;
	}
	.say {
		position: relative;
		flex: 1;
		margin: 0;
		padding: 9px 12px;
		border-radius: 13px;
		border: 1.5px solid var(--line);
		background: var(--sunk);
		display: flex;
		flex-direction: column;
		gap: 3px;
		font-size: 0.94rem;
		line-height: 1.5;
	}
	.aside .say {
		font-size: 0.87rem;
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
	.who-row {
		display: inline-flex;
		align-items: center;
		gap: 6px;
	}
	.who {
		font-family: var(--font-label);
		font-size: 0.72rem;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		color: var(--magma-tint);
	}
	.row[data-host='reef'] .who {
		color: var(--aqua-tint);
	}
	.eq {
		display: inline-flex;
		align-items: flex-end;
		gap: 2px;
		height: 10px;
	}
	.eq i {
		display: block;
		width: 2px;
		border-radius: 2px;
		background: var(--accent);
		animation: eq-bounce 400ms ease-in-out infinite alternate;
	}
	.eq i:nth-child(1) {
		height: 4px;
	}
	.eq i:nth-child(2) {
		height: 10px;
		animation-delay: -140ms;
	}
	.eq i:nth-child(3) {
		height: 6px;
		animation-delay: -260ms;
	}
	@keyframes eq-bounce {
		from {
			transform: scaleY(0.35);
		}
		to {
			transform: scaleY(1);
		}
	}
	.text {
		color: var(--text);
	}
	.rest {
		visibility: hidden;
	}
	footer {
		justify-content: flex-end;
	}
	.foot-meta {
		margin-right: auto;
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.dots {
		font-size: 0.78rem;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
		color: var(--text-2);
	}
	.kbd-hint {
		font-size: 0.68rem;
		color: var(--muted);
		opacity: 0.8;
	}
	.nav-btn {
		padding: 0 14px;
		transition: background 150ms ease, border-color 150ms ease, color 150ms ease, box-shadow 150ms ease;
	}
	/* Player's side tints Next; rival side tints Back (Aqua: Next blue / Back red; Magma: vice versa). */
	.card[data-side='aqua'] .nav-next:not(.primary),
	.card[data-side='magma'] .nav-back {
		background: color-mix(in srgb, var(--aqua) 18%, var(--sunk));
		border-color: color-mix(in srgb, var(--aqua) 58%, var(--border-strong));
		color: var(--aqua-tint);
	}
	.card[data-side='aqua'] .nav-next:not(.primary):hover:not(:disabled),
	.card[data-side='magma'] .nav-back:hover:not(:disabled) {
		background: color-mix(in srgb, var(--aqua) 28%, var(--sunk));
		border-color: color-mix(in srgb, var(--aqua) 80%, #fff);
		box-shadow: 0 0 14px -4px color-mix(in srgb, var(--aqua) 65%, transparent);
	}
	.card[data-side='magma'] .nav-next:not(.primary),
	.card[data-side='aqua'] .nav-back {
		background: color-mix(in srgb, var(--magma) 18%, var(--sunk));
		border-color: color-mix(in srgb, var(--magma) 58%, var(--border-strong));
		color: var(--magma-tint);
	}
	.card[data-side='magma'] .nav-next:not(.primary):hover:not(:disabled),
	.card[data-side='aqua'] .nav-back:hover:not(:disabled) {
		background: color-mix(in srgb, var(--magma) 28%, var(--sunk));
		border-color: color-mix(in srgb, var(--magma) 80%, #fff);
		box-shadow: 0 0 14px -4px color-mix(in srgb, var(--magma) 65%, transparent);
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
		.kbd-hint {
			display: none;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.layer,
		.hole,
		.card,
		.row,
		.row.lead-in,
		.row.aside.chime,
		.air-dot,
		.eq i,
		.pokeball-wipe,
		.ball-ring,
		.pokeball,
		.screen-ind,
		.rail-ping,
		.rail-dot,
		.rail-arrow {
			animation: none;
			transition: none;
		}
	}
</style>
