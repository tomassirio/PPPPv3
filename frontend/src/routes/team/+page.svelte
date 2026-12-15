<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	// A side's page (canvas SlateTeamDesk): where we are needed (never empty), the team's activity
	// and chat, this week's MVP and the roster by points this week.
	import { page } from '$app/state';
	import { ask } from '#lib/confirm.ts';
	import * as brain from '#lib/api.ts';
	import type { Side } from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import Avatar from '#lib/Avatar.svelte';
	import TierGem from '#lib/TierGem.svelte';
	import { ago } from '#lib/alerts.ts';
	import { claimed, countdown, lead, needs, said } from '#lib/turf.ts';
	import Empty from '#lib/Empty.svelte';
	import { icons } from '#lib/icons.ts';
	import { whereLine } from '#lib/score.ts';
	import MentorPanel from '#lib/MentorPanel.svelte';
	import YourMentors from '#lib/YourMentors.svelte';
	import { rookieReason } from '#lib/mentor.ts';

	const data = Promise.all([brain.team(), brain.turf(), brain.me()]).then(async ([t, turf, me]) => {
		const [board, feed] = await Promise.all([brain.scoreboard(t.side, 'week'), brain.teamFeed().catch(() => [])]);
		return { t, turf, me, board, feed };
	});
	// Mentors: the panel for Experienced and USOABDNTT players, a Rookie's mentors, "Be their mentor".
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
	let lines = $state<brain.Line[]>([]);
	let draft = $state('');
	let chatError = $state('');
	const loadChat = () => brain.chatHistory('team').then((l) => (lines = l.slice(0, 4).reverse()), () => {});
	loadChat();
	async function send(e: SubmitEvent) {
		e.preventDefault();
		const text = draft.trim();
		if (!text) return;
		chatError = '';
		try {
			await brain.postLine('team', '', text);
			draft = '';
			loadChat();
		} catch (err) {
			chatError = (err as Error).message;
		}
	}
	const other = (s: Side): Side => (s === 'magma' ? 'aqua' : 'magma');
	const short: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };
	const now = Date.now();
	const games = (t: brain.Team) =>
		new Intl.ListFormat('en', { type: 'conjunction' }).format([...new Set(t.roster.map((p) => gameName[p.game]))]);
</script>

<svelte:head><title>Team · PPPPv3</title></svelte:head>

<main>
	<nav class="seg tabs" aria-label="Team">
		<a href="/team" aria-current={page.url.pathname === '/team' ? 'page' : undefined}>Members</a>
		<a href="/team/watch" aria-current={page.url.pathname === '/team/watch' ? 'page' : undefined}>Watch</a>
	</nav>
	{#await data then { t, turf, me, board, feed }}
		{@const share = claimed(turf.held)}
		{@const ours = share === null ? null : t.side === 'magma' ? share : 100 - share}
		{@const byPib = new Map(board.map((r) => [r.pib, r]))}
		{@const names = new Map(turf.zones.map((z) => [z.id, z.name]))}
		{@const mine = me ? byPib.get(me.id) : undefined}
		{@const here = turf.zones.find((z) => z.name === mine?.where.zone)?.id ?? null}
		{@const mvp = board[0]?.week ? board[0] : null}
		{@const roster = t.roster.toSorted((a, b) => (byPib.get(b.pib)?.week ?? 0) - (byPib.get(a.pib)?.week ?? 0))}
		<div class="team" data-side={t.side}>
			<header class="win">
				<span class="emb" data-side={t.side} aria-hidden="true"></span>
				<div class="name">
					<h1>{sideName[t.side]}</h1>
					<p>
						{t.roster.length} Pib{t.roster.length === 1 ? '' : 's'}{#if t.roster.length} · {games(t)}{/if} · strength {t.strength[t.side].toFixed(0)} against
						{t.strength[other(t.side)].toFixed(0)}
					</p>
				</div>
				<div class="stats">
					<div><span class="num accent">{ours === null ? '–' : `${ours}%`}</span><small>of claimed land</small></div>
					<div><span class="num">{turf.weeks[t.side]}–{turf.weeks[other(t.side)]}</span><small>{turf.season ? 'seasons' : 'weeks'} won</small></div>
					{#if t.handicap[t.side].toFixed(2) !== '1.00'}
						<div><span class="num">×{t.handicap[t.side].toFixed(2)}</span><small>your points count</small></div>
					{/if}
					<div><span class="num">{countdown(turf.nextTick, now)}</span><small>to the next count</small></div>
				</div>
			</header>
			{#if t.closed[t.side]}<p class="muted">Your side is closed to newcomers: it is 15% or more stronger.</p>{/if}
			{#if mv?.can === ''}
				<MentorPanel view={mv} row={mv.pupil ? byPib.get(mv.pupil.pib) : undefined} side={t.side} onview={(v) => (mv = v)} />
			{/if}
			{#if mentorError}<p class="down" role="alert">{mentorError}</p>{/if}

			<div class="body">
				<div class="left">
					<section>
						<h2>Where {short[t.side]} needs you</h2>
						<div class="needs">
							{#each needs(turf.zones, t.side, here) as n (n.zone.id)}
								{@const l = lead(n.zone)}
								{@const pct = Math.round(n.zone.share * 100)}
								<a class="need win" href="/turf/{n.zone.id}" data-side={n.zone.contested ? undefined : (l.side ?? undefined)}>
									<b>{n.zone.name}</b>
									<span class="muted">{n.why}</span>
									{#if n.zone.magma + n.zone.aqua > 0}
										<span class="bar need-bar" style:--m={pct} aria-hidden="true"></span>
										<span class="small">Magma {pct}%, Aqua {100 - pct}%</span>
									{:else}
										<span class="small">Nobody yet</span>
									{/if}
									<span class="go">{n.zone.magma + n.zone.aqua ? 'Go →' : 'Claim →'}</span>
								</a>
							{/each}
						</div>
					</section>

					<div class="pair">
						<section class="win">
							<h2>Team activity <small class="label">LATEST</small></h2>
							<ul class="feed">
								{#each feed.slice(0, 8) as e (e.id)}
									<li>
										<span><b class="ink" data-side={e.side} style:color={inkOf(e)}>{e.name}</b> {said(e.source)}{e.zone ? ` in ${names.get(e.zone) ?? e.zone}` : ''}</span>
										<b class="num">+{e.points.toFixed(1)}</b>
										<small class="muted">{ago(e.at, now)}</small>
									</li>
								{:else}
									<li class="muted">Nothing yet this week. The first catch counts.</li>
								{/each}
							</ul>
						</section>

						<section class="win chat">
							<h2>Team chat <a href="/play?chat=team">Open chat</a></h2>
							<ul>
								{#each lines as l (l.id)}
									<li><b class="ink" data-side={t.side} style:color={inkOf(l.from)}>{l.from.handle}</b> {l.text}</li>
								{:else}
									<li class="muted">Quiet so far.</li>
								{/each}
							</ul>
							<form onsubmit={send}>
								<input bind:value={draft} placeholder="Message {sideName[t.side]}" aria-label="Message {sideName[t.side]}" maxlength="500" />
								<button type="submit">Send</button>
							</form>
							{#if chatError}<p class="down small" role="alert">{chatError}</p>{/if}
						</section>
					</div>
				</div>

				<div class="right">
					{#if mv && me?.mode === 'rookie'}
						{@const v = mv}
						<YourMentors mentors={v.mentors} side={t.side} ondrop={(pib) => (mv = { ...v, mentors: v.mentors.filter((m) => m.pib !== pib) })} />
					{/if}
					{#if mvp}
						<section class="win mvp">
							<span class="label">MVP OF THE WEEK</span>
							<div>
								<span class="avatar"><Avatar name={mvp.name} picture={mvp.picture} /></span>
								<a href="/trainer/{mvp.pib}"><b>{mvp.name}</b></a>
								<b class="num ink" data-side={t.side}>+{mvp.week}</b>
							</div>
						</section>
					{/if}

					<section class="win">
						<h2>Roster <small class="label">POINTS THIS WEEK</small></h2>
						{#each roster as p (p.pib)}
							{@const r = byPib.get(p.pib)}
							<div class="pib" class:you={p.pib === me?.id}>
								<span class="avatar"><Avatar name={p.name} picture={p.picture ?? r?.picture} /><i class:on={r?.where.online} role="img" aria-label={r?.where.online ? 'online' : 'offline'}></i></span>
								<span class="who">
									<span><a href="/trainer/{p.pib}"><b>{p.name}</b></a>{#if p.pib === me?.id}<span class="you-chip label">YOU</span>{/if}</span>
									<small>{r ? whereLine(r.where, now) : gameName[p.game]}{#if p.defector} · Defector{/if}</small>
									{#if mv?.can === '' && mv.rookies[p.pib] !== undefined}
										{#if mv.pupil?.pib === p.pib}
											<span class="pupil-chip label">YOUR PUPIL</span>
										{:else}
											{@const why = rookieReason(mv.rookies[p.pib], mv.switchAt)}
											<span class="be">
												<button type="button" disabled={!!why} onclick={() => pick(p)}>Be their mentor</button>
												{#if why}<small>{why}</small>{/if}
											</span>
										{/if}
									{/if}
								</span>
								{#if r}<TierGem grade={r.grade} size={24} />{/if}
								<b class="num ink" data-side={t.side}>+{r?.week ?? 0}</b>
							</div>
						{/each}
					</section>
				</div>
			</div>
		</div>
	{:catch e}
		{#if e instanceof brain.ApiError && e.status === 404}
			<Empty icon={icons.team} title="No team yet" line="Your team is everyone on your side. Pick a cartridge to join one." label="Start a run" href="/start" />
		{:else}
			<p class="down" role="alert">{e.message}</p>
		{/if}
	{/await}
</main>

<style>
	.tabs {
		margin-bottom: 1rem;
	}
	.team {
		display: flex;
		flex-direction: column;
		gap: 1.25rem;
	}
	p {
		margin: 0;
	}
	h2 {
		margin: 0 0 0.75rem;
		font-size: 1rem;
		display: flex;
		align-items: baseline;
		gap: 0.6rem;
	}
	h2 a {
		margin-left: auto;
		font-size: 0.8rem;
		font-weight: 400;
		color: var(--accent-tint);
	}
	.small {
		font-size: 0.8rem;
	}
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 1.5rem;
	}
	.name {
		flex: 1;
		min-width: 16rem;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.name h1 {
		margin: 0;
	}
	.name p {
		font-size: 0.9rem;
		color: var(--accent-tint);
	}
	.stats {
		display: flex;
		flex-wrap: wrap;
		gap: 1rem 0;
	}
	.stats div {
		padding: 0 1.25rem;
		border-left: 1px solid var(--border);
	}
	.stats div:first-child {
		padding-left: 0;
		border-left: 0;
	}
	.stats .num {
		display: block;
		font-size: 1.6rem;
	}
	.stats .accent {
		color: var(--accent-tint);
	}
	.stats small {
		font-size: 0.75rem;
		color: var(--muted);
	}
	.body {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 380px;
		gap: 1.25rem;
		align-items: start;
	}
	.left,
	.right {
		display: flex;
		flex-direction: column;
		gap: 1.25rem;
		min-width: 0;
	}
	.needs {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0.75rem;
	}
	.need {
		display: flex;
		flex-direction: column;
		gap: 4px;
		text-decoration: none;
		border-top: 3px solid var(--contested);
		font-size: 0.88rem;
	}
	.need[data-side] {
		border-top-color: var(--accent);
	}
	.need:hover {
		border-color: var(--border-strong);
	}
	.need-bar {
		height: 5px;
		margin: 4px 0 2px;
	}
	.go {
		margin-top: 0.4rem;
		color: var(--accent-tint);
		font-weight: 700;
	}
	.pair {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 1.25rem;
		align-items: start;
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.feed li {
		display: grid;
		grid-template-columns: 1fr auto 2.5rem;
		gap: 0.5rem;
		padding: 0.45rem 0;
		border-top: 1px solid var(--rule);
		font-size: 0.85rem;
	}
	.feed small {
		text-align: right;
	}
	.chat li {
		padding: 0.35rem 0;
		font-size: 0.88rem;
		overflow-wrap: anywhere;
	}
	.chat form {
		display: flex;
		gap: 0.5rem;
		margin-top: 0.75rem;
	}
	.chat input {
		flex: 1;
		min-width: 0;
		min-height: 44px;
		padding: 0 0.75rem;
		border-radius: 9px;
		border: 1px solid var(--border);
		background: var(--sunk);
		color: var(--text);
		font: inherit;
		font-size: 16px;
	}
	.mvp div {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		margin-top: 0.6rem;
	}
	.mvp a {
		flex: 1;
		color: var(--text);
	}
	.mvp .num {
		font-size: 1.4rem;
	}
	.pib {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px;
		border-bottom: 1px solid var(--rule);
	}
	.avatar {
		position: relative;
		width: 36px;
		height: 36px;
		flex-shrink: 0;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--accent);
		color: var(--accent-ink);
		font-weight: 700;
		font-size: 12px;
	}
	.avatar i {
		position: absolute;
		right: -2px;
		bottom: -2px;
		width: 10px;
		height: 10px;
		border-radius: 50%;
		background: #5e6170;
		box-shadow: 0 0 0 2px var(--panel);
	}
	.avatar i.on {
		background: var(--ok);
	}
	.who {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
	}
	.who a {
		color: var(--text);
		text-decoration: none;
	}
	.who small {
		font-size: 0.75rem;
		color: var(--muted);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.pupil-chip {
		align-self: flex-start;
		margin-top: 0.3rem;
		padding: 0.05rem 0.4rem;
		border-radius: 5px;
		border: 1px solid var(--accent);
		color: var(--accent-tint);
	}
	.be {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.2rem 0.6rem;
		margin-top: 0.35rem;
	}
	.be small {
		white-space: normal;
	}
	.be button {
		min-height: 32px;
		padding: 0 0.7rem;
		font-size: 0.8rem;
	}
	.you-chip {
		margin-left: 0.4rem;
		padding: 0 0.35rem;
		border-radius: 5px;
		background: var(--accent);
		color: var(--accent-ink);
	}
	@media (max-width: 1023px) {
		.body,
		.pair {
			grid-template-columns: minmax(0, 1fr);
		}
	}
	@media (max-width: 767px) {
		.needs {
			grid-template-columns: minmax(0, 1fr);
		}
		.stats {
			display: grid;
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: 0.75rem 1rem;
			width: 100%;
		}
		.stats div {
			padding: 0;
			border-left: 0;
		}
	}
</style>
