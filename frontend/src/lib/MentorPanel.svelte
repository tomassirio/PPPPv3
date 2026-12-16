<script lang="ts">
	// The Mentor panel (/team, top, for Experienced and USOABDNTT players): your pupil, this week's
	// gifts as cards (send, then confirm), where each sent gift is now, and the bonus you earned.
	import * as brain from './api.ts';
	import type { MentorView, ScoreRow, Side, Team } from './api.ts';
	import Avatar from './Avatar.svelte';
	import { gameName } from './names.ts';
	import { inkOf } from './tones.svelte.ts';
	import { whereLine } from './score.ts';
	import { cards, day, rookieReason, stateLine } from './mentor.ts';

	type RosterMember = Team['roster'][number];

	let {
		view,
		row,
		side,
		roster = [],
		byPib = new Map<number, ScoreRow>(),
		onview,
		onpick
	}: {
		view: MentorView;
		row?: ScoreRow;
		side: Side;
		roster?: RosterMember[];
		byPib?: Map<number, ScoreRow>;
		onview: (v: MentorView) => void;
		onpick?: (p: RosterMember) => void;
	} = $props();
	let asking = $state(''); // the gift waiting for its confirm
	let stone = $state('fire-stone');
	let busy = $state(false);
	let error = $state('');
	const left = $derived(view.perWeek - view.sent);
	const now = Date.now();
	const badges = (n: number) => `${n} badge${n === 1 ? '' : 's'}`;

	const candidates = $derived(
		roster
			.filter((p) => view.rookies[p.pib] !== undefined)
			.map((p) => ({
				member: p,
				score: byPib.get(p.pib),
				code: view.rookies[p.pib],
				reason: rookieReason(view.rookies[p.pib], view.switchAt)
			}))
			.sort((a, b) => Number(!!a.reason) - Number(!!b.reason))
	);

	async function send(id: string) {
		error = '';
		busy = true;
		try {
			onview(await brain.sendGift(id));
			asking = '';
		} catch (e) {
			error = (e as Error).message;
		}
		busy = false;
	}
</script>

{#snippet allowance()}
	<p class="allow">
		<b>Gifts this week: {view.sent} of {view.perWeek}</b>
		<span class="muted">{left <= 0 ? `· ${view.perWeek} more on Monday` : view.pupil ? '· they land in their PC' : ''}</span>
	</p>
{/snippet}

<section class="win mentor" aria-label="Mentor">
	<header>
		<h2>Mentor</h2>
		{#if view.pupil || view.bonus}
			<span class="muted">Mentor bonus earned: <b class="num">{view.bonus}</b> points</span>
		{:else}
			<span class="status-pill">No pupil yet</span>
		{/if}
	</header>

	{#if !view.pupil}
		<div class="perks">
			<div class="perk">
				<span class="perk-ico"><img src={brain.noteItemIcon('Amulet Coin')} alt="" width="24" height="24" /></span>
				<div>
					<b>+25% Bonus Points</b>
					<p>Earn a quarter of every point your Rookie scores, automatically.</p>
				</div>
			</div>
			<div class="perk">
				<span class="perk-ico"><img src={brain.noteItemIcon('Rare Candy')} alt="" width="24" height="24" /></span>
				<div>
					<b>{view.perWeek} Gifts / Week</b>
					<p>Send Poké Balls, potions &amp; evolution stones straight to their PC.</p>
				</div>
			</div>
			<div class="perk">
				<span class="perk-ico"><img src={brain.noteItemIcon('Soothe Bell')} alt="" width="24" height="24" /></span>
				<div>
					<b>Guide on Watch</b>
					<p>Help when they call for backup. Up to 2 mentors per Rookie.</p>
				</div>
			</div>
		</div>

		<div class="rookie-section">
			<div class="sec-row">
				<span class="label">ROOKIES ON YOUR SIDE</span>
				{#if candidates.length}
					<span class="muted small">{candidates.filter((c) => !c.reason).length} available</span>
				{/if}
			</div>

			{#if candidates.length}
				<ul class="rookie-list">
					{#each candidates as c (c.member.pib)}
						<li>
							<span class="r-av">
								<Avatar name={c.member.name} picture={c.member.picture ?? c.score?.picture} />
								<i class:on={c.score?.where.online} aria-hidden="true"></i>
							</span>
							<div class="r-info">
								<a href="/trainer/{c.member.pib}"><b>{c.member.name}</b></a>
								<small class="muted">
									{[gameName[c.member.game], c.score ? badges(c.score.badges) : '', c.score ? whereLine(c.score.where, now) : '']
										.filter(Boolean)
										.join(' · ')}
								</small>
							</div>
							{#if c.reason}
								<span class="reason-pill">{c.reason}</span>
							{:else if onpick}
								<button type="button" class="primary pick-btn" onclick={() => onpick(c.member)}>Be their mentor</button>
							{/if}
						</li>
					{/each}
				</ul>
			{:else}
				<div class="no-rookies">
					<img class="nr-ico" src={brain.noteItemIcon('Poké Ball')} alt="" width="28" height="28" />
					<div class="nr-copy">
						<b>No Rookies on your side yet</b>
						<p>
							Anyone who starts a run in <b>Rookie</b> mode on your team will appear right here (and in the Roster).
							Click <b>Be their mentor</b> next to their name to pair up — you can switch pupils once a week.
						</p>
					</div>
				</div>
			{/if}

			{#if view.switchAt}<p class="muted small">You can pick a new pupil {day(view.switchAt)}.</p>{/if}
		</div>
	{:else}
		{@const p = view.pupil}
		<p class="pupil">
			<span class="label">YOUR PUPIL</span>
			<a href="/trainer/{p.pib}"><b class="ink" data-side={side} style:color={inkOf({ pib: p.pib, side })}>{p.name}</b></a>
			<span class="muted">{['Rookie', row && whereLine(row.where, now), row && badges(row.badges)].filter(Boolean).join(' · ')}</span>
		</p>
		{@render allowance()}
		<div class="gifts">
			{#each cards(view.gifts) as group (group[0].id)}
				{@const g = group.find((x) => x.id === stone) ?? group[0]}
				<div class="gift" class:used={g.used}>
					<b>{group.length > 1 ? 'Evolution stone' : g.name} <span class="num muted">×{g.qty}</span></b>
					{#if group.length > 1}
						<select bind:value={stone} aria-label="Which stone">
							{#each group as s (s.id)}<option value={s.id}>{s.name}</option>{/each}
						</select>
					{/if}
					<small class="muted">{g.why}{#if g.once}<br />Once per pupil{/if}</small>
					{#if g.used}
						<span class="done muted">Sent already</span>
					{:else if asking === g.id}
						<span class="confirm">
							<button type="button" class="primary" disabled={busy} onclick={() => send(g.id)}>Send to {p.name}</button>
							<button type="button" onclick={() => (asking = '')}>Cancel</button>
						</span>
					{:else}
						<button type="button" disabled={left <= 0} onclick={() => (asking = g.id)}>Send</button>
					{/if}
				</div>
			{/each}
		</div>
		{#if error}<p class="down" role="alert">{error}</p>{/if}
		{#if view.switchAt}<p class="muted small">You can pick a new pupil {day(view.switchAt)}.</p>{/if}
	{/if}
	{#if view.week.length}
		<span class="label">SENT THIS WEEK</span>
		<ul class="sent" aria-label="Sent this week">
			{#each view.week as s (s.id)}
				<li><span>{s.what} to {s.to}</span><span class="state" data-state={s.state}>{stateLine(s)}</span></li>
			{/each}
		</ul>
	{/if}
</section>

<style>
	.mentor {
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
	}
	.status-pill {
		font-family: var(--font-label);
		font-size: 0.65rem;
		font-weight: 700;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		padding: 2px 8px;
		border-radius: 999px;
		color: var(--muted);
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.perks {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0.55rem;
	}
	@media (max-width: 680px) {
		.perks {
			grid-template-columns: minmax(0, 1fr);
		}
	}
	.perk {
		display: grid;
		grid-template-columns: 34px minmax(0, 1fr);
		align-items: start;
		gap: 0.6rem;
		padding: 0.68rem 0.75rem;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.perk-ico {
		width: 34px;
		height: 34px;
		border-radius: 8px;
		display: grid;
		place-items: center;
		background: color-mix(in srgb, var(--accent) 12%, var(--panel));
		border: 1px solid color-mix(in srgb, var(--accent) 30%, var(--border));
		flex: none;
	}
	.perk-ico img,
	.nr-ico {
		image-rendering: pixelated;
		object-fit: contain;
		display: block;
	}
	.perk b {
		display: block;
		font-size: 0.84rem;
		margin-bottom: 0.16rem;
	}
	.perk p {
		font-size: 0.75rem;
		line-height: 1.4;
		color: var(--muted);
	}
	.rookie-section {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
	}
	.sec-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
	}
	.rookie-list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 0.4rem;
	}
	.rookie-list li {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 0.65rem;
		padding: 0.55rem 0.75rem;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.r-av {
		position: relative;
		display: inline-flex;
	}
	.r-av i {
		position: absolute;
		right: -1px;
		bottom: -1px;
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--muted);
		border: 2px solid var(--sunk);
	}
	.r-av i.on {
		background: var(--ok);
	}
	.r-info {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.r-info a {
		text-decoration: none;
		color: var(--text);
		font-size: 0.88rem;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.r-info a:hover {
		text-decoration: underline;
	}
	.r-info small {
		font-size: 0.74rem;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.pick-btn {
		min-height: 30px;
		padding: 0 0.75rem;
		font-size: 0.78rem;
		white-space: nowrap;
	}
	.reason-pill {
		font-size: 0.72rem;
		color: var(--muted);
		padding: 3px 9px;
		border-radius: 999px;
		background: var(--panel);
		border: 1px solid var(--border);
		white-space: nowrap;
	}
	.no-rookies {
		display: grid;
		grid-template-columns: 38px minmax(0, 1fr);
		align-items: start;
		gap: 0.7rem;
		padding: 0.8rem 0.9rem;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px dashed var(--border-strong);
	}
	.nr-ico {
		padding: 5px;
		border-radius: 8px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	.nr-copy b {
		display: block;
		font-size: 0.86rem;
		margin-bottom: 0.2rem;
	}
	.nr-copy p {
		font-size: 0.78rem;
		line-height: 1.48;
		color: var(--text-2);
	}
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0.25rem 1rem;
	}
	h2 {
		margin: 0;
		font-size: 1rem;
		flex: 1;
	}
	p {
		margin: 0;
	}
	.small {
		font-size: 0.8rem;
	}
	.pupil {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0.25rem 0.6rem;
	}
	.pupil a {
		text-decoration: none;
	}
	.pupil b {
		font-size: 1.15rem;
	}
	.gifts {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 0.6rem;
	}
	@media (max-width: 640px) {
		.gifts {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	.gift {
		display: flex;
		flex-direction: column;
		gap: 0.35rem;
		padding: 0.75rem;
		border: 1px solid var(--border);
		border-radius: 10px;
		background: var(--sunk);
		font-size: 0.88rem;
	}
	.gift small {
		flex: 1;
		font-size: 0.78rem;
	}
	.gift.used {
		opacity: 0.5;
	}
	.gift button,
	.gift select {
		min-height: 36px;
	}
	.gift select {
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--panel);
		color: var(--text);
		font: inherit;
		padding: 0 0.4rem;
	}
	@media (pointer: coarse) {
		.gift button,
		.gift select {
			min-height: 44px;
		}
		.gift select {
			font-size: 16px;
		}
	}
	.confirm {
		display: flex;
		flex-direction: column;
		gap: 0.35rem;
	}
	.done {
		min-height: 36px;
		display: flex;
		align-items: center;
	}
	.sent {
		list-style: none;
		margin: -0.5rem 0 0;
		padding: 0;
		font-size: 0.85rem;
	}
	.sent li {
		display: flex;
		justify-content: space-between;
		gap: 1rem;
		padding: 0.4rem 0;
		border-top: 1px solid var(--rule);
	}
	.state {
		color: var(--muted);
		text-align: right;
	}
	.state[data-state='delivered'] {
		color: var(--ok);
	}
	.state[data-state='full'] {
		color: var(--alert);
	}
</style>
