<script lang="ts">
	import * as brain from '#lib/api.ts';
	import type { Side } from '#lib/api.ts';
	import { gameName, initials, sideName } from '#lib/names.ts';
	import { claimed, countdown } from '#lib/turf.ts';

	const data = Promise.all([brain.team(), brain.turf(), brain.me()]);
	const other = (s: Side): Side => (s === 'magma' ? 'aqua' : 'magma');
	const short: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };
	const pct = (share: number) => `${Math.round(share * 100)}%`;
	const games = (t: brain.Team) =>
		new Intl.ListFormat('en', { type: 'conjunction' }).format([...new Set(t.roster.map((p) => gameName[p.game]))]);
</script>

<main>
	{#await data then [t, turf, me]}
		{@const share = claimed(turf.held)}
		{@const ours = share === null ? null : t.side === 'magma' ? share : 100 - share}
		{@const strongest = Math.max(1, ...t.roster.map((p) => p.strength))}
		<div class="team" data-side={t.side}>
			<header>
				<img class="pi" src="/ui/{t.side}.png" alt="" width="96" height="96" />
				<div class="name">
					<h1>{sideName[t.side]}</h1>
					<p>
						{t.roster.length} Pib{t.roster.length === 1 ? '' : 's'}{#if t.roster.length} · {games(t)}{/if} · strength {t.strength[t.side].toFixed(0)} against
						{t.strength[other(t.side)].toFixed(0)}
					</p>
				</div>
				<div class="stats">
					<div><span class="num accent">{ours === null ? '–' : `${ours}%`}</span><small>of claimed land</small></div>
					<div><span class="num">{turf.weeks[t.side]} – {turf.weeks[other(t.side)]}</span><small>weeks won</small></div>
					<div><span class="num">×{t.handicap[t.side].toFixed(2)}</span><small>your points count</small></div>
					<div><span class="num">{countdown(turf.nextTick, Date.now())}</span><small>to the next count</small></div>
				</div>
			</header>
			{#if t.closed[t.side]}<p class="muted">Your side is closed to newcomers: it is 15% or more stronger.</p>{/if}

			<div class="cols">
				<section>
					<h2>Where {short[t.side]} needs you</h2>
					{#each t.needYou as z (z.id)}
						<a class="need" href="/turf/{z.id}">
							<i class={other(t.side)}></i>
							<b>{z.name}</b>
							<span class="muted">{pct(t.side === 'magma' ? z.share : 1 - z.share)} ours</span>
						</a>
					{:else}
						<p class="muted">Nowhere contested is going against us.</p>
					{/each}
				</section>

				<!-- The screen's one window: the roster, your own row marked with the game's cursor. -->
				<section class="win">
					<h2>Roster</h2>
					{#each t.roster as p (p.pib)}
						<div class="pib" class:you={p.pib === me?.id} class:away={!p.active}>
							<span class="cursor num" aria-hidden="true">{p.pib === me?.id ? '▶' : ''}</span>
							<span class="avatar">{initials(p.name)}<i class:on={p.active}></i></span>
							<span class="who">
								<b>{p.name}</b>
								<small>{gameName[p.game]}{#if p.pib === me?.id} · you{/if}{#if p.defector} · Defector{/if}{#if !p.active} · inactive{/if}</small>
							</span>
							<span class="track"><span style:width="{(p.strength / strongest) * 100}%"></span></span>
							<span class="num">{p.strength.toFixed(0)}</span>
						</div>
					{/each}
				</section>
			</div>
		</div>
	{:catch e}
		{#if e instanceof brain.ApiError && e.status === 404}
			<p class="muted">You have no team yet: <a href="/start">start a run</a>.</p>
		{:else}
			<p class="down" role="alert">{e.message}</p>
		{/if}
	{/await}
</main>

<style>
	.team {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
	}
	p {
		margin: 0;
	}
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 1.5rem;
		padding: 1.35rem 1.5rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	.name {
		flex: 1;
		min-width: 16rem;
		display: flex;
		flex-direction: column;
		gap: 6px;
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
		font-size: 1.75rem;
	}
	.stats .accent {
		color: var(--accent-tint);
	}
	.stats small {
		font-size: 0.75rem;
		color: var(--muted);
	}
	.cols {
		display: grid;
		grid-template-columns: minmax(0, 1.1fr) minmax(0, 1fr);
		gap: 20px;
		align-items: start;
	}
	.need {
		display: flex;
		align-items: center;
		gap: 14px;
		padding: 12px 14px;
		margin-top: 8px;
		border-radius: 10px;
		background: var(--panel);
		border: 1px solid var(--border);
		text-decoration: none;
		transition: border-color 120ms ease, background 120ms ease;
	}
	.need:hover {
		border-color: var(--border-strong);
		background: var(--raised);
	}
	.need i {
		width: 6px;
		align-self: stretch;
		border-radius: 4px;
	}
	.need i.magma {
		background: var(--magma);
	}
	.need i.aqua {
		background: var(--aqua);
	}
	.need b {
		flex: 1;
	}
	.win h2 {
		margin-bottom: 10px;
		font-size: 0.95rem;
		font-weight: 700;
	}
	.pib {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 10px 8px;
		border-bottom: 1px solid var(--rule);
	}
	.away .who b {
		color: var(--muted);
	}
	.cursor {
		width: 14px;
		color: var(--accent);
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
		box-shadow: 0 0 0 2px var(--surface);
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
	.who small {
		font-size: 0.75rem;
		color: var(--muted);
	}
	.track {
		width: 90px;
		height: 6px;
		border-radius: 999px;
		background: var(--bg);
		border: 1px solid var(--border);
	}
	.track span {
		display: block;
		height: 100%;
		border-radius: 999px;
		background: var(--accent);
	}
	.pib > .num:last-child {
		width: 3rem;
		text-align: right;
	}
	@media (max-width: 1023px) {
		.cols {
			grid-template-columns: minmax(0, 1fr);
		}
	}
	@media (max-width: 767px) {
		.track {
			display: none;
		}
	}
</style>
