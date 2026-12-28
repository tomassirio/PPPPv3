<script lang="ts" generics="L extends ShowLine">
	// Cinder's and Reef's show (docs/superpowers/specs/2026-12-28-hosts-and-report-show-design.md): the whole screen is
	// theirs, one big thing a line (the view). Tap anywhere to go on; Skip is always there; one button ends it. What is
	// said, by whom and on what stage comes in with the lines. The daily report and the tier-ups are both this. Lines in
	// chapters make it a lesson (RulesLesson): the bars are the chapters, by name, and there is a way back.
	import { untrack, type Snippet } from 'svelte';
	import type { Side } from './api.ts';
	import { effects } from './calm.svelte.ts';
	import { formatLine, hostName, type Host, type Mood, type ShowLine, type Token } from './report.ts';
	import { music } from './music.svelte.ts';
	import { typewriter } from './typing.svelte.ts';
	import { VoiceSynth } from './voice.ts';
	import HostStage from './hosts/HostStage.svelte';
	import KineticText from './KineticText.svelte';
	import ReportParty from './ReportParty.svelte';

	let {
		lines,
		side,
		label,
		chip,
		moodOf,
		format = formatLine,
		song,
		hold = 1.9,
		tease,
		dark,
		view,
		banner,
		fanfare,
		onreveal = () => {},
		end,
		busy = false,
		failed = $bindable(''),
		onend = (close) => close(),
		other,
		onother,
		onclose
	}: {
		lines: L[];
		side: Side; // whose cartridge the songs come from, when no game is on
		label: string;
		chip: string;
		moodOf: (line: L, host: Host) => Mood;
		format?: (text: string) => Token[];
		song: (i: number) => number;
		hold?: number; // seconds behind the curtain (Stage.reveal)
		tease?: (line: L) => string[]; // what the curtain says
		dark?: Snippet; // and shows
		view: Snippet<[L, boolean]>;
		banner?: string; // on the party's banners
		fanfare?: (voice: VoiceSynth) => boolean; // as it opens; true once it was heard
		onreveal?: (voice: VoiceSynth) => void;
		end: string; // the last button
		busy?: boolean;
		failed?: string; // the last error, over the words
		onend?: (close: () => void) => void;
		other?: string; // a second answer beside it
		onother?: (close: () => void) => void;
		onclose: () => void;
	} = $props();

	let i = $state(0);
	let dialog: HTMLDialogElement | undefined = $state();
	const voice = new VoiceSynth();
	let muted = $state(voice.isMuted());
	let fanfared = false;
	const calm = $derived(effects.calm);

	const line = $derived(lines[i]);
	const last = $derived(i === lines.length - 1);
	const chapters = $derived(lines.flatMap((l, n) => (l.chapter && l.chapter !== lines[n - 1]?.chapter ? [{ name: l.chapter, at: n }] : [])));
	const lesson = $derived(chapters.length > 0);

	// The screen fades in first; then they talk (a tap does not wait).
	let opening = $state(untrack(() => !calm));
	$effect(() => {
		if (calm) {
			opening = false;
			return;
		}
		const t = setTimeout(() => (opening = false), 800);
		return () => clearTimeout(t);
	});

	// What a line reveals is kept behind a curtain for a drum roll; a tap opens it at once.
	let curtain = $state(false);
	let hush = () => {};
	$effect.pre(() => {
		const closed = Boolean(line.set.reveal) && !calm;
		curtain = closed; // never read here: opening it would close it again
		if (!closed || opening) return;
		hush = voice.drumroll(hold);
		const open = setTimeout(() => (curtain = false), hold * 1000);
		return () => {
			clearTimeout(open);
			hush();
		};
	});
	$effect(() => {
		if (!line.set.reveal || curtain || calm) return;
		hush();
		onreveal(voice);
	});

	// Its own music, in place of the game's and the choir's; silence behind the curtain.
	const playing = $derived(curtain ? 0 : song(i));
	$effect(() => untrack(() => music.startShow(side)));
	$effect(() => music.cueShow(playing));

	const t = typewriter(voice, () => ({ text: curtain || opening ? '' : line.text, host: line.host, mood: moodOf(line, line.host), both: line.both, duet: line.duet }));
	const typed = $derived(line.text.slice(0, t.shown));
	const wordEnd = $derived(t.shown && line.text.indexOf(' ', t.shown - 1) + 1 || (t.shown && line.text.length)); // words come in whole
	const half = $derived(line.duet ? line.duet[0].length + 1 : 0); // where Reef's half of the catchphrase starts
	const speaking = (h: Host) => t.typing && (line.duet ? (h === 'cinder') === t.shown < half : line.host === h);
	const lips = (h: Host) => (line.duet && h === 'reef' ? typed.slice(half) : typed);

	// The ground tears where the shares say: from the share before to the one after, once the line has begun.
	let cut = $state(50);
	$effect(() => {
		const [from, to] = line.set.seam;
		cut = calm ? to : from;
		if (calm || from === to) return;
		const wait = setTimeout(() => (cut = to), 520);
		return () => clearTimeout(wait);
	});

	const herald = () => {
		if (fanfare && !fanfared) fanfared = fanfare(voice);
	};
	$effect(() => {
		dialog?.showModal();
		voice.unlock();
		herald();
	});
	function unlock() {
		voice.unlock();
		setTimeout(herald, 30);
	}

	function go(to: number) {
		failed = '';
		i = Math.min(Math.max(to, 0), lines.length - 1);
	}
	function next() {
		if (opening) opening = false;
		else if (curtain) curtain = false;
		else if (t.typing) t.finish();
		else if (!last) go(i + 1);
	}
	function keys(e: KeyboardEvent) {
		unlock();
		if (e.key === 'ArrowRight') next();
		else if (e.key === 'ArrowLeft') go(i - 1);
	}
	const close = () => dialog?.close();

	function toggleMute() {
		muted = !muted;
		voice.setMuted(muted);
		if (!muted) voice.unlock();
	}
</script>

{#snippet host(h: Host)}
	<div class="host {h}" class:on={line.host === h}>
		<HostStage host={h} mood={curtain ? 'happy' : moodOf(line, h)} speaking={speaking(h)} said={speaking(h) ? lips(h) : undefined} />
		{#if line.set.rain === h}
			<svg class="cloud" viewBox="0 0 120 100"><path d="M22 48a18 18 0 0 1 4-35 26 26 0 0 1 49-3 20 20 0 0 1 26 38z" /><g><path d="m30 58-5 14M50 58l-5 14M70 58l-5 14M90 58l-5 14" /></g></svg>
		{/if}
	</div>
{/snippet}

{#snippet words(shown: number)}
	{#if line.duet}
		<span class="cinder"><KineticText tokens={[{ kind: 'plain', text: line.duet[0] + ' ' }]} {shown} mood="cheer" stride={2} duet /></span><span class="reef"
			><KineticText tokens={[{ kind: 'plain', text: line.duet[1] }]} shown={Math.max(0, shown - half)} mood="cheer" stride={2} offset={4} duet /></span
		>
	{:else}<KineticText tokens={format(line.text)} {shown} mood={moodOf(line, line.host)} />{/if}
{/snippet}

<dialog bind:this={dialog} aria-label={label} {onclose} onpointerdown={unlock} onkeydown={keys}>
	<!-- the keyboard has Next and the arrows -->
	<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
	<div
		class="show"
		class:lesson
		data-at={line.set.at}
		data-ground={line.set.ground}
		class:boom={line.set.reveal && !curtain}
		style:--cut="{cut}%"
		onclick={(e) => !(e.target as Element).closest('button, a') && next()}
	>
		<div class="magma"></div>
		<div class="ground"></div>
		<div class="dots"></div>
		{#if line.set.confetti}
			<div class="confetti" aria-hidden="true">
				{#each Array(26) as _, n (n)}
					<i style:left="{(n * 37) % 100}%" style:--c={['#fff8ee', '#f2c14e', '#c8412b', '#1673c4'][n % 4]} style:--d="{2.6 + ((n * 7) % 10) / 5}s" style:--w="-{((n * 13) % 30) / 10}s"></i>
				{/each}
			</div>
		{/if}
		{#if line.set.party && !curtain}<ReportParty side={line.set.party} words={banner} />{/if}
		<div aria-hidden="true">{@render host('cinder')}{@render host('reef')}</div>
		{#if line.set.party && !curtain}<ReportParty side={line.set.party} front />{/if}

		<div class="view">
			{#key curtain || line.view}{@render view(line, calm)}{/key}
		</div>

		<div class="speech">
			<div class="who">
				{#each line.both ? (['cinder', 'reef'] as const) : [line.host] as h (h)}<b class={h}>{hostName[h]}</b>{/each}
			</div>
			<!-- The whole line is there from the start, unseen: the bubble has its size, and no word jumps to the next row. -->
			<p class="say" aria-hidden="true">
				<span class="rest">{@render words(line.text.length)}</span>
				{#key line}<span>{@render words(wordEnd)}</span>{/key}
			</p>
			<p class="heard" aria-live="polite">{curtain ? '' : line.text}</p>
			{#if failed}<p class="failed" role="alert">{failed}</p>{/if}
		</div>

		{#if line.set.reveal && !calm}
			<div class="curtain" class:open={!curtain} aria-hidden="true">
				<i></i><i></i>
				{#if curtain && !opening}
					{@render dark?.()}
					{#if tease}<p class:small={dark}>{#each tease(line) as row, n (n)}{#if n}<br />{/if}{row}{/each}<span>.</span><span>.</span><span>.</span></p>{/if}
				{/if}
			</div>
		{/if}

		<div class="bars">
			{#each chapters as c, n (c.at)}
				{@const now = line.chapter === c.name}
				<button type="button" class:done={!now && c.at < i} aria-label="{c.name}, chapter {n + 1} of {chapters.length}" aria-current={now ? 'step' : undefined} onclick={() => go(c.at)}><span>{c.name}</span></button>
			{:else}{#each lines as _, n (n)}
				<button type="button" class:done={n < i} aria-label="Line {n + 1} of {lines.length}" aria-current={n === i ? 'step' : undefined} onclick={() => go(n)}></button>
			{/each}{/each}
		</div>
		<b class="chip">{chip}</b>
		<div class="top">
			<button type="button" class="slab mute" aria-label="Mute host voices" aria-pressed={muted} onclick={toggleMute}>
				<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
					<path d="M11 5 6 9H2v6h4l5 4z" />
					<path d={muted ? 'm23 9-6 6m0-6 6 6' : 'M15.5 8.5a5 5 0 0 1 0 7m3.5-10.5a10 10 0 0 1 0 14'} />
				</svg>
			</button>
			<button type="button" class="slab" onclick={close}>{lesson ? 'Close' : 'Skip'}</button>
		</div>
		<div class="act" class:two={last && other}>
			{#if line.href}<a class="slab" href={line.href} onclick={close}>Open map</a>{/if}
			{#if lesson}<button type="button" class="slab back" aria-disabled={i === 0} onclick={() => go(i - 1)}>Back</button>{/if}
			{#if last && other}<button type="button" class="slab" onclick={() => onother?.(close)}>{other}</button>{/if}
			<!-- one button to the end, so that focus never falls to the page, where the game's keys listen -->
			<!-- svelte-ignore a11y_autofocus -->
			<button type="button" class="slab" class:gold={last} autofocus aria-disabled={busy} onclick={last ? () => onend(close) : next}>
				{last ? end : 'Next'}
			</button>
		</div>
	</div>
</dialog>

<style>
	dialog {
		--ink: #14090f;
		--paper: #fff8ee;
		--red: #c8412b;
		--blue: #0f3f73;
		--sky: #1673c4;
		--sun: #f2c14e;
		margin: 0;
		padding: 0;
		border: 0;
		width: 100vw;
		max-width: none;
		height: 100svh;
		height: 100dvh;
		max-height: none;
		overflow: hidden;
		background: var(--blue);
		animation: fade-in 1s ease-out both;
	}
	dialog::backdrop {
		background: #14090f;
		animation: fade-in 0.5s ease-out both;
	}
	@keyframes fade-in {
		from {
			opacity: 0;
		}
	}
	.show {
		container-type: size;
		position: relative;
		width: 100%;
		height: 100%;
		overflow: hidden;
		cursor: pointer;
		color: var(--paper);
		user-select: none;
		-webkit-tap-highlight-color: transparent;
	}

	/* The ground: Aqua's blue, Magma's red torn over it, and cream or gold for the big days. */
	.magma,
	.ground,
	.dots,
	.confetti {
		position: absolute;
		inset: 0;
		pointer-events: none;
	}
	.magma {
		background: var(--red);
		clip-path: polygon(
			-60% 0,
			calc(var(--cut) + 8%) 0,
			calc(var(--cut) + 3%) 22%,
			calc(var(--cut) + 6%) 24%,
			calc(var(--cut) - 2%) 52%,
			calc(var(--cut) + 1%) 54%,
			calc(var(--cut) - 8%) 100%,
			-60% 100%
		);
		transition: clip-path 0.7s cubic-bezier(0.3, 1.35, 0.5, 1);
	}
	.ground {
		opacity: 0;
		transition: opacity 0.25s;
	}
	[data-ground='blank'] .ground {
		opacity: 1;
		background: var(--paper);
	}
	[data-ground='gold'] .ground {
		opacity: 1;
		background: repeating-conic-gradient(from 4deg at 50% 62%, var(--sun) 0 9deg, #e2a52c 9deg 18deg);
	}
	/* Every colour out of the dark, turning. */
	[data-ground='prism'] .ground {
		opacity: 1;
		background: var(--ink);
	}
	[data-ground='prism'] .ground::before {
		content: '';
		position: absolute;
		left: 50%;
		top: 32%;
		width: 260cqmax;
		aspect-ratio: 1;
		margin: -130cqmax 0 0 -130cqmax;
		background: conic-gradient(var(--ink) 9deg, #ff5d8f 0 18deg, var(--ink) 0 27deg, #ff8f3f 0 36deg, var(--ink) 0 45deg, #ffd23f 0 54deg, var(--ink) 0 63deg, #5fe08a 0 72deg, var(--ink) 0 81deg, #43c6ff 0 90deg, var(--ink) 0 99deg, #a77bff 0 108deg, var(--ink) 0 117deg, #ff5d8f 0 126deg, var(--ink) 0 135deg, #ff8f3f 0 144deg, var(--ink) 0 153deg, #ffd23f 0 162deg, var(--ink) 0 171deg, #5fe08a 0 180deg, var(--ink) 0 189deg, #43c6ff 0 198deg, var(--ink) 0 207deg, #a77bff 0 216deg, var(--ink) 0 225deg, #ff5d8f 0 234deg, var(--ink) 0 243deg, #ff8f3f 0 252deg, var(--ink) 0 261deg, #ffd23f 0 270deg, var(--ink) 0 279deg, #5fe08a 0 288deg, var(--ink) 0 297deg, #43c6ff 0 306deg, var(--ink) 0 315deg, #a77bff 0 324deg, var(--ink) 0 333deg, #ff5d8f 0 342deg, var(--ink) 0 351deg, #43c6ff 0);
		animation: wheel 40s linear infinite;
	}
	/* the middle stays dark, for the stone and the name */
	[data-ground='prism'] .ground::after {
		content: '';
		position: absolute;
		inset: 0;
		background: radial-gradient(circle at 50% 32%, #14090ff2 22cqmin, #14090f00 78cqmin);
	}
	@keyframes wheel {
		to {
			transform: rotate(360deg);
		}
	}
	[data-ground='prism'] .view {
		color: var(--paper);
		--shadow: 0.05em 0.06em 0 var(--ink);
	}
	[data-ground='prism'] :global(.letters .word > span) {
		color: hsl(calc(var(--n) * 38deg + 340deg) 100% 72%);
	}
	[data-ground='prism'] :global(.band) {
		background: linear-gradient(90deg, #ff5d8f, #ff8f3f, #ffd23f, #5fe08a, #43c6ff, #a77bff);
		color: var(--ink);
	}
	[data-ground='prism'] .bars button:not(.done, [aria-current])::before {
		background: #fff8ee55;
	}
	.dots {
		background: radial-gradient(#14090f38 1.6px, transparent 2px) 0 0 / 14px 14px;
	}
	.confetti i {
		position: absolute;
		top: -30px;
		width: 15px;
		height: 22px;
		background: var(--c);
		clip-path: polygon(0 12%, 90% 0, 100% 82%, 14% 100%);
		animation: fall var(--d) linear var(--w) infinite;
	}
	@keyframes fall {
		to {
			transform: translateY(110vh) rotate(640deg);
		}
	}

	/* The hosts: x across, y down, s how tall against the screen. One size, scaled: moving them costs no redraw. */
	.host {
		--x: 0.13;
		--y: 0.15;
		--s: 1.2;
		--full: 1.62;
		--u: min(100cqh, 57cqw);
		position: absolute;
		left: 0;
		top: 0;
		width: calc(0.75 * var(--full) * var(--u));
		transform-origin: 50% 0;
		translate: calc(var(--x) * 100cqw - 50%) calc(var(--y) * 100cqh);
		scale: calc(var(--s) / var(--full));
		transition:
			translate 0.45s cubic-bezier(0.2, 1, 0.3, 1),
			scale 0.45s cubic-bezier(0.2, 1, 0.3, 1);
		pointer-events: none;
	}
	.host.reef {
		--x: 0.86;
	}
	[data-at='cinder'] .cinder.host { --x: 0.22; --y: 0.08; --s: 1.62; }
	[data-at='cinder'] .reef.host { --x: 1.7; }
	[data-at='reef'] .cinder.host { --x: -0.7; }
	[data-at='reef'] .reef.host { --x: 0.76; --y: 0.08; --s: 1.62; }
	[data-at='cinder-won'] .cinder.host { --x: 0.21; --y: 0.09; --s: 1.6; }
	[data-at='cinder-won'] .reef.host { --x: 0.89; --y: 0.3; --s: 1; }
	[data-at='reef-won'] .cinder.host { --x: 0.11; --y: 0.3; --s: 1; }
	[data-at='reef-won'] .reef.host { --x: 0.79; --y: 0.09; --s: 1.6; }

	.view {
		container-type: size;
		position: absolute;
		top: 74px;
		bottom: 27%;
		left: 31%;
		right: 31%;
		z-index: 3;
	}
	[data-at='cinder'] .view { left: 49%; right: 3%; bottom: 25%; }
	[data-at='reef'] .view { left: 3%; right: 49%; bottom: 25%; }
	[data-at='cinder-won'] .view { left: 45%; right: 21%; }
	[data-at='reef-won'] .view { left: 21%; right: 45%; }
	.view:has(:global(.phrase)) { left: 33%; right: 33%; } /* clear of the raised hands */
	.view:has(:global(.gem)) { bottom: 38%; } /* clear of the banners */
	:is([data-ground='blank'], [data-ground='gold']) .view {
		color: var(--ink);
		--shadow: none;
	}

	.speech {
		position: absolute;
		z-index: 4;
		left: 50%;
		bottom: max(24px, env(safe-area-inset-bottom));
		width: min(540px, 44%);
		translate: -50% 0;
		rotate: -1deg;
	}
	/* A drum roll in the dark, then the curtain tears down the middle. */
	.curtain {
		position: absolute;
		inset: 0;
		z-index: 4;
		overflow: hidden;
		display: grid;
		place-items: center;
		align-content: center;
		gap: 5cqh;
		pointer-events: none;
	}
	.curtain i {
		position: absolute;
		inset: 0;
		background: radial-gradient(#fff8ee12 1.6px, transparent 2px) 0 0 / 14px 14px, var(--ink);
		clip-path: polygon(0 0, 56% 0, 51% 22%, 54% 24%, 46% 52%, 49% 54%, 42% 100%, 0 100%);
	}
	.curtain i + i {
		clip-path: polygon(55.9% 0, 100% 0, 100% 100%, 41.9% 100%, 48.9% 54%, 45.9% 52%, 53.9% 24%, 50.9% 22%);
	}
	.curtain.open i {
		translate: -62% 0;
		rotate: -5deg;
		visibility: hidden;
		transition:
			translate 0.55s cubic-bezier(0.5, 0, 0.2, 1),
			rotate 0.55s cubic-bezier(0.5, 0, 0.2, 1),
			visibility 0s 0.55s;
	}
	.curtain.open i + i {
		translate: 62% 0;
		rotate: 5deg;
	}
	.curtain p {
		position: relative;
		margin: 0;
		text-align: center;
		font: 400 min(13cqw, 17cqh) / 1.05 var(--poster);
		rotate: -3deg;
		animation: swell 1.9s ease-in both;
	}
	.curtain p.small {
		font-size: min(10cqw, 10cqh);
	}
	.curtain p span {
		animation: dot 0.45s steps(1) infinite alternate;
	}
	.curtain p span:nth-of-type(2) {
		animation-delay: 0.15s;
	}
	.curtain p span:nth-of-type(3) {
		animation-delay: 0.3s;
	}
	.boom {
		animation: boom 0.5s linear;
	}
	@keyframes swell {
		from {
			scale: 0.72;
		}
		to {
			scale: 1.12;
		}
	}
	@keyframes dot {
		to {
			opacity: 0.2;
		}
	}
	@keyframes boom {
		0% { transform: scale(1.06) translate(12px, -9px); }
		20% { transform: scale(1.05) translate(-11px, 8px); }
		40% { transform: scale(1.035) translate(8px, 6px); }
		60% { transform: scale(1.02) translate(-5px, -4px); }
		80% { transform: scale(1.01) translate(3px, 2px); }
	}
	/* It rains on the one who lost. */
	.cloud {
		position: absolute;
		left: 31%;
		top: -9%;
		width: 38%;
		overflow: visible;
		animation: hover 2.4s ease-in-out infinite alternate;
	}
	.cloud path {
		fill: var(--ink);
		stroke: var(--paper);
		stroke-width: 4;
		paint-order: stroke;
	}
	.cloud g path {
		fill: none;
		stroke: #9fd4ff;
		stroke-width: 4;
		stroke-linecap: round;
		animation: rain 0.5s linear infinite;
	}
	@keyframes hover {
		to {
			translate: 5% 0;
		}
	}
	@keyframes rain {
		from {
			opacity: 0;
			transform: translate(5px, -12px);
		}
		40% {
			opacity: 1;
		}
		to {
			opacity: 0;
			transform: translate(-9px, 28px);
		}
	}

	.say {
		/* the highlights, on paper */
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
		min-height: 86px;
		box-sizing: border-box;
		padding: 20px 22px 16px;
		background: var(--paper);
		color: var(--ink);
		font-size: clamp(17px, 1.6cqw, 23px);
		font-weight: 800;
		line-height: 1.3;
		clip-path: polygon(0 8%, 99% 0, 100% 94%, 1% 100%);
	}
	.say .cinder {
		color: #b0331f;
	}
	.say .reef {
		color: #0f5599;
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
	[data-ground='blank'] .say {
		--magma-tint: #ff9a80;
		--aqua-tint: #7cc4ff;
		--gold: var(--sun);
		--ok: #7fdc97;
		--alert: #ff9a80;
		--text: var(--paper);
		background: var(--ink);
		color: var(--paper);
	}
	.who {
		position: absolute;
		z-index: 1;
		left: 12px;
		bottom: calc(100% - 13px);
		display: flex;
		gap: 3px;
		background: var(--paper);
		box-shadow: 0 0 0 3px var(--paper);
		rotate: -2deg;
	}
	.who b {
		padding: 3px 12px 5px;
		font: 400 17px / 1.3 var(--poster);
		color: var(--paper);
	}
	.who .cinder {
		background: var(--red);
	}
	.who .reef {
		background: var(--sky);
	}
	.heard {
		position: absolute;
		width: 1px;
		height: 1px;
		margin: 0;
		overflow: hidden;
		clip-path: inset(50%);
	}
	.failed {
		position: absolute;
		bottom: calc(100% + 26px);
		left: 0;
		margin: 0;
		padding: 10px 14px;
		background: var(--ink);
		color: var(--paper);
		font-weight: 700;
	}

	.slab {
		display: grid;
		place-items: center;
		min-height: 46px;
		padding: 0 20px;
		border: 0;
		border-radius: 0;
		background: var(--ink);
		color: var(--paper);
		font: 400 16px / 1 var(--poster);
		text-decoration: none;
		cursor: pointer;
		clip-path: polygon(7px 0, 100% 0, calc(100% - 7px) 100%, 0 100%);
	}
	.slab:hover {
		background: #3a2430;
	}
	.slab.gold {
		background: var(--sun);
		color: var(--ink);
	}
	.slab.gold:hover {
		background: #ffd978;
	}
	[data-ground='gold'] .slab.gold {
		background: var(--ink);
		color: var(--paper);
	}
	.slab:focus-visible {
		outline: 3px solid var(--sun);
		outline-offset: -7px; /* the slant would cut it */
	}
	.slab.gold:focus-visible {
		outline-color: var(--ink);
	}
	.act {
		position: absolute;
		z-index: 5;
		right: max(22px, env(safe-area-inset-right));
		bottom: max(26px, env(safe-area-inset-bottom));
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.act .slab {
		min-width: 128px;
	}
	.top {
		position: absolute;
		z-index: 5;
		top: calc(24px + env(safe-area-inset-top));
		right: max(18px, env(safe-area-inset-right));
		display: flex;
		gap: 6px;
	}
	.top .slab {
		min-height: 44px;
	}
	.mute {
		padding: 0 15px;
	}
	.chip {
		position: absolute;
		z-index: 4;
		left: max(18px, env(safe-area-inset-left));
		top: calc(30px + env(safe-area-inset-top));
		padding: 5px 12px 7px;
		border: 0;
		border-radius: 0;
		background: var(--ink);
		color: var(--paper);
		font: 400 16px / 1.3 var(--poster);
		rotate: -2deg;
	}
	.bars {
		position: absolute;
		z-index: 4;
		top: env(safe-area-inset-top);
		left: 14px;
		right: 14px;
		display: flex;
		gap: 5px;
	}
	.bars button {
		display: block;
		flex: 1;
		min-height: 0;
		min-width: 0;
		height: 26px;
		padding: 10px 0 0;
		border: 0;
		background: none;
		cursor: pointer;
	}
	.bars button::before {
		content: '';
		display: block;
		height: 7px;
		background: #14090f66;
	}
	.bars .done::before {
		background: var(--paper);
	}
	.bars [aria-current]::before {
		background: var(--sun);
	}
	:is([data-ground='blank'], [data-ground='gold']) .bars .done::before {
		background: var(--ink);
	}
	:is([data-ground='blank'], [data-ground='gold']) .bars [aria-current]::before {
		background: var(--red);
	}
	.bars button:focus-visible {
		outline: 3px solid var(--sun);
	}

	/* A lesson: squared paper, the board between the hosts, the one who talks a step closer. */
	.lesson .ground {
		background: linear-gradient(#1673c42e 2px, transparent 0) 0 0 / 34px 34px, linear-gradient(90deg, #1673c42e 2px, transparent 0) 0 0 / 34px 34px, var(--paper);
	}
	.lesson .dots {
		display: none;
	}
	.lesson .host {
		--s: 1.08;
		--y: 0.24;
	}
	.lesson .host.on {
		--s: 1.26;
		--y: 0.17;
	}
	.lesson .bars button {
		height: auto;
		padding: 10px 0 4px;
		color: var(--ink);
		font: 400 13px / 1.2 var(--poster);
		text-align: left;
		white-space: normal;
	}
	.lesson .bars span {
		display: block;
		padding-top: 5px;
		opacity: 0.62;
	}
	.lesson .bars :is(button:hover, [aria-current]) span {
		opacity: 1;
	}
	.lesson .chip {
		top: calc(66px + env(safe-area-inset-top));
	}
	.lesson .top {
		top: calc(60px + env(safe-area-inset-top));
	}
	.lesson .view {
		top: 74px;
		left: 26%;
		right: 26%;
	}
	.lesson .view:has(:global(.all)) {
		left: 21%;
		right: 21%;
	}
	.back[aria-disabled='true'] {
		opacity: 0.4;
		cursor: default;
	}

	/* Upright: the big thing on top, the hosts under it, words and buttons at the bottom. */
	@container (max-aspect-ratio: 5 / 4) {
		.host {
			--x: 0.27;
			--y: 0.45;
			--s: 0.62;
			--full: 0.9;
			--u: min(160cqh, 221cqw);
		}
		.host.reef {
			--x: 0.75;
		}
		[data-at='cinder'] .cinder.host { --x: 0.5; --y: 0.44; --s: 0.9; }
		[data-at='cinder'] .reef.host { --x: 2.2; }
		[data-at='reef'] .cinder.host { --x: -1.2; }
		[data-at='reef'] .reef.host { --x: 0.5; --y: 0.44; --s: 0.9; }
		[data-at='cinder-won'] .cinder.host { --x: 0.32; --y: 0.44; --s: 0.8; }
		[data-at='cinder-won'] .reef.host { --x: 0.86; --y: 0.55; --s: 0.44; }
		[data-at='reef-won'] .cinder.host { --x: 0.14; --y: 0.55; --s: 0.44; }
		[data-at='reef-won'] .reef.host { --x: 0.66; --y: 0.44; --s: 0.8; }
		.show:has(:global(.phrase)) .host { --x: 0.2; --y: 0.48; --s: 0.55; }
		.show:has(:global(.phrase)) .host.reef { --x: 0.8; }
		.show .view {
			top: calc(80px + env(safe-area-inset-top));
			bottom: auto;
			left: 4%;
			right: 4%;
			height: 36%;
		}
		.lesson .host { --y: 0.52; --s: 0.42; }
		.lesson .host.on { --y: 0.48; --s: 0.5; }
		.lesson .bars span { display: none; }
		.lesson .chip { top: calc(30px + env(safe-area-inset-top)); }
		.lesson .top { top: calc(24px + env(safe-area-inset-top)); }
		.lesson .view:has(:global(.all)) { left: 4%; right: 4%; height: 56%; }
		.speech {
			bottom: calc(74px + env(safe-area-inset-bottom));
			width: calc(100% - 24px);
		}
		.say {
			min-height: 80px;
			padding: 18px 18px 12px;
			font-size: 18px;
		}
		.act {
			left: 12px;
			right: 12px;
			bottom: calc(14px + env(safe-area-inset-bottom));
			flex-direction: row;
		}
		.act .slab {
			flex: 1;
			min-width: 0;
			padding: 0 8px;
		}
	}
	/* A phone on its side: everything a step tighter, and the buttons side by side. */
	@container (max-height: 500px) and (min-aspect-ratio: 5 / 4) {
		.show .view {
			top: 70px; /* under Skip */
			bottom: 112px;
		}
		.lesson .bars span { display: none; }
		.lesson .chip { top: calc(30px + env(safe-area-inset-top)); }
		.lesson .top { top: calc(24px + env(safe-area-inset-top)); }
		.lesson .view { top: 30px; }
		.lesson .view:has(:global(.all)) { bottom: 96px; }
		.speech {
			left: 40%;
			bottom: max(12px, env(safe-area-inset-bottom));
		}
		.say {
			min-height: 72px;
			padding: 16px 18px 10px;
			font-size: 16px;
		}
		.act {
			flex-direction: row;
			bottom: max(14px, env(safe-area-inset-bottom));
		}
		.act.two {
			flex-direction: column; /* side by side they reach the words */
		}
		.act .slab {
			min-width: 104px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.magma,
		.ground,
		.host {
			transition: none;
		}
		[data-ground='prism'] .ground::before,
		.cloud,
		.cloud g path {
			animation: none;
		}
		.confetti {
			display: none;
		}
	}
</style>
