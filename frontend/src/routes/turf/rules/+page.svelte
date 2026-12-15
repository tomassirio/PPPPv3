<script lang="ts">
	// The rules (canvas RulesDesk, RulesPhone): every number from the brain's own constants, and the
	// worked example paid as the game would pay you now.
	import * as brain from '#lib/api.ts';
	import { example, pct, x } from '#lib/rules.ts';

	let r = $state<brain.Rules | null>(null);
	let today = $state<brain.Today | null>(null);
	let error = $state('');
	brain.rules().then((v) => (r = v), (e) => (error = e.message));
	brain.today().then((t) => (today = t), () => {});

	// The heavier zones, by weight: "×5 Ever Grande, Sootopolis".
	const groups = (ws: { name: string; weight: number }[]) =>
		[...new Set(ws.map((w) => w.weight))].map((n) => `×${n} ${ws.filter((w) => w.weight === n).map((w) => w.name).join(', ')}`);
</script>

<main>
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	<header>
		<p class="crumb"><a href="/turf">Turf</a> › Rules</p>
		<div class="title">
			<h1>How the turf war works</h1>
			{#if today}<span class="today label">Today: {x(today.used)} of {x(today.cap)} used</span>{/if}
		</div>
	</header>

	{#if r}
		{@const ex = example(r)}
		<ol class="rules">
			<li style:--ink="var(--contested)">
				<h2><span class="n">1</span>Earning influence</h2>
				<pre>catch +{x(r.points.catch)} · trainer +{x(r.points.trainer)} · badge +{x(r.points.badge)}
invasion won +{x(r.points.invasion)} · a ghost's +{x(r.points.ghost)}
playing: {x(r.presenceBase)} × top level ÷ {r.presenceLevel} every {r.presenceEvery} min</pre>
				<p>
					What you do in a zone counts for your side there; a badge counts in its gym's town, a blackout gives the other side +{x(r.points.blackout)}.
					At most {x(r.cap)} a day per Pib ({x(r.presenceCap)} of it from playing); invasions come on top.
				</p>
			</li>
			<li style:--ink="var(--magma-tint)">
				<h2><span class="n">2</span>Holding a zone</h2>
				<pre>share = ours ÷ (ours + theirs)
more points holds · counted at {r.tick}
{pct(r.contested[0])} to {pct(r.contested[1])}: contested</pre>
				<p>
					Every night at {r.tick} ({r.tz.replaceAll('_', ' ')}) the map is counted: the side with more points holds each zone, a tie keeps the holder.
					A contested zone stays held but brings no tint and adds nothing to strength.
				</p>
			</li>
			<li style:--ink="var(--aqua-tint)">
				<h2><span class="n">3</span>Decay</h2>
				<pre>each night: points × {x(r.decay)}</pre>
				<p>Leave a zone alone and it drifts away. Keep playing there to keep it.</p>
			</li>
			<li style:--ink="var(--magma-tint)">
				<h2><span class="n">4</span>Home ground</h2>
				<pre>Magma on land × {x(r.home.magma)}
Aqua at sea × {x(r.home.aqua)}</pre>
				<p>Magma pushes on routes and towns, Aqua on the sea. A zone's holder tints its towns and routes in everyone's game: Magma red, Aqua blue.</p>
			</li>
			<li style:--ink="var(--ok)">
				<h2><span class="n">5</span>Keeping it fair</h2>
				<pre>handicap = their strength ÷ ours, {x(r.handicapMin)} to {x(r.handicapMax)}
now: Magma × {x(r.handicap.magma)} · Aqua × {x(r.handicap.aqua)}
Rookie × {x(r.modes.rookie)} · Never Taxi × {x(r.modes.nuzlocke)}</pre>
				<p>
					A side's strength is its active Pibs' Trainer Scores (points on {r.activeDays} of the last {r.activeWindow} days), more for a side holding more of Hoenn.
					A side {pct(r.closedAt - 1)} stronger takes no new Pibs. After the Champion: Never Taxi × {x(r.modes['cleared:nuzlocke'])},
					Experienced × {x(r.modes['cleared:experienced'])}, Rookie × {x(r.modes['cleared:rookie'])}.
				</p>
			</li>
			<li style:--ink="var(--aqua-tint)">
				{#if r.seasons}
					<h2><span class="n">6</span>Seasons</h2>
					<pre>{r.seasonTicks} nights · the map starts empty
won by map share (zone weight, {r.mapWeight} in all)</pre>
					<p>
						The season's last count decides it: the side holding more of the map's weight wins. Every {r.seasonCycle} seasons, a Grand Champion.
						Trainer Score, Pokémon and records carry over.
					</p>
					{#if r.weights?.length}<p class="muted small">{groups(r.weights).join(' · ')}</p>{/if}
					{#if r.jackpots}<p class="muted small">Each season, {r.jackpots} zones count ×{r.jackpot}: gold on the turf map.</p>{/if}
				{:else}
					<h2><span class="n">6</span>Weeks</h2>
					<pre>Sunday's count wins the week</pre>
					<p>The map carries on from week to week; Trainer Score, Pokémon and records always do.</p>
				{/if}
			</li>
		</ol>

		<section class="example" aria-labelledby="ex-h">
			<h2 id="ex-h">Example: you beat a trainer on {r.example.zone}</h2>
			<p class="sum">
				{#each ex.parts as p, i (i)}{#if i}<span class="op">×</span>{/if}<span class="box">{p}</span>{/each}
				<span class="op">=</span><span class="box total" data-side={r.example.side}>{ex.total}</span>
			</p>
			<p class="muted small">Points pay with the handicap in force when you earn them; it changes every night.</p>
		</section>
	{/if}
</main>

<style>
	header {
		margin-bottom: 1.5rem;
	}
	.crumb {
		margin: 0 0 6px;
		font-size: 0.85rem;
		color: var(--muted);
	}
	.crumb a {
		color: var(--text-2);
	}
	.title {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0.5rem 1rem;
	}
	h1 {
		margin: 0;
	}
	.today {
		color: var(--text-2);
	}
	.rules {
		margin: 0;
		padding: 0;
		list-style: none;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
		gap: 1rem;
	}
	.rules li {
		padding: 1.1rem 1.25rem;
		border-radius: 14px;
		background: color-mix(in srgb, var(--ink) 9%, var(--panel));
		border: 1px solid color-mix(in srgb, var(--ink) 30%, transparent);
		display: flex;
		flex-direction: column;
		gap: 0.6rem;
	}
	.rules h2 {
		margin: 0;
		font-size: 1.05rem;
		display: flex;
		align-items: center;
		gap: 0.6rem;
	}
	.n {
		width: 26px;
		height: 26px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--ink);
		color: var(--bg);
		font-size: 0.8rem;
	}
	pre {
		margin: 0;
		white-space: pre-wrap;
		font-family: var(--font-label);
		font-size: 0.78rem;
		line-height: 1.7;
		color: var(--ink);
	}
	.rules p {
		margin: 0;
		font-size: 0.9rem;
		line-height: 1.5;
		color: var(--text-2);
	}
	.small {
		font-size: 0.8rem !important;
	}
	.example {
		margin-top: 1.5rem;
		padding: 1.1rem 1.25rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	.example h2 {
		margin: 0 0 0.75rem;
		font-size: 1.05rem;
	}
	.sum {
		margin: 0 0 0.6rem;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
	}
	.box {
		padding: 0.4rem 0.7rem;
		border-radius: 8px;
		background: rgb(0 0 0 / 0.3);
		font-weight: 700;
		font-size: 0.9rem;
	}
	.op {
		color: var(--accent-tint);
	}
	.total {
		background: var(--accent);
		color: var(--accent-ink);
	}
</style>
