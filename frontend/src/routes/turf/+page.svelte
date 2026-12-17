<script lang="ts">
	// /turf, the living map (turf-living-map spec): the map is the screen. Each zone fills with the
	// count's ink and keeps the last count's holder as its outline; a zone's sheet says what the count
	// will do there and what one more catch, trainer or ghost would change; the closest fights sit
	// beside it. Desktop: map left, sheet and fights right. Phones: the map full width, the sheet
	// under it like a bottom sheet, the fights as chips scrolling sideways.
	import * as brain from '#lib/api.ts';
	import TurfMap from '#lib/TurfMap.svelte';
	import WarBar from '#lib/WarBar.svelte';
	import Avatar from '#lib/Avatar.svelte';
	import { canSeeEnemies, clock, closest, ink, mapShare, nightOf, oneMore, painted, pts, shareAtCount, status } from '#lib/turf.ts';
	import { ago } from '#lib/ground.ts';
	import { live } from '#lib/live.svelte.ts';

	let turf = $state<brain.Turf | null>(null);
	let rules = $state<brain.Rules | null>(null);
	let today = $state<brain.Today | null>(null);
	let week = $state<brain.YourWeek | null>(null);
	let mates = $state<brain.ScoreRow[]>([]);
	let foes = $state<brain.ScoreRow[]>([]);
	let seen = $state<Record<string, string>>({}); // the other side's footprints: zone → last seen
	let mePib = $state<number | null>(null);
	let error = $state('');
	let now = $state(Date.now());
	let picked = $state<string | null>(null);
	type ZoneFilter = 'all' | 'flipping' | 'contested' | 'unheld';
	let zoneFilter = $state<ZoneFilter>('all');
	const zoneFilters: { key: ZoneFilter; label: string }[] = [
		{ key: 'all', label: 'All' },
		{ key: 'flipping', label: 'Flipping' },
		{ key: 'contested', label: 'Contested' },
		{ key: 'unheld', label: 'Unheld' }
	];
	let days = $state<{ id: string; days: brain.ZoneDetail['days'] } | null>(null);
	let mobTab = $state<'map' | 'zone' | 'all'>('map');

	brain.me().then((p) => (mePib = p?.id ?? null), () => {});
	brain.yourWeek().then((w) => (week = w), () => {});
	const mySide = $derived(live.hello?.me.side ?? null);
	const myId = $derived(live.hello?.me.pib ?? mePib);
	const enemy = $derived(mySide === 'magma' ? 'aqua' : mySide === 'aqua' ? 'magma' : null);

	// ponytail: polled every 30 s (and at once on a live alert, a flip among them); a push of the
	// zones' ink when the brain sends one.
	$effect(() => {
		const side = mySide;
		void live.ring;
		const load = () => {
			brain.turf().then((t) => ((turf = t), (error = '')), (e) => (error = e.message));
			brain.rules().then((r) => (rules = r), () => {});
			brain.today().then((t) => (today = t), () => {});
			brain.footprints().then((f) => (seen = f), () => {});
			if (side) {
				brain.scoreboard(side, 'score').then((rows) => (mates = rows), () => {});
				const rival: brain.Side = side === 'magma' ? 'aqua' : 'magma';
				brain.scoreboard(rival, 'score').then((rows) => (foes = rows), () => {});
			}
		};
		load();
		const refresh = setInterval(load, 30_000);
		const tick = setInterval(() => (now = Date.now()), 1000);
		return () => {
			clearInterval(refresh);
			clearInterval(tick);
		};
	});

	const band = $derived<[number, number]>(rules?.contested ?? [0.45, 0.55]);
	const zones = $derived(turf?.zones ?? []);
	const filteredZones = $derived(
		zones
			.filter((x) => {
				if (zoneFilter === 'all') return true;
				const i = ink(x, band);
				if (zoneFilter === 'flipping') return i.flips;
				if (zoneFilter === 'contested') return i.contested;
				return !x.holder;
			})
			.toSorted((a, b) => a.name.localeCompare(b.name, 'en', { numeric: true }))
	);
	const fights = $derived(closest(zones, 5, band));
	const selId = $derived(picked ?? fights[0]?.id ?? zones[0]?.id ?? null);
	const z = $derived(zones.find((x) => x.id === selId) ?? null);
	const zi = $derived(z ? ink(z, band) : null);
	const day1 = $derived(zones.length > 0 && zones.every((x) => !x.holder));
	const held = $derived(turf ? mapShare(turf.share) : { magma: 0, aqua: 0 });
	const counted = $derived(shareAtCount(zones, rules?.mapWeight ?? 82));
	const night = $derived(turf && rules?.seasons ? nightOf(turf.season, turf.nextTick, rules.seasonTicks) : '');
	const weekNo = $derived(turf ? turf.weeks.magma + turf.weeks.aqua + turf.weeks.draw + 1 : 0);
	const when = $derived(turf ? (turf.season ? `Season ${turf.season.n}${night ? ` · ${night}` : ''}` : `Week ${weekNo}`) : '');
	const tz = $derived(rules ? rules.tz.split('/').at(-1)!.replaceAll('_', ' ') : '');
	const acts = $derived(z && rules && mySide ? oneMore(z, rules, mySide, today ? Math.max(0, today.cap - today.used) : null) : []);
	const zoneByName = $derived(new Map(zones.map((x) => [x.name, x])));
	const visibleFoes = $derived(
		foes.filter((r) => {
			const zone = r.where.zone ? zoneByName.get(r.where.zone) : undefined;
			return zone ? canSeeEnemies(zone, mySide, band) : false;
		})
	);
	const here = $derived(z ? mates.filter((r) => r.where.zone === z.name) : []);
	const foesHere = $derived(z ? visibleFoes.filter((r) => r.where.zone === z.name) : []);
	const name = (s: brain.Side) => (s === 'magma' ? 'Magma' : 'Aqua');
	const lead = (x: brain.Zone) => {
		const i = ink(x, band);
		return !i.gap ? 'Level' : `${name(i.magma > i.aqua ? 'magma' : 'aqua')} +${pts(i.gap)}`;
	};
	const shortAct: Record<string, string> = {
		catch: 'Catch',
		trainer: 'Trainer',
		ghost: 'Ghost'
	};
	const paintPill = (x: brain.Zone) => {
		const p = painted(x);
		return p ? { label: `${name(p)} tint`, side: p } : { label: x.holder ? 'Contested' : 'Untinted', side: null };
	};
	const list = (ids: string[]) => new Intl.ListFormat('en', { type: 'conjunction' }).format(ids.map((id) => zones.find((x) => x.id === id)?.name ?? id));

	// The selected zone's last nights (its zone page's days), for the little history bars.
	$effect(() => {
		const id = selId;
		if (!id || days?.id === id) return;
		brain.zone(id).then((d) => (days = { id, days: d.days.slice(-6) }), () => {});
	});
	const pick = (id: string) => {
		picked = id;
		if (matchMedia('(max-width: 767px)').matches) document.getElementById('sheet')?.scrollIntoView({ behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth', block: 'nearest' });
	};
</script>

<svelte:head><title>Turf · PPPPv3</title></svelte:head>

<main>
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	{#if turf}
		<header class="win top-bar">
			<div class="title">
				<span class="label">{when}</span>
				<h1>Hoenn Turf War</h1>
			</div>
			<div class="season">
				<div class="bar-group">
					<div class="ends num"><span class="m"><span class="emb side-ico" data-side="magma" aria-hidden="true"></span>{held.magma}%</span><span class="mid">{day1 ? 'No zones held yet' : 'Held'}</span><span class="a">{held.aqua}%<span class="emb side-ico" data-side="aqua" aria-hidden="true"></span></span></div>
					<div class="track" role="img" aria-label="Map share held: Magma {held.magma}%, Aqua {held.aqua}%.">
						<i class="fill m" style:width="{held.magma}%"></i><i class="fill a" style:width="{held.aqua}%"></i>
						<i class="half"></i>
					</div>
				</div>
				<div class="bar-group">
					<div class="tonight-bar" role="img" aria-label="At tonight's count: Magma {counted.magma}%, Aqua {counted.aqua}%.">
						<WarBar magma={counted.magma} aqua={counted.aqua} splash={{ sides: [], n: 0 }} />
					</div>
					<div class="ends small num"><span class="m"><span class="emb side-ico" data-side="magma" aria-hidden="true"></span>{counted.magma}%</span><span class="mid">Tonight's count</span><span class="a">{counted.aqua}%<span class="emb side-ico" data-side="aqua" aria-hidden="true"></span></span></div>
				</div>
			</div>
			<div class="count">
				<span class="label">Count in</span>
				<span class="clock num">{clock(turf.nextTick, now)}</span>
				{#if rules}<span class="small">{rules.tick} {tz}</span>{/if}
			</div>
		</header>

		<div class="seg mob-sub" role="tablist" aria-label="Turf view">
			<button type="button" role="tab" aria-selected={mobTab === 'map'} onclick={() => (mobTab = 'map')}>Map</button>
			<button type="button" role="tab" aria-selected={mobTab === 'zone'} onclick={() => (mobTab = 'zone')}>{z ? z.name : 'Zone'}</button>
			<button type="button" role="tab" aria-selected={mobTab === 'all'} onclick={() => (mobTab = 'all')}>All zones</button>
		</div>

		<div class="body" data-mob={mobTab}>
			<div class="left">
				<section class="panel map-panel">
					<div class="map-top">
						<ul class="legend" aria-label="Map key">
							<li><i class="sw m"></i>Magma</li>
							<li><i class="sw a"></i>Aqua</li>
							<li><i class="sw dash"></i>Contested</li>
							<li><b class="bang">!</b>Flipping</li>
							<li><i class="sw dots"></i>Empty</li>
							<li><b class="mult-key">×2–5</b>Zone value</li>
							{#if mySide}<li><i class="you-dot" data-side={mySide}></i>You</li>{/if}
						</ul>
						<a class="rules-pill" href="/turf/rules">
							<svg class="rules-ico" viewBox="0 0 20 20" aria-hidden="true">
								<path d="M3.5 4.8A2.3 2.3 0 0 1 5.8 3H10v13.2H5.6a2.1 2.1 0 0 0-2.1 1.4V4.8Z" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round" />
								<path d="M16.5 4.8A2.3 2.3 0 0 0 14.2 3H10v13.2h4.4a2.1 2.1 0 0 1 2.1 1.4V4.8Z" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round" />
							</svg>
							<span>Rules</span>
						</a>
					</div>
					<div class="frame">
						<TurfMap {zones} selected={selId} onpick={pick} {band} {mates} enemies={visibleFoes} me={myId} />
					</div>
				</section>
				<details class="panel all">
					<summary>
						<span class="label">All zones ({zones.length})</span>
						<span class="muted sum-hint">Browse &amp; filter</span>
					</summary>
					<div class="seg zfilters" role="group" aria-label="Filter zones">
						{#each zoneFilters as f (f.key)}
							<button type="button" aria-pressed={zoneFilter === f.key} onclick={() => (zoneFilter = f.key)}>{f.label}</button>
						{/each}
					</div>
					<ul>
						{#each filteredZones as x (x.id)}
							{@const i = ink(x, band)}
							<li>
								<button type="button" aria-pressed={x.id === selId} onclick={() => pick(x.id)}>
									<b>{x.name}</b>
									<span>{x.holder ? `${name(x.holder)} holds` : 'Unheld'} · {i.share === null ? 'No points' : lead(x)}{i.flips ? ' · Flipping' : ''}</span>
								</button>
							</li>
						{:else}
							<li class="muted empty-list">No zones match this filter.</li>
						{/each}
					</ul>
				</details>
			</div>

			<div class="right">
				{#if z && zi}
					{@const tp = paintPill(z)}
					<section id="sheet" class="win sheet" aria-labelledby="zone-name" aria-live="polite">
						<div class="zh">
							<div class="zh-left">
								<h2 id="zone-name">{z.name}</h2>
								<span class="w" class:jackpot={z.jackpot}>×{z.weight}</span>
							</div>
							<span class="held-pill" data-side={z.holder ?? undefined}>
								{z.sea ? 'Sea' : 'Land'} · {#if z.holder}<span class="emb side-ico" data-side={z.holder} aria-label={name(z.holder)}></span> ({z.nights ?? 0}n){:else}Unheld{/if}
							</span>
						</div>
						<div class="split num"><span class="m"><span class="emb side-ico" data-side="magma" aria-hidden="true"></span>{pts(zi.magma)}</span><span class="a">{pts(zi.aqua)}<span class="emb side-ico" data-side="aqua" aria-hidden="true"></span></span></div>
						<div class="zbar" role="img" aria-label="At the count Magma {pts(zi.magma)} points, Aqua {pts(zi.aqua)} points">
							{#if zi.share !== null}<i class="fill m" style:width="{zi.share * 100}%"></i><i class="fill a" style:width="{(1 - zi.share) * 100}%"></i>{/if}
							<i class="band" style:left="{band[0] * 100}%" style:width="{(band[1] - band[0]) * 100}%"></i>
							<i class="half"></i>
						</div>
						{#if z.jackpot}<p class="jp">★ Jackpot ×10 this season{z.baseWeight ? ` (normally ×${z.baseWeight})` : ''}</p>{/if}
						<p class="status">{status(z, mySide, band)}</p>
						{#if acts.length}
							<div class="acts">
								{#each acts as a (a.key)}
									<div class="act" class:good={a.verdict === 'takes' || a.verdict === 'saves'} data-side={a.verdict === 'takes' || a.verdict === 'saves' ? mySide : undefined}>
										<span class="act-k">{shortAct[a.key] ?? a.name}</span>
										<b class="num">+{pts(a.add)}</b>
										<span class="act-out">{a.note} · {a.after}%</span>
										{#if a.swing}<span class="act-swing">+{a.swing}% map</span>{/if}
									</div>
								{/each}
							</div>
						{/if}
						<div class="facts">
							<span class="tint-chip" data-side={tp.side ?? undefined} title="A held zone is tinted in every Pib's game">
								In-game: <b>{tp.label}</b>
							</span>
							{#if days?.id === z.id && days.days.length}
								<span class="hist" role="img" aria-label="Magma's share at the last {days.days.length} counts, then tonight's">
									{#each days.days as d (d.tick)}<i class:m={d.share >= 0.5} style:height="{Math.max(2, Math.round(d.share * 20))}px"></i>{/each}<i class="now" class:m={(zi.share ?? 0) >= 0.5} style:height="{Math.max(2, Math.round((zi.share ?? 0) * 20))}px"></i>
								</span>
							{/if}
							<a class="more" href="/turf/{z.id}">Details →</a>
						</div>
						{#if here.length || foesHere.length || (enemy && seen[z.id])}
							<div class="here">
								{#each here as p (p.pib)}
									<a href="/trainer/{p.pib}"><span class="av" class:you={p.pib === myId} data-side={p.side}><Avatar name={p.name} picture={p.picture} /></span><b>{p.pib === myId ? 'You' : p.name}</b><span class="muted">{p.where.online ? 'now' : ago(p.where.at, now)}</span></a>
								{/each}
								{#each foesHere as p (p.pib)}
									<a href="/trainer/{p.pib}" class="foe-row"><span class="av" data-side={p.side}><Avatar name={p.name} picture={p.picture} /></span><b>{p.name}</b><span class="foe-tag" data-side={p.side}>{name(p.side)}</span><span class="muted">{p.where.online ? 'now' : ago(p.where.at, now)}</span></a>
								{/each}
								{#if enemy && seen[z.id] && !foesHere.length}<p class="muted">{name(enemy)} spotted {ago(seen[z.id], now)}</p>{/if}
							</div>
						{/if}
					</section>
				{/if}

				{#if fights.length}
					<section class="fights" aria-labelledby="fights">
						<h2 id="fights">Closest fights tonight</h2>
						<div class="flist">
							{#each fights as f (f.id)}
								{@const i = ink(f, band)}
								<button type="button" class="fight" class:flips={i.flips} aria-pressed={f.id === selId} onclick={() => pick(f.id)}>
									<span class="fn"><b>{f.name}</b><small><span class:jackpot={f.jackpot}>×{f.weight}</span> · {f.holder ? name(f.holder) : 'Unheld'}</small></span>
									<span class="fbar" aria-hidden="true"><i class="fill m" style:width="{(i.share ?? 0) * 100}%"></i><i class="fill a" style:width="{(1 - (i.share ?? 0)) * 100}%"></i><i class="half"></i></span>
									<span class="fl num">{lead(f)}</span>
									{#if i.flips}<b class="bang" aria-label="flips at the count">!</b>{/if}
								</button>
							{/each}
						</div>
					</section>
				{:else}
					<p class="small quiet">No fights yet tonight — the first catch starts one.</p>
				{/if}
			</div>
		</div>

		<footer class="foot">
			{#if week}
				<span class="foot-pill">
					<span class="label">Your week</span>
					<b class="num ink" data-side={mySide ?? undefined}>+{week.added} pts</b>
					{#if week.tipped.length && mySide}<small class="muted">· tipped {week.tipped.length > 3 ? `${week.tipped.length} zones` : list(week.tipped)}</small>{/if}
				</span>
			{/if}
			{#if turf.champions.length}
				<span class="foot-pill">
					<span class="label">Past</span>
					{#each turf.champions.slice(0, 4) as c, n (c.n)}{n ? ' · ' : ''}<span class="ink" data-side={c.winner || undefined}>S{c.n} {c.winner ? name(c.winner) : 'Draw'}</span>{/each}
				</span>
			{/if}
		</footer>
	{:else if !error}
		<p class="muted" role="status">Loading the turf map…</p>
	{/if}
</main>

<style>
	.top-bar {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 1.75rem;
		padding: 0.75rem 1.1rem;
		margin-bottom: 1rem;
	}
	h1 {
		margin: 0;
		font-size: 1.4rem;
		line-height: 1.15;
	}
	.title {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.title .label {
		font-size: 0.68rem;
		color: var(--muted);
	}
	.small {
		font-size: 0.78rem;
		color: var(--muted);
	}
	.season {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.bar-group {
		display: flex;
		flex-direction: column;
		gap: 3px;
	}
	.ends {
		display: flex;
		justify-content: space-between;
		gap: 1rem;
		font-size: 0.85rem;
	}
	.ends .mid {
		color: var(--muted);
		font-weight: 500;
	}
	.m {
		color: var(--magma-tint);
	}
	.a {
		color: var(--aqua-tint);
	}
	/* Unified Splatoon glossy ink bars matching WarBar */
	.track,
	.zbar,
	.fbar {
		position: relative;
		display: block;
		overflow: hidden;
		border-radius: 999px;
		background: color-mix(in srgb, var(--border) 85%, #070a10);
		box-shadow:
			inset 0 1.5px 3px rgb(0 0 0 / 0.45),
			0 0 0 1px rgb(255 255 255 / 0.06);
	}
	.track {
		height: 11px;
	}
	.tonight-bar {
		--war-h: 11px;
	}
	.fill {
		position: absolute;
		top: 0;
		bottom: 0;
		transition: width 360ms cubic-bezier(0.22, 1, 0.36, 1);
	}
	.fill::after {
		content: '';
		position: absolute;
		left: 0;
		right: 0;
		top: 0;
		height: 46%;
		background: linear-gradient(180deg, rgb(255 255 255 / 0.3), transparent);
		pointer-events: none;
	}
	.fill.m {
		left: 0;
		background: linear-gradient(90deg, #d93622 0%, #ff5e3a 65%, #ff8552 100%);
	}
	.fill.a {
		right: 0;
		background: linear-gradient(270deg, #0e72bf 0%, #22b8f5 65%, #62e0ff 100%);
	}
	.half {
		position: absolute;
		left: 50%;
		top: -1px;
		bottom: -1px;
		width: 2px;
		margin-left: -1px;
		background: rgb(255 255 255 / 0.85);
		box-shadow: 0 0 6px rgb(0 0 0 / 0.65);
		z-index: 2;
	}
	.count {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		gap: 2px;
		text-align: right;
	}
	.clock {
		font-size: 2rem;
		line-height: 1.1;
		color: var(--contested);
	}
	.body {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 25rem;
		gap: 1.5rem;
		align-items: start;
	}
	.left,
	.right {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
		min-width: 0;
	}
	.panel {
		padding: 0.75rem 0.85rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	.map-panel {
		display: flex;
		flex-direction: column;
		gap: 0.6rem;
	}
	.map-top {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
	}
	.rules-pill {
		display: inline-flex;
		align-items: center;
		gap: 0.36rem;
		padding: 3px 11px;
		border-radius: 999px;
		border: 1px solid color-mix(in srgb, var(--gold) 40%, var(--border-strong));
		background: color-mix(in srgb, var(--gold) 9%, var(--sunk));
		color: color-mix(in srgb, var(--gold) 80%, var(--text));
		font-size: 0.74rem;
		font-weight: 700;
		text-decoration: none;
		transition: color 140ms ease, border-color 140ms ease, background 140ms ease, transform 140ms ease;
	}
	.rules-pill:hover {
		color: var(--text);
		border-color: color-mix(in srgb, var(--gold) 68%, transparent);
		background: color-mix(in srgb, var(--gold) 16%, var(--sunk));
		transform: translateY(-1px);
	}
	.rules-ico {
		width: 13px;
		height: 13px;
		flex: none;
	}
	.frame {
		padding: 3px;
		border-radius: 10px;
		border: 1px solid var(--border-strong);
		background: var(--sunk);
	}
	.all summary {
		display: flex;
		align-items: center;
		justify-content: space-between;
		cursor: pointer;
		list-style: none;
	}
	.sum-hint {
		font-size: 0.74rem;
	}
	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: 0.4rem 1.1rem;
		margin: 0;
		padding: 0;
		list-style: none;
		font-size: 0.8rem;
		color: var(--text-2);
	}
	.legend li {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.sw {
		width: 16px;
		height: 16px;
		border-radius: 4px;
		box-sizing: border-box;
	}
	.sw.m {
		background: linear-gradient(135deg, #ff7448, #d43222);
		box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.3);
	}
	.sw.a {
		background: linear-gradient(135deg, #4fd8ff, #1174c4);
		box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.3);
	}
	.sw.dash {
		background: rgb(242 184 75 / 0.25);
		border: 2px dashed var(--contested);
	}
	.sw.dots {
		background: radial-gradient(circle, rgb(255 255 255 / 0.4) 1px, transparent 1.5px) 0 0 / 5px 5px, var(--nobody);
	}
	.mult-key {
		padding: 1px 5px;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.64rem;
		font-weight: 800;
		background: rgb(32 22 6 / 0.94);
		border: 1px solid rgb(251 191 36 / 0.72);
		color: #fde68a;
	}
	.bang {
		display: inline-grid;
		place-items: center;
		flex: none;
		width: 16px;
		height: 16px;
		border-radius: 50%;
		background: var(--contested);
		color: #1b180e;
		font-size: 11px;
		line-height: 1;
	}
	.you-dot {
		width: 12px;
		height: 12px;
		border-radius: 50%;
		background: var(--accent);
		box-shadow:
			0 0 0 2px var(--bg),
			0 0 0 4px var(--gold);
	}
	.all summary {
		cursor: pointer;
		font-size: 0.85rem;
		color: var(--text-2);
		min-height: 32px;
		display: flex;
		align-items: center;
	}
	.zfilters {
		margin-top: 0.45rem;
	}
	.empty-list {
		font-size: 0.82rem;
		padding: 4px 6px;
	}
	.all ul {
		margin: 0.5rem 0 0;
		padding: 0;
		list-style: none;
		columns: 2 16rem;
		gap: 1rem;
	}
	.all button {
		display: flex;
		flex-direction: column;
		width: 100%;
		padding: 4px 6px;
		border: 0;
		border-radius: 6px;
		background: none;
		color: var(--text);
		text-align: left;
		font-size: 0.82rem;
		break-inside: avoid;
	}
	.all button span {
		color: var(--muted);
		font-size: 0.75rem;
	}
	.all button[aria-pressed='true'] {
		background: var(--raised);
	}
	/* The zone's sheet: the screen's one window (Emerald's frame when picked in Settings). */
	.sheet {
		display: flex;
		flex-direction: column;
		gap: 0.7rem;
		scroll-margin-top: 4rem;
	}
	.sheet p {
		margin: 0;
	}
	.zh {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 6px 10px;
	}
	.zh-left {
		display: inline-flex;
		align-items: baseline;
		gap: 7px;
	}
	.zh h2 {
		margin: 0;
		font-size: 1.28rem;
	}
	.jackpot {
		display: inline-block;
		padding: 0 5px;
		border-radius: 4px;
		background: var(--gold);
		color: #1b180e !important;
		font-family: var(--font-label);
	}
	.jp {
		font-size: 0.78rem;
		font-weight: 600;
		color: var(--contested);
	}
	:global(:root[data-frame]) .jp {
		color: #8a6a12;
	}
	.w {
		font-family: var(--font-label);
		font-size: 0.75rem;
		color: var(--contested);
	}
	:global(:root[data-frame]) .w {
		color: #8a6a12;
	}
	.held-pill {
		padding: 2px 8px;
		border-radius: 999px;
		font-size: 0.72rem;
		font-weight: 650;
		color: var(--text-2);
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.held-pill[data-side='magma'] {
		color: var(--magma-tint);
		border-color: color-mix(in srgb, var(--magma) 45%, var(--border));
	}
	.held-pill[data-side='aqua'] {
		color: var(--aqua-tint);
		border-color: color-mix(in srgb, var(--aqua) 45%, var(--border));
	}
	.split {
		display: flex;
		justify-content: space-between;
		font-size: 0.95rem;
	}
	:global(:root[data-frame]) .sheet .m {
		color: var(--magma-shade);
	}
	:global(:root[data-frame]) .sheet .a {
		color: var(--aqua-shade);
	}
	.zbar {
		height: 22px;
		border-radius: 6px;
	}
	.band {
		position: absolute;
		top: 0;
		bottom: 0;
		box-sizing: border-box;
		border-left: 2px dashed var(--contested);
		border-right: 2px dashed var(--contested);
	}
	.status {
		font-weight: 600;
		line-height: 1.4;
	}
	.acts {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 6px;
	}
	@media (max-width: 480px) {
		.acts {
			grid-template-columns: repeat(auto-fit, minmax(115px, 1fr));
		}
	}
	.side-ico {
		--s: 15px;
		vertical-align: -2px;
	}
	.ends .m,
	.ends .a,
	.split .m,
	.split .a,
	.held-pill {
		display: inline-flex;
		align-items: center;
		gap: 4px;
	}
	.mob-sub {
		display: none;
	}
	@media (max-width: 767px) {
		.mob-sub {
			display: inline-flex;
			width: 100%;
		}
		.mob-sub button {
			flex: 1;
		}
		.body[data-mob='map'] .right,
		.body[data-mob='map'] .all {
			display: none;
		}
		.body[data-mob='zone'] .map-panel,
		.body[data-mob='zone'] .all {
			display: none;
		}
		.body[data-mob='all'] .map-panel,
		.body[data-mob='all'] .right {
			display: none;
		}
		.body[data-mob='all'] .all {
			display: block;
		}
	}
	.act {
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 8px 9px;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
		font-size: 0.72rem;
		color: var(--text-2);
	}
	.act-k {
		font-family: var(--font-label);
		font-size: 0.62rem;
		letter-spacing: 0.05em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.act b {
		font-size: 1.15rem;
		line-height: 1.15;
		color: var(--text);
	}
	.act-out {
		font-size: 0.72rem;
		color: var(--text-2);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.act-swing {
		font-family: var(--font-label);
		font-size: 0.64rem;
		color: var(--gold);
	}
	.act.good {
		border-color: color-mix(in srgb, var(--accent) 65%, var(--border));
		background: color-mix(in srgb, var(--accent) 14%, var(--sunk));
	}
	.facts {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px 10px;
		font-size: 0.78rem;
		color: var(--text-2);
		padding-top: 2px;
	}
	.tint-chip {
		padding: 2px 8px;
		border-radius: 999px;
		background: var(--sunk);
		border: 1px solid var(--border);
		font-size: 0.72rem;
	}
	.tint-chip[data-side='magma'] b {
		color: var(--magma-tint);
	}
	.tint-chip[data-side='aqua'] b {
		color: var(--aqua-tint);
	}
	.facts b {
		color: var(--text);
	}
	.hist {
		display: flex;
		align-items: flex-end;
		gap: 3px;
		height: 22px;
		margin-left: auto;
	}
	.hist i {
		width: 9px;
		border-radius: 3px;
		background: linear-gradient(180deg, #62e0ff, #0e72bf);
	}
	.hist i.m {
		background: linear-gradient(180deg, #ff8552, #d93622);
	}
	.hist i.now {
		outline: 1px solid var(--text);
	}
	.here {
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 0.85rem;
	}
	.here a {
		display: flex;
		align-items: center;
		gap: 8px;
		text-decoration: none;
	}
	.foe-tag {
		padding: 1px 6px;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.62rem;
		font-weight: 700;
		color: var(--accent-tint);
		background: color-mix(in srgb, var(--accent) 16%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--accent) 45%, var(--border));
	}
	.av {
		width: 22px;
		height: 22px;
		border-radius: 50%;
		overflow: hidden;
		display: grid;
		place-items: center;
		flex: none;
		font-size: 9px;
		font-weight: 700;
		background: var(--accent);
		color: var(--accent-ink);
	}
	.av.you {
		box-shadow:
			0 0 0 2px var(--panel),
			0 0 0 4px var(--gold);
	}
	.more {
		font-size: 0.82rem;
		font-weight: 600;
	}
	.fights h2 {
		margin: 0 0 6px;
		font-size: 1rem;
	}
	.flist {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.fight {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 48px;
		padding: 6px 10px;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--panel);
		color: var(--text);
		text-align: left;
		cursor: pointer;
	}
	.fight:hover {
		background: var(--raised);
	}
	.fight[aria-pressed='true'] {
		border-color: var(--text);
		background: var(--raised);
	}
	.fn {
		display: flex;
		flex-direction: column;
		width: 8.5rem;
		flex: none;
	}
	.fn b {
		font-size: 0.88rem;
	}
	.fn small {
		font-size: 0.72rem;
		color: var(--muted);
	}
	.fbar {
		flex: 1;
		height: 10px;
		border-radius: 5px;
		border: 0;
	}
	.fl {
		width: 5.5rem;
		text-align: right;
		font-size: 0.82rem;
	}
	.quiet {
		margin: 0;
	}
	.foot {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.6rem;
		margin-top: 1rem;
		padding-top: 0.85rem;
		border-top: 1px solid var(--rule);
	}
	.foot-pill {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		padding: 5px 11px;
		border-radius: 999px;
		background: var(--panel);
		border: 1px solid var(--border);
		font-size: 0.8rem;
		color: var(--text-2);
	}
	.foot-pill .label {
		font-size: 0.64rem;
		color: var(--muted);
	}
	@media (max-width: 1100px) {
		.top-bar {
			grid-template-columns: 1fr auto;
		}
		.season {
			grid-column: 1 / -1;
			grid-row: 2;
		}
		.body {
			grid-template-columns: minmax(0, 1fr) 21rem;
		}
	}
	/* Phones: the map full width, the sheet under it like a bottom sheet, fights as chips. */
	@media (max-width: 767px) {
		header {
			gap: 0.6rem 1rem;
			margin-bottom: 0.75rem;
		}
		h1 {
			font-size: 1.25rem;
		}
		.count {
			flex-direction: row;
			align-items: center;
			gap: 6px;
			padding: 4px 10px;
			border: 1px solid var(--border-strong);
			border-radius: 999px;
		}
		.count .label {
			font-size: 0.65rem;
		}
		.count .clock {
			font-size: 0.85rem;
		}
		.count .small {
			display: none;
		}
		.track {
			height: 9px;
		}
		.tonight-bar {
			--war-h: 9px;
		}
		.body {
			display: flex;
			flex-direction: column;
			align-items: stretch;
			gap: 0.75rem;
		}
		.left {
			display: contents;
		}
		.frame {
			order: 1;
			margin: 0 -0.25rem;
			padding: 2px;
			border-width: 2px;
		}
		.legend {
			order: 5;
			font-size: 0.72rem;
			gap: 0.3rem 0.8rem;
		}
		.right {
			order: 4;
			margin: 0 -1rem;
			padding: 8px 1rem 1rem;
			border-top: 1px solid var(--border-strong);
			border-radius: 20px 20px 0 0;
			background: var(--surface);
		}
		.all {
			order: 6;
		}
		.sheet {
			border: 0;
			padding: 0;
			background: none;
		}
		:global(:root[data-frame]) .sheet {
			border: 16px solid var(--border-strong);
			padding: 0.35rem 0.5rem;
			background: #f8f8f4;
		}
		.zbar {
			height: 16px;
		}
		.flist {
			flex-direction: row;
			overflow-x: auto;
			scrollbar-width: none;
			padding-bottom: 2px;
		}
		.fight {
			flex: 0 0 auto;
			display: grid;
			grid-template-columns: auto auto;
			align-items: center;
			gap: 2px 8px;
			padding: 6px 10px;
			border-radius: 10px;
		}
		.fight.flips {
			border-color: var(--contested);
		}
		.fight .fbar {
			display: none;
		}
		.fn {
			width: auto;
		}
		.fl {
			width: auto;
			text-align: left;
			font-weight: 500;
			color: var(--text-2);
		}
		.fight .bang {
			grid-column: 2;
			grid-row: 1 / span 2;
		}
		.foot {
			flex-direction: column;
			align-items: flex-start;
		}
	}
</style>
