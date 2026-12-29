<script lang="ts">
	// /turf, the living map (turf-living-map and turf-screens specs): the map takes the screen. On top
	// one bar: the map share at tonight's count, with what is held now marked on it. Beside the map the
	// picked zone's card and one list (closest fights, flipping, unheld, all). Desktop: one
	// screen, only the list scrolls. Phones: map, list, and the card as a sheet that a tap brings up.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import MapKey from '#lib/MapKey.svelte';
	import RulesButton from '#lib/RulesButton.svelte';
	import TurfLesson from '#lib/TurfLesson.svelte';
	import TurfMap from '#lib/TurfMap.svelte';
	import WarBar from '#lib/WarBar.svelte';
	import WarInk from '#lib/WarInk.svelte';
	import WarNum from '#lib/WarNum.svelte';
	import { war } from '#lib/war.svelte.ts';
	import ZoneActs from '#lib/ZoneActs.svelte';
	import Avatar from '#lib/Avatar.svelte';
	import CountRing from '#lib/CountRing.svelte';
	import FlipBanner from '#lib/FlipBanner.svelte';
	import { atCount, canSeeEnemies, clock, closest, ink, mapShare, nightOf, oneMore, painted, pts, shareAtCount } from '#lib/turf.ts';
	import { ago } from '#lib/ground.ts';
	import { live } from '#lib/live.svelte.ts';

	let turf = $state<brain.Turf | null>(null);
	let rules = $state<brain.Rules | null>(null);
	let week = $state<brain.YourWeek | null>(null);
	let mates = $state<brain.ScoreRow[]>([]);
	let foes = $state<brain.ScoreRow[]>([]);
	let seen = $state<Record<string, string>>({}); // the other side's footprints: zone → last seen
	let mePib = $state<number | null>(null);
	let error = $state('');
	let now = $state(Date.now());
	let picked = $state<string | null>(null);
	type List = 'closest' | 'flipping' | 'unheld' | 'all';
	let tab = $state<List>('closest');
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
	const byName = (a: brain.Zone, b: brain.Zone) => a.name.localeCompare(b.name, 'en', { numeric: true });
	const lists = $derived<Record<List, brain.Zone[]>>({
		closest: closest(zones, 12, band),
		flipping: zones.filter((x) => ink(x, band).flips).toSorted(byName),
		unheld: zones.filter((x) => !x.holder).toSorted(byName),
		all: zones.toSorted(byName)
	});
	const tabs: { id: List; name: string; none: string }[] = [
		{ id: 'closest', name: 'Closest', none: 'No fights yet tonight. The first catch starts one.' },
		{ id: 'flipping', name: 'Flipping', none: 'No zone changes hands at the next count.' },
		{ id: 'unheld', name: 'Unheld', none: 'Every zone is held.' },
		{ id: 'all', name: 'All', none: '' }
	];
	const selId = $derived(picked ?? lists.closest[0]?.id ?? zones[0]?.id ?? null);
	const z = $derived(zones.find((x) => x.id === selId) ?? null);
	const zi = $derived(z ? ink(z, band) : null);
	const v = $derived(z ? atCount(z) : null);
	const held = $derived(turf ? mapShare(turf.share) : { magma: 0, aqua: 0 });
	const counted = $derived(shareAtCount(zones, rules?.mapWeight ?? 82));
	// The main war bar again, so its numbers: with its moments, and Admin's War preview.
	const shown = $derived(war.pct ?? counted);
	const night = $derived(turf && rules?.seasons ? nightOf(turf.season, turf.nextTick, rules.seasonTicks) : '');
	const weekNo = $derived(turf ? turf.weeks.magma + turf.weeks.aqua + turf.weeks.draw + 1 : 0);
	const tz = $derived(rules ? rules.tz.split('/').at(-1)!.replaceAll('_', ' ') : '');
	const acts = $derived(z && rules && mySide ? oneMore(z, rules, mySide) : []);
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
	// What the count would change against what is held now, in map share.
	const change = $derived.by(() => {
		const d = (['magma', 'aqua'] as const).map((s) => [s, shown[s] - held[s]] as const).filter(([, n]) => n);
		return d.length ? d.map(([s, n]) => `${name(s)} ${n > 0 ? '+' : '−'}${Math.abs(n)}%`).join(', ') : 'no change';
	});
	const look = (x: brain.Zone) => {
		const p = painted(x);
		return p ? `${p === 'magma' ? 'Red' : 'Blue'} in everyone's game` : 'Looks normal in the game';
	};
	const list = (ids: string[]) => new Intl.ListFormat('en', { type: 'conjunction' }).format(ids.map((id) => zones.find((x) => x.id === id)?.name ?? id));

	// The selected zone's last nights (its zone page's days), for the little history bars.
	$effect(() => {
		const id = selId;
		if (!id || days?.id === id) return;
		brain.zone(id).then((d) => (days = { id, days: d.days.slice(-6) }), () => {});
	});
	const pick = (id: string) => (picked = id);
	/** From the list, below the map on a phone: back up to the zone it picked. */
	function pickRow(id: string) {
		pick(id);
		if (matchMedia('(max-width: 767px) and (min-height: 501px)').matches) mapcol?.scrollIntoView({ block: 'nearest' });
	}
	let mapcol: HTMLElement | undefined = $state();
</script>

<svelte:head><title>Turf · PPPPv3</title></svelte:head>

<svelte:window onkeydown={(e) => e.key === 'Escape' && (picked = null)} />

<main class="turf">
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	{#if turf}
		<RulesButton onclick={() => goto('?rules', { reset: false })} />
		{#if rules && page.url.searchParams.has('rules')}
			<TurfLesson r={rules} {zones} side={mySide} other="Calculator" onother={() => goto('/turf/rules')} onclose={() => page.url.searchParams.has('rules') && goto('/turf', { replaceState: true, reset: false })} />
		{/if}
		<header class="win poster-head" data-kind={war.moment?.kind} data-mine={war.moment?.side}>
			<div class="title">
				{#if turf.season}<b class="season">Season {turf.season.n}{#if night}<i>{night}</i>{/if}</b>{:else}<span class="muted">Week {weekNo}</span>{/if}
				<h1 class="poster-title">Hoenn</h1>
			</div>
			<div class="score">
				<div class="ends">
					<b class="ink num" data-side="magma"><span class="emb" data-side="magma" aria-hidden="true"></span>Magma <WarNum side="magma" value={shown.magma} /></b>
					<span class="mid muted">Tonight's count: <b>{change}</b></span>
					<b class="ink num" data-side="aqua"><WarNum side="aqua" value={shown.aqua} /> Aqua<span class="emb" data-side="aqua" aria-hidden="true"></span></b>
				</div>
				<div class="bar" role="img" aria-label="Map share at tonight's count: Magma {shown.magma}%, Aqua {shown.aqua}%. Held now: Magma {held.magma}%, Aqua {held.aqua}%.">
					<span class="war"><WarInk edge={7} cell={3} /></span>
					{#if shown.magma !== held.magma}<i class="now" data-side="magma" style:left="{held.magma}%" title="Magma holds {held.magma}% now"></i>{/if}
					{#if shown.aqua !== held.aqua}<i class="now" data-side="aqua" style:left="{100 - held.aqua}%" title="Aqua holds {held.aqua}% now"></i>{/if}
				</div>
			</div>
			<div class="clock">
				<CountRing tick={turf.nextTick} {now} size={42} />
				<p><b class="num">{clock(turf.nextTick, now)}</b><span class="muted">{rules ? `to the count, ${rules.tick} ${tz}` : 'to the count'}</span></p>
			</div>
			{#if week || turf.champions.length}
				<dl class="past">
					{#if week}
						<div title={week.tipped.length ? `You tipped ${list(week.tipped)}` : undefined}><dt>Your week</dt><dd class="num ink" data-side={mySide ?? undefined}>+{week.added}</dd></div>
					{/if}
					{#if turf.champions.length}
						<div><dt>Past</dt><dd>{#each turf.champions.slice(0, 3) as c, n (c.n)}{n ? ' · ' : ''}<span class="ink" data-side={c.winner || undefined}>S{c.n} {c.winner ? name(c.winner) : 'Draw'}</span>{/each}</dd></div>
					{/if}
				</dl>
			{/if}
		</header>

		<div class="body">
			<section class="mapcol" aria-label="Map" bind:this={mapcol}>
				<div class="frame">
					<div class="framed edge fit"><TurfMap {zones} selected={selId} onpick={pick} {band} {mates} enemies={visibleFoes} me={myId} /></div>
				</div>
				<div class="under">
					<ul class="legend" aria-label="Map key">
						<li><MapKey mark="magma" />Magma holds it</li>
						<li><MapKey mark="aqua" />Aqua holds it</li>
						<li><MapKey mark="rival" />Rival's share tonight</li>
						<li><MapKey mark="close" />Too close to call</li>
						<li><MapKey mark="flips" />Changes hands tonight</li>
						<li><MapKey mark="nobody" />Nobody holds it</li>
						<li><b class="weight">×3</b>Counts as 3 zones</li>
						{#if mySide}<li><i class="you-dot" data-side={mySide}></i>You</li>{/if}
					</ul>
				</div>
			</section>

			<aside>
				{#if z && zi && v}
					<section class="framed sheet paper" class:flips={zi.flips} aria-labelledby="zone-name" aria-live="polite" data-side={z.holder ?? undefined}>
						<div class="zh">
							{#if z.holder}<span class="emb" data-side={z.holder} aria-hidden="true"></span>{/if}
							<div>
								<h2 id="zone-name">{z.name}</h2>
								<p>
									{#if z.holder}<b class="ink" data-side={z.holder}>{name(z.holder)} holds</b>{#if z.nights}<span class="muted">for {z.nights} {z.nights === 1 ? 'night' : 'nights'}</span>{/if}
									{:else}<b class="muted">Nobody holds it</b>{/if}
								</p>
							</div>
							{#if z.weight > 1 || z.jackpot}<span class="weight" class:jackpot={z.jackpot} title={z.jackpot ? `×${z.weight} this season${z.baseWeight ? `, normally ×${z.baseWeight}` : ''}` : undefined}>Counts ×{z.weight}</span>{/if}
						</div>
						{#if zi.flips && z.holder}<FlipBanner from={z.holder} to={zi.next} />{/if}
						<div class="zbar">
							<div class="ends num"><b class="ink" data-side="magma">Magma {pts(zi.magma)}</b><b class="ink" data-side="aqua">{pts(zi.aqua)} Aqua</b></div>
							<div role="img" aria-label="At the count Magma {pts(zi.magma)} points, Aqua {pts(zi.aqua)} points">
								<WarBar magma={zi.share === null ? 0 : zi.share * 100} aqua={zi.share === null ? 0 : (1 - zi.share) * 100} splash={{ sides: [], n: 0 }} />
							</div>
						</div>
						<p class="verdict">
							<b class="ink" data-side={v.side ?? undefined}>{v.short}</b><span class="muted">{v.rest}</span>
							{#if zi.contested}<span class="chip">Contested</span>{/if}
						</p>
						{#if acts.length}
							<ZoneActs {acts} side={mySide} />
						{/if}
						{#if here.length || foesHere.length || (enemy && seen[z.id])}
							<div class="here">
								{#each [...here, ...foesHere] as p (p.pib)}
									<a href="/trainer/{p.pib}"><span class="av" class:you={p.pib === myId} data-side={p.side}><Avatar name={p.name} picture={p.picture} /></span><b class="ink" data-side={p.side}>{p.pib === myId ? 'You' : p.name}</b><span class="muted">{p.where.online ? 'now' : ago(p.where.at, now)}</span></a>
								{/each}
								{#if enemy && seen[z.id] && !foesHere.length}<p class="muted">{name(enemy)} spotted {ago(seen[z.id], now)}</p>{/if}
							</div>
						{/if}
						<div class="facts">
							{#if days?.id === z.id && days.days.length}
								<span class="hist" role="img" aria-label="Who led at the last {days.days.length} counts, then tonight" title="The last {days.days.length} counts, then tonight">
									{#each days.days as d (d.tick)}<i data-side={d.share >= 0.5 ? 'magma' : 'aqua'}></i>{/each}<i class="tonight" data-side={zi.share === null ? undefined : zi.share >= 0.5 ? 'magma' : 'aqua'}></i>
								</span>
							{/if}
							<span class="muted">{look(z)}</span>
							<a href="/turf/{z.id}">Details</a>
						</div>
					</section>
				{/if}

				<section class="framed panel list" aria-label="Zones">
					<div class="seg" role="group" aria-label="Show zones">
						{#each tabs as t (t.id)}
							<button type="button" aria-pressed={tab === t.id} onclick={() => (tab = t.id)}>{t.name}{#if t.id !== 'closest' && t.id !== 'all' && lists[t.id].length}<span class="num"> {lists[t.id].length}</span>{/if}</button>
						{/each}
					</div>
					<ul>
						{#each lists[tab] as f (f.id)}
							{@const i = ink(f, band)}
							<li>
								<button type="button" class:flips={i.flips} aria-pressed={f.id === selId} onclick={() => pickRow(f.id)}>
									<span class="dot" data-side={f.holder ?? undefined} title={f.holder ? `${name(f.holder)} holds it` : 'Nobody holds it'}></span>
									<b class="fn">{f.name}</b>
									{#if f.weight > 1 || f.jackpot}<span class="weight" class:jackpot={f.jackpot}>×{f.weight}</span>{/if}
									<span class="fbar" aria-hidden="true">{#if i.share !== null}<i data-side="magma" style:width="{i.share * 100}%"></i><i data-side="aqua" style:width="{(1 - i.share) * 100}%"></i>{/if}</span>
									<span class="fl num ink" data-side={i.gap ? (i.magma > i.aqua ? 'magma' : 'aqua') : undefined}>{i.share === null ? 'No points' : lead(f)}</span>
									{#if i.flips}<b class="bang" aria-label="flips at the count">!</b>{/if}
								</button>
							</li>
						{:else}
							<li class="none muted">{tabs.find((t) => t.id === tab)?.none}</li>
						{/each}
					</ul>
				</section>
			</aside>
		</div>
	{:else if !error}
		<p class="muted" role="status">Loading the turf map…</p>
	{/if}
</main>

<style>
	.turf {
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
		max-width: 1840px;
		padding: 1rem 1.25rem 1.1rem;
	}
	p,
	dl,
	dd {
		margin: 0;
	}
	header {
		position: relative;
		flex: none;
		overflow: hidden;
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto auto;
		align-items: center;
		gap: 1.75rem;
		padding: 0.76rem 9rem 0.7rem 1.25rem; /* RulesButton's corner */
		border-color: color-mix(in srgb, var(--contested) 24%, var(--border-strong));
		background:
			radial-gradient(ellipse 52% 155% at 0% 50%, color-mix(in srgb, var(--magma) 20%, transparent), transparent 68%),
			radial-gradient(ellipse 52% 155% at 100% 50%, color-mix(in srgb, var(--aqua) 20%, transparent), transparent 68%),
			repeating-linear-gradient(-45deg, rgb(255 255 255 / 0.014) 0 1px, transparent 1px 14px),
			var(--panel);
	}
	header::before {
		content: '';
		position: absolute;
		inset: 0 0 auto 0;
		height: 2.5px;
		background: linear-gradient(90deg, var(--magma) 0%, var(--contested) 50%, var(--aqua) 100%);
		pointer-events: none;
	}
	header > * {
		position: relative;
		z-index: 1;
	}
	/* A war moment on the header: your colour washes over it, or the light goes out. */
	.win::after {
		content: '';
		position: absolute;
		inset: 0;
		opacity: 0;
		pointer-events: none;
	}
	.win[data-kind='gain']::after {
		background: radial-gradient(ellipse 60% 160% at 50% 50%, color-mix(in srgb, var(--mine) 55%, transparent), transparent 75%);
		animation: win-wash 1.4s ease-out 180ms both;
	}
	.win[data-kind='loss']::after {
		background: rgb(4 6 10 / 0.6);
		animation: win-wash 2.6s ease-in-out both;
	}
	.win[data-mine='magma'] {
		--mine: var(--magma);
	}
	.win[data-mine='aqua'] {
		--mine: var(--aqua);
	}
	@keyframes win-wash {
		0%,
		100% {
			opacity: 0;
		}
		20%,
		45% {
			opacity: 1;
		}
	}
	:global(:root[data-frame]) header {
		padding-bottom: 1rem; /* the war bar clear of the frame */
	}
	.title {
		display: grid;
		font-size: 0.82rem;
	}
	/* The season on its own slab over the title. */
	.season {
		justify-self: start;
		position: relative;
		z-index: 1;
		display: inline-flex;
		align-items: baseline;
		gap: 8px;
		margin-bottom: 4px;
		padding: 3px 14px 5px 11px;
		rotate: -3deg;
		background: var(--cream);
		color: var(--black);
		clip-path: polygon(0 3px, 100% 0, 98% 100%, 1.5% calc(100% - 2px));
		font: 400 1.05rem/1.2 var(--poster);
		letter-spacing: -0.02em;
		white-space: nowrap;
	}
	.season i {
		font: 800 0.72rem/1.2 var(--font-body);
		letter-spacing: 0;
	}
	h1 {
		font-size: 1.4rem;
		line-height: 1.2;
	}
	.ends {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		font-size: 0.95rem;
	}
	.ends b {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		white-space: nowrap;
	}
	.ends .emb {
		--s: 20px;
	}
	.mid {
		font-size: 0.85rem;
	}
	.mid b {
		color: var(--text);
	}
	.bar {
		--war-h: 26px;
		position: relative;
		height: var(--war-h); /* app.css's .bar is 8px */
		margin-top: 6px;
	}
	.bar .war {
		position: relative;
		display: block;
		height: var(--war-h);
		border-radius: 8px;
		box-shadow: 0 0 0 1px var(--border-strong);
	}
	/* The change leaps along the row, towards the middle. */
	.ends :global(.wn) {
		--fx: 58px;
		--fy: 0px;
	}
	.ends :global(.wn[data-side='aqua']) {
		--fx: -58px;
	}
	/* What the side holds now, where the count would move it. */
	.now {
		position: absolute;
		top: -4px;
		bottom: -4px;
		width: 3px;
		translate: -50% 0;
		border-radius: 2px;
		background: var(--accent-tint);
		box-shadow: 0 0 0 1.5px var(--bg);
	}
	.clock {
		display: flex;
		align-items: center;
		gap: 0.7rem;
	}
	.clock p {
		display: grid;
		font-size: 0.78rem;
		white-space: nowrap;
	}
	.clock b {
		font-size: 1.5rem;
		line-height: 1.15;
	}
	.past {
		display: grid;
		gap: 2px;
		padding-left: 1.5rem;
		border-left: 1px solid var(--rule);
		font-size: 0.82rem;
	}
	.past div {
		display: flex;
		gap: 0.6rem;
	}
	.past dt {
		min-width: 4.4rem;
		color: var(--muted);
	}
	.past dd {
		font-weight: 700;
		white-space: nowrap;
	}

	.body {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 25rem;
		gap: 0.85rem;
		align-items: start;
	}
	.mapcol {
		display: flex;
		flex-direction: column;
		gap: 0.6rem;
		min-width: 0;
	}
	.under {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
	}
	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: 0.3rem 1.1rem;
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
		width: 9px;
		height: 9px;
		margin: 0 3px;
		border-radius: 50%;
		background: var(--accent);
		box-shadow:
			0 0 0 2px #fff8ee,
			0 0 0 3.5px #14090f;
	}

	aside {
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
		min-width: 0;
		min-height: 0;
	}
	.sheet {
		display: flex;
		flex-direction: column;
		gap: 0.8rem;
		padding: 1rem 1.15rem;
	}
	.sheet {
		border-radius: 14px;
		border: 1px solid var(--border);
		background: linear-gradient(color-mix(in srgb, var(--accent) 24%, var(--panel)), var(--panel) 7rem);
	}
	.sheet:not([data-side]) {
		background: var(--panel);
	}
	.zh {
		display: flex;
		align-items: center;
		gap: 0.7rem;
	}
	.zh .emb {
		--s: 44px;
	}
	.zh > div {
		flex: 1;
		min-width: 0;
	}
	.zh h2 {
		font-size: 1.35rem;
		line-height: 1.2;
	}
	.zh p {
		display: flex;
		gap: 0.4rem;
		font-size: 0.88rem;
	}
	.zh .weight {
		font-family: inherit;
		font-size: 0.75rem;
		font-weight: 700;
		padding: 3px 9px;
	}
	.zbar {
		--war-h: 14px;
		display: grid;
		gap: 5px;
	}
	.verdict {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0 0.5rem;
		font-size: 0.88rem;
	}
	.verdict b {
		font-size: 1.1rem;
	}
	.chip {
		margin-left: auto;
		padding: 1px 9px;
		border-radius: 999px;
		border: 1px dashed var(--contested);
		color: var(--contested);
		font-size: 0.75rem;
		font-weight: 700;
	}
	.here {
		display: flex;
		flex-wrap: wrap;
		gap: 6px 14px;
		font-size: 0.82rem;
	}
	.here a {
		display: inline-flex;
		align-items: center;
		gap: 6px;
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
		box-shadow: 0 0 0 2px var(--gold);
	}
	.facts {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		font-size: 0.82rem;
	}
	.facts a {
		margin-left: auto;
		display: inline-flex;
		align-items: center;
		min-height: 36px;
		padding: 0 0.85rem;
		background: var(--accent);
		color: var(--black);
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
		font-weight: 800;
		text-decoration: none;
	}
	@media (pointer: coarse), (max-width: 767px) {
		.facts a {
			min-height: 44px;
			padding: 0 1rem;
		}
	}
	/* Who led at each of the last counts, tonight's ringed. */
	.hist {
		display: inline-flex;
		gap: 3px;
	}
	.hist i {
		width: 10px;
		height: 10px;
		border-radius: 3px;
		background: var(--nobody);
	}
	.hist i[data-side] {
		background: var(--accent);
	}
	.hist .tonight {
		box-shadow: 0 0 0 1.5px var(--text);
		margin-left: 3px;
	}

	.panel {
		padding: 0.75rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	.list {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		min-height: 0;
	}
	.list .seg {
		flex: none;
	}
	.list .seg button {
		flex: 1 0 auto;
		padding: 0 0.6rem;
	}
	.list .seg .num {
		color: var(--contested);
	}
	.list ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.list li button {
		width: 100%;
		min-height: 40px;
		padding: 0 0.5rem;
		display: flex;
		align-items: center;
		gap: 8px;
		border: 0;
		border-radius: 8px;
		background: none;
		color: var(--text);
		font-size: 0.85rem;
		text-align: left;
	}
	.list li button:hover {
		background: color-mix(in srgb, var(--raised) 60%, transparent);
	}
	.list li button[aria-pressed='true'] {
		background: color-mix(in srgb, var(--raised) 90%, var(--accent-soft));
		box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--border-strong) 80%, var(--text));
	}
	/* A zone that flips tonight, in the list and as the panel. */
	.list li button.flips {
		background: linear-gradient(90deg, rgb(255 210 74 / 0.26), rgb(255 210 74 / 0.06));
		box-shadow: inset 3px 0 0 #ffd24a;
	}
	.list li button.flips[aria-pressed='true'] {
		box-shadow:
			inset 3px 0 0 #ffd24a,
			inset 0 0 0 1px #ffd24a;
	}
	.turf .sheet.flips {
		box-shadow:
			inset 0 0 0 3px #ffd24a,
			0 0 26px rgb(255 210 74 / 0.5);
	}
	.dot {
		width: 9px;
		height: 9px;
		flex: none;
		border-radius: 50%;
		background: var(--nobody);
	}
	.dot[data-side] {
		background: var(--accent);
	}
	.fn {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.fbar {
		position: relative;
		width: clamp(48px, 4vw, 76px);
		height: 7px;
		margin-left: auto;
		flex: none;
		display: flex;
		border-radius: 999px;
		overflow: hidden;
		background: var(--border);
	}
	.fbar i {
		background: var(--accent);
	}
	.fl {
		width: 5.6rem;
		flex: none;
		text-align: right;
		font-size: 0.8rem;
		font-weight: 600;
		white-space: nowrap;
	}
	.none {
		padding: 0.75rem 0.5rem;
		font-size: 0.88rem;
	}

	/* Desktop: one screen. The map is as big as the width and the height left allow; only the list scrolls. */
	@media (min-width: 1151px) {
		.turf {
			flex: 1;
			min-height: 0;
		}
		.body {
			flex: 1;
			min-height: 0;
			align-items: stretch;
		}
		.mapcol {
			min-height: 0;
		}
		.frame {
			flex: 1;
			min-height: 0;
			container-type: size;
			display: grid;
			place-items: center;
		}
		.fit {
			position: relative;
			width: min(100cqw - 8px, (100cqh - 8px) * 28 / 15);
			box-shadow: 0 0 0 4px var(--black);
		}
		:global(:root[data-frame]) .fit {
			width: min(100cqw, (100cqh - 32px) * 28 / 15 + 20px); /* the map in the frame keeps its shape */
		}
		/* The flips' news lands on the map: it takes no height from it. */
		.fit :global(.news) {
			position: absolute;
			z-index: 7;
			inset: auto 12px 12px;
		}
		.list {
			flex: 1;
		}
		.list ul {
			min-height: 0;
			overflow-y: auto;
			scrollbar-width: thin;
			scrollbar-color: var(--border-strong) transparent;
		}
	}
	@media (max-width: 1500px) {
		header {
			gap: 1.1rem;
		}
		.past {
			display: none;
		}
		header {
			grid-template-columns: auto minmax(0, 1fr) auto;
		}
		.body {
			grid-template-columns: minmax(0, 1fr) 23rem;
		}
	}
	@media (max-width: 1000px) {
		header {
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 0.6rem 1rem;
		}
		header {
			padding-right: 1.25rem;
		}
		.clock {
			margin-right: 3rem;
		}
		.score {
			grid-column: 1 / -1;
			grid-row: 2;
		}
		.body {
			grid-template-columns: minmax(0, 1fr);
		}
	}
	/* Phones (portrait): compact header, pannable map, single-row key, clean list; tap opens bottom sheet. */
	@media (max-width: 767px) and (min-height: 501px) {
		.turf {
			gap: 0.65rem;
			padding: 0.65rem max(0.75rem, env(safe-area-inset-right)) max(1rem, env(safe-area-inset-bottom)) max(0.75rem, env(safe-area-inset-left));
		}
		header {
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 0.45rem 0.75rem;
			padding: 0.65rem 0.85rem;
		}
		.clock {
			margin-right: 3rem;
		}
		h1 {
			font-size: 1.15rem;
		}
		.clock :global(svg) {
			width: 30px;
			height: 30px;
		}
		.clock b {
			font-size: 1.05rem;
		}
		.clock .muted {
			display: none;
		}
		.score > .ends {
			flex-wrap: wrap;
		}
		.mid {
			order: 1;
			flex-basis: 100%;
			text-align: center;
			font-size: 0.75rem;
		}
		.ends {
			gap: 0.25rem 0.5rem;
			font-size: 0.85rem;
		}
		.bar {
			--war-h: 16px;
			margin-top: 4px;
		}
		.under {
			gap: 0.5rem;
		}
		.legend {
			flex: 1;
			min-width: 0;
			flex-wrap: nowrap;
			overflow-x: auto;
			scrollbar-width: none;
			gap: 0.65rem;
			padding: 2px 14px 2px 2px;
			font-size: 0.72rem;
			mask-image: linear-gradient(90deg, #000 88%, transparent);
			-webkit-mask-image: linear-gradient(90deg, #000 88%, transparent);
		}
		.legend::-webkit-scrollbar {
			display: none;
		}
		.legend li {
			flex-shrink: 0;
			white-space: nowrap;
		}
		.list .seg {
			width: 100%;
		}
		.list li button {
			min-height: 44px;
		}
	}
	/* Phones (landscape): compact 1-row war banner + 2-column Hoenn map & zone cockpit. */
	@media (max-height: 500px) and (max-width: 960px) {
		.turf {
			gap: 0.55rem;
			padding: 0.5rem max(0.8rem, env(safe-area-inset-right)) max(0.75rem, env(safe-area-inset-bottom)) max(0.8rem, env(safe-area-inset-left));
		}
		header {
			grid-template-columns: auto minmax(0, 1fr) auto;
			gap: 0.4rem 0.9rem;
			padding: 0.45rem 3.6rem 0.45rem 0.8rem;
		}
		.score {
			grid-column: auto;
			grid-row: auto;
		}
		.title span {
			font-size: 0.72rem;
		}
		h1 {
			font-size: 1.05rem;
		}
		.ends {
			font-size: 0.8rem;
			gap: 0.4rem;
		}
		.mid {
			font-size: 0.72rem;
		}
		.bar {
			--war-h: 14px;
			margin-top: 3px;
		}
		.clock :global(svg) {
			width: 28px;
			height: 28px;
		}
		.clock b {
			font-size: 1rem;
		}
		.clock .muted {
			display: none;
		}
		.body {
			grid-template-columns: minmax(0, 1.3fr) minmax(15.5rem, 0.9fr);
			gap: 0.65rem;
			align-items: start;
		}
		.legend {
			gap: 0.25rem 0.65rem;
			font-size: 0.72rem;
		}
		.sheet {
			padding: 0.75rem 0.85rem;
			gap: 0.55rem;
		}
		.zh .emb {
			--s: 34px;
		}
		.zh h2 {
			font-size: 1.05rem;
		}
		.panel {
			padding: 0.55rem;
		}
		.list li button {
			min-height: 36px;
			font-size: 0.8rem;
		}
	}
	/* The poster: the two shares as its big numbers. */
	.score .ends > .ink {
		font: 400 1.7rem/1 var(--poster);
		letter-spacing: -0.03em;
		-webkit-text-stroke: 0.2em var(--black);
		paint-order: stroke fill;
	}
	/* Phones: the zone's panel is torn paper right under the map, always there. */
	@media (max-width: 767px) and (min-height: 501px) {
		.sheet {
			border: 0;
			border-radius: 0;
			padding: 1.3rem 1rem 1rem;
			clip-path: polygon(0 12px, 9% 2px, 21% 14px, 34% 4px, 47% 15px, 58% 0, 71% 12px, 83% 3px, 92% 14px, 100% 6px, 100% 100%, 0 100%);
		}
		.turf .sheet.flips {
			box-shadow: none; /* the tear would cut it; the strip says it */
		}
		.mapcol {
			scroll-margin-top: 60px;
		}
	}
</style>
