<script lang="ts">
	import * as brain from '#lib/api.ts';
	import Avatar from '#lib/Avatar.svelte';
	import Badge from '#lib/Badge.svelte';
	import { grid, townCells, W, H } from '#lib/hoenn.ts';
	import { countdown, mapShare, seasonBanner, weatherMark, weightPill, sparkline, trend, zoneRows, type ZoneFilter } from '#lib/turf.ts';
	import { sideName } from '#lib/names.ts';
	import { centreOf, turfOpacity } from '#lib/marks.ts';
	import { ago } from '#lib/ground.ts';
	import { live } from '#lib/live.svelte.ts';
	import { whereLine } from '#lib/score.ts';
	import { flipNews, flipped, remember, remembered, states, type ZoneState } from '#lib/motion.ts';

	const FOOTPRINTS_WINDOW = 6 * 3_600_000; // PPPP_FOOTPRINTS_WINDOW's default: the brain sends only these

	let turf = $state<brain.Turf | null>(null);
	let seen = $state<Record<string, string>>({}); // the other side's footprints: zone → last seen
	let mates = $state<brain.ScoreRow[]>([]); // you + your teammates (with where.zone & picture)
	let mePib = $state<number | null>(null);
	let showLabels = $state(true);
	let error = $state('');
	let now = $state(Date.now());
	let week = $state<brain.YourWeek | null>(null);
	let here = $state<string | null>(null); // the zone you were last seen in: "Near me"
	let filter = $state<ZoneFilter>('all');
	brain.yourWeek().then((w) => (week = w), () => {});
	brain.me().then((p) => (mePib = p?.id ?? null), () => {});
	const mySide = $derived(live.hello?.me.side ?? null);
	// Zone flip (8d, canvas MotionDesk): the zones a side took since this browser last read the map
	// ripple to the winner, the emblem lands, the news types out. The first read only remembers.
	const SEEN = 'pppp.turf.seen';
	type Flip = { z: brain.Zone; from: ZoneState; c: { x: number; y: number }; end: number };
	let flips = $state<Flip[]>([]);
	let flipN = $state(0); // a new set of flips restarts the moment
	let news = $state('');
	const fromColour: Record<ZoneState, string> = { magma: 'var(--magma)', aqua: 'var(--aqua)', contested: 'var(--contested)', nobody: 'var(--nobody)' };
	// When a cell's pixels flip: rippling out from the zone's centre, a little jitter (whole 25 ms steps).
	const rippleAt = (x: number, y: number, c: { x: number; y: number }) => Math.round(Math.hypot(x - c.x, y - c.y) * 90 + ((x * 37 + y * 11) % 7) * 25);
	function took(t: brain.Turf) {
		const seen = remembered<Record<string, ZoneState> | null>(SEEN, null);
		remember(SEEN, states(t.zones));
		const f = seen ? flipped(seen, t.zones) : [];
		if (!f.length) return;
		flips = f.flatMap((z) => {
			const c = centreOf(z.id);
			if (!c) return [];
			let end = 0;
			grid.forEach((row, y) => row.forEach((id, x) => id === z.id && (end = Math.max(end, rippleAt(x, y, c)))));
			return [{ z, from: seen![z.id], c, end }];
		});
		flipN++;
		news = flipNews(f);
	}
	const flipOf = $derived(new Map(flips.map((f) => [f.z.id, f])));
	$effect(() => {
		const side = mySide;
		void live.ring; // a live alert (a flip among them): read the map now, not at the next poll
		const load = () => {
			brain.turf().then((t) => ((turf = t), (error = ''), took(t)), (e) => (error = e.message));
			brain.footprints().then((f) => (seen = f), () => {});
			if (side) brain.scoreboard(side, 'score').then((rows) => (mates = rows), () => {});
		};
		load();
		const refresh = setInterval(load, 60_000);
		const tick = setInterval(() => (now = Date.now()), 1000);
		return () => {
			clearInterval(refresh);
			clearInterval(tick);
		};
	});
	const byId = $derived(new Map(turf?.zones.map((z) => [z.id, z]) ?? []));
	const byName = $derived(new Map(turf?.zones.map((z) => [z.name, z]) ?? []));
	const cellState = (id: string) => {
		const z = byId.get(id);
		const home = z ? (z.sea ? ' home-aqua' : ' home-magma') : '';
		if (z?.contested) return { cls: `cell contested${home}`, side: undefined };
		return { cls: `cell${z?.holder ? '' : ' nobody'}${home}`, side: z?.holder ?? undefined };
	};
	let pic = $state(false); // the region map loaded: draw the war over it
	const ms = $derived(turf ? mapShare(turf.share) : null);
	// The weight pills (4d): every zone of ×2 and up, at its middle cell, in its holder's colour. A
	// town's moves into its label where labels show (wide screens), so the two never overlap.
	const towns = new Set(townCells.map((t) => t.id));
	const pills = $derived(
		(turf?.zones ?? []).flatMap((z) => {
			const c = weightPill(z) && centreOf(z.id);
			return c ? [{ z, c, text: weightPill(z), town: towns.has(z.id), side: z.contested ? undefined : (z.holder ?? undefined) }] : [];
		})
	);
	// Footprints are the enemy's: drawn in their colour.
	const enemy = $derived(mySide === 'magma' ? 'aqua' : mySide === 'aqua' ? 'magma' : null);
	const prints = $derived(
		Object.entries(seen).flatMap(([zone, at]) => {
			const c = centreOf(zone);
			return c ? [{ zone, at, c, o: turfOpacity(now - Date.parse(at), FOOTPRINTS_WINDOW) }] : [];
		})
	);
	const myId = $derived(live.hello?.me.pib ?? mePib);
	// You + teammates grouped by Hoenn zone so overlapping pins cluster cleanly.
	const teamPins = $derived.by(() => {
		const groups = new Map<string, { zone: brain.Zone; c: { x: number; y: number }; people: brain.ScoreRow[] }>();
		for (const r of mates) {
			if (!r.where.zone) continue;
			const z = byName.get(r.where.zone);
			if (!z) continue;
			const c = centreOf(z.id);
			if (!c) continue;
			let g = groups.get(z.id);
			if (!g) {
				g = { zone: z, c, people: [] };
				groups.set(z.id, g);
			}
			g.people.push(r);
		}
		const list = [...groups.values()];
		for (const g of list) {
			g.people.sort(
				(a, b) =>
					Number(b.pib === myId) - Number(a.pib === myId) ||
					Number(b.where.online) - Number(a.where.online) ||
					b.score - a.score
			);
		}
		// Render non-you pins first so your own pin is always on top.
		list.sort((a, b) => Number(a.people.some((p) => p.pib === myId)) - Number(b.people.some((p) => p.pib === myId)));
		return list;
	});
	const pinByZone = $derived(new Map(teamPins.map((p) => [p.zone.id, p.people])));
	const contested = $derived(turf?.zones.filter((z) => z.contested).length ?? 0);
	const untouched = $derived(turf?.zones.filter((z) => z.magma + z.aqua === 0).length ?? 0);
	const hotZones = $derived(
		(turf?.zones ?? [])
			.filter((z) => z.contested || (z.magma + z.aqua > 0 && Math.abs(z.share - 0.5) <= 0.1))
			.toSorted((a, b) => Number(b.contested) - Number(a.contested) || Math.abs(a.share - 0.5) - Math.abs(b.share - 0.5))
			.slice(0, 3)
	);
	const weekNo = $derived(turf ? turf.weeks.magma + turf.weeks.aqua + turf.weeks.draw + 1 : 0);
	$effect(() => {
		const mine = mates.find((r) => r.pib === myId);
		if (mine?.where.zone) {
			here = byName.get(mine.where.zone)?.id ?? null;
			return;
		}
		if (myId) brain.trainer(myId).then((c) => (here = c.where.zone ? (byName.get(c.where.zone)?.id ?? null) : null), () => {});
	});
	const filters: { key: ZoneFilter; label: string }[] = [
		{ key: 'all', label: 'All' },
		{ key: 'land', label: 'Land' },
		{ key: 'sea', label: 'Sea' },
		{ key: 'near', label: 'Near me' }
	];
	const arrow = { rising: '↗', falling: '↘', steady: '→' };
	const list = (ids: string[]) => new Intl.ListFormat('en', { type: 'conjunction' }).format(ids.map((id) => byId.get(id)?.name ?? id));
	const townLabel = (id: string) => {
		const z = byId.get(id);
		return {
			name: (z?.name ?? id).replace(/ (City|Town)$/, '').toUpperCase(),
			side: z?.contested ? undefined : z?.holder,
			nobody: !z?.contested && !z?.holder,
			weight: z?.weight ?? 1,
			pill: weightPill(z)
		};
	};
</script>

<main>
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	{#if turf}
		<header>
			<div class="title">
				<p class="label">
					{turf.season ? seasonBanner(turf.season, now).toUpperCase() : `WEEK ${weekNo}`} · NEXT COUNT IN {countdown(turf.nextTick, now).toUpperCase()}
				</p>
				<h1>Who owns Hoenn?</h1>
			</div>
			<div class="legend">
				<span><i class="cell" data-side="magma"></i>Magma</span>
				<span><i class="cell" data-side="aqua"></i>Aqua</span>
				<span><i class="cell contested"></i>Contested</span>
				<span><i class="cell nobody"></i>Nobody yet</span>
				{#if mySide}
					<span><i class="pin-dot you"></i>You</span>
					<span><i class="pin-dot mate" data-side={mySide}></i>Teammate</span>
				{/if}
				<button type="button" class="lbl-toggle" aria-pressed={showLabels} onclick={() => (showLabels = !showLabels)}>
					{showLabels ? 'Hide labels' : 'Show labels'}
				</button>
			</div>
		</header>

		<div class="body">
			<div class="left">
			<div class="map-wrap">
				<div class="map" class:pic class:labels-off={!showLabels} style:--w={W}>
					<img class="region" src={brain.regionMap} alt="" onload={() => (pic = true)} onerror={() => (pic = false)} />
					{#each grid as row, y (y)}
						{#each row as id, x (x)}
							{#if id}
								{@const mark = weatherMark(byId.get(id))}
								{@const c = cellState(id)}
								{@const f = flipOf.get(id)}
								<a class={c.cls} data-side={c.side} href="/turf/{id}" title={byId.get(id)?.name ?? id} tabindex="-1">
									{#if mark}<span class="wx">{mark}</span>{/if}
									{#if f}{#key flipN}<i class="px" style:--from={fromColour[f.from]} style:--to={fromColour[f.z.holder ?? 'nobody']} style:--d="{rippleAt(x, y, f.c)}ms"></i>{/key}{/if}
								</a>
							{:else}
								<span class="cell none"></span>
							{/if}
						{/each}
					{/each}
					{#if enemy}
						{#each prints as p (p.zone)}
							<span class="foot" data-side={enemy} style:left="{((p.c.x + 0.5) / W) * 100}%" style:top="{((p.c.y + 0.5) / H) * 100}%" style:opacity={p.o} title="seen {ago(p.at, now)}"><i></i><i></i></span>
						{/each}
					{/if}
					{#each pills as p (p.z.id)}
						<span class="weight pill w{p.z.weight}" class:edge={p.c.x > W - 3} class:start={p.c.x < 1} class:town-pill={p.town && showLabels} data-side={p.side} style:left="{((p.c.x + 0.5) / W) * 100}%" style:top="{((p.c.y + 0.5) / H) * 100}%">{p.text}</span>
					{/each}
					{#if showLabels}
						{#each townCells as t (t.id)}
							{@const l = townLabel(t.id)}
							{@const flip = t.side === 'left'}
							<span class="town" class:flip class:below={t.side === 'below'} style:left={flip ? null : `${((t.x + 0.5) / W) * 100}%`} style:right={flip ? `${((W - t.x - 0.5) / W) * 100}%` : null} style:top="{((t.y + 0.5) / H) * 100}%"
								><i></i><span class="tag"
									><span class="ink" class:nobody={l.nobody} data-side={l.side}>{l.name}</span
									>{#if l.pill}<b class="weight w{l.weight}" data-side={l.side}>{l.pill}</b>{/if}</span
								></span
							>
						{/each}
					{/if}
					{#key flipN}
						{#each flips as f (f.z.id)}
							<img class="landed" src="/ui/{f.z.holder}.png" alt="" style:left="{((f.c.x + 0.5) / W) * 100}%" style:top="{((f.c.y + 0.5) / H) * 100}%" style:--d="{f.end + 250}ms" />
						{/each}
					{/key}
					{#each teamPins as pin (pin.zone.id)}
						{@const leadP = pin.people[0]}
						{@const hasMe = leadP.pib === myId}
						{@const anyOnline = pin.people.some((p) => p.where.online)}
						{@const tip = `${pin.zone.name}: ${pin.people.map((p) => `${p.pib === myId ? 'You' : p.name} (${p.where.online ? 'online' : whereLine(p.where, now)})`).join(', ')}`}
						<a
							class="map-pin"
							class:you={hasMe}
							class:online={anyOnline}
							data-side={leadP.side}
							href={pin.people.length === 1 ? `/trainer/${leadP.pib}` : `/turf/${pin.zone.id}`}
							title={tip}
							aria-label={tip}
							style:left="{((pin.c.x + 0.5) / W) * 100}%"
							style:top="{((pin.c.y + 0.5) / H) * 100}%"
						>
							<span class="pin-av"><Avatar name={leadP.name} picture={leadP.picture} /></span>
							{#if anyOnline}<i class="pin-live" aria-hidden="true"></i>{/if}
							{#if pin.people.length > 1}<span class="pin-more">+{pin.people.length - 1}</span>{/if}
						</a>
					{/each}
				</div>
				{#if news}
					{#key flipN}
						<p class="win news" role="status" style:--d="{Math.max(0, ...flips.map((f) => f.end)) + 600}ms">
							<span class="typed" role="img" aria-label={news}>{#each [...news] as ch, i (i)}<span aria-hidden="true" style:--i={i}>{ch}</span>{/each}</span>
							<button class="cur" aria-label="Close" onclick={() => (news = '')}>▼</button>
						</p>
					{/key}
				{/if}
			</div>
			{#if teamPins.length}
				<section class="win team-strip" data-side={mySide ?? undefined} aria-label="Your team on the map">
					<span class="label">YOUR TEAM IN HOENN</span>
					<div class="mate-chips">
						{#each teamPins.flatMap((g) => g.people.map((p) => ({ p, z: g.zone }))).toSorted((a, b) => Number(b.p.pib === myId) - Number(a.p.pib === myId) || Number(b.p.where.online) - Number(a.p.where.online)) as item (item.p.pib)}
							{@const isMe = item.p.pib === myId}
							<a class="mate-chip" class:you={isMe} class:online={item.p.where.online} href="/trainer/{item.p.pib}">
								<span class="mate-av"><Avatar name={item.p.name} picture={item.p.picture} />{#if item.p.where.online}<i class="mate-live"></i>{/if}</span>
								<span class="mate-txt"><b>{isMe ? 'You' : item.p.name}</b><small class="muted">{item.z.name}</small></span>
							</a>
						{/each}
					</div>
				</section>
			{/if}
			<section class="win your-week" data-side={mySide ?? undefined}>
				<span class="label">YOUR WEEK</span>
				{#if week}
					<div class="wk">
						<p><b class="num ink" data-side={mySide ?? undefined}>+{week.added}</b> turf points added</p>
						{#if week.days.some((d) => d > 0)}
							<svg viewBox="0 0 140 32" width="140" height="32" role="img" aria-label="Your turf points by day this week">
								<polyline points={sparkline(week.days.map((d) => d / Math.max(...week!.days)), 140, 30)} />
							</svg>
						{/if}
					</div>
					<p class="small">
						{#if week.tipped.length && mySide}You tipped {list(week.tipped)} to {mySide === 'magma' ? 'Magma' : 'Aqua'}.
						{:else if week.added}No zone tipped by your points yet this week.
						{:else}Nothing yet this week: a catch in any zone counts.{/if}
					</p>
				{:else}
					<p class="small">Your week shows once you have a run.</p>
				{/if}
			</section>
			</div>
			<div class="col">
				<section class="win war-summary">
					{#if !ms || ms.magma + ms.aqua === 0}
						<p>Nobody holds a zone yet.</p>
					{:else}
						<div class="score"><span class="num m">{ms.magma}%</span><span class="label">MAP SHARE</span><span class="num a">{ms.aqua}%</span></div>
						<span class="bar share" style:--m={ms.magma} style:--a={ms.aqua}></span>
					{/if}
					<p class="small">
						{contested} contested · {untouched} nobody has reached · {turf.season ? 'seasons' : 'weeks'}: Magma {turf.weeks.magma}, Aqua {turf.weeks.aqua}{#if turf.weeks.draw}, {turf.weeks.draw} drawn{/if}
					</p>
					{#if hotZones.length}
						<div class="hot">
							<span class="label">CLOSE RIGHT NOW</span>
							<div class="hot-list">
								{#each hotZones as z (z.id)}
									{@const pct = Math.round(z.share * 100)}
									<a class="hot-chip" href="/turf/{z.id}" class:contested={z.contested} data-side={z.contested ? undefined : (z.holder ?? undefined)}>
										<b>{z.name}</b>
										<span class="num">{pct}/{100 - pct}</span>
									</a>
								{/each}
							</div>
						</div>
					{/if}
				</section>

				{#if turf.champions.length}
					<section class="win champions">
						<h2>Past champions</h2>
						<ol>
							{#each turf.champions as c (c.n)}
								<li>
									<span class="label">SEASON {c.n}</span>
									{#if c.winner}<b class="ink" data-side={c.winner}>{c.winner === 'magma' ? 'Magma' : 'Aqua'}</b>{:else}<b>Draw</b>{/if}
									<span class="num muted">{Math.round(c.share.magma * 100)}% · {Math.round(c.share.aqua * 100)}%</span>
									{#if c.grand}<span class="chip" data-side={c.grand === 'both' ? undefined : c.grand}>Grand Champion{c.grand === 'both' ? 's: both' : ''}</span>{/if}
								</li>
							{/each}
						</ol>
					</section>
				{/if}

				<section class="win">
					<h2>All zones <small class="muted">{turf.zones.length} zones</small></h2>
					<div class="seg" role="group" aria-label="Show zones">
						{#each filters as f (f.key)}
							<button aria-pressed={filter === f.key} disabled={f.key === 'near' && !here} onclick={() => (filter = f.key)}>{f.label}</button>
						{/each}
					</div>
					<div class="zones-scroll">
					<table class="zones" aria-label="Zones, contested first">
						<thead><tr><th>Zone</th><th>Holder</th><th>Split</th><th><abbr title="7-day trend{mySide ? ` for ${sideName[mySide]}` : ''}">7D</abbr></th></tr></thead>
						<tbody>
							{#each zoneRows(turf.zones, filter, here) as z (z.id)}
								{@const pct = Math.round(z.share * 100)}
								{@const tr = mySide ? trend(z, mySide) : 'steady'}
								{@const hereMates = pinByZone.get(z.id) ?? []}
								<tr>
									<td>
										<a href="/turf/{z.id}">{z.name}</a>
										{#if z.weight > 1}<span class="weight" data-side={z.contested ? undefined : (z.holder ?? undefined)}>×{z.weight}</span>{/if}
										{#if hereMates.length}<small class="here-mates">{hereMates.map((p) => (p.pib === myId ? 'You' : p.name)).join(', ')} here</small>{/if}
										{#if enemy && seen[z.id]}<small class="muted">{sideName[enemy]} seen {ago(seen[z.id], now)}</small>{/if}
									</td>
									<td>
										{#if z.contested}<span class="contested-t">Contested</span>
										{:else if z.holder}<span class="ink" data-side={z.holder}>{z.holder === 'magma' ? 'Magma' : 'Aqua'}</span>
										{:else}<span class="muted">Nobody</span>{/if}
									</td>
									<td>
										{#if z.magma + z.aqua > 0}
											<span class="split-cell">
												<span class="bar mini" style:--m={pct} role="img" aria-label="Magma {pct}%, Aqua {100 - pct}%"></span>
												<small class="num muted">{pct}/{100 - pct}</small>
											</span>
										{:else}<span class="muted">—</span>{/if}
									</td>
									<td class="trend {tr}" aria-label={tr}>{arrow[tr]}</td>
								</tr>
							{/each}
						</tbody>
					</table>
					</div>
				</section>

				<details class="how">
					<summary>How turf is won <small class="muted">points, multipliers, weather</small></summary>
					<p>A zone goes to the side with the most points there; 55% holds it.</p>
					<ul>
						<li>a catch there: +1</li>
						<li>a trainer beaten there: +2</li>
						<li>a badge: +10 in its town {#each [1, 2, 3, 4, 5, 6, 7, 8] as n (n)}<Badge {n} size={16} />{/each}</li>
						<li>a blackout: +1 to the other side</li>
						<li>Magma ×1.15 on land, Aqua ×1.3 at sea</li>
						<li>☀︎ Magma's drought and ☂︎ Aqua's rain: a zone's holder sets its weather in the games</li>
					</ul>
					<p class="muted">
						{#if turf.season}The map is recounted every night. A season is a week: its last count, by map share (a town or
							a landmark is worth ×2 to ×5), wins it, then the map starts empty.{:else}The map is recounted every night. Sunday's count wins the week.{/if}
					</p>
				</details>
			</div>
		</div>
	{/if}
</main>

<style>
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		justify-content: space-between;
		gap: 1rem 1.5rem;
		margin-bottom: 1.5rem;
	}
	.title p {
		margin: 0 0 6px;
	}
	.legend {
		margin: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem 1.25rem;
		font-size: 0.85rem;
		color: var(--text-2);
	}
	.legend span {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.legend .cell {
		width: 16px;
		border-radius: 4px;
	}
	.left {
		display: flex;
		flex-direction: column;
		gap: 1rem;
		min-width: 0;
	}
	.wk {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
	}
	.wk .num {
		font-size: 1.5rem;
	}
	.wk polyline {
		fill: none;
		stroke: var(--accent);
		stroke-width: 2;
	}
	.win h2 {
		margin: 0;
		font-size: 1rem;
		display: flex;
		justify-content: space-between;
		align-items: baseline;
	}
	.zones-scroll {
		max-height: 30rem;
		overflow-y: auto;
	}
	.zones {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.88rem;
	}
	.zones th {
		text-align: left;
		font-family: var(--font-label);
		font-size: 0.72rem;
		font-weight: 400;
		color: var(--muted);
		padding: 0 0 6px;
		position: sticky;
		top: 0;
		background: var(--panel);
	}
	.zones td {
		padding: 6px 6px 6px 0;
		border-top: 1px solid var(--rule);
	}
	.zones td small {
		display: block;
		font-size: 0.75rem;
	}
	.zones abbr {
		text-decoration: none;
	}
	.bar.mini {
		width: 64px;
		height: 6px;
		flex-shrink: 0;
	}
	.split-cell {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		white-space: nowrap;
	}
	.split-cell small {
		font-size: 0.72rem;
	}
	.hot {
		display: flex;
		flex-direction: column;
		gap: 6px;
		padding-top: 6px;
		border-top: 1px solid var(--rule);
	}
	.hot-list {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.hot-chip {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 4px 10px;
		border-radius: 999px;
		background: var(--sunk);
		border: 1px solid var(--border-strong);
		font-size: 0.78rem;
		text-decoration: none;
	}
	.hot-chip.contested {
		border-color: color-mix(in srgb, var(--contested) 55%, var(--border));
		color: var(--contested);
	}
	.hot-chip[data-side] {
		border-color: color-mix(in srgb, var(--accent) 45%, var(--border));
		color: var(--accent-tint);
	}
	.hot-chip b {
		color: var(--text);
		font-weight: 600;
	}
	.contested-t {
		color: var(--contested);
	}
	.trend {
		text-align: center;
		color: var(--muted);
	}
	.trend.rising {
		color: var(--ok);
	}
	.trend.falling {
		color: var(--alert);
	}
	.body {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 22rem;
		gap: 2rem;
		align-items: start;
	}

	/* The map: one cell per grid square, coloured by holder. */
	.map-wrap {
		position: relative;
		padding: 14px;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	.map {
		position: relative;
		display: grid;
		grid-template-columns: repeat(var(--w), 1fr);
		gap: 3px;
	}
	.region {
		display: none;
	}
	.cell {
		position: relative;
		display: block;
		aspect-ratio: 1;
		border-radius: 4px;
		transition: transform 120ms ease, filter 120ms ease;
	}
	a.cell:hover {
		transform: scale(1.12);
		filter: brightness(1.18);
		z-index: 2;
	}
	.cell.none {
		background: var(--sunk);
		border-radius: 3px;
		opacity: 0.55;
	}
	.cell.nobody {
		background: var(--nobody);
	}
	.cell.nobody.home-aqua {
		background: #1d2f3c;
	}
	.cell.nobody.home-magma {
		background: #2f2825;
	}
	.cell[data-side] {
		background: var(--accent);
	}
	.cell.contested {
		background: repeating-linear-gradient(45deg, var(--magma) 0 3px, var(--aqua) 3px 6px);
	}

	/* Over the region map (once a cartridge is uploaded): Hoenn dimmed underneath, one cell a map
	   section with no gaps so the cells sit on their routes and towns; the sides' cells translucent
	   but still the strongest thing on the map, nobody's nearly clear. */
	/* Zone flip: each cell's pixels flash white and land in the winner's colour, then show the cell. */
	.px {
		position: absolute;
		inset: 0;
		border-radius: inherit;
		pointer-events: none;
		animation: px 700ms steps(1) var(--d) both;
	}
	@keyframes px {
		0% {
			background: var(--from);
			transform: scale(1);
		}
		15% {
			background: #fff;
			transform: scale(0.55);
		}
		35% {
			background: var(--to);
			transform: scale(1);
		}
		100% {
			background: var(--to);
			opacity: 0;
		}
	}
	.landed {
		position: absolute;
		width: min(32px, calc(200% / var(--w))); /* two cells at most: neighbours' emblems never pile up */
		z-index: 4;
		translate: -50% -50%;
		image-rendering: pixelated;
		pointer-events: none;
		filter: drop-shadow(0 2px 4px rgb(0 0 0 / 0.6));
		animation: landed 3s ease-out var(--d) both;
	}
	@keyframes landed {
		0% {
			opacity: 0;
			transform: scale(0.4);
		}
		12% {
			opacity: 1;
			transform: scale(1.15);
		}
		20%,
		80% {
			opacity: 1;
			transform: scale(1);
		}
		100% {
			opacity: 0;
		}
	}
	/* The news types out like a game dialogue, then the ▼ blinks (it closes the line). */
	.win.news {
		flex-direction: row;
		align-items: center;
		padding: 6px 6px 6px 14px;
		gap: 8px;
		margin: 10px 0 0;
		font-family: var(--font-pixel);
		font-size: 15px;
	}
	.typed {
		flex: 1;
		white-space: pre-wrap;
	}
	.typed span {
		animation: type 1ms linear calc(var(--d) + var(--i) * 50ms) both;
	}
	@keyframes type {
		from {
			opacity: 0;
		}
		to {
			opacity: 1;
		}
	}
	.news .cur {
		padding: 0 4px;
		border: 0;
		background: none;
		color: var(--accent-tint);
		font-size: 11px;
		animation: blink 0.6s steps(1) var(--d) infinite;
	}
	@keyframes blink {
		50% {
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.px {
			animation: fade-out 600ms ease-out both;
		}
		.landed {
			animation: fade 3s ease-out both;
		}
		.typed span,
		.news .cur {
			animation: none;
		}
	}
	@keyframes fade-out {
		0% {
			background: var(--from);
		}
		100% {
			background: var(--from);
			opacity: 0;
		}
	}
	@keyframes fade {
		0%,
		100% {
			opacity: 0;
		}
		15%,
		80% {
			opacity: 1;
		}
	}
	.map.pic {
		gap: 0;
		border-radius: 6px;
		overflow: hidden;
	}
	.pic .region {
		display: block;
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		image-rendering: pixelated;
		filter: saturate(0.4) brightness(0.5);
		pointer-events: none;
	}
	.pic .cell {
		border: 1px solid transparent;
		border-radius: 2px;
		background-clip: padding-box;
	}
	.pic .cell.none {
		background: none;
	}
	.pic .cell.nobody,
	.pic .cell.nobody.home-aqua,
	.pic .cell.nobody.home-magma {
		background: rgb(255 255 255 / 0.03);
		box-shadow: inset 0 0 0 1px rgb(255 255 255 / 0.1);
	}
	.pic .cell[data-side] {
		background: color-mix(in srgb, var(--accent) 78%, transparent);
		box-shadow: inset 0 0 0 1px var(--accent-tint);
	}
	.pic .cell.contested {
		background: repeating-linear-gradient(
			45deg,
			color-mix(in srgb, var(--magma) 75%, transparent) 0 3px,
			color-mix(in srgb, var(--aqua) 75%, transparent) 3px 6px
		);
		box-shadow: inset 0 0 0 1px var(--contested);
	}
	/* Subtle home-ground indicator (replaces distracting polka dots): thin corner accent bar. */
	.home-aqua,
	.home-magma {
		position: relative;
	}
	.home-aqua::after,
	.home-magma::after {
		content: '';
		position: absolute;
		top: 2px;
		left: 2px;
		width: 4px;
		height: 4px;
		border-radius: 50%;
		opacity: 0.7;
	}
	.home-aqua::after {
		background: var(--aqua-tint);
	}
	.home-magma::after {
		background: var(--magma-tint);
	}
	/* Turf weather: bottom-right, so the home-ground dot (top-left) stays clear. */
	.cell .wx {
		position: absolute;
		right: 6%;
		bottom: 0;
		font-size: 0.7rem;
		line-height: 1;
		color: var(--text);
		text-shadow: 0 0 2px var(--bg);
	}
	.legend .wx {
		font-style: normal;
	}
	/* The enemy's footprints: two small prints at the zone, fading over the window. */
	.foot {
		position: absolute;
		width: 12px;
		height: 12px;
		translate: -50% -50%;
		pointer-events: none;
	}
	.foot i {
		position: absolute;
		width: 4px;
		height: 7px;
		border-radius: 2px 2px 1px 1px;
		background: var(--c);
	}
	.foot i:first-child {
		left: 1px;
		top: 0;
	}
	.foot i:last-child {
		right: 1px;
		bottom: 0;
	}
	.foot[data-side='magma'] {
		--c: var(--magma);
	}
	.foot[data-side='aqua'] {
		--c: var(--aqua);
	}
	/* Weight pills: ×2 small, ×3 bigger, ×5 the biggest. */
	.pill {
		position: absolute;
		translate: -50% -50%;
		pointer-events: none;
		z-index: 1;
		font-size: 9px;
		box-shadow: 0 1px 3px rgb(0 0 0 / 0.5);
	}
	.pill.edge {
		translate: -100% -50%; /* Ever Grande's middle is the map's last column: keep the pill inside */
	}
	.pill.start {
		translate: 0 -50%; /* Rustboro's middle is the map's first column */
	}
	.pill.w3 {
		font-size: 11px;
		padding: 1px 7px;
	}
	.pill.w5 {
		font-size: 14px;
		padding: 2px 9px;
		font-weight: 700;
	}
	.champions ol {
		margin: 0;
		padding: 0;
		list-style: none;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.champions li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 6px 10px;
	}
	.town {
		position: absolute;
		display: flex;
		align-items: center;
		gap: 3px;
		translate: -2px -50%;
		pointer-events: none;
		z-index: 2;
	}
	.town i {
		width: 5px;
		height: 5px;
		flex: none;
		border-radius: 50%;
		background: #fff;
		box-shadow: 0 0 0 1.5px rgb(0 0 0 / 0.85);
	}
	.town .tag {
		display: inline-flex;
		align-items: center;
		gap: 3px;
		padding: 0;
		background: none;
		font-family: var(--font-label);
		font-size: 8.5px;
		font-weight: 700;
		letter-spacing: 0.03em;
		line-height: 1;
		white-space: nowrap;
		text-shadow:
			0 0 3px rgb(0 0 0 / 0.98),
			0 1px 2px rgb(0 0 0 / 0.98),
			0 0 6px rgb(0 0 0 / 0.85);
	}
	.town .nobody {
		color: #d6dce8;
	}
	.town .ink[data-side] {
		color: var(--accent-tint);
	}
	.town.flip {
		flex-direction: row-reverse;
		translate: 2px -50%;
	}
	.town.below {
		flex-direction: column;
		align-items: center;
		translate: -50% -2px;
	}
	/* Compact town weight pill so it doesn't cover neighboring cells. */
	.town .weight {
		font-size: 8px;
		line-height: 1.2;
		padding: 0 3px;
		border-radius: 3px;
		text-shadow: none;
		box-shadow: 0 1px 2px rgb(0 0 0 / 0.7);
	}
	.town .w3 {
		font-size: 8.5px;
		padding: 0 4px;
	}
	.town .w5 {
		font-size: 9px;
		padding: 0 4px;
		font-weight: 700;
	}

	/* Legend extras + place-names toggle */
	.pin-dot {
		width: 12px;
		height: 12px;
		border-radius: 50%;
		display: inline-block;
	}
	.pin-dot.you {
		background: #fff;
		box-shadow: 0 0 0 2px #facc15;
	}
	.pin-dot.mate {
		background: var(--accent);
		box-shadow: 0 0 0 2px var(--accent-tint);
	}
	.lbl-toggle {
		font: inherit;
		font-size: 0.78rem;
		font-weight: 600;
		padding: 2px 9px;
		border-radius: 999px;
		border: 1px solid var(--border-strong);
		background: var(--panel);
		color: var(--text-2);
		cursor: pointer;
	}
	.lbl-toggle:hover {
		border-color: var(--accent);
		color: var(--text);
	}

	/* You + teammates avatar pins on the Hoenn map */
	.map-pin {
		position: absolute;
		translate: -50% -50%;
		z-index: 4;
		width: 20px;
		height: 20px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		text-decoration: none;
		background: var(--panel);
		color: var(--text);
		font-size: 8px;
		font-weight: 700;
		box-shadow: 0 0 0 2px var(--accent), 0 2px 6px rgb(0 0 0 / 0.75);
		opacity: 0.82;
		transition: transform 120ms ease, opacity 120ms ease;
	}
	.map-pin.online {
		opacity: 1;
	}
	.map-pin.you {
		z-index: 5;
		width: 24px;
		height: 24px;
		opacity: 1;
		box-shadow: 0 0 0 2px #facc15, 0 0 0 4px rgb(250 204 21 / 0.3), 0 2px 8px rgb(0 0 0 / 0.85);
	}
	.map-pin:hover {
		transform: scale(1.22);
		z-index: 6;
		opacity: 1;
	}
	.pin-av {
		width: 100%;
		height: 100%;
		border-radius: 50%;
		overflow: hidden;
		display: grid;
		place-items: center;
	}
	.pin-live {
		position: absolute;
		right: -1px;
		bottom: -1px;
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--ok);
		box-shadow: 0 0 0 1.5px var(--bg);
	}
	.pin-more {
		position: absolute;
		top: -5px;
		right: -7px;
		padding: 0 3px;
		min-width: 13px;
		height: 13px;
		border-radius: 999px;
		background: var(--bg);
		border: 1px solid var(--border-strong);
		color: var(--text);
		font-size: 8px;
		font-weight: 700;
		line-height: 11px;
		text-align: center;
	}

	/* Team-on-the-map strip below the map */
	.team-strip {
		gap: 8px;
	}
	.mate-chips {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.mate-chip {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		padding: 4px 10px 4px 5px;
		border-radius: 999px;
		border: 1px solid var(--border);
		background: var(--sunk);
		text-decoration: none;
		font-size: 0.82rem;
	}
	.mate-chip.you {
		border-color: color-mix(in srgb, #facc15 55%, var(--border));
	}
	.mate-chip:hover {
		border-color: var(--accent);
	}
	.mate-av {
		position: relative;
		width: 24px;
		height: 24px;
		border-radius: 50%;
		background: var(--panel);
		color: var(--text);
		font-size: 10px;
		font-weight: 700;
		display: grid;
		place-items: center;
		flex: none;
	}
	.mate-live {
		position: absolute;
		right: -1px;
		bottom: -1px;
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--ok);
		box-shadow: 0 0 0 1.5px var(--sunk);
	}
	.mate-txt {
		display: flex;
		align-items: baseline;
		gap: 6px;
	}
	.mate-txt b {
		color: var(--text);
		font-weight: 600;
	}
	.here-mates {
		color: var(--accent-tint);
	}

	/* Right column: the one window, then plain text. */
	.col {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
		min-width: 0;
	}
	.win {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.win p {
		margin: 0;
	}
	.score {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
	}
	.score .num {
		font-size: 2rem;
	}
	.score .label {
		color: var(--muted);
	}
	.m {
		color: var(--magma-tint);
	}
	.a {
		color: var(--aqua-tint);
	}
	.small {
		font-size: 0.85rem;
		color: var(--muted);
	}
	.how {
		padding: 1.1rem 1.25rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	.how p,
	.how ul {
		margin: 0.5rem 0 0;
		font-size: 0.9rem;
		line-height: 1.5;
		color: var(--text-2);
	}
	.how ul {
		padding-left: 1.1rem;
	}
	details summary {
		cursor: pointer;
		min-height: 44px;
		display: flex;
		align-items: center;
		gap: 0.6rem;
		font-weight: 700;
	}
	@media (prefers-reduced-motion: reduce) {
		.cell {
			transition: none;
		}
		a.cell:hover {
			transform: none;
		}
	}
	@media (max-width: 1279px) {
		.town {
			display: none;
		}
	}
	@media (min-width: 1280px) {
		.pill.town-pill {
			display: none; /* in its town's label */
		}
	}
	@media (max-width: 1023px) {
		.body {
			display: flex;
			flex-direction: column;
			gap: 1.25rem;
		}
		.col {
			display: contents;
		}
		.war-summary {
			order: -1;
		}
		.cell {
			border-radius: 3px;
		}
		.map {
			gap: 1px;
		}
		/* Cells too small for outlines and the home-ground dot: over the picture, land and sea show
		   it anyway, and a side's cells read as one patch. */
		.pic .home-aqua::after,
		.pic .home-magma::after {
			display: none;
		}
		.pic .cell {
			border-width: 0;
			border-radius: 0;
		}
		.pic .cell[data-side],
		.pic .cell.nobody {
			box-shadow: none;
		}
	}
</style>
