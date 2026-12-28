<script lang="ts">
	// The tier-up moment (trainer tiers) as a show (HostShow): behind the curtain the old stone gives way, each big tier
	// in its own way; the curtain tears on the new one, the side's host cheers, the other has a word, both sign off.
	import HostShow from './HostShow.svelte';
	import ReportView from './ReportView.svelte';
	import TierGem from './TierGem.svelte';
	import { songs } from './report.ts';
	import { formatTier, rankOf, tierFace, tierLines, tierOf, tierUp, type Grade } from './tiers.ts';
	import type { Side } from './api.ts';

	let {
		from,
		to,
		score,
		side,
		chain = [],
		onclose
	}: { from: Grade; to: Grade; score: number; side: Side; chain?: Grade[]; onclose: () => void } = $props();

	const mode = $derived(tierUp(from, to)?.moment ?? 'short');
	const big = $derived(rankOf(to) >= 5);
	const name = $derived(tierOf(to).name);
	const lines = $derived(tierLines(side, to, score, chain));

	// Fixed, so every play is the same.
	const gold = ['#ffd166', '#ff6b3d', '#fff1c2'];
	const embers = Array.from({ length: 12 }, (_, j) => {
		const a = (j / 12) * Math.PI * 2;
		return `--dx: ${Math.round(Math.cos(a) * 72)}px; --dy: ${Math.round(Math.sin(a) * 72)}px; animation-delay: ${(1.15 + j * 0.04).toFixed(2)}s; background: ${gold[j % 3]}`;
	});
	const lights = ['#e85d3f', '#38b6ff', '#ffd166', '#ffffff'];
	const dots = Array.from({ length: 202 }, (_, j) => {
		const a = j * 2.39996;
		const r = 28 + ((j * 37) % 30);
		const c = lights[j % 4];
		return `--dx: ${(Math.cos(a) * r).toFixed(1)}vmax; --dy: ${(Math.sin(a) * r).toFixed(1)}vmax; animation-delay: ${(0.2 + ((j % 101) / 101) * 1.5).toFixed(2)}s; background: ${c}`;
	});
</script>

{#snippet dark()}
	<div class="forge {mode}">
		{#if mode === 'champ'}<i class="rays"></i>{/if}
		{#if mode === 'legend'}<i class="orbit"></i>{/if}
		{#if mode === 'master'}{#each dots as d, j (j)}<i class="dot" style={d}></i>{/each}{/if}
		<div class="old">
			<TierGem grade={from} size={96} still />
			{#if mode === 'short' || mode === 'champ'}
				<svg viewBox="0 0 64 64"><path pathLength="1" d="M30 4 L35 20 L27 30 L37 42 L31 60 M35 20 L48 24 M27 30 L14 33 M37 42 L50 50" /></svg>
			{/if}
			<i class="glow"></i>
		</div>
		{#if mode === 'legend'}{#each embers as e, j (j)}<i class="ember" style={e}></i>{/each}{/if}
	</div>
{/snippet}

<HostShow
	{lines}
	{side}
	label="Tier up: you are now {side === 'magma' ? 'Magma' : 'Aqua'} {name}"
	chip="Tier up: grade {to}"
	moodOf={tierFace}
	format={formatTier}
	song={() => (big ? songs.won : songs.tier)}
	hold={{ short: 1.7, champ: 2.1, legend: 2.2, master: 3.2 }[mode]}
	tease={() => ['Tier up']}
	{dark}
	banner={name}
	onreveal={(v) => (big ? v.grandFanfare() : v.fanfare())}
	end="Nice!"
	{onclose}
>
	{#snippet view(line, calm)}<ReportView view={line.view} onpick={() => {}} {calm} />{/snippet}
</HostShow>

<style>
	/* The old stone, 96px drawn large; what happens round it is centred on it. */
	.forge {
		position: relative;
		display: grid;
		place-items: center;
		width: 96px;
		height: 96px;
		margin: 6cqmin 0 12cqmin;
		scale: 2;
	}
	.forge > * {
		grid-area: 1 / 1;
	}
	.old {
		position: relative;
		animation: shake 0.3s linear infinite;
	}
	.old svg {
		position: absolute;
		inset: 0;
		overflow: visible;
	}
	.old path {
		fill: none;
		stroke: #fff;
		stroke-width: 2.4;
		stroke-linejoin: bevel;
		stroke-dasharray: 1;
		stroke-dashoffset: 1;
		animation: draw 0.9s 0.3s ease-in forwards;
	}
	.glow {
		position: absolute;
		inset: -45%;
		border-radius: 50%;
		background: radial-gradient(closest-side, #fffdf2, rgb(255 253 242 / 0.8) 45%, rgb(255 253 242 / 0));
		opacity: 0;
		animation: in 0.5s 1.2s ease-in forwards;
	}
	/* B to A: the diamond pours gold. A to S: a phoenix circles it, embers gather. S to S+: 202 lights, spinning. */
	.champ path {
		stroke: #ffd166;
	}
	.champ .glow {
		background: radial-gradient(closest-side, #fff8dc, rgb(255 209 102 / 0.9) 45%, rgb(255 209 102 / 0));
		animation-delay: 1.5s;
	}
	.legend .glow {
		background: radial-gradient(closest-side, #fff1c2, rgb(224 69 42 / 0.9) 45%, rgb(224 69 42 / 0));
		animation-delay: 1.6s;
	}
	.master .glow {
		animation: in 1.8s 1.3s ease-in forwards;
	}
	.master .old {
		animation: spin 2.4s 0.7s cubic-bezier(0.6, 0, 1, 1) forwards;
	}
	.rays,
	.orbit {
		position: absolute;
		width: 260px;
		height: 260px;
		opacity: 0;
	}
	.rays {
		background: repeating-conic-gradient(#ffd166 0 6deg, transparent 6deg 20deg);
		mask: radial-gradient(circle, #000 15%, transparent 62%);
		animation: pour 1.2s 0.9s ease-in forwards;
	}
	.orbit {
		width: 170px;
		height: 170px;
		border-radius: 50%;
		background: conic-gradient(transparent 0 55%, #9e1c12 70%, #e0452a 82%, #f7a531 92%, #fff1c2 99%, transparent 100%);
		mask: radial-gradient(farthest-side, transparent calc(100% - 9px), #000 calc(100% - 8px));
		animation: orbit 1.9s 0.2s cubic-bezier(0.45, 0, 0.55, 1) forwards;
	}
	.ember,
	.dot {
		position: absolute;
		width: 5px;
		height: 5px;
		border-radius: 1px;
		opacity: 0;
		animation: gather 0.7s ease-in;
	}
	.dot {
		width: 3px;
		height: 3px;
		border-radius: 50%;
		animation-duration: 1.4s;
	}
	@container (max-height: 500px) {
		.forge {
			scale: 1.15;
			margin: 2cqmin 0;
		}
	}
	@keyframes shake {
		25% {
			translate: -1.5px 1px;
			rotate: -2deg;
		}
		75% {
			translate: 1.5px -1px;
			rotate: 2deg;
		}
	}
	@keyframes draw {
		to {
			stroke-dashoffset: 0;
		}
	}
	@keyframes in {
		to {
			opacity: 1;
		}
	}
	@keyframes spin {
		to {
			transform: perspective(600px) rotateY(1800deg) scale(1.15);
		}
	}
	@keyframes pour {
		to {
			opacity: 1;
			transform: scale(2.2) rotate(50deg);
		}
	}
	@keyframes orbit {
		12%,
		90% {
			opacity: 1;
		}
		to {
			opacity: 0;
			transform: rotate(1000deg);
		}
	}
	@keyframes gather {
		0% {
			opacity: 0;
			transform: translate(var(--dx), var(--dy));
		}
		25% {
			opacity: 1;
		}
		100% {
			opacity: 0;
			transform: none;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.old,
		.old path,
		.glow,
		.master .old,
		.rays,
		.orbit,
		.ember,
		.dot {
			animation: none;
		}
	}
</style>
