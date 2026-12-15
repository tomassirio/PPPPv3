<script lang="ts">
	// /turf, the living map (turf-living-map spec): the map is the screen. Each zone fills with the
	// count's ink and keeps the last count's holder as its outline; a zone's sheet says what the count
	// will do there and what one more catch, trainer or ghost would change; the closest fights sit
	// beside it. Desktop: map left, sheet and fights right. Phones: the map full width, the sheet
	// under it like a bottom sheet, the fights as chips scrolling sideways.
	import * as brain from '#lib/api.ts';
	import TurfMap from '#lib/TurfMap.svelte';
	import Avatar from '#lib/Avatar.svelte';
	import { clock, closest, ink, mapShare, nightOf, oneMore, painted, pts, shareAtCount, status } from '#lib/turf.ts';
	import { ago } from '#lib/ground.ts';
	import { live } from '#lib/live.svelte.ts';

	let turf = $state<brain.Turf | null>(null);
	let rules = $state<brain.Rules | null>(null);
	let today = $state<brain.Today | null>(null);
	let week = $state<brain.YourWeek | null>(null);
	let mates = $state<brain.ScoreRow[]>([]);
	let seen = $state<Record<string, string>>({}); // the other side's footprints: zone → last seen
	let mePib = $state<number | null>(null);
	let error = $state('');
	let now = $state(Date.now());
	let picked = $state<string | null>(null);
	let days = $state<{ id: string; days: brain.ZoneDetail['days'] } | null>(null);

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
			if (side) brain.scoreboard(side, 'score').then((rows) => (mates = rows), () => {});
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
	const here = $derived(z ? mates.filter((r) => r.where.zone === z.name) : []);
	const name = (s: brain.Side) => (s === 'magma' ? 'Magma' : 'Aqua');
	const lead = (x: brain.Zone) => {
		const i = ink(x, band);
		return !i.gap ? 'Level' : `${name(i.magma > i.aqua ? 'magma' : 'aqua')} +${pts(i.gap)}`;
	};
	const paint = (x: brain.Zone) => {
		const p = painted(x);
		return p ? `Painted ${name(p)}` : x.holder ? 'Unpainted (contested)' : 'Unpainted (nobody holds it)';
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
		<header>
			<div class="title">
				<h1>Who owns Hoenn?</h1>
				<span class="when">{when}</span>
			</div>
			<div class="season">
				<div class="ends num"><span class="m">Magma {held.magma}%</span><span class="mid">{day1 ? 'Nobody holds a zone yet' : 'Held since the last count'}</span><span class="a">Aqua {held.aqua}%</span></div>
				<div class="track" role="img" aria-label="Map share held: Magma {held.magma}%, Aqua {held.aqua}%. If counted now: Magma {counted.magma}%, Aqua {counted.aqua}%.">
					<i class="fill m" style:width="{held.magma}%"></i><i class="fill a" style:width="{held.aqua}%"></i>
					<i class="ghost m" style:width="{counted.magma}%"></i><i class="ghost a" style:width="{counted.aqua}%"></i>
					<i class="half"></i>
				</div>
				<div class="ends small"><span>If counted now: Magma {counted.magma}%</span><span>Aqua {counted.aqua}%</span></div>
			</div>
			<div class="count">
				<span class="label">Count in</span>
				<span class="clock num">{clock(turf.nextTick, now)}</span>
				{#if rules}<span class="small">{rules.tick} {tz} · zones change hands then</span>{/if}
			</div>
		</header>

		<div class="body">
			<div class="left">
				<p class="hint">
					{#if day1}Night 1: nobody holds a zone until the count. The ink is tonight’s points, so you can already see who would take what.
					{:else}Ink is where the count is heading. The outline is who held it at the last count. Where they disagree, the zone flips at {rules?.tick ?? 'the count'}.{/if}
				</p>
				<div class="frame">
					<TurfMap {zones} selected={selId} onpick={pick} {band} {mates} me={myId} />
				</div>
				<ul class="legend" aria-label="Map key">
					<li><i class="sw m"></i>Magma ink</li>
					<li><i class="sw a"></i>Aqua ink</li>
					<li><i class="sw out"></i>Outline: who holds it</li>
					<li><i class="sw dash"></i>Contested</li>
					<li><b class="bang">!</b>Flips at the count</li>
					<li><i class="sw dots"></i>No points yet</li>
					{#if mySide}<li><i class="you-dot" data-side={mySide}></i>You</li>{/if}
				</ul>
				<details class="all">
					<summary>All zones as a list</summary>
					<ul>
						{#each zones.toSorted((a, b) => a.name.localeCompare(b.name, 'en', { numeric: true })) as x (x.id)}
							{@const i = ink(x, band)}
							<li>
								<button type="button" aria-pressed={x.id === selId} onclick={() => pick(x.id)}>
									<b>{x.name}</b>
									<span>{x.holder ? `${name(x.holder)} holds` : 'Nobody holds'} · {i.share === null ? 'no points' : lead(x)}{i.flips ? ' · flips at the count' : ''}</span>
								</button>
							</li>
						{/each}
					</ul>
				</details>
			</div>

			<div class="right">
				{#if z && zi}
					<section id="sheet" class="win sheet" aria-labelledby="zone-name" aria-live="polite">
						<span class="grab" aria-hidden="true"></span>
						<div class="zh">
							<h2 id="zone-name">{z.name}</h2>
							<span class="w" class:jackpot={z.jackpot}>×{z.weight}</span>
							<span class="held">{z.sea ? 'Sea' : 'Land'} · {z.holder ? `${name(z.holder)} has held it ${z.nights ?? 0} night${z.nights === 1 ? '' : 's'}` : 'Nobody holds it yet'}</span>
						</div>
						<div class="split num"><span class="m">Magma {pts(zi.magma)}</span><span class="a">Aqua {pts(zi.aqua)}</span></div>
						<div class="zbar" role="img" aria-label="At the count Magma {pts(zi.magma)} points, Aqua {pts(zi.aqua)} points">
							{#if zi.share !== null}<i class="fill m" style:width="{zi.share * 100}%"></i><i class="fill a" style:width="{(1 - zi.share) * 100}%"></i>{/if}
							<i class="band" style:left="{band[0] * 100}%" style:width="{(band[1] - band[0]) * 100}%"></i>
							<i class="half"></i>
						</div>
						{#if z.jackpot}<p class="jp">Jackpot zone: worth ×10 of the map share this season{z.baseWeight ? ` (×${z.baseWeight} other seasons)` : ''}.</p>{/if}
						<p class="status">{status(z, mySide, band)}</p>
						{#if acts.length}
							<div class="acts">
								{#each acts as a (a.key)}
									<div class="act" class:good={a.verdict === 'takes' || a.verdict === 'saves'} data-side={a.verdict === 'takes' || a.verdict === 'saves' ? mySide : undefined}>
										<span>One {a.name}</span>
										<b class="num">+{pts(a.add)}</b>
										<span>{name(mySide!)} {a.after}% · {a.note}{a.swing ? ` · +${a.swing}% of the map` : ''}</span>
									</div>
								{/each}
							</div>
						{/if}
						<div class="facts">
							<span title="A held zone is tinted in every Pib's game: red for Magma, blue for Aqua">In every game: <b>{paint(z)}</b></span>
							{#if days?.id === z.id && days.days.length}
								<span class="hist" role="img" aria-label="Magma's share at the last {days.days.length} counts, then tonight's">
									{#each days.days as d (d.tick)}<i class:m={d.share >= 0.5} style:height="{Math.max(2, Math.round(d.share * 20))}px"></i>{/each}<i class="now" class:m={(zi.share ?? 0) >= 0.5} style:height="{Math.max(2, Math.round((zi.share ?? 0) * 20))}px"></i>
								</span>
							{/if}
						</div>
						{#if here.length || (enemy && seen[z.id])}
							<div class="here">
								{#each here as p (p.pib)}
									<a href="/trainer/{p.pib}"><span class="av" class:you={p.pib === myId} data-side={p.side}><Avatar name={p.name} picture={p.picture} /></span><b>{p.pib === myId ? 'You' : p.name}</b><span class="muted">{p.where.online ? 'here now' : `here ${ago(p.where.at, now)}`}</span></a>
								{/each}
								{#if enemy && seen[z.id]}<p class="muted">{name(enemy)} was seen here {ago(seen[z.id], now)}.</p>{/if}
							</div>
						{/if}
						<a class="more" href="/turf/{z.id}">History, top Pibs and live log →</a>
					</section>
				{/if}

				{#if fights.length}
					<section class="fights" aria-labelledby="fights">
						<h2 id="fights">Closest fights tonight</h2>
						<div class="flist">
							{#each fights as f (f.id)}
								{@const i = ink(f, band)}
								<button type="button" class="fight" class:flips={i.flips} aria-pressed={f.id === selId} onclick={() => pick(f.id)}>
									<span class="fn"><b>{f.name}</b><small><span class:jackpot={f.jackpot}>×{f.weight}</span> · {f.holder ? `${name(f.holder)} holds` : 'Unheld'}</small></span>
									<span class="fbar" aria-hidden="true"><i class="fill m" style:width="{(i.share ?? 0) * 100}%"></i><i class="fill a" style:width="{(1 - (i.share ?? 0)) * 100}%"></i><i class="half"></i></span>
									<span class="fl num">{lead(f)}</span>
									{#if i.flips}<b class="bang" aria-label="flips at the count">!</b>{/if}
								</button>
							{/each}
						</div>
					</section>
				{:else}
					<p class="small quiet">No fights yet tonight: the first catch anywhere starts one.</p>
				{/if}
			</div>
		</div>

		<footer class="foot">
			<section class="week" aria-label="Your week">
				{#if week}
					<b class="num ink" data-side={mySide ?? undefined}>+{week.added}</b>
					<span>turf points from you this week{#if week.tipped.length && mySide}; you tipped {week.tipped.length > 3 ? `${week.tipped.length} zones` : list(week.tipped)} to {name(mySide)}{/if}.</span>
				{:else}
					<span class="muted">Your week shows once you have a run.</span>
				{/if}
			</section>
			{#if turf.champions.length}
				<p class="champs">
					Past seasons:
					{#each turf.champions.slice(0, 4) as c, n (c.n)}{n ? ', ' : ' '}<span class="ink" data-side={c.winner || undefined}>{c.n}: {c.winner ? name(c.winner) : 'draw'}</span>{/each}
				</p>
			{/if}
			<a class="how" href="/turf/rules">How turf is won →</a>
		</footer>
	{/if}
</main>

<style>
	header {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 2rem;
		margin-bottom: 1.25rem;
	}
	h1 {
		margin: 0;
		font-size: 1.6rem;
	}
	.title {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.when,
	.small,
	.hint {
		font-size: 0.85rem;
		color: var(--muted);
	}
	.season {
		display: flex;
		flex-direction: column;
		gap: 6px;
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
	/* Bars: Magma hatched from the left, Aqua lined from the right (the map's ink), not colour alone. */
	.track,
	.zbar,
	.fbar {
		position: relative;
		display: block;
		overflow: hidden;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.track {
		height: 16px;
		border-radius: 8px;
	}
	.fill {
		position: absolute;
		top: 0;
		bottom: 0;
	}
	.fill.m {
		left: 0;
		background: repeating-linear-gradient(45deg, var(--magma) 0 5px, var(--magma-shade) 5px 7px);
	}
	.fill.a {
		right: 0;
		background: repeating-linear-gradient(0deg, var(--aqua) 0 4px, var(--aqua-shade) 4px 6px);
	}
	.ghost {
		position: absolute;
		top: 0;
		bottom: 0;
		box-sizing: border-box;
		border: 2px dashed;
		border-radius: 8px;
	}
	.ghost.m {
		left: 0;
		border-color: var(--magma-tint);
		background: color-mix(in srgb, var(--magma) 18%, transparent);
	}
	.ghost.a {
		right: 0;
		border-color: var(--aqua-tint);
		background: color-mix(in srgb, var(--aqua) 18%, transparent);
	}
	.half {
		position: absolute;
		left: 50%;
		top: -2px;
		bottom: -2px;
		width: 2px;
		background: var(--text);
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
	.hint {
		margin: 0;
		line-height: 1.45;
		color: var(--text-2);
	}
	.frame {
		padding: 4px;
		border-radius: 12px;
		border: 3px solid var(--border-strong);
		background: var(--sunk);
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
		background: repeating-linear-gradient(45deg, var(--magma) 0 4px, var(--magma-shade) 4px 6px);
	}
	.sw.a {
		background: repeating-linear-gradient(0deg, var(--aqua) 0 3px, var(--aqua-shade) 3px 5px);
	}
	.sw.out {
		border: 2px solid var(--magma-tint);
	}
	.sw.dash {
		border: 2px dashed var(--contested);
	}
	.sw.dots {
		background: radial-gradient(circle, rgb(255 255 255 / 0.4) 1px, transparent 1.5px) 0 0 / 5px 5px, var(--nobody);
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
	.grab {
		display: none;
	}
	.zh {
		display: flex;
		align-items: baseline;
		flex-wrap: wrap;
		gap: 4px 10px;
	}
	.zh h2 {
		margin: 0;
		font-size: 1.35rem;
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
		font-size: 0.82rem;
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
	.held {
		margin-left: auto;
		font-size: 0.8rem;
		color: var(--muted);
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
	.act {
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 8px;
		border-radius: 8px;
		background: var(--sunk);
		border: 1px solid var(--border);
		font-size: 0.72rem;
		color: var(--text-2);
	}
	.act b {
		font-size: 1.2rem;
		color: var(--text);
	}
	.act.good {
		border-color: var(--accent);
		background: color-mix(in srgb, var(--accent) 16%, var(--sunk));
	}
	.facts {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 8px 16px;
		font-size: 0.8rem;
		color: var(--text-2);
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
		border-radius: 2px;
		background: repeating-linear-gradient(0deg, var(--aqua) 0 3px, var(--aqua-shade) 3px 5px);
	}
	.hist i.m {
		background: repeating-linear-gradient(45deg, var(--magma) 0 3px, var(--magma-shade) 3px 5px);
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
		gap: 0.75rem 2rem;
		margin-top: 1.25rem;
		padding-top: 1rem;
		border-top: 1px solid var(--rule);
		font-size: 0.88rem;
	}
	.week {
		display: flex;
		align-items: center;
		gap: 10px;
		flex-wrap: wrap;
	}
	.week .num {
		font-size: 1.3rem;
	}
	.champs {
		margin: 0;
		color: var(--muted);
	}
	.how {
		margin-left: auto;
		font-weight: 700;
	}
	@media (max-width: 1100px) {
		header {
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
			height: 12px;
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
		.hint {
			order: 2;
			font-size: 0.78rem;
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
		.grab {
			display: block;
			align-self: center;
			width: 40px;
			height: 4px;
			border-radius: 2px;
			background: var(--border-strong);
		}
		.held {
			margin-left: 0;
			width: 100%;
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
			flex-direction: column;
			align-items: flex-start;
			gap: 0;
			padding: 6px 12px;
			border-radius: 10px;
		}
		.fight.flips {
			border-color: var(--contested);
		}
		.fight .fbar,
		.fight .fn small {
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
			position: absolute;
			display: none;
		}
		.foot {
			flex-direction: column;
			align-items: flex-start;
		}
		.how {
			margin-left: 0;
		}
	}
</style>
