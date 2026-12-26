<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	// The scoreboard: Olympic podium for the Top 3, viewport-locked scrollable table for #4+ on desktop,
	// compact list with pinned self row on phones, plus the Records board view.
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import Avatar from '#lib/Avatar.svelte';
	import Badge from '#lib/Badge.svelte';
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

	// Track whether the viewer's own row is currently visible in the mobile list so the pinned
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

	const tierOrder: Record<string, number> = { M: 7, 'S+': 6, S: 5, A: 4, B: 3, C: 2, D: 1, E: 0, F: -1 };
	function aceIndex(party: brain.ScoreRow['party']): number {
		let best = -1;
		for (let i = 0; i < party.length; i++) {
			if (best === -1) {
				best = i;
				continue;
			}
			const a = party[i];
			const b = party[best];
			const td = (tierOrder[a.tier] ?? -2) - (tierOrder[b.tier] ?? -2);
			if (td > 0 || (td === 0 && a.level > b.level)) best = i;
		}
		return best;
	}

	type PodiumSlot = { row: brain.ScoreRow; place: 1 | 2 | 3; metal: string };
	function buildPodium(rows: brain.ScoreRow[]): PodiumSlot[] {
		const top = rows.slice(0, 3);
		if (top.length === 3) {
			return [
				{ row: top[1], place: 2, metal: 'metal-silver' },
				{ row: top[0], place: 1, metal: 'metal-gold' },
				{ row: top[2], place: 3, metal: 'metal-bronze' }
			];
		}
		if (top.length === 2) {
			return [
				{ row: top[1], place: 2, metal: 'metal-silver' },
				{ row: top[0], place: 1, metal: 'metal-gold' }
			];
		}
		if (top.length === 1) {
			return [{ row: top[0], place: 1, metal: 'metal-gold' }];
		}
		return [];
	}
</script>

<svelte:head><title>Scores · PPPPv3</title></svelte:head>

{#snippet who(r: brain.ScoreRow, mine: boolean)}
	<span class="avatar" aria-hidden="true"><Avatar name={r.name} picture={r.picture} /></span>
	<span class="who">
		<span class="name-line"><a href="/trainer/{r.pib}"><b style:color={inkOf(r)}>{r.name}</b></a>{#if mine}<span class="you-chip label">YOU</span>{/if}<VetTag tag={r.veteran} /></span>
		<small class="title-line">{#if r.traitor}<b class="traitor" title="Switched sides">Traitor</b> · {/if}{r.title}</small>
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
				<a class="jump wide" href="#me">Jump to me</a>
			{/if}
		</div>
	</header>

	{#snippet recRow(r: brain.RecordRow, you: boolean)}
		<li data-side={r.side} class:you class:gold={r.rank === 1} id={you ? 'me' : undefined}>
			<span class="num muted rank-n r{r.rank <= 3 ? r.rank : 0}">{r.rank}</span>
			<span class="avatar" aria-hidden="true"><Avatar name={r.name} picture={r.picture} /></span>
			<span class="who">
				<span class="name-line"><a href="/trainer/{r.pib}"><b style:color={inkOf(r)}>{r.name}</b></a>{#if you}<span class="you-chip label">YOU</span>{/if}</span>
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
				<div class="recs-scroll">
					<ol class="framed recs" aria-label={b.record.name}>
						{#each b.rows as r (r.pib)}{@render recRow(r, r.pib === me?.id)}{/each}
					</ol>
					{#if b.me}
						<ol class="recs pin" aria-label="Your row">{@render recRow(b.me, true)}</ol>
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
			{@const topMover = rows.reduce<brain.ScoreRow | null>((best, r) => (!best || r.week > best.week ? r : best), null)}
			{@const podiumSlots = buildPodium(rows)}
			{#if rows.length === 0}
				<div class="win empty">
					<p class="muted">No scores yet — trainers appear here after their first report from the game.</p>
				</div>
			{:else}
				<!-- Championship Arena Stage: #2 left (silver), #1 center throne (gold), #3 right (bronze) -->
				<div class="framed edge arena-stage wide">
					<div class="arena-rays" aria-hidden="true"></div>
					<div class="stage-bar" aria-label="Weekly momentum">
						{#if side === ''}
							{@const wkTotal = magmaWeek + aquaWeek}
							{@const mPct = wkTotal > 0 ? Math.round((magmaWeek / wkTotal) * 100) : 50}
							<span class="race-pill">
								<span class="label">WEEKLY RACE</span>
								<b class="ink num" data-side="magma">Magma +{magmaWeek}</b>
								<span class="race-track" style:--m="{mPct}%" aria-hidden="true">
									<i class="rt-m" style:width="{mPct}%"></i>
									<i class="rt-spark" style:left="{mPct}%"></i>
								</span>
								<b class="ink num" data-side="aqua">+{aquaWeek} Aqua</b>
							</span>
						{/if}
						{#if topMover && topMover.week > 0}
							<span class="mover-pill">
								<span class="flame" aria-hidden="true">🔥</span>
								<span class="label">HOT STREAK</span>
								<a href="/trainer/{topMover.pib}"><b style:color={inkOf(topMover)}>{topMover.name}</b></a>
								<span class="wk-pill num">+{topMover.week}</span>
							</span>
						{/if}
						<span class="count-pill muted num">{rows.length} trainers</span>
					</div>

					<ol class="podium" class:podium-2={podiumSlots.length === 2} class:podium-1={podiumSlots.length === 1} aria-label="Top three">
						{#each podiumSlots as slot (slot.row.pib)}
							{@const r = slot.row}
							{@const you = r.pib === me?.id}
							{@const ahead = slot.place === 2 ? rows[0] : slot.place === 3 ? rows[1] : null}
							{@const behindPts = ahead ? Math.max(0, ahead.score - r.score) : 0}
							{@const leadPts = slot.place === 1 && rows[1] ? Math.max(0, r.score - rows[1].score) : 0}
							{@const scorePct = Math.min(100, Math.round((r.score / 1000) * 100))}
							{@const ace = slot.place === 1 ? aceIndex(r.party) : -1}
							<li
								data-side={r.side}
								class="podium-card metal-frame {slot.metal} place-{slot.place}"
								class:you
								id={you ? 'me' : undefined}
							>
								{#if slot.place === 1}
									<span class="champ-spark s1" aria-hidden="true">✦</span>
									<span class="champ-spark s2" aria-hidden="true">✦</span>
									<span class="champ-spark s3" aria-hidden="true">✧</span>
									<div class="champ-banner">
										<span class="champ-rank">
											<svg class="crown-ico" viewBox="0 0 24 18" fill="currentColor" aria-hidden="true">
												<path d="M2 15h20v3H2v-3zm0-2L0 3l6 5 6-8 6 8 6-5-2 10H2z" />
											</svg>
											<b>#1</b>
											<span class="champ-title">★ HOENN CHAMPION ★</span>
										</span>
										{#if rows[1]}
											<span class="lead-pill num">{leadPts === 0 ? 'Tied for #1' : `+${leadPts} ahead`}</span>
										{/if}
									</div>
								{:else}
									<div class="runner-banner">
										<span class="runner-rank num">#{slot.place}</span>
										{#if ahead}
											<span class="chase-eyebrow num">
												{#if behindPts === 0}Tied with #{slot.place - 1}{:else}-{behindPts} behind #{slot.place - 1}{/if}
											</span>
										{/if}
									</div>
								{/if}

								<div class="pod-hero">
									<div class="pod-portrait">
										<span class="avatar pod-av" aria-hidden="true"><Avatar name={r.name} picture={r.picture} /></span>
										{#if r.where.online}<i class="pod-online" title="Playing now" aria-hidden="true"></i>{/if}
										<img class="pod-emblem" src="/ui/{r.side}-emblem.svg" alt="" width="20" height="20" />
									</div>
									<div class="pod-who">
										<span class="pod-name">
											<a href="/trainer/{r.pib}"><b style:color={inkOf(r)}>{r.name}</b></a>{#if you}<span class="you-chip label">YOU</span>{/if}<VetTag tag={r.veteran} />
										</span>
										<span class="pod-sub">
											<span class="side-pill" data-side={r.side}>{#if r.traitor}Traitor · {/if}{r.title}</span>
											{#if slot.place === 1}
												<span class="champ-badges" aria-label="{r.badges} of 8 gym badges">
													{#each Array.from({ length: 8 }, (_, bi) => bi) as bi (bi)}
														<Badge n={bi + 1} earned={bi < r.badges} size={16} />
													{/each}
												</span>
												<span class="muted num">{r.dex} dex · {r.turf.toFixed(0)} turf</span>
											{:else}
												<span class="muted num">{r.badges} bdg · {r.dex} dex · {r.turf.toFixed(0)} turf</span>
											{/if}
										</span>
										<div class="pod-score-row">
											<b class="pod-pts-num num">{r.score}</b>
											<span class="muted max-pts num">/ 1000</span>
											<TierGem grade={r.grade} size={slot.place === 1 ? 32 : 21} />
											<span class="wk-pill num">+{r.week} wk</span>
										</div>
										<div class="score-meter" aria-hidden="true">
											<i style:width="{scorePct}%"></i>
										</div>
									</div>
								</div>

								<!-- 6-slot tier-framed party showcase (#1 crowns their Ace Pokémon) -->
								<div class="pod-party" role="img" aria-label="Party of {r.party.length}">
									{#each Array.from({ length: 6 }, (_, i) => r.party[i] ?? null) as m, idx (idx)}
										{#if m}
											{@const isAce = idx === ace}
											<a class="p-slot tier-card tier-{m.tier}" class:is-ace={isAce} href="/dex?n={m.dex}" title="{isAce ? 'Ace · ' : ''}Lv {m.level} · {m.tier} tier">
												{#if m.tier === 'S+' || m.tier === 'M'}<i class="tier-ring" aria-hidden="true"></i>{/if}
												{#if isAce}<span class="ace-tag">★ ACE</span>{/if}
												<span class="tier-tag tier-{m.tier}">{m.tier}</span>
												<img
													class="pi"
													src={brain.dexSprite(m.dex)}
													alt=""
													width={slot.place === 1 ? 48 : 34}
													height={slot.place === 1 ? 48 : 34}
													loading="lazy"
													onerror={(e) => ((e.currentTarget as HTMLImageElement).hidden = true)}
												/>
												<span class="lv num">Lv {m.level}</span>
											</a>
										{:else}
											<span class="p-slot empty-slot" aria-hidden="true"></span>
										{/if}
									{/each}
								</div>
								<div class="pedestal-bar" aria-hidden="true"></div>
							</li>
						{/each}
					</ol>
				</div>

				{#if rows.length > 3}
					<div class="framed edge table-wrap wide">
						<table aria-label="Ranking">
							<thead>
								<tr><th>#</th><th>Trainer</th><th>Party</th><th>Badges</th><th>Dex</th><th>Turf</th><th>Score</th></tr>
							</thead>
							<tbody>
								{#each rows.slice(3) as r (r.pib)}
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
										<td class="num">
											<span class="dex-cell">
												<b>{r.dex}</b>
												<i class="dex-bar" aria-hidden="true"><b style:width="{Math.min(100, (r.dex / 386) * 100)}%"></b></i>
											</span>
										</td>
										<td class="num">{r.turf.toFixed(0)}</td>
										<td>{@render score(r, you ? gap : r.rank === 4 && rows[2] ? `${Math.max(0, rows[2].score - r.score)} to podium` : null)}</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}

				<!-- Phones (portrait & landscape): compact weekly race strip + framed list + smart pinned self row. -->
				{#if side === ''}
					{@const wkTotal = magmaWeek + aquaWeek}
					{@const mPct = wkTotal > 0 ? Math.round((magmaWeek / wkTotal) * 100) : 50}
					<div class="mob-race narrow" aria-label="Weekly race">
						<b class="ink num" data-side="magma">Magma +{magmaWeek}</b>
						<span class="race-track" style:--m="{mPct}%" aria-hidden="true">
							<i class="rt-m" style:width="{mPct}%"></i>
							<i class="rt-spark" style:left="{mPct}%"></i>
						</span>
						<b class="ink num" data-side="aqua">+{aquaWeek} Aqua</b>
					</div>
				{/if}
				<ol class="steps narrow" aria-label="Top three">
					{#each podiumSlots as { row: r, place } (r.pib)}
						<li class="s{place}" data-side={r.side}>
							<a href="/trainer/{r.pib}">
								<span class="avatar" aria-hidden="true"><Avatar name={r.name} picture={r.picture} /></span>
								<b class="s-name">{r.pib === me?.id ? 'You' : r.name}</b>
								<span class="block"><b>{place}</b><span class="num">{r.score}</span></span>
							</a>
						</li>
					{/each}
				</ol>
				{#if rows.length > 3}
				<ol class="list narrow">
					{#each rows.slice(3) as r (r.pib)}
						{@const isMine = r.pib === me?.id}
						<li
							data-side={r.side}
							class:you={isMine}
							class:paper={isMine}
							class:top3={r.rank <= 3}
							class:rank-1={r.rank === 1}
							class:rank-2={r.rank === 2}
							class:rank-3={r.rank === 3}
							use:observeMine={isMine}
						>
							<span class="num muted rank-n r{r.rank <= 3 ? r.rank : 0}">{r.rank}</span>
							{@render who(r, isMine)}
							{@render score(r, isMine ? gap : null)}
						</li>
					{/each}
				</ol>
				{/if}
				{#if mine && !mineVisible && rows.indexOf(mine) > 2}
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
	.bdg {
		display: inline-flex;
		align-items: center;
		gap: 4px;
	}
	main {
		display: flex;
		flex-direction: column;
		gap: 0.9rem;
	}
	/* Viewport-locked desktop frame: header, summary, and podium anchored; #4+ table scrolls internally. */
	@media (min-width: 900px) and (min-height: 501px) {
		main {
			height: calc(100dvh - 48px);
			overflow: hidden;
			padding: 1.15rem 2rem 1.25rem;
		}
	}
	.scores-head {
		position: relative;
		overflow: hidden;
		flex-shrink: 0;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem 1rem;
		padding: 0.74rem 1rem 0.65rem;
		border-color: color-mix(in srgb, var(--gold) 36%, var(--border));
		background:
			radial-gradient(ellipse 56% 155% at 6% 0%, rgb(247 215 116 / 0.2), transparent 68%),
			radial-gradient(ellipse 36% 110% at 96% 100%, rgb(227 162 107 / 0.12), transparent 65%),
			var(--panel);
	}
	.scores-head::before {
		content: '';
		position: absolute;
		inset: 0 0 auto 0;
		height: 2.5px;
		background: linear-gradient(90deg, #f7d774 0%, #e3e8ec 54%, #e3a26b 100%);
		pointer-events: none;
	}
	.scores-head > :not(.scores-mark) {
		position: relative;
		z-index: 1;
	}
	.scores-mark {
		position: absolute;
		right: -6px;
		top: -12px;
		width: 88px;
		height: 88px;
		color: var(--gold);
		opacity: 0.08;
		pointer-events: none;
		transform: rotate(10deg);
	}
	.title {
		display: flex;
		align-items: center;
		gap: 0.55rem;
		flex-wrap: wrap;
	}
	.title h1 {
		margin: 0;
		font-size: 1.3rem;
	}
	.controls {
		display: flex;
		flex-wrap: wrap;
		gap: 0.45rem;
		align-items: center;
	}
	.jump {
		color: var(--accent-tint);
		font-size: 0.82rem;
		font-weight: 600;
		text-decoration: none;
		padding: 0 0.35rem;
	}
	.jump:hover {
		text-decoration: underline;
	}
	.empty {
		text-align: center;
		padding: 2.5rem 1.5rem;
	}
	.empty p {
		margin: 0;
	}

	/* Championship Arena Stage with radiant overhead golden spotlight & slow rotating rays */
	.arena-stage {
		position: relative;
		flex-shrink: 0;
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
		padding: 0.7rem 0.95rem 0.95rem;
		border-radius: 18px;
		overflow: hidden;
		border: 1px solid color-mix(in srgb, var(--gold) 32%, var(--border));
		background:
			radial-gradient(ellipse 52% 95% at 50% 0%, rgb(255 215 95 / 0.22), transparent 72%),
			radial-gradient(ellipse 35% 65% at 15% 100%, rgb(180 205 235 / 0.06), transparent 70%),
			radial-gradient(ellipse 35% 65% at 85% 100%, rgb(220 140 85 / 0.06), transparent 70%),
			color-mix(in srgb, var(--sunk) 72%, var(--panel));
	}
	.arena-rays {
		position: absolute;
		left: 50%;
		top: 38%;
		width: 680px;
		height: 680px;
		margin: -340px 0 0 -340px;
		pointer-events: none;
		opacity: 0.16;
		background: repeating-conic-gradient(
			from 0deg,
			rgb(255 224 120 / 0.45) 0deg 10deg,
			transparent 10deg 30deg
		);
		mask-image: radial-gradient(circle, #000 0%, transparent 66%);
		-webkit-mask-image: radial-gradient(circle, #000 0%, transparent 66%);
		animation: arena-spin 42s linear infinite;
	}
	@keyframes arena-spin {
		to {
			transform: rotate(360deg);
		}
	}
	.stage-bar,
	.podium {
		position: relative;
		z-index: 1;
	}
	.stage-bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem 1rem;
		font-size: 0.78rem;
		padding-bottom: 0.55rem;
		border-bottom: 1px solid var(--rule);
	}
	.race-pill,
	.mover-pill {
		display: inline-flex;
		align-items: center;
		gap: 0.42rem;
	}
	.flame {
		font-size: 0.85rem;
		line-height: 1;
	}
	.race-pill .label,
	.mover-pill .label {
		font-size: 0.62rem;
		color: var(--muted);
	}
	.race-track {
		position: relative;
		width: 112px;
		height: 9px;
		border-radius: 999px;
		background: linear-gradient(180deg, #6ee7ff, var(--aqua) 60%, #1d6fc2);
		overflow: hidden;
		display: block;
		box-shadow: inset 0 1px 2px rgb(0 0 0 / 0.45), 0 0 8px rgb(56 189 248 / 0.25);
	}
	.race-track .rt-m {
		display: block;
		height: 100%;
		background: linear-gradient(180deg, #ff9975, var(--magma) 60%, #c93322);
		position: relative;
	}
	.race-track .rt-spark {
		position: absolute;
		top: -1px;
		bottom: -1px;
		width: 3px;
		margin-left: -1.5px;
		background: #fff;
		box-shadow: 0 0 7px 1px #fffbe0;
	}
	.mover-pill a {
		text-decoration: none;
	}
	.mover-pill a:hover {
		text-decoration: underline;
	}
	.count-pill {
		margin-left: auto;
		font-size: 0.74rem;
		padding: 2px 9px;
		border-radius: 999px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}

	/* Championship Olympic Podium: #2 left (silver), #1 commanding center throne (gold), #3 right (bronze) */
	.podium {
		list-style: none;
		margin: 0.25rem 0 0;
		padding: 0.35rem 0 0;
		display: grid;
		grid-template-columns: minmax(0, 0.88fr) minmax(0, 1.44fr) minmax(0, 0.88fr);
		align-items: end;
		gap: 0.95rem;
	}
	.podium.podium-2 {
		grid-template-columns: minmax(0, 0.95fr) minmax(0, 1.4fr);
		max-width: 58rem;
	}
	.podium.podium-1 {
		grid-template-columns: minmax(0, 38rem);
		justify-content: center;
	}
	.podium-card {
		position: relative;
		box-sizing: border-box;
		border-radius: 16px;
		padding: 0.72rem 0.85rem 0;
		display: flex;
		flex-direction: column;
		gap: 0.58rem;
		overflow: hidden;
		transition: transform 160ms ease, box-shadow 160ms ease;
	}
	.podium-card.place-1 {
		padding: 0 1.05rem 0;
		gap: 0.7rem;
		border-radius: 18px;
		transform: translateY(-7px);
		box-shadow:
			0 0 0 1.5px rgb(255 228 130 / 0.82),
			0 26px 60px -8px rgb(247 196 64 / 0.62),
			0 0 42px -4px rgb(255 215 90 / 0.38),
			inset 0 1px 0 rgb(255 250 220 / 0.6);
		background:
			radial-gradient(ellipse 95% 60% at 50% 0%, rgb(255 215 90 / 0.38), transparent 72%) padding-box,
			radial-gradient(ellipse 70% 50% at 50% 100%, rgb(247 180 40 / 0.2), transparent 75%) padding-box,
			linear-gradient(180deg, color-mix(in srgb, var(--panel) 74%, #4f3706), color-mix(in srgb, var(--panel) 94%, #211705)) padding-box,
			linear-gradient(115deg, #8c620a, #f7d774 30%, #fffbe0 50%, #f7d774 70%, #8c620a) border-box !important;
	}
	.champ-spark {
		position: absolute;
		pointer-events: none;
		color: #fff3b0;
		font-size: 0.8rem;
		z-index: 2;
		text-shadow: 0 0 10px #ffd54f;
		animation: spark-twinkle 3.2s ease-in-out infinite;
	}
	.champ-spark.s1 {
		top: 44px;
		right: 16px;
		animation-delay: 0s;
	}
	.champ-spark.s2 {
		top: 72px;
		right: 38px;
		font-size: 0.6rem;
		animation-delay: 1.1s;
	}
	.champ-spark.s3 {
		top: 48px;
		left: 88px;
		font-size: 0.68rem;
		animation-delay: 2.1s;
	}
	@keyframes spark-twinkle {
		0%, 100% {
			opacity: 0.2;
			transform: scale(0.75) rotate(0deg);
		}
		50% {
			opacity: 0.95;
			transform: scale(1.18) rotate(18deg);
		}
	}
	.pedestal-bar {
		margin: 0.15rem -1.05rem 0;
		height: 5px;
		background: linear-gradient(90deg, transparent, var(--m-hi, var(--border-strong)), transparent);
		opacity: 0.6;
	}
	.place-1 .pedestal-bar {
		height: 7px;
		opacity: 1;
		background: linear-gradient(90deg, #9a690a, #ffd966 35%, #fffbe0 50%, #ffd966 65%, #9a690a);
		box-shadow: 0 -2px 14px rgb(255 215 80 / 0.55);
	}
	.pod-online {
		position: absolute;
		left: -2px;
		top: -2px;
		width: 12px;
		height: 12px;
		border-radius: 50%;
		background: #4ad66d;
		border: 2px solid var(--panel);
		box-shadow: 0 0 8px #4ad66d;
	}
	.champ-badges {
		display: inline-flex;
		align-items: center;
		gap: 1px;
		padding: 1px 5px;
		border-radius: 999px;
		background: rgb(0 0 0 / 0.32);
		border: 1px solid rgb(255 220 110 / 0.22);
	}
	.podium-card.place-1::after {
		content: '';
		position: absolute;
		inset: 0;
		border-radius: inherit;
		pointer-events: none;
		background: linear-gradient(115deg, transparent 36%, rgb(255 248 210 / 0.11) 50%, transparent 64%);
		background-size: 260% 100%;
		animation: champ-sheen 5s ease-in-out infinite;
	}
	@keyframes champ-sheen {
		0%, 100% { background-position: 160% 0; }
		50% { background-position: -60% 0; }
	}
	@media (prefers-reduced-motion: reduce) {
		.podium-card.place-1::after,
		.arena-rays,
		.champ-spark {
			animation: none;
		}
	}
	.podium-card.place-2 {
		box-shadow:
			0 12px 30px -14px rgb(180 205 235 / 0.32),
			inset 0 1px 0 rgb(230 240 255 / 0.18);
		background:
			radial-gradient(ellipse 85% 55% at 50% 0%, rgb(195 215 240 / 0.15), transparent 68%) padding-box,
			linear-gradient(var(--panel), var(--panel)) padding-box,
			linear-gradient(115deg, var(--m-lo), var(--m-hi), var(--m-lo)) border-box !important;
	}
	.podium-card.place-3 {
		box-shadow:
			0 12px 30px -14px rgb(220 140 85 / 0.28),
			inset 0 1px 0 rgb(255 210 175 / 0.15);
		background:
			radial-gradient(ellipse 85% 55% at 50% 0%, rgb(220 140 85 / 0.15), transparent 68%) padding-box,
			linear-gradient(var(--panel), var(--panel)) padding-box,
			linear-gradient(115deg, var(--m-lo), var(--m-hi), var(--m-lo)) border-box !important;
	}

	/* Integrated Championship Crest Banner for #1 (zero collision!) */
	.champ-banner {
		margin: 0 -1rem;
		padding: 0.48rem 1rem;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		background: linear-gradient(90deg, #b87e0c 0%, #f5c84c 38%, #ffe891 55%, #f5c84c 72%, #b87e0c 100%);
		color: #2b1900;
		box-shadow: 0 3px 14px rgb(0 0 0 / 0.35), inset 0 1px 0 rgb(255 255 255 / 0.65);
	}
	.champ-rank {
		display: inline-flex;
		align-items: center;
		gap: 0.42rem;
	}
	.crown-ico {
		width: 19px;
		height: 15px;
		flex: none;
		filter: drop-shadow(0 1px 1px rgb(255 255 255 / 0.5));
	}
	.champ-rank b {
		font-family: var(--font-label);
		font-size: 0.92rem;
		font-weight: 900;
		letter-spacing: 0.02em;
	}
	.champ-title {
		font-family: var(--font-label);
		font-size: 0.66rem;
		font-weight: 800;
		letter-spacing: 0.1em;
		opacity: 0.85;
	}
	.lead-pill {
		padding: 2px 8px;
		border-radius: 999px;
		font-size: 0.68rem;
		font-weight: 800;
		color: #ffeaa0;
		background: rgb(28 17 0 / 0.72);
		border: 1px solid rgb(255 235 150 / 0.35);
	}

	/* Integrated Silver #2 / Bronze #3 Header Strip */
	.runner-banner {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		padding-bottom: 0.4rem;
		border-bottom: 1px solid var(--rule);
	}
	.runner-rank {
		display: inline-grid;
		place-items: center;
		padding: 2px 9px;
		border-radius: 999px;
		font-size: 0.76rem;
		font-weight: 900;
	}
	.place-2 .runner-rank {
		color: #162130;
		background: linear-gradient(135deg, #ffffff, #cbd5e1 60%, #94a3b8);
		box-shadow: 0 2px 8px rgb(0 0 0 / 0.35);
	}
	.place-3 .runner-rank {
		color: #2b1406;
		background: linear-gradient(135deg, #ffe2c4, #df8d52 60%, #a8541f);
		box-shadow: 0 2px 8px rgb(0 0 0 / 0.35);
	}
	.chase-eyebrow {
		font-size: 0.72rem;
		font-weight: 600;
		color: var(--muted);
	}

	/* Champion Identity with Avatar + Team Emblem */
	.pod-hero {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		min-width: 0;
	}
	.pod-portrait {
		position: relative;
		flex-shrink: 0;
	}
	.pod-av {
		width: 48px;
		height: 48px;
		font-size: 15px;
		flex-shrink: 0;
		box-shadow: 0 0 0 2px var(--panel), 0 0 0 3.5px color-mix(in srgb, var(--m-hi) 75%, transparent);
	}
	.place-1 .pod-av {
		width: 66px;
		height: 66px;
		font-size: 22px;
		box-shadow:
			0 0 0 2.5px var(--panel),
			0 0 0 5px #f7d774,
			0 0 26px rgb(255 215 90 / 0.65);
	}
	.pod-emblem {
		position: absolute;
		right: -4px;
		bottom: -3px;
		width: 20px;
		height: 20px;
		padding: 2px;
		border-radius: 50%;
		background: var(--panel);
		border: 1px solid var(--border-strong);
		box-shadow: 0 2px 6px rgb(0 0 0 / 0.6);
	}
	.place-1 .pod-emblem {
		width: 24px;
		height: 24px;
		border-color: #f7d774;
	}
	.pod-who {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 3px;
	}
	.pod-name {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.28rem;
		font-size: 0.98rem;
		line-height: 1.15;
	}
	.place-1 .pod-name {
		font-size: 1.32rem;
	}
	.pod-name a {
		text-decoration: none;
	}
	.pod-name a:hover {
		text-decoration: underline;
	}
	.pod-sub {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.3rem 0.45rem;
		font-size: 0.72rem;
	}
	.side-pill {
		padding: 1px 7px;
		border-radius: 999px;
		font-weight: 600;
		background: var(--accent-soft);
		color: var(--accent-tint);
		border: 1px solid color-mix(in srgb, var(--accent) 30%, transparent);
	}
	.pod-score-row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.38rem;
		margin-top: 2px;
	}
	.pod-pts-num {
		font-size: 1.38rem;
		line-height: 1;
		color: var(--text);
	}
	.place-1 .pod-pts-num {
		font-size: 2.15rem;
		font-weight: 900;
		background: linear-gradient(180deg, #fffbe0 10%, #ffd55a 55%, #d9940a 100%);
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
		filter: drop-shadow(0 2px 10px rgb(255 215 80 / 0.45));
	}
	.max-pts {
		font-size: 0.74rem;
	}
	.wk-pill {
		padding: 1px 7px;
		border-radius: 999px;
		font-size: 0.69rem;
		font-weight: 700;
		background: color-mix(in srgb, var(--ok) 15%, var(--sunk));
		color: var(--ok);
		border: 1px solid color-mix(in srgb, var(--ok) 32%, transparent);
	}
	.score-meter {
		height: 5px;
		border-radius: 999px;
		background: var(--sunk);
		overflow: hidden;
		margin-top: 3px;
	}
	.place-1 .score-meter {
		height: 7px;
		background: rgb(0 0 0 / 0.42);
		border: 1px solid rgb(255 220 110 / 0.25);
	}
	.score-meter i {
		display: block;
		height: 100%;
		border-radius: 999px;
		background: linear-gradient(90deg, var(--accent), var(--accent-tint));
	}
	.place-1 .score-meter i {
		background: linear-gradient(90deg, #d9940a, #ffe57f 65%, #fffbe0);
		box-shadow: 0 0 10px rgb(255 215 80 / 0.65);
	}

	/* 6-Slot Tier-Framed Party Showcase */
	.pod-party {
		display: grid;
		grid-template-columns: repeat(6, minmax(0, 1fr));
		gap: 5px;
		margin-top: auto;
	}
	.p-slot {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 2px;
		padding: 5px 2px 4px;
		min-height: 60px;
		border-radius: 10px;
		border: 1px solid var(--border);
		background: var(--sunk);
		text-decoration: none;
		color: var(--text);
		transition: transform 130ms ease, filter 130ms ease;
	}
	.place-1 .p-slot {
		min-height: 78px;
		background: color-mix(in srgb, var(--sunk) 82%, #3a2a08);
	}
	.place-1 .p-slot.is-ace {
		background:
			radial-gradient(ellipse 90% 80% at 50% 35%, rgb(255 215 80 / 0.28), transparent 72%),
			color-mix(in srgb, var(--sunk) 74%, #4d3507);
		box-shadow: 0 0 16px -4px rgb(255 215 80 / 0.55), inset 0 1px 0 rgb(255 245 190 / 0.35);
	}
	.ace-tag {
		position: absolute;
		top: -6px;
		left: 50%;
		transform: translateX(-50%);
		padding: 1px 5px;
		border-radius: 999px;
		background: linear-gradient(90deg, #c98a0c, #ffe173);
		color: #2b1900;
		font-family: var(--font-label);
		font-size: 0.48rem;
		font-weight: 900;
		letter-spacing: 0.05em;
		white-space: nowrap;
		box-shadow: 0 1px 4px rgb(0 0 0 / 0.5);
	}
	a.p-slot:hover {
		transform: translateY(-2px);
		filter: brightness(1.12);
	}
	.p-slot img {
		width: 34px;
		height: 34px;
		object-fit: contain;
		image-rendering: pixelated;
	}
	.place-1 .p-slot img {
		width: 48px;
		height: 48px;
	}
	.p-slot .lv {
		font-size: 0.64rem;
		font-weight: 700;
		color: var(--text-2);
		line-height: 1;
	}
	.p-slot .tier-tag {
		position: absolute;
		top: -5px;
		right: -4px;
		font-size: 0.56rem;
		padding: 1px 4px;
		line-height: 1.15;
	}
	.p-slot.empty-slot {
		opacity: 0.32;
		border-style: dashed;
	}

	/* Table Dex Mini-Bar */
	.dex-cell {
		display: inline-flex;
		flex-direction: column;
		align-items: flex-end;
		gap: 3px;
	}
	.dex-cell b {
		font-weight: 600;
	}
	.dex-bar {
		width: 44px;
		height: 3px;
		border-radius: 999px;
		background: var(--sunk);
		overflow: hidden;
		display: block;
	}
	.dex-bar b {
		display: block;
		height: 100%;
		background: var(--ok);
	}

	/* Shared trainer/score cells */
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
		margin-left: 0.35rem;
		padding: 0 0.35rem;
		border-radius: 5px;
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
		min-width: 6.5rem;
	}
	.score > b {
		font-size: 1.12rem;
		color: var(--accent-tint);
	}
	.score small {
		color: var(--muted);
		font-size: 0.74rem;
	}
	.score small b {
		color: var(--text-2);
	}

	/* Scrollable #4+ table with sticky headers */
	.table-wrap {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		overflow-x: auto;
		background: var(--panel);
		border: 1px solid var(--border);
		border-radius: 14px;
	}
	table {
		width: 100%;
		border-collapse: collapse;
	}
	thead th {
		position: sticky;
		top: 0;
		z-index: 2;
		text-align: left;
		font-family: var(--font-label);
		font-size: 0.7rem;
		font-weight: 400;
		text-transform: uppercase;
		color: var(--muted);
		padding: 0.6rem 0.9rem;
		background: var(--sunk);
		border-bottom: 1px solid var(--border);
	}
	th:last-child {
		text-align: right;
	}
	td {
		padding: 0.48rem 0.9rem;
		border-top: 1px solid var(--rule);
		vertical-align: middle;
	}
	tbody tr:first-child td {
		border-top: 0;
	}
	tbody tr:hover {
		background: color-mix(in srgb, var(--raised) 55%, transparent);
	}
	tr.you {
		background: var(--accent-soft);
		scroll-margin-top: 3rem;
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

	/* Mobile list + pinned self */
	.mob-race {
		align-items: center;
		gap: 0.55rem;
		padding: 0.45rem 0.75rem;
		border-radius: 12px;
		background: var(--panel);
		border: 1px solid var(--border);
		font-size: 0.76rem;
	}
	.mob-race .race-track {
		flex: 1;
		width: auto;
		height: 7px;
	}
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		background: var(--panel);
		border: 1px solid var(--border);
		border-radius: 14px;
		overflow: hidden;
	}
	.list li,
	.pinned {
		min-height: 58px;
		box-sizing: border-box;
		align-items: center;
		gap: 0.55rem;
		padding: 0.45rem 0.75rem;
		border-bottom: 1px solid var(--rule);
	}
	.list li:last-child {
		border-bottom: 0;
	}
	.list .title-line,
	.pinned .title-line {
		display: none;
	}
	.list li {
		display: flex;
	}
	.list li.rank-1 {
		background: linear-gradient(90deg, rgb(247 215 116 / 0.14), transparent 60%);
	}
	.list li.rank-2 {
		background: linear-gradient(90deg, rgb(203 213 225 / 0.09), transparent 55%);
	}
	.list li.rank-3 {
		background: linear-gradient(90deg, rgb(224 159 109 / 0.09), transparent 55%);
	}
	.list li.you {
		background: var(--accent-soft);
	}
	.mob-party {
		display: none;
		align-items: center;
		gap: 1px;
		flex-shrink: 0;
	}
	.mob-party img {
		width: 22px;
		height: 22px;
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
		bottom: calc(68px + env(safe-area-inset-bottom));
		z-index: 10;
		min-height: 58px;
		border: 1.5px solid var(--accent);
		border-radius: 14px;
		background: color-mix(in srgb, var(--accent) 18%, var(--panel));
		box-shadow: 0 -8px 24px rgb(0 0 0 / 0.55);
	}

	/* Records view */
	.chips {
		flex-shrink: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 0.35rem;
	}
	.chips button {
		min-height: 30px;
		padding: 0.25rem 0.7rem;
		border-radius: 999px;
		border: 1px solid var(--border);
		background: var(--panel);
		color: var(--text-2);
		font-size: 0.8rem;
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
		overflow-y: auto;
		display: flex;
		flex-direction: column;
		gap: 0.65rem;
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
		min-height: 54px;
		padding: 0 0.9rem;
	}
	.recs li + li {
		border-top: 1px solid var(--rule);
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
		padding-bottom: env(safe-area-inset-bottom);
		border: 2px solid var(--accent);
		background: color-mix(in srgb, var(--accent) 14%, var(--panel));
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
	@media (max-width: 899px) {
		.podium {
			grid-template-columns: minmax(0, 1fr);
			align-items: stretch;
		}
		.podium-card.place-1,
		.podium-card.place-2,
		.podium-card.place-3 {
			min-height: 0;
		}
		.podium-card.place-1 {
			order: -1;
		}
	}
	@media (max-width: 767px), (max-height: 500px) and (max-width: 960px) {
		main {
			gap: 0.65rem;
		}
		.wide {
			display: none !important;
		}
		.list.narrow {
			display: block !important;
		}
		.mob-race.narrow,
		.seg.narrow,
		.pinned.narrow {
			display: flex !important;
		}
		select.narrow {
			display: block !important;
		}
		.scores-head {
			display: grid;
			grid-template-columns: auto minmax(0, 1fr);
			align-items: center;
			gap: 0.5rem 0.6rem;
			padding: 0.6rem 0.75rem;
		}
		.scores-head .controls {
			display: contents;
		}
		.scores-head .title h1 {
			font-size: 1.15rem;
		}
		.view-seg {
			justify-self: end;
		}
		.side-seg {
			grid-column: 1 / -1;
		}
		.scores-head .seg button {
			min-height: 34px;
			padding: 0 0.65rem;
			font-size: 0.78rem;
		}
		.sort-seg {
			grid-column: 1 / -1;
		}
		/* Pair team filter + sort toggle cleanly on Row 2 in portrait & landscape. */
		.scores-head:has(.sort-seg) {
			grid-template-columns: minmax(0, 1fr) auto;
		}
		.scores-head:has(.sort-seg) .side-seg {
			grid-column: 1;
			justify-self: start;
		}
		.scores-head:has(.sort-seg) .sort-seg {
			grid-column: 2;
			justify-self: end;
		}
		.rec-pick {
			grid-column: 1 / -1;
			width: 100%;
			min-height: 38px;
			font-size: 0.85rem;
		}
		.score {
			min-width: 4.5rem;
		}
		.recs.pin {
			bottom: calc(58px + env(safe-area-inset-bottom));
		}
	}
	@media (max-width: 380px) {
		.scores-head .seg button {
			padding: 0 0.5rem;
			font-size: 0.74rem;
		}
	}
	/* Landscape phones: single-row header, inline party sprites on top-3, no bottom tab offset for pinned row. */
	@media (max-height: 500px) and (max-width: 960px) {
		.scores-head,
		.scores-head:has(.sort-seg) {
			display: flex;
			flex-wrap: wrap;
			align-items: center;
			gap: 0.45rem 0.6rem;
			padding: 0.45rem 0.75rem;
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
		.mob-party {
			display: inline-flex;
		}
		.pinned,
		.recs.pin {
			bottom: max(6px, env(safe-area-inset-bottom));
		}
	}
	/* Phones: the podium's three blocks, then a slab a trainer, yours cream. */
	@media (max-width: 767px), (max-height: 500px) and (max-width: 960px) {
		.scores-head .title {
			grid-column: 1 / -1;
		}
		.steps.narrow {
			display: grid !important;
		}
		.steps {
			grid-template-columns: repeat(3, minmax(0, 1fr));
			align-items: end;
			gap: 0 4px;
			margin: 0;
			padding: 0 0.4rem;
			list-style: none;
		}
		.steps a {
			display: grid;
			justify-items: center;
			gap: 6px;
			color: var(--cream);
			text-decoration: none;
		}
		.steps .avatar {
			width: 52px;
			height: 52px;
			border: 3px solid var(--cream);
			border-radius: 50%;
			outline: 3px solid var(--black);
		}
		.s-name {
			box-sizing: border-box;
			max-width: 100%;
			padding: 4px 8px;
			overflow: hidden;
			text-overflow: ellipsis;
			white-space: nowrap;
			background: var(--black);
			font-size: 0.8rem;
		}
		.block {
			display: grid;
			align-content: center;
			justify-items: center;
			width: 100%;
			height: 5.6rem;
			background: var(--accent);
			color: var(--black);
			border: 3px solid var(--black);
			box-sizing: border-box;
		}
		.block b {
			font: 400 2.2rem/1 var(--poster);
		}
		.s1 .block {
			height: 8rem;
		}
		.s1 .block b {
			font-size: 3.2rem;
		}
		.s3 .block {
			height: 4.6rem;
		}
		.list {
			border: 0;
			background: none;
		}
		.list li {
			border: 0;
			border-radius: 0;
			background: var(--black);
			clip-path: polygon(0 4px, 100% 0, 98.5% 97%, 1% 100%);
		}
		.list li + li {
			margin-top: 6px;
		}
		.list li.you {
			background: var(--cream);
		}
		.list li.you .who b {
			color: inherit !important; /* over the name's own tone, made for the dark */
		}
	}
</style>
