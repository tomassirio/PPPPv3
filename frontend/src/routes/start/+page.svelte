<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import type { Game, Side } from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';

	const choices = Promise.all([brain.sides(), brain.games()]);
	let side = $state<Side>();
	let game = $state<Game>();
	let error = $state('');

	async function start() {
		if (!side || !game) return;
		try {
			await brain.startRun(side, game);
			await goto('/');
		} catch (e) {
			error = (e as Error).message;
		}
	}
</script>

<main>
	<h1>Pick your side</h1>
	{#await choices then [sides, games]}
		<div class="row">
			{#each ['magma', 'aqua'] as const as s (s)}
				<button class={s} class:picked={side === s} disabled={!sides[s].open} onclick={() => (side = s)}>
					{sideName[s]}
					<small>{sides[s].open ? `${sides[s].pibs} Pibs` : 'Full for now'}</small>
				</button>
			{/each}
		</div>

		<h2>Game</h2>
		{#if games.length === 0}
			<p class="muted">No cartridges yet: ask an admin.</p>
		{:else}
			<div class="row">
				{#each games as g (g)}
					<button class:picked={game === g} onclick={() => (game = g)}>{gameName[g]}</button>
				{/each}
			</div>
		{/if}

		<p><button disabled={!side || !game} onclick={start}>Start</button></p>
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
