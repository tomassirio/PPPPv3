<script lang="ts">
	// The daily report's panel, compact (2026-12-15-host-panels-design.md): one host's portrait card,
	// lit and tilted in their colour, and the speech bubble pointing at it with their name, the topic
	// chip and the line typed out in their mood as the report's chips (KineticText); a × when
	// dismissable. What now? and the game over page (notices are Notice). Voiced like the report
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
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding: 12px 12px 14px;
		border-radius: 16px;
		background:
			radial-gradient(ellipse 90% 60% at 20% 0%, color-mix(in srgb, var(--host-c) 16%, transparent), transparent 70%),
			var(--panel);
		border: 1px solid color-mix(in srgb, var(--host-c) 45%, var(--border-strong));
		color: var(--text);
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
	}
</style>
