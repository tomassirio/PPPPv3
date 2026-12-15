<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	// The scoreboard (canvas SlateScoreDesk, SlateScorePhone): Trainer Score ranks, points this week
	// show small and the sort can rank by them. Desktop: a half-height podium, then the table; phones:
	// the compact list with your row pinned to the bottom.
	// The Records view (4e): one record's board at a time, your row pinned below when outside the top.
	import { page } from '$app/state';
	import Avatar from '#lib/Avatar.svelte';
	import Badge from '#lib/Badge.svelte';
	import * as brain from '#lib/api.ts';
	import type { RecordId, ScoreSort, Side } from '#lib/api.ts';
	import { sideName } from '#lib/names.ts';
	import VetTag from '#lib/VetTag.svelte';
	import TierGem from '#lib/TierGem.svelte';
	import { gapAbove, recordChips, recordValue, sorts, whereLine } from '#lib/score.ts';

	let side = $state<Side | ''>('');
	let sort = $state<ScoreSort>('score');
	let view = $state<'score' | 'records'>(page.url.searchParams.get('view') === 'records' ? 'records' : 'score');
	let record = $state<RecordId>('owned');
	const data = $derived(view === 'score' ? Promise.all([brain.scoreboard(side, sort), brain.me()]) : null);
	const recs = $derived(view === 'records' ? Promise.all([brain.recordBoard(record, side), brain.me()]) : null);
	const day = (at: string) => new Date(at).toLocaleDateString([], { day: 'numeric', month: 'short' });
	const now = Date.now();
	const tabs: { key: Side | ''; label: string }[] = [
		{ key: '', label: 'Everyone' },
		{ key: 'magma', label: 'Magma' },
		{ key: 'aqua', label: 'Aqua' }
	];
	const phoneSorts: { key: ScoreSort; label: string }[] = [
		{ key: 'score', label: 'Trainer Score' },
		{ key: 'week', label: 'This week' }
	];
	const metals = ['metal-gold', 'metal-silver', 'metal-bronze'];
</script>

<svelte:head><title>Scores · PPPPv3</title></svelte:head>

{#snippet who(r: brain.ScoreRow, mine: boolean)}
	<span class="avatar" aria-hidden="true"><Avatar name={r.name} picture={r.picture} /></span>
	<span class="who">
		<span class="name-line"><a href="/trainer/{r.pib}"><b style:color={inkOf(r)}>{r.name}</b></a>{#if mine}<span class="you-chip label">YOU</span>{/if}<VetTag tag={r.veteran} /></span>
		<small class="title-line">{#if r.traitor}<b class="traitor" title="Switched sides">Traitor</b> · {/if}{r.title}<TierGem grade={r.grade} size={16} /></small>
		<small class="where" class:away={!r.where.online}>{whereLine(r.where, now)}</small>
	</span>
{/snippet}

{#snippet score(r: brain.ScoreRow, gap: string | null)}
	<span class="scored">
		<TierGem grade={r.grade} size={20} />
		<span class="score">
			<b class="num">{r.score}</b>
			<small class="num">+{r.week} this week</small>
			{#if gap}<small class="num"><b>{gap}</b></small>{/if}
		</span>
	</span>
{/snippet}

<main>
	<header>
		<div class="title">
			<h1>Scores</h1>
			<p class="muted">
				{view === 'score' ? 'Trainer Score ranks the season. Points this week break ties.' : 'Personal bests since the world began. Speed records rank the fastest first.'}
			</p>
		</div>
		<div class="controls">
			<div class="seg" role="tablist" aria-label="View">
				<button role="tab" aria-selected={view === 'score'} onclick={() => (view = 'score')}>Ranking</button>
				<button role="tab" aria-selected={view === 'records'} onclick={() => (view = 'records')}>Records</button>
			</div>
			<div class="seg" role="tablist" aria-label="Filter by team">
				{#each tabs as t (t.key)}
					<button role="tab" aria-selected={side === t.key} onclick={() => (side = t.key)}>{t.label}</button>
				{/each}
			</div>
			{#if view === 'records'}
				<select class="narrow rec-pick" aria-label="Record" bind:value={record}>
					{#each recordChips as r (r.id)}<option value={r.id}>{r.label}</option>{/each}
				</select>
			{:else}
			<div class="seg wide" role="group" aria-label="Sort by">
				{#each sorts as s (s.key)}
					<button aria-pressed={sort === s.key} onclick={() => (sort = s.key)}>{s.label}</button>
				{/each}
			</div>
			<div class="seg narrow" role="group" aria-label="Sort by">
				{#each phoneSorts as s (s.key)}
					<button aria-pressed={sort === s.key} onclick={() => (sort = s.key)}>{s.label}</button>
				{/each}
			</div>
			<a class="jump wide" href="#me">Jump to me</a>
			{/if}
		</div>
	</header>

	{#snippet recRow(r: brain.RecordRow, you: boolean)}
		<li data-side={r.side} class:you class:gold={r.rank === 1} id={you ? 'me' : undefined}>
			<span class="num muted rank-n">{r.rank}</span>
			<span class="avatar" aria-hidden="true"><Avatar name={r.name} picture={r.picture} /></span>
			<span class="who">
				<span class="name-line"><a href="/trainer/{r.pib}"><b style:color={inkOf(r)}>{r.name}</b></a>{#if you}<span class="you-chip label">YOU</span>{/if}</span>
				<small>{sideName[r.side]} · set {day(r.at)}</small>
			</span>
			<b class="num rec-v">{recordValue(record, r.value)}</b>
		</li>
	{/snippet}

	{#if recs}
		<div class="chips wide" role="group" aria-label="Record">
			{#each recordChips as r (r.id)}
				<button aria-pressed={record === r.id} onclick={() => (record = r.id)}>{r.label}</button>
			{/each}
		</div>
		{#await recs then [b, me]}
			{#if b.rows.length === 0}
				<div class="win empty"><p class="muted">Nobody holds this record yet.</p></div>
			{:else}
				<ol class="recs" aria-label={b.record.name}>
					{#each b.rows as r (r.pib)}{@render recRow(r, r.pib === me?.id)}{/each}
				</ol>
				{#if b.me}
					<ol class="recs pin" aria-label="Your row">{@render recRow(b.me, true)}</ol>
				{/if}
			{/if}
		{:catch e}
			<p class="down" role="alert">{e.message}</p>
		{/await}
	{/if}

	{#if data}
	{#await data then [rows, me]}
		{@const mine = rows.find((r) => r.pib === me?.id)}
		{@const gap = me ? gapAbove(rows, me.id, sort) : null}
		{@const magmaWeek = rows.filter((r) => r.side === 'magma').reduce((s, r) => s + r.week, 0)}
		{@const aquaWeek = rows.filter((r) => r.side === 'aqua').reduce((s, r) => s + r.week, 0)}
		{@const topMover = rows.reduce<brain.ScoreRow | null>((best, r) => (!best || r.week > best.week ? r : best), null)}
		{#if rows.length === 0}
			<div class="win empty">
				<p class="muted">No scores yet — trainers appear here after their first report from the game.</p>
			</div>
		{:else}
			<section class="summary win" aria-label="Weekly momentum">
				{#if side === ''}
					<div class="sum-item">
						<span class="label">THIS WEEK BY SIDE</span>
						<div class="sum-sides">
							<span class="ink num" data-side="magma">Magma +{magmaWeek}</span>
							<span class="muted">·</span>
							<span class="ink num" data-side="aqua">Aqua +{aquaWeek}</span>
						</div>
					</div>
				{/if}
				{#if topMover && topMover.week > 0}
					<div class="sum-item">
						<span class="label">TOP THIS WEEK</span>
						<div class="sum-mover">
							<a class="ink" data-side={topMover.side} href="/trainer/{topMover.pib}"><b style:color={inkOf(topMover)}>{topMover.name}</b></a>
							<span class="num muted">+{topMover.week}</span>
						</div>
					</div>
				{/if}
				<div class="sum-item">
					<span class="label">ACTIVE TRAINERS</span>
					<span class="num">{rows.length}</span>
				</div>
			</section>

			<ol class="podium wide" aria-label="Top three">
				{#each rows.slice(0, 3) as r, i (r.pib)}
					<li data-side={r.side} class="metal-frame {metals[i]}">
						<span class="rank label">#{r.rank}</span>
						{@render who(r, r.pib === me?.id)}
						{@render score(r, null)}
					</li>
				{/each}
			</ol>

			<div class="table-wrap wide">
				<table aria-label="Ranking">
					<thead>
						<tr><th>#</th><th>Trainer</th><th>Party</th><th>Badges</th><th>Dex</th><th>Turf</th><th>Score</th></tr>
					</thead>
					<tbody>
						{#each rows as r (r.pib)}
							{@const you = r.pib === me?.id}
							<tr data-side={r.side} class:you id={you ? 'me' : undefined}>
								<td class="num muted">{r.rank}</td>
								<td><div class="trainer">{@render who(r, you)}</div></td>
								<td>
									<span class="party" role="img" aria-label="Party of {r.party.length}">
										{#each r.party as m, i (i)}<img class="pi" src={brain.dexSprite(m.dex)} alt="" width="26" height="26" loading="lazy" title="Lv {m.level} · {m.tier}" onerror={(e) => ((e.currentTarget as HTMLImageElement).hidden = true)} />{/each}
									</span>
								</td>
								<td class="num"><span class="bdg">{#if r.badges}<Badge n={Math.min(r.badges, 8)} size={16} />{/if}{r.badges}</span></td>
								<td class="num">{r.dex}</td>
								<td class="num">{r.turf.toFixed(0)}</td>
								<td>{@render score(r, you ? gap : null)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>

			<!-- Phones: the compact list, your row pinned to the bottom while you scroll. -->
			<ol class="list narrow">
				{#each rows as r (r.pib)}
					<li data-side={r.side} class:you={r.pib === me?.id} class:top3={r.rank <= 3}>
						<span class="num muted rank-n r{r.rank <= 3 ? r.rank : 0}">{r.rank}</span>
						{@render who(r, r.pib === me?.id)}
						{@render score(r, null)}
					</li>
				{/each}
			</ol>
			{#if mine}
				<div class="pinned narrow" data-side={mine.side}>
					<span class="num rank-n">{mine.rank}</span>
					{@render who(mine, true)}
					{@render score(mine, gap)}
				</div>
			{/if}
		{/if}
	{:catch e}
		<p class="down" role="alert">{e.message}</p>
	{/await}
	{/if}
</main>

<style>
	/* Badges: the count, after the latest badge (they come in order). */
	.bdg {
		display: inline-flex;
		align-items: center;
		gap: 4px;
	}
	main {
		display: flex;
		flex-direction: column;
		gap: 1.25rem;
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
	.jump {
		color: var(--accent-tint);
		font-size: 0.85rem;
	}
	.empty {
		text-align: center;
		padding: 2.5rem 1.5rem;
	}
	.empty p {
		margin: 0;
	}
	.avatar {
		width: 32px;
		height: 32px;
		flex-shrink: 0;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--accent);
		color: var(--accent-ink);
		font-weight: 700;
		font-size: 12px;
	}
	.who {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
	}
	.who a {
		color: var(--text);
		text-decoration: none;
	}
	.who a:hover {
		text-decoration: underline;
	}
	.who small {
		color: var(--muted);
		font-size: 0.78rem;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.who .where:not(.away) {
		color: var(--text-2);
	}
	.you-chip {
		margin-left: 0.4rem;
		padding: 0 0.35rem;
		border-radius: 5px;
		background: var(--accent);
		color: var(--accent-ink);
	}
	.scored {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: 10px;
	}
	.title-line :global(.gem) {
		margin-left: 6px;
		vertical-align: -3px;
	}
	.score {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		white-space: nowrap;
		min-width: 6.5rem; /* fixed so every row's tier gem lines up */
	}
	.score > b {
		font-size: 1.15rem;
		color: var(--accent-tint);
	}
	.score small {
		color: var(--muted);
		font-size: 0.75rem;
	}
	.score small b {
		color: var(--text-2);
	}

	/* Half a podium: one row of three, 96px tall. */
	.podium {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 1rem;
	}
	.podium li {
		height: 96px;
		box-sizing: border-box;
		padding: 0 1rem;
		border-radius: 14px;
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}
	.podium .rank {
		color: var(--m-hi);
	}
	.podium .avatar {
		width: 48px;
		height: 48px;
		font-size: 15px;
	}
	.podium .score > b {
		font-size: 1.6rem;
	}

	.summary {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.75rem 1.75rem;
		padding: 0.85rem 1.15rem;
	}
	.sum-item {
		display: flex;
		flex-direction: column;
		gap: 3px;
	}
	.sum-sides,
	.sum-mover {
		display: inline-flex;
		align-items: baseline;
		gap: 0.45rem;
		font-size: 0.92rem;
	}
	.sum-mover a {
		text-decoration: none;
	}
	.sum-mover a:hover {
		text-decoration: underline;
	}

	.table-wrap {
		background: var(--panel);
		border: 1px solid var(--border);
		border-radius: 14px;
		overflow-x: auto;
	}
	table {
		width: 100%;
		border-collapse: collapse;
	}
	th {
		text-align: left;
		font-family: var(--font-label);
		font-size: 0.72rem;
		font-weight: 400;
		text-transform: uppercase;
		color: var(--muted);
		padding: 0.6rem 0.9rem;
		background: var(--sunk);
	}
	th:last-child {
		text-align: right;
	}
	td {
		padding: 0.5rem 0.9rem;
		border-top: 1px solid var(--rule);
		vertical-align: middle;
	}
	tr.you {
		background: var(--accent-soft);
		scroll-margin-top: 4rem;
	}
	.trainer {
		display: flex;
		align-items: center;
		gap: 0.6rem;
	}
	.party {
		display: flex;
		gap: 2px;
	}
	.party img {
		width: 26px;
		height: 26px;
	}

	.list {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.list li,
	.pinned {
		min-height: 60px;
		box-sizing: border-box;
		align-items: center;
		gap: 0.6rem;
		padding: 0 0.75rem;
		border-bottom: 1px solid var(--rule);
	}
	.list .title-line,
	.pinned .title-line {
		display: none; /* the trainer card has it */
	}
	.list li {
		display: flex;
	}
	.list li.you {
		background: var(--accent-soft);
	}
	.rank-n {
		width: 1.75rem;
		text-align: center;
		flex-shrink: 0;
	}
	.rank-n.r1,
	.rank-n.r2,
	.rank-n.r3 {
		height: 1.75rem;
		border-radius: 50%;
		display: grid;
		place-items: center;
		font-size: 0.78rem;
	}
	.rank-n.r1 {
		background: linear-gradient(145deg, #f8d878, #c48e1a);
		color: #1a1202;
	}
	.rank-n.r2 {
		background: linear-gradient(145deg, #e2e8f0, #94a3b8);
		color: #0f172a;
	}
	.rank-n.r3 {
		background: linear-gradient(145deg, #e09f6d, #9b592c);
		color: #1c0f06;
	}
	.pinned {
		position: sticky;
		bottom: 0;
		min-height: 64px;
		border-top: 2px solid var(--accent);
		background: color-mix(in srgb, var(--accent) 16%, var(--panel));
		box-shadow: 0 -8px 24px rgb(0 0 0 / 0.55);
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 0.4rem;
	}
	.chips button {
		padding: 0.3rem 0.75rem;
		border-radius: 999px;
		border: 1px solid var(--border);
		background: var(--panel);
		color: var(--text-2);
		font-size: 0.85rem;
		cursor: pointer;
	}
	.chips button[aria-pressed='true'] {
		background: var(--accent);
		border-color: var(--accent);
		color: var(--accent-ink);
	}
	.rec-pick {
		padding: 0.35rem 0.6rem;
		border-radius: 8px;
		background: var(--panel);
		color: var(--text);
		border: 1px solid var(--border);
	}
	.recs {
		list-style: none;
		margin: 0;
		padding: 0;
		background: var(--panel);
		border: 1px solid var(--border);
		border-radius: 14px;
		overflow: hidden;
	}
	.recs li {
		display: flex;
		align-items: center;
		gap: 0.7rem;
		min-height: 58px;
		padding: 0 0.9rem;
	}
	.recs li + li {
		border-top: 1px solid var(--rule);
	}
	.recs li.gold .rank-n {
		color: var(--gold);
		font-weight: 700;
	}
	.recs li.you {
		background: var(--accent-soft);
	}
	.rec-v {
		font-size: 1.15rem;
		color: var(--accent-tint);
		white-space: nowrap;
	}
	.recs.pin {
		position: sticky;
		bottom: 0;
		border: 2px solid var(--accent);
		background: color-mix(in srgb, var(--accent) 14%, var(--panel));
	}
	.narrow {
		display: none !important;
	}
	@media (max-width: 767px) {
		.wide {
			display: none !important;
		}
		.list.narrow {
			display: block !important;
		}
		.seg.narrow,
		.pinned.narrow {
			display: flex !important;
		}
		select.narrow {
			display: block !important;
		}
	}
</style>
