<script lang="ts" generics="L extends Spoken">
	// The hosts' broadcast panel (4c): a centered modal over a blurred backdrop, a header (label and
	// chips, or a badge; the part's topic; sound and Skip), progress pips per line, Cinder and Reef as
	// portrait cards (the speaker lit, the other reacting), a speech bubble typing the line with voice
	// blips and kinetic, chip-highlighted text (a duet: the sign-off in both colours), then Back / Next
	// and the caller's actions on the last line. The bubble is a button: a tap, a click, Space or Enter
	// advances (a native dialog: the game's keys ignore it). The daily report and the welcome.
	// Height from CSS dvh, never JS.
	import type { Snippet } from 'svelte';
	import type { Spoken } from './report.ts';
	import { formatLine, hostName, moodCadence, type Host, type Mood, type Token } from './report.ts';
	import type { VoiceSynth } from './voice.ts';
	import HostPortrait from './HostPortrait.svelte';
	import KineticText from './KineticText.svelte';

	let {
		lines,
		moodOf,
		voice,
		muted = $bindable(false),
		i = $bindable(0),
		dialog = $bindable(),
		format = formatLine,
		label,
		eyebrow = '',
		chips = [],
		topic,
		gold = false,
		variant = '',
		badge,
		decor,
		stage,
		center,
		between,
		below,
		actions,
		after,
		onunlock,
		onclose
	}: {
		lines: L[];
		moodOf: (line: L, host: Host) => Mood;
		voice: VoiceSynth;
		muted?: boolean;
		i?: number;
		dialog?: HTMLDialogElement;
		format?: (text: string) => Token[];
		label: string;
		eyebrow?: string;
		chips?: string[];
		topic: string;
		gold?: boolean;
		variant?: '' | 'finale' | 'grand';
		badge?: Snippet;
		decor?: Snippet;
		stage?: Snippet<[L, boolean]>;
		center?: Snippet;
		between?: Snippet;
		below?: Snippet;
		actions: Snippet<[boolean]>;
		after?: Snippet;
		onunlock?: () => void;
		onclose: () => void;
	} = $props();

	let shown = $state(0);
	const line = $derived(lines[Math.min(i, lines.length - 1)]);
	const speakerMood = $derived(moodOf(line, line.host));
	const tokens = $derived(format(line.text));
	const last = $derived(i >= lines.length - 1);
	const typing = $derived(shown < line.text.length);

	$effect(() => {
		dialog?.showModal();
		voice.unlock();
		return () => voice.close();
	});

	function unlock() {
		voice.unlock();
		onunlock?.();
	}

	function toggleMute() {
		muted = !muted;
		voice.setMuted(muted);
		if (!muted) voice.unlock();
	}

	// Typewriter reveal per line synced to Undertale/Animal Crossing voice blips; instant under reduced motion.
	$effect(() => {
		const text = line.text;
		const host = line.host;
		const duet = line.duet;
		const both = Boolean(line.both);
		const mood = moodOf(line, host);
		const total = text.length;
		if (typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
			shown = total;
			return;
		}
		shown = 0;
		let step = 0;
		const id = window.setInterval(() => {
			const cur = shown;
			const nextShown = Math.min(total, cur + 2);
			const ch = text[cur] ?? text[nextShown - 1] ?? '';
			shown = nextShown;
			step++;
			if (step % 2 === 1 && ch) {
				if (duet) voice.speakChar(cur <= duet[0].length ? 'cinder' : 'reef', mood, ch);
				else if (both) voice.speakBoth(mood, ch);
				else voice.speakChar(host, mood, ch);
			}
			if (shown >= total) window.clearInterval(id);
		}, moodCadence[mood]);
		return () => window.clearInterval(id);
	});

	function advance() {
		unlock();
		if (typing) {
			shown = line.text.length;
			return;
		}
		if (!last) i = Math.min(i + 1, lines.length - 1);
	}

	function next() {
		unlock();
		i = Math.min(i + 1, lines.length - 1);
	}

	function prev() {
		unlock();
		i = Math.max(i - 1, 0);
	}
</script>

{#snippet portrait(host: Host)}
	{@const active = Boolean(line.both) || line.host === host}
	{@const side = host === 'cinder' ? 'magma' : 'aqua'}
	<div class="host" class:on={active} data-side={side}>
		<div class="frame">
			<HostPortrait {host} mood={moodOf(line, host)} {active} speaking={active && typing} />
		</div>
		<span class="host-tag"><b>{hostName[host]}</b></span>
	</div>
{/snippet}

<dialog
	class="report"
	class:finale-mode={variant !== ''}
	class:grand-mode={variant === 'grand'}
	bind:this={dialog}
	aria-label={label}
	{onclose}
	onpointerdown={unlock}
	onkeydown={unlock}
>
	<div class="card" class:finale={variant !== ''} class:grand={variant === 'grand'} data-host={line.both ? 'both' : line.host}>
		{@render decor?.()}

		<header>
			<div class="head-left">
				{#if badge}
					{@render badge()}
				{:else}
					{#if eyebrow}<span class="label">{eyebrow}</span>{/if}
					{#each chips as chip (chip)}<span class="season-pill">{chip}</span>{/each}
				{/if}
				<span class="seg-pill" class:gold>{topic}</span>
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
					{muted ? '🔇' : '🔊'}
				</button>
				<button type="button" class="skip" onclick={() => dialog?.close()}>Skip</button>
			</div>
		</header>

		<div class="progress" role="tablist" aria-label="{label} progress">
			{#each lines as _, idx (idx)}
				<button
					type="button"
					class="pip"
					class:done={idx < i}
					class:now={idx === i}
					aria-label="Line {idx + 1} of {lines.length}"
					aria-current={idx === i ? 'step' : undefined}
					onclick={() => {
						unlock();
						i = idx;
					}}
				></button>
			{/each}
		</div>

		{#if stage}
			{@render stage(line, typing)}
		{:else}
			<div class="hosts" class:with-center={Boolean(center)}>
				{@render portrait('cinder')}
				{@render center?.()}
				{@render portrait('reef')}
			</div>
		{/if}

		{@render between?.()}

		<!-- svelte-ignore a11y_autofocus -->
		<button
			type="button"
			class="say"
			data-host={line.both ? 'both' : line.host}
			data-mood={speakerMood}
			autofocus
			disabled={last && !typing}
			onclick={advance}
		>
			<span class="pointer" aria-hidden="true"></span>
			<span class="say-head">
				{#if line.both}
					<b class="both-names"><span class="n-cinder">Cinder</span> &amp; <span class="n-reef">Reef</span></b>
				{:else}
					<b>{hostName[line.host]}</b>
				{/if}
			</span>
			{#if line.duet}
				{@const cText = line.duet[0].slice(0, shown)}
				{@const rText = shown > line.duet[0].length + 1 ? line.duet[1].slice(0, shown - line.duet[0].length - 1) : ''}
				<span class="duet-signoff say-text">
					<span class="duet-cinder"><KineticText tokens={[{ kind: 'plain', text: cText }]} shown={cText.length} mood={speakerMood} stride={2} /></span>
					{#if rText}
						<span class="duet-reef"><KineticText tokens={[{ kind: 'plain', text: rText }]} shown={rText.length} mood={speakerMood} stride={2} offset={4} /></span>
					{/if}
				</span>
			{:else}
				<span class="say-text"><KineticText {tokens} {shown} mood={speakerMood} /></span>
			{/if}
			{#if line.hint && !typing}
				<span class="say-hint">“{line.hint}”</span>
			{/if}
			{#if !last || typing}<small class="hint" aria-hidden="true">{typing ? 'Tap to finish' : 'Tap or Space ▼'}</small>{/if}
		</button>

		{@render below?.()}

		<footer>
			<span class="dots" aria-hidden="true">{i + 1} / {lines.length}</span>
			{#if i > 0}
				<button type="button" class="button nav-btn" aria-label="Previous line" onclick={prev}>‹ Back</button>
			{/if}
			{@render actions(last)}
			{#if !last}
				<button type="button" class="button nav-btn" onclick={next}>Next →</button>
			{/if}
		</footer>
		{@render after?.()}
	</div>
</dialog>

<style>
	.report {
		margin: 0;
		padding: 12px;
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
	.report[open] {
		display: grid;
		place-items: center;
	}
	.report::backdrop {
		background: rgb(6 10 14 / 0.62);
		backdrop-filter: blur(12px) saturate(0.8);
		-webkit-backdrop-filter: blur(12px) saturate(0.8);
	}

	.card {
		position: relative;
		box-sizing: border-box;
		width: min(560px, 100%);
		max-height: calc(100dvh - 24px);
		overflow-y: auto;
		padding: 18px 20px max(18px, env(safe-area-inset-bottom));
		border-radius: 20px;
		background:
			radial-gradient(ellipse 90% 45% at 50% 0%, color-mix(in srgb, var(--host-c) 14%, transparent), transparent 70%),
			var(--panel);
		border: 1px solid color-mix(in srgb, var(--host-c) 45%, var(--border-strong));
		box-shadow:
			0 28px 70px -18px rgb(0 0 0 / 0.85),
			0 0 0 1px rgb(255 255 255 / 0.04) inset;
		display: flex;
		flex-direction: column;
		gap: 14px;
		animation: pop var(--in);
		--host-c: var(--magma);
	}
	.card[data-host='reef'] {
		--host-c: var(--aqua);
	}
	.card.finale {
		width: min(760px, 100%);
		background:
			radial-gradient(ellipse 100% 55% at 50% -8%, rgb(242 184 75 / 0.26), transparent 68%),
			radial-gradient(ellipse 65% 40% at 15% 45%, rgb(255 90 54 / 0.14), transparent 72%),
			radial-gradient(ellipse 65% 40% at 85% 45%, rgb(34 199 255 / 0.14), transparent 72%),
			var(--panel);
		border: 2px solid color-mix(in srgb, var(--gold) 78%, #fff);
		box-shadow:
			0 32px 84px -16px rgb(0 0 0 / 0.92),
			0 0 48px -12px rgb(242 184 75 / 0.5),
			0 0 0 1px rgb(255 224 125 / 0.3) inset;
	}
	.card.grand {
		width: min(860px, 100%);
		background:
			radial-gradient(ellipse 110% 60% at 50% -10%, rgb(253 224 71 / 0.34), transparent 62%),
			radial-gradient(ellipse 75% 48% at 15% 40%, rgb(255 90 54 / 0.22), transparent 68%),
			radial-gradient(ellipse 75% 48% at 85% 40%, rgb(56 189 248 / 0.22), transparent 68%),
			radial-gradient(ellipse 80% 45% at 50% 105%, rgb(168 85 247 / 0.24), transparent 70%),
			linear-gradient(180deg, #161426 0%, #0e131d 100%);
		border: 2.5px solid #fde047;
		box-shadow:
			0 38px 100px -12px rgb(0 0 0 / 0.96),
			0 0 68px -10px rgb(253 224 71 / 0.62),
			0 0 0 4px rgb(242 184 75 / 0.18),
			0 0 0 1px rgb(255 245 190 / 0.48) inset;
	}
	.report.finale-mode::backdrop {
		background: radial-gradient(circle at 50% 35%, rgb(38 28 10 / 0.72), rgb(6 10 14 / 0.82));
		backdrop-filter: blur(14px) saturate(1.1);
		-webkit-backdrop-filter: blur(14px) saturate(1.1);
	}
	.report.grand-mode::backdrop {
		background:
			radial-gradient(circle at 50% 25%, rgb(92 58 14 / 0.72), rgb(18 10 34 / 0.84) 55%, rgb(5 7 12 / 0.92));
		backdrop-filter: blur(18px) saturate(1.3);
		-webkit-backdrop-filter: blur(18px) saturate(1.3);
	}
	.card > :not(.confetti) {
		position: relative;
		z-index: 1;
	}
	@keyframes pop {
		from {
			opacity: 0;
			transform: translateY(10px) scale(0.97);
		}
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
		gap: 8px;
		flex-wrap: wrap;
	}
	/* Sound and Skip stay side by side, top right, when the chips wrap. */
	.head-actions {
		flex-wrap: nowrap;
		align-self: flex-start;
	}
	.icon-btn {
		min-width: 36px;
		min-height: 36px;
		padding: 0 8px;
		border-radius: 999px;
		border: 1px solid var(--border-strong);
		background: var(--sunk);
		color: var(--text-2);
		font-size: 0.92rem;
		display: grid;
		place-items: center;
		cursor: pointer;
	}
	.icon-btn[aria-pressed='true'] {
		opacity: 0.65;
	}

	.season-pill {
		padding: 2px 8px;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.7rem;
		font-weight: 700;
		letter-spacing: 0.04em;
		background: color-mix(in srgb, var(--gold) 14%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--gold) 45%, var(--border));
		color: var(--gold);
	}
	.hosts.with-center {
		grid-template-columns: minmax(0, 1fr) minmax(130px, 168px) minmax(0, 1fr);
		align-items: center;
	}
	.seg-pill {
		padding: 2px 9px;
		border-radius: 999px;
		font-size: 0.72rem;
		font-weight: 700;
		letter-spacing: 0.02em;
		background: var(--sunk);
		border: 1px solid var(--border-strong);
		color: var(--text-2);
	}
	.seg-pill.gold {
		color: var(--gold);
		border-color: color-mix(in srgb, var(--gold) 45%, var(--border));
		background: color-mix(in srgb, var(--gold) 12%, var(--sunk));
	}
	.skip {
		min-height: 36px;
		padding: 0 13px;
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
	.pip {
		flex: 1;
		height: 5px;
		min-height: 0;
		padding: 0;
		border: 0;
		border-radius: 999px;
		background: var(--border);
		cursor: pointer;
		transition: background 150ms ease;
	}
	.pip.done {
		background: color-mix(in srgb, var(--host-c) 55%, var(--border));
	}
	.pip.now {
		background: var(--host-c);
	}

	.hosts {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 12px;
		padding: 4px 0 0;
	}
	.host {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 6px;
		opacity: 0.52;
		transform: translateY(5px) scale(0.94);
		transition: opacity 220ms ease, transform 240ms cubic-bezier(0.22, 1, 0.36, 1);
	}
	.host.on {
		opacity: 1;
		transform: translateY(0) scale(1.03);
	}
	.frame {
		width: clamp(104px, 28vw, 146px);
		aspect-ratio: 1;
		border-radius: 20px;
		padding: 6px;
		box-sizing: border-box;
		background:
			radial-gradient(circle at 50% 60%, color-mix(in srgb, var(--accent) 22%, transparent), transparent 72%),
			var(--sunk);
		border: 1.5px solid var(--border);
		display: grid;
		place-items: center;
		transition: border-color var(--in), box-shadow var(--in);
	}
	.host.on .frame {
		border-color: color-mix(in srgb, var(--accent) 85%, #ffffff);
		box-shadow:
			4px 5px 0 color-mix(in srgb, var(--accent) 45%, #0c0d12),
			0 12px 28px -12px color-mix(in srgb, var(--accent) 65%, transparent);
		transform: rotate(-1.5deg);
	}
	.host[data-side='aqua'].on .frame {
		transform: rotate(1.5deg);
	}
	.host-tag {
		display: inline-flex;
		align-items: baseline;
		gap: 5px;
		padding: 2px 9px;
		border-radius: 999px;
		background: var(--panel);
		border: 1px solid var(--border-strong);
		font-size: 0.8rem;
		color: var(--muted);
	}
	.host.on .host-tag b {
		color: var(--accent-tint);
	}

	.say {
		position: relative;
		width: 100%;
		min-height: 112px;
		margin-top: 4px;
		padding: 14px 16px 26px;
		border-radius: 14px;
		border: 1.5px solid color-mix(in srgb, var(--host-c) 75%, var(--border));
		background: var(--sunk);
		color: var(--text);
		text-align: left;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		justify-content: flex-start;
		gap: 6px;
		font-size: 1.02rem;
		line-height: 1.55;
		cursor: pointer;
	}
	.pointer {
		position: absolute;
		top: -8px;
		left: 25%;
		width: 14px;
		height: 14px;
		background: var(--sunk);
		border-top: 1.5px solid color-mix(in srgb, var(--host-c) 75%, var(--border));
		border-left: 1.5px solid color-mix(in srgb, var(--host-c) 75%, var(--border));
		transform: translateX(-50%) rotate(45deg);
		transition: left 240ms cubic-bezier(0.22, 1, 0.36, 1), border-color var(--in);
	}
	.say[data-host='reef'] .pointer {
		left: 75%;
	}
	.say[data-host='both'] {
		border-color: color-mix(in srgb, var(--gold) 75%, var(--border));
		background:
			linear-gradient(135deg, rgb(255 90 54 / 0.12), transparent 45%, rgb(34 199 255 / 0.12)),
			var(--sunk);
		box-shadow: 0 0 24px -8px rgb(242 184 75 / 0.45);
	}
	.say[data-host='both'] .pointer {
		left: 50%;
		border-top-color: color-mix(in srgb, var(--gold) 75%, var(--border));
		border-left-color: color-mix(in srgb, var(--gold) 75%, var(--border));
	}
	.say:disabled {
		cursor: default;
		opacity: 1;
	}
	.say-head {
		display: inline-flex;
		align-items: center;
		gap: 8px;
	}
	.say-head b {
		font-family: var(--font-label);
		font-size: 0.76rem;
		color: var(--magma-tint);
	}
	.say[data-host='reef'] .say-head b {
		color: var(--aqua-tint);
	}
	.say-head b.both-names {
		color: var(--gold);
	}
	.say-head b.both-names .n-cinder {
		color: var(--magma-tint);
	}
	.say-head b.both-names .n-reef {
		color: var(--aqua-tint);
	}
	.say-text {
		color: var(--text-2);
	}
	.duet-signoff {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		justify-content: center;
		gap: 0.25rem 0.65rem;
		width: 100%;
		padding: 6px 4px 2px;
		font-family: var(--font-label);
		font-size: clamp(1.18rem, 3vw, 1.48rem);
		font-weight: 900;
		letter-spacing: 0.02em;
		line-height: 1.3;
		text-align: center;
	}
	.duet-cinder {
		color: var(--magma-tint);
		text-shadow: 0 2px 14px rgb(255 90 54 / 0.45);
	}
	.duet-reef {
		color: var(--aqua-tint);
		text-shadow: 0 2px 14px rgb(34 199 255 / 0.45);
	}
	.say[data-host='both'] .say-head {
		align-self: center;
	}
	.say-hint {
		display: block;
		margin-top: 6px;
		font-style: italic;
		font-size: 0.96rem;
		line-height: 1.45;
		color: #fde68a;
		text-shadow: 0 0 18px rgb(242 184 75 / 0.25);
		animation: hint-reveal 320ms cubic-bezier(0.22, 1, 0.36, 1) both;
	}
	@keyframes hint-reveal {
		from {
			opacity: 0;
			transform: translateY(4px);
		}
		to {
			opacity: 1;
			transform: translateY(0);
		}
	}
	.hint {
		position: absolute;
		right: 14px;
		bottom: 8px;
		font-size: 0.72rem;
		color: var(--muted);
		animation: nudge 900ms ease-in-out infinite alternate;
	}
	@keyframes nudge {
		to {
			transform: translateY(2px);
		}
	}

	footer {
		justify-content: flex-end;
		flex-wrap: wrap;
		min-height: 44px;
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
			padding: 14px 14px max(14px, env(safe-area-inset-bottom));
			border-radius: 16px;
			gap: 12px;
		}
		.hosts.with-center {
			grid-template-columns: 1fr 1fr;
		}
		.say {
			min-height: 98px;
			font-size: 0.96rem;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.card,
		.hint {
			animation: none;
		}
	}
</style>
