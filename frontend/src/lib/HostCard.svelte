<script lang="ts">
	// The daily report's panel, compact (2026-12-15-host-panels-design.md): one host's portrait card,
	// lit and tilted in their colour, and the speech bubble pointing at it with their name, the topic
	// chip and the line typed out in their mood as the report's chips (KineticText). Small print under
	// the bubble, then the caller's actions; a × when dismissable, an 8 s fuse in the host's colour
	// when the caller wants one (CSS: its animationend calls onfuse; hover and focus hold it). Every
	// toast (AlertBubbles), the invasion prompt, What now? and the game over page. Silent: no voice
	// blips (these arrive unasked). Reduced motion: the whole line at once, no entrance.
	import type { Snippet } from 'svelte';
	import type { HostLine } from './hostline.ts';
	import { formatLine, hostName } from './report.ts';
	import { typewriter } from './typing.svelte.ts';
	import { VoiceSynth } from './voice.ts';
	import HostPortrait from './HostPortrait.svelte';
	import KineticText from './KineticText.svelte';

	let {
		line,
		small = '',
		actions,
		ondismiss,
		dismiss = 'Dismiss',
		fuse = false,
		onfuse,
		inline = false
	}: {
		line: HostLine;
		small?: string;
		actions?: Snippet;
		ondismiss?: () => void;
		dismiss?: string;
		fuse?: boolean;
		onfuse?: () => void;
		inline?: boolean;
	} = $props();

	const silent = new VoiceSynth(true);
	// Primitives, so a parent handing in an equal line again never restarts the typing.
	const text = $derived(line.text);
	const host = $derived(line.host);
	const mood = $derived(line.mood);
	const t = typewriter(silent, () => ({ text, host, mood }));
	const tokens = $derived(formatLine(line.text));
</script>

<div class="hc" class:inline data-host={line.host}>
	<div class="row">
		<span class="frame"><HostPortrait host={line.host} mood={line.mood} active speaking={t.typing} /></span>
		<p class="say">
			<span class="pointer" aria-hidden="true"></span>
			<span class="head">
				<b class="who">{hostName[line.host]}</b>
				{#if t.typing}<span class="eq" aria-hidden="true"><i></i><i></i><i></i></span>{/if}
				<span class="hp-chip">{line.chip}</span>
			</span>
			<span class="sr-only">{hostName[line.host]}: {line.text}</span>
			<span class="text" aria-hidden="true"><KineticText {tokens} shown={t.shown} mood={line.mood} typing={t.typing} /><span class="rest">{line.text.slice(t.shown)}</span></span>
			{#if small}<span class="small">{small}</span>{/if}
		</p>
		{#if ondismiss}
			<button type="button" class="x" aria-label={dismiss} onclick={ondismiss}>
				<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18" /></svg>
			</button>
		{/if}
	</div>
	{#if actions}<div class="acts">{@render actions()}</div>{/if}
	{#if fuse}<span class="fuse" aria-hidden="true" onanimationend={onfuse}></span>{/if}
</div>

<style>
	.hc {
		position: relative;
		box-sizing: border-box;
		overflow: hidden;
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding: 12px 12px 14px;
		border-radius: 16px;
		background:
			radial-gradient(ellipse 90% 60% at 20% 0%, color-mix(in srgb, var(--host-c) 16%, transparent), transparent 70%),
			var(--panel);
		border: 1px solid color-mix(in srgb, var(--host-c) 45%, var(--border-strong));
		box-shadow:
			0 22px 56px -18px rgb(0 0 0 / 0.85),
			0 0 0 1px rgb(255 255 255 / 0.04) inset;
		color: var(--text);
		animation: pop var(--in);
		--host-c: var(--magma);
		--host-tint: var(--magma-tint);
		--line: color-mix(in srgb, var(--magma) 75%, var(--border));
		/* Chips and primary buttons inside take the host's colour. */
		--accent: var(--magma);
		--accent-tint: var(--magma-tint);
		--accent-ink: #fff6f3;
	}
	.hc[data-host='reef'] {
		--host-c: var(--aqua);
		--host-tint: var(--aqua-tint);
		--line: color-mix(in srgb, var(--aqua) 75%, var(--border));
		--accent: var(--aqua);
		--accent-tint: var(--aqua-tint);
		--accent-ink: #041620;
	}
	.hc.inline {
		box-shadow: none;
		animation: none;
	}
	.row {
		display: flex;
		align-items: flex-start;
		gap: 14px;
	}
	.frame {
		flex-shrink: 0;
		width: 60px;
		aspect-ratio: 1;
		box-sizing: border-box;
		padding: 3px;
		border-radius: 14px;
		background:
			radial-gradient(circle at 50% 60%, color-mix(in srgb, var(--host-c) 22%, transparent), transparent 72%),
			var(--sunk);
		border: 1.5px solid color-mix(in srgb, var(--host-c) 85%, #ffffff);
		box-shadow: 3px 4px 0 color-mix(in srgb, var(--host-c) 45%, #0c0d12);
		transform: rotate(-2deg);
		display: grid;
		place-items: center;
	}
	.hc[data-host='reef'] .frame {
		transform: rotate(2deg);
	}
	.say {
		position: relative;
		flex: 1;
		min-width: 0;
		margin: 0;
		padding: 8px 12px 9px;
		border-radius: 12px;
		border: 1.5px solid var(--line);
		background: var(--sunk);
		display: flex;
		flex-direction: column;
		gap: 3px;
		font-size: 0.92rem;
		line-height: 1.45;
		overflow-wrap: anywhere;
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
	.head {
		display: flex;
		align-items: center;
		gap: 8px;
		min-height: 20px;
	}
	.who {
		font-family: var(--font-label);
		font-size: 0.72rem;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		color: var(--host-tint);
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
		background: var(--host-c);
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
	.small {
		font-size: 0.8rem;
		color: var(--muted);
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	/* Room for the × beside the bubble's head. */
	.hc:has(.x) .say {
		margin-right: 26px;
	}
	.x {
		position: absolute;
		top: 6px;
		right: 4px;
		width: 34px;
		min-height: 34px;
		padding: 0;
		border: 0;
		border-radius: 999px;
		background: transparent;
		color: var(--muted);
	}
	@media (pointer: coarse) {
		.x {
			top: 2px;
			right: 2px;
			width: 44px;
			min-height: 44px;
		}
		.hc:has(.x) .say {
			margin-right: 36px;
		}
	}
	.acts {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		padding-left: 74px;
	}
	.acts:not(:has(*)) {
		display: none;
	}
	.fuse {
		position: absolute;
		left: 0;
		right: 0;
		bottom: 0;
		height: 3px;
		background: var(--host-c);
		transform-origin: left;
		animation: fuse 8s linear both;
	}
	.hc:hover .fuse,
	.hc:active .fuse,
	.hc:focus-within .fuse {
		animation-play-state: paused;
	}
	@keyframes fuse {
		to {
			transform: scaleX(0);
		}
	}
	@keyframes pop {
		from {
			opacity: 0;
			transform: translateY(-8px) scale(0.98);
		}
	}
	@media (max-width: 767px) {
		.row {
			gap: 12px;
		}
		.frame {
			width: 44px;
			border-radius: 11px;
			padding: 2px;
		}
		.pointer {
			top: 12px;
		}
		.say {
			font-size: 0.88rem;
		}
		.acts {
			padding-left: 56px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.hc {
			animation: none;
		}
	}
</style>
