<script lang="ts">
	// The daily report's panel, compact (2026-12-15-host-panels-design.md), as a poster: the host on their own
	// colour, and their words on a cream slab with their name and the topic pasted over its edge, the
	// line typed out in their mood (KineticText); a × when dismissable. What now? and the game over page (notices are Notice). Voiced like the report
	// (voice.ts). Reduced motion: the whole line at once.
	import type { HostLine } from './hostline.ts';
	import { formatLine, hostName } from './report.ts';
	import { typewriter } from './typing.svelte.ts';
	import { VoiceSynth } from './voice.ts';
	import HostPortrait from './HostPortrait.svelte';
	import KineticText from './KineticText.svelte';

	let { line, ondismiss, dismiss = 'Dismiss' }: { line: HostLine; ondismiss?: () => void; dismiss?: string } = $props();

	const voice = new VoiceSynth();
	// Primitives, so a parent handing in an equal line again never restarts the typing.
	const text = $derived(line.text);
	const host = $derived(line.host);
	const mood = $derived(line.mood);
	const t = typewriter(voice, () => ({ text, host, mood }));
	const tokens = $derived(formatLine(line.text));
</script>

<div class="hc" data-host={line.host}>
	<div class="row">
		<span class="frame"><HostPortrait host={line.host} mood={line.mood} speaking={t.typing} /></span>
		<p class="say">
			<span class="pointer" aria-hidden="true"></span>
			<span class="head">
				<b class="who">{hostName[line.host]}</b>
				{#if t.typing}<span class="eq" aria-hidden="true"><i></i><i></i><i></i></span>{/if}
				<span class="hp-chip">{line.chip}</span>
			</span>
			<span class="sr-only">{hostName[line.host]}: {line.text}</span>
			<span class="text" aria-hidden="true"><KineticText {tokens} shown={t.shown} mood={line.mood} typing={t.typing} /><span class="rest">{line.text.slice(t.shown)}</span></span>
		</p>
		{#if ondismiss}
			<button type="button" class="x" aria-label={dismiss} onclick={ondismiss}>
				<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18" /></svg>
			</button>
		{/if}
	</div>
</div>

<style>
	.hc {
		position: relative;
		box-sizing: border-box;
		overflow: hidden;
		padding: 12px 12px 12px 10px;
		background: radial-gradient(#14090f38 1.4px, transparent 1.8px) 0 0 / 11px 11px, var(--host-c);
		color: var(--cream);
		clip-path: polygon(0 5px, 100% 0, 99.2% 100%, 0.6% calc(100% - 4px));
		--host-c: #c8412b;
		/* Chips inside take the host's colour, on cream. */
		--accent: var(--host-c);
		--accent-tint: var(--host-c);
		--accent-ink: var(--cream);
	}
	.hc[data-host='reef'] {
		--host-c: #1673c4;
	}
	.row {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.frame {
		flex-shrink: 0;
		width: 68px;
		aspect-ratio: 1;
		rotate: -3deg;
		display: grid;
		place-items: center;
	}
	.hc[data-host='reef'] .frame {
		rotate: 3deg;
	}
	.say {
		position: relative;
		flex: 1;
		min-width: 0;
		margin: 0;
		padding: 7px 14px 10px 13px;
		background: var(--cream);
		color: var(--black);
		clip-path: polygon(0 4px, 99% 0, 100% calc(100% - 4px), 1% 100%);
		display: flex;
		flex-direction: column;
		gap: 4px;
		font-size: 0.92rem;
		font-weight: 600;
		line-height: 1.4;
		overflow-wrap: anywhere;
	}
	.pointer {
		display: none;
	}
	.head {
		display: flex;
		align-items: center;
		gap: 8px;
		min-height: 20px;
	}
	.who,
	.head :global(.hp-chip) {
		padding: 1px 9px 3px;
		border: 0;
		border-radius: 0;
		background: var(--host-c);
		color: var(--cream);
		font: 400 0.76rem/1.3 var(--poster);
		letter-spacing: -0.01em;
		text-transform: none;
		rotate: -2deg;
	}
	.head :global(.hp-chip) {
		margin-left: auto;
		background: var(--black);
		rotate: 1deg;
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
		color: inherit;
	}
	.rest {
		visibility: hidden;
	}
	/* Room for the × beside the bubble's head. */
	.hc:has(.x) .say {
		margin-right: 28px;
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
		color: var(--cream);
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
	@media (max-width: 767px) {
		.row {
			gap: 12px;
		}
		.frame {
			width: 52px;
		}
		.say {
			font-size: 0.88rem;
		}
	}
</style>
