<script lang="ts">
	// /play's Your run card, after PPPPv2's GameStatus: the Score and the next title, the 8 badges (greyed
	// until earned), the Pokédex, time played and the one thing that would raise the Score most.
	import * as brain from '#lib/api.ts';
	import Badge from '#lib/Badge.svelte';
	import { gameName } from '#lib/names.ts';
	import { playTime } from '#lib/nuzlocke.ts';
	import { advice, badgeList, nextTitle } from '#lib/score.ts';

	let {
		run,
		row,
		card,
		progress
	}: { run: brain.Run | null; row: brain.ScoreRow | null; card: brain.TrainerCard | null; progress: brain.Progress | null } = $props();

	const NATIONAL = 386;
	const next = $derived(row ? nextTitle(row.score, row.title, card?.hallOfFame) : null);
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
		<div class="score">
			<span class="big num">{row.score}</span>
			<span class="lines">
				<b>{row.title} <span class="grade" title="Grade">{row.grade}</span></b>
				<small class="muted">{row.week > 0 ? `+${row.week} this week` : 'Nothing yet this week'}</small>
			</span>
		</div>
		{#if next}
			<div class="track" role="img" aria-label="{row.score} of {next.at} to {next.name}">
				<span style:width="{Math.min(100, (row.score / next.at) * 100)}%"></span>
			</div>
			<p class="muted next">{next.line}</p>
		{/if}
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
	.score {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.big {
		font-size: 2.5rem;
		font-weight: 800;
		line-height: 1;
		color: var(--accent-tint);
	}
	.lines {
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 0;
	}
	.lines b {
		font-size: 0.95rem;
	}
	.lines small {
		font-size: 0.78rem;
	}
	.grade {
		display: inline-block;
		margin-left: 4px;
		padding: 0 6px;
		border-radius: 5px;
		background: var(--accent-soft);
		color: var(--accent-tint);
		font-size: 0.78rem;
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
	.next {
		margin: -4px 0 4px;
		font-size: 0.8rem;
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
		padding: 0;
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
		padding-top: 10px;
		border-top: 1px solid var(--rule);
		font-size: 0.83rem;
		line-height: 1.4;
		color: var(--text);
	}
	.tip .k {
		margin-right: 4px;
		font-weight: 700;
		color: var(--accent-tint);
	}
</style>
