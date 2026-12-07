<script lang="ts">
	import * as brain from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';

	const team = brain.team();
	const other = (s: brain.Side): brain.Side => (s === 'magma' ? 'aqua' : 'magma');
	const pct = (share: number) => `${Math.round(share * 100)}%`;
</script>

<main>
	{#await team then t}
		<h1 class={t.side}>{sideName[t.side]}</h1>
		<p>
			Strength <b class={t.side}>{t.strength[t.side].toFixed(0)}</b> against
			<b class={other(t.side)}>{t.strength[other(t.side)].toFixed(0)}</b>.
			Your points count ×{t.handicap[t.side].toFixed(2)}.
		</p>
		{#if t.closed[t.side]}<p class="muted">Your side is closed to newcomers: it is 15% or more stronger.</p>{/if}

		<h2>Where we need you</h2>
		<ul>
			{#each t.needYou as z (z.id)}
				<li><a href="/turf/{z.id}">{z.name}</a> <span class="muted">{pct(t.side === 'magma' ? z.share : 1 - z.share)} ours</span></li>
			{:else}
				<li class="muted">Nowhere contested is going against us.</li>
			{/each}
		</ul>

		<h2>Roster</h2>
		<table>
			<thead><tr><th>Pib</th><th>Game</th><th>Strength</th></tr></thead>
			<tbody>
				{#each t.roster as p (p.pib)}
					<tr class:muted={!p.active}>
						<td>{p.name}{#if p.defector} <span class="muted">Defector</span>{/if}{#if !p.active} <span class="muted">(inactive)</span>{/if}</td>
						<td>{gameName[p.game]}</td>
						<td>{p.strength.toFixed(0)}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	{:catch e}
		<p class="down">{e.message}</p>
	{/await}
	<p><a href="/turf">Turf map</a> · <a href="/">Home</a></p>
</main>

<style>
	table {
		width: 100%;
		border-collapse: collapse;
	}
	th,
	td {
		text-align: left;
		padding: 0.4rem 0.25rem;
		border-bottom: 1px solid var(--rule);
	}
	td:last-child,
	th:last-child {
		text-align: right;
	}
</style>
