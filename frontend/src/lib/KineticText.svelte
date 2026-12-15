<script lang="ts">
	// A host's typed line, word by word in the speaker's mood (happy pops in, hyped waves, salty
	// rumbles, shocked shakes, smug sways), sides, numbers and names as coloured chips. The daily
	// report, the welcome and the tour card. stride/offset space the stagger (the report's duet).
	import { revealed, type Mood, type Token } from './report.ts';

	let { tokens, shown, mood, stride = 1, offset = 0 }: { tokens: Token[]; shown: number; mood: Mood; stride?: number; offset?: number } = $props();
	const chunks = $derived(revealed(tokens, shown));
</script>

{#snippet words(parts: { text: string; wi: number }[])}{#each parts as p, pi (pi)}{#if p.wi < 0}{p.text}{:else}<span class="w" style:--wi={p.wi * stride + offset}>{p.text}</span>{/if}{/each}{/snippet}

<span class="kin" data-mood={mood}
	>{#each chunks as chunk, ci (ci)}{#if chunk.kind === 'plain'}{@render words(chunk.parts)}{:else}<span class="tok tok-{chunk.kind}">{@render words(chunk.parts)}</span>{/if}{/each}</span
>

<style>
	.kin .w {
		display: inline-block;
		will-change: transform;
	}
	/* Emotion-driven kinetic dialogue animations (Undertale / Animal Crossing style) */
	.kin[data-mood='happy'] .w {
		animation: txt-happy-in 240ms cubic-bezier(0.22, 1, 0.36, 1) both;
	}
	.kin[data-mood='hyped'] .w {
		animation:
			txt-happy-in 220ms cubic-bezier(0.34, 1.56, 0.64, 1) both,
			txt-hyped-wave 1.15s ease-in-out calc(var(--wi, 0) * 55ms) infinite;
	}
	.kin[data-mood='salty'] .w {
		animation: txt-salty-rumble 210ms steps(2) calc(var(--wi, 0) * 35ms) infinite;
	}
	.kin[data-mood='shocked'] .w {
		animation:
			txt-shock-in 220ms cubic-bezier(0.22, 1, 0.36, 1) both,
			txt-shock-shake 260ms ease-in-out calc(var(--wi, 0) * 28ms) 3;
	}
	.kin[data-mood='smug'] .w {
		animation: txt-smug-sway 2.1s ease-in-out calc(var(--wi, 0) * 70ms) infinite;
	}
	@keyframes txt-happy-in {
		from {
			opacity: 0.4;
			transform: translateY(4px) scale(0.95);
		}
		to {
			opacity: 1;
			transform: translateY(0) scale(1);
		}
	}
	@keyframes txt-hyped-wave {
		0%,
		100% {
			transform: translateY(0) scale(1);
		}
		45% {
			transform: translateY(-3.5px) scale(1.03);
		}
	}
	@keyframes txt-salty-rumble {
		0% {
			transform: translate(0, 0);
		}
		25% {
			transform: translate(-0.8px, 0.5px);
		}
		50% {
			transform: translate(0.7px, -0.5px);
		}
		75% {
			transform: translate(-0.5px, -0.6px);
		}
		100% {
			transform: translate(0.6px, 0.4px);
		}
	}
	@keyframes txt-shock-in {
		0% {
			opacity: 0.2;
			transform: scale(1.24) translateY(-3px);
		}
		65% {
			opacity: 1;
			transform: scale(0.96) translateY(1px);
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
			transform: translateX(-1.6px) rotate(-0.8deg);
		}
		70% {
			transform: translateX(1.6px) rotate(0.8deg);
		}
	}
	@keyframes txt-smug-sway {
		0%,
		100% {
			transform: translateY(0) rotate(0deg);
		}
		35% {
			transform: translateY(-1.8px) rotate(-0.9deg);
		}
		70% {
			transform: translateY(0.8px) rotate(0.8deg);
		}
	}
	.tok {
		font-weight: 700;
		border-radius: 4px;
		padding: 0 2px;
	}
	.tok-magma {
		color: var(--magma-tint);
		background: color-mix(in srgb, var(--magma) 16%, transparent);
	}
	.tok-aqua {
		color: var(--aqua-tint);
		background: color-mix(in srgb, var(--aqua) 16%, transparent);
	}
	.tok-gold {
		color: var(--gold);
		background: color-mix(in srgb, var(--gold) 15%, transparent);
	}
	.tok-up {
		color: var(--ok);
		background: color-mix(in srgb, var(--ok) 15%, transparent);
	}
	.tok-down {
		color: var(--alert);
		background: color-mix(in srgb, var(--alert) 15%, transparent);
	}
	.tok-num {
		color: var(--text);
		font-variant-numeric: tabular-nums;
	}
	@media (prefers-reduced-motion: reduce) {
		.kin .w {
			animation: none;
		}
	}
</style>
