<script lang="ts">
	// The hosts' scenes (2026-12-15-welcome-design.md): Cinder and Reef stand either side of the stage,
	// the line typed out in an Emerald window under them with their voice blips. The welcome ends on
	// the tour question (tour, or skip: on to the season), the season briefing on Let's play; Skip and
	// Esc end it (done). A native dialog: the game's keys ignore it;
	// a tap, a click, Space or Enter on the window advances. Height from CSS dvh, never JS.
	import type { Side } from './api.ts';
	import { frameURL } from './api.ts';
	import { hostName, type Host } from './report.ts';
	import { loadPrefs } from './prefs.ts';
	import { VoiceSynth } from './voice.ts';
	import { typewriter } from './typing.svelte.ts';
	import type { Line } from './welcome.ts';
	import HostFullBody from './HostFullBody.svelte';
	import KineticText from './KineticText.svelte';

	type Season = { n: number; left: string; share: { magma: number; aqua: number }; held: Record<Side, number> };
	let {
		lines,
		side,
		ask = false,
		season = null,
		onend
	}: { lines: Line[]; side: Side; ask?: boolean; season?: Season | null; onend: (answer: 'tour' | 'skip' | 'done') => void } = $props();

	let i = $state(0);
	let dialog: HTMLDialogElement | undefined = $state();
	const prefs = loadPrefs();
	let muted = $state(prefs.muted);
	const voice = new VoiceSynth(prefs.muted, prefs.volume);

	const line = $derived(lines[Math.min(i, lines.length - 1)]);
	const last = $derived(i >= lines.length - 1);
	const t = typewriter(voice, () => line);
	const on = (h: Host) => Boolean(line.both) || line.host === h;
	const words = (s: string) => s.slice(0, t.shown);
	let answer: 'tour' | 'skip' | 'done' = 'done'; // Esc and Skip end it

	$effect(() => {
		dialog?.showModal();
		voice.unlock();
		return () => voice.close();
	});

	function advance() {
		voice.unlock();
		if (t.typing) t.finish();
		else if (!last) i++;
	}
	function end(a: typeof answer) {
		answer = a;
		dialog?.close();
	}
	function toggleMute() {
		muted = !muted;
		voice.setMuted(muted);
		if (!muted) voice.unlock();
	}
	// Whatever ends the scene gets the focus: a button that goes away drops it to the page, where the
	// game's keys listen.
	const focus = (el: HTMLElement) => el.focus();
</script>

<!-- The speaker talks (mouth, bounce) while the line types; the other host reacts to it with a face
     and a one-off move (keyed by the line, so each line gets its own reaction). -->
{#snippet figure(host: Host, s: Side)}
	{@const mood = on(host) ? line.mood : (line.react ?? 'happy')}
	<div class="figure" class:on={on(host)} data-side={s}>
		{#key i}
			<div class="react" data-react={on(host) ? null : mood}>
				<HostFullBody {host} {mood} active={on(host)} speaking={on(host) && t.typing} />
			</div>
		{/key}
	</div>
{/snippet}

<dialog
	class="scene"
	bind:this={dialog}
	aria-label={ask ? 'Welcome to PPPPv3' : 'Your first season'}
	onclose={() => onend(answer)}
	onpointerdown={() => voice.unlock()}
>
	<div class="stage" data-side={side}>
		<div class="tools">
			<button type="button" class="tool" aria-pressed={muted} onclick={toggleMute}>{muted ? 'Sound off' : 'Sound on'}</button>
			<button type="button" class="tool" onclick={() => end('done')}>Skip</button>
		</div>

		{@render figure('cinder', 'magma')}
		<div class="panel" aria-hidden={line.panel === 'hello'}>
			{#if line.panel === 'season' && season}
				<b class="sn">Season {season.n}</b>
				<span class="left">{season.left}</span>
				<div class="bar" role="img" aria-label="Map share: Magma {season.share.magma}%, Aqua {season.share.aqua}%">
					<i class="m" style:width="{season.share.magma}%"></i>
					<i class="a" style:width="{season.share.aqua}%"></i>
				</div>
				<div class="held">
					<span data-side="magma">Magma {season.share.magma}% · {season.held.magma} zone{season.held.magma === 1 ? '' : 's'}</span>
					<span data-side="aqua">{season.held.aqua} zone{season.held.aqua === 1 ? '' : 's'} · {season.share.aqua}% Aqua</span>
				</div>
			{:else}
				<span class="wordmark">PPPP<span class="v">v</span><span class="three">3</span></span>
				<span class="emb" data-side={side} style:--s="96px"></span>
			{/if}
		</div>
		{@render figure('reef', 'aqua')}

		<div class="window" data-host={line.both ? 'both' : line.host} style:--frame-default="url('{frameURL(1)}')">
			<!-- svelte-ignore a11y_autofocus -->
			<button type="button" class="say" autofocus disabled={last && !t.typing} onclick={advance}>
				<span class="who">
					{#if line.both}<b class="cinder">Cinder</b> and <b class="reef">Reef</b>{:else}<b class={line.host}>{hostName[line.host]}</b>{/if}
				</span>
				<span class="text" aria-live="polite"><KineticText text={words(line.text)} mood={line.both ? 'hyped' : line.mood} /></span>
				{#if !last && !t.typing}<span class="more" aria-hidden="true">▼</span>{/if}
			</button>
			{#if last && !t.typing}
				<div class="choices">
					{#if ask}
						<button type="button" class="choice go" onclick={() => end('tour')} {@attach focus}><span aria-hidden="true">▶</span> Show me around</button>
						<button type="button" class="choice" onclick={() => end('skip')}><span aria-hidden="true">▶</span> Skip the tour</button>
					{:else}
						<button type="button" class="choice go" onclick={() => end('done')} {@attach focus}><span aria-hidden="true">▶</span> Let's play</button>
					{/if}
				</div>
			{/if}
		</div>
		<span class="count" aria-hidden="true">{i + 1} / {lines.length}</span>
	</div>
</dialog>

<style>
	.scene {
		margin: 0;
		padding: 16px;
		box-sizing: border-box;
		width: 100vw;
		max-width: none;
		height: 100svh;
		height: 100dvh;
		max-height: none;
		border: 0;
		background: transparent;
		color: var(--text);
	}
	.scene[open] {
		display: grid;
		place-items: center;
	}
	/* The sign-in's split: Magma's warmth from the left, Aqua's from the right. */
	.scene::backdrop {
		background:
			linear-gradient(90deg, rgb(232 93 63 / 0.22), transparent 38%, transparent 62%, rgb(56 182 255 / 0.22)),
			rgb(8 9 15 / 0.82);
		backdrop-filter: blur(10px);
		-webkit-backdrop-filter: blur(10px);
	}
	.stage {
		position: relative;
		width: min(880px, 100%);
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(0, 1.15fr) minmax(0, 1fr);
		align-items: end;
		gap: 8px 20px;
		animation: rise var(--out) both;
	}
	@keyframes rise {
		from {
			opacity: 0;
			transform: translateY(14px);
		}
	}
	.tools {
		grid-column: 1 / -1;
		display: flex;
		justify-content: flex-end;
		gap: 6px;
	}
	.tool {
		min-height: 36px;
		padding: 0 12px;
		border: 1px solid var(--border);
		border-radius: 999px;
		background: rgb(255 255 255 / 0.04);
		color: var(--text-2);
		font-size: 13px;
		cursor: pointer;
	}
	.tool:hover {
		color: var(--text);
		border-color: var(--border-strong);
	}
	.tool[aria-pressed='true'] {
		color: var(--muted);
	}

	.figure {
		max-width: 230px;
		justify-self: center;
		width: 100%;
		opacity: 0.78;
		filter: saturate(0.8);
		transform: scale(0.94);
		transform-origin: 50% 100%;
		transition:
			opacity var(--out),
			filter var(--out),
			transform var(--in);
	}
	.figure.on {
		opacity: 1;
		filter: none;
		transform: none;
	}
	.react {
		transform-origin: 50% 100%;
	}
	.react[data-react='smug'] {
		animation: lean 700ms cubic-bezier(0.34, 1.56, 0.64, 1) both;
	}
	.react[data-react='salty'] {
		animation: huff 420ms ease-in-out 120ms 2;
	}
	.react[data-react='shocked'] {
		animation: startle 520ms cubic-bezier(0.22, 1, 0.36, 1) both;
	}
	.react[data-react='happy'] {
		animation: nod 600ms ease-in-out 200ms;
	}
	.react[data-react='hyped'] {
		animation: hop 380ms cubic-bezier(0.34, 1.56, 0.64, 1) 2 alternate;
	}
	.figure[data-side='magma'] .react {
		--toward: 1;
	}
	.figure[data-side='aqua'] .react {
		--toward: -1;
	}
	@keyframes lean {
		to {
			transform: rotate(calc(var(--toward) * -4deg)) translateX(calc(var(--toward) * -4px));
		}
	}
	@keyframes huff {
		25% {
			transform: translateX(-3px);
		}
		75% {
			transform: translateX(3px);
		}
	}
	@keyframes startle {
		30% {
			transform: translateY(-14px) scale(1.04, 0.97);
		}
		to {
			transform: translateX(calc(var(--toward) * -6px));
		}
	}
	@keyframes nod {
		40% {
			transform: rotate(calc(var(--toward) * 2deg)) translateY(2px);
		}
	}
	@keyframes hop {
		to {
			transform: translateY(-8px);
		}
	}

	.panel {
		align-self: center;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 12px;
		text-align: center;
	}
	.panel .wordmark {
		font-size: 40px;
		line-height: 1;
	}
	.sn {
		font-family: var(--font-pixel);
		font-weight: 400;
		font-size: 34px;
		line-height: 1;
	}
	.left {
		font-family: var(--font-label);
		font-size: 13px;
		color: var(--text-2);
	}
	.bar {
		position: relative;
		width: 100%;
		height: 12px;
		border-radius: 999px;
		background: #23263d;
		overflow: hidden;
	}
	.bar i {
		position: absolute;
		top: 0;
		bottom: 0;
	}
	.bar .m {
		left: 0;
		background: var(--magma);
	}
	.bar .a {
		right: 0;
		background: var(--aqua);
	}
	.held {
		width: 100%;
		display: flex;
		justify-content: space-between;
		gap: 8px;
		font-family: var(--font-label);
		font-size: 11px;
	}
	.held [data-side='magma'] {
		color: var(--magma-tint);
	}
	.held [data-side='aqua'] {
		color: var(--aqua-tint);
	}

	/* The Emerald window: the frame picked in Settings, else the cartridge's first; without either a
	   plain thick border. Paper inside, dark ink. */
	.window {
		grid-column: 1 / -1;
		position: relative;
		border: 24px solid #b5ae9d;
		border-image: var(--frame, var(--frame-default)) 8 fill / 24px round;
		background: #f8f8f4;
		color: #22262b;
		image-rendering: pixelated;
	}
	.say {
		width: 100%;
		min-height: 104px;
		padding: 2px 6px 6px;
		border: 0;
		background: transparent;
		color: inherit;
		text-align: left;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		justify-content: flex-start;
		gap: 6px;
		font: inherit;
		font-size: 18px;
		line-height: 1.5;
		cursor: pointer;
		image-rendering: auto;
	}
	.say:hover {
		background: transparent;
	}
	.say:disabled {
		cursor: default;
		opacity: 1;
	}
	.say:focus-visible {
		outline: 2px solid #22262b;
		outline-offset: 2px;
	}
	.who {
		font-family: var(--font-label);
		font-size: 13px;
		color: #5e656d;
	}
	.who .cinder {
		color: #b8361d;
	}
	.who .reef {
		color: #12709f;
	}
	.text {
		min-height: 3em;
	}
	.more {
		position: absolute;
		right: 8px;
		bottom: 2px;
		font-size: 12px;
		color: #22262b;
		animation: nudge 0.9s steps(2) infinite;
	}
	@keyframes nudge {
		50% {
			transform: translateY(3px);
		}
	}
	.choices {
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: 4px 8px;
		padding: 0 2px 2px;
	}
	.choice {
		min-height: 44px;
		padding: 0 14px 0 10px;
		border: 0;
		border-radius: 4px;
		background: transparent;
		color: #22262b;
		font: inherit;
		font-size: 16px;
		font-weight: 600;
		cursor: pointer;
	}
	.choice span {
		visibility: hidden;
		font-size: 12px;
	}
	.choice:is(:hover, :focus-visible) {
		background: #f8e8a8;
		outline: none;
	}
	.choice.go {
		background: #22262b;
		color: #f8f8f4;
	}
	.choice.go:is(:hover, :focus-visible) {
		background: #3a4047;
		outline: 2px solid #f8e8a8;
		outline-offset: -4px;
	}
	.choice:is(:hover, :focus-visible) span {
		visibility: visible;
	}
	.count {
		grid-column: 1 / -1;
		justify-self: center;
		font-family: var(--font-label);
		font-size: 11px;
		color: var(--muted);
	}

	@media (max-width: 767px) {
		.scene {
			padding: 10px 10px max(10px, env(safe-area-inset-bottom));
		}
		.scene[open] {
			place-items: end center;
		}
		.tools {
			position: fixed;
			top: max(10px, env(safe-area-inset-top));
			right: 10px;
		}
		.stage {
			grid-template-columns: 1fr 1fr;
			gap: 6px 10px;
		}
		.panel {
			grid-column: 1 / -1;
			grid-row: 2;
			gap: 8px;
			padding: 4px 8px;
		}
		.figure {
			max-width: 150px;
		}
		.panel .wordmark {
			font-size: 28px;
		}
		.panel .emb {
			display: none;
		}
		.sn {
			font-size: 26px;
		}
		.window {
			border-width: 16px;
			border-image-width: 16px;
		}
		.say {
			min-height: 120px;
			font-size: 16px;
			padding: 0 2px 4px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.stage,
		.more {
			animation: none;
		}
		.figure {
			transition: opacity var(--out);
			transform: none;
		}
		.react {
			animation: none !important;
		}
	}
</style>
