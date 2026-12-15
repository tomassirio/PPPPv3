<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	// Team watch (spec 2026-12-10-team-watch), the Team page's Watch tab (/watch leads here). Three
	// columns and no page scroll (only the chat's lines scroll): the spotlight (one Pib's screen as
	// big as the column allows, their party, where they are and what they did since the tick), then
	// everyone else as smaller screens sized to fit (tileWidth), live first, offline ones as their
	// greyed last frame, then the chat. Today's spy target is framed in the other side's colour.
	// Clicking a screen moves it into the spotlight. Phones: a strip to switch, one screen, then the
	// chat or the intel. All heights from CSS. No sound plays from a watched screen.
	// Help me (spec 2026-12-12-help-me): a teammate asking for help wears "Needs help" and comes to the
	// spotlight (?pib= from their alert picks them); there you tap or draw on their screen, and they see
	// it over their game. Marks are pictures only: nothing here sends game input.
	import { onMount } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import { gameName, played, sideName } from '#lib/names.ts';
	import { badgeList, badgeNames } from '#lib/score.ts';
	import Badge from '#lib/Badge.svelte';
	import { ago } from '#lib/alerts.ts';
	import { centreOf } from '#lib/marks.ts';
	import { W as MW, H as MH } from '#lib/hoenn.ts';
	import { icons } from '#lib/icons.ts';
	import { tileWidth } from '#lib/watch.ts';
	import Chat from '#lib/Chat.svelte';
	import Empty from '#lib/Empty.svelte';
	import Party from '#lib/Party.svelte';
	import WatchScreen from '#lib/WatchScreen.svelte';
	import HelpMarks from '#lib/HelpMarks.svelte';
	import { live as liveSocket } from '#lib/live.svelte.ts';
	import { markOf, pointIn, type Point } from '#lib/help.ts';

	const GAP = 10;
	const phone = new MediaQuery('(max-width: 767px)');
	let tiles = $state<brain.WatchTile[] | null>(null);
	let run = $state<brain.Run | null | undefined>(undefined);
	let picked = $state<number | null>(null);
	$effect(() => {
		const p = Number(page.url.searchParams.get('pib')); // a help alert's link: that Pib in the spotlight
		if (p) picked = p;
	});
	let intel = $state<brain.Intel | null>(null);
	let species = $state<brain.DexEntry[]>([]);
	const names = $derived(species.map((e) => e.name));
	let now = $state(Date.now());
	let pane = $state<'chat' | 'intel'>('chat'); // phones: what sits under the screen

	const live = $derived(tiles?.filter((t) => t.online) ?? []);
	// Offline: the spy target first, then teammates as the wall lists them.
	const away = $derived((tiles?.filter((t) => !t.online) ?? []).toSorted((a, b) => +b.spy - +a.spy));
	// The spotlight: the picked one, kept; else today's spy target if they play, else the first
	// teammate who plays, else the spy target, else the first.
	const spyT = $derived(tiles?.find((t) => t.spy));
	const asks = (t: brain.WatchTile) => !t.spy && liveSocket.help[t.pib] !== undefined;
	const focus = $derived(tiles?.find((t) => t.pib === picked) ?? tiles?.find(asks) ?? (spyT?.online ? spyT : (live[0] ?? spyT ?? tiles?.[0])) ?? null);
	// Everyone else, smaller: the spy target first, then who plays, then the rest.
	const wall = $derived([...live, ...away].filter((t) => t.pib !== focus?.pib).toSorted((a, b) => +b.spy - +a.spy || +b.online - +a.online));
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
		const poll = setInterval(() => {
			now = Date.now();
			loadWall();
		}, 20_000);
		return () => clearInterval(poll);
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
		if (t.online) return 'Online';
		if (!t.lastSeen) return 'Never seen';
		const a = ago(t.lastSeen, now);
		return a === 'now' ? 'Seen just now' : `Seen ${a} ago`;
	};
</script>

<svelte:head><title>Watch · Team · PPPPv3</title></svelte:head>

{#snippet badge()}
	<span class="spy-badge"><svg viewBox="0 0 24 24" aria-hidden="true"><path d={icons.watch} /></svg>Spy</span>
{/snippet}

{#snippet tag(t: brain.WatchTile)}
	<i class="dot" class:on={t.online} aria-hidden="true"></i>
	<b class="ink" data-side={t.side} style:color={inkOf(t)}>{t.handle}</b>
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
		{#key t.pib}<WatchScreen pib={t.pib} online={t.online} lastSeen={t.lastSeen} {now} />{/key}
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

{#snippet intelPanel(t: brain.WatchTile)}
	{@const p = intel?.progress}
	<div class="intel">
		<section class="trainer" aria-label="Trainer">
			<b class="tname">{p?.trainer || t.handle}</b>
			<span class="badges" role="group" aria-label="Badges {p?.badges ?? 0} of 8">
				{#each badgeList(intel?.badgeFlags ?? 0) as got, i (i)}<Badge n={i + 1} earned={got} size={32} />{/each}
			</span>
			{#if p}
				<span><small class="label">Dex</small> <b class="num">{p.dexOwned}</b> <span class="muted">owned · {p.dexSeen} seen</span></span>
				<span><small class="label">Time</small> <b class="num">{played(p.playSeconds)}</b></span>
			{/if}
			{#if intel?.score}<span><small class="label">Score</small> <b class="num">{intel.score.score.toLocaleString()}</b> <span class="muted">#{intel.score.rank}</span></span>{/if}
			{#if p}<span class="muted upd">Updated {ago(p.updatedAt, now) === 'now' ? 'just now' : `${ago(p.updatedAt, now)} ago`}</span>{/if}
		</section>
		<section class="party-s" aria-labelledby="party-h">
			<h2 id="party-h">Party <small class="muted">{p?.party.length ?? 0} of 6</small></h2>
			<Party party={p?.party ?? []} {species} empty={intel ? 'No Pokémon yet.' : 'Loading…'} full />
		</section>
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
			<h2 id="today-h">Since the tick</h2>
			{#if intel}
				{@const d = intel.today}
				{#if d.catches.length + d.badges.length + d.tipped.length === 0}
					<p class="muted">Nothing yet today.</p>
				{:else}
					<ul class="today">
						{#if d.catches.length}
							<li>
								<span class="label">Caught</span>
								<span class="mons">{#each d.catches as n, i (i)}<img src={brain.dexSprite(n)} alt={names[n - 1] || `No. ${n}`} title={names[n - 1] || `No. ${n}`} width="36" height="36" />{/each}</span>
							</li>
						{/if}
						{#if d.badges.length}<li><span class="label">Badges</span><span class="chips">{#each d.badges as b (b)}<span class="chip badge-chip"><Badge n={b} size={20} />{badgeNames[b - 1]} Badge</span>{/each}</span></li>{/if}
						{#if d.tipped.length}<li><span class="label">Tipped</span><span class="chips">{#each d.tipped as z (z)}<span class="chip" data-side={t.side}>{z}</span>{/each}</span></li>{/if}
					</ul>
				{/if}
			{/if}
		</section>
	</div>
{/snippet}

<main class="watch">
	<div class="left">
	<header class="head">
		<nav class="seg" aria-label="Team">
			<a href="/team" aria-current={page.url.pathname === '/team' ? 'page' : undefined}>Members</a>
			<a href="/team/watch" aria-current={page.url.pathname === '/team/watch' ? 'page' : undefined}>Watch</a>
		</nav>
		<h1>Watch</h1>
		<p class="muted sub">
			{#if tiles}{live.length} live of {tiles.length}{#if tiles.some((t) => t.spy)}{' · '}today's spy target in their colour{/if}{/if}
		</p>
	</header>

	{#if run === null}
		<Empty icon={icons.watch} title="No team yet" line="Pick a cartridge to join a side, then watch your teammates play." label="Start a run" href="/start" />
	{:else if tiles && tiles.length === 0}
		<Empty icon={icons.watch} title="Nobody to watch yet" line="Your teammates' screens show here once they join; a spy target comes with the daily tick." label="Back to Play" href="/play" />
	{:else if tiles}
			{#if phone.current}
				<section class="phone" aria-label="Screens">
					<div class="strip" role="tablist" aria-label="Pick a screen">
						{#each [...live, ...away].toSorted((a, b) => +b.spy - +a.spy) as t (t.pib)}
							<button role="tab" aria-selected={focus?.pib === t.pib} class:spy={t.spy} data-side={t.spy ? t.side : null} onclick={() => (picked = t.pib)}>
								<i class="dot" class:on={t.online} aria-hidden="true"></i>{t.handle}{#if t.spy}{@render badge()}{:else if asks(t)}<span class="help-tag">Help</span>{/if}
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
								<span class="who">{@render tag(t)}</span>
								<span class="muted small">{sideName[t.side]} · {gameName[t.game]} · {seen(t)}</span>
							</div>
							{@render bar(t)}
							<div class="fit">{@render screen(t)}</div>
							{@render intelPanel(t)}
						</article>
					{/if}
					{#if wall.length}
						<ul class="wall" aria-label="Everyone else" style:--tw="calc({tileWidth(wall.length, GAP)} - 1px)" style:--gap="{GAP}px">
							{#each wall as t (t.pib)}
								<li class="tile" class:spy={t.spy} data-side={t.spy ? t.side : null}>
									<button type="button" onclick={() => (picked = t.pib)} aria-label="Watch {t.handle}">
										<WatchScreen pib={t.pib} online={t.online} lastSeen={t.lastSeen} {now} />
									</button>
									{#if t.spy}<span class="corner">{@render badge()}</span>{:else if asks(t)}<span class="corner help-tag">Needs help</span>{/if}
									<span class="over"><i class="dot" class:on={t.online} aria-hidden="true"></i><b class="ink" data-side={t.side} style:color={inkOf(t)}>{t.handle}</b><small>{t.spy ? 'Spy target' : gameName[t.game]}</small></span>
								</li>
							{/each}
						</ul>
					{/if}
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
		align-items: center;
		gap: 1rem;
		min-width: 0;
	}
	.head h1 {
		font-size: 1.35rem;
	}
	.sub {
		margin: 0;
		font-size: 0.85rem;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.chat {
		flex: 0 0 clamp(300px, 24vw, 600px);
	}
	.screens {
		flex: 1;
		min-height: 0;
		display: grid;
		grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
		grid-template-rows: minmax(0, 1fr);
		gap: 1rem;
	}
	.phone {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}
	/* The live wall: a size container; each tile as wide as tileWidth allows for this many. */
	.wall {
		flex: 1;
		min-height: 0;
		container-type: size;
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		align-content: center;
		align-items: flex-start;
		justify-content: center;
		gap: var(--gap);
	}
	.tile {
		position: relative;
		width: var(--tw);
		border-radius: 10px;
		outline: 1px solid var(--border);
	}
	.tile button {
		display: block;
		width: 100%;
		padding: 0;
		border: 0;
		background: none;
		cursor: pointer;
		border-radius: 8px;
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
	/* The spy target: a thick frame in their side's colour with a glow, live or not, and an eye
	   badge (px sizes: it reads the same on a 120px tile as on the spotlight). */
	.tile.spy,
	.spot.spy,
	.one.spy {
		outline: 4px solid var(--accent);
		outline-offset: 0;
		border-color: var(--accent);
		box-shadow: 0 0 22px 4px color-mix(in srgb, var(--accent) 55%, transparent);
	}
	.tile.spy {
		z-index: 1;
	}
	.spy-badge {
		flex: none;
		display: inline-flex;
		align-items: center;
		gap: 4px;
		padding: 2px 8px 2px 6px;
		border-radius: 999px;
		background: var(--accent);
		color: var(--accent-ink, #111);
		font-size: 12px;
		line-height: 16px;
		font-weight: 800;
		text-transform: uppercase;
		letter-spacing: 0.05em;
		box-shadow: 0 1px 4px rgb(0 0 0 / 0.5);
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
		padding: 2px 8px;
		border-radius: 999px;
		background: var(--gold);
		color: #1b180e;
		font-size: 12px;
		line-height: 16px;
		font-weight: 800;
		text-transform: uppercase;
		letter-spacing: 0.05em;
		box-shadow: 0 1px 4px rgb(0 0 0 / 0.5);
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
		border-radius: 8px;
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
		border-radius: 8px;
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
	.tile.spy .over small {
		color: var(--accent);
		font-weight: 700;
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
		padding: 12px;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	/* The intel: the trainer strip, the party, then where and since the tick side by side. */
	.spot .intel {
		flex: 1;
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		align-content: start;
		gap: 12px 18px;
	}
	.spot .trainer,
	.spot .party-s {
		grid-column: 1 / -1;
	}
	/* As wide as the column, at most ~62% of its height, and always ~460px left for the intel. */
	.fit > :global(*) {
		width: min(100cqw, 100cqh * 0.62 * 1.5, (100cqh - 460px) * 1.5);
	}
	.intel {
		min-width: 0;
		min-height: 0;
		overflow: hidden;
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
	.intel h2 small {
		font-size: 13px;
		font-weight: 500;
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
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.tname {
		font-size: 16px;
		color: var(--accent);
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
		border-radius: 8px;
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

	/* Phones: the strip, one screen, then the chat or the intel; all inside the viewport. */
	@media (max-width: 767px) {
		.watch {
			padding: 0.6rem 0.75rem 0.75rem;
			gap: 0.5rem;
		}
		.head h1 {
			position: absolute;
			width: 1px;
			height: 1px;
			overflow: hidden;
			clip-path: inset(50%);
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
		.strip button {
			flex: none;
			display: inline-flex;
			align-items: center;
			gap: 6px;
			height: 32px;
			padding: 0 12px;
			border-radius: 999px;
			border: 1px solid var(--border);
			background: var(--panel);
			color: var(--text);
			font: inherit;
			font-size: 0.82rem;
			font-weight: 600;
		}
		.strip button[aria-selected='true'] {
			border-color: var(--accent-tint);
			background: var(--accent-soft, var(--sunk));
		}
		.strip button.spy {
			border: 2px solid var(--accent);
			color: var(--accent);
			box-shadow: 0 0 10px 1px color-mix(in srgb, var(--accent) 45%, transparent);
		}
		.one {
			position: relative;
			flex: none;
			border-radius: 10px;
		}
		.panes {
			flex: none;
			align-self: flex-start;
		}
		.pane {
			flex: 1;
		}
		.pane .intel {
			padding: 10px;
			gap: 8px;
		}
		.pane .mini {
			width: 120px;
		}
		.pane .intel {
			gap: 8px;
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
</style>
