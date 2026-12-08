<script lang="ts">
	// The scoreboard (canvas ScoreDesk, ScorePhone): a podium, then everyone. Ranked by Score, then
	// Points; the chips sort by one thing, the tabs show one side.
	import * as brain from '#lib/api.ts';
	import type { ScoreSort, Side } from '#lib/api.ts';
	import { initials, played } from '#lib/names.ts';
	import { sorts, tierColour, whereLine } from '#lib/score.ts';

	let side = $state<Side | ''>('');
	let sort = $state<ScoreSort>('score');
	const data = $derived(Promise.all([brain.scoreboard(side, sort), brain.me()]));
	const now = Date.now();
	const tabs: { key: Side | ''; label: string }[] = [
		{ key: '', label: 'Everyone' },
		{ key: 'magma', label: 'Magma' },
		{ key: 'aqua', label: 'Aqua' }
	];
	const value = (r: brain.ScoreRow) =>
		sort === 'points'
			? `${r.points}`
			: sort === 'badges'
				? `${r.badges}`
				: sort === 'dex'
					? `${r.dex}`
					: sort === 'turf'
						? r.turf.toFixed(0)
						: sort === 'time'
							? played(r.playSeconds)
							: `${r.score}`;
</script>

<main>
	<header>
		<h1>Scores</h1>
		<div class="tabs" role="tablist">
			{#each tabs as t (t.key)}
				<button role="tab" class="pill" aria-selected={side === t.key} onclick={() => (side = t.key)}>{t.label}</button>
			{/each}
		</div>
		<div class="chips">
			{#each sorts as s (s.key)}
				<button class="chip" aria-pressed={sort === s.key} onclick={() => (sort = s.key)}>{s.label}</button>
			{/each}
		</div>
	</header>

	{#await data then [rows, me]}
		{#if rows.length === 0}
			<p class="muted">No scores yet: they appear with each trainer's first report from the game.</p>
		{:else}
			<ol class="podium">
				{#each rows.slice(0, 3) as r (r.pib)}
					<li data-side={r.side} class:you={r.pib === me?.id}>
						<a href="/trainer/{r.pib}">
							<span class="num rank">#{r.rank}</span>
							<span class="avatar">{initials(r.name)}</span>
							<b>{r.name}</b>
							<small>{r.title} · {r.grade}</small>
							<span class="num big">{value(r)}</span>
						</a>
					</li>
				{/each}
			</ol>

			<table>
				<thead>
					<tr><th>#</th><th>Pib</th><th class="wide">Where</th><th class="wide">Party</th><th>Badges</th><th>Dex</th><th>Turf</th><th>Score</th></tr>
				</thead>
				<tbody>
					{#each rows as r (r.pib)}
						<tr data-side={r.side} class:you={r.pib === me?.id} class:away={!r.where.online}>
							<td class="num">{r.rank}</td>
							<td>
								<a href="/trainer/{r.pib}"><i class="side"></i><b>{r.name}</b></a>
								<small>{r.title}</small>
							</td>
							<td class="wide"><small>{whereLine(r.where, now)}</small></td>
							<td class="wide">
								{#each r.party as m, i (i)}<i class="dot" style:background={tierColour[m.tier]} title="No. {m.dex} · Lv {m.level} · {m.tier}"></i>{/each}
							</td>
							<td class="num">{r.badges}</td>
							<td class="num">{r.dex}</td>
							<td class="num">{r.turf.toFixed(0)}</td>
							<td class="num score">{sort === 'score' ? r.score : value(r)}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		{/if}
	{:catch e}
		<p class="down" role="alert">{e.message}</p>
	{/await}
</main>

<style>
	main {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
	}
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 1rem;
	}
	header h1 {
		margin: 0 auto 0 0;
	}
	.tabs,
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}
	.tabs button[aria-selected='true'],
	.chip[aria-pressed='true'] {
		background: var(--text);
		color: var(--bg);
	}
	.chip {
		border: 0;
		cursor: pointer;
		min-height: 0;
	}
	.podium {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 1rem;
	}
	.podium a {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 0.4rem;
		padding: 1.25rem 1rem;
		border-radius: 18px;
		background: var(--accent-deep);
		color: var(--text);
		text-decoration: none;
		text-align: center;
	}
	.podium li.you a {
		box-shadow: inset 0 0 0 2px var(--accent);
	}
	.podium small {
		color: var(--accent-tint);
	}
	.rank {
		color: var(--accent);
	}
	.big {
		font-size: 1.75rem;
	}
	.avatar {
		width: 48px;
		height: 48px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--accent);
		color: var(--accent-ink);
		font-weight: 700;
	}
	table {
		width: 100%;
		border-collapse: collapse;
	}
	th {
		text-align: left;
		font-family: var(--font-label);
		font-size: 0.75rem;
		font-weight: 400;
		color: var(--muted);
		padding: 0.5rem;
	}
	td {
		padding: 0.6rem 0.5rem;
		border-top: 1px solid var(--rule);
		vertical-align: middle;
	}
	td small {
		display: block;
		color: var(--muted);
	}
	td a {
		color: var(--text);
		text-decoration: none;
	}
	/* Away: greyed, not faded (opacity 0.6 took text under 4.5:1); the side bar and dots fade. */
	tr.away td,
	tr.away a,
	tr.away .score {
		color: var(--muted);
	}
	tr.away .side,
	tr.away .dot {
		opacity: 0.6;
	}
	tr.you {
		background: var(--accent-deep);
	}
	.side {
		display: inline-block;
		width: 4px;
		height: 1em;
		margin-right: 0.5rem;
		vertical-align: middle;
		background: var(--accent);
	}
	.dot {
		display: inline-block;
		width: 10px;
		height: 10px;
		margin-right: 3px;
		border-radius: 50%;
	}
	.score {
		color: var(--accent);
		font-size: 1.1rem;
	}
	@media (max-width: 767px) {
		.podium {
			grid-template-columns: minmax(0, 1fr);
		}
		.wide,
		th:nth-child(5),
		th:nth-child(6),
		th:nth-child(7),
		td:nth-child(5),
		td:nth-child(6),
		td:nth-child(7) {
			display: none;
		}
	}
</style>
