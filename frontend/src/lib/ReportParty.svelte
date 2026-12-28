<script lang="ts">
	// Everything that goes off when a season has a winner or a Pib becomes Champion (report.ts Stage.party). Two halves: behind the hosts the
	// rays, the emblem, searchlights, fireworks and running banners; in front of them the paper from two cannons.
	import type { Side } from './api.ts';

	let { side, front = false, words: said }: { side: Side | 'both'; front?: boolean; words?: string } = $props();

	const words = $derived(said ? `${said} ★ ` : side === 'both' ? 'Magma ★ Aqua ★ ' : side === 'magma' ? 'Magma wins ★ ' : 'Aqua wins ★ ');
	const paper = ['#fff8ee', '#f2c14e', '#f2c14e', '#c8412b', '#1673c4'];
	// where, how large, when, and in which colour each rocket opens
	const rockets = [
		[14, 20, 34, 0, 1], [84, 14, 40, 0.5, 0], [50, 8, 46, 1.1, 1], [26, 44, 28, 1.6, 0],
		[76, 40, 36, 2.1, 1], [8, 62, 26, 2.5, 0], [92, 60, 30, 0.9, 1], [60, 26, 24, 2.8, 0]
	];
</script>

{#if front}
	<div class="party" aria-hidden="true">
		{#each Array(44) as _, n (n)}
			{@const left = n % 2 === 0}
			<i
				class="shot"
				class:left
				style:--c={paper[n % 5]}
				style:--x="{(left ? 1 : -1) * (10 + ((n * 29) % 70))}cqw"
				style:--y="-{48 + ((n * 17) % 50)}cqh"
				style:--r="{((n * 97) % 900) - 450}deg"
				style:--d="{2.2 + ((n * 7) % 12) / 10}s"
				style:--w="{((n * 5) % 9) / 60}s"
			></i>
		{/each}
		{#each Array(46) as _, n (n)}
			<i class="fall" class:long={n % 6 === 0} style:left="{(n * 37) % 100}%" style:--c={paper[n % 5]} style:--d="{2.8 + ((n * 7) % 14) / 5}s" style:--w="{0.7 + ((n * 13) % 40) / 10}s"></i>
		{/each}
	</div>
	<div class="flash" aria-hidden="true"></div>
{:else}
	<div class="party" aria-hidden="true">
		<div class="rays"></div>
		{#if side !== 'both'}<div class="emblem" style:--emb="url('/ui/{side}-emblem.svg')"></div>{/if}
		<i class="beam"></i><i class="beam two"></i>
		{#each rockets as [x, y, w, at, c], n (n)}
			<i class="rocket" style:left="{x}%" style:top="{y}%" style:width="{w}cqmin" style:--w="{at}s" style:--c={c ? '#f2c14e' : '#fff8ee'}></i>
		{/each}
		<div class="band"><b>{words.repeat(12)}</b></div>
		<div class="band two"><b>{words.repeat(12)}</b></div>
	</div>
{/if}

<style>
	.party,
	.flash {
		position: absolute;
		inset: 0;
		overflow: hidden;
		pointer-events: none;
	}
	.rays {
		position: absolute;
		left: 50%;
		top: 30%;
		width: 300cqmax;
		aspect-ratio: 1;
		translate: -50% -50%;
		background: repeating-conic-gradient(#fff8ee2b 0 9deg, transparent 9deg 18deg);
		mask: radial-gradient(#000 8%, transparent 48%);
		animation: turn 50s linear infinite;
	}
	.emblem {
		position: absolute;
		left: 50%;
		top: 30%;
		width: min(76cqh, 96cqw);
		aspect-ratio: 1;
		translate: -50% -50%;
		background: #14090f;
		opacity: 0.2;
		mask: var(--emb) center / contain no-repeat;
		animation: thump 0.92s cubic-bezier(0.2, 1.4, 0.4, 1) infinite;
	}
	.beam {
		position: absolute;
		left: 12%;
		bottom: -8%;
		width: 34cqmin;
		height: 150cqh;
		margin-left: -17cqmin;
		background: linear-gradient(to top, #fff8ee66, #fff8ee00 85%);
		clip-path: polygon(46% 100%, 54% 100%, 100% 0, 0 0);
		transform-origin: 50% 100%;
		animation: sweep 3.4s ease-in-out infinite alternate;
	}
	.beam.two {
		left: 88%;
		animation-delay: -1.7s;
	}
	/* twelve sparks thrown out of one point, fading as they go */
	.rocket {
		position: absolute;
		aspect-ratio: 1;
		translate: -50% -50%;
		border-radius: 50%;
		background: repeating-conic-gradient(var(--c) 0 7deg, transparent 7deg 30deg);
		mask: radial-gradient(transparent 34%, #000 36% 68%, transparent 70%);
		opacity: 0;
		animation: burst 3.2s cubic-bezier(0.1, 0.8, 0.3, 1) var(--w) infinite;
	}
	.band {
		position: absolute;
		left: -10%;
		right: -10%;
		top: 60%;
		padding: 0.2em 0 0.32em;
		overflow: hidden;
		white-space: nowrap;
		background: #14090f;
		color: #f2c14e;
		font: 400 clamp(24px, 5cqmin, 46px) / 1 var(--poster);
		rotate: -7deg;
		animation: unroll 0.5s cubic-bezier(0.2, 1, 0.3, 1) 0.15s both;
	}
	.band.two {
		top: 73%;
		background: #fff8ee;
		color: #14090f;
		rotate: 5deg;
		animation-delay: 0.3s;
	}
	.band b {
		display: inline-block;
		font-weight: 400;
		animation: run 46s linear infinite;
	}
	.band.two b {
		animation-direction: reverse;
	}
	.shot,
	.fall {
		position: absolute;
		width: 14px;
		height: 21px;
		background: var(--c);
		clip-path: polygon(0 12%, 90% 0, 100% 82%, 14% 100%);
	}
	.shot {
		right: 0;
		bottom: 0;
		opacity: 0;
		animation: shoot var(--d) cubic-bezier(0.12, 0.7, 0.4, 1) var(--w) both;
	}
	.shot.left {
		right: auto;
		left: 0;
	}
	.fall {
		top: -80px;
		animation: fall var(--d) linear var(--w) infinite;
	}
	.long {
		width: 9px;
		height: 70px;
		clip-path: polygon(0 0, 100% 8%, 20% 26%, 100% 44%, 20% 62%, 100% 80%, 60% 100%, 0 82%, 60% 62%, 0 44%, 60% 26%, 0 10%);
	}
	.flash {
		background: #fff8ee;
		opacity: 0;
		animation: flash 0.5s ease-out;
	}
	@container (max-aspect-ratio: 5 / 4) {
		.band {
			top: 48%;
		}
		.band.two {
			top: 60%;
		}
	}
	@keyframes turn {
		to {
			rotate: 360deg;
		}
	}
	@keyframes thump {
		0% {
			scale: 1.07;
		}
		60% {
			scale: 1;
		}
	}
	@keyframes sweep {
		from {
			rotate: -26deg;
		}
		to {
			rotate: 26deg;
		}
	}
	@keyframes burst {
		0% {
			opacity: 1;
			scale: 0.05;
		}
		22% {
			opacity: 1;
		}
		42%,
		100% {
			opacity: 0;
			scale: 1;
		}
	}
	@keyframes unroll {
		from {
			clip-path: inset(0 100% 0 0);
		}
		to {
			clip-path: inset(0);
		}
	}
	@keyframes run {
		to {
			transform: translateX(-50%);
		}
	}
	@keyframes shoot {
		0% {
			opacity: 1;
			transform: none;
		}
		55% {
			opacity: 1;
			transform: translate(var(--x), var(--y)) rotate(var(--r));
		}
		100% {
			opacity: 0;
			transform: translate(calc(var(--x) * 1.15), calc(var(--y) + 46cqh)) rotate(calc(var(--r) * 1.8));
		}
	}
	@keyframes fall {
		to {
			transform: translateY(calc(100cqh + 170px)) rotate(640deg);
		}
	}
	@keyframes flash {
		from {
			opacity: 0.95;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.party *,
		.flash {
			animation: none;
		}
		.beam,
		.shot,
		.fall {
			display: none;
		}
		.rocket {
			opacity: 0.8;
		}
	}
</style>
