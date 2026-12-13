<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import type { Game, Side } from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import { fullText, gameOpen, sideOf } from '#lib/sides.ts';
	import Cartridge from '#lib/Cartridge.svelte';

	// One run per Pib, for good: a Pib who has one plays it; after a Never Taxi game over, the next run
	// starts from the Game over screen (same game and side).
	const load = () =>
		Promise.all([brain.sides(), brain.games(), brain.run(), brain.endedRun()]).then(async ([sides, games, run, ended]) => {
			if (run) await goto('/play');
			else if (ended) await goto('/gameover', { replaceState: true });
			return [sides, games] as const;
		});
	let choices = $state(load());
	let game = $state<Game>();
	let chosen = $state<Side>();
	let error = $state('');
	const side = $derived(game ? sideOf(game, chosen) : undefined);
	const always: Record<Game, string> = { ruby: 'Fights for Magma', emerald: 'You pick the side', sapphire: 'Fights for Aqua' };
	const home: Record<Side, string> = { magma: '×1.15 on land', aqua: '×1.3 at sea' };
	const short: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };
	const verdict = $derived(
		!game ? 'Pick a cartridge' : side ? `${gameName[game]} fights for ${short[side]}` : `${gameName[game]}: pick your side`
	);

	async function go() {
		if (!game || !side) return;
		error = '';
		try {
			await brain.startRun(side, game);
			await goto('/mode');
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
	{#await choices then [sides, games]}
		<div class="pick" data-side={side}>
			<header>
				<h1>Choose your side</h1>
				<p class="muted">
					Your cartridge decides: Ruby fights for Magma, Sapphire for Aqua, Emerald lets you choose. It is for good: one game, one
					side.
				</p>
			</header>
			{#if games.length === 0}
				<p class="muted">No cartridges yet: ask an admin.</p>
			{:else}
				<div class="carts" class:chosen={!!game}>
					{#each games as g (g)}
						{@const s = sideOf(g)}
						{@const open = gameOpen(g, sides)}
						{@const note = s && !open ? `${short[s]} is full` : always[g]}
						<button
							class="cart"
							class:picked={game === g}
							aria-pressed={game === g}
							aria-label="{gameName[g]}: {note}"
							title={s && !open ? fullText(s) : undefined}
							disabled={!open}
							onclick={() => (game = g)}
						>
							<span class="art"><Cartridge game={g} /></span>
							<small class:down={!open}>{note}</small>
						</button>
					{/each}
				</div>
			{/if}
			<section class="sides" aria-label="Side">
				<h2>{verdict}</h2>
				<div class="pair">
					{#each ['magma', 'aqua'] as const as s (s)}
						{@const open = sides[s].open}
						<button
							class="side"
							data-side={s}
							class:picked={side === s}
							class:out={(side && side !== s) || !open}
							aria-pressed={side === s}
							disabled={game !== 'emerald' || !open}
							onclick={() => (chosen = s)}
						>
							<span class="emb" data-side={s}></span>
							<span class="txt">
								<b>{sideName[s]}</b>
								<span class="muted"><span class="num">{Math.round(sides[s].strength)}</span> strength · {home[s]}</span>
							</span>
							{#if !open}<span class="tag full">Full for now</span>{:else if side === s}<span class="tag">Your side</span>{/if}
						</button>
					{/each}
				</div>
			</section>
			<div class="go">
				<button class="primary pill" disabled={!side} onclick={go}>Start</button>
				{#if error}<p class="down" role="alert">{error}</p>{/if}
			</div>
		</div>
	{:catch e}
		<p class="down" role="alert">{e.message}</p>
	{/await}
</main>

<style>
	main {
		padding-block: 0;
	}
	.pick {
		box-sizing: border-box;
		min-height: 100svh;
		min-height: 100dvh;
		padding: 2.5rem 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 2.25rem;
		text-align: center;
	}
	header {
		max-width: 34rem;
		display: grid;
		gap: 0.6rem;
	}
	header h1 {
		font-size: clamp(1.75rem, 3vw, 2.4rem);
		font-weight: 800;
	}
	header p {
		margin: 0;
		line-height: 1.5;
	}

	/* The cartridges: on a lit shelf, lift on hover, the picked one pops out in its colour. */
	.carts {
		display: flex;
		justify-content: center;
		gap: clamp(1.5rem, 4vw, 3.5rem);
		padding: 1.5rem 2rem 0;
		background: radial-gradient(60% 70% at 50% 60%, rgb(255 255 255 / 0.045), transparent 70%);
	}
	.cart {
		width: clamp(170px, 18vw, 260px);
		flex-direction: column;
		gap: 0.9rem;
		padding: 0;
		border: 0;
		border-radius: 0;
		background: transparent;
		box-shadow: none;
		color: var(--text-2);
	}
	.cart:hover:not(:disabled),
	.cart:active:not(:disabled) {
		background: transparent;
		transform: none;
	}
	.art {
		position: relative;
		width: 100%;
		display: block;
		transition:
			transform 220ms cubic-bezier(0.22, 1, 0.36, 1),
			filter 220ms ease;
	}
	/* the cart's shadow on the shelf, shrinking as it rises */
	.art::after {
		content: '';
		position: absolute;
		left: 12%;
		right: 12%;
		bottom: -12px;
		height: 12px;
		border-radius: 50%;
		background: rgb(0 0 0 / 0.55);
		filter: blur(6px);
		z-index: -1;
		transition: transform 220ms ease, opacity 220ms ease;
	}
	.cart:hover:not(:disabled) .art {
		transform: translateY(-6px);
	}
	.cart:hover:not(:disabled) .art::after {
		transform: translateY(6px) scale(0.9);
		opacity: 0.7;
	}
	.cart.picked .art {
		transform: translateY(-14px) rotate(-4deg) scale(1.06);
	}
	.cart.picked .art::after {
		transform: translateY(14px) scale(0.8);
		opacity: 0.5;
	}
	.cart.picked .art :global(.gba) {
		filter: drop-shadow(0 0 18px color-mix(in srgb, var(--glow) 70%, transparent))
			drop-shadow(0 10px 18px rgb(0 0 0 / 0.5));
	}
	.carts.chosen .cart:not(.picked):not(:disabled) .art {
		filter: saturate(0.65) brightness(0.8);
	}
	.cart:disabled {
		opacity: 1;
	}
	.cart:disabled .art {
		filter: grayscale(0.85) brightness(0.55);
		opacity: 0.7;
	}
	.cart small {
		min-height: 1.3em;
		font-size: 0.85rem;
		font-weight: 600;
	}
	.cart.picked small {
		color: var(--text);
	}

	/* The sides: a pair of compact cards. Ruby and Sapphire decide it; Emerald lets you pick. */
	.sides {
		width: 100%;
		max-width: 46rem;
		display: grid;
		gap: 0.85rem;
	}
	.sides h2 {
		font-family: var(--font-label);
		font-weight: 400;
		font-size: 0.85rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--text-2);
	}
	.pair {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.85rem;
	}
	.side {
		position: relative;
		justify-content: flex-start;
		gap: 0.9rem;
		padding: 0.8rem 1rem 0.8rem 0.8rem;
		border: 1px solid var(--border);
		border-radius: 16px;
		background: linear-gradient(120deg, color-mix(in srgb, var(--accent) 14%, var(--surface)), var(--surface) 75%);
		text-align: left;
		transition:
			border-color 140ms ease,
			box-shadow 140ms ease;
	}
	.side:hover:not(:disabled) {
		background: linear-gradient(120deg, color-mix(in srgb, var(--accent) 22%, var(--surface)), var(--surface) 75%);
		border-color: color-mix(in srgb, var(--accent) 60%, var(--border));
	}
	.side:disabled {
		opacity: 1;
	}
	.side.picked {
		border-color: var(--accent);
		box-shadow:
			0 0 0 1px var(--accent),
			0 8px 28px -10px color-mix(in srgb, var(--accent) 70%, transparent);
	}
	.side.out > :not(.tag) {
		opacity: 0.45;
		filter: saturate(0.4);
	}
	.side .emb {
		--s: 64px;
	}
	.txt {
		display: grid;
		gap: 0.2rem;
		min-width: 0;
	}
	.txt b {
		font-size: 1.15rem;
		font-weight: 800;
		letter-spacing: -0.02em;
		color: var(--accent-tint);
	}
	.txt .muted {
		white-space: nowrap;
		font-weight: 500;
		font-size: 0.85rem;
	}
	.txt .num {
		color: var(--text);
	}
	.tag {
		position: absolute;
		top: -0.7rem;
		right: 0.9rem;
		padding: 0.2rem 0.6rem;
		border-radius: 999px;
		background: var(--accent);
		color: var(--accent-ink);
		font-size: 0.75rem;
		font-weight: 700;
	}
	.tag.full {
		background: var(--alert);
		color: #fff;
	}

	.go {
		display: grid;
		justify-items: center;
		gap: 0.75rem;
	}
	.go button {
		height: 54px;
		min-width: 15rem;
		font-size: 1.1rem;
		font-weight: 800;
	}
	.go button:disabled {
		opacity: 1;
		background: var(--raised);
		color: var(--muted);
		box-shadow: none;
	}
	.go p {
		margin: 0;
	}

	/* Phones: the three carts in a row, the sides stacked, Start full width. */
	@media (max-width: 767px) {
		main {
			padding-block: 0.5rem 1.5rem;
		}
		.pick {
			min-height: 0;
			padding: 0.5rem 0 0;
			justify-content: flex-start;
			gap: 1.4rem;
		}
		header h1 {
			font-size: 1.6rem;
		}
		header p {
			font-size: 0.9rem;
		}
		.carts {
			width: 100%;
			gap: 0.7rem;
			padding: 0.75rem 0 0;
		}
		.cart {
			flex: 1;
			min-width: 0;
			gap: 0.6rem;
		}
		.cart small {
			font-size: 0.72rem;
			line-height: 1.25;
		}
		.cart.picked .art {
			transform: translateY(-8px) rotate(-4deg) scale(1.06);
		}
		.pair {
			grid-template-columns: minmax(0, 1fr);
			gap: 0.6rem;
		}
		.side {
			padding: 0.6rem 0.9rem 0.6rem 0.6rem;
		}
		.go {
			width: 100%;
		}
		.go button {
			width: 100%;
		}
	}
</style>
