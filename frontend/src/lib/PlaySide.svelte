<script lang="ts">
	// /play's right column (spec 2026-12-22-play-panels): four panels that fold to a bar. The dynamic one
	// (move learning, a battle, a link session, else where you are), your run, the chat log and the
	// standings. Their places are calc()s in the CSS below: folding moves them with a transition and
	// nothing is measured.
	import { untrack } from 'svelte';
	import { flip } from 'svelte/animate';
	import { prefersReducedMotion } from 'svelte/motion';
	import * as brain from '#lib/api.ts';
	import Asks from '#lib/Asks.svelte';
	import Avatar from '#lib/Avatar.svelte';
	import BattleAdvice from '#lib/BattleAdvice.svelte';
	import BattleFoe from '#lib/BattleFoe.svelte';
	import Chat from '#lib/Chat.svelte';
	import Ball from '#lib/Ball.svelte';
	import FoldPanel, { INK_COVERS } from '#lib/FoldPanel.svelte';
	import HereCard from '#lib/HereCard.svelte';
	import LinkCard from '#lib/LinkCard.svelte';
	import MoveLearning from '#lib/MoveLearning.svelte';
	import RunCard from '#lib/RunCard.svelte';
	import WhatNow from '#lib/WhatNow.svelte';
	import { ago, badge } from '#lib/alerts.ts';
	import type { ChatAt, ChatEvent } from '#lib/chat.ts';
	import { hpBar } from '#lib/foe.ts';
	import { folds } from '#lib/folds.svelte.ts';
	import { learnTitle } from '#lib/learn.ts';
	import { live } from '#lib/live.svelte.ts';
	import { whereLine } from '#lib/score.ts';
	import { inkOf } from '#lib/tones.svelte.ts';
	import { holderChip, verdict } from '#lib/turf.ts';

	let {
		turf,
		standing,
		run,
		share,
		nuz,
		nuzKind,
		now,
		session,
		linkedWith,
		mePib,
		onlink,
		onunplug,
		row,
		card,
		progress,
		scores,
		chatLink,
		events,
		lastLine,
		unread,
		askDock = $bindable()
	}: {
		turf: brain.Turf | null;
		standing: { zone: string; off: boolean } | null;
		run: brain.Run | null;
		share: brain.Shares | null;
		nuz: string;
		nuzKind?: string;
		now: number;
		session: brain.LinkSession | null;
		linkedWith: string;
		mePib: number | null;
		onlink: () => void;
		onunplug: () => void;
		row: brain.ScoreRow | null;
		card: brain.TrainerCard | null;
		progress: brain.Progress | null;
		scores: brain.ScoreRow[];
		chatLink: ChatAt | null;
		events: ChatEvent[];
		lastLine: brain.Line | null;
		unread: number;
		askDock?: HTMLElement;
	} = $props();

	const zone = $derived(turf && standing ? (turf.zones.find((z) => z.id === standing.zone) ?? null) : null);
	const foe = $derived(live.foe?.foes?.[0]);

	// The dynamic panel's kind: move learning, a battle's foe, advice alone, a link session, else here.
	type Kind = 'learn' | 'foe' | 'advice' | 'link' | 'here';
	const kind = $derived<Kind>(
		live.learn ? 'learn' : foe ? 'foe' : live.battle?.on && (live.battle.mons?.length || live.battle.catch) ? 'advice' : session ? 'link' : 'here'
	);
	const tints: Record<Exclude<Kind, 'here'>, string> = { learn: 'var(--gold)', foe: '#8d7a6b', advice: '#8d7a6b', link: '#4f8df5' };
	const holder = $derived(zone && !standing?.off ? holderChip(zone).side : null);
	const tint = $derived(kind === 'here' ? (holder ? `var(--${holder})` : 'var(--border-strong)') : tints[kind]);
	// Another kind: ink crosses the panel (FoldPanel) and the content changes while it covers it.
	let shown = $state<Kind>(untrack(() => kind));
	let sweep = $state(0);
	$effect(() => {
		const next = kind;
		if (next === untrack(() => shown)) return;
		if (prefersReducedMotion.current) {
			shown = next;
			return;
		}
		untrack(() => sweep++);
		const t = setTimeout(() => (shown = next), INK_COVERS);
		return () => clearTimeout(t);
	});

	// The top 7, or the top 6 and you when you are lower.
	const board = $derived(row && row.rank > 7 ? [...scores.slice(0, 6), row] : scores.slice(0, 7));
	const best = $derived(Math.max(1, scores[0]?.score ?? 1));
	const gapLine = $derived.by(() => {
		if (!row) return scores[0] ? `${scores[0].name} leads with ${scores[0].score}` : 'Nobody on the board yet';
		const i = scores.findIndex((r) => r.pib === row.pib);
		const other = scores[i > 0 ? i - 1 : 1];
		if (!other) return `#${row.rank}`;
		const d = Math.abs(other.score - row.score);
		return `#${row.rank}, ${d === 0 ? 'level with' : i > 0 ? `${d} behind` : `${d} ahead of`} ${other.name}`;
	});
	// The newest thing in the log, for its folded bar.
	const latest = $derived.by(() => {
		const e = events.reduce<ChatEvent | null>((a, b) => (!a || Date.parse(b.at) > Date.parse(a.at) ? b : a), null);
		if (lastLine && (!e || Date.parse(lastLine.at) >= Date.parse(e.at))) return lastLine.system ? lastLine.text : `${lastLine.from.handle}: ${lastLine.text}`;
		return e?.text ?? 'Nothing said yet';
	});
</script>

<section class="side frame-room" aria-label="Your panels">
	<Asks bind:dock={askDock} />
	<WhatNow />
	<div class="stack" class:dyn={folds.dyn} class:run={folds.run} class:chat={folds.chat} class:rank={folds.rank}>
		<FoldPanel id="dyn" label="where you are" {tint} {sweep} back={kind === 'here'}>
			{#snippet mark()}
				{#if kind === 'foe' || kind === 'advice'}<Ball id={4} size={84} />
				{:else if kind === 'here' && holder}<img src="/ui/{holder}-emblem.svg" alt="" width="96" height="96" />
				{:else}
					<svg width="72" height="72" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
						{#if kind === 'learn'}<path d="M12 3l2.7 5.6 6.1.8-4.5 4.2 1.2 6.1L12 16.7l-5.5 3 1.2-6.1L3.2 9.4l6.1-.8Z" />
						{:else if kind === 'link'}<path d="M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7" />
						{:else}<path d="M12 21s7-5.5 7-11a7 7 0 1 0-14 0c0 5.5 7 11 7 11Z" /><circle cx="12" cy="10" r="2.5" />{/if}
					</svg>
				{/if}
			{/snippet}
			{#snippet summary()}
				{#if live.learn?.newMove && live.learn.mon}<b>{learnTitle(live.learn.mon)} wants to learn {live.learn.newMove.name}</b>
				{:else if foe}<img class="pi" src={brain.dexSprite(foe.dex)} alt="" width="32" height="32" /><b>{live.foe?.wild ? 'Wild ' : ''}{foe.name}, Lv {foe.level}</b><span class="cut num">HP {hpBar(foe).pct}%</span>
				{:else if kind === 'advice'}<b>Battle advice</b>
				{:else if session}<b>Linked</b><span class="cut">with {linkedWith}</span>
				{:else if zone}
					{@const v = verdict(zone)}
					{#if holder}<img src="/ui/{holder}-emblem.svg" alt="" width="22" height="22" />{/if}
					<b>{zone.name}</b><span class="cut">{standing?.off ? 'Not a turf zone' : nuz || `${v.short}, ${v.rest}`}</span>
				{:else}<b>Where you are</b><span class="cut">Waiting for your game…</span>{/if}
			{/snippet}
			{#key shown === 'here' ? `here:${zone?.id}` : shown}
				<div class="land" class:leaving={kind !== shown} class:back={kind === 'here'}>
					{#if shown === 'learn'}<MoveLearning mode="card" />
					{:else if shown === 'foe'}<BattleFoe mode="card" />
					{:else if shown === 'advice'}<div class="alone"><BattleAdvice bare /></div>
					{:else if shown === 'link'}
						{#if session}<LinkCard {session} me={mePib} {now} onopen={onlink} {onunplug} />{/if}
					{:else}<HereCard {turf} {standing} {run} {share} {nuz} {nuzKind} {now} />{/if}
				</div>
			{/key}
		</FoldPanel>

		<FoldPanel id="run" label="your run">
			{#snippet summary()}
				<b>Your run</b>
				<span class="cut num">{row ? `Grade ${row.grade}, ${row.score} points` : 'No score yet'}{progress ? `, ${progress.badges} of 8 badges` : ''}</span>
			{/snippet}
			<RunCard {run} {row} {card} {progress} />
		</FoldPanel>

		<FoldPanel id="chat" label="chat">
			{#snippet summary()}
				<b>Chat</b>{#key latest}<span class="cut roll">{latest}</span>{/key}
				{#if unread}<span class="count num" aria-label="{unread} unread">{badge(unread)}</span>{/if}
			{/snippet}
			<Chat at={chatLink} {events} />
		</FoldPanel>

		<FoldPanel id="rank" label="standings">
			{#snippet summary()}<b>Standings</b>{#key gapLine}<span class="cut roll">{gapLine}</span>{/key}{/snippet}
			<h2>Standings</h2>
			<ol class="board">
				{#each board as r (r.pib)}
					<li animate:flip={{ duration: prefersReducedMotion.current ? 0 : 480 }} class:after={r.rank > 7}>
						<a class:me={r.pib === mePib} href="/trainer/{r.pib}" data-side={r.side} title="{r.title}, +{r.week} this week, {whereLine(r.where, now)}">
							<span class="pos num">{r.rank}</span>
							<span class="face"><Avatar name={r.name} picture={r.picture} /></span>
							<span class="who">
								<b style:color={inkOf(r)}>{r.name}</b>
								<small><i class:online={r.where.online}></i><span class="place">{r.where.zone || 'Off the map'}</span><span class="seen">{r.where.online ? 'playing' : ago(r.where.at, now)}</span></small>
								<span class="bar"><span style:transform="scaleX({r.score / best})"></span></span>
							</span>
							<b class="pts num">{r.score}</b>
						</a>
					</li>
				{:else}
					<li class="muted none">No trainers on the board yet.</li>
				{/each}
			</ol>
			<a class="all" href="/scoreboard">Full scoreboard</a>
		</FoldPanel>
	</div>
</section>

<style>
	.side {
		container-type: inline-size;
		min-width: 0;
		min-height: 0;
		display: flex;
		flex-direction: column;
		overflow: hidden auto; /* a shaking panel is no reason to scroll sideways */
	}
	.side > :global(.whatnow) {
		flex-shrink: 0;
		margin-bottom: 12px;
	}
	/* Heights of the top two, then chat and standings share the rest: side by side while both are open
	   and there is room, else the standings over the chat. .dyn, .run, .chat, .rank: that one is folded. */
	.stack {
		--bar: 44px;
		--g: 12px;
		--dyn: 256px;
		--run: 132px;
		--board: min(47%, 380px);
		--top: calc(var(--dyn) + var(--run) + 2 * var(--g));
		--rest: calc(100% - var(--top));
		position: relative;
		flex: 1 0 36rem;
	}
	/* A card over it takes some of the chat's height first. */
	.side:has(:global(:is(.ask, [role='alert']))) .stack {
		flex-basis: 33rem;
	}
	.stack :global(.dyn-panel) {
		top: 0;
		left: 0;
		width: 100%;
		height: var(--dyn);
	}
	.stack :global(.run-panel) {
		top: calc(var(--dyn) + var(--g));
		left: 0;
		width: 100%;
		height: var(--run);
	}
	.stack :global(.chat-panel) {
		top: var(--top);
		left: 0;
		width: calc(100% - var(--board) - var(--g));
		height: var(--rest);
	}
	.stack :global(.rank-panel) {
		top: var(--top);
		left: calc(100% - var(--board));
		width: var(--board);
		height: var(--rest);
	}
	.stack:is(.chat, .rank) :global(.chat-panel) {
		top: calc(var(--top) + var(--ranks) + var(--g));
		width: 100%;
		height: calc(var(--rest) - var(--ranks) - var(--g));
	}
	.stack:is(.chat, .rank) :global(.rank-panel) {
		left: 0;
		width: 100%;
		height: var(--ranks);
	}
	.stack.chat {
		--ranks: min(30rem, calc(100% - var(--top) - var(--bar) - var(--g)));
	}
	.stack.chat :global(.chat-panel) {
		height: var(--bar);
	}
	@container (max-width: 559px) {
		.stack {
			--dyn: 290px;
			--run: 166px;
			--board: 45%;
		}
	}
	@container (max-width: 479px) {
		.stack {
			--dyn: 400px;
			--run: 180px;
			--ranks: 15rem;
			flex-basis: 76rem !important; /* also under a card */
		}
		.stack :global(.chat-panel) {
			top: calc(var(--top) + var(--ranks) + var(--g));
			width: 100%;
			height: calc(var(--rest) - var(--ranks) - var(--g));
		}
		.stack :global(.rank-panel) {
			left: 0;
			width: 100%;
			height: var(--ranks);
		}
	}

	.stack.dyn {
		--dyn: var(--bar);
	}
	.stack.run {
		--run: var(--bar);
	}
	.stack.rank {
		--ranks: var(--bar);
	}

	/* The dynamic panel's content is pushed out by the ink, and the next lands block by block behind it. */
	.land {
		--way: 1;
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		transition:
			opacity 0.26s 0.1s,
			transform 0.36s cubic-bezier(0.5, 0, 0.9, 0.5);
	}
	.land.back {
		--way: -1;
	}
	.leaving {
		opacity: 0;
		transform: translateX(calc(var(--way) * 46px));
	}
	.land > :global(section > *) {
		animation: land 0.5s cubic-bezier(0.2, 1.15, 0.35, 1) backwards 110ms;
	}
	.land > :global(section > :nth-child(2)) {
		animation-delay: 180ms;
	}
	.land > :global(section > :nth-child(n + 3)) {
		animation-delay: 250ms;
	}
	@keyframes land {
		from {
			opacity: 0;
			transform: translateX(calc(var(--way) * -28px));
		}
	}
	.alone {
		padding: 14px 46px 14px 18px;
	}
	.roll {
		animation: roll 0.4s cubic-bezier(0.22, 1, 0.36, 1);
	}
	@keyframes roll {
		from {
			opacity: 0;
			transform: translateY(10px);
		}
	}
	.count {
		margin-left: auto;
		padding: 0 7px;
		border-radius: 999px;
		background: var(--accent);
		color: var(--accent-ink);
		font-size: 0.75rem;
		font-weight: 700;
	}

	/* The chat fills its panel, which is its frame. */
	.stack :global(.chat-panel .chat) {
		border: 0;
		border-radius: 0;
		background: none;
	}
	.stack :global(.chat-panel .chat .head) {
		padding-right: 30px; /* the panel's arrow */
	}

	h2 {
		padding: 14px 14px 8px;
		font-size: 0.9rem;
	}
	.board {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		list-style: none;
		margin: 0;
		padding: 0 6px;
		display: flex;
		flex-direction: column;
	}
	/* The rows share the panel's height; under their own they scroll. */
	.board li {
		flex: 1 0 auto;
		max-height: 76px;
		display: grid;
	}
	.board a {
		display: grid;
		grid-template-columns: 1.25rem 38px minmax(0, 1fr) auto;
		align-items: center;
		gap: 10px;
		padding: 4px 8px;
		border-radius: 10px;
		color: var(--text);
		text-decoration: none;
	}
	.board a:hover {
		background: var(--raised);
	}
	.board a.me {
		background: color-mix(in srgb, var(--accent) 14%, transparent);
	}
	.after {
		margin-top: 6px;
		padding-top: 6px;
		border-top: 1px dashed var(--border-strong);
	}
	.none {
		padding: 8px;
		font-size: 0.82rem;
	}
	.pos {
		font-weight: 800;
		font-size: 0.95rem;
		color: var(--muted);
	}
	.face {
		width: 38px;
		height: 38px;
		box-sizing: border-box;
		border-radius: 50%;
		display: grid;
		place-items: center;
		font-size: 0.72rem;
		font-weight: 800;
		background: var(--sunk);
		border: 2px solid var(--border);
	}
	a[data-side] .face {
		border-color: var(--accent);
	}
	.who {
		min-width: 0;
		display: grid;
		gap: 2px;
	}
	.who b,
	.place {
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.who b {
		font-size: 0.95rem;
	}
	a[data-side] .who b {
		color: var(--accent-tint);
	}
	.who small {
		display: flex;
		align-items: center;
		font-size: 0.78rem;
		color: var(--muted);
	}
	.seen {
		margin-left: auto;
		padding-left: 8px;
		white-space: nowrap;
	}
	.who i {
		flex: none;
		width: 6px;
		height: 6px;
		margin-right: 5px;
		border-radius: 50%;
		background: var(--border-strong);
	}
	.who i.online {
		background: var(--ok);
	}
	.bar {
		height: 5px;
		margin-top: 2px;
		border-radius: 999px;
		background: var(--bg);
		overflow: hidden;
	}
	.bar span {
		display: block;
		height: 100%;
		border-radius: inherit;
		background: var(--accent);
		transform-origin: left;
		transition: transform 0.5s cubic-bezier(0.22, 1, 0.36, 1);
	}
	.pts {
		font-size: 1.2rem;
	}
	/* A narrow column: the names and places before the pictures and times (side by side only). */
	@container (max-width: 559px) and (min-width: 480px) {
		.stack:not(.chat, .rank) .board a {
			grid-template-columns: 1.1rem minmax(0, 1fr) auto;
		}
		.stack:not(.chat, .rank) :is(.face, .seen) {
			display: none;
		}
	}
	.all {
		padding: 8px 14px 12px;
		font-size: 0.82rem;
		font-weight: 600;
		color: var(--accent-tint);
		text-decoration: none;
	}
	.all:hover {
		text-decoration: underline;
	}
	@media (prefers-reduced-motion: reduce) {
		.land > :global(section > *),
		.roll {
			animation: none;
		}
		.land {
			transition: none;
		}
		.bar span {
			transition: none;
		}
	}
</style>
