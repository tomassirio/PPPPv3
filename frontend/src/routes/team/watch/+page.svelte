<script lang="ts">
	// Team watch (spec 2026-12-10-team-watch), the Team page's Watch tab (/watch leads here). The page
	// never scrolls (only the chat's lines do): the live screens fill the wall and shrink to fit,
	// however many (tileWidth); offline teammates are small cards below them; today's spy target is
	// always there, live or as a card in the other side's colour; the chat runs the full height.
	// Picking a screen or a card opens it in the wall's place with their party, where they are and
	// what they did since the tick. Phones: a strip to switch, one screen, then the chat or the intel.
	// All heights from CSS. No sound plays from a watched screen.
	import { onMount } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import { ago } from '#lib/alerts.ts';
	import { centreOf } from '#lib/marks.ts';
	import { W as MW, H as MH } from '#lib/hoenn.ts';
	import { icons } from '#lib/icons.ts';
	import { tileWidth } from '#lib/watch.ts';
	import Chat from '#lib/Chat.svelte';
	import Empty from '#lib/Empty.svelte';
	import Party from '#lib/Party.svelte';
	import WatchScreen from '#lib/WatchScreen.svelte';

	const GAP = 10;
	const phone = new MediaQuery('(max-width: 767px)');
	let tiles = $state<brain.WatchTile[] | null>(null);
	let run = $state<brain.Run | null | undefined>(undefined);
	let picked = $state<number | null>(null);
	let intel = $state<brain.Intel | null>(null);
	let names = $state<string[]>([]);
	let now = $state(Date.now());
	let pane = $state<'chat' | 'intel'>('chat'); // phones: what sits under the screen

	const live = $derived(tiles?.filter((t) => t.online) ?? []);
	// Offline: the spy target first, then teammates as the wall lists them.
	const away = $derived((tiles?.filter((t) => !t.online) ?? []).toSorted((a, b) => +b.spy - +a.spy));
	// Phones always show one screen: the picked one, else the first live, else the first.
	const focus = $derived(tiles?.find((t) => t.pib === picked) ?? (phone.current ? (live[0] ?? away[0]) : undefined) ?? null);
	// Under a focused screen, everyone else as a card (the live ones too), the spy target first.
	const cards = $derived(focus ? [...live, ...away].filter((t) => t.pib !== focus.pib).toSorted((a, b) => +b.spy - +a.spy) : away);
	const zoneAt = $derived(intel?.zone ? centreOf(intel.zone.id) : undefined);

	const loadWall = () => brain.watchWall().then((t) => (tiles = t), () => {});
	onMount(() => {
		brain.run().then((r) => (run = r), () => (run = null));
		loadWall();
		brain.dex().then((d) => (names = d.species.map((e) => e.name)), () => {});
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

	const seen = (t: brain.WatchTile) => {
		if (t.online) return 'Online';
		if (!t.lastSeen) return 'Never seen';
		const a = ago(t.lastSeen, now);
		return a === 'now' ? 'Seen just now' : `Seen ${a} ago`;
	};
</script>

<svelte:head><title>Watch · Team · PPPPv3</title></svelte:head>

{#snippet tag(t: brain.WatchTile)}
	<i class="dot" class:on={t.online} aria-hidden="true"></i>
	<b class="ink" data-side={t.side}>{t.handle}</b>
	{#if t.spy}<span class="spy-tag" data-side={t.side}>Spy</span>{/if}
{/snippet}

{#snippet card(t: brain.WatchTile)}
	<button type="button" class="card" class:spy={t.spy} class:on={focus?.pib === t.pib} data-side={t.spy ? t.side : null} onclick={() => (picked = t.pib)}>
		<span class="thumb">{#if t.lastSeen}<img src={brain.watchLast(t.pib, Date.parse(t.lastSeen))} alt="" />{/if}</span>
		<span class="card-text">
			<span class="who">{@render tag(t)}</span>
			<small class="muted">{gameName[t.game]} · {seen(t)}</small>
		</span>
	</button>
{/snippet}

{#snippet intelPanel(t: brain.WatchTile)}
	<div class="intel">
		<section aria-labelledby="party-h">
			<h2 id="party-h">Party</h2>
			<Party party={intel?.progress?.party ?? []} {names} empty={intel ? 'No Pokémon yet.' : 'Loading…'} />
		</section>
		<section aria-labelledby="where-h">
			<h2 id="where-h">Where</h2>
			<div class="where">
				<div class="mini" style:--w={MW} style:--h={MH} aria-hidden="true">
					<img src={brain.regionMap} alt="" />
					{#if zoneAt}<i class="mark" data-side={t.side} style:left="{((zoneAt.x + 0.5) / MW) * 100}%" style:top="{((zoneAt.y + 0.5) / MH) * 100}%"></i>{/if}
				</div>
				<p>{#if intel?.zone}<a href="/turf/{intel.zone.id}">{intel.zone.name}</a>{:else if intel}<span class="muted">Off the map</span>{/if}</p>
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
								<span class="mons">{#each d.catches.slice(0, 12) as n, i (i)}<img src={brain.dexSprite(n)} alt={names[n - 1] || `No. ${n}`} title={names[n - 1] || `No. ${n}`} width="32" height="32" />{/each}{#if d.catches.length > 12}<small class="muted">+{d.catches.length - 12}</small>{/if}</span>
							</li>
						{/if}
						{#if d.badges.length}<li><span class="label">Badges</span><span>{d.badges.map((b) => `Badge ${b}`).join(', ')}</span></li>{/if}
						{#if d.tipped.length}<li><span class="label">Tipped</span><span class="clip">{d.tipped.join(', ')}</span></li>{/if}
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
								<i class="dot" class:on={t.online} aria-hidden="true"></i>{t.handle}{#if t.spy}<small>Spy</small>{/if}
							</button>
						{/each}
					</div>
					{#if focus}
						<div class="one" class:spy={focus.spy} data-side={focus.spy ? focus.side : null}>
							{#key focus.pib}<WatchScreen pib={focus.pib} online={focus.online} lastSeen={focus.lastSeen} {now} />{/key}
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
						<article class="focus win" class:spy={t.spy} data-side={t.spy ? t.side : null}>
							<div class="big">
								<div class="cap">
									<span class="who">{@render tag(t)}</span>
									<span class="muted small">{sideName[t.side]} · {gameName[t.game]} · {seen(t)}</span>
									<button type="button" class="back" onclick={() => (picked = null)}>All screens</button>
								</div>
								<div class="fit">{#key t.pib}<WatchScreen pib={t.pib} online={t.online} lastSeen={t.lastSeen} {now} />{/key}</div>
							</div>
							{@render intelPanel(t)}
						</article>
					{:else if live.length}
						<ul class="wall" style:--tw="calc({tileWidth(live.length, GAP)} - 1px)" style:--gap="{GAP}px">
							{#each live as t (t.pib)}
								<li class="tile" class:spy={t.spy} data-side={t.spy ? t.side : null}>
									<button type="button" onclick={() => (picked = t.pib)} aria-label="Watch {t.handle}">
										<WatchScreen pib={t.pib} online={t.online} lastSeen={t.lastSeen} {now} />
									</button>
									<span class="over">{@render tag(t)}<small>{gameName[t.game]}</small></span>
								</li>
							{/each}
						</ul>
					{:else}
						<p class="quiet muted">Nobody on your side is playing right now. Their last frames are below.</p>
					{/if}
					{#if cards.length}
						<ul class="away" aria-label={focus ? 'Everyone else' : 'Not playing'}>
							{#each cards as t (t.pib)}<li>{@render card(t)}</li>{/each}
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
		flex: 0 0 clamp(300px, 26vw, 380px);
	}
	.screens,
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
	.quiet {
		flex: 1;
		display: grid;
		place-items: center;
		margin: 0;
	}
	/* Not playing: small cards, wrapped; a thumbnail of the last frame.
	   ponytail: every card shown, the wall shrinks for them; past ~40 teammates they need a fold. */
	.away {
		flex: none;
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
		gap: 6px;
	}
	.card {
		width: 100%;
		display: flex;
		justify-content: flex-start;
		align-items: center;
		gap: 8px;
		padding: 4px 8px 4px 4px;
		border: 1px solid var(--border);
		border-radius: 9px;
		background: var(--panel);
		color: var(--text);
		font: inherit;
		text-align: left;
		cursor: pointer;
	}
	.card:hover,
	.card.on {
		border-color: var(--accent-tint);
	}
	.thumb {
		flex: none;
		width: 48px;
		height: 32px;
		border-radius: 4px;
		overflow: hidden;
		background: #0b0d12;
	}
	.thumb img {
		width: 100%;
		height: 100%;
		display: block;
		image-rendering: pixelated;
		filter: grayscale(1) brightness(0.6);
	}
	.card-text {
		min-width: 0;
		display: flex;
		flex-direction: column;
		font-size: 0.82rem;
	}
	.card-text small {
		font-size: 0.7rem;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.who {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-width: 0;
	}
	/* The spy target: framed in the other side's colour. */
	.tile.spy,
	.card.spy,
	.focus.spy,
	.one.spy {
		outline: 2px solid var(--accent);
		border-color: var(--accent);
		box-shadow: 0 8px 24px -12px color-mix(in srgb, var(--accent) 60%, transparent);
	}
	.spy-tag {
		padding: 1px 7px;
		border-radius: 999px;
		background: var(--accent);
		color: var(--accent-ink, #111);
		font-size: 0.66rem;
		font-weight: 800;
		text-transform: uppercase;
		letter-spacing: 0.04em;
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
	.focus {
		flex: 1;
		min-height: 0;
		padding: 12px;
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(280px, 340px);
		gap: 1rem;
	}
	.big {
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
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
		flex: 1;
		min-height: 0;
		container-type: size;
		display: grid;
		place-items: center;
	}
	.fit > :global(*) {
		width: min(100cqw, 100cqh * 1.5);
	}
	.back {
		margin-left: auto;
		height: 30px;
		padding: 0 12px;
		border-radius: 999px;
		border: 1px solid var(--border);
		background: transparent;
		color: var(--text);
		font: inherit;
		font-size: 0.8rem;
		cursor: pointer;
	}
	.intel {
		min-width: 0;
		min-height: 0;
		overflow: hidden;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.intel h2 {
		margin-bottom: 6px;
	}
	.intel p {
		margin: 0;
	}
	.where {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.mini {
		position: relative;
		flex: none;
		width: 150px;
		aspect-ratio: var(--w) / var(--h);
		border-radius: 6px;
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
		width: 10px;
		height: 10px;
		margin: -5px 0 0 -5px;
		border-radius: 50%;
		background: var(--accent);
		box-shadow: 0 0 0 2px #fff, 0 0 10px 2px var(--accent);
	}
	.today {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 0.85rem;
	}
	.today li {
		display: flex;
		align-items: center;
		gap: 10px;
		min-width: 0;
	}
	.today .label {
		width: 4.5rem;
		flex: none;
	}
	.mons {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
	}
	.mons img {
		image-rendering: pixelated;
	}
	.clip {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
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
			border-color: var(--accent);
		}
		.strip small {
			color: var(--accent);
			font-size: 0.65rem;
			font-weight: 800;
			text-transform: uppercase;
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
			width: 110px;
		}
	}
</style>
