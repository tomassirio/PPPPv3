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
		<div class="title">
			<h1>Scoreboard</h1>
			<p class="muted">Hoenn trainers ranked by score, progress, and territory.</p>
		</div>
		<div class="controls">
			<div class="seg" role="tablist" aria-label="Filter by team">
				{#each tabs as t (t.key)}
					<button role="tab" aria-selected={side === t.key} onclick={() => (side = t.key)}>{t.label}</button>
				{/each}
			</div>
			<div class="seg" role="group" aria-label="Sort by">
				{#each sorts as s (s.key)}
					<button aria-pressed={sort === s.key} onclick={() => (sort = s.key)}>{s.label}</button>
				{/each}
			</div>
		</div>
	</header>

	{#await data then [rows, me]}
		{#if rows.length === 0}
			<div class="win empty">
				<p class="muted">No scores yet — trainers appear here after their first report from the game.</p>
			</div>
		{:else}
			{@const metals = ['metal-gold', 'metal-silver', 'metal-bronze']}
			<ol class="podium" class:three={rows.length >= 3}>
				{#each rows.slice(0, 3) as r, idx (r.pib)}
					<li data-side={r.side} class="pod-item rank-{idx + 1}" class:you={r.pib === me?.id}>
						<a href="/trainer/{r.pib}" class="metal-frame {metals[idx]}">
							<span class="rank-badge label">#{r.rank}</span>
							<span class="avatar">{initials(r.name)}</span>
							<b>{r.name}</b>
							<small>{r.title} · {r.grade}</small>
							<span class="num big">{value(r)}</span>
						</a>
					</li>
				{/each}
			</ol>

			<div class="table-wrap">
				<table>
					<thead>
						<tr><th>#</th><th>Trainer</th><th class="wide">Where</th><th class="wide">Party</th><th>Badges</th><th>Dex</th><th>Turf</th><th>Score</th></tr>
					</thead>
					<tbody>
						{#each rows as r (r.pib)}
							<tr data-side={r.side} class:you={r.pib === me?.id} class:away={!r.where.online}>
								<td class="num muted">{r.rank}</td>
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
			</div>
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
		align-items: flex-end;
		justify-content: space-between;
		gap: 1rem;
	}
	.title p {
		margin: 0.3rem 0 0;
		font-size: 0.9rem;
	}
	.controls {
		display: flex;
		flex-wrap: wrap;
		gap: 0.6rem;
		align-items: center;
	}
	.empty {
		text-align: center;
		padding: 2.5rem 1.5rem;
	}
	.empty p {
		margin: 0;
	}
	.podium {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
		gap: 1rem;
		align-items: end;
	}
	.podium.three {
		grid-template-columns: minmax(0, 1fr) minmax(0, 1.12fr) minmax(0, 1fr);
	}
	.podium.three .rank-1 {
		order: 2;
	}
	.podium.three .rank-2 {
		order: 1;
	}
	.podium.three .rank-3 {
		order: 3;
	}
	.podium a {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 0.45rem;
		padding: 1.35rem 1rem;
		border-radius: 14px;
		color: var(--text);
		text-decoration: none;
		text-align: center;
		transition: transform 140ms ease;
	}
	.podium.three .rank-1 a {
		padding: 1.75rem 1.25rem;
	}
	.podium a:hover {
		transform: translateY(-2px);
	}
	.podium b {
		font-size: 1rem;
	}
	.podium small {
		color: var(--muted);
		font-size: 0.8rem;
	}
	.rank-badge {
		color: var(--m-hi);
	}
	.big {
		font-size: 1.85rem;
		color: var(--accent-tint);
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
	.table-wrap {
		background: var(--panel);
		border: 1px solid var(--border);
		border-radius: 14px;
		overflow: hidden;
	}
	table {
		width: 100%;
		border-collapse: collapse;
	}
	th {
		text-align: left;
		font-family: var(--font-label);
		font-size: 0.7rem;
		font-weight: 400;
		text-transform: uppercase;
		color: var(--muted);
		padding: 0.75rem 0.9rem;
		background: var(--sunk);
	}
	td {
		padding: 0.75rem 0.9rem;
		border-top: 1px solid var(--rule);
		vertical-align: middle;
	}
	td small {
		display: block;
		color: var(--muted);
		font-size: 0.8rem;
	}
	td a {
		color: var(--text);
		text-decoration: none;
	}
	td a:hover {
		text-decoration: underline;
	}
	/* Away: greyed, not faded (opacity 0.6 took text under 4.5:1); the side bar and dots fade. */
	tr.away td,
	tr.away a,
	tr.away .score {
		color: var(--muted);
	}
	tr.away .side,
	tr.away .dot {
		opacity: 0.55;
	}
	tr.you {
		background: var(--accent-soft);
	}
	.side {
		display: inline-block;
		width: 4px;
		height: 1em;
		border-radius: 2px;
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
		color: var(--accent-tint);
		font-size: 1.05rem;
	}
	@media (max-width: 767px) {
		.podium,
		.podium.three {
			grid-template-columns: minmax(0, 1fr);
		}
		.podium.three .rank-1,
		.podium.three .rank-2,
		.podium.three .rank-3 {
			order: 0;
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
