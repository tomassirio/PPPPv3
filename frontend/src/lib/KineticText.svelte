<script lang="ts">
	// A host's typed line, word by word in the speaker's mood (happy springs in, hyped bounces in a
	// wave, salty rumbles, shocked slams & shakes, smug glides & sways), with gleaming highlighted
	// chips and an optional live speech cursor while typing.
	import { revealed, type Mood, type Token } from './report.ts';

	let {
		tokens,
		shown,
		mood,
		stride = 1,
		offset = 0,
		typing = false,
		duet = false
	}: {
		tokens: Token[];
		shown: number;
		mood: Mood;
		stride?: number;
		offset?: number;
		typing?: boolean;
		duet?: boolean;
	} = $props();
	const chunks = $derived(revealed(tokens, shown));
</script>

{#snippet words(parts: { text: string; wi: number }[])}{#each parts as p, pi (pi)}{#if p.wi < 0}{p.text}{:else}<span class="w" style:--wi={p.wi * stride + offset}>{p.text}</span>{/if}{/each}{/snippet}

<span class="kin" class:duet data-mood={mood}
	>{#each chunks as chunk, ci (ci)}{#if chunk.kind === 'plain'}{@render words(chunk.parts)}{:else}<span class="tok tok-{chunk.kind}">{@render words(chunk.parts)}</span>{/if}{/each}{#if typing}<span class="caret" aria-hidden="true"></span>{/if}</span
>

<style>
	.kin .w {
		display: inline-block;
		will-change: transform, opacity;
	}

	/* Expressive emotion-driven kinetic dialogue animations */
	.kin[data-mood='happy'] .w {
		animation: txt-happy-in 260ms cubic-bezier(0.34, 1.56, 0.64, 1) both;
	}
	.kin:is([data-mood='hyped'], [data-mood='cheer']) .w {
		animation:
			txt-hyped-in 260ms cubic-bezier(0.34, 1.56, 0.64, 1) both,
			txt-hyped-wave 1.05s ease-in-out calc(var(--wi, 0) * 52ms) infinite;
	}
	.kin.duet .w {
		animation:
			txt-duet-slam 320ms cubic-bezier(0.34, 1.56, 0.64, 1) both,
			txt-duet-wave 0.92s ease-in-out calc(var(--wi, 0) * 58ms) infinite;
	}
	.kin[data-mood='salty'] .w {
		animation:
			txt-salty-in 200ms ease-out both,
			txt-salty-rumble 200ms steps(2) calc(var(--wi, 0) * 35ms) infinite;
	}
	.kin[data-mood='shocked'] .w {
		animation:
			txt-shock-in 240ms cubic-bezier(0.22, 1, 0.36, 1) both,
			txt-shock-shake 250ms ease-in-out calc(var(--wi, 0) * 26ms) 3;
	}
	.kin[data-mood='smug'] .w {
		animation:
			txt-smug-in 260ms cubic-bezier(0.22, 1, 0.36, 1) both,
			txt-smug-sway 2.1s ease-in-out calc(var(--wi, 0) * 70ms) infinite;
	}

	@keyframes txt-happy-in {
		0% {
			opacity: 0;
			transform: translateY(6px) scale(0.9);
		}
		100% {
			opacity: 1;
			transform: translateY(0) scale(1);
		}
	}
	@keyframes txt-hyped-in {
		0% {
			opacity: 0;
			transform: translateY(8px) scale(0.84) rotate(-2deg);
		}
		100% {
			opacity: 1;
			transform: translateY(0) scale(1) rotate(0deg);
		}
	}
	@keyframes txt-hyped-wave {
		0%,
		100% {
			transform: translateY(0) scale(1);
		}
		45% {
			transform: translateY(-3.8px) scale(1.035);
		}
	}
	@keyframes txt-duet-slam {
		0% {
			opacity: 0;
			transform: translateY(10px) scale(1.26) rotate(-3deg);
		}
		70% {
			opacity: 1;
			transform: translateY(-2px) scale(0.96) rotate(1deg);
		}
		100% {
			opacity: 1;
			transform: translateY(0) scale(1) rotate(0deg);
		}
	}
	@keyframes txt-duet-wave {
		0%,
		100% {
			transform: translateY(0) scale(1);
		}
		45% {
			transform: translateY(-4.5px) scale(1.05);
		}
	}
	@keyframes txt-salty-in {
		from {
			opacity: 0;
			transform: translateX(-3px);
		}
		to {
			opacity: 1;
			transform: translateX(0);
		}
	}
	@keyframes txt-salty-rumble {
		0% {
			transform: translate(0, 0);
		}
		25% {
			transform: translate(-0.85px, 0.5px);
		}
		50% {
			transform: translate(0.75px, -0.5px);
		}
		75% {
			transform: translate(-0.5px, -0.6px);
		}
		100% {
			transform: translate(0.6px, 0.45px);
		}
	}
	@keyframes txt-shock-in {
		0% {
			opacity: 0;
			transform: scale(1.32) translateY(-4px);
		}
		65% {
			opacity: 1;
			transform: scale(0.95) translateY(1px);
		}
		100% {
			opacity: 1;
			transform: scale(1) translateY(0);
		}
	}
	@keyframes txt-shock-shake {
		0%,
		100% {
			transform: translateX(0);
		}
		30% {
			transform: translateX(-1.8px) rotate(-0.9deg);
		}
		70% {
			transform: translateX(1.8px) rotate(0.9deg);
		}
	}
	@keyframes txt-smug-in {
		from {
			opacity: 0;
			transform: translateY(4px) skewX(-5deg);
		}
		to {
			opacity: 1;
			transform: translateY(0) skewX(0deg);
		}
	}
	@keyframes txt-smug-sway {
		0%,
		100% {
			transform: translateY(0) rotate(0deg);
		}
		35% {
			transform: translateY(-2px) rotate(-1deg);
		}
		70% {
			transform: translateY(0.8px) rotate(0.8deg);
		}
	}

	/* Gleaming highlighted tokens */
	.tok {
		display: inline;
		font-weight: 700;
		border-radius: 5px;
		padding: 0 4px;
		box-decoration-break: clone;
		-webkit-box-decoration-break: clone;
		animation: tok-pop 280ms cubic-bezier(0.34, 1.56, 0.64, 1) both;
	}
	@keyframes tok-pop {
		from {
			opacity: 0;
			filter: brightness(1.45);
		}
		to {
			filter: brightness(1);
		}
	}
	.tok-magma {
		color: var(--magma-tint);
		background: color-mix(in srgb, var(--magma) 18%, transparent);
		box-shadow: 0 0 0 1px color-mix(in srgb, var(--magma) 30%, transparent) inset;
	}
	.tok-aqua {
		color: var(--aqua-tint);
		background: color-mix(in srgb, var(--aqua) 18%, transparent);
		box-shadow: 0 0 0 1px color-mix(in srgb, var(--aqua) 30%, transparent) inset;
	}
	.tok-gold {
		color: var(--gold);
		background: color-mix(in srgb, var(--gold) 17%, transparent);
		box-shadow: 0 0 0 1px color-mix(in srgb, var(--gold) 32%, transparent) inset;
	}
	.tok-up {
		color: var(--ok);
		background: color-mix(in srgb, var(--ok) 16%, transparent);
		box-shadow: 0 0 0 1px color-mix(in srgb, var(--ok) 30%, transparent) inset;
	}
	.tok-down {
		color: var(--alert);
		background: color-mix(in srgb, var(--alert) 16%, transparent);
		box-shadow: 0 0 0 1px color-mix(in srgb, var(--alert) 30%, transparent) inset;
	}
	.tok-num {
		color: var(--text);
		background: rgb(255 255 255 / 0.06);
		font-variant-numeric: tabular-nums;
	}

	/* Live broadcast speech caret */
	.caret {
		display: inline-block;
		width: 2.5px;
		height: 0.95em;
		margin-left: 3px;
		vertical-align: -0.12em;
		border-radius: 2px;
		background: currentColor;
		opacity: 0.85;
		animation: caret-blink 560ms ease-in-out infinite alternate;
	}
	@keyframes caret-blink {
		from {
			opacity: 0.25;
		}
		to {
			opacity: 0.95;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.kin .w,
		.tok,
		.caret {
			animation: none !important; /* over the moods' own rules */
		}
	}
</style>
