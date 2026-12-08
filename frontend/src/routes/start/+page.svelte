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
	const always: Record<Game, string> = { ruby: 'Always Magma', emerald: 'You pick', sapphire: 'Always Aqua' };
	const home: Record<Side, string> = { magma: '×1.15 on land', aqua: '×1.3 at sea' };
	const short: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };

	async function go(switching: boolean) {
		if (!game || !side) return;
		error = '';
		try {
			await (switching ? brain.switchRun(game, side) : brain.startRun(side, game));
			await goto('/play');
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

{#snippet panel(s: Side, sides: Record<Side, brain.SideState>, run: brain.Run | null)}
	{@const open = sideAllowed(s, sides, run?.side)}
	<section class="team" style:grid-area={s} data-side={s} class:picked={side === s} class:closed={!open}>
		<span class="emb {s}"></span>
		<h2>{sideName[s]}</h2>
		<p>Strength <b class="num">{Math.round(sides[s].strength)}</b> · {home[s]}</p>
		{#if !open}<p>Full for now</p>{/if}
		<button class="primary pill" aria-pressed={side === s} disabled={game !== 'emerald' || !open || same(run, 'emerald', s)} onclick={() => (chosen = s)}>
			{side === s ? 'Your side' : `Join ${short[s]}`}
		</button>
	</section>
{/snippet}

<main>
	{#await choices then [sides, games, run]}
		<div class="pick">
			<div class="mid">
				<h1>{run ? 'Switch game or side' : 'Choose your side'}</h1>
				{#if run}
					<p class="muted">
						You play {gameName[run.game]} for {sideName[run.side]}. Another game on your side is free; changing side is allowed
						once every 4 weeks, only to the weaker side, and makes you a Defector.
					</p>
				{:else}
					<p class="muted">Your cartridge decides: Ruby fights for Magma, Sapphire for Aqua. Emerald lets you choose.</p>
				{/if}
				{#if games.length === 0}
					<p class="muted">No cartridges yet: ask an admin.</p>
				{:else}
					<div class="carts">
						{#each games as g (g)}
							{@const s = sideOf(g)}
							{@const open = gameOpen(g, sides, run?.side)}
							<button class="cart {g}" class:picked={game === g} aria-pressed={game === g} disabled={!open || (g !== 'emerald' && same(run, g, s))} onclick={() => (game = g)}>
								<span class="body"><span class="sticker">{gameName[g]}</span></span>
								<small>{s && !open ? fullText(s) : always[g]}</small>
							</button>
						{/each}
					</div>
				{/if}
			</div>
			{@render panel('magma', sides, run)}
			{@render panel('aqua', sides, run)}
			<div class="go" data-side={side}>
				<button class="primary pill" disabled={!side || same(run, game!, side)} onclick={() => go(!!run)}>{run ? 'Switch' : 'Start'}</button>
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
		padding: 4rem 3rem;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 1rem;
		background: var(--accent-deep);
		color: var(--accent-tint);
	}
	.team[data-side='aqua'] {
		align-items: flex-end;
		text-align: right;
	}
	.team .emb {
		--s: 128px;
	}
	.team h2 {
		font-family: var(--font-display);
		font-weight: 400;
		font-size: clamp(2rem, 4vw, 3.5rem);
		line-height: 1;
		color: var(--accent);
	}
	.team p {
		margin: 0;
	}
	.team button {
		margin-top: auto;
		height: 56px;
		padding: 0 2rem;
		font-family: var(--font-display);
		font-weight: 400;
		font-size: 1.15rem;
	}
	.team.picked {
		box-shadow: inset 0 0 0 4px var(--accent);
	}
	.team.closed {
		filter: grayscale(1);
	}
	.mid {
		grid-area: mid;
		box-sizing: border-box;
		padding: 4rem 2.5rem 1.5rem;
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
		min-height: 0;
		color: var(--text-2);
	}
	.cart.ruby {
		--c: #c8222a;
		--d: #8e1218;
	}
	.cart.emerald {
		--c: #1f7a3e;
		--d: #12532a;
	}
	.cart.sapphire {
		--c: #1d4fb8;
		--d: #12337a;
	}
	.body {
		width: 112px;
		height: 124px;
		border-radius: 10px 10px 4px 4px;
		display: grid;
		place-items: center;
		background: var(--c);
		box-shadow: inset 0 -14px 0 var(--d);
	}
	.cart.picked .body {
		box-shadow:
			inset 0 -14px 0 var(--d),
			0 0 0 3px var(--text);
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
