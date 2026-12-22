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
	const next = $derived(row ? ladder[rankOf(row.grade) + 1] : undefined);
	const lock = $derived(row ? locked(row.score, row.grade) : null);
	const goal = $derived(lock ? `${lock.name} needs the ${lock.needs}` : next && row ? `${next.name} at ${next.at}, ${next.at - row.score} to go` : 'Top of the ladder');
</script>

<div class="run">
	{#if row}
		<button type="button" class="gem" aria-label="Your tiers: {row.title}, grade {row.grade}" title="Your tiers" onclick={() => (tiers = !!run)}><TierGem grade={row.grade} size={50} /></button>
		<div class="score">
			<b class="big num"><Odometer value={row.score} /></b>
			{#if row.week > 0}<small class="num">+{row.week} this week</small>{/if}
			<b class="title">{row.title}</b>
		</div>
		{#if run}<YourTiers bind:open={tiers} grade={row.grade} score={row.score} side={run.side} dates={card?.tiers} />{/if}
	{/if}
	{#if progress}
		<ul class="badges" aria-label="Badges: {won} of 8 won">
			{#each badges as got, i (i)}<li><Badge n={i + 1} earned={got} size={32} /></li>{/each}
		</ul>
	{:else}
		<p class="wait muted">Badges and your Pokédex show up here once your game is past the title screen.</p>
	{/if}
	{#if row}
		<span class="track" role="img" aria-label={goal}><span style:transform="scaleX({within(row.score, row.grade) / 100})"></span></span>
	{/if}
	<p class="facts muted">
		{#if row}<span>{goal}</span>{/if}
		{#if progress}<span class="num">Pokédex <b>{progress.dexOwned}</b>, {progress.dexSeen} seen</span><span class="num">Played <b>{playTime(progress.playSeconds)}</b></span>{/if}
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
		font-size: 2rem;
		font-weight: 800;
		line-height: 1;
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
		border-radius: 999px;
		background: var(--bg);
		box-shadow: inset 0 0 0 1px var(--border);
		overflow: hidden;
	}
	.track span {
		display: block;
		height: 100%;
		border-radius: inherit;
		background: linear-gradient(90deg, var(--accent-shade), var(--accent) 70%, var(--accent-tint));
		transform-origin: left;
		transition: transform 0.8s ease-out;
	}
	.facts,
	.wait {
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
