<script lang="ts">
	// Team watch (spec 2026-12-10-team-watch), the Team page's Watch tab (/watch leads here): your teammates' screens live and read only, then today's
	// spy target in the other side's colour, the chat beside them (v2's /admin/watch). Picking a screen
	// enlarges it with their party, where they are and what they did since the tick. Phones: one
	// screen at a time, a strip to switch, the chat below. No sound plays from a watched screen.
	import { onMount } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import { ago } from '#lib/alerts.ts';
	import { centreOf } from '#lib/marks.ts';
	import { W as MW, H as MH } from '#lib/hoenn.ts';
	import { icons } from '#lib/icons.ts';
	import Chat from '#lib/Chat.svelte';
	import Empty from '#lib/Empty.svelte';
	import Party from '#lib/Party.svelte';
	import WatchScreen from '#lib/WatchScreen.svelte';

	const phone = new MediaQuery('(max-width: 767px)');
	let tiles = $state<brain.WatchTile[] | null>(null);
	let run = $state<brain.Run | null | undefined>(undefined);
	let picked = $state<number | null>(null);
	let intel = $state<brain.Intel | null>(null);
	let names = $state<string[]>([]);
	let now = $state(Date.now());

	// Phones always show one screen: the picked one, else the first.
	const focus = $derived(tiles?.find((t) => t.pib === picked) ?? (phone.current ? tiles?.[0] : undefined) ?? null);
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

	const status = (t: brain.WatchTile) => {
		if (t.online) return 'Online';
		if (!t.lastSeen) return 'Offline';
		const a = ago(t.lastSeen, now);
		return a === 'now' ? 'Seen just now' : `Seen ${a} ago`;
	};
</script>

<svelte:head><title>Watch · Team · PPPPv3</title></svelte:head>

{#snippet caption(t: brain.WatchTile)}
	<span class="who">
		<i class="dot" class:on={t.online} aria-hidden="true"></i>
		<b class="ink" data-side={t.side}>{t.handle}</b>
		{#if t.spy}<span class="spy" data-side={t.side}>Spy</span>{/if}
	</span>
	<span class="meta muted">{sideName[t.side]} · {gameName[t.game]} · {status(t)}</span>
{/snippet}

<main class="watch">
	<nav class="seg tabs" aria-label="Team">
		<a href="/team" aria-current={page.url.pathname === '/team' ? 'page' : undefined}>Members</a>
		<a href="/team/watch" aria-current={page.url.pathname === '/team/watch' ? 'page' : undefined}>Watch</a>
	</nav>
	<header>
		<h1>Watch</h1>
		<p class="muted">Your side's screens, live and read only{#if tiles?.some((t) => t.spy)}, and today's spy target{/if}.</p>
	</header>

	{#if run === null}
		<Empty icon={icons.watch} title="No team yet" line="Pick a cartridge to join a side, then watch your teammates play." label="Start a run" href="/start" />
	{:else if tiles}
		<div class="layout">
			<section class="screens" aria-label="Screens">
				{#if tiles.length === 0}
					<Empty icon={icons.watch} title="Nobody to watch yet" line="Your teammates' screens show here once they join; a spy target comes with the daily tick." label="Back to Play" href="/play" />
				{:else}
					{#if phone.current}
						<div class="strip" role="tablist" aria-label="Pick a screen">
							{#each tiles as t (t.pib)}
								<button role="tab" aria-selected={focus?.pib === t.pib} class:spy={t.spy} data-side={t.spy ? t.side : null} onclick={() => (picked = t.pib)}>
									<i class="dot" class:on={t.online} aria-hidden="true"></i>{t.handle}{#if t.spy}<small>Spy</small>{/if}
								</button>
							{/each}
						</div>
					{/if}
					{#if focus}
						{@const t = focus}
						<article class="focus win" class:spy={t.spy} data-side={t.spy ? t.side : null}>
							<div class="big">
								<div class="cap">
									{@render caption(t)}
									{#if !phone.current}<button type="button" class="back" onclick={() => (picked = null)}>All screens</button>{/if}
								</div>
								{#key t.pib}<WatchScreen pib={t.pib} online={t.online} lastSeen={t.lastSeen} {now} />{/key}
							</div>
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
														<span class="mons">{#each d.catches as n, i (i)}<img src={brain.dexSprite(n)} alt={names[n - 1] || `No. ${n}`} title={names[n - 1] || `No. ${n}`} width="32" height="32" />{/each}</span>
													</li>
												{/if}
												{#if d.badges.length}<li><span class="label">Badges</span><span>{d.badges.map((b) => `Badge ${b}`).join(', ')}</span></li>{/if}
												{#if d.tipped.length}<li><span class="label">Tipped</span><span>{d.tipped.join(', ')}</span></li>{/if}
											</ul>
										{/if}
									{/if}
								</section>
							</div>
						</article>
					{:else}
						<ul class="wall">
							{#each tiles as t (t.pib)}
								<li class="tile win" class:spy={t.spy} data-side={t.spy ? t.side : null}>
									<button type="button" onclick={() => (picked = t.pib)} aria-label="Watch {t.handle}">
										<WatchScreen pib={t.pib} online={t.online} lastSeen={t.lastSeen} {now} />
									</button>
									<div class="cap">{@render caption(t)}</div>
								</li>
							{/each}
						</ul>
					{/if}
				{/if}
			</section>
			<aside class="chat win" aria-label="Chat"><Chat /></aside>
		</div>
	{/if}
</main>

<style>
	.tabs {
		align-self: flex-start;
	}
	.watch {
		/* main's own width, as Members: the tabs stay put when switching */
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}
	header p {
		margin: 4px 0 0;
		font-size: 0.9rem;
	}
	.layout {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(300px, 360px);
		gap: 1rem;
		align-items: start;
	}
	.wall {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 300px), 1fr));
		gap: 12px;
	}
	.tile {
		padding: 10px;
		display: flex;
		flex-direction: column;
		gap: 8px;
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
	.tile button:focus-visible,
	.back:focus-visible,
	.strip button:focus-visible {
		outline: 3px solid var(--accent-tint);
		outline-offset: 2px;
	}
	/* The spy target: framed in the other side's colour. */
	.spy.win {
		border-color: var(--accent);
		box-shadow: 0 0 0 1px var(--accent), 0 8px 24px -12px color-mix(in srgb, var(--accent) 60%, transparent);
	}
	.cap {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 2px 10px;
		min-width: 0;
	}
	.who {
		display: inline-flex;
		align-items: center;
		gap: 6px;
	}
	.meta {
		font-size: 0.78rem;
	}
	.dot {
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
	.spy:not(.win, button) {
		padding: 1px 7px;
		border-radius: 999px;
		background: var(--accent);
		color: var(--accent-ink, #111);
		font-size: 0.68rem;
		font-weight: 800;
		text-transform: uppercase;
		letter-spacing: 0.04em;
	}
	.focus {
		display: grid;
		grid-template-columns: minmax(0, 3fr) minmax(260px, 2fr);
		gap: 1rem;
		align-items: start;
	}
	.big {
		display: flex;
		flex-direction: column;
		gap: 8px;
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
		display: flex;
		flex-direction: column;
		gap: 14px;
		min-width: 0;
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
		width: 168px;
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
	}
	.today .label {
		width: 4.5rem;
		flex: none;
	}
	.mons {
		display: flex;
		flex-wrap: wrap;
	}
	.mons img {
		image-rendering: pixelated;
	}
	.chat {
		position: sticky;
		top: 1rem;
		height: calc(100svh - 13rem); /* level with the screens' top, clear of the bottom (the war strip, the tabs and the title above) */
		height: calc(100dvh - 13rem);
		min-height: 420px;
		max-height: 760px;
		box-sizing: border-box;
		padding: 0;
		overflow: hidden;
		display: flex;
		flex-direction: column;
	}
	@media (max-width: 1100px) {
		.focus {
			grid-template-columns: minmax(0, 1fr);
		}
	}
	@media (max-width: 767px) {
		.layout {
			grid-template-columns: minmax(0, 1fr);
		}
		.focus {
			padding: 10px;
		}
		.strip {
			display: flex;
			gap: 6px;
			overflow-x: auto;
			padding-bottom: 8px;
			scrollbar-width: none;
		}
		.strip button {
			flex: none;
			display: inline-flex;
			align-items: center;
			gap: 6px;
			height: 34px;
			padding: 0 12px;
			border-radius: 999px;
			border: 1px solid var(--border);
			background: var(--panel);
			color: var(--text);
			font: inherit;
			font-size: 0.85rem;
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
		.chat {
			position: static;
			height: 70svh;
			height: 70dvh;
		}
	}
</style>
