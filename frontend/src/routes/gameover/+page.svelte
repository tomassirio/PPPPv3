<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import Graveyard from '#lib/Graveyard.svelte';
	import { me } from '#lib/mode.svelte.ts';
	import { playTime } from '#lib/nuzlocke.ts';
	import { gameOverLine } from '#lib/hostline.ts';
	import HostCard from '#lib/HostCard.svelte';

	// A USOABDNTT game over: the side's host says goodbye to the run (HostCard), its Graveyard and how
	// far it got, then Start over: a new run on the same side with a fresh save, and any mode. A Pib
	// still playing goes back to the game.
	let view = $state<brain.NuzlockeView | null>();
	brain.nuzlocke().then(
		(v) => {
			if (!v?.run.endedAt) return void ((me.ended = false), goto(v ? '/play' : '/', { replaceState: true }));
			view = v;
		},
		() => (view = null)
	);
	let busy = $state(false);
	let error = $state('');

	async function again() {
		busy = true;
		error = '';
		try {
			await brain.startOver();
			me.mode = '';
			me.ended = false;
			await goto('/mode');
		} catch (e) {
			error = (e as Error).message;
			busy = false;
		}
	}
</script>

<main>
	{#if view}
		<h1>Game over</h1>
		<div class="host"><HostCard line={gameOverLine(view.far, view.graves.length, view.run.side)} inline /></div>
		{#if view.far}
			<dl class="far">
				<div><dt>Badges</dt><dd>{view.far.badges}</dd></div>
				<div><dt>Pokédex caught</dt><dd>{view.far.dexOwned}</dd></div>
				<div><dt>Play time</dt><dd>{playTime(view.far.playSeconds)}</dd></div>
			</dl>
		{/if}
		<section class="framed panel">
			<h2>Graveyard</h2>
			<Graveyard graves={view.graves} />
		</section>
		<p class="muted">Your Points and the turf you won stay. The next run starts a new game on the same side, in any mode.</p>
		<button class="primary pill" disabled={busy} onclick={again}>Start over</button>
		{#if error}<p class="down" role="alert">{error}</p>{/if}
	{:else if view === null}
		<p class="down" role="alert">Could not load your run. Try again in a moment.</p>
	{/if}
</main>

<style>
	main {
		display: grid;
		justify-items: center;
		align-content: start;
		gap: 1.1rem;
		max-width: 34rem;
		min-height: 80dvh;
		margin: 0 auto;
		padding: 2rem 1.25rem;
		text-align: center;
	}
	h1,
	h2,
	p {
		margin: 0;
	}
	h1 {
		font-size: 2.2rem;
		letter-spacing: 0.02em;
	}
	.host {
		width: 100%;
		text-align: left;
	}
	.far {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 0.6rem;
		width: 100%;
		margin: 0;
	}
	.far div {
		display: grid;
		gap: 0.15rem;
		padding: 0.6rem;
		border-radius: 10px;
		background: var(--sunk);
	}
	dt {
		color: var(--muted);
		font-size: 0.75rem;
		text-transform: uppercase;
		letter-spacing: 0.06em;
	}
	dd {
		margin: 0;
		font-size: 1.4rem;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
	}
	.panel {
		display: grid;
		gap: 0.75rem;
		width: 100%;
		padding: 1rem;
		border: 1px solid var(--border);
		border-radius: 14px;
		background: var(--panel);
		box-sizing: border-box;
		text-align: left;
	}
	h2 {
		font-size: 1rem;
	}
	/* Fades in after the Game over sequence (or straight from another page): never a hard cut. */
	main > :global(*) {
		animation: fade-in 0.9s ease-out both;
	}
	@keyframes fade-in {
		from {
			opacity: 0;
		}
	}
</style>
