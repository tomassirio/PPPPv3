<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	import { page } from '$app/state';
	import Badge from '#lib/Badge.svelte';
	import Odometer from '#lib/Odometer.svelte';
	import WarBar from '#lib/WarBar.svelte';
	import * as brain from '#lib/api.ts';
	import { H, W } from '#lib/hoenn.ts';
	import { centreOf } from '#lib/marks.ts';
	import { earnsHere, said, shapes, shortDate, sparkline } from '#lib/turf.ts';

	let detail = $state<brain.ZoneDetail | null>(null);
	let rules = $state<brain.Rules | null>(null);
	let error = $state('');
	let mine = $state<brain.Shares | null>(null);
	let run = $state<brain.Run | null>(null);
	let older = $state<brain.Earning[]>([]); // Live lines paged in with Load older
	let more = $state(true);
	let loading = $state(false);
	let mobTab = $state<'overview' | 'activity' | 'leaders'>('overview');
	brain.run().then((r) => (run = r), () => {});
	brain.rules().then((r) => (rules = r), () => {});
	const band = $derived<[number, number]>(rules?.contested ?? [0.45, 0.55]);
	$effect(() => {
		const id = page.params.zone ?? '';
		detail = null;
		error = '';
		mine = null;
		older = [];
		more = true;
		brain.zoneToday(id).then((m) => (mine = m), () => {});
		let live = true; // a reply for the zone we just left is ignored
		const load = () =>
			brain.zone(id).then(
				(d) => {
					if (!live) return;
					detail = d;
					error = '';
				},
				(e) => {
					if (live) error = e.message;
				}
			);
		load();
		const t = setInterval(load, 30_000);
		return () => {
			live = false;
			clearInterval(t);
		};
	});
	const pct = (share: number) => `${Math.round(share * 100)}%`;
	// The newest page refreshes every 30 s; the older pages stay as they came.
	const feed = $derived(detail ? [...detail.feed, ...older.filter((e) => !detail!.feed.some((f) => f.id === e.id))] : []);
	async function loadOlder() {
		const last = feed.at(-1);
		if (!last || loading) return;
		loading = true;
		try {
			const rows = await brain.zoneFeed(page.params.zone ?? '', last.id);
			older = [...older, ...rows];
			more = rows.length === 50;
		} catch (e) {
			error = (e as Error).message;
		} finally {
			loading = false;
		}
	}
	const time = (at: string) => new Date(at).toLocaleString([], { weekday: 'short', hour: '2-digit', minute: '2-digit' });
	const chip = { contested: 'Contested', magma: 'Magma holds it', aqua: 'Aqua holds it', nobody: 'Unclaimed' };

	function chartDots(days: brain.ZoneDetail['days'], w: number, h: number) {
		if (!days.length) return [];
		const step = days.length > 1 ? w / (days.length - 1) : 0;
		return days.map((d, idx) => ({
			x: days.length > 1 ? idx * step : w / 2,
			y: (1 - d.share) * h,
			share: d.share,
			date: shortDate(d.tick)
		}));
	}

	function earnKind(label: string): 'catch' | 'trainer' | 'badge' {
		if (/catch/i.test(label)) return 'catch';
		if (/trainer/i.test(label)) return 'trainer';
		return 'badge';
	}
</script>

<svelte:head><title>{detail ? `${detail.zone.name} · Turf` : 'Zone · Turf'} · PPPPv3</title></svelte:head>

<main class="cockpit">
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	{#if detail}
		{@const z = detail.zone}
		{@const state = z.contested ? 'contested' : (z.holder ?? 'nobody')}
		{@const shares = detail.days.map((d) => d.share)}
		{@const best = detail.top[0]?.points || 1}
		{@const hasPts = z.magma + z.aqua > 0}
		{@const mPct = hasPts ? Math.round(z.share * 100) : 0}
		{@const aPct = hasPts ? Math.round((1 - z.share) * 100) : 0}
		{@const shape = shapes[z.id]}
		{@const pin = centreOf(z.id)}

		<!-- Single-Row Compact Zone Hero -->
		<header class="win zone-hero" data-state={state}>
			<div class="hero-left">
				<a class="back-pill" href="/turf">‹ Turf</a>
				<h1>{z.name}</h1>
				<span class="state-badge" data-state={state}>{chip[state]}</span>
			</div>
			<div class="hero-tags">
				<span class="terrain-pill" data-terrain={z.sea ? 'sea' : 'land'}>
					{z.sea ? 'Sea · Aqua ×1.3' : 'Land · Magma ×1.15'}
				</span>
				<span class="weight-pill" class:jackpot={z.jackpot} class:w3={z.weight >= 3 && !z.jackpot}>
					{z.jackpot ? `★ ×${z.weight} Jackpot` : `×${z.weight} Map Share`}
				</span>
			</div>
		</header>

		<div class="seg mob-sub" role="tablist" aria-label="Zone sections">
			<button type="button" role="tab" aria-selected={mobTab === 'overview'} onclick={() => (mobTab = 'overview')}>Overview</button>
			<button type="button" role="tab" aria-selected={mobTab === 'activity'} onclick={() => (mobTab = 'activity')}>Activity</button>
			<button type="button" role="tab" aria-selected={mobTab === 'leaders'} onclick={() => (mobTab = 'leaders')}>Stats</button>
		</div>

		<div class="body" data-mob={mobTab}>
			<!-- Left Column: Live Count + History Chart on top, Scrollable Live Activity below -->
			<div class="left-col">
				<section class="panel share" data-state={state}>
					<div class="sec-head">
						<span class="label">Tonight's live count</span>
						{#if hasPts}
							<span class="pts-summary num">
								<b class="m"><span class="emb side-ico" data-side="magma" aria-hidden="true"></span><Odometer value={z.magma} fixed={1} /></b>
								<span class="muted">vs</span>
								<b class="a"><Odometer value={z.aqua} fixed={1} /><span class="emb side-ico" data-side="aqua" aria-hidden="true"></span></b>
							</span>
						{:else}
							<span class="muted small">No points scored tonight</span>
						{/if}
					</div>

					<div class="live-gauge">
						<div class="score">
							<span class="num ink" data-side="magma"><Odometer value={mPct} gain={false} />%</span>
							<span class="bar-wrap">
								<WarBar magma={mPct} aqua={aPct} splash={{ sides: [], n: 0 }} />
							</span>
							<span class="num ink" data-side="aqua"><Odometer value={aPct} gain={false} />%</span>
						</div>
						{#if !hasPts}
							<p class="empty-callout">Nobody has scored here tonight yet — the first catch claims {z.name}!</p>
						{/if}
					</div>

					{#if detail.days.length}
						{@const yHigh = (1 - band[1]) * 140}
						{@const yLow = (1 - band[0]) * 140}
						{@const linePts = sparkline(shares, 800, 140)}
						{@const dots = chartDots(detail.days, 800, 140)}
						<div class="chart-block">
							<div class="sec-head">
								<h2>Control history <small class="label">Last {detail.days.length} days</small></h2>
								<span class="chart-key">
									<span class="ck m"><i></i>Magma</span>
									<span class="ck c"><i></i>Contested ({Math.round(band[0] * 100)}–{Math.round(band[1] * 100)}%)</span>
									<span class="ck a"><i></i>Aqua</span>
								</span>
							</div>
							<div class="chart-wrap">
								<svg viewBox="0 0 800 140" role="img" aria-label="Magma's share by day; between {Math.round(band[0] * 100)}% and {Math.round(band[1] * 100)}% the zone is contested">
									<defs>
										<linearGradient id="zone-area-m" x1="0" y1="0" x2="0" y2="1">
											<stop offset="0%" stop-color="#ff6b42" stop-opacity="0.34" />
											<stop offset="100%" stop-color="#ff6b42" stop-opacity="0.02" />
										</linearGradient>
									</defs>
									<rect x="0" y={yHigh} width="800" height={yLow - yHigh} class="band" />
									<line x1="0" x2="800" y1={yHigh} y2={yHigh} class="grid-line" />
									<line x1="0" x2="800" y1={70} y2={70} class="mid-line" />
									<line x1="0" x2="800" y1={yLow} y2={yLow} class="grid-line" />
									<text x="8" y={yHigh - 5}>{Math.round(band[1] * 100)}% Magma</text>
									<text x="8" y={yLow + 13}>{Math.round(band[0] * 100)}% Aqua</text>
									<polygon class="area-m" points="0,140 {linePts} 800,140" />
									<polyline class="m" points={linePts} />
									{#each dots as d, idx (idx)}
										<circle cx={d.x} cy={d.y} r="4.5" class="chart-dot" class:aqua-dot={d.share < 0.5}>
											<title>{d.date}: Magma {Math.round(d.share * 100)}% · Aqua {Math.round((1 - d.share) * 100)}%</title>
										</circle>
									{/each}
								</svg>
							</div>
							<div class="axis muted small">
								<span>{shortDate(detail.days[0].tick)}</span>
								{#if detail.days.length > 1}<span>{shortDate(detail.days[detail.days.length - 1].tick)}</span>{/if}
							</div>
						</div>
					{/if}
				</section>

				<section class="panel scroll-panel">
					<div class="sec-head">
						<h2>Live activity</h2>
						<span class="label muted">{feed.length} events</span>
					</div>
					{#if feed.length}
						<div class="inner-scroll">
							{#each feed as e (e.id)}
								<div class="log">
									<span class="log-dot" data-side={e.side}></span>
									<span class="log-time num muted">{time(e.at)}</span>
									<span class="log-text"><b class="ink" data-side={e.side} style:color={inkOf(e)}>{e.name}</b> {said(e.source)}</span>
									<span class="log-pts num" data-side={e.side}>+{e.points.toFixed(1)}</span>
								</div>
							{/each}
							{#if more && feed.length >= 50}
								<button type="button" class="older" onclick={loadOlder} disabled={loading}>{loading ? 'Loading…' : 'Load older activity'}</button>
							{/if}
						</div>
					{:else}
						<p class="muted empty-box">No activity recorded here yet.</p>
					{/if}
				</section>
			</div>

			<!-- Right Column: Hoenn Minimap + Your Contribution + Points Earned Here + Scrollable Top This Week -->
			<aside class="right-col">
				{#if shape}
					<section class="panel minimap-card" data-state={state} aria-label="{z.name} location on Hoenn map">
						<div class="sec-head">
							<span class="label">Location in Hoenn</span>
							<a class="map-link" href="/turf">Full map ›</a>
						</div>
						<a class="minimap-frame" href="/turf" title="View {z.name} on the full Turf map">
							<img class="mini-bg" src={brain.regionMap} alt="" />
							<svg class="mini-svg" viewBox="0 0 {W} {H}" aria-hidden="true">
								<g class="mini-zone" data-state={state}>
									{#each shape.cells as c, i (i)}
										<rect x={c.x} y={c.y} width="1" height="1" class="mini-cell" />
									{/each}
									<path d={shape.outline} class="mini-outline" />
								</g>
								{#if pin}
									<circle cx={pin.x + 0.5} cy={pin.y + 0.5} r="1.4" class="mini-pulse" data-state={state} />
									<circle cx={pin.x + 0.5} cy={pin.y + 0.5} r="0.52" class="mini-dot" data-state={state} />
								{/if}
							</svg>
						</a>
					</section>
				{/if}

				{#if run}
					{@const earns = earnsHere(z, run.side)}
					{@const sideWord = run.side === 'magma' ? 'Magma' : 'Aqua'}
					{@const mySharePct = mine && mine.weekSide > 0 ? Math.min(100, Math.round((mine.weekYou / mine.weekSide) * 100)) : 0}
					<section class="panel contrib-card" data-side={run.side}>
						<div class="sec-head">
							<span class="label">Your contribution</span>
							{#if mine && mine.weekSide > 0}
								<span class="share-pill" data-side={run.side}>{pct(mine.weekYou / mine.weekSide)} of {sideWord}</span>
							{/if}
						</div>
						{#if mine}
							<div class="contrib-stats">
								<div class="cstat">
									<span class="cstat-k">This week</span>
									<b class="num big ink" data-side={run.side}>{mine.weekYou}</b>
									<small class="muted">of {sideWord}'s {mine.weekSide}</small>
								</div>
								<div class="cstat">
									<span class="cstat-k">Today</span>
									<b class="num big">+{mine.you}</b>
									<small class="muted">of {sideWord}'s {mine.side}</small>
								</div>
							</div>
							<div class="contrib-bar" aria-hidden="true">
								<span data-side={run.side} style:width="{mySharePct}%"></span>
							</div>
						{:else}
							<p class="muted small">Loading your stats…</p>
						{/if}
					</section>

					<section class="panel earns-card" data-side={run.side}>
						<span class="label">Points earned here</span>
						<ul class="earns">
							{#each earns.lines as e (e.label)}
								{@const kind = earnKind(e.label)}
								<li>
									<span class="earn-l">
										<span class="earn-ico" class:muted-ico={!e.pts} aria-hidden="true">
											{#if e.badge}
												<Badge n={e.badge} size={18} />
											{:else if kind === 'catch'}
												<!-- Poké Ball sprite -->
												<svg viewBox="0 0 24 24" width="18" height="18">
													<circle cx="12" cy="12" r="10" fill="#f7f9fc" stroke="#0d1522" stroke-width="2" />
													<path d="M2 12 A10 10 0 0 1 22 12 Z" fill="#ef4444" stroke="#0d1522" stroke-width="2" />
													<line x1="2" y1="12" x2="22" y2="12" stroke="#0d1522" stroke-width="2.2" />
													<circle cx="12" cy="12" r="3.4" fill="#ffffff" stroke="#0d1522" stroke-width="1.8" />
												</svg>
											{:else if kind === 'trainer'}
												<!-- Crossed Battle Swords / VS sprite -->
												<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="#ffd152" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
													<path d="M4 20 L18 6 M14 4 L20 4 L20 10" />
													<path d="M20 20 L6 6 M10 4 L4 4 L4 10" stroke="#62e0ff" />
													<circle cx="12" cy="12" r="2.2" fill="#fff4c2" stroke="none" />
												</svg>
											{:else}
												<!-- Empty gym badge slot -->
												<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8">
													<polygon points="12,3 20,12 12,21 4,12" stroke-dasharray="3 2" opacity="0.55" />
												</svg>
											{/if}
										</span>
										{e.label}
									</span>
									<b class="num earn-v" class:dim={!e.pts}>{e.pts ? `+${e.pts}` : '—'}</b>
								</li>
							{/each}
							{#if earns.bonus}
								<li class="bonus-row" data-side={run.side}>
									<span class="earn-l">
										<span class="earn-ico" aria-hidden="true">
											<img src="/ui/{run.side}-emblem.svg" alt="" width="18" height="18" />
										</span>
										{earns.bonus.label}
									</span>
									<b class="num bonus-val" data-side={run.side}>{earns.bonus.mult}</b>
								</li>
							{/if}
						</ul>
					</section>
				{/if}

				<section class="panel scroll-panel">
					<div class="sec-head">
						<h2>Top this week</h2>
						{#if detail.top.length}
							<span class="captain-pill">★ Captain: <b>{detail.top[0].name}</b></span>
						{/if}
					</div>
					{#if detail.top.length}
						<div class="inner-scroll">
							{#each detail.top as t, idx (t.pib)}
								<div class="top">
									<span class="rank num" class:first={idx === 0}>#{idx + 1}</span>
									<span class="who ink" data-side={t.side} style:color={inkOf(t)}>{t.name}</span>
									<span class="track"><span data-side={t.side} style:width="{(t.points / best) * 100}%"></span></span>
									<span class="num pts-val">{t.points.toFixed(1)}</span>
								</div>
							{/each}
						</div>
					{:else}
						<p class="muted empty-box">Nobody has earned points here this week yet.</p>
					{/if}
				</section>
			</aside>
		</div>
	{:else if !error}
		<p class="muted" role="status">Loading zone…</p>
	{/if}
</main>

<style>
	.cockpit {
		height: 100%;
		min-height: 0;
		box-sizing: border-box;
		max-width: 84rem;
		width: 100%;
		margin: 0 auto;
		padding: 0.85rem 1.25rem;
		display: grid;
		grid-template-rows: auto minmax(0, 1fr);
		gap: 0.85rem;
		overflow: hidden;
	}
	p {
		margin: 0;
	}
	h2 {
		margin: 0;
		font-size: 0.94rem;
		display: inline-flex;
		align-items: baseline;
		gap: 0.45rem;
	}
	h2 small {
		font-weight: 400;
		color: var(--muted);
	}
	.panel {
		padding: 0.85rem 1rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
		display: flex;
		flex-direction: column;
		gap: 0.7rem;
		box-sizing: border-box;
	}
	.scroll-panel {
		min-height: 0;
		height: 100%;
		overflow: hidden;
	}
	.inner-scroll {
		min-height: 0;
		flex: 1;
		overflow-y: auto;
		overscroll-behavior: contain;
		padding-right: 0.25rem;
		display: flex;
		flex-direction: column;
		gap: 0.4rem;
		scrollbar-width: thin;
		scrollbar-color: var(--border-strong) transparent;
	}
	.sec-head {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.4rem 0.75rem;
		flex: none;
	}

	/* Single-Row Compact Zone Hero */
	.zone-hero {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.6rem 1rem;
		padding: 0.7rem 1.05rem;
		background:
			radial-gradient(ellipse 65% 150% at 8% 0%, color-mix(in srgb, var(--hero-c, var(--border-strong)) 16%, transparent), transparent 68%),
			var(--panel);
		border-color: color-mix(in srgb, var(--hero-c, var(--border)) 42%, var(--border));
	}
	.zone-hero[data-state='magma'] {
		--hero-c: var(--magma);
	}
	.zone-hero[data-state='aqua'] {
		--hero-c: var(--aqua);
	}
	.zone-hero[data-state='contested'] {
		--hero-c: var(--contested);
	}
	.hero-left {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.65rem;
	}
	.back-pill {
		display: inline-flex;
		align-items: center;
		padding: 3px 10px;
		border-radius: 999px;
		background: var(--sunk);
		border: 1px solid var(--border-strong);
		color: var(--text-2);
		font-size: 0.76rem;
		font-weight: 650;
		text-decoration: none;
		transition: color 140ms ease, border-color 140ms ease;
	}
	.back-pill:hover {
		color: var(--text);
		border-color: var(--text-2);
	}
	.hero-left h1 {
		margin: 0;
		font-size: 1.38rem;
		line-height: 1.1;
	}
	.hero-tags {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.45rem;
	}
	.terrain-pill,
	.weight-pill {
		padding: 3px 9px;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.66rem;
		font-weight: 700;
		background: var(--sunk);
		border: 1px solid var(--border);
		color: var(--text-2);
	}
	.terrain-pill[data-terrain='sea'] {
		color: var(--aqua-tint);
		border-color: color-mix(in srgb, var(--aqua) 40%, var(--border));
	}
	.terrain-pill[data-terrain='land'] {
		color: var(--magma-tint);
		border-color: color-mix(in srgb, var(--magma) 40%, var(--border));
	}
	.weight-pill.w3 {
		color: #fde68a;
		border-color: rgb(251 191 36 / 0.55);
		background: rgb(32 22 6 / 0.6);
	}
	.weight-pill.jackpot {
		color: #1b1404;
		background: linear-gradient(135deg, #fff1a8, #f5b942);
		border-color: #fff8d6;
	}
	.state-badge {
		padding: 2px 9px;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.68rem;
		font-weight: 800;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		background: var(--sunk);
		border: 1px solid var(--border-strong);
		color: var(--text-2);
	}
	.state-badge[data-state='magma'] {
		color: var(--magma-tint);
		border-color: color-mix(in srgb, var(--magma) 55%, transparent);
		background: color-mix(in srgb, var(--magma) 16%, var(--sunk));
	}
	.state-badge[data-state='aqua'] {
		color: var(--aqua-tint);
		border-color: color-mix(in srgb, var(--aqua) 55%, transparent);
		background: color-mix(in srgb, var(--aqua) 16%, var(--sunk));
	}
	.state-badge[data-state='contested'] {
		color: var(--contested);
		border-color: color-mix(in srgb, var(--contested) 55%, transparent);
		background: color-mix(in srgb, var(--contested) 16%, var(--sunk));
	}

	/* Fixed 2-Column Cockpit */
	.body {
		min-height: 0;
		height: 100%;
		display: grid;
		grid-template-columns: minmax(0, 1.35fr) minmax(340px, 410px);
		gap: 0.9rem;
		align-items: stretch;
	}
	.left-col {
		min-height: 0;
		height: 100%;
		display: grid;
		grid-template-rows: auto minmax(0, 1fr);
		gap: 0.85rem;
	}
	.right-col {
		min-height: 0;
		height: 100%;
		display: grid;
		grid-template-rows: auto auto minmax(0, 1fr);
		gap: 0.85rem;
	}
	.right-col:not(:has(.contrib-card)) {
		grid-template-rows: minmax(0, 1fr);
	}

	.share[data-state='magma'] {
		border-color: color-mix(in srgb, var(--magma) 40%, var(--border));
	}
	.share[data-state='aqua'] {
		border-color: color-mix(in srgb, var(--aqua) 40%, var(--border));
	}
	.share[data-state='contested'] {
		border-color: color-mix(in srgb, var(--contested) 45%, var(--border));
	}
	.pts-summary {
		display: inline-flex;
		align-items: baseline;
		gap: 0.45rem;
		font-size: 0.8rem;
	}
	.m {
		color: var(--magma-tint);
	}
	.a {
		color: var(--aqua-tint);
	}
	.live-gauge {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		padding: 0.65rem 0.85rem;
		border-radius: 11px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.score {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 0.85rem;
	}
	.score .num {
		font-size: 1.35rem;
		font-weight: 800;
		white-space: nowrap;
	}
	.bar-wrap {
		--war-h: 15px;
	}
	.empty-callout {
		font-size: 0.78rem;
		color: var(--muted);
		text-align: center;
	}

	/* Compact History Chart */
	.chart-block {
		display: flex;
		flex-direction: column;
		gap: 0.4rem;
	}
	.chart-key {
		display: inline-flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.65rem;
		font-size: 0.7rem;
		color: var(--muted);
	}
	.ck {
		display: inline-flex;
		align-items: center;
		gap: 4px;
	}
	.ck i {
		width: 7px;
		height: 7px;
		border-radius: 50%;
	}
	.ck.m i {
		background: var(--magma);
	}
	.ck.c i {
		background: var(--contested);
	}
	.ck.a i {
		background: var(--aqua);
	}
	.chart-wrap {
		padding: 0.45rem 0.55rem;
		border-radius: 10px;
		background: color-mix(in srgb, var(--sunk) 88%, #070b12);
		border: 1px solid var(--border);
	}
	svg {
		width: 100%;
		height: auto;
		display: block;
		overflow: visible;
	}
	.band {
		fill: var(--contested);
		opacity: 0.13;
	}
	.grid-line {
		stroke: rgb(255 255 255 / 0.1);
		stroke-dasharray: 4 6;
	}
	.mid-line {
		stroke: rgb(255 255 255 / 0.16);
	}
	text {
		fill: var(--muted);
		font: 11px var(--font-body);
	}
	@media (max-width: 767px) {
		.chart-wrap svg text {
			font-size: 20px;
		}
		.chart-wrap svg .chart-dot {
			r: 7;
		}
		.mob-sub {
			display: inline-flex;
			width: 100%;
		}
		.mob-sub button {
			flex: 1;
		}
		.body[data-mob='overview'] .scroll-panel,
		.body[data-mob='overview'] .right-col {
			display: none;
		}
		.body[data-mob='activity'] .share,
		.body[data-mob='activity'] .right-col {
			display: none;
		}
		.body[data-mob='leaders'] .left-col {
			display: none;
		}
	}
	.side-ico {
		--s: 15px;
		vertical-align: -2px;
	}
	.pts-summary b {
		display: inline-flex;
		align-items: center;
		gap: 4px;
	}
	.mob-sub {
		display: none;
	}
	.area-m {
		fill: url(#zone-area-m);
	}
	polyline {
		fill: none;
		stroke-width: 3.5;
		stroke-linejoin: round;
		stroke-linecap: round;
	}
	polyline.m {
		stroke: var(--magma);
	}
	.chart-dot {
		fill: var(--magma);
		stroke: var(--panel);
		stroke-width: 2;
		cursor: pointer;
	}
	.chart-dot.aqua-dot {
		fill: var(--aqua);
	}
	.axis {
		display: flex;
		justify-content: space-between;
	}

	/* Hoenn Location Minimap */
	.minimap-card {
		padding: 0.65rem 0.78rem 0.72rem;
		gap: 0.45rem;
	}
	.map-link {
		font-size: 0.72rem;
		font-weight: 650;
		color: var(--muted);
		text-decoration: none;
		transition: color 140ms ease;
	}
	.map-link:hover {
		color: var(--text);
	}
	.minimap-frame {
		position: relative;
		display: block;
		width: 100%;
		aspect-ratio: 28 / 15;
		border-radius: 9px;
		overflow: hidden;
		border: 1px solid var(--border-strong);
		background: #0a1220;
	}
	.mini-bg {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		object-fit: fill;
		image-rendering: pixelated;
		filter: brightness(0.62) saturate(0.82);
		transition: filter 160ms ease;
	}
	.minimap-frame:hover .mini-bg {
		filter: brightness(0.76) saturate(0.95);
	}
	.mini-svg {
		position: relative;
		z-index: 1;
		width: 100%;
		height: 100%;
		display: block;
		overflow: visible;
	}
	.mini-zone {
		--zc: #e2e8f0;
	}
	.mini-zone[data-state='magma'],
	.mini-pulse[data-state='magma'],
	.mini-dot[data-state='magma'] {
		--zc: var(--magma);
	}
	.mini-zone[data-state='aqua'],
	.mini-pulse[data-state='aqua'],
	.mini-dot[data-state='aqua'] {
		--zc: var(--aqua);
	}
	.mini-zone[data-state='contested'],
	.mini-pulse[data-state='contested'],
	.mini-dot[data-state='contested'] {
		--zc: var(--gold);
	}
	.mini-cell {
		fill: var(--zc);
		fill-opacity: 0.72;
	}
	.mini-outline {
		fill: none;
		stroke: #fff;
		stroke-width: 0.16;
		stroke-linejoin: round;
		filter: drop-shadow(0 0 0.45px var(--zc));
	}
	.mini-pulse {
		fill: none;
		stroke: var(--zc, #fff);
		stroke-width: 0.18;
		transform-box: fill-box;
		transform-origin: center;
		animation: mini-ping 2.2s cubic-bezier(0.2, 0.7, 0.3, 1) infinite;
	}
	.mini-dot {
		fill: #fff;
		stroke: var(--zc, #0d1522);
		stroke-width: 0.22;
	}
	@keyframes mini-ping {
		0% {
			transform: scale(0.45);
			opacity: 0.95;
		}
		100% {
			transform: scale(2.15);
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.mini-pulse {
			animation: none;
			opacity: 0.5;
		}
	}

	/* Right Cards */
	.contrib-card,
	.earns-card {
		padding: 0.65rem 0.85rem;
		gap: 0.42rem;
	}
	.share-pill {
		padding: 2px 8px;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.64rem;
		font-weight: 700;
		color: var(--accent-tint);
		background: color-mix(in srgb, var(--accent) 16%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--accent) 40%, var(--border));
	}
	.contrib-stats {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.5rem;
	}
	.cstat {
		display: flex;
		flex-direction: column;
		gap: 1px;
		padding: 0.4rem 0.6rem;
		border-radius: 9px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.cstat-k {
		font-family: var(--font-label);
		font-size: 0.58rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.big {
		font-size: 1.24rem;
		line-height: 1.12;
	}
	.cstat small {
		font-size: 0.7rem;
	}
	.contrib-bar {
		height: 5px;
		border-radius: 999px;
		background: var(--sunk);
		border: 1px solid var(--border);
		overflow: hidden;
	}
	.contrib-bar span {
		display: block;
		height: 100%;
		border-radius: inherit;
		background: var(--accent);
	}

	.earns {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 0.28rem;
		font-size: 0.8rem;
	}
	.earns li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.6rem;
		padding: 0.32rem 0.55rem;
		border-radius: 8px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.earns li.bonus-row {
		background: color-mix(in srgb, var(--accent) 12%, var(--sunk));
		border-color: color-mix(in srgb, var(--accent) 40%, var(--border));
	}
	.earn-l {
		display: inline-flex;
		align-items: center;
		gap: 0.55rem;
		min-width: 0;
	}
	.earn-ico {
		width: 24px;
		height: 24px;
		border-radius: 6px;
		background: color-mix(in srgb, var(--panel) 80%, #070b12);
		border: 1px solid var(--border);
		display: grid;
		place-items: center;
		flex: none;
	}
	.earn-ico.muted-ico {
		opacity: 0.55;
	}
	.earn-ico img {
		display: block;
	}
	.earn-v.dim {
		color: var(--muted);
	}
	.bonus-val {
		color: var(--accent-tint);
	}

	/* Top & Live rows */
	.captain-pill {
		padding: 2px 8px;
		border-radius: 999px;
		font-size: 0.72rem;
		color: var(--gold);
		background: color-mix(in srgb, var(--gold) 12%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--gold) 40%, var(--border));
	}
	.top {
		display: grid;
		grid-template-columns: 1.9rem 7rem minmax(0, 1fr) 2.8rem;
		align-items: center;
		gap: 0.5rem;
		padding: 0.38rem 0.55rem;
		border-radius: 8px;
		background: var(--sunk);
		border: 1px solid var(--border);
		font-size: 0.82rem;
	}
	.rank {
		font-size: 0.72rem;
		font-weight: 700;
		color: var(--muted);
	}
	.rank.first {
		color: var(--gold);
	}
	.who {
		white-space: nowrap;
		font-weight: 700;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.track {
		height: 7px;
		border-radius: 999px;
		overflow: hidden;
		background: var(--panel);
	}
	.track span {
		display: block;
		height: 100%;
		border-radius: inherit;
		background: linear-gradient(90deg, var(--accent), color-mix(in srgb, var(--accent) 65%, #fff));
	}
	.pts-val {
		text-align: right;
		font-weight: 700;
		color: var(--text);
	}
	.log {
		display: grid;
		grid-template-columns: 8px 5.8rem minmax(0, 1fr) auto;
		align-items: center;
		gap: 0.5rem;
		padding: 0.4rem 0.6rem;
		border-radius: 8px;
		background: var(--sunk);
		border: 1px solid var(--border);
		font-size: 0.8rem;
		line-height: 1.35;
	}
	.log-dot {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--accent);
	}
	.log-time {
		font-size: 0.72rem;
	}
	.log-pts {
		padding: 1px 6px;
		border-radius: 999px;
		font-size: 0.72rem;
		font-weight: 700;
		color: var(--accent-tint);
		background: color-mix(in srgb, var(--accent) 16%, transparent);
	}
	.empty-box {
		padding: 0.9rem 0.5rem;
		text-align: center;
		font-size: 0.82rem;
		border-radius: 9px;
		background: var(--sunk);
		border: 1px dashed var(--border);
	}
	.small {
		font-size: 0.76rem;
	}
	.older {
		align-self: flex-start;
		margin-top: 0.25rem;
	}

	@media (max-width: 1024px) {
		.cockpit {
			height: auto;
			overflow: visible;
			padding: 0.85rem;
		}
		.body {
			grid-template-columns: minmax(0, 1fr);
			height: auto;
		}
		.left-col,
		.right-col {
			height: auto;
		}
		.scroll-panel {
			max-height: 22rem;
		}
	}
	@media (max-width: 640px) {
		.log {
			grid-template-columns: 7px 1fr auto;
		}
		.log-time {
			grid-column: 2 / -1;
			font-size: 0.7rem;
		}
	}
</style>
