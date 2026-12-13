<script lang="ts">
	// The Mentor panel (/team, top, for Experienced and Never Taxi players): your pupil, this week's
	// gifts as cards (send, then confirm), where each sent gift is now, and the bonus you earned.
	import * as brain from './api.ts';
	import type { MentorView, ScoreRow, Side } from './api.ts';
	import { inkOf } from './tones.svelte.ts';
	import { whereLine } from './score.ts';
	import { cards, day, stateLine } from './mentor.ts';

	let { view, row, side, onview }: { view: MentorView; row?: ScoreRow; side: Side; onview: (v: MentorView) => void } = $props();
	let asking = $state(''); // the gift waiting for its confirm
	let stone = $state('fire-stone');
	let busy = $state(false);
	let error = $state('');
	const left = $derived(view.perWeek - view.sent);
	const now = Date.now();
	const badges = (n: number) => `${n} badge${n === 1 ? '' : 's'}`;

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
		{#if view.pupil || view.bonus}<span class="muted">Mentor bonus earned: <b class="num">{view.bonus}</b> points</span>{/if}
	</header>
	{#if !view.pupil}
		<p>Pick a Rookie in the roster below with <b>Be their mentor</b>. You get a quarter of every point they earn, and send them {view.perWeek} gifts a week.</p>
		{#if Object.keys(view.rookies).length === 0}<p class="muted">No Rookies on your side yet.</p>{/if}
		{#if view.switchAt}<p class="muted small">You can pick a new pupil {day(view.switchAt)}.</p>{/if}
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
	{#if !view.pupil}{@render allowance()}{/if}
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
		gap: 0.75rem;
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
