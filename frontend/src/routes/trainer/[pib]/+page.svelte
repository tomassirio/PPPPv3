<script lang="ts">
	// A trainer card (canvas ProfileDesk, ProfilePhone): who, where, the Score and its parts, the
	// party and badges, and the latest Points.
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import { ago } from '#lib/alerts.ts';
	import { gameName, initials, played, sideName } from '#lib/names.ts';
	import { badgeList, bars, sourceLabel, tierColour, whereLine } from '#lib/score.ts';

	const card = $derived(brain.trainer(Number(page.params.pib)));
	let tab = $state<'party' | 'badges'>('party');
	let names = $state<string[]>([]); // species names, National order: the Pokédex's
	brain.dex().then((d) => (names = d.species.map((e) => e.name)), () => {});
	const now = Date.now();
</script>

<main>
	{#await card then c}
		<div class="card" data-side={c.side}>
			<header>
				<span class="avatar">{initials(c.name)}</span>
				<div class="name">
					<h1>{c.name}</h1>
					<p>{sideName[c.side]} · {gameName[c.game]} · #{c.rank}</p>
					<p><b>{c.title}</b> · grade {c.grade}</p>
					<small class="muted">{whereLine(c.where, now)}</small>
				</div>
				<div class="total"><span class="num">{c.score}</span><small>of 1000</small></div>
			</header>

			<div class="tiles">
				<div><span class="num">{c.points}</span><small>Points</small></div>
				<div><span class="num">{c.badges}</span><small>Badges</small></div>
				<div><span class="num">{c.dex}</span><small>Dex</small></div>
				<div><span class="num">{c.turf.toFixed(0)}</span><small>Turf</small></div>
				<div><span class="num">{played(c.playSeconds)}</span><small>Play time</small></div>
			</div>

			<section>
				<div class="parts" aria-label="The Score's parts">
					{#each bars(c.parts) as b (b.key)}<span class={b.key} style:width="{b.width}%" title="{b.label} {b.value} of {b.max}"></span>{/each}
				</div>
				<ul class="legend">
					{#each bars(c.parts) as b (b.key)}<li><i class={b.key}></i>{b.label} <span class="num">{b.value}</span>/{b.max}</li>{/each}
				</ul>
			</section>

			<div class="cols">
				<section>
					<div class="seg" role="tablist">
						<button role="tab" aria-selected={tab === 'party'} onclick={() => (tab = 'party')}>Party</button>
						<button role="tab" aria-selected={tab === 'badges'} onclick={() => (tab = 'badges')}>Badges</button>
					</div>
					{#if tab === 'party'}
						<div class="party">
							{#each c.party as m, i (i)}
								<a class="mon" href="/dex?n={m.dex}">
									<span class="tier" style:background={tierColour[m.tier]}>{m.tier}</span>
									<img class="pi" src={brain.dexSprite(m.dex)} alt="" width="64" height="64" loading="lazy" />
									<b>{names[m.dex - 1] || `No. ${m.dex}`}</b>
									<small>Lv {m.level}</small>
								</a>
							{:else}
								<p class="muted">No Pokémon yet.</p>
							{/each}
						</div>
					{:else}
						<div class="badges">
							{#each badgeList(c.badgeFlags) as got, i (i)}<span class="badge" class:got>{i + 1}</span>{/each}
						</div>
						{#if c.hallOfFame}<p>In the Hall of Fame.</p>{/if}
					{/if}
				</section>

				<section>
					<h2>Recent points</h2>
					<ul class="recent">
						{#each c.recent as p, i (i)}
							<li><span>{sourceLabel(p.source)}</span><span class="num">+{p.points}</span><small class="muted">{ago(p.at, now)}</small></li>
						{:else}
							<li class="muted">None yet.</li>
						{/each}
					</ul>
				</section>
			</div>
		</div>
	{:catch e}
		{#if e instanceof brain.ApiError && e.status === 404}
			<p class="muted">No trainer card yet: it appears with the first report from the game.</p>
		{:else}
			<p class="down" role="alert">{e.message}</p>
		{/if}
	{/await}
</main>

<style>
	.card {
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
		gap: 1.25rem;
		padding: 1.35rem 1.5rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	.avatar {
		width: 68px;
		height: 68px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--accent);
		color: var(--accent-ink);
		font-weight: 700;
		font-size: 1.4rem;
	}
	.name {
		flex: 1;
		min-width: 14rem;
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	.name h1 {
		margin: 0;
	}
	.name p {
		color: var(--accent-tint);
	}
	.total {
		display: flex;
		flex-direction: column;
		align-items: center;
	}
	.total .num {
		font-size: 2.5rem;
		color: var(--accent-tint);
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(7rem, 1fr));
		gap: 0.75rem;
	}
	.tiles div {
		padding: 0.9rem 1rem;
		border-radius: 12px;
		background: var(--panel);
		border: 1px solid var(--border);
		display: flex;
		flex-direction: column;
	}
	.tiles .num {
		font-size: 1.5rem;
	}
	.tiles small {
		color: var(--muted);
	}
	.parts {
		display: flex;
		height: 14px;
		border-radius: 999px;
		overflow: hidden;
		background: var(--surface);
	}
	.story {
		background: var(--accent);
	}
	.pokedex {
		background: #7fd18b;
	}
	.team {
		background: #f2c94c;
	}
	.keyItems {
		background: #7fb5e6;
	}
	.side {
		background: #b48cff;
	}
	.rarities {
		background: #ff7ac6;
	}
	.legend {
		list-style: none;
		margin: 0.75rem 0 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem 1.25rem;
		font-size: 0.85rem;
	}
	.legend i {
		display: inline-block;
		width: 10px;
		height: 10px;
		margin-right: 6px;
		border-radius: 50%;
	}
	.cols {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		gap: 1.5rem;
	}
	.cols .seg {
		margin-bottom: 1rem;
	}
	.party {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0.75rem;
	}
	.mon {
		padding: 0.75rem;
		border-radius: 12px;
		background: var(--panel);
		border: 1px solid var(--border);
		display: flex;
		flex-direction: column;
		gap: 4px;
		text-decoration: none;
	}
	.mon:hover {
		border-color: var(--border-strong);
	}
	.mon img {
		align-self: center;
		width: 64px;
		height: 64px;
	}
	.tier {
		align-self: flex-start;
		padding: 0 0.5rem;
		border-radius: 6px;
		color: var(--bg);
		font-weight: 700;
		font-size: 0.8rem;
	}
	.badges {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		margin-bottom: 1rem;
	}
	.badge {
		width: 40px;
		height: 40px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--surface);
		color: var(--muted);
	}
	.badge.got {
		background: var(--accent);
		color: var(--accent-ink);
	}
	.recent {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.recent li {
		display: grid;
		grid-template-columns: 1fr auto 3rem;
		gap: 0.75rem;
		padding: 0.5rem 0;
		border-top: 1px solid var(--rule);
	}
	.recent small {
		text-align: right;
	}
	@media (max-width: 767px) {
		.cols {
			grid-template-columns: minmax(0, 1fr);
		}
		.party {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
