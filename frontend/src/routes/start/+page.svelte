<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import type { Game, Side } from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import { fullText, gameOpen, sideAllowed, sideOf } from '#lib/sides.ts';

	const load = () => Promise.all([brain.sides(), brain.games(), brain.run()]);
	let choices = $state(load());
	let game = $state<Game>();
	let chosen = $state<Side>();
	let error = $state('');
	const side = $derived(game ? sideOf(game, chosen) : undefined);
	// the Pib's own run: choosing it again changes nothing
	const same = (run: brain.Run | null | undefined, g: Game, s?: Side) =>
		!!run && run.game === g && (g !== 'emerald' || run.side === s);

	async function go(switching: boolean) {
		if (!game || !side) return;
		error = '';
		try {
			await (switching ? brain.switchRun(game, side) : brain.startRun(side, game));
			await goto('/');
		} catch (e) {
			error = (e as Error).message;
			if (e instanceof brain.ApiError && e.status === 409) {
				// reload the picker; drop the pick only if a side closed since the page loaded
				if (error === fullText('magma') || error === fullText('aqua')) game = chosen = undefined;
				choices = load();
			}
		}
	}
</script>

<main>
	{#await choices then [sides, games, run]}
		<h1>{run ? 'Switch game or side' : 'Pick your game'}</h1>
		{#if run}
			<p class="muted">
				You play {gameName[run.game]} for {sideName[run.side]}. Another game on the same side is free; changing
				side is allowed once every 4 weeks, only to the weaker side, and makes you a Defector.
			</p>
		{:else}
			<p class="muted">Ruby fights for Magma, Sapphire for Aqua. Emerald lets you choose.</p>
		{/if}

		{#if games.length === 0}
			<p class="muted">No cartridges yet: ask an admin.</p>
		{:else}
			<div class="row">
				{#each games as g (g)}
					{@const s = sideOf(g)}
					{@const open = gameOpen(g, sides, run?.side)}
					<button class={s} class:picked={game === g} disabled={!open || (g !== 'emerald' && same(run, g, s))} onclick={() => (game = g)}>
						{gameName[g]}
						<small>{s ? (open ? sideName[s] : fullText(s)) : 'Pick your side'}</small>
					</button>
				{/each}
			</div>
		{/if}

		{#if game === 'emerald'}
			<h2>Side</h2>
			<div class="row">
				{#each ['magma', 'aqua'] as const as s (s)}
					{@const open = sideAllowed(s, sides, run?.side)}
					<button class={s} class:picked={chosen === s} disabled={!open || same(run, 'emerald', s)} onclick={() => (chosen = s)}>
						{sideName[s]}
						<small>{open ? `Strength ${Math.round(sides[s].strength)}` : 'Full for now'}</small>
					</button>
				{/each}
			</div>
		{/if}

		<p><button disabled={!side || same(run, game!, side)} onclick={() => go(!!run)}>{run ? 'Switch' : 'Start'}</button></p>
	{:catch e}
		<p class="down">{e.message}</p>
	{/await}
	{#if error}<p class="down">{error}</p>{/if}
	<p><a href="/">Back</a></p>
</main>

<style>
	.row {
		display: flex;
		gap: 0.75rem;
		flex-wrap: wrap;
	}
	.row button {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
	}
	.row .magma {
		color: var(--magma);
	}
	.row .aqua {
		color: var(--aqua);
	}
	small {
		color: var(--muted);
	}
	.picked {
		border-color: currentColor;
		box-shadow: inset 0 0 0 1px currentColor;
	}
</style>
