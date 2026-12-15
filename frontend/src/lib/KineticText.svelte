<script lang="ts">
	// A host's typed line, word by word in the speaker's mood (the daily report's kinetic text: happy
	// pops in, hyped waves, salty rumbles, shocked shakes, smug sways). The welcome and the tour.
	import type { Mood } from './report.ts';

	let { text, mood }: { text: string; mood: Mood } = $props();
	const parts = $derived(text.split(/(\s+)/));
</script>

<span class="kin" data-mood={mood}
	>{#each parts as p, i (i)}{#if /^\s*$/.test(p)}{p}{:else}<span class="w" style:--wi={i >> 1}>{p}</span>{/if}{/each}</span
>

<style>
	.w {
		display: inline-block;
		will-change: transform;
	}
	.kin[data-mood='happy'] .w {
		animation: in 240ms cubic-bezier(0.22, 1, 0.36, 1) both;
	}
	.kin[data-mood='hyped'] .w {
		animation:
			in 220ms cubic-bezier(0.34, 1.56, 0.64, 1) both,
			wave 1.15s ease-in-out calc(var(--wi, 0) * 55ms) infinite;
	}
	.kin[data-mood='salty'] .w {
		animation: rumble 210ms steps(2) calc(var(--wi, 0) * 35ms) infinite;
	}
	.kin[data-mood='shocked'] .w {
		animation:
			shock 220ms cubic-bezier(0.22, 1, 0.36, 1) both,
			shake 260ms ease-in-out calc(var(--wi, 0) * 28ms) 3;
	}
	.kin[data-mood='smug'] .w {
		animation: sway 2.1s ease-in-out calc(var(--wi, 0) * 70ms) infinite;
	}
	@keyframes in {
		from {
			opacity: 0.4;
			transform: translateY(4px) scale(0.95);
		}
	}
	@keyframes wave {
		45% {
			transform: translateY(-3px) scale(1.03);
		}
	}
	@keyframes rumble {
		25% {
			transform: translate(-0.7px, 0.5px);
		}
		50% {
			transform: translate(0.6px, -0.5px);
		}
		75% {
			transform: translate(-0.5px, -0.5px);
		}
	}
	@keyframes shock {
		0% {
			opacity: 0.2;
			transform: scale(1.24) translateY(-3px);
		}
		65% {
			opacity: 1;
			transform: scale(0.96) translateY(1px);
		}
	}
	@keyframes shake {
		30% {
			transform: translateX(-1.5px) rotate(-0.8deg);
		}
		70% {
			transform: translateX(1.5px) rotate(0.8deg);
		}
	}
	@keyframes sway {
		35% {
			transform: translateY(-1.5px) rotate(-0.9deg);
		}
		70% {
			transform: translateY(0.8px) rotate(0.8deg);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.w {
			animation: none !important;
		}
	}
</style>
