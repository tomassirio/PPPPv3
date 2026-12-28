<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	// The scoreboard: the top three on a podium in their sides' colours, everyone else a slab, yours turned
	// (cream in Dark, black in Light) and pinned while it is out of sight; plus the Records view.
	import { onMount } from 'svelte';
	import { prefersReducedMotion } from 'svelte/motion';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import Avatar from '#lib/Avatar.svelte';
	import * as brain from '#lib/api.ts';
	import type { RecordId, ScoreSort, Side } from '#lib/api.ts';
	import { sideName } from '#lib/names.ts';
	import VetTag from '#lib/VetTag.svelte';
	import TierGem from '#lib/TierGem.svelte';
	import { icons } from '#lib/icons.ts';
	import { gapAbove, recordChips, recordValue, sorts, whereLine } from '#lib/score.ts';

	const validRecord = (v: string | null): RecordId => (recordChips.some((r) => r.id === v) ? (v as RecordId) : 'owned');
	const validSide = (v: string | null): Side | '' => (v === 'magma' || v === 'aqua' ? v : '');

	let side = $state<Side | ''>(validSide(page.url.searchParams.get('side')));
	let sort = $state<ScoreSort>('score');
	let view = $state<'score' | 'records'>(page.url.searchParams.get('view') === 'records' ? 'records' : 'score');
	let record = $state<RecordId>(validRecord(page.url.searchParams.get('record')));
	const data = $derived(view === 'score' ? Promise.all([brain.scoreboard(side, sort), brain.me()]) : null);
	const recs = $derived(view === 'records' ? Promise.all([brain.recordBoard(record, side), brain.me()]) : null);
	const day = (at: string) => new Date(at).toLocaleDateString([], { day: 'numeric', month: 'short' });
	let now = $state(Date.now());

	function syncUrl() {
		const u = new URL(page.url.href);
		if (view === 'records') {
			u.searchParams.set('view', 'records');
			u.searchParams.set('record', record);
		} else {
			u.searchParams.delete('view');
			u.searchParams.delete('record');
		}
		if (side) u.searchParams.set('side', side);
		else u.searchParams.delete('side');
		const next = u.pathname + u.search + u.hash;
		if (next !== page.url.pathname + page.url.search + page.url.hash) {
			goto(next, { replaceState: true, reset: false });
		}
	}

	onMount(() => {
		const sp = page.url.searchParams;
		if (sp.get('view') === 'records') view = 'records';
		if (sp.has('record')) record = validRecord(sp.get('record'));
		if (sp.has('side')) side = validSide(sp.get('side'));
		const id = setInterval(() => (now = Date.now()), 30_000);
		return () => clearInterval(id);
	});

	const tabs: { key: Side | ''; label: string }[] = [
		{ key: '', label: 'Everyone' },
		{ key: 'magma', label: 'Magma' },
		{ key: 'aqua', label: 'Aqua' }
	];
	const phoneSorts: { key: ScoreSort; label: string }[] = [
		{ key: 'score', label: 'Score' },
		{ key: 'week', label: 'Week' }
	];

	// Track whether the viewer's own row is currently visible in the list so the pinned
	// bar only shows when scrolled away (never duplicated right under itself on short lists).
	let mineVisible = $state(true);
	function observeMine(el: HTMLElement, isMine: boolean) {
		if (!isMine || typeof IntersectionObserver === 'undefined') return;
		const io = new IntersectionObserver(
			(entries) => {
				mineVisible = entries[0]?.isIntersecting ?? true;
			},
			{ threshold: 0.2 }
		);
		io.observe(el);
		return {
			destroy() {
				io.disconnect();
				mineVisible = true;
			}
		};
	}

	/** The number runs up to its value, once, as its slab lands. */
	const countUp = (to: number, delay: number) => (el: HTMLElement) => {
		if (prefersReducedMotion.current) return;
		const start = performance.now() + delay;
		let id = 0;
		const step = (t: number) => {
			const k = Math.min(1, Math.max(0, (t - start) / 800));
			el.textContent = String(Math.round(to * (1 - (1 - k) ** 3)));
			if (k < 1) id = requestAnimationFrame(step);
		};
		step(0);
		return () => cancelAnimationFrame(id);
	};
	/** The podium goes up from the third to the first; the list is dealt a row at a time. */
	const stepAt = (i: number) => (2 - i) * 170;
	const rowAt = (n: number) => 120 + Math.min(n, 10) * 45;

	/** Second, first, third: as a podium stands. */
	const podium = (rows: brain.ScoreRow[]) => [rows[1], rows[0], rows[2]].filter(Boolean);
	/** How far a podium step is from the one it chases; the first, from the second. */
	function apart(rows: brain.ScoreRow[], i: number): string {
		const other = rows[i || 1];
		if (!other) return '';
		const n = Math.abs(rows[i].score - (i ? rows[i - 1] : other).score);
		return n === 0 ? 'Tied' : `${n} ${i ? 'behind' : 'ahead'}`;
	}
</script>

<svelte:head><title>Scores · PPPPv3</title></svelte:head>

{#snippet who(r: brain.ScoreRow, mine: boolean)}
	<span class="avatar" aria-hidden="true"><Avatar name={r.name} picture={r.picture} /></span>
	<span class="who">
		<span class="name-line"><a href="/trainer/{r.pib}" style:--len={r.name.length}><b style:color={inkOf(r)}>{r.name}</b></a>{#if mine}<span class="you-chip label">YOU</span>{/if}<VetTag tag={r.veteran} /></span>
		<small class="title-line">{#if r.traitor}<b class="traitor" title="Switched sides">Traitor</b> · {/if}{r.title}</small>
		<small class="where" class:away={!r.where.online}>{whereLine(r.where, now)}</small>
		<small class="stats num">{r.badges} badges, {r.dex} dex, {r.turf.toFixed(0)} turf</small>
	</span>
{/snippet}

{#snippet score(r: brain.ScoreRow, gap: string | null, at: number | null)}
	<span class="scored">
		<TierGem grade={r.grade} size={20} />
		<span class="score">
			{#if at === null}<b class="num">{r.score}</b>{:else}<b class="num" {@attach countUp(r.score, at)}>{r.score}</b>{/if}
			<small class="num">+{r.week} this week</small>
			{#if gap}<small class="num"><b>{gap}</b></small>{/if}
		</span>
	</span>
{/snippet}

<main>
	<header class="win scores-head poster-head">
		<svg class="scores-mark" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d={icons.scores} /></svg>
		<div class="title">
			<h1 class="poster-title">Scores</h1>
		</div>
		<div class="controls">
			<div class="seg view-seg" role="tablist" aria-label="View">
				<button role="tab" aria-selected={view === 'score'} onclick={() => ((view = 'score'), syncUrl())}>Ranking</button>
				<button role="tab" aria-selected={view === 'records'} onclick={() => ((view = 'records'), syncUrl())}>Records</button>
			</div>
			<div class="seg side-seg" role="tablist" aria-label="Filter by team">
				{#each tabs as t (t.key)}
					<button role="tab" aria-selected={side === t.key} onclick={() => ((side = t.key), syncUrl())}>{t.label}</button>
				{/each}
			</div>
			{#if view === 'records'}
				<select class="narrow rec-pick" aria-label="Record" bind:value={record} onchange={syncUrl}>
					{#each recordChips as r (r.id)}<option value={r.id}>{r.label}</option>{/each}
				</select>
			{:else}
				<div class="seg wide" role="group" aria-label="Sort by">
					{#each sorts as s (s.key)}
						<button aria-pressed={sort === s.key} onclick={() => (sort = s.key)}>{s.label}</button>
					{/each}
				</div>
				<div class="seg narrow sort-seg" role="group" aria-label="Sort by">
					{#each phoneSorts as s (s.key)}
						<button aria-pressed={sort === s.key} onclick={() => (sort = s.key)}>{s.label}</button>
					{/each}
				</div>
			{/if}
		</div>
	</header>

	{#snippet recRow(r: brain.RecordRow, you: boolean, n = 0)}
		<li data-side={r.side} class="slab {you ? 'turned' : 'win'}" style:--at="{rowAt(n)}ms">
			<span class="num rank-n">{r.rank}</span>
			<span class="avatar" aria-hidden="true"><Avatar name={r.name} picture={r.picture} /></span>
			<span class="who">
				<span class="name-line"><a href="/trainer/{r.pib}" style:--len={r.name.length}><b style:color={inkOf(r)}>{r.name}</b></a>{#if you}<span class="you-chip label">YOU</span>{/if}</span>
				<small class="rec-sub"><span class="emb side-ico" data-side={r.side} role="img" aria-label={sideName[r.side]}></span>set {day(r.at)}</small>
			</span>
			<b class="num rec-v">{recordValue(record, r.value)}</b>
		</li>
	{/snippet}

	{#if recs}
		<div class="chips wide" role="group" aria-label="Record">
			{#each recordChips as r (r.id)}
				<button aria-pressed={record === r.id} onclick={() => ((record = r.id), syncUrl())}>{r.label}</button>
			{/each}
		</div>
		{#await recs then [b, me]}
			{#if b.rows.length === 0}
				<div class="win empty"><p class="muted">Nobody holds this record yet.</p></div>
			{:else}
				<div class="recs-scroll frame-room">
					<ol class="list" aria-label={b.record.name}>
						{#each b.rows as r, n (r.pib)}{@render recRow(r, r.pib === me?.id, n)}{/each}
					</ol>
					{#if b.me}
						<ol class="list pinned" aria-label="Your row">{@render recRow(b.me, true)}</ol>
					{/if}
				</div>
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
			{#if rows.length === 0}
				<div class="win empty">
					<p class="muted">No scores yet — trainers appear here after their first report from the game.</p>
				</div>
			{:else}
				<div class="board">
					<ol class="steps" aria-label="Top three">
						{#each podium(rows) as r (r.pib)}
							{@const i = rows.indexOf(r)}
							<li class="s{i + 1}" data-side={r.side} style:--len={r.name.length} style:--at="{stepAt(i)}ms">
								<a href="/trainer/{r.pib}">
									<span class="burst"><span class="avatar" aria-hidden="true"><Avatar name={r.name} picture={r.picture} /></span></span>
									<b class="s-name" class:mine={r.pib === me?.id}>{r.name}</b>
									<span class="block">
										<b class="s-place">{i + 1}</b>
										<b class="s-score num" {@attach countUp(r.score, stepAt(i) + 200)}>{r.score}</b>
										<small class="s-gap num">{apart(rows, i)}</small>
									</span>
								</a>
								<span class="s-party" role="img" aria-label="Party of {r.party.length}">
									{#each r.party as m, n (n)}<img style:--n={n} src={brain.dexSprite(m.dex)} alt="" width="48" height="48" loading="lazy" title="Lv {m.level} · {m.tier}" onerror={(e) => ((e.currentTarget as HTMLImageElement).hidden = true)} />{/each}
								</span>
							</li>
						{/each}
					</ol>
					<div class="rest frame-room">
						{#if side === ''}
							{@const total = magmaWeek + aquaWeek}
							<div class="win race" aria-label="Weekly race">
								<b class="ink num" data-side="magma">Magma +{magmaWeek}</b>
								<span class="race-track" aria-hidden="true"><i style:width="{total > 0 ? Math.round((magmaWeek / total) * 100) : 50}%"></i></span>
								<b class="ink num" data-side="aqua">+{aquaWeek} Aqua</b>
							</div>
						{/if}
						{#if rows.length > 3}
							<ol class="list" aria-label="Ranking">
								{#each rows.slice(3) as r, n (r.pib)}
									{@const isMine = r.pib === me?.id}
									<li data-side={r.side} class="slab {isMine ? 'turned' : 'win'}" style:--at="{rowAt(n)}ms" use:observeMine={isMine}>
										<span class="num rank-n">{r.rank}</span>
										{@render who(r, isMine)}
										<span class="party" role="img" aria-label="Party of {r.party.length}">
											{#each r.party as m, i (i)}<img style:--n={i} src={brain.dexSprite(m.dex)} alt="" width="32" height="32" loading="lazy" title="Lv {m.level} · {m.tier}" onerror={(e) => ((e.currentTarget as HTMLImageElement).hidden = true)} />{/each}
										</span>
										{@render score(r, isMine ? gap : null, rowAt(n))}
									</li>
								{/each}
							</ol>
						{/if}
						{#if mine && !mineVisible && rows.indexOf(mine) > 2}
							<div class="slab turned pinned" data-side={mine.side}>
								<span class="num rank-n">{mine.rank}</span>
								{@render who(mine, true)}
								{@render score(mine, gap, null)}
							</div>
						{/if}
					</div>
				</div>
			{/if}
		{:catch e}
			<p class="down" role="alert">{e.message}</p>
		{/await}
	{/if}
</main>

<style>
	main {
		display: flex;
		flex-direction: column;
		gap: 0.9rem;
	}
	.scores-head {
		flex-shrink: 0;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem 1rem;
	}
	.scores-mark {
		display: none;
	}
	.title h1 {
		margin: 0;
	}
	.controls {
		display: flex;
		flex-wrap: wrap;
		gap: 0.45rem 0.9rem;
		align-items: center;
	}
	/* The tabs stand on the place itself: they follow the theme like the slabs under them. */
	:global(:root[data-theme='light']) main .seg button {
		background: var(--cream);
		color: var(--black);
	}
	:global(:root[data-theme='light']) main .seg button:is([aria-selected='true'], [aria-pressed='true']) {
		background: var(--black);
		color: var(--cream);
	}
	.empty {
		text-align: center;
		padding: 2.5rem 1.5rem;
	}
	.empty p {
		margin: 0;
	}

	/* The podium. The blocks are the sides' colours, the same in both themes. */
	.steps {
		display: grid;
		grid-template-columns: minmax(0, 0.95fr) minmax(0, 1.1fr) minmax(0, 0.95fr);
		align-items: end;
		margin: 0;
		padding: 0;
		list-style: none;
		--burst: 74px;
	}
	/* A name is never cut: a long one is set smaller, to its step's width. */
	.steps li {
		display: grid;
		min-width: 0;
		container-type: inline-size;
		--name: min(0.8rem, calc((100cqw - 22px) / (var(--len) * 0.76)));
	}
	/* One or two trainers stand in the middle too. */
	.steps:has(> :only-child) li {
		grid-column: 2;
	}
	.steps:has(> :nth-child(2):last-child) {
		grid-template-columns: minmax(0, 0.95fr) minmax(0, 1.1fr);
		padding: 0 16%;
	}
	.steps a {
		display: grid;
		justify-items: center;
		min-width: 0;
		color: var(--cream);
		text-decoration: none;
	}
	.burst {
		position: relative;
		display: grid;
		place-items: center;
		width: var(--burst);
		aspect-ratio: 1;
		background: var(--cream);
		clip-path: polygon(50.0% 0.0%, 58.9% 11.0%, 71.7% 5.0%, 74.9% 18.7%, 89.1% 18.8%, 86.0% 32.6%, 98.7% 38.9%, 90.0% 50.0%, 98.7% 61.1%, 86.0% 67.4%, 89.1% 81.2%, 74.9% 81.3%, 71.7% 95.0%, 58.9% 89.0%, 50.0% 100.0%, 41.1% 89.0%, 28.3% 95.0%, 25.1% 81.3%, 10.9% 81.2%, 14.0% 67.4%, 1.3% 61.1%, 10.0% 50.0%, 1.3% 38.9%, 14.0% 32.6%, 10.9% 18.8%, 25.1% 18.7%, 28.3% 5.0%, 41.1% 11.0%);
	}
	.burst::before {
		content: '';
		position: absolute;
		inset: 5%;
		background: var(--accent);
		clip-path: inherit;
	}
	.burst .avatar {
		position: relative;
		width: 62%;
		height: 62%;
		font-size: calc(var(--burst) * 0.2);
	}
	.s-name {
		position: relative;
		box-sizing: border-box;
		max-width: 100%;
		margin: -8px 0 6px;
		padding: 5px 10px 6px;
		overflow-wrap: anywhere;
		text-align: center;
		background: var(--black);
		font: 400 var(--name) / 1.2 var(--poster);
		rotate: -2deg;
	}
	.s-name.mine {
		background: var(--cream);
		color: var(--black);
	}
	.block {
		box-sizing: border-box;
		display: grid;
		justify-items: center;
		align-content: center;
		width: 100%;
		height: 5.8rem;
		border: 3px solid var(--black);
		background: var(--accent);
		color: var(--black);
	}
	.s1 .block {
		height: 8.2rem;
	}
	.s3 .block {
		height: 4.9rem;
	}
	/* One black line between two steps. */
	.steps li + li .block {
		margin-left: -3px;
		width: calc(100% + 3px);
	}
	.s-place {
		font: 400 2.2rem/1 var(--poster);
	}
	.s1 .s-place {
		font-size: 3.4rem;
	}
	.s-score {
		font-weight: 800;
	}
	.s-gap,
	.s-party {
		display: none;
	}

	.rest {
		display: flex;
		flex-direction: column;
		gap: 7px;
		min-width: 0;
	}
	.race {
		display: flex;
		align-items: center;
		gap: 0.55rem;
		padding: 0.5rem 1rem;
		font-size: 0.8rem;
	}
	.race-track {
		flex: 1;
		height: 9px;
		background: var(--aqua);
	}
	.race-track i {
		display: block;
		height: 100%;
		border-right: 2px solid var(--panel);
		background: var(--magma);
	}

	/* A slab a trainer. */
	.list {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 7px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.slab {
		box-sizing: border-box;
		display: flex;
		align-items: center;
		gap: 0.65rem;
		min-width: 0;
		min-height: 58px;
		padding: 0.45rem 1rem 0.45rem 0.8rem;
		color: var(--text);
		clip-path: polygon(0 4px, 100% 0, 98.5% 97%, 1% 100%);
	}
	.slab:nth-child(even) {
		clip-path: polygon(1% 0, 99.5% 4px, 100% 100%, 0 96%);
	}
	/* A name's own tone is made for dark ground: use the slab's ink on cream slabs and turned slabs. */
	.slab.turned .who b,
	:global(:root[data-theme='light']) .slab.win .who b {
		color: inherit !important;
	}
	.rank-n {
		flex-shrink: 0;
		width: 2.1rem;
		text-align: center;
		font: 400 1.05rem/1 var(--poster);
	}
	.pinned {
		position: sticky;
		bottom: calc(66px + env(safe-area-inset-bottom));
		padding-bottom: calc(0.45rem + 8px); /* the tabs' torn edge lies over it */
		z-index: 10;
		outline: 0;
	}
	.avatar {
		width: 36px;
		height: 36px;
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
		container-type: inline-size;
		display: flex;
		flex-direction: column;
	}
	.name-line {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		min-width: 0;
	}
	.who a {
		color: var(--text);
		text-decoration: none;
		overflow-wrap: anywhere;
		font-size: clamp(0.7rem, calc(100cqw / (var(--len) * 0.64)), 1rem);
	}
	.who a:hover {
		text-decoration: underline;
	}
	.who small {
		color: var(--muted);
		font-size: 0.76rem;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.who .where:not(.away) {
		color: var(--text-2);
	}
	.title-line,
	.stats,
	.party {
		display: none;
	}
	.you-chip {
		margin-left: 0.35rem;
		padding: 0 0.35rem;
		background: var(--accent);
		color: var(--accent-ink);
		font-size: 0.65rem;
	}
	.scored {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: 10px;
	}
	.score {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		white-space: nowrap;
		min-width: 4.5rem;
	}
	.score > b,
	.rec-v {
		font: 400 1.15rem/1.15 var(--poster);
		white-space: nowrap;
	}
	.score small {
		color: var(--muted);
		font-size: 0.74rem;
	}
	.party img,
	.s-party img {
		image-rendering: pixelated;
		object-fit: contain;
	}

	/* Records view */
	.chips {
		flex-shrink: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 0.35rem;
	}
	.chips button {
		min-height: 32px;
		padding: 0.25rem 0.8rem;
		border: 0;
		border-radius: 0;
		background: var(--black);
		color: var(--cream);
		font-size: 0.8rem;
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
	}
	.chips button[aria-pressed='true'],
	:global(:root[data-theme='light']) .chips button {
		background: var(--cream);
		color: var(--black);
	}
	:global(:root[data-theme='light']) .chips button[aria-pressed='true'] {
		background: var(--black);
		color: var(--cream);
	}
	.rec-pick {
		padding: 0.35rem 0.6rem;
		border-radius: 0;
		background: var(--panel);
		color: var(--text);
		border: 1px solid var(--border);
	}
	@media (pointer: coarse) {
		.rec-pick {
			min-height: 44px;
			font-size: 16px;
		}
		.chips button {
			min-height: 40px;
		}
	}
	.recs-scroll {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 7px;
	}
	.side-ico {
		--s: 14px;
	}
	.rec-sub {
		display: inline-flex;
		align-items: center;
		gap: 5px;
	}

	.narrow {
		display: none !important;
	}
	/* Wide: the podium on the left, the rest beside it in a scroller of its own. */
	@media (min-width: 900px) and (min-height: 501px) {
		main {
			--title: clamp(3rem, 5.4vw, 4.9rem);
			max-width: 1840px;
			height: calc(100dvh - 48px);
			overflow: hidden;
			padding: 1.15rem 2rem 0;
		}
		.board {
			flex: 1;
			min-height: 0;
			display: grid;
			grid-template-columns: minmax(0, 1.3fr) minmax(0, 1fr);
			gap: 2.4rem;
		}
		.steps {
			align-self: end;
		}
		.steps li {
			--burst: min(8.6vw, 17dvh);
			--name: min(1.7rem, calc((100cqw - 28px) / (var(--len) * 0.76)));
		}
		.steps .s1 {
			--burst: min(10.6vw, 21dvh);
			--name: min(2.2rem, calc((100cqw - 28px) / (var(--len) * 0.76)));
		}
		.s-name {
			margin: -14px 0 8px;
			padding: 6px 14px 8px;
		}
		.block {
			grid-template-columns: auto minmax(0, 1fr);
			align-content: start;
			justify-items: end;
			column-gap: 8px;
			height: 15dvh;
			padding: 2dvh 7cqw 0;
			border-width: 5px;
			border-bottom: 0;
		}
		.s1 .block {
			height: 25dvh;
		}
		.s3 .block {
			height: 12.5dvh;
		}
		.steps li + li .block {
			margin-left: -5px;
			width: calc(100% + 5px);
		}
		.s-place {
			grid-row: 1 / 3;
			justify-self: start;
			font-size: min(34cqw, 10dvh);
			line-height: 0.95;
		}
		.s1 .s-place {
			font-size: min(41cqw, 15dvh);
		}
		.s-score {
			font: 400 16cqw / 1 var(--poster);
			letter-spacing: -0.03em;
		}
		.s1 .s-score {
			font-size: 17.5cqw;
		}
		.s-gap {
			display: block;
			font-size: clamp(0.72rem, 5.6cqw, 1rem);
			font-weight: 700;
			white-space: nowrap;
		}
		.s-party {
			display: grid;
			grid-template-columns: repeat(3, minmax(0, 1fr));
			grid-auto-rows: 1fr;
			justify-items: center;
			height: 15dvh;
			box-sizing: border-box;
			padding: 6px 12px;
			background: var(--black);
		}
		.steps li + li .s-party {
			margin-left: -5px;
		}
		.s-party img {
			width: 100%;
			height: 100%;
			min-height: 0;
			max-width: 64px;
		}
		.rest,
		.recs-scroll {
			overflow-y: auto;
			scrollbar-width: thin;
		}
		.list:not(.pinned) {
			margin-bottom: 1.25rem;
		}
		.slab {
			flex-shrink: 0;
			min-height: 68px;
			padding-right: 1.3rem;
		}
		.slab .avatar {
			width: 44px;
			height: 44px;
			outline: 3px solid var(--text);
		}
		.rank-n {
			font-size: 1.4rem;
		}
		.score > b,
		.rec-v {
			font-size: 1.6rem;
		}
		.stats {
			display: block;
		}
		.pinned {
			bottom: 0;
			padding-bottom: 0.45rem;
		}
	}
	@media (min-width: 1500px) and (min-height: 501px) {
		.party {
			display: flex;
		}
	}
	@media (max-width: 767px), (max-height: 500px) and (max-width: 960px) {
		main {
			gap: 0.65rem;
		}
		.wide {
			display: none !important;
		}
		.seg.narrow {
			display: flex !important;
		}
		select.narrow {
			display: block !important;
		}
		.scores-head {
			display: grid;
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 0.5rem 0.6rem;
			padding: 0.6rem 0.75rem;
		}
		.scores-head .controls {
			display: contents;
		}
		.scores-head .title {
			grid-column: 1 / -1;
		}
		.view-seg {
			grid-column: 1 / -1;
			justify-self: start;
		}
		.rec-pick {
			grid-column: 1 / -1;
			width: 100%;
			min-height: 38px;
			font-size: 0.85rem;
		}
		.scores-head .seg button {
			min-height: 34px;
			padding: 0 0.65rem;
			font-size: 0.78rem;
		}
		.steps {
			margin: 0 0.4rem 9px;
		}
		.s1 {
			--burst: 96px;
		}
	}
	@media (max-width: 380px) {
		.scores-head .seg button {
			padding: 0 0.5rem;
			font-size: 0.74rem;
		}
	}
	/* Landscape phones: the same two columns, on a page that scrolls. */
	@media (max-height: 500px) and (max-width: 960px) {
		.scores-head {
			display: flex;
			padding: 0.3rem 0.75rem;
		}
		.scores-head .controls {
			display: flex;
			flex: 1;
			justify-content: flex-end;
			gap: 0.4rem;
		}
		.rec-pick {
			width: auto;
			min-height: 34px;
		}
		.board {
			display: grid;
			grid-template-columns: minmax(0, 0.8fr) minmax(0, 1fr);
			align-items: start;
			gap: 0.9rem;
		}
		.steps {
			position: sticky;
			top: 52px;
			--burst: 62px;
		}
		.s1 {
			--burst: 78px;
		}
		.pinned {
			bottom: 0;
		}
	}

	/* In: the blocks rise, the bursts and names land on them, the rows are dealt from the podium's side
	   (from the right they would widen a phone's page). Then: the bursts turn, light crosses the first
	   block and the podium's parties hop, one after another. */
	@media (prefers-reduced-motion: no-preference) {
		.block {
			animation: rise 0.5s cubic-bezier(0.2, 0.9, 0.3, 1) var(--at) backwards;
		}
		.burst {
			animation:
				drop 0.45s cubic-bezier(0.2, 1.5, 0.4, 1) calc(var(--at) + 0.3s) backwards,
				turn var(--turn, 40s) linear infinite;
		}
		.s1 {
			--turn: 24s;
		}
		/* The face stays upright in its turning burst. */
		.burst .avatar {
			animation: turn var(--turn, 40s) linear infinite reverse;
		}
		.s-name {
			animation: slam 0.4s cubic-bezier(0.2, 1.5, 0.4, 1) calc(var(--at) + 0.42s) backwards;
		}
		.s1 .block {
			position: relative;
			overflow: hidden;
		}
		.s1 .block::after {
			content: '';
			position: absolute;
			inset: 0;
			background: linear-gradient(105deg, transparent 42%, rgb(255 246 232 / 0.4) 46% 54%, transparent 58%);
			pointer-events: none;
			animation: gleam 6s ease-in-out 1.4s infinite backwards;
		}
		.s-party img {
			animation: hop 5.4s ease-in-out calc(1.4s + var(--at) + var(--n) * 0.9s) infinite;
		}
		.list:not(.pinned) > .slab {
			animation: deal 0.42s cubic-bezier(0.2, 0.9, 0.3, 1) var(--at) backwards;
		}
		.race-track i {
			animation: pull 0.9s cubic-bezier(0.2, 0.9, 0.3, 1) 0.15s backwards;
		}
	}
	@media (prefers-reduced-motion: no-preference) and (hover: hover) {
		.slab:hover .party img {
			animation: mon-hop 0.56s cubic-bezier(0.3, 0, 0.5, 1) calc(var(--n) * 70ms) infinite;
		}
	}
	@keyframes rise {
		from {
			clip-path: inset(100% 0 0);
		}
		to {
			clip-path: inset(0);
		}
	}
	@keyframes drop {
		from {
			opacity: 0;
			transform: translateY(-40%) scale(1.5);
		}
	}
	@keyframes turn {
		to {
			rotate: 1turn;
		}
	}
	@keyframes slam {
		from {
			opacity: 0;
			transform: scale(1.35) rotate(-4deg);
		}
	}
	@keyframes hop {
		0%,
		12%,
		100% {
			transform: none;
		}
		4% {
			transform: translateY(-9%) rotate(-6deg);
		}
		8% {
			transform: none;
		}
		10% {
			transform: translateY(-3%) rotate(4deg);
		}
	}
	@keyframes deal {
		from {
			opacity: 0;
			transform: translateX(-3rem);
		}
	}
	@keyframes pull {
		from {
			width: 50%;
		}
	}
	@keyframes gleam {
		0% {
			transform: translateX(-100%);
		}
		22%,
		100% {
			transform: translateX(100%);
		}
	}
</style>
