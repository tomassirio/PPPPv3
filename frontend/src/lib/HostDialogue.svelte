<script lang="ts" generics="L extends Spoken">
	// The hosts' broadcast panel: a centered studio modal over a blurred backdrop, live ON-AIR
	// header, progress pips, animated walk-in stage for Cinder and Reef with shifting studio
	// spotlights and live audio equalizers, natural-rhythm typewriter with excited catchphrase
	// voices, and crisp Back / Next navigation.
	import type { Snippet } from 'svelte';
	import type { Side } from './api.ts';
	import type { Spoken } from './report.ts';
	import { formatLine, hostName, type Host, type Mood, type Token } from './report.ts';
	import type { VoiceSynth } from './voice.ts';
	import { typewriter } from './typing.svelte.ts';
	import HostPortrait from './HostPortrait.svelte';
	import KineticText from './KineticText.svelte';

	let {
		lines,
		side,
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
		side?: Side;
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

	const line = $derived(lines[Math.min(i, lines.length - 1)]);
	const speakerMood = $derived(moodOf(line, line.host));
	const tokens = $derived(format(line.text));
	const last = $derived(i >= lines.length - 1);
	const isDuet = $derived(Boolean(line.duet));
	const userSide: Side = $derived(side ?? (lines[0]?.host === 'reef' ? 'aqua' : 'magma'));

	const t = typewriter(
		() => voice,
		() => ({
			text: line.text,
			host: line.host,
			mood: speakerMood,
			both: line.both,
			duet: line.duet
		})
	);
	const shown = $derived(t.shown);
	const typing = $derived(t.typing);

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

	function advance() {
		unlock();
		if (typing) {
			t.finish();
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
	{@const isSpeaking = active && typing}
	<div class="host" class:on={active} class:duet-on={isDuet} data-side={side}>
		<div class="frame">
			<HostPortrait {host} mood={moodOf(line, host)} {active} speaking={isSpeaking} />
		</div>
		<div class="nameplate">
			<span class="host-tag">
				<b>{hostName[host]}</b>
				{#if isSpeaking}
					<span class="eq" aria-hidden="true"><i></i><i></i><i></i></span>
				{/if}
			</span>
			<span class="host-role">{host === 'cinder' ? 'Team Magma' : 'Team Aqua'}</span>
		</div>
	</div>
{/snippet}

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog
	class="report"
	class:finale-mode={variant !== ''}
	class:grand-mode={variant === 'grand'}
	bind:this={dialog}
	aria-label={label}
	{onclose}
	onclick={(e) => e.target === dialog && dialog.close()}
	onpointerdown={unlock}
	onkeydown={unlock}
>
	<div
		class="card"
		class:finale={variant !== ''}
		class:grand={variant === 'grand'}
		class:duet-card={isDuet}
		data-host={line.both ? 'both' : line.host}
		data-side={userSide}
	>
		<span class="top-bar" aria-hidden="true"></span>
		{@render decor?.()}

		<header>
			<div class="head-left">
				{#if badge}
					{@render badge()}
				{:else}
					{#if eyebrow}
						<span class="on-air">
							<span class="air-dot" aria-hidden="true"></span>
							<span class="label">{eyebrow}</span>
						</span>
					{/if}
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
					{#if muted}
						<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
							<path d="M11 5L6 9H2v6h4l5 4V5z" />
							<line x1="23" y1="9" x2="17" y2="15" />
							<line x1="17" y1="9" x2="23" y2="15" />
						</svg>
					{:else}
						<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
							<path d="M11 5L6 9H2v6h4l5 4V5z" />
							<path d="M15.54 8.46a5 5 0 0 1 0 7.07" />
							<path d="M19.07 4.93a10 10 0 0 1 0 14.14" />
						</svg>
					{/if}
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

		<div class="body">
			{#if stage}
				{@render stage(line, typing)}
			{:else}
				<div class="hosts" class:with-center={Boolean(center)} class:duet-stage={isDuet} data-speaker={line.both ? 'both' : line.host}>
					<div class="stage-beam" aria-hidden="true"></div>
					{@render portrait('cinder')}
					{@render center?.()}
					{@render portrait('reef')}
				</div>
			{/if}

			<div class="speech-col">
				{@render between?.()}

				<!-- svelte-ignore a11y_autofocus -->
				<button
					type="button"
					class="say"
					class:duet-say={isDuet}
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
							{#if isDuet}<span class="catch-badge">★ Sign-Off</span>{/if}
						{:else}
							<b>{hostName[line.host]}</b>
						{/if}
					</span>
					{#if line.duet}
						{@const cText = line.duet[0].slice(0, shown)}
						{@const rText = shown > line.duet[0].length + 1 ? line.duet[1].slice(0, shown - line.duet[0].length - 1) : ''}
						<span class="duet-signoff say-text">
							<span class="duet-cinder"><KineticText tokens={[{ kind: 'plain', text: cText }]} shown={cText.length} mood="hyped" stride={2} duet /></span>
							{#if rText}
								<span class="duet-reef"><KineticText tokens={[{ kind: 'plain', text: rText }]} shown={rText.length} mood="hyped" stride={2} offset={4} duet /></span>
							{/if}
						</span>
					{:else}
						<span class="say-text"><KineticText {tokens} {shown} mood={speakerMood} {typing} /></span>
					{/if}
					{#if line.hint && !typing}
						<span class="say-hint">“{line.hint}”</span>
					{/if}
					{#if !last || typing}<small class="hint" aria-hidden="true">{typing ? 'Tap to finish' : 'Tap'}<span class="kb">{typing ? '' : ' or Space'}</span>{typing ? '' : ' ▼'}</small>{/if}
				</button>

				{@render below?.()}
			</div>
		</div>

		<footer>
			<span class="dots" aria-hidden="true">{i + 1} / {lines.length}</span>
			{#if i > 0}
				<button type="button" class="button nav-btn nav-back" aria-label="Previous line" onclick={prev}>‹ Back</button>
			{/if}
			{@render actions(last)}
			{#if !last}
				<button type="button" class="button nav-btn nav-next" onclick={next}>Next →</button>
			{/if}
		</footer>
		{@render after?.()}
	</div>
</dialog>

<style>
	.report {
		margin: 0;
		padding: max(12px, env(safe-area-inset-top)) max(12px, env(safe-area-inset-right)) max(12px, env(safe-area-inset-bottom)) max(12px, env(safe-area-inset-left));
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
		background: rgb(5 9 14 / 0.68);
		backdrop-filter: blur(14px) saturate(0.85);
		-webkit-backdrop-filter: blur(14px) saturate(0.85);
		animation: backdrop-in 260ms ease-out both;
	}
	@keyframes backdrop-in {
		from {
			opacity: 0;
		}
		to {
			opacity: 1;
		}
	}

	.card {
		position: relative;
		box-sizing: border-box;
		width: min(588px, 100%);
		max-height: calc(100dvh - 24px);
		overflow-y: auto;
		overflow-x: hidden;
		padding: 18px 22px max(18px, env(safe-area-inset-bottom));
		border-radius: 22px;
		background:
			radial-gradient(ellipse 95% 50% at 50% -4%, color-mix(in srgb, var(--host-c) 17%, transparent), transparent 70%),
			linear-gradient(180deg, color-mix(in srgb, var(--panel) 96%, #162233) 0%, var(--panel) 100%);
		border: 1px solid color-mix(in srgb, var(--host-c) 48%, var(--border-strong));
		box-shadow:
			0 32px 78px -18px rgb(0 0 0 / 0.88),
			0 0 0 1px rgb(255 255 255 / 0.05) inset;
		display: flex;
		flex-direction: column;
		gap: 13px;
		animation: card-enter 380ms cubic-bezier(0.22, 1, 0.36, 1) both;
		transition: border-color 260ms ease, box-shadow 260ms ease;
		--host-c: var(--magma);
	}
	.card[data-host='reef'] {
		--host-c: var(--aqua);
	}
	.card.duet-card {
		border-color: color-mix(in srgb, var(--gold) 78%, var(--border-strong));
		box-shadow:
			0 32px 84px -16px rgb(0 0 0 / 0.9),
			0 0 42px -12px rgb(242 184 75 / 0.45),
			0 0 0 1px rgb(255 232 150 / 0.18) inset;
	}
	.top-bar {
		position: absolute;
		top: 0;
		left: 0;
		right: 0;
		height: 3px;
		background: linear-gradient(90deg, transparent, var(--host-c) 25%, color-mix(in srgb, var(--host-c) 70%, #fff) 50%, var(--host-c) 75%, transparent);
		opacity: 0.9;
		pointer-events: none;
		z-index: 2;
	}
	.card.duet-card .top-bar {
		height: 4px;
		background: linear-gradient(90deg, var(--magma), var(--gold) 50%, var(--aqua));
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
	.body,
	.speech-col {
		display: contents;
	}
	.card > :not(.confetti):not(.top-bar) {
		position: relative;
		z-index: 1;
		flex-shrink: 0;
	}
	@keyframes card-enter {
		from {
			opacity: 0;
			transform: translateY(18px) scale(0.95);
		}
		to {
			opacity: 1;
			transform: translateY(0) scale(1);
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
	.head-actions {
		flex-wrap: nowrap;
		align-self: flex-start;
	}
	.on-air {
		display: inline-flex;
		align-items: center;
		gap: 6px;
	}
	.air-dot {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--host-c);
		box-shadow: 0 0 8px var(--host-c);
		animation: air-pulse 1.5s ease-in-out infinite;
	}
	@keyframes air-pulse {
		0%,
		100% {
			opacity: 0.55;
			transform: scale(0.85);
		}
		50% {
			opacity: 1;
			transform: scale(1.18);
		}
	}
	.icon-btn {
		min-width: 36px;
		min-height: 36px;
		padding: 0 8px;
		border-radius: 999px;
		border: 1px solid var(--border-strong);
		background: var(--sunk);
		color: var(--text-2);
		display: grid;
		place-items: center;
		cursor: pointer;
		transition: color 150ms ease, border-color 150ms ease, background 150ms ease;
	}
	.icon-btn:hover {
		color: var(--text);
		border-color: color-mix(in srgb, var(--host-c) 55%, var(--border-strong));
	}
	.icon-btn[aria-pressed='true'] {
		opacity: 0.62;
	}

	.season-pill {
		padding: 2px 9px;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.7rem;
		font-weight: 700;
		letter-spacing: 0.04em;
		background: color-mix(in srgb, var(--gold) 14%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--gold) 45%, var(--border));
		color: var(--gold);
	}
	.seg-pill {
		padding: 2px 10px;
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
		cursor: pointer;
		transition: color 150ms ease, border-color 150ms ease;
	}
	.skip:hover {
		color: var(--text);
		border-color: var(--border-strong);
	}

	.progress {
		display: flex;
		gap: 5px;
	}
	.pip {
		position: relative;
		flex: 1;
		height: 5px;
		min-height: 0;
		padding: 0;
		border: 0;
		border-radius: 999px;
		background-color: var(--border);
		cursor: pointer;
		transition: background-color 180ms ease, transform 180ms ease;
	}
	.pip::after {
		content: '';
		position: absolute;
		inset: -14px 0;
	}
	@media (pointer: coarse) {
		.icon-btn {
			min-width: 44px;
			min-height: 44px;
		}
		.skip {
			min-height: 44px;
			padding: 0 15px;
		}
		.kb {
			display: none;
		}
	}
	.pip:hover {
		transform: scaleY(1.35);
	}
	.pip.done {
		background-color: color-mix(in srgb, var(--host-c) 55%, var(--border));
	}
	.pip.now {
		background-color: var(--host-c);
		box-shadow: 0 0 10px -1px color-mix(in srgb, var(--host-c) 75%, transparent);
	}

	/* Studio stage with shifting speaker spotlight & staggered host walk-in */
	.hosts {
		position: relative;
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 14px;
		padding: 12px 10px 8px;
		border-radius: 18px;
		background:
			radial-gradient(ellipse 80% 70% at 50% 100%, rgb(255 255 255 / 0.03), transparent 72%),
			color-mix(in srgb, var(--sunk) 78%, #070b12);
		border: 1px solid rgb(255 255 255 / 0.05);
		overflow: hidden;
	}
	.hosts.with-center {
		grid-template-columns: minmax(0, 1fr) minmax(130px, 168px) minmax(0, 1fr);
		align-items: center;
	}
	.stage-beam {
		position: absolute;
		inset: -20% 0 0;
		pointer-events: none;
		background: radial-gradient(ellipse 42% 85% at 25% 20%, rgb(255 90 54 / 0.22), transparent 72%);
		transition: opacity 280ms ease, transform 360ms cubic-bezier(0.22, 1, 0.36, 1);
	}
	.hosts[data-speaker='reef'] .stage-beam {
		background: radial-gradient(ellipse 42% 85% at 75% 20%, rgb(34 199 255 / 0.24), transparent 72%);
	}
	.hosts.duet-stage .stage-beam {
		background:
			radial-gradient(ellipse 48% 85% at 24% 25%, rgb(255 90 54 / 0.28), transparent 70%),
			radial-gradient(ellipse 48% 85% at 76% 25%, rgb(34 199 255 / 0.28), transparent 70%),
			radial-gradient(ellipse 50% 60% at 50% 50%, rgb(242 184 75 / 0.22), transparent 70%);
	}

	.host {
		position: relative;
		z-index: 1;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 7px;
		opacity: 0.56;
		transform: translateY(5px) scale(0.94);
		transition: opacity 240ms ease, transform 280ms cubic-bezier(0.34, 1.56, 0.64, 1);
	}
	.host[data-side='magma'] {
		animation: host-walk-left 440ms cubic-bezier(0.22, 1, 0.36, 1) 60ms both;
	}
	.host[data-side='aqua'] {
		animation: host-walk-right 440ms cubic-bezier(0.22, 1, 0.36, 1) 120ms both;
	}
	@keyframes host-walk-left {
		from {
			opacity: 0;
			transform: translateX(-22px) translateY(8px) scale(0.88);
		}
	}
	@keyframes host-walk-right {
		from {
			opacity: 0;
			transform: translateX(22px) translateY(8px) scale(0.88);
		}
	}
	.host.on {
		opacity: 1;
		transform: translateY(0) scale(1.03);
	}
	.host.duet-on {
		opacity: 1;
		transform: translateY(-2px) scale(1.05);
	}
	.frame {
		width: clamp(106px, 28vw, 148px);
		aspect-ratio: 1;
		border-radius: 22px;
		padding: 6px;
		box-sizing: border-box;
		background:
			radial-gradient(circle at 50% 55%, color-mix(in srgb, var(--accent) 24%, transparent), transparent 72%),
			var(--sunk);
		border: 1.5px solid var(--border);
		display: grid;
		place-items: center;
		transition: border-color 220ms ease, box-shadow 220ms ease, transform 260ms cubic-bezier(0.34, 1.56, 0.64, 1);
	}
	.host.on .frame {
		border-color: color-mix(in srgb, var(--accent) 88%, #ffffff);
		box-shadow:
			4px 5px 0 color-mix(in srgb, var(--accent) 45%, #0c0d12),
			0 14px 32px -10px color-mix(in srgb, var(--accent) 70%, transparent);
		transform: rotate(-1.6deg);
	}
	.host[data-side='aqua'].on .frame {
		transform: rotate(1.6deg);
	}
	.nameplate {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
	}
	.host-tag {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 2px 10px;
		border-radius: 999px;
		background: var(--panel);
		border: 1px solid var(--border-strong);
		font-size: 0.8rem;
		color: var(--muted);
		transition: border-color 200ms ease, box-shadow 200ms ease;
	}
	.host.on .host-tag {
		border-color: color-mix(in srgb, var(--accent) 55%, var(--border-strong));
		box-shadow: 0 2px 12px -4px color-mix(in srgb, var(--accent) 60%, transparent);
	}
	.host.on .host-tag b {
		color: var(--accent-tint);
	}
	.host-role {
		font-size: 0.65rem;
		font-weight: 700;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--muted);
		opacity: 0.78;
	}

	/* Mini live audio waveform equalizer beside speaking host */
	.eq {
		display: inline-flex;
		align-items: flex-end;
		gap: 2px;
		height: 11px;
	}
	.eq i {
		display: block;
		width: 2.5px;
		border-radius: 2px;
		background: var(--accent);
		animation: eq-bounce 420ms ease-in-out infinite alternate;
	}
	.eq i:nth-child(1) {
		height: 5px;
		animation-delay: 0ms;
	}
	.eq i:nth-child(2) {
		height: 11px;
		animation-delay: -150ms;
	}
	.eq i:nth-child(3) {
		height: 7px;
		animation-delay: -290ms;
	}
	@keyframes eq-bounce {
		from {
			transform: scaleY(0.35);
		}
		to {
			transform: scaleY(1);
		}
	}

	.say {
		position: relative;
		width: 100%;
		min-height: 118px;
		margin-top: 2px;
		padding: 14px 18px 28px;
		border-radius: 16px;
		border: 1.5px solid color-mix(in srgb, var(--host-c) 75%, var(--border));
		background:
			radial-gradient(ellipse 80% 45% at 50% 0%, color-mix(in srgb, var(--host-c) 9%, transparent), transparent 72%),
			var(--sunk);
		color: var(--text);
		text-align: left;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		justify-content: flex-start;
		gap: 7px;
		font-size: 1.03rem;
		line-height: 1.55;
		cursor: pointer;
		transition: border-color 220ms ease, box-shadow 220ms ease;
		animation: say-enter 360ms cubic-bezier(0.22, 1, 0.36, 1) 90ms both;
	}
	@keyframes say-enter {
		from {
			opacity: 0;
			transform: translateY(10px);
		}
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
		transition: left 260ms cubic-bezier(0.22, 1, 0.36, 1), border-color 200ms ease;
	}
	.say[data-host='reef'] .pointer {
		left: 75%;
	}
	.say[data-host='both'] {
		border-color: color-mix(in srgb, var(--gold) 82%, #fff);
		background:
			linear-gradient(135deg, rgb(255 90 54 / 0.16), rgb(242 184 75 / 0.1) 50%, rgb(34 199 255 / 0.16)),
			var(--sunk);
		box-shadow:
			0 0 32px -8px rgb(242 184 75 / 0.55),
			0 0 0 1px rgb(255 236 165 / 0.16) inset;
	}
	.say[data-host='both'] .pointer {
		left: 50%;
		border-top-color: color-mix(in srgb, var(--gold) 82%, #fff);
		border-left-color: color-mix(in srgb, var(--gold) 82%, #fff);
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
		letter-spacing: 0.05em;
		text-transform: uppercase;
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
	.catch-badge {
		padding: 1px 7px;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.64rem;
		font-weight: 800;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: #211504;
		background: linear-gradient(90deg, #f2b84b, #fff0b8);
	}
	.say-text {
		color: var(--text);
	}
	.duet-signoff {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		justify-content: center;
		gap: 0.3rem 0.7rem;
		width: 100%;
		padding: 8px 4px 4px;
		font-family: var(--font-label);
		font-size: clamp(1.22rem, 3.2vw, 1.56rem);
		font-weight: 900;
		letter-spacing: 0.02em;
		line-height: 1.3;
		text-align: center;
	}
	.duet-cinder {
		color: var(--magma-tint);
		text-shadow: 0 2px 16px rgb(255 90 54 / 0.55);
	}
	.duet-reef {
		color: var(--aqua-tint);
		text-shadow: 0 2px 16px rgb(34 199 255 / 0.55);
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
		padding: 0 14px;
		transition: background 150ms ease, border-color 150ms ease, color 150ms ease, box-shadow 150ms ease;
	}
	/* Player's side tints Next; the rival side tints Back (Aqua: Next blue / Back red; Magma: vice versa). */
	.card[data-side='aqua'] .nav-next,
	.card[data-side='magma'] .nav-back {
		background: color-mix(in srgb, var(--aqua) 18%, var(--sunk));
		border-color: color-mix(in srgb, var(--aqua) 58%, var(--border-strong));
		color: var(--aqua-tint);
	}
	.card[data-side='aqua'] .nav-next:hover:not(:disabled),
	.card[data-side='magma'] .nav-back:hover:not(:disabled) {
		background: color-mix(in srgb, var(--aqua) 28%, var(--sunk));
		border-color: color-mix(in srgb, var(--aqua) 80%, #fff);
		box-shadow: 0 0 14px -4px color-mix(in srgb, var(--aqua) 65%, transparent);
	}
	.card[data-side='magma'] .nav-next,
	.card[data-side='aqua'] .nav-back {
		background: color-mix(in srgb, var(--magma) 18%, var(--sunk));
		border-color: color-mix(in srgb, var(--magma) 58%, var(--border-strong));
		color: var(--magma-tint);
	}
	.card[data-side='magma'] .nav-next:hover:not(:disabled),
	.card[data-side='aqua'] .nav-back:hover:not(:disabled) {
		background: color-mix(in srgb, var(--magma) 28%, var(--sunk));
		border-color: color-mix(in srgb, var(--magma) 80%, #fff);
		box-shadow: 0 0 14px -4px color-mix(in srgb, var(--magma) 65%, transparent);
	}
	@media (max-width: 767px) {
		.card {
			padding: 14px 14px max(14px, env(safe-area-inset-bottom));
			border-radius: 18px;
			gap: 11px;
		}
		.hosts {
			padding: 8px 6px 6px;
		}
		.hosts.with-center {
			grid-template-columns: 1fr 1fr;
		}
		.say {
			min-height: 102px;
			font-size: 0.96rem;
		}
	}
	@media (max-height: 500px) {
		.report {
			padding: 6px max(10px, env(safe-area-inset-right)) 6px max(10px, env(safe-area-inset-left));
		}
		.card {
			width: min(740px, 100%);
			max-height: calc(100dvh - 12px);
			padding: 10px 14px;
			border-radius: 16px;
			gap: 7px;
		}
		.body {
			display: grid;
			grid-template-columns: 188px minmax(0, 1fr);
			gap: 10px;
			align-items: center;
			min-height: 0;
		}
		.card.finale .body {
			display: flex;
			flex-direction: column;
		}
		.speech-col {
			display: flex;
			flex-direction: column;
			gap: 7px;
			min-width: 0;
		}
		.hosts {
			flex-shrink: 0;
			padding: 8px 6px 6px;
			gap: 6px;
			border-radius: 14px;
		}
		.hosts.with-center {
			grid-template-columns: 1fr 1fr;
		}
		.frame {
			width: 68px;
			border-radius: 14px;
			padding: 4px;
		}
		.host {
			gap: 4px;
		}
		.host-tag {
			padding: 1px 7px;
			font-size: 0.72rem;
		}
		.host-role {
			display: none;
		}
		.say {
			min-height: 76px;
			margin-top: 0;
			padding: 10px 14px 22px;
			font-size: 0.9rem;
			line-height: 1.4;
			border-radius: 13px;
			gap: 4px;
		}
		.say .pointer {
			display: none;
		}
		.icon-btn {
			min-width: 34px;
			min-height: 34px;
		}
		.skip {
			min-height: 34px;
			padding: 0 12px;
		}
		footer {
			min-height: 34px;
		}
		footer :global(.button) {
			min-height: 34px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.report::backdrop,
		.card,
		.host[data-side='magma'],
		.host[data-side='aqua'],
		.say,
		.air-dot,
		.eq i,
		.hint {
			animation: none;
		}
	}
</style>
