<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import type { Game, Side } from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import { fullText, gameOpen, sideOf } from '#lib/sides.ts';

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
	const always: Record<Game, string> = { ruby: 'Always Magma', emerald: 'You pick', sapphire: 'Always Aqua' };
	const home: Record<Side, string> = { magma: '×1.15 on land', aqua: '×1.3 at sea' };
	const short: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };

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

{#snippet panel(s: Side, sides: Record<Side, brain.SideState>)}
	{@const open = sides[s].open}
	<section class="team" style:grid-area={s} data-side={s} class:picked={side === s} class:closed={!open}>
		<span class="emb" data-side={s}></span>
		<h2>{sideName[s]}</h2>
		<p>Strength <b class="num">{Math.round(sides[s].strength)}</b> · {home[s]}</p>
		{#if !open}<p>Full for now</p>{/if}
		<button class="primary pill" aria-pressed={side === s} disabled={game !== 'emerald' || !open} onclick={() => (chosen = s)}>
			{side === s ? 'Your side' : `Join ${short[s]}`}
		</button>
	</section>
{/snippet}

<main>
	{#await choices then [sides, games]}
		<div class="pick">
			<div class="mid">
				<h1>Choose your side</h1>
				<p class="muted">
					Your cartridge decides: Ruby fights for Magma, Sapphire for Aqua. Emerald lets you choose. It is for good: one game,
					one side.
				</p>
				{#if games.length === 0}
					<p class="muted">No cartridges yet: ask an admin.</p>
				{:else}
					<div class="carts">
						{#each games as g (g)}
							{@const s = sideOf(g)}
							{@const open = gameOpen(g, sides)}
							<button class="cart {g}" class:picked={game === g} aria-pressed={game === g} disabled={!open} onclick={() => (game = g)}>
								<span class="body"><span class="sticker">{gameName[g]}</span></span>
								<small>{s && !open ? fullText(s) : always[g]}</small>
							</button>
						{/each}
					</div>
				{/if}
			</div>
			{@render panel('magma', sides)}
			{@render panel('aqua', sides)}
			<div class="go" data-side={side}>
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
		padding: 0;
	}
	.pick {
		min-height: 100svh;
		min-height: 100dvh;
		display: grid;
		grid-template-columns: 1fr minmax(0, 30rem) 1fr;
		grid-template-rows: 1fr auto;
		grid-template-areas: 'magma mid aqua' 'magma go aqua';
	}
	.team {
		box-sizing: border-box;
		padding: 3.5rem 2.5rem;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 1rem;
		background: linear-gradient(155deg, color-mix(in srgb, var(--accent) 16%, var(--accent-deep)) 0%, var(--accent-deep) 70%);
		border-right: 2px solid var(--border);
		color: var(--accent-tint);
		transition: box-shadow 140ms ease;
	}
	.team[data-side='aqua'] {
		align-items: flex-end;
		text-align: right;
		border-right: 0;
		border-left: 2px solid var(--border);
	}
	.team .emb {
		--s: 128px;
	}
	.team h2 {
		font-size: clamp(1.85rem, 3.5vw, 2.75rem);
		font-weight: 800;
		letter-spacing: -0.03em;
		line-height: 1;
		color: var(--accent-tint);
	}
	.team p {
		margin: 0;
	}
	.team button {
		margin-top: auto;
		height: 46px;
		padding: 0 1.75rem;
		font-size: 0.95rem;
	}
	.team.picked {
		box-shadow: inset 0 0 0 2px var(--accent);
	}
	.team.closed {
		filter: grayscale(1);
	}
	.mid {
		grid-area: mid;
		box-sizing: border-box;
		padding: 3.5rem 2rem 1.5rem;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 1.5rem;
		text-align: center;
	}
	.mid p {
		margin: 0;
		line-height: 1.5;
	}
	.carts {
		display: flex;
		gap: 1rem;
	}
	.cart {
		flex-direction: column;
		gap: 10px;
		padding: 0;
		border: 0;
		background: transparent;
		box-shadow: none;
		min-height: 0;
		color: var(--text-2);
	}
	.cart.ruby {
		--c: #e03131;
		--d: #8e1218;
	}
	.cart.emerald {
		--c: #2b9c56;
		--d: #12532a;
	}
	.cart.sapphire {
		--c: #2266e8;
		--d: #12337a;
	}
	.body {
		width: 112px;
		height: 124px;
		border-radius: 10px;
		border: 2px solid rgb(255 255 255 / 0.25);
		display: grid;
		place-items: center;
		background: var(--c);
		box-shadow:
			inset 0 -14px 0 var(--d),
			5px 5px 0 rgb(0 0 0 / 0.5);
	}
	.cart.picked .body {
		border-color: var(--text);
		box-shadow:
			inset 0 -14px 0 var(--d),
			0 0 0 3px var(--text),
			6px 6px 0 rgb(0 0 0 / 0.6);
		transform: translate(-1px, -2px);
	}
	.sticker {
		width: 80px;
		height: 64px;
		border-radius: 6px;
		display: grid;
		place-items: center;
		background: var(--text);
		color: var(--c);
		font-family: var(--font-display);
		font-size: 13px;
	}
	.cart small {
		max-width: 124px;
		font-size: 13px;
	}
	.go {
		grid-area: go;
		padding: 0 2.5rem 4rem;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 1rem;
	}
	.go button {
		height: 56px;
		min-width: 14rem;
		font-family: var(--font-display);
		font-weight: 400;
		font-size: 1.15rem;
	}
	.go p {
		margin: 0;
		text-align: center;
	}
	@media (max-width: 900px) {
		.pick {
			min-height: 0;
			grid-template-columns: minmax(0, 1fr);
			grid-template-rows: none;
			grid-template-areas: 'mid' 'magma' 'aqua' 'go';
			gap: 12px;
			padding: 0 1rem;
		}
		.mid {
			padding: 1.75rem 0 0.5rem;
			align-items: flex-start;
			text-align: left;
		}
		.team,
		.team[data-side='aqua'] {
			padding: 1.25rem;
			border-radius: 22px;
			align-items: flex-start;
			text-align: left;
		}
		.team .emb {
			--s: 64px;
		}
		.team button {
			margin-top: 0.5rem;
		}
		.carts {
			gap: 0.6rem;
		}
		.body {
			width: 84px;
			height: 92px;
		}
		.sticker {
			width: 64px;
			height: 48px;
			font-size: 10px;
		}
		.go {
			padding: 0.5rem 0 1.5rem;
		}
		.go button {
			width: 100%;
		}
	}
</style>
