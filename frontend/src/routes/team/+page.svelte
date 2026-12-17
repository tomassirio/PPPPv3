<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	// Faction war room: priority zones, unified team pulse (chat + activity), and weekly roster with MVP.
	import { page } from '$app/state';
	import { ask } from '#lib/confirm.ts';
	import * as brain from '#lib/api.ts';
	import type { Side, Zone } from '#lib/api.ts';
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

	let pulseTab = $state<'chat' | 'activity' | 'mentor'>('chat');
	let mobTab = $state<'pulse' | 'roster' | 'front'>('pulse');
	let lines = $state<brain.Line[]>([]);
	let draft = $state('');
	let chatError = $state('');
	const loadChat = () => brain.chatHistory('team').then((l) => (lines = l.slice(0, 8).reverse()), () => {});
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

	function zoneStatus(z: Zone, side: Side): { text: string; tone: 'urgent' | 'open' | 'hold' } {
		if (z.magma + z.aqua === 0) return { text: 'Unclaimed', tone: 'open' };
		const oursPct = Math.round((side === 'magma' ? z.share : 1 - z.share) * 100);
		if (z.contested && oursPct < 50) return { text: 'Contested · behind', tone: 'urgent' };
		if (z.contested) return { text: 'Contested', tone: 'urgent' };
		if (oursPct < 50) return { text: 'Behind · rally', tone: 'urgent' };
		if (oursPct >= 95) return { text: 'Holding strong', tone: 'hold' };
		return { text: 'Close fight', tone: 'urgent' };
	}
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
		{@const onlineCount = roster.filter((p) => byPib.get(p.pib)?.where.online).length}
		<div class="team" data-side={t.side}>
			<header class="win hero">
				<span class="emb" data-side={t.side} aria-hidden="true"></span>
				<div class="name">
					<h1>{sideName[t.side]}</h1>
					<p>
						{t.roster.length} Pib{t.roster.length === 1 ? '' : 's'}{#if t.roster.length} · {games(t)}{/if} · strength {t.strength[t.side].toFixed(0)} vs
						{t.strength[other(t.side)].toFixed(0)}
					</p>
				</div>
				<div class="stats">
					<div><span class="num accent">{ours === null ? '–' : `${ours}%`}</span><small>of claimed land</small></div>
					<div><span class="num">{turf.weeks[t.side]}–{turf.weeks[other(t.side)]}</span><small>{turf.season ? 'seasons' : 'weeks'} won</small></div>
					{#if t.handicap[t.side].toFixed(2) !== '1.00'}
						<div><span class="num">×{t.handicap[t.side].toFixed(2)}</span><small>your points count</small></div>
					{/if}
					<div><span class="num">{countdown(turf.nextTick, now)}</span><small>next count</small></div>
				</div>
			</header>

			{#if t.closed[t.side]}<p class="muted closed-note">Your side is closed to newcomers: it is 15% or more stronger.</p>{/if}

			<div class="seg mob-sub" role="tablist" aria-label="Team sections">
				<button type="button" role="tab" aria-selected={mobTab === 'pulse'} onclick={() => (mobTab = 'pulse')}>Chat &amp; Feed</button>
				<button type="button" role="tab" aria-selected={mobTab === 'roster'} onclick={() => (mobTab = 'roster')}>Roster</button>
				<button type="button" role="tab" aria-selected={mobTab === 'front'} onclick={() => (mobTab = 'front')}>Frontlines</button>
			</div>

			<div class="body" data-mob={mobTab}>
				<div class="left">
					<section class="front">
						<div class="sec-head">
							<h2>Where {short[t.side]} needs you</h2>
							<a class="sec-link" href="/turf">Full map →</a>
						</div>
						<div class="needs">
							{#each needs(turf.zones, t.side, here) as n (n.zone.id)}
								{@const l = lead(n.zone)}
								{@const pct = Math.round(n.zone.share * 100)}
								{@const st = zoneStatus(n.zone, t.side)}
								<a class="need win" href="/turf/{n.zone.id}" data-side={n.zone.contested ? undefined : (l.side ?? undefined)}>
									<div class="need-top">
										<b>{n.zone.name}</b>
										{#if n.zone.weight > 1}<span class="wt num">×{n.zone.weight}</span>{/if}
									</div>
									<span class="why" data-tone={st.tone}>{st.text}</span>
									{#if n.zone.magma + n.zone.aqua > 0}
										<span class="bar need-bar" style:--m={pct} aria-hidden="true"></span>
										<span class="split small">
											<span class="ink side-val" data-side="magma"><span class="emb side-ico" data-side="magma" aria-hidden="true"></span>{pct}%</span>
											<span class="ink side-val" data-side="aqua">{100 - pct}%<span class="emb side-ico" data-side="aqua" aria-hidden="true"></span></span>
										</span>
									{:else}
										<span class="bar need-bar empty" aria-hidden="true"></span>
										<span class="small muted">No points yet</span>
									{/if}
									<span class="go">{n.zone.magma + n.zone.aqua ? 'View zone →' : 'Claim →'}</span>
								</a>
							{/each}
						</div>
					</section>

					<section class="win pulse">
						<div class="pulse-head">
							<div class="seg pulse-tabs" role="tablist" aria-label="Team chat, activity, and mentorship">
								<button type="button" role="tab" aria-selected={pulseTab === 'chat'} onclick={() => (pulseTab = 'chat')}>
									Team chat
								</button>
								<button type="button" role="tab" aria-selected={pulseTab === 'activity'} onclick={() => (pulseTab = 'activity')}>
									Activity {#if feed.length}<span class="pill num">{feed.length}</span>{/if}
								</button>
								{#if mv?.can === ''}
									{@const rookieCount = Object.keys(mv.rookies).length}
									<button type="button" role="tab" aria-selected={pulseTab === 'mentor'} onclick={() => (pulseTab = 'mentor')}>
										Mentor
										{#if mv.pupil}
											<span class="pill accent-pill">1</span>
										{:else if rookieCount > 0}
											<span class="pill num">{rookieCount}</span>
										{/if}
									</button>
								{/if}
							</div>
							{#if pulseTab === 'chat'}
								<a class="sec-link" href="/play?chat=team">Open in Play →</a>
							{/if}
						</div>

						{#if pulseTab === 'chat'}
							<div class="chat">
								<ul>
									{#each lines as l (l.id)}
										<li>
											<b class="ink" data-side={t.side} style:color={inkOf(l.from)}>{l.from.handle}</b>
											<span class="msg">{l.text}</span>
										</li>
									{:else}
										<li class="muted empty-line">Quiet so far. Rally your team before the next count.</li>
									{/each}
								</ul>
								<form onsubmit={send}>
									<input bind:value={draft} placeholder="Message {sideName[t.side]}…" aria-label="Message {sideName[t.side]}" maxlength="500" />
									<button type="submit" class="primary">Send</button>
								</form>
								{#if chatError}<p class="down small" role="alert">{chatError}</p>{/if}
							</div>
						{:else if pulseTab === 'mentor' && mv?.can === ''}
							<div class="mentor-pane">
								<MentorPanel
									view={mv}
									row={mv.pupil ? byPib.get(mv.pupil.pib) : undefined}
									side={t.side}
									{roster}
									{byPib}
									onview={(v) => (mv = v)}
									onpick={pick}
								/>
							</div>
						{:else}
							<ul class="feed">
								{#each feed.slice(0, 12) as e (e.id)}
									<li>
										<span>
											<b class="ink" data-side={e.side} style:color={inkOf(e)}>{e.name}</b>
											{said(e.source)}{e.zone ? ` in ${names.get(e.zone) ?? e.zone}` : ''}
										</span>
										<b class="num pts">+{e.points.toFixed(1)}</b>
										<small class="muted">{ago(e.at, now)}</small>
									</li>
								{:else}
									<li class="muted empty-line">Nothing yet this week. The first catch counts.</li>
								{/each}
							</ul>
						{/if}
					</section>
				</div>

				<aside class="right">
					{#if mv && me?.mode === 'rookie'}
						{@const v = mv}
						<div class="rookie-mentors">
							<YourMentors mentors={v.mentors} side={t.side} ondrop={(pib) => (mv = { ...v, mentors: v.mentors.filter((m) => m.pib !== pib) })} />
						</div>
					{/if}

					<section class="win roster-card">
						<div class="sec-head">
							<h2>Roster</h2>
							<span class="online-pill">
								<i class:on={onlineCount > 0} aria-hidden="true"></i>
								{onlineCount} online
							</span>
						</div>
						<p class="sub-label label">POINTS THIS WEEK</p>
						{#if mentorError}<p class="down small mentor-err" role="alert">{mentorError}</p>{/if}
						<div class="roster-list">
							{#each roster as p, i (p.pib)}
								{@const r = byPib.get(p.pib)}
								{@const isMvp = mvp?.pib === p.pib}
								<div class="pib" class:you={p.pib === me?.id} class:is-mvp={isMvp}>
									<span class="rank-num num">{i + 1}</span>
									<span class="avatar">
										<Avatar name={p.name} picture={p.picture ?? r?.picture} />
										<i class:on={r?.where.online} role="img" aria-label={r?.where.online ? 'online' : 'offline'}></i>
									</span>
									<span class="who">
										<span class="who-row">
											<a href="/trainer/{p.pib}"><b>{p.name}</b></a>
											{#if isMvp}<span class="mvp-chip label" title="MVP of the week">★ MVP</span>{/if}
											{#if p.pib === me?.id}<span class="you-chip label">YOU</span>{/if}
										</span>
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
									<b class="num ink pts-col" data-side={t.side}>+{r?.week ?? 0}</b>
								</div>
							{/each}
						</div>
					</section>
				</aside>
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
	main {
		display: flex;
		flex-direction: column;
		height: calc(100dvh - 48px);
		overflow: hidden;
		padding: 0.85rem 1.5rem 1rem;
	}
	.tabs {
		flex: none;
		align-self: flex-start;
		margin-bottom: 0.65rem;
	}
	.team {
		flex: 1;
		height: 100%;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
	}
	p {
		margin: 0;
	}
	.sec-head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 0.75rem;
		margin-bottom: 0.55rem;
	}
	.sec-head h2 {
		margin: 0;
		font-size: 1rem;
	}
	.sec-link {
		font-size: 0.82rem;
		color: var(--accent-tint);
		text-decoration: none;
	}
	.sec-link:hover {
		text-decoration: underline;
	}
	.small {
		font-size: 0.78rem;
	}
	.hero {
		flex: none;
		position: relative;
		overflow: hidden;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.85rem 1.25rem;
		padding: 0.85rem 1.15rem;
		border-color: color-mix(in srgb, var(--accent) 32%, var(--border));
		background:
			radial-gradient(ellipse 65% 130% at 8% 50%, color-mix(in srgb, var(--accent) 16%, transparent), transparent 68%),
			var(--panel);
	}
	.name {
		flex: 1;
		min-width: 15rem;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.name h1 {
		margin: 0;
		font-size: 1.4rem;
		line-height: 1.15;
	}
	.name p {
		font-size: 0.84rem;
		color: var(--accent-tint);
	}
	.stats {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem 0;
	}
	.stats div {
		padding: 0 1rem;
		border-left: 1px solid var(--border);
	}
	.stats div:first-child {
		padding-left: 0;
		border-left: 0;
	}
	.stats .num {
		display: block;
		font-size: 1.3rem;
		font-weight: 700;
		line-height: 1.15;
	}
	.stats .accent {
		color: var(--accent-tint);
	}
	.stats small {
		font-size: 0.72rem;
		color: var(--muted);
	}
	.closed-note {
		flex: none;
		font-size: 0.82rem;
	}

	.body {
		flex: 1;
		min-height: 0;
		display: grid;
		grid-template-columns: minmax(0, 1fr) 370px;
		gap: 1rem;
		align-items: stretch;
	}
	.left,
	.right {
		height: 100%;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
		min-width: 0;
	}
	.front {
		flex: none;
	}
	.rookie-mentors {
		flex: none;
	}

	.needs {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0.65rem;
	}
	.need {
		display: flex;
		flex-direction: column;
		gap: 4px;
		padding: 0.7rem 0.85rem;
		text-decoration: none;
		border-top: 3px solid var(--contested);
		font-size: 0.86rem;
		transition: transform var(--in), border-color var(--in);
	}
	.need[data-side] {
		border-top-color: var(--accent);
	}
	.need:hover {
		transform: translateY(-2px);
		border-color: var(--border-strong);
	}
	.need-top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.4rem;
	}
	.wt {
		font-size: 0.72rem;
		font-weight: 700;
		padding: 1px 6px;
		border-radius: 999px;
		background: var(--sunk);
		border: 1px solid var(--border);
		color: var(--text-2);
	}
	.why {
		font-size: 0.78rem;
		color: var(--muted);
	}
	.why[data-tone='urgent'] {
		color: var(--contested);
	}
	.why[data-tone='hold'] {
		color: var(--ok);
	}
	.need-bar {
		height: 5px;
		margin: 4px 0 2px;
	}
	.need-bar.empty {
		background: var(--sunk);
	}
	.split {
		display: flex;
		justify-content: space-between;
		gap: 0.5rem;
	}
	.go {
		margin-top: auto;
		padding-top: 0.35rem;
		color: var(--accent-tint);
		font-weight: 600;
		font-size: 0.82rem;
	}

	.pulse {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}
	.pulse-head {
		flex: none;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
	}
	.pulse-tabs {
		margin: 0;
	}
	.pill {
		margin-left: 0.35rem;
		padding: 0 0.4rem;
		border-radius: 999px;
		font-size: 0.72rem;
		background: var(--sunk);
		color: var(--text-2);
	}
	.accent-pill {
		background: var(--accent-soft);
		color: var(--accent-tint);
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.empty-line {
		padding: 1rem 0;
		font-size: 0.88rem;
	}
	.chat {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
	}
	.chat ul {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		display: flex;
		flex-direction: column;
		gap: 0.35rem;
		padding-right: 0.2rem;
	}
	.chat li {
		display: flex;
		gap: 0.55rem;
		padding: 0.35rem 0.5rem;
		border-radius: 8px;
		background: var(--sunk);
		font-size: 0.88rem;
		overflow-wrap: anywhere;
	}
	.chat li.empty-line {
		background: transparent;
		padding-left: 0;
	}
	.chat form {
		flex: none;
		display: flex;
		gap: 0.5rem;
		margin-top: 0.65rem;
	}
	.chat input {
		flex: 1;
		min-width: 0;
		min-height: 44px;
		padding: 0 0.8rem;
		border-radius: 9px;
		border: 1px solid var(--border);
		background: var(--sunk);
		color: var(--text);
		font: inherit;
		font-size: 16px;
	}
	.side-ico {
		--s: 14px;
	}
	.side-val {
		display: inline-flex;
		align-items: center;
		gap: 4px;
	}
	.mob-sub {
		display: none;
	}
	@media (max-width: 767px) {
		.mob-sub {
			display: inline-flex;
			width: 100%;
		}
		.mob-sub button {
			flex: 1;
		}
		.body[data-mob='pulse'] .front,
		.body[data-mob='pulse'] .right {
			display: none;
		}
		.body[data-mob='roster'] .left {
			display: none;
		}
		.body[data-mob='front'] .pulse,
		.body[data-mob='front'] .right {
			display: none;
		}
	}
	.feed {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding-right: 0.2rem;
	}
	.feed li {
		display: grid;
		grid-template-columns: 1fr auto 2.8rem;
		align-items: baseline;
		gap: 0.5rem;
		padding: 0.5rem 0;
		border-top: 1px solid var(--rule);
		font-size: 0.86rem;
	}
	.feed li:first-child {
		border-top: 0;
		padding-top: 0;
	}
	.feed .pts {
		color: var(--accent-tint);
	}
	.feed small {
		text-align: right;
	}
	.mentor-pane {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding-right: 0.2rem;
	}
	.mentor-pane > :global(.mentor:not(.compact)) {
		border: 0;
		padding: 0;
		background: transparent;
		box-shadow: none;
	}

	.roster-card {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
	}
	.roster-card .sec-head {
		flex: none;
		margin-bottom: 0.2rem;
	}
	.sub-label {
		flex: none;
		font-size: 0.68rem;
		color: var(--muted);
		margin-bottom: 0.55rem;
	}
	.mentor-err {
		flex: none;
		margin-bottom: 0.45rem;
	}
	.online-pill {
		display: inline-flex;
		align-items: center;
		gap: 0.35rem;
		font-size: 0.78rem;
		color: var(--muted);
	}
	.online-pill i {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: #5e6170;
	}
	.online-pill i.on {
		background: var(--ok);
	}
	.roster-list {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		display: flex;
		flex-direction: column;
		gap: 0.35rem;
		padding-right: 0.2rem;
	}
	.pib {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px 10px;
		border-radius: 10px;
		border: 1px solid transparent;
	}
	.pib.you {
		background: color-mix(in srgb, var(--accent) 10%, var(--sunk));
		border-color: color-mix(in srgb, var(--accent) 28%, transparent);
	}
	.pib.is-mvp {
		box-shadow: inset 3px 0 0 var(--gold);
	}
	.rank-num {
		width: 1.1rem;
		text-align: center;
		font-size: 0.78rem;
		color: var(--muted);
		flex-shrink: 0;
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
		gap: 2px;
	}
	.who-row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.35rem;
	}
	.who a {
		color: var(--text);
		text-decoration: none;
	}
	.who a:hover {
		text-decoration: underline;
	}
	.who small {
		font-size: 0.75rem;
		color: var(--muted);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.mvp-chip {
		padding: 0.05rem 0.38rem;
		border-radius: 5px;
		background: color-mix(in srgb, var(--gold) 20%, transparent);
		color: var(--gold);
		font-size: 0.64rem;
	}
	.you-chip {
		padding: 0.05rem 0.35rem;
		border-radius: 5px;
		background: var(--accent);
		color: var(--accent-ink);
		font-size: 0.64rem;
	}
	.pupil-chip {
		align-self: flex-start;
		margin-top: 0.25rem;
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
		margin-top: 0.3rem;
	}
	.be small {
		white-space: normal;
	}
	.be button {
		min-height: 30px;
		padding: 0 0.65rem;
		font-size: 0.78rem;
	}
	.pts-col {
		font-size: 0.95rem;
		flex-shrink: 0;
	}

	@media (max-width: 1023px) {
		main {
			height: auto;
			overflow: visible;
			padding: 1.25rem 1.25rem 2rem;
		}
		.team,
		.body,
		.left,
		.right,
		.pulse,
		.chat,
		.roster-card {
			height: auto;
			flex: none;
		}
		.body {
			grid-template-columns: minmax(0, 1fr);
			align-items: start;
		}
		.chat ul {
			min-height: 7.5rem;
			overflow-y: visible;
			padding-right: 0;
		}
		.feed,
		.mentor-pane,
		.roster-list {
			overflow-y: visible;
			padding-right: 0;
		}
	}
	@media (max-width: 767px) {
		main {
			padding: 1rem 1rem 2rem;
		}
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
