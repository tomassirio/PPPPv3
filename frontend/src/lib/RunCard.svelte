<script lang="ts">
	// /play's Your run card, after PPPPv2's GameStatus: the Score with its tier gem and the next tier (RunTier), the 8 badges (greyed
	// until earned), the Pokédex, time played and the one thing that would raise the Score most.
	import * as brain from '#lib/api.ts';
	import Badge from '#lib/Badge.svelte';
	import RunTier from '#lib/RunTier.svelte';
	import YourTiers from '#lib/YourTiers.svelte';
	import { gameName } from '#lib/names.ts';
	import { playTime } from '#lib/nuzlocke.ts';
	import { advice, badgeList } from '#lib/score.ts';

	let {
		run,
		row,
		card,
		progress
	}: { run: brain.Run | null; row: brain.ScoreRow | null; card: brain.TrainerCard | null; progress: brain.Progress | null } = $props();

	const NATIONAL = 386;
	let tiers = $state(false); // the Your tiers dialog
	// Which badges: the trainer card's flags; until it loads, the first N lit.
	const badges = $derived(card ? badgeList(card.badgeFlags) : Array.from({ length: 8 }, (_, i) => i < (progress?.badges ?? 0)));
	const won = $derived(badges.filter(Boolean).length);
	const tip = $derived(card ? advice(card.parts, card.badges, card.hallOfFame)[0] : undefined);
</script>

<section class="card run" aria-labelledby="run-h">
	<div class="head">
		<h2 id="run-h">Your run{#if run}<span class="game">{' · '}{gameName[run.game]}</span>{/if}</h2>
		{#if progress?.trainer}<span class="trainer label">{progress.trainer}</span>{/if}
		{#if row}<a class="rank num" href="/scoreboard#me" title="Your place on the scoreboard">#{row.rank}</a>{/if}
	</div>

	{#if row}
		<RunTier score={row.score} grade={row.grade} title={row.title} week={row.week} ontiers={run ? () => (tiers = true) : undefined} />
		{#if run}<YourTiers bind:open={tiers} grade={row.grade} score={row.score} side={run.side} dates={card?.tiers} />{/if}
	{/if}

	{#if progress}
		<div class="row">
			<span class="k">Badges</span>
			<span class="v num">{won} of 8</span>
		</div>
		<ul class="badges" aria-label="Badges: {won} of 8 won">
			{#each badges as got, i (i)}<li><Badge n={i + 1} earned={got} size={32} /></li>{/each}
		</ul>
		<div class="row">
			<span class="k">Pokédex</span>
			<span class="v"><b class="num">{progress.dexOwned}</b> caught <span class="muted">· {progress.dexSeen} seen</span></span>
		</div>
		<div class="track dex" role="meter" aria-label="Pokédex caught" aria-valuemin="0" aria-valuemax={NATIONAL} aria-valuenow={progress.dexOwned}>
			<span style:width="{(progress.dexOwned / NATIONAL) * 100}%"></span>
		</div>
		<div class="row">
			<span class="k">Time played</span>
			<span class="v num">{playTime(progress.playSeconds)}</span>
		</div>
		{#if tip}
			<p class="tip"><span class="k">Next</span> {tip.hint}</p>
		{/if}
	{:else}
		<p class="muted">Badges and your Pokédex show up here once your game is past the title screen.</p>
	{/if}
</section>

<style>
	.card {
		padding: 14px 16px;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.head {
		display: flex;
		align-items: baseline;
		gap: 10px;
		min-width: 0;
	}
	h2 {
		margin: 0;
		font-size: 1rem;
		font-weight: 700;
		white-space: nowrap;
	}
	.game {
		color: var(--accent-tint);
	}
	.trainer {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.rank {
		margin-left: auto;
		color: var(--accent-tint);
		text-decoration: none;
		font-size: 1rem;
	}
	.rank:hover {
		text-decoration: underline;
	}
	.track {
		height: 6px;
		border-radius: 999px;
		background: var(--sunk);
		overflow: hidden;
	}
	.track span {
		display: block;
		height: 100%;
		border-radius: 999px;
		background: var(--accent);
	}
	.track.dex span {
		background: var(--ok);
	}
	.row {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: 8px;
		margin-top: 4px;
		font-size: 0.85rem;
	}
	.k {
		color: var(--muted);
	}
	.v {
		color: var(--text-2);
	}
	.v b {
		color: var(--text);
	}
	.badges {
		list-style: none;
		margin: -2px 0 0;
		padding: 5px 6px;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
		display: grid;
		grid-template-columns: repeat(8, 1fr);
		justify-items: center;
		gap: 4px;
	}
	.badges li {
		display: flex;
	}
	.tip {
		margin: 4px 0 0;
		padding: 8px 10px;
		border-radius: 9px;
		background: var(--sunk);
		border: 1px solid var(--border);
		font-size: 0.81rem;
		line-height: 1.4;
		color: var(--text-2);
	}
	.tip .k {
		margin-right: 4px;
		font-weight: 700;
		color: var(--accent-tint);
	}
</style>
