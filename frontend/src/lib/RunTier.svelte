<script lang="ts">
	// Your run's Trainer Score with its gem (trainer tiers): the score rolls when it rises (Odometer, +N
	// floats off), the bar fills the tier (scaleX: transform only) with the next gem greyed at its end,
	// and a next tier the points reached without the game (Champion needs the Hall of Fame) shows a
	// padlock that wiggles once.
	import Odometer from './Odometer.svelte';
	import TierGem from './TierGem.svelte';
	import { ladder, locked, rankOf, within } from './tiers.ts';

	let {
		score,
		grade,
		title,
		week,
		gem = 56,
		ontiers
	}: { score: number; grade: string; title: string; week: number; gem?: number; ontiers?: () => void } = $props();

	const next = $derived(ladder[rankOf(grade) + 1]);
	const lock = $derived(locked(score, grade));
	const fill = $derived(within(score, grade) / 100);
</script>

<div class="run-tier">
	{#if ontiers}
		<button type="button" class="gem-btn" aria-label="Your tiers: {title}, grade {grade}" title="Your tiers" onclick={ontiers}><TierGem {grade} size={gem} /></button>
	{:else}
		<TierGem {grade} size={gem} />
	{/if}
	<span class="lines">
		<span class="top"><b class="big num"><Odometer value={score} /></b><small class="num" class:muted={week <= 0}>{week > 0 ? `+${week} this week` : 'Nothing yet this week'}</small></span>
		<b class="title">{title}</b>
	</span>
</div>
<div class="bar">
	<span class="track" role="img" aria-label={next ? `${score}, ${next.name} at ${next.at}` : `${score}, top of the ladder`}>
		<span class="fill" style:transform="scaleX({fill})"></span>
	</span>
	{#if next}<span class="next" aria-hidden="true"><TierGem grade={next.grade} size={20} still /></span>{/if}
</div>
<p class="line muted small">
	{#if lock}
		<span class="lock" aria-hidden="true">
			<svg viewBox="0 0 10 12" shape-rendering="crispEdges"><g fill="currentColor"><rect x="2" y="0" width="6" height="1" /><rect x="1" y="1" width="1" height="4" /><rect x="8" y="1" width="1" height="4" /><rect x="0" y="5" width="10" height="7" /></g><rect x="4" y="7" width="2" height="3" fill="var(--panel)" /></svg>
		</span>
		{lock.name} needs the {lock.needs}
	{:else if next}
		{next.name} at {next.at} · {next.at - score} to go
	{:else}
		Top of the ladder
	{/if}
</p>

<style>
	.gem-btn {
		padding: 0;
		border: 0;
		background: none;
		line-height: 0;
		border-radius: 12px;
		cursor: pointer;
		transition: transform 0.15s;
	}
	.gem-btn:hover {
		transform: scale(1.06);
	}
	.run-tier {
		display: flex;
		align-items: center;
		gap: 14px;
	}
	.lines {
		display: flex;
		flex-direction: column;
		gap: 4px;
		min-width: 0;
	}
	.top {
		display: flex;
		align-items: baseline;
		gap: 10px;
	}
	.big {
		font-size: 2.2rem;
		font-weight: 800;
		line-height: 1;
		color: var(--accent-tint);
	}
	.top small {
		font-size: 0.78rem;
		font-weight: 600;
		color: var(--good, #3fae4a);
	}
	.top small.muted {
		color: var(--text-2);
	}
	.title {
		font-size: 0.92rem;
	}
	.bar {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.track {
		position: relative;
		flex: 1;
		height: 8px;
		border-radius: 999px;
		background: var(--bg);
		box-shadow: inset 0 0 0 1px var(--border);
		overflow: hidden;
	}
	.fill {
		position: absolute;
		inset: 0;
		border-radius: 999px;
		background: linear-gradient(90deg, var(--accent-shade), var(--accent) 70%, var(--accent-tint));
		transform-origin: left;
		transition: transform 0.8s ease-out;
	}
	.next {
		opacity: 0.4;
		filter: grayscale(1);
		line-height: 0;
	}
	.line {
		margin: 0;
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.lock {
		display: inline-block;
		width: 10px;
		height: 12px;
		color: var(--gold);
		transform-origin: 50% 0;
		animation: wiggle 0.9s 0.3s ease-in-out;
	}
	.lock svg {
		display: block;
		width: 100%;
		height: 100%;
	}
	@keyframes wiggle {
		15%,
		55% {
			transform: rotate(-14deg);
		}
		35%,
		75% {
			transform: rotate(12deg);
		}
		90% {
			transform: rotate(-4deg);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.fill {
			transition: none;
		}
		.lock {
			animation: none;
		}
	}
</style>
