<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	// Team watch (specs 2026-12-10-team-watch, 2026-12-22-team-screens), the Team page's Watch tab: a TV
	// wall. The spotlight is one Pib's screen as big as the column allows, their run, party, place and day
	// under it. Beside it the spy cam, everyone live on a screen each, and everyone else as a line: no
	// screen for who is not playing. Then the chat. No page scroll; all heights from CSS. A screen with
	// nobody on it shows their last frame, or the place they were last seen in. Changing Pib zaps like a TV.
	// Phones: faces to switch, one screen, then the chat or the intel. No sound plays from a watched screen.
	// Help me (spec 2026-12-12-help-me): a teammate asking for help wears "Needs help" and comes to the
	// spotlight (?pib= from their alert picks them); there you tap or draw on their screen, and they see
	// it over their game. Marks are pictures only: nothing here sends game input.
	import { onMount } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import { gameName, played, sideName } from '#lib/names.ts';
	import { badgeList, badgeNames } from '#lib/score.ts';
	import Avatar from '#lib/Avatar.svelte';
	import Badge from '#lib/Badge.svelte';
	import CountRing from '#lib/CountRing.svelte';
	import { countdown, painted } from '#lib/turf.ts';
	import { ago } from '#lib/alerts.ts';
	import { centreOf } from '#lib/marks.ts';
	import { W as MW, H as MH } from '#lib/hoenn.ts';
	import { icons } from '#lib/icons.ts';
	import Chat from '#lib/Chat.svelte';
	import Empty from '#lib/Empty.svelte';
	import Party from '#lib/Party.svelte';
	import WatchScreen from '#lib/WatchScreen.svelte';
	import HelpMarks from '#lib/HelpMarks.svelte';
	import { live as liveSocket } from '#lib/live.svelte.ts';
	import { markOf, pointIn, type Point } from '#lib/help.ts';

	const phone = new MediaQuery('(max-width: 767px), (max-height: 500px) and (max-width: 960px)');
	let tiles = $state<brain.WatchTile[] | null>(null);
	let run = $state<brain.Run | null | undefined>(undefined);
	let picked = $state<number | null>(null);
	$effect(() => {
		const p = Number(page.url.searchParams.get('pib')); // a help alert's link: that Pib in the spotlight
		if (p) picked = p;
	});
	let intel = $state<brain.Intel | null>(null);
	let species = $state<brain.DexEntry[]>([]);
	let rows = $state<Map<number, brain.ScoreRow>>(new Map()); // their score, picture and place
	let turf = $state<brain.Turf | null>(null);
	const names = $derived(species.map((e) => e.name));
	let now = $state(Date.now());
	let pane = $state<'chat' | 'intel'>('chat'); // phones: what sits under the screen

	const asks = (t: brain.WatchTile) => !t.spy && liveSocket.help[t.pib] !== undefined;
	const rankOrder = (a: brain.WatchTile, b: brain.WatchTile) =>
		+asks(b) - +asks(a) ||
		+b.online - +a.online ||
		(rows.get(b.pib)?.score ?? -1) - (rows.get(a.pib)?.score ?? -1) ||
		+b.spy - +a.spy ||
		a.handle.localeCompare(b.handle);

	const ordered = $derived((tiles ?? []).toSorted(rankOrder));
	const spyT = $derived(tiles?.find((t) => t.spy) ?? null);
	const live = $derived(ordered.filter((t) => t.online));
	// Spotlight: explicit pick, else a teammate asking for help, else top-ranked online/highest-score player.
	const focus = $derived(ordered.find((t) => t.pib === picked) ?? ordered.find(asks) ?? ordered[0] ?? null);
	// Teammates deck (excluding spotlight and spy target, which has its own pinned Spy Cam slot): online first, then user score.
	const wall = $derived(ordered.filter((t) => t.pib !== focus?.pib && !t.spy));
	const onAir = $derived(wall.filter((t) => t.online));
	const away = $derived(wall.filter((t) => !t.online));
	/** Where they last stood, for a screen with nobody on it (WatchScreen). */
	const placeOf = (t: brain.WatchTile) => {
		const w = rows.get(t.pib)?.where;
		const z = w?.zone ? turf?.zones.find((x) => x.name === w.zone) : undefined;
		return w ? { id: z?.id, name: w.zone, at: w.at, look: z ? painted(z) : null } : null;
	};
	const rival = $derived<brain.Side | undefined>(run ? (run.side === 'magma' ? 'aqua' : 'magma') : undefined);
	const zoneAt = $derived(intel?.zone ? centreOf(intel.zone.id) : undefined);

	const loadWall = () =>
		brain.watchWall().then((t) => {
			tiles = t;
			for (const x of t) liveSocket.asking(x.pib, x.help);
		}, () => {});
	onMount(() => {
		brain.run().then((r) => (run = r), () => (run = null));
		loadWall();
		brain.dex().then((d) => (species = d.species), () => {});
		brain.scoreboard('', 'score').then((all) => (rows = new Map(all.map((r) => [r.pib, r]))), () => {});
		brain.turf().then((t) => (turf = t), () => {});
		const poll = setInterval(loadWall, 20_000);
		const tock = setInterval(() => (now = Date.now()), 1000);
		return () => (clearInterval(poll), clearInterval(tock));
	});

	// The picked Pib's side panel, read again every 30 s while it is open.
	$effect(() => {
		const pib = focus?.pib;
		intel = null;
		if (pib === undefined) return;
		const load = () => brain.watchIntel(pib).then((i) => focus?.pib === pib && (intel = i), () => {});
		load();
		const t = setInterval(load, 30_000);
		return () => clearInterval(t);
	});

	// Drawing on an asking teammate's screen: a press that barely moves is a tap, else a line sent when
	// it lifts. Your own marks fade over their screen here as they do on theirs.
	let mine = $state<brain.ShownMark[]>([]);
	let stroke = $state<Point[] | null>(null);
	let drawErr = $state('');
	let markKey = 0;
	let pointer = -1; // the pointer that began the stroke: others are ignored
	$effect(() => {
		void focus?.pib;
		mine = [];
		stroke = null;
		drawErr = '';
	});
	const at = (e: PointerEvent) => pointIn(e.clientX, e.clientY, (e.currentTarget as Element).getBoundingClientRect());
	function press(e: PointerEvent) {
		if (!e.isPrimary || e.button > 0) return;
		(e.currentTarget as Element).setPointerCapture(e.pointerId);
		pointer = e.pointerId;
		stroke = [at(e)];
	}
	// A long drag stays cheap: a point closer than 1% of the screen to the last is skipped.
	function move(e: PointerEvent) {
		if (!stroke || e.pointerId !== pointer) return;
		const p = at(e);
		const [x, y] = stroke[stroke.length - 1];
		if (Math.hypot(p[0] - x, p[1] - y) >= 0.01) stroke.push(p);
	}
	function lift(e: PointerEvent, t: brain.WatchTile) {
		if (!stroke || e.pointerId !== pointer) return;
		const last = at(e);
		if (stroke.length > 1) stroke.push(last);
		const m = markOf(stroke); // at most the brain's 64 points
		stroke = null;
		if (!asks(t)) return; // the request closed while drawing
		drawErr = '';
		brain.sendMark(t.pib, m).then(
			() => {
				const me = liveSocket.hello?.me;
				mine = [...mine, { ...m, key: ++markKey, from: { pib: me?.pib ?? 0, handle: me?.handle ?? 'You', side: t.side } }];
			},
			(e) => (drawErr = e.message)
		);
	}

	const seen = (t: brain.WatchTile) => {
		if (t.online) return 'Playing now';
		const at = t.lastSeen ?? rows.get(t.pib)?.where.at;
		if (!at) return 'Never seen';
		const a = ago(at, now);
		return a === 'now' ? 'Seen just now' : `Seen ${a} ago`;
	};
</script>

<svelte:head><title>Watch · Team · PPPPv3</title></svelte:head>

{#snippet badge()}
	<span class="spy-badge"><svg viewBox="0 0 24 24" aria-hidden="true"><path d={icons.watch} /></svg>Spy</span>
{/snippet}

{#snippet face(t: brain.WatchTile)}
	<span class="face" class:on={t.online} data-side={t.side}><Avatar name={t.handle} picture={rows.get(t.pib)?.picture} /></span>
{/snippet}

{#snippet tag(t: brain.WatchTile, link = false)}
	<i class="dot" class:on={t.online} aria-hidden="true"></i>
	{#if link}
		<a class="who-link ink" href="/trainer/{t.pib}" data-side={t.side} style:color={inkOf(t)}>{t.handle}</a>
	{:else}
		<b class="ink" data-side={t.side} style:color={inkOf(t)}>{t.handle}</b>
	{/if}
	{#if t.spy}{@render badge()}{/if}
	{#if asks(t)}<span class="help-tag">Needs help</span>{/if}
{/snippet}

{#snippet bar(t: brain.WatchTile)}
	{#if asks(t)}
		<p class="draw-bar" data-side={t.side}>
			Draw on <b style:color={inkOf(t)}>{t.handle}</b>'s screen: tap to point, drag to draw a line
			{#if drawErr}<span class="draw-err" role="status">{drawErr}</span>{/if}
		</p>
	{/if}
{/snippet}

<!-- A screen; while its Pib asks for help, a surface to tap and draw on (pointer input only). -->
{#snippet screen(t: brain.WatchTile)}
	{@const draw = asks(t)}
	<div
		class="draw"
		class:on={draw}
		role={draw ? 'application' : undefined}
		aria-label={draw ? `Draw on ${t.handle}'s screen` : undefined}
		onpointerdown={draw ? press : undefined}
		onpointermove={move}
		onpointerup={(e) => lift(e, t)}
		onpointercancel={(e) => e.pointerId === pointer && (stroke = null)}
	>
		{#key t.pib}<WatchScreen pib={t.pib} online={t.online} lastSeen={t.lastSeen} {now} place={placeOf(t)} /><i class="zap" aria-hidden="true"></i>{/key}
		{#if draw}
			<HelpMarks marks={mine} done={(k) => (mine = mine.filter((m) => m.key !== k))} />
			{#if stroke && stroke.length > 1}
				<svg class="preview" viewBox="0 0 240 160" aria-hidden="true">
					<polyline points={stroke.map(([x, y]) => `${x * 240},${y * 160}`).join(' ')} style:stroke={inkOf(liveSocket.hello?.me ?? {})} />
				</svg>
			{/if}
		{/if}
	</div>
{/snippet}

{#snippet intelPanel(t: brain.WatchTile, spot = false)}
	{@const p = intel?.progress}
	<div class="intel">
		<section class="trainer" aria-label="Trainer">
			<span class="badges" role="group" aria-label="Badges {p?.badges ?? 0} of 8">
				{#each badgeList(intel?.badgeFlags ?? 0) as got, i (i)}<Badge n={i + 1} earned={got} size={26} />{/each}
			</span>
			{#if p}
				<span><small class="label">Dex</small> <b class="num">{p.dexOwned}</b><span class="muted">/{p.dexSeen}</span></span>
				<span><small class="label">Time</small> <b class="num">{played(p.playSeconds)}</b></span>
			{/if}
			{#if intel?.score}<span><small class="label">Score</small> <b class="num">{intel.score.score.toLocaleString()}</b> <span class="muted">#{intel.score.rank}</span></span>{/if}
			{#if p && !spot}
				<span class="muted upd">Updated {ago(p.updatedAt, now) === 'now' ? 'just now' : `${ago(p.updatedAt, now)} ago`}</span>
			{/if}
		</section>
			<section class="party-s" aria-label="Party">
				<Party party={p?.party ?? []} {species} empty={intel ? 'No Pokémon yet.' : 'Loading…'} full={!spot} row={spot} />
			</section>
			<div class="where-today">
				<section aria-labelledby="where-h">
					<h2 id="where-h">Where</h2>
					<div class="where">
						<div class="mini" style:--w={MW} style:--h={MH} aria-hidden="true">
							<img src={brain.regionMap} alt="" />
							{#if zoneAt}<i class="mark" data-side={t.side} style:left="{((zoneAt.x + 0.5) / MW) * 100}%" style:top="{((zoneAt.y + 0.5) / MH) * 100}%"></i>{/if}
						</div>
						<div class="zone">
							{#if intel?.zone}
								{@const z = intel.zone}
								<a href="/turf/{z.id}">{z.name}</a>
								{#if z.contested}<span class="held">Contested</span>
								{:else if z.holder}<span class="held ink" data-side={z.holder}>Held by {sideName[z.holder]}</span>
								{:else}<span class="held muted">Nobody holds it</span>{/if}
							{:else if intel}<span class="muted">Off the map</span>{/if}
						</div>
					</div>
				</section>
				<section aria-labelledby="today-h">
					<h2 id="today-h">Since the count</h2>
					{#if intel}
						{@const d = intel.today}
						{#if d.catches.length + d.badges.length + d.tipped.length === 0}
							<p class="muted">Nothing yet today.</p>
						{:else}
							<ul class="today">
								{#if d.catches.length}
									<li>
										<span class="label">Caught</span>
										<span class="mons">{#each d.catches as n, i (i)}<img src={brain.dexSprite(n)} alt={names[n - 1] || `No. ${n}`} title={names[n - 1] || `No. ${n}`} width="32" height="32" />{/each}</span>
									</li>
								{/if}
								{#if d.badges.length}<li><span class="label">Badges</span><span class="chips">{#each d.badges as b (b)}<span class="chip badge-chip"><Badge n={b} size={18} />{badgeNames[b - 1]}</span>{/each}</span></li>{/if}
								{#if d.tipped.length}<li><span class="label">Tipped</span><span class="chips">{#each d.tipped as z (z)}<span class="chip" data-side={t.side}>{z}</span>{/each}</span></li>{/if}
							</ul>
						{/if}
					{/if}
				</section>
			</div>
	</div>
{/snippet}

<main class="watch">
	<div class="left">
	<header class="head poster-head">
		<div class="head-l">
			<h1 class="poster-title">Watch</h1>
			<nav class="seg" aria-label="Team">
				<a href="/team" aria-current={page.url.pathname === '/team' ? 'page' : undefined}>Members</a>
				<a href="/team/watch" aria-current={page.url.pathname === '/team/watch' ? 'page' : undefined}>Watch</a>
			</nav>
		</div>
		{#if tiles}
			<div class="head-r">
				<span class="live-counter" class:any={live.length > 0}>
					<i class="dot" class:on={live.length > 0} aria-hidden="true"></i>
					<b class="num">{live.length}</b> live <span class="muted">of {tiles.length}</span>
				</span>
			</div>
		{/if}
	</header>

	{#if run === null}
		<Empty icon={icons.watch} title="No team yet" line="Pick a cartridge to join a side, then watch your teammates play." label="Start a run" href="/start" />
	{:else if tiles && tiles.length === 0}
		<Empty icon={icons.watch} title="Nobody to watch yet" line="Your teammates' screens show here once they join; a spy target comes with the daily tick." label="Back to Play" href="/play" />
	{:else if tiles}
			{#if phone.current}
				<section class="phone" aria-label="Screens">
					<div class="strip" role="tablist" aria-label="Pick a screen">
						{#each ordered as t (t.pib)}
							<button role="tab" aria-selected={focus?.pib === t.pib} class:spy={t.spy} data-side={t.spy ? t.side : null} onclick={() => (picked = t.pib)}>
								{@render face(t)}{t.handle}{#if t.spy}{@render badge()}{:else if asks(t)}<span class="help-tag">Help</span>{/if}
							</button>
						{/each}
					</div>
					{#if focus}
						{@render bar(focus)}
						<div class="one" class:spy={focus.spy} data-side={focus.spy ? focus.side : null}>
							{@render screen(focus)}
							<span class="over">{@render tag(focus)}<small>{gameName[focus.game]} · {seen(focus)}</small></span>
						</div>
					{/if}
					<div class="seg panes" role="tablist" aria-label="Under the screen">
						<button role="tab" aria-selected={pane === 'chat'} onclick={() => (pane = 'chat')}>Chat</button>
						<button role="tab" aria-selected={pane === 'intel'} onclick={() => (pane = 'intel')}>Party and where</button>
					</div>
					<div class="pane win">
						{#if pane === 'chat'}<Chat />{:else if focus}{@render intelPanel(focus)}{/if}
					</div>
				</section>
			{:else}
				<section class="screens" aria-label="Screens">
					{#if focus}
						{@const t = focus}
						<article class="spot win" class:spy={t.spy} data-side={t.spy ? t.side : null} aria-label="Spotlight">
							<div class="cap">
								<span class="who">{@render tag(t, true)}</span>
								<span class="game-chip" data-game={t.game}>
									<img src="/cartridges/{t.game}.png" alt="" width="16" height="16" />
									<span>{gameName[t.game]}</span>
								</span>
								<span class="muted small">{sideName[t.side]} · {seen(t)}</span>
								<a class="profile-link" href="/trainer/{t.pib}">Trainer card ›</a>
							</div>
							{@render bar(t)}
							<div class="fit">
								<div class="bezel" class:online={t.online}>
									{@render screen(t)}
								</div>
							</div>
							{@render intelPanel(t, true)}
						</article>
					{/if}
					<section class="deck win" aria-label="Spy cam and teammates">
						{#if spyT}
							<button type="button" class="spy-slot" data-side={spyT.side} aria-pressed={focus?.pib === spyT.pib} onclick={() => (picked = spyT.pib)} aria-label="Watch spy target {spyT.handle}">
								<span class="spy-thumb"><WatchScreen pib={spyT.pib} online={spyT.online} lastSeen={spyT.lastSeen} {now} /></span>
								<span class="spy-text">
									{@render badge()}
									<b class="ink" data-side={spyT.side} style:color={inkOf(spyT)}>{spyT.handle}</b>
									<small>{sideName[spyT.side]}, {seen(spyT).toLowerCase()}</small>
								</span>
							</button>
						{:else}
							<div class="spy-slot empty" data-side={rival}>
								<CountRing tick={turf?.nextTick} {now} size={38} />
								<span class="spy-text">
									<b>Spy cam</b>
									<small>{turf ? `A rival's screen lands here in ${countdown(turf.nextTick, now)}` : 'A rival is picked at the count'}</small>
								</span>
							</div>
						{/if}
						<div class="deck-scroll">
							{#if onAir.length}
								<ul class="wall" class:one={onAir.length < 3}>
									{#each onAir as t (t.pib)}
										<li class="tile" class:asking={asks(t)}>
											<button type="button" onclick={() => (picked = t.pib)} aria-label="Watch {t.handle}">
												<span class="tile-screen">
													<WatchScreen pib={t.pib} online={t.online} lastSeen={t.lastSeen} {now} place={placeOf(t)} />
													{#if asks(t)}<span class="corner help-tag">Needs help</span>{:else}<span class="corner live-pill"><i aria-hidden="true"></i>LIVE</span>{/if}
												</span>
												<span class="tile-foot"><b class="ink" data-side={t.side} style:color={inkOf(t)}>{t.handle}</b><small class="muted">{rows.get(t.pib)?.where.zone ?? gameName[t.game]}</small></span>
											</button>
										</li>
									{/each}
								</ul>
							{/if}
							{#if away.length}
								<h2 class="away-h">{onAir.length ? 'Not playing' : live.length ? 'Nobody else is playing' : 'Nobody is playing right now'}</h2>
								<ul class="away">
									{#each away as t (t.pib)}
										<li>
											<button type="button" class:asking={asks(t)} onclick={() => (picked = t.pib)} aria-label="Show {t.handle}">
												{@render face(t)}
												<span class="aw"><b class="ink" data-side={t.side} style:color={inkOf(t)}>{t.handle}</b><small class="muted">{rows.get(t.pib)?.where.zone ?? gameName[t.game]}</small></span>
												{#if asks(t)}<span class="help-tag">Help</span>{/if}
												<img src="/cartridges/{t.game}.png" alt={gameName[t.game]} width="18" height="18" />
												<small class="muted">{seen(t).replace(/^Seen /, '')}</small>
											</button>
										</li>
									{/each}
								</ul>
							{/if}
						</div>
					</section>
				</section>
			{/if}
	{/if}
	</div>
	{#if tiles?.length && !phone.current}<aside class="chat win" aria-label="Chat"><Chat /></aside>{/if}
</main>

<style>
	/* The page is exactly the viewport under the war strip (and the phone's top bar): contain: size
	   keeps the content from growing it, flex: 1 gives it what is left. Nothing scrolls but the chat. */
	/* Three columns: the spotlight (widest), everyone else, the chat. */
	.watch {
		flex: 1;
		contain: size;
		max-width: none;
		padding: 0.9rem 1.25rem 1rem;
		display: flex;
		gap: 1rem;
		overflow: hidden;
	}
	/* The bar and the screens on the left, the chat the whole height on the right. */
	.left {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}
	.head {
		flex: none;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem 1.25rem;
		padding: 0 0 0.2rem;
		min-width: 0;
	}
	.head-l,
	.head-r {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.75rem 1rem;
		min-width: 0;
	}
	.head h1 {
		--title: clamp(1.7rem, 5.5vw, 2.5rem);
		margin: 0.15em 0 0.1em 0.08em;
	}
	.live-counter {
		display: inline-flex;
		align-items: center;
		gap: 0.45rem;
		padding: 0.32rem 0.85rem;
		font-size: 0.8rem;
		font-weight: 700;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
	}
	.live-counter .muted {
		color: color-mix(in srgb, var(--cream) 72%, transparent);
	}
	.live-counter.any {
		border-left: 4px solid #4ad66d;
	}
	.chat {
		flex: 0 0 clamp(300px, 24vw, 520px);
	}
	.screens {
		flex: 1;
		min-height: 0;
		display: grid;
		grid-template-columns: minmax(0, 1.35fr) minmax(300px, 0.9fr);
		grid-template-rows: minmax(0, 1fr);
		gap: 0.9rem;
	}
	.phone {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}
	/* Teammates Broadcast Deck */
	.deck {
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 0.65rem;
		padding: 0.85rem 0.95rem;
		overflow: hidden;
		clip-path: polygon(0 4px, 100% 0, 99.2% 99.2%, 0.6% 100%);
	}
	.deck-scroll {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding-right: 3px;
		scrollbar-width: thin;
	}
	/* The rival's screen of the day, or the ring down to the next one. */
	.spy-slot {
		flex: none;
		display: flex;
		align-items: center;
		justify-content: flex-start;
		gap: 0.8rem;
		width: 100%;
		box-sizing: border-box;
		padding: 0.65rem 0.85rem;
		border: 0;
		border-left: 4px solid var(--accent);
		border-radius: 0;
		background: color-mix(in srgb, var(--accent) 14%, var(--sunk));
		color: var(--text);
		text-align: left;
		white-space: normal;
	}
	.spy-slot.empty {
		border: 2px dashed color-mix(in srgb, var(--accent) 55%, var(--border));
	}
	.spy-slot[aria-pressed='true'] {
		box-shadow: 0 0 0 2px var(--accent);
	}
	.spy-thumb {
		flex: none;
		width: 116px;
	}
	.spy-thumb :global(.seen) {
		display: none;
	}
	.spy-text {
		display: grid;
		justify-items: start;
		gap: 2px;
		min-width: 0;
		font-weight: 400;
	}
	.spy-text small {
		color: var(--text-2);
	}
	.face {
		width: 32px;
		height: 32px;
		flex: none;
		display: grid;
		place-items: center;
		border-radius: 50%;
		overflow: hidden;
		background: var(--accent);
		color: var(--accent-ink);
		font-size: 12px;
		font-weight: 700;
		filter: grayscale(0.7) brightness(0.75);
	}
	.face.on {
		filter: none;
		box-shadow: 0 0 0 2px #4ad66d;
	}
	.away-h {
		margin: 0.75rem 0 0.3rem;
		font-size: 0.9rem;
	}
	.away-h:first-child {
		margin-top: 0.1rem;
	}
	.away {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.away button {
		width: 100%;
		min-height: 48px;
		display: flex;
		align-items: center;
		gap: 0.7rem;
		padding: 0 0.4rem;
		border: 0;
		border-bottom: 1px solid var(--rule);
		background: none;
		color: var(--text);
		font-weight: 400;
		text-align: left;
	}
	.away button:hover {
		background: var(--raised);
	}
	.aw {
		flex: 1;
		min-width: 0;
		display: grid;
		line-height: 1.25;
	}
	.aw b {
		overflow-wrap: anywhere;
	}
	.aw small {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.away img {
		object-fit: contain;
	}
	.asking {
		box-shadow: 0 0 0 2px var(--gold), 0 0 22px -4px var(--gold);
	}
	/* Changing channel: the picture opens from a line of light. */
	.zap {
		position: absolute;
		inset: 0;
		pointer-events: none;
		opacity: 0;
		background:
			repeating-linear-gradient(0deg, rgb(255 255 255 / 0.5) 0 1px, transparent 1px 3px),
			#cfe4f2;
		animation: zap 380ms ease-out;
	}
	@keyframes zap {
		0% {
			opacity: 1;
			transform: scaleY(0.012);
		}
		45% {
			opacity: 0.9;
			transform: scaleY(1);
		}
		100% {
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.zap {
			animation: none;
		}
	}
	.wall.one {
		grid-template-columns: minmax(0, 1fr);
	}
	.wall {
		list-style: none;
		margin: 0;
		padding: 2px;
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 0.6rem;
	}
	.tile {
		position: relative;
		background: var(--sunk);
		border: 1px solid var(--border);
		overflow: hidden;
		transition: border-color 140ms ease, transform 140ms ease, box-shadow 140ms ease;
	}
	.tile:hover {
		border-color: var(--border-strong);
		transform: translateY(-1px);
		box-shadow: 0 8px 20px -10px rgb(0 0 0 / 0.7);
	}
	.tile button {
		display: flex;
		flex-direction: column;
		width: 100%;
		padding: 0;
		border: 0;
		background: none;
		cursor: pointer;
		text-align: left;
		color: inherit;
	}
	.tile-screen {
		position: relative;
		width: 100%;
		padding: 4px 4px 0;
		box-sizing: border-box;
	}
	.tile-foot {
		display: flex;
		align-items: center;
		justify-content: space-between;
		box-sizing: border-box;
		width: 100%;
		gap: 0.35rem;
		padding: 0.38rem 0.52rem 0.42rem;
		font-size: 0.76rem;
		min-width: 0;
	}
	.live-pill {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		padding: 2px 8px;
		background: #4ad66d;
		color: var(--black);
		clip-path: polygon(4px 0, 100% 0, calc(100% - 4px) 100%, 0 100%);
		font-family: var(--font-label);
		font-size: 0.62rem;
		font-weight: 800;
		letter-spacing: 0.06em;
	}
	.live-pill i {
		width: 5px;
		height: 5px;
		border-radius: 50%;
		background: var(--black);
	}
	.game-chip {
		display: inline-flex;
		align-items: center;
		gap: 0.3rem;
		padding: 2px 9px 2px 6px;
		background: var(--sunk);
		clip-path: polygon(5px 0, 100% 0, calc(100% - 5px) 100%, 0 100%);
		font-size: 0.72rem;
		font-weight: 700;
		color: var(--text-2);
	}
	.game-chip img {
		width: 15px;
		height: 15px;
		object-fit: contain;
	}
	.profile-link {
		margin-left: auto;
		font-size: 0.74rem;
		font-weight: 650;
		color: var(--muted);
		text-decoration: none;
	}
	.profile-link:hover {
		color: var(--text);
	}
	.bezel {
		padding: 5px;
		background: linear-gradient(180deg, color-mix(in srgb, var(--panel) 60%, #1c283b), #0a0f18);
		border: 1px solid var(--border-strong);
		box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.06);
		box-sizing: border-box;
	}
	.bezel.online {
		border-color: color-mix(in srgb, #4ad66d 50%, var(--border-strong));
		box-shadow: 0 0 20px -8px color-mix(in srgb, #4ad66d 55%, transparent);
	}
	.over {
		position: absolute;
		left: 6px;
		bottom: 6px;
		max-width: calc(100% - 12px);
		box-sizing: border-box;
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 3px 9px;
		border-radius: 999px;
		background: rgb(0 0 0 / 0.65);
		font-size: 0.8rem;
		white-space: nowrap;
		overflow: hidden;
		pointer-events: none;
	}
	.over small {
		color: #cfd3d8;
		font-size: 0.72rem;
	}
	.who {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-width: 0;
	}
	.who-link {
		font-weight: 700;
		text-decoration: none;
	}
	.who-link:hover {
		text-decoration: underline;
	}
	/* The spy target: a thick frame in their side's colour with a glow, live or not, and an eye
	   badge (px sizes: it reads the same on a 120px tile as on the spotlight). */
	.spot.spy,
	.one.spy {
		outline: 4px solid var(--accent);
		outline-offset: 0;
		border-color: var(--accent);
		box-shadow: 0 0 22px 4px color-mix(in srgb, var(--accent) 55%, transparent);
	}
	.spy-badge {
		flex: none;
		display: inline-flex;
		align-items: center;
		gap: 4px;
		padding: 2px 9px 2px 7px;
		background: var(--accent);
		color: var(--black);
		clip-path: polygon(5px 0, 100% 0, calc(100% - 5px) 100%, 0 100%);
		font-size: 11px;
		line-height: 16px;
		font-weight: 800;
		text-transform: uppercase;
		letter-spacing: 0.05em;
	}
	.spy-badge svg {
		width: 15px;
		height: 15px;
		fill: none;
		stroke: currentColor;
		stroke-width: 2.4;
	}
	/* Help me: the tag on an asking teammate, the bar over their screen, the surface you draw on. */
	.help-tag {
		flex: none;
		padding: 2px 9px;
		background: var(--gold);
		color: var(--black);
		clip-path: polygon(5px 0, 100% 0, calc(100% - 5px) 100%, 0 100%);
		font-size: 11px;
		line-height: 16px;
		font-weight: 800;
		text-transform: uppercase;
		letter-spacing: 0.05em;
		animation: help-tag 1.6s ease-in-out infinite;
	}
	@keyframes help-tag {
		50% {
			box-shadow: 0 0 0 4px color-mix(in srgb, var(--gold) 35%, transparent);
		}
	}
	.draw-bar {
		flex: none;
		margin: 0;
		padding: 6px 12px;
		border: 1px solid var(--gold);
		background: color-mix(in srgb, var(--gold) 12%, var(--panel));
		font-size: 14px;
	}
	.draw-err {
		display: block;
		color: var(--alert);
		font-size: 13px;
	}
	.draw {
		position: relative;
	}
	.draw.on {
		cursor: crosshair;
		touch-action: none;
		outline: 2px solid var(--gold);
	}
	.preview {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		pointer-events: none;
		filter: drop-shadow(0 0 1.5px rgb(0 0 0 / 0.9));
	}
	.preview polyline {
		fill: none;
		stroke: var(--gold);
		stroke-width: 3;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.corner {
		position: absolute;
		top: 6px;
		left: 6px;
		pointer-events: none;
	}
	.dot {
		flex: none;
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--muted);
		opacity: 0.6;
	}
	.dot.on {
		background: #4ad66d;
		opacity: 1;
	}
	button:focus-visible {
		outline: 3px solid var(--accent-tint);
		outline-offset: 2px;
	}
	/* The focus: the screen as big as the space beside the intel allows, both in the wall's place. */
	.cap {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 2px 10px;
	}
	.small {
		font-size: 0.78rem;
	}
	.fit {
		display: grid;
		place-items: center;
	}
	/* The spotlight: the screen as big as the column allows, the intel under it. */
	.spot {
		min-height: 0;
		container-type: size;
		padding: 14px;
		display: flex;
		flex-direction: column;
		gap: 10px;
		clip-path: polygon(0 4px, 100% 0, 99.3% 99.4%, 0.5% 100%);
	}
	/* The intel, all at once: their run, their party, their place and day. */
	.spot .intel {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 8px;
		overflow: hidden;
		padding-right: 0;
	}
	.where-today {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 12px 18px;
		align-items: start;
	}
	/* Under the spotlight: the tier tags have room at the edge, the place and the day are one low row. */
	.spot .party-s {
		padding-right: 8px;
	}
	.spot .trainer {
		gap: 4px 12px;
	}
	.spot .where-today h2 {
		margin: 0 0 2px;
		font-size: 13px;
	}
	.spot #where-h {
		display: none;
	}
	.spot .mini {
		width: 104px;
	}
	.spot .zone,
	.spot .held {
		font-size: 13px;
	}
	.spot .today {
		flex-flow: row wrap;
		gap: 2px 12px;
	}
	.spot .today .label {
		display: none;
	}
	.spot .mons img {
		width: 26px;
		height: 26px;
	}
	/* As wide as the column, leaving room for the intel under it. */
	.fit > :global(*) {
		width: min(100cqw, 100cqh * 0.56 * 1.5, (100cqh - 345px) * 1.5);
	}
	/* The party in one row: more height for the screen. */
	@container (min-width: 650px) {
		.spot .fit > :global(*) {
			width: min(100cqw, (100cqh - 275px) * 1.5);
		}
	}
	.intel {
		min-width: 0;
		min-height: 0;
		overflow-y: auto;
		padding-right: 6px;
		scrollbar-width: thin;
		display: flex;
		flex-direction: column;
		gap: 12px;
		font-size: 14px;
	}
	.intel h2 {
		margin: 0 0 6px;
		font-size: 15px;
		color: var(--accent-tint);
	}
	.intel p {
		margin: 0;
	}
	.trainer {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 6px 16px;
		padding: 8px 12px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.trainer .label {
		font-size: 11px;
	}
	.upd {
		margin-left: auto;
		font-size: 13px;
	}
	.badges {
		display: inline-flex;
		align-items: center;
		gap: 2px;
	}
	.badge-chip {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		padding-left: 4px;
	}
	.where {
		display: flex;
		align-items: center;
		gap: 14px;
	}
	.mini {
		position: relative;
		flex: none;
		width: clamp(120px, 45%, 200px);
		aspect-ratio: var(--w) / var(--h);
		overflow: hidden;
		background: var(--sunk);
	}
	.mini img {
		width: 100%;
		height: 100%;
		display: block;
		image-rendering: pixelated;
		filter: saturate(0.5) brightness(0.7);
	}
	.mark {
		position: absolute;
		width: 12px;
		height: 12px;
		margin: -6px 0 0 -6px;
		border-radius: 50%;
		background: var(--accent);
		box-shadow: 0 0 0 2px #fff, 0 0 10px 2px var(--accent);
	}
	.zone {
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 4px;
		font-size: 15px;
	}
	.held {
		font-size: 14px;
		font-weight: 700;
	}
	.today {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.today li {
		display: flex;
		align-items: flex-start;
		gap: 10px;
		min-width: 0;
	}
	.today .label {
		width: 4.5rem;
		flex: none;
		padding-top: 4px;
	}
	.mons,
	.chips {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 4px;
	}
	.mons img {
		image-rendering: pixelated;
	}
	.chip {
		padding: 2px 9px;
		border-radius: 999px;
		border: 1px solid var(--accent);
		color: var(--accent-tint);
		font-size: 13px;
	}
	/* The chat: the full height; its lines scroll inside it. */
	.chat,
	.pane {
		min-height: 0;
		box-sizing: border-box;
		padding: 0;
		overflow: hidden;
		display: flex;
		flex-direction: column;
	}

	/* Tablets / narrow desktops: stack the three columns so spotlight and wall are never crushed. */
	@media (max-width: 1150px) and (min-width: 768px) {
		.watch {
			contain: none;
			overflow: visible;
			flex-direction: column;
		}
		.screens {
			grid-template-columns: minmax(0, 1fr);
			grid-template-rows: auto;
		}
		.spot {
			container-type: inline-size;
		}
		.spot .fit > :global(*) {
			width: min(100cqw, 480px);
		}
		.chat {
			flex: none;
			height: 360px;
		}
	}

	/* Phones (portrait & landscape): compact strip, spotlight screen, chat or intel. */
	@media (max-width: 767px), (max-height: 500px) and (max-width: 960px) {
		.watch {
			contain: none;
			overflow: visible;
			padding: 0.6rem max(0.75rem, env(safe-area-inset-right)) max(0.75rem, env(safe-area-inset-bottom)) max(0.75rem, env(safe-area-inset-left));
			gap: 0.5rem;
		}
		.head {
			padding: 0;
			gap: 0.4rem 0.65rem;
		}
		.head-l {
			gap: 0.5rem 0.75rem;
		}
		.head h1 {
			--title: clamp(1.35rem, 6vw, 1.8rem);
			margin: 0.1em 0;
		}
		.phone {
			display: flex;
			flex-direction: column;
			gap: 0.5rem;
		}
		.strip {
			flex: none;
			display: flex;
			gap: 6px;
			overflow-x: auto;
			scrollbar-width: none;
		}
		.strip::-webkit-scrollbar {
			display: none;
		}
		.strip button {
			flex: none;
			display: inline-flex;
			align-items: center;
			gap: 6px;
			min-height: 40px;
			padding: 0 13px;
			border-radius: 0;
			border: 0;
			background: var(--black);
			color: var(--cream);
			clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
			font: inherit;
			font-size: 0.82rem;
			font-weight: 700;
		}
		.strip button[aria-selected='true'] {
			background: var(--cream);
			color: var(--black);
		}
		.strip button.spy {
			background: var(--accent);
			color: var(--black);
		}
		.one {
			position: relative;
			flex: none;
		}
		.panes {
			flex: none;
			width: 100%;
		}
		.panes button {
			flex: 1;
		}
		.pane {
			flex: 1;
			min-height: 260px;
		}
		.pane .where-today {
			grid-template-columns: minmax(0, 1fr);
		}
		.pane .intel {
			padding: 10px;
			gap: 8px;
		}
		.pane .mini {
			width: 120px;
		}
		.pane .trainer {
			padding: 6px 10px;
			gap: 4px 12px;
		}
		.pane :global(.party.full) {
			grid-template-columns: repeat(3, minmax(0, 1fr));
			gap: 5px;
		}
		.pane :global(.party.full li) {
			flex-direction: column;
			align-items: stretch;
			text-align: center;
			min-height: 0;
			padding: 4px;
			gap: 0;
			font-size: 13px;
		}
		.pane :global(.party.full img) {
			width: 44px;
			height: 44px;
			align-self: center;
		}
		.pane :global(.party.full .hpn) {
			display: none;
		}
		/* ponytail: on a phone the intel can be taller than the pane: it scrolls inside, like the chat. */
		.pane .intel {
			overflow-y: auto;
		}
	}
	/* Landscape phones: side-by-side spotlight screen (left) + Chat/Intel pane (right). */
	@media (max-height: 500px) and (max-width: 960px) {
		.watch {
			padding: 0.45rem max(0.8rem, env(safe-area-inset-right)) max(0.65rem, env(safe-area-inset-bottom)) max(0.8rem, env(safe-area-inset-left));
		}
		.head .seg a {
			min-height: 30px;
			padding: 0 0.65rem;
			font-size: 0.76rem;
		}
		.phone {
			display: grid;
			grid-template-columns: minmax(0, 1.1fr) minmax(15rem, 0.9fr);
			grid-template-rows: auto auto minmax(0, 1fr);
			gap: 0.45rem 0.65rem;
			align-items: start;
		}
		.strip {
			grid-column: 1;
			grid-row: 1;
		}
		.draw-bar {
			grid-column: 1;
			grid-row: 2;
			font-size: 0.75rem;
			padding: 4px 8px;
		}
		.one {
			grid-column: 1;
			grid-row: 2 / span 2;
		}
		.phone:has(.draw-bar) .one {
			grid-row: 3;
		}
		.panes {
			grid-column: 2;
			grid-row: 1;
		}
		.panes button {
			min-height: 32px;
		}
		.pane {
			grid-column: 2;
			grid-row: 2 / span 2;
			height: calc(100dvh - 148px);
			min-height: 180px;
		}
	}
</style>
