<script lang="ts">
	// /play's Your run panel: the Score with its tier gem, the 8 badges (greyed until earned), the way to
	// the next tier, the Pokédex and time played. The gem opens your tiers.
	import * as brain from '#lib/api.ts';
	import Badge from '#lib/Badge.svelte';
	import Odometer from '#lib/Odometer.svelte';
	import TierGem from '#lib/TierGem.svelte';
	import YourTiers from '#lib/YourTiers.svelte';
	import { playTime } from '#lib/nuzlocke.ts';
	import { badgeList } from '#lib/score.ts';
	import { ladder, locked, rankOf, within } from '#lib/tiers.ts';

	let {
		run,
		row,
		card,
		progress
	}: { run: brain.Run | null; row: brain.ScoreRow | null; card: brain.TrainerCard | null; progress: brain.Progress | null } = $props();

	let tiers = $state(false); // the Your tiers dialog
	// Which badges: the trainer card's flags; until it loads, the first N lit.
	const badges = $derived(card ? badgeList(card.badgeFlags) : Array.from({ length: 8 }, (_, i) => i < (progress?.badges ?? 0)));
	const won = $derived(badges.filter(Boolean).length);
	// No score yet: the foot of the ladder.
	const at = $derived(row ?? { score: 0, week: 0, grade: ladder[0].grade, title: ladder[0].name });
	const next = $derived(ladder[rankOf(at.grade) + 1]);
	const lock = $derived(locked(at.score, at.grade));
	const goal = $derived(lock ? `${lock.name} needs the ${lock.needs}` : next ? `${next.name} at ${next.at}, ${next.at - at.score} to go` : 'Top of the ladder');
</script>

<div class="run">
	<button type="button" class="gem" aria-label="Your tiers: {at.title}, grade {at.grade}" title="Your tiers" onclick={() => (tiers = !!run)}><TierGem grade={at.grade} size={50} /></button>
	<div class="score">
		<b class="big num"><Odometer value={at.score} /></b>
		{#if at.week > 0}<small class="num">+{at.week} this week</small>{/if}
		<b class="title">{at.title}</b>
	</div>
	{#if run}<YourTiers bind:open={tiers} grade={at.grade} score={at.score} side={run.side} dates={card?.tiers} />{/if}
	<ul class="badges" aria-label="Badges: {won} of 8 won">
		{#each badges as got, i (i)}<li><Badge n={i + 1} earned={got} size={32} /></li>{/each}
	</ul>
	<span class="track" role="img" aria-label={goal}><span style:transform="scaleX({within(at.score, at.grade) / 100})"></span></span>
	<p class="facts muted">
		<span>{goal}</span>
		{#if progress || !row}<span class="num">Pokédex <b>{progress?.dexOwned ?? 0}</b>, {progress?.dexSeen ?? 0} seen</span><span class="num">Played <b>{playTime(progress?.playSeconds ?? 0)}</b></span>{/if}
	</p>
</div>

<style>
	.run {
		padding: 12px 46px 12px 16px;
		display: grid;
		grid-template-columns: auto auto minmax(0, 1fr);
		align-items: center;
		gap: 8px 14px;
	}
	.gem {
		min-height: 0;
		padding: 0;
		border: 0;
		border-radius: 12px;
		background: none;
		line-height: 0;
	}
	.gem:hover:not(:disabled) {
		background: none;
		transform: scale(1.06);
	}
	.score {
		display: grid;
		grid-template-columns: auto auto;
		justify-content: start;
		align-items: baseline;
		gap: 2px 8px;
		white-space: nowrap;
	}
	.big {
		font: 400 2.05rem/1 var(--poster);
		color: var(--accent-tint);
	}
	.score small {
		font-size: 0.74rem;
		font-weight: 600;
		color: var(--ok);
	}
	.title {
		grid-column: 1 / -1;
		font-size: 0.88rem;
	}
	.badges {
		list-style: none;
		margin: 0;
		padding: 0;
		justify-self: end;
		width: 100%;
		max-width: 22rem;
		display: flex;
		justify-content: space-between;
	}
	.badges li {
		display: flex;
	}
	.track {
		grid-column: 1 / -1;
		height: 8px;
		background: var(--bg);
		border: 2px solid var(--black);
		overflow: hidden;
	}
	.track span {
		display: block;
		height: 100%;
		background: var(--accent);
		transform-origin: left;
		transition: transform 0.8s ease-out;
	}
	.facts {
		margin: 0;
		font-size: 0.78rem;
	}
	.facts {
		grid-column: 1 / -1;
		display: flex;
		flex-wrap: wrap;
		gap: 2px 18px;
	}
	.facts span:first-child {
		flex: 1;
		white-space: nowrap;
	}
	.facts b {
		color: var(--text);
	}
	@container (max-width: 559px) {
		.badges {
			grid-column: 1 / -1;
			max-width: none;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.track span {
			transition: none;
		}
	}
</style>
