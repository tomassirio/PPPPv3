<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	// The war room (team-screens spec): how the sides stand, the three zones that need you, who plays for
	// your side (this week's top three, then everyone, online first) and the team's talk: the chat /play
	// has, the activity, the mentoring. Desktop: one screen; only the roster and the talk scroll.
	import { page } from '$app/state';
	import { ask } from '#lib/confirm.ts';
	import * as brain from '#lib/api.ts';
	import type { Side } from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import Avatar from '#lib/Avatar.svelte';
	import Chat from '#lib/Chat.svelte';
	import CountRing from '#lib/CountRing.svelte';
	import WarBar from '#lib/WarBar.svelte';
	import TierGem from '#lib/TierGem.svelte';
	import { ago } from '#lib/alerts.ts';
	import { call, claimed, clock, ink, needs, oneMore, painted, said } from '#lib/turf.ts';
	import Empty from '#lib/Empty.svelte';
	import HostFullBody from '#lib/HostFullBody.svelte';
	import { icons } from '#lib/icons.ts';
	import { whereLine } from '#lib/score.ts';
	import MentorPanel from '#lib/MentorPanel.svelte';
	import YourMentors from '#lib/YourMentors.svelte';
	import { rookieReason } from '#lib/mentor.ts';

	const data = Promise.all([brain.team(), brain.turf(), brain.me(), brain.rules().catch(() => null)]).then(async ([t, turf, me, rules]) => {
		const [board, feed] = await Promise.all([brain.scoreboard(t.side, 'week'), brain.teamFeed().catch(() => [])]);
		return { t, turf, me, rules, board, feed };
	});

	let mv = $state<brain.MentorView | null>(null);
	let mentorError = $state('');
	brain.mentor().then((v) => (mv = v), () => {});
	async function pick(p: { pib: number; name: string }) {
		const swap = mv?.pupil;
		const title = swap ? `Make ${p.name} your pupil?` : `Be ${p.name}'s mentor?`;
		const body = swap ? `Instead of ${swap.name}. You can switch again after 7 days.` : 'You can pick someone else after 7 days.';
		if (!(await ask({ title, body }))) return;
		mentorError = '';
		try {
			mv = await brain.pickPupil(p.pib);
		} catch (e) {
			mentorError = (e as Error).message;
		}
	}

	let tab = $state<'chat' | 'activity' | 'mentor'>('chat');
	let now = $state(Date.now());
	$effect(() => {
		const t = setInterval(() => (now = Date.now()), 1000);
		return () => clearInterval(t);
	});

	const other = (s: Side): Side => (s === 'magma' ? 'aqua' : 'magma');
	const short: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };
	const games = (t: brain.Team) =>
		new Intl.ListFormat('en', { type: 'conjunction' }).format([...new Set(t.roster.map((p) => gameName[p.game]))]);

	const outcome = { takes: 'takes it', saves: 'saves it', keeps: 'widens it', short: 'closes in' };
</script>

<svelte:head><title>Team · PPPPv3</title></svelte:head>

<main class="room">
	{#await data then { t, turf, me, rules, board, feed }}
		{@const share = claimed(turf.held)}
		{@const ours = share === null ? null : t.side === 'magma' ? share : 100 - share}
		{@const byPib = new Map(board.map((r) => [r.pib, r]))}
		{@const names = new Map(turf.zones.map((z) => [z.id, z.name]))}
		{@const mine = me ? byPib.get(me.id) : undefined}
		{@const here = turf.zones.find((z) => z.name === mine?.where.zone)?.id ?? null}
		{@const best = t.roster.toSorted(
			(a, b) => (byPib.get(b.pib)?.week ?? 0) - (byPib.get(a.pib)?.week ?? 0) || (byPib.get(b.pib)?.score ?? 0) - (byPib.get(a.pib)?.score ?? 0)
		)}
		{@const online = (p: { pib: number }) => !!byPib.get(p.pib)?.where.online}
		{@const rest = best.slice(3).toSorted((a, b) => +online(b) - +online(a))}
		{@const live = best.filter(online).length}
		{@const power = t.strength.magma + t.strength.aqua}
		{@const magma = power ? Math.round((t.strength.magma / power) * 100) : 50}
		{@const rate = t.handicap[t.side]}
		{@const mentoring = mv?.can === ''}
		{@const front = needs(turf.zones, t.side, here)}
		<header class="poster-head" data-side={t.side}>
			<div class="host" aria-hidden="true"><HostFullBody host={t.side === 'magma' ? 'cinder' : 'reef'} mood={front.some((f) => call(f.zone, t.side, rules?.contested).urgent) ? 'salty' : 'happy'} active /></div>
			<nav class="seg" aria-label="Team">
				<a href="/team" aria-current="page">Members</a>
				<a href="/team/watch">Watch</a>
			</nav>
			<div class="name">
				<span class="emb" data-side={t.side} aria-hidden="true"></span>
				<div>
					<h1 class="poster-title">{short[t.side]}</h1>
					<p class="muted">{t.roster.length} Pib{t.roster.length === 1 ? '' : 's'}{#if t.roster.length}, {games(t)}{/if}</p>
				</div>
			</div>
			<div class="power">
				<div class="ends">
					<b class="ink num" data-side="magma">Magma {t.strength.magma.toFixed(0)}</b><span class="muted">Strength</span><b class="ink num" data-side="aqua">{t.strength.aqua.toFixed(0)} Aqua</b>
				</div>
				<div class="bar" role="img" aria-label="Strength: Magma {t.strength.magma.toFixed(0)}, Aqua {t.strength.aqua.toFixed(0)}"><WarBar {magma} aqua={100 - magma} splash={{ sides: [], n: 0 }} /></div>
				{#if rate.toFixed(2) !== '1.00' || t.closed[t.side]}
					<p class="muted">
						{#if rate.toFixed(2) !== '1.00'}Your points count <b class="num">×{rate.toFixed(2)}</b>: {short[rate < 1 ? t.side : other(t.side)]} is stronger.{/if}
						{#if t.closed[t.side]}Newcomers can't join your side for now.{/if}
					</p>
				{/if}
			</div>
			<dl>
				<div><dd class="num ink" data-side={t.side}>{ours === null ? '–' : `${ours}%`}</dd><dt>of claimed land</dt></div>
				<div><dd class="num">{turf.weeks[t.side]}–{turf.weeks[other(t.side)]}</dd><dt>{turf.season ? 'seasons' : 'weeks'} won</dt></div>
			</dl>
			<div class="clock"><CountRing tick={turf.nextTick} {now} size={38} /><p><b class="num">{clock(turf.nextTick, now)}</b><span class="muted">to the count</span></p></div>
		</header>

		<div class="body">
			<div class="left">
				<section aria-labelledby="needs-h">
					<h2 id="needs-h">Where {short[t.side]} needs you</h2>
					<div class="needs">
						{#each front as { zone: z } (z.id)}
							{@const i = ink(z, rules?.contested)}
							{@const c = call(z, t.side, rules?.contested)}
							{@const one = rules ? oneMore(z, rules, t.side)[0] : null}
							<a class="need" href="/turf/{z.id}" data-side={z.holder ?? undefined}>
								<span class="pic"><img src={brain.zoneScene(z.id, painted(z))} alt="" onerror={(e) => ((e.currentTarget as HTMLElement).hidden = true)} /></span>
								<b class="call" class:urgent={c.urgent}>{c.text}</b>
								<span class="zn"><b>{z.name}</b>{#if z.weight > 1}<span class="weight" class:jackpot={z.jackpot}>×{z.weight}</span>{/if}</span>
								{#if i.share !== null}
									<span class="bar"><WarBar magma={i.share * 100} aqua={(1 - i.share) * 100} splash={{ sides: [], n: 0 }} /></span>
									<span class="ends num"><span class="ink" data-side="magma">{Math.round(i.share * 100)}%</span><span class="ink" data-side="aqua">{100 - Math.round(i.share * 100)}%</span></span>
								{:else}<span class="muted">No points yet</span>{/if}
								{#if one}<span class="one">One catch {i.share === null ? 'claims it' : outcome[one.verdict]}: <b class="num">+{one.add}</b></span>{/if}
							</a>
						{/each}
					</div>
				</section>

				<section class="framed panel roster" aria-labelledby="roster-h">
					<div class="sec"><h2 id="roster-h">This week</h2><span class="on" class:any={live > 0}><i aria-hidden="true"></i>{live} online</span></div>
					{#if mentorError}<p class="down" role="alert">{mentorError}</p>{/if}
					<div class="people">
						<ol class="podium" aria-label="Top three this week">
							{#each best.slice(0, 3) as p, n (p.pib)}
								{@const r = byPib.get(p.pib)}
								<li class="p{n + 1}">
									<a href="/trainer/{p.pib}">
										{#if r?.sprite}<i class="sprite" style:background-image="url({brain.spriteSheet(p.game, r.sprite)})" aria-hidden="true"></i>
										{:else}<span class="face" data-side={t.side}><Avatar name={p.name} picture={p.picture ?? r?.picture} /></span>{/if}
										<b class="pn">{p.name}</b>
									</a>
									<small class="muted">{#if online(p)}<i class="dot" aria-label="online"></i>{/if}{p.pib === me?.id ? 'You' : (r?.where.zone ?? gameName[p.game])}</small>
									{@render mentorOf(p)}
									<span class="step"><b class="num" class:zero={!r?.week}>+{r?.week ?? 0}</b><span class="num">{n + 1}</span></span>
								</li>
							{/each}
						</ol>
						<ul class="rest">
							{#each rest as p (p.pib)}
								{@const r = byPib.get(p.pib)}
								<li class:you={p.pib === me?.id}>
									<span class="face" class:off={!online(p)} data-side={t.side}><Avatar name={p.name} picture={p.picture ?? r?.picture} /></span>
									<span class="who">
										<a href="/trainer/{p.pib}">{p.name}</a>{#if p.pib === me?.id}<small> You</small>{/if}
										<small class="muted">{#if online(p)}<i class="dot" aria-label="online"></i>{/if}{r ? whereLine(r.where, now) : gameName[p.game]}{#if p.defector}, Defector{/if}</small>
									</span>
									{@render mentorOf(p)}
									{#if r}<TierGem grade={r.grade} size={22} />{/if}
									<b class="num pts" class:zero={!r?.week}>+{r?.week ?? 0}</b>
								</li>
							{/each}
						</ul>
					</div>
				</section>
			</div>

			<aside>
				<div class="seg" role="tablist" aria-label="Team talk">
					<button type="button" role="tab" aria-selected={tab === 'chat'} onclick={() => (tab = 'chat')}>Chat</button>
					<button type="button" role="tab" aria-selected={tab === 'activity'} onclick={() => (tab = 'activity')}>Activity</button>
					{#if mentoring || (mv && me?.mode === 'rookie')}<button type="button" role="tab" aria-selected={tab === 'mentor'} onclick={() => (tab = 'mentor')}>Mentor</button>{/if}
				</div>
				{#if tab === 'chat'}<div class="chat"><Chat /></div>
				{:else if tab === 'activity'}
					<ul class="framed panel feed">
						{#each feed as e (e.id)}
							<li>
								<span><b class="ink" data-side={e.side} style:color={inkOf(e)}>{e.name}</b> {said(e.source)}{e.zone ? ` in ${names.get(e.zone) ?? e.zone}` : ''}</span>
								<small class="muted">{ago(e.at, now)}</small>
								<b class="num ink" data-side={e.side}>+{e.points.toFixed(1)}</b>
							</li>
						{:else}
							<li class="muted">Nothing yet this week. The first catch counts.</li>
						{/each}
					</ul>
				{:else if mv}
					{@const v = mv}
					<div class="framed panel mentor">
						{#if mentoring}
							<MentorPanel view={v} row={v.pupil ? byPib.get(v.pupil.pib) : undefined} side={t.side} roster={best} {byPib} onview={(x) => (mv = x)} onpick={pick} />
						{:else}
							<YourMentors mentors={v.mentors} side={t.side} ondrop={(pib) => (mv = { ...v, mentors: v.mentors.filter((m) => m.pib !== pib) })} />
						{/if}
					</div>
				{/if}
			</aside>
		</div>
	{:catch e}
		{#if e instanceof brain.ApiError && e.status === 404}
			<Empty icon={icons.team} title="No team yet" line="Your team is everyone on your side. Pick a cartridge to join one." label="Start a run" href="/start" />
		{:else}
			<p class="down" role="alert">{e.message}</p>
		{/if}
	{/await}
</main>

{#snippet mentorOf(p: { pib: number; name: string })}
	{#if mv?.can === '' && mv.rookies[p.pib] !== undefined}
		{#if mv.pupil?.pib === p.pib}<small class="pupil">Your pupil</small>
		{:else}
			{@const why = rookieReason(mv.rookies[p.pib], mv.switchAt)}
			<button type="button" class="be" disabled={!!why} title={why || undefined} onclick={() => pick(p)}>Mentor</button>
		{/if}
	{/if}
{/snippet}

<style>
	.room {
		position: relative;
		isolation: isolate;
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
		max-width: 1840px;
		padding: 1rem 1.25rem 1.1rem;
	}
	p,
	dl,
	dd,
	ul,
	ol {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	h2 {
		margin: 0;
		font-size: 1.05rem;
	}
	header {
		position: relative;
		overflow: hidden;
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 0.5rem 1.5rem;
		padding: 0.75rem 1.2rem 0.65rem;
		color: var(--cream);
		--magma-tint: #ff957a;
		--aqua-tint: #82d4ff;
		--contested: #f2c14e;
	}
	header .name {
		grid-column: 1;
		grid-row: 1;
	}
	header .seg {
		grid-column: 2;
		grid-row: 1;
		justify-self: start;
	}
	header .clock {
		grid-column: 3;
		grid-row: 1;
		justify-self: end;
	}
	header .power {
		grid-column: 1 / 3;
		grid-row: 2;
	}
	header dl {
		grid-column: 3;
		grid-row: 2;
		justify-self: end;
	}
	header > :not(.host) {
		position: relative;
		z-index: 1;
	}
	header .muted,
	header dt {
		color: color-mix(in srgb, var(--cream) 80%, transparent);
	}
	header .clock b,
	header .power p b {
		color: var(--cream);
	}
	.host {
		position: absolute;
		right: 0;
		top: 0;
		width: 144px;
		pointer-events: none;
	}
	.name,
	.clock {
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}
	.name .emb {
		--s: 46px;
	}
	.name p {
		font-size: 0.85rem;
	}
	h1 {
		font: 400 clamp(1.7rem, 7.5vw, 2.6rem) / 1.1 var(--poster);
		color: var(--cream);
		-webkit-text-stroke: 0.2em var(--black);
		paint-order: stroke fill;
		text-transform: uppercase;
		rotate: -3deg;
		margin-bottom: 4px;
		white-space: nowrap;
	}
	.ends {
		display: flex;
		justify-content: space-between;
		gap: 0.75rem;
		font-size: 0.88rem;
	}
	.bar {
		--war-h: 12px;
		display: block;
		margin: 4px 0;
	}
	.power p {
		font-size: 0.82rem;
	}
	.power p b {
		color: var(--text);
	}
	dl {
		display: flex;
		gap: 1.5rem;
	}
	dl div {
		display: flex;
		flex-direction: column;
	}
	dd {
		font-size: 1.3rem;
		font-weight: 700;
		line-height: 1.2;
	}
	dt,
	.clock p {
		font-size: 0.78rem;
		color: var(--muted);
		white-space: nowrap;
	}
	.clock p {
		display: grid;
	}
	.clock b {
		font-size: 1.25rem;
		line-height: 1.15;
		color: var(--text);
	}

	.body {
		display: grid;
		grid-template-columns: minmax(0, 1fr) clamp(21rem, 26vw, 28rem);
		gap: 0.85rem;
	}
	.left,
	aside {
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
		min-width: 0;
		min-height: 0;
	}
	#needs-h {
		color: var(--cream);
		text-shadow: 0 1px 4px rgb(0 0 0 / 0.65);
	}
	/* The three zones: a screen of each place, what to do there on it. */
	.needs {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0.85rem;
		margin-top: 0.6rem;
	}
	.need {
		position: relative;
		display: grid;
		gap: 2px;
		padding: 0 0.9rem 0.75rem;
		border: 0;
		clip-path: polygon(0 1.5%, 100% 0, 98.5% 99%, 1% 100%);
		background: var(--black);
		color: var(--cream);
		--magma-tint: #ff957a;
		--aqua-tint: #82d4ff;
		--contested: #f2c14e;
		font-size: 0.85rem;
		text-decoration: none;
		overflow: hidden;
		transition: transform 160ms ease;
	}
	.need:hover {
		transform: translateY(-2px);
	}
	.pic {
		height: clamp(84px, 15dvh, 170px);
		margin: 0 -0.9rem 0.45rem;
		background: var(--sunk);
		overflow: hidden;
	}
	.pic img {
		display: block;
		width: 100%;
		height: 100%;
		object-fit: cover;
		image-rendering: pixelated;
	}
	.call {
		position: absolute;
		left: 10px;
		top: 10px;
		padding: 3px 11px;
		rotate: -3deg;
		background: var(--cream);
		color: var(--black);
	}
	.call.urgent {
		background: var(--contested);
		color: #1b180e;
	}
	.zn {
		display: flex;
		align-items: center;
		justify-content: space-between;
		font-size: 1.05rem;
	}
	.need .bar {
		--war-h: 10px;
	}
	.need .muted,
	.one {
		color: color-mix(in srgb, var(--cream) 80%, transparent);
	}
	.one b {
		color: var(--cream);
	}

	.panel {
		padding: 0.95rem 1.1rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	.roster {
		display: flex;
		flex-direction: column;
		gap: 0.7rem;
		min-height: 0;
	}
	.sec {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.on {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		font-size: 0.85rem;
		color: var(--text-2);
	}
	.on i,
	.dot {
		display: inline-block;
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--muted);
	}
	.dot {
		margin-right: 5px;
	}
	.any i,
	.dot {
		background: #4ad66d;
	}
	.people {
		display: grid;
		grid-template-columns: minmax(18rem, 2fr) minmax(0, 3fr);
		gap: 1.5rem;
		min-height: 0;
	}
	/* The podium: second, first, third, each on their step. */
	.podium {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		align-items: end;
		gap: 6px;
	}
	.podium:has(> :only-child) {
		grid-template-columns: minmax(0, 11.5rem);
		justify-content: center;
	}
	.podium:has(> :nth-child(2):last-child) {
		grid-template-columns: repeat(2, minmax(0, 10.5rem));
		justify-content: center;
	}
	.podium li {
		display: grid;
		justify-items: center;
		gap: 3px;
		min-width: 0;
		text-align: center;
	}
	.p1 {
		order: 2;
	}
	.p2 {
		order: 1;
	}
	.p3 {
		order: 3;
	}
	.podium a {
		display: grid;
		justify-items: center;
		gap: 4px;
		max-width: 100%;
		color: var(--text);
		text-decoration: none;
	}
	.pn {
		max-width: 100%;
		font-size: 0.9rem;
		line-height: 1.2;
	}
	.podium a:hover .pn,
	.who a:hover {
		text-decoration: underline;
	}
	.sprite {
		width: 48px;
		height: 96px;
		margin-top: -26px;
		background-size: 900% 100%;
		image-rendering: pixelated;
	}
	.face {
		--f: 32px;
		width: var(--f);
		height: var(--f);
		flex: none;
		display: grid;
		place-items: center;
		border-radius: 50%;
		overflow: hidden;
		background: var(--accent);
		color: var(--accent-ink);
		font-size: calc(var(--f) * 0.36);
		font-weight: 700;
	}
	.podium .face {
		--f: 52px;
	}
	.p1 .face {
		--f: 64px;
		box-shadow: 0 0 0 3px var(--gold);
	}
	.off {
		filter: grayscale(0.7) brightness(0.75);
	}
	.step {
		width: 100%;
		box-sizing: border-box;
		display: grid;
		align-content: center;
		justify-items: center;
		gap: 2px;
		padding: 8px 4px;
		border-radius: 0;
		background: var(--raised);
		border: 3px solid var(--black);
		border-top: 4px solid var(--border-strong);
		line-height: 1.1;
		color: var(--text-2);
		--top: 96px;
		height: calc(var(--top) * 0.62);
	}
	.step b {
		font: 400 1.2rem/1 var(--poster);
		color: var(--text);
	}
	.step > span {
		font: 400 1.4rem/1 var(--poster);
		opacity: 0.72;
	}
	.p1 .step {
		height: var(--top);
		background: var(--accent);
		border-color: var(--black);
		color: var(--black);
	}
	.p1 .step b,
	.p1 .step b.zero,
	.p1 .step > span {
		color: var(--black);
		opacity: 1;
	}
	.p2 .step {
		height: calc(var(--top) * 0.8);
		border-top-color: var(--accent);
	}
	.rest {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(17rem, 1fr));
		align-content: start;
		gap: 0 1.5rem;
	}
	.rest li {
		display: flex;
		align-items: center;
		gap: 0.7rem;
		min-height: 48px;
		padding: 0 0.3rem;
		border-bottom: 1px solid var(--rule);
	}
	.rest .you {
		background: color-mix(in srgb, var(--accent) 12%, transparent);
	}
	.who {
		flex: 1;
		min-width: 0;
		font-size: 0.9rem;
		line-height: 1.3;
	}
	.who a {
		font-weight: 600;
		color: var(--text);
		text-decoration: none;
	}
	.who .muted {
		display: block;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.pts {
		min-width: 2.4rem;
		text-align: right;
	}
	b.zero {
		color: var(--muted);
		font-weight: 500;
	}
	.be {
		min-height: 26px;
		padding: 0 10px;
		font-size: 0.76rem;
	}
	.pupil {
		color: var(--gold);
	}

	.chat {
		flex: 1;
		min-height: 22rem;
		display: flex;
		flex-direction: column;
	}
	.feed li {
		display: flex;
		align-items: baseline;
		gap: 0.7rem;
		padding: 7px 0;
		font-size: 0.87rem;
		border-bottom: 1px solid var(--rule);
	}
	.feed li > span {
		flex: 1;
		min-width: 0;
	}

	/* Desktop: one screen; the roster and the talk scroll inside. */
	@media (min-width: 1151px) {
		.room {
			flex: 1;
			min-height: 0;
		}
		.body {
			flex: 1;
			min-height: 0;
			grid-template-rows: minmax(0, 1fr);
		}
		.roster {
			flex: 1;
		}
		.people {
			flex: 1;
			grid-template-rows: minmax(0, 1fr);
		}
		/* The podium and the list share the panel's height: the first one's face starts level with the
		   list's first row, and the rows spread down to the podium's foot (they scroll when too many). */
		.podium {
			grid-template-rows: minmax(0, 1fr);
		}
		.podium li {
			display: flex;
			flex-direction: column;
			align-items: center;
			box-sizing: border-box;
			height: 100%;
			min-height: min-content;
		}
		.podium .p2 {
			height: 86%;
		}
		.podium .p3 {
			height: 74%;
		}
		.podium .step {
			flex: 1 0 44px;
			height: auto;
		}
		/* A handful of teammates keep their own height: a line 200px tall reads as a mistake. */
		.rest:has(> :nth-child(7)) {
			align-content: stretch;
			grid-auto-rows: minmax(48px, 1fr);
		}
		.chat {
			min-height: 0;
		}
		.feed,
		.mentor {
			flex: 1;
			min-height: 0;
		}
		.rest,
		.feed,
		.mentor {
			overflow-y: auto;
			scrollbar-width: thin;
			scrollbar-color: var(--border-strong) transparent;
		}
	}
	@media (max-width: 1500px) {
		header {
			gap: 0.6rem 1.2rem;
		}
		.people {
			gap: 1rem;
		}
	}
	@media (max-width: 1150px) {
		header {
			grid-template-columns: auto minmax(0, 1fr) auto;
		}
		.power {
			grid-column: 1 / -1;
			grid-row: 3;
		}
		dl {
			grid-column: 1 / -1;
			grid-row: 2;
		}
		.body {
			grid-template-columns: minmax(0, 1fr);
		}
		.chat {
			height: 28rem;
			flex: none;
		}
	}
	/* Phones (portrait): sleek switcher, compact inset stats, edge-to-edge swipeable zone cards, centred podium. */
	@media (max-width: 767px) and (min-height: 501px) {
		.room {
			gap: 0.65rem;
			padding: 0.65rem max(0.75rem, env(safe-area-inset-right)) max(1rem, env(safe-area-inset-bottom)) max(0.75rem, env(safe-area-inset-left));
		}
		header {
			grid-template-columns: minmax(0, 1fr);
			gap: 0.5rem 0.75rem;
			padding: 0.65rem 0.85rem;
		}
		header .name,
		header .clock,
		header .seg,
		header .power,
		header dl {
			grid-column: 1 / -1;
			grid-row: auto;
			justify-self: stretch;
		}
		header .seg {
			grid-row: 1;
			width: 100%;
		}
		header .seg a {
			flex: 1;
			justify-content: center;
			min-height: 36px;
		}
		.name,
		.clock {
			padding-right: 96px;
		}
		.name .emb {
			--s: 34px;
		}
		h1 {
			font-size: clamp(1.25rem, 5.8vw, 1.65rem);
		}
		.host {
			top: 50px;
			right: 0;
			width: 90px;
			height: 98px;
			overflow: hidden;
		}
		.clock :global(svg) {
			width: 28px;
			height: 28px;
		}
		.clock b {
			font-size: 1.05rem;
		}
		.clock .muted {
			display: none;
		}
		.power {
			grid-column: 1 / -1;
			grid-row: 4;
		}
		.power p {
			font-size: 0.76rem;
			line-height: 1.35;
		}
		dl {
			grid-column: 1 / -1;
			grid-row: 5;
			display: grid;
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: 0.5rem;
		}
		dl div {
			padding: 0.45rem 0.65rem;
			border-radius: 10px;
			background: color-mix(in srgb, var(--black) 72%, transparent);
			border: 1px solid color-mix(in srgb, var(--cream) 16%, transparent);
		}
		dd {
			font-size: 1.1rem;
		}
		dt {
			font-size: 0.72rem;
		}
		/* Edge-to-edge swipeable row, the next card peeking in cleanly. */
		.needs {
			grid-template-columns: repeat(3, 76%);
			margin-inline: -0.75rem;
			padding-inline: 0.75rem;
			scroll-padding-inline: 0.75rem;
			overflow-x: auto;
			scroll-snap-type: x mandatory;
			scrollbar-width: none;
			gap: 0.65rem;
		}
		.needs::-webkit-scrollbar {
			display: none;
		}
		.need {
			scroll-snap-align: start;
		}
		.pic {
			height: clamp(80px, 11.5dvh, 116px);
		}
		.people {
			grid-template-columns: minmax(0, 1fr);
		}
		aside .seg {
			width: 100%;
		}
		aside .seg button {
			flex: 1;
		}
		.chat {
			height: 24rem;
		}
	}
	/* Phones (landscape): compact top strip + 2-column war room (zones & roster left, talk right). */
	@media (max-height: 500px) and (max-width: 960px) {
		.room {
			gap: 0.55rem;
			padding: 0.5rem max(0.8rem, env(safe-area-inset-right)) max(0.75rem, env(safe-area-inset-bottom)) max(0.8rem, env(safe-area-inset-left));
		}
		header {
			grid-template-columns: auto auto minmax(0, 1fr) auto;
			gap: 0.4rem 0.85rem;
			padding: 0.5rem 6.5rem 0.5rem 0.8rem;
		}
		header .seg,
		header .name,
		header .power,
		header .clock {
			grid-column: auto;
			grid-row: 1;
			justify-self: auto;
		}
		header .clock {
			justify-self: end;
		}
		.host {
			top: 0;
			right: 0;
			width: 96px;
		}
		header .seg a {
			min-height: 30px;
			padding: 0 0.65rem;
			font-size: 0.76rem;
		}
		.name .emb {
			--s: 32px;
		}
		h1 {
			font-size: 1.05rem;
		}
		.name p {
			font-size: 0.74rem;
		}
		.power {
			grid-column: auto;
			grid-row: auto;
		}
		.power p {
			display: none;
		}
		dl {
			grid-column: 1 / -1;
			grid-row: 2;
			gap: 1rem;
			padding-top: 0.3rem;
			border-top: 1px solid var(--rule);
		}
		dl div {
			flex-direction: row;
			align-items: baseline;
			gap: 0.4rem;
		}
		dd {
			font-size: 0.95rem;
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
			grid-template-columns: minmax(0, 1.25fr) minmax(15rem, 0.85fr);
			gap: 0.65rem;
		}
		.needs {
			grid-template-columns: repeat(3, minmax(0, 1fr));
			gap: 0.5rem;
			margin-top: 0.4rem;
		}
		.need {
			padding: 0 0.6rem 0.5rem;
			font-size: 0.75rem;
		}
		.pic {
			height: 64px;
			margin: 0 -0.6rem 0.35rem;
		}
		.call {
			left: 6px;
			top: 6px;
			padding: 2px 7px;
			font-size: 0.68rem;
		}
		.zn {
			font-size: 0.85rem;
		}
		.panel {
			padding: 0.7rem 0.85rem;
		}
		.people {
			grid-template-columns: minmax(0, 1fr);
		}
		.chat {
			height: 20rem;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.need {
			transition: none;
		}
	}
	/* Desktop: the zones as the poster's list, the first one cream, your host standing beside it. */
	@media (min-width: 1151px) and (min-height: 700px) {
		header {
			padding-right: 1.2rem;
		}
		.host {
			top: clamp(8.5rem, 13.5dvh, 9.6rem);
			right: calc(clamp(21rem, 26vw, 28rem) + 1.2rem);
			width: clamp(10.5rem, 14vw, 14rem);
		}
		.needs {
			grid-template-columns: minmax(0, 1fr);
			gap: 0.45rem;
			margin-right: clamp(11.5rem, 15.5vw, 15.5rem);
		}
		.need {
			grid-template-columns: clamp(5.5rem, 7vw, 7rem) minmax(0, 1fr) auto;
			align-items: center;
			column-gap: 0.85rem;
			padding: 0 1.35rem 0 0;
		}
		.need:nth-child(2) {
			margin-left: clamp(0.8rem, 1.4vw, 1.6rem);
		}
		.need:nth-child(3) {
			margin-left: 0.5rem;
		}
		.need:first-child {
			background: var(--cream);
			color: var(--black);
			--magma-tint: #b83a1d;
			--aqua-tint: #0f6ea3;
		}
		.need:first-child :is(.muted, .one, .one b) {
			color: inherit;
		}
		.pic {
			grid-row: 1 / span 2;
			height: clamp(3.9rem, 7.8dvh, 5rem);
			margin: 0;
		}
		.call {
			font-size: clamp(0.62rem, 0.72vw, 0.74rem);
			padding: 0.12rem 0.36rem;
		}
		.zn {
			grid-column: 2;
			grid-row: 1;
			align-self: end;
			justify-content: flex-start;
			gap: 0.5rem;
			font: 400 clamp(1.05rem, 1.4vw, 1.35rem) / 1.1 var(--poster);
			white-space: nowrap;
		}
		.need .bar,
		.need > .muted {
			grid-column: 2;
			grid-row: 2;
			align-self: start;
		}
		.need .ends {
			display: none;
		}
		.one {
			grid-column: 3;
			grid-row: 1 / span 2;
			white-space: nowrap;
		}
	}
	/* Phones: the same list, a slab a zone, the first one cream. */
	@media (max-width: 767px) and (min-height: 501px) {
		.needs {
			grid-template-columns: minmax(0, 1fr);
			gap: 0.45rem;
			margin-inline: 0;
			padding-inline: 0;
			overflow: visible;
		}
		.need {
			grid-template-columns: 5rem minmax(0, 1fr);
			column-gap: 0.8rem;
			padding: 0 1.1rem 0 0;
		}
		.need:nth-child(2) {
			margin-left: 0.9rem;
		}
		.need:nth-child(3) {
			margin-left: 0.3rem;
		}
		.need:first-child {
			background: var(--cream);
			color: var(--black);
			--magma-tint: #b83a1d;
			--aqua-tint: #0f6ea3;
			--contested: #8a6200;
		}
		.need:first-child :is(.muted, .one, .one b) {
			color: inherit;
		}
		.pic {
			grid-row: 1 / span 4;
			height: 100%;
			min-height: 5.6rem;
			margin: 0;
		}
		.need > :not(.pic) {
			grid-column: 2;
		}
		.call,
		.call.urgent {
			position: static;
			padding: 0.5rem 0 0;
			rotate: none;
			background: none;
			color: var(--accent-tint);
			font-size: 0.78rem;
		}
		.call.urgent {
			color: var(--contested);
		}
		.zn {
			font: 400 1.2rem/1.1 var(--poster);
		}
		.need .ends {
			display: none;
		}
		.one {
			padding-bottom: 0.5rem;
			font-size: 0.78rem;
		}
	}
</style>
