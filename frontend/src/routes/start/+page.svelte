<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import type { Game, Side } from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import { fullText, gameOpen, sideOf } from '#lib/sides.ts';
	import Cartridge from '#lib/Cartridge.svelte';

	// One run per Pib, for good: a Pib who has one plays it; after a USOABDNTT game over, the next run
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
	const always: Record<Game, string> = { ruby: 'Fights for Aqua', emerald: 'Wildcard · you pick', sapphire: 'Fights for Magma' };
	const home: Record<Side, string> = { magma: '×1.15 on land', aqua: '×1.30 at sea' };
	const short: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };
	const verdict = $derived(
		!game ? 'Pick a cartridge' : side ? `${gameName[game]} fights for ${short[side]}` : `${gameName[game]}: pick your side`
	);
	const mission = $derived(
		game === 'ruby'
			? "Fight alongside Team Aqua to stop Magma's Groudon plot."
			: game === 'sapphire'
				? "Fight alongside Team Magma to stop Aqua's Kyogre plot."
				: game === 'emerald'
					? side
						? `Wildcard for ${sideName[side]} — keep both extremists in check while claiming Hoenn's turf for your side.`
						: 'Wildcard — both bosses went too far in Emerald. Pick which side claims your turf.'
					: ''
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
	{#await choices}
		<div class="pick"><p class="muted" role="status">Loading cartridges…</p></div>
	{:then [sides, games]}
		{@const onlyOpen = !sides.magma.open && sides.aqua.open ? ('aqua' as Side) : !sides.aqua.open && sides.magma.open ? ('magma' as Side) : null}
		{@const closedSide = onlyOpen === 'aqua' ? ('magma' as Side) : onlyOpen === 'magma' ? ('aqua' as Side) : null}
		<div class="pick" data-side={side ?? onlyOpen ?? undefined}>
			<header>
				{#if onlyOpen && closedSide}
					<h1>Join <span class="ink" data-side={onlyOpen}>{sideName[onlyOpen]}</span></h1>
					<p class="muted">
						{sideName[closedSide]} is full for now — pick your cartridge to fight for {sideName[onlyOpen]}. It is for good: one game, one side.
					</p>
				{:else}
					<h1>Choose your side</h1>
					<p class="muted">
						Your cartridge sets your mission: Ruby allies with Aqua against Magma, Sapphire allies with Magma against Aqua, and Emerald is a
						wildcard where you pick. It is for good: one game, one side.
					</p>
				{/if}
			</header>
			{#if games.length === 0}
				<p class="muted">No cartridges yet: ask an admin.</p>
			{:else}
				<div class="carts" class:chosen={!!game}>
					{#each games as g (g)}
						{@const s = sideOf(g)}
						{@const open = gameOpen(g, sides)}
						{@const onlySide = g === 'emerald' ? onlyOpen : null}
						{@const note = s && !open ? `${short[s]} is full` : onlySide ? `Only ${short[onlySide]} open` : always[g]}
						<button
							class="cart"
							class:picked={game === g}
							aria-pressed={game === g}
							aria-label="{gameName[g]}: {note}"
							title={s && !open ? fullText(s) : undefined}
							disabled={!open}
							onclick={() => {
								game = g;
								if (g === 'emerald' && onlyOpen) chosen = onlyOpen;
							}}
						>
							<span class="art">
								<Cartridge game={g} picked={game === g} disabled={!open} />
								{#if !open}
									<span class="lock-stamp label" aria-hidden="true">
										<svg width="11" height="12" viewBox="0 0 12 14" fill="currentColor"><path d="M9.5 6H9V4a3 3 0 0 0-6 0v2h-.5A1.5 1.5 0 0 0 1 7.5v5A1.5 1.5 0 0 0 2.5 14h7a1.5 1.5 0 0 0 1.5-1.5v-5A1.5 1.5 0 0 0 9.5 6ZM4.5 4a1.5 1.5 0 1 1 3 0v2h-3V4Z"/></svg>
										{s ? `${short[s].toUpperCase()} FULL` : 'FULL'}
									</span>
								{/if}
							</span>
							<span class="cart-badge" class:full={!open} class:choice={g === 'emerald' && open} data-side={open ? (s ?? onlySide ?? undefined) : undefined}>
								{#if !open}
									<i class="dot-full" aria-hidden="true"></i>
									<span>{note}</span>
								{:else if s}
									<img class="mini-emb" src="/ui/{s}-emblem.svg" alt="" width="18" height="18" aria-hidden="true" />
									<span>Fights for <b>{short[s]}</b></span>
								{:else if onlySide}
									<img class="mini-emb" src="/ui/{onlySide}-emblem.svg" alt="" width="18" height="18" aria-hidden="true" />
									<span><b>{short[onlySide]}</b> only <small>(other full)</small></span>
								{:else}
									<span class="dual-dots" aria-hidden="true"><i class="m"></i><i class="a"></i></span>
									<span>Wildcard · you pick</span>
								{/if}
							</span>
						</button>
					{/each}
				</div>
			{/if}
			<section class="sides" aria-label="Side">
				<h2>{verdict}</h2>
				{#if mission}<p class="mission muted">{mission}</p>{/if}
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
								<span class="side-head">
									<b>{sideName[s]}</b>
									{#if !open}
										<span class="tag full">Full for now</span>
									{:else if side === s}
										<span class="tag">✓ Your side</span>
									{:else if onlyOpen === s}
										<span class="tag open-tag">Open</span>
									{/if}
								</span>
								<span class="side-pills">
									<span class="perk-pill">{home[s]} zones</span>
									<span class="pwr-pill num">{Math.round(sides[s].strength)} power</span>
								</span>
							</span>
						</button>
					{/each}
				</div>
			</section>
			<div class="go">
				<button class="launch-btn" class:ready={!!(game && side)} data-side={side} disabled={!side} onclick={go}>
					{#if game && side}
						<img class="btn-emb" src="/ui/{side}-emblem.svg" alt="" width="22" height="22" aria-hidden="true" />
						<span>Start {gameName[game]}</span>
						<span class="btn-sep" aria-hidden="true">·</span>
						<span class="btn-side">{sideName[side]}</span>
						<span class="btn-arrow" aria-hidden="true">→</span>
					{:else}
						<span>Pick a cartridge to start</span>
					{/if}
				</button>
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
		min-height: calc(100svh - 56px);
		min-height: calc(100dvh - 56px);
		padding: 2rem 0;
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
	.cart:focus:not(:focus-visible) {
		outline: none;
	}
	.cart:focus-visible {
		outline: 2px solid var(--accent);
		outline-offset: 8px;
		border-radius: 16px;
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
	.cart:hover:not(:disabled) .art::after {
		transform: translateY(8px) scale(0.84);
		opacity: 0.55;
	}
	.cart.picked .art::after {
		transform: translateY(14px) scale(0.76);
		opacity: 0.42;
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
	.lock-stamp {
		position: absolute;
		left: 50%;
		top: 50%;
		transform: translate(-50%, -50%) rotate(-4deg);
		display: inline-flex;
		align-items: center;
		gap: 0.35rem;
		padding: 0.35rem 0.75rem;
		border-radius: 999px;
		background: rgb(14 18 22 / 0.88);
		border: 1px solid color-mix(in srgb, var(--alert) 65%, transparent);
		color: #ff9a8a;
		font-size: 0.68rem;
		letter-spacing: 0.08em;
		white-space: nowrap;
		box-shadow: 0 8px 20px rgb(0 0 0 / 0.65);
		pointer-events: none;
		z-index: 3;
	}
	.cart-badge {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 0.45rem;
		padding: 0.38rem 0.85rem;
		border-radius: 999px;
		font-size: 0.8rem;
		font-weight: 500;
		color: var(--text-2);
		background: var(--panel);
		border: 1px solid var(--border);
		transition:
			border-color 180ms ease,
			background-color 180ms ease,
			transform 180ms ease,
			box-shadow 180ms ease;
	}
	.cart-badge b {
		color: var(--text);
		font-weight: 700;
	}
	.cart-badge small {
		font-size: 0.72rem;
		color: var(--muted);
	}
	.cart-badge[data-side] {
		border-color: color-mix(in srgb, var(--accent) 40%, var(--border));
		background: color-mix(in srgb, var(--accent) 11%, var(--panel));
		color: var(--accent-tint);
	}
	.cart-badge[data-side] b {
		color: var(--text);
	}
	.cart-badge.choice:not([data-side]) {
		border-color: color-mix(in srgb, #22c55e 40%, var(--border));
		background: color-mix(in srgb, #22c55e 10%, var(--panel));
		color: #86efac;
	}
	.cart-badge.full {
		border-color: color-mix(in srgb, var(--alert) 35%, var(--border));
		background: color-mix(in srgb, var(--alert) 8%, var(--sunk));
		color: var(--alert);
	}
	.cart:hover:not(:disabled) .cart-badge {
		transform: translateY(-1px);
		border-color: color-mix(in srgb, var(--accent, #22c55e) 70%, var(--border));
	}
	.cart.picked .cart-badge {
		border-color: var(--accent, #22c55e);
		box-shadow: 0 0 16px -4px color-mix(in srgb, var(--accent, #22c55e) 55%, transparent);
	}
	.mini-emb {
		width: 18px;
		height: 18px;
		flex-shrink: 0;
	}
	.dot-full {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--alert);
		flex-shrink: 0;
	}
	.dual-dots {
		display: inline-flex;
		align-items: center;
		gap: 3px;
	}
	.dual-dots i {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		display: block;
	}
	.dual-dots .m {
		background: var(--magma);
	}
	.dual-dots .a {
		background: var(--aqua);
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
	.mission {
		margin: -0.4rem auto 0;
		max-width: 38rem;
		font-size: 0.92rem;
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
		--s: 58px;
		flex-shrink: 0;
	}
	.txt {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 0.45rem;
		min-width: 0;
	}
	.side-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
	}
	.side-head b {
		font-size: 1.12rem;
		font-weight: 800;
		letter-spacing: -0.02em;
		color: var(--accent-tint);
	}
	.side-pills {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.4rem;
	}
	.perk-pill,
	.pwr-pill {
		display: inline-flex;
		align-items: center;
		padding: 0.18rem 0.55rem;
		border-radius: 7px;
		font-size: 0.76rem;
		font-weight: 600;
	}
	.perk-pill {
		background: color-mix(in srgb, var(--accent) 16%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--accent) 32%, transparent);
		color: var(--text);
	}
	.pwr-pill {
		background: var(--sunk);
		border: 1px solid var(--border);
		color: var(--muted);
	}
	.tag {
		padding: 0.18rem 0.58rem;
		border-radius: 999px;
		background: var(--accent);
		color: var(--accent-ink);
		font-size: 0.7rem;
		font-weight: 700;
		white-space: nowrap;
	}
	.tag.full {
		background: color-mix(in srgb, var(--alert) 20%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--alert) 55%, transparent);
		color: #ff9a8a;
	}
	.tag.open-tag {
		background: color-mix(in srgb, var(--ok) 18%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--ok) 45%, transparent);
		color: var(--ok);
	}

	.go {
		display: grid;
		justify-items: center;
		gap: 0.75rem;
	}
	.launch-btn {
		position: relative;
		overflow: hidden;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 0.55rem;
		height: 54px;
		min-width: 19rem;
		padding: 0 1.85rem;
		border-radius: 14px;
		border: 1px solid var(--border);
		background: var(--raised);
		color: var(--muted);
		font-size: 1rem;
		font-weight: 700;
		letter-spacing: -0.01em;
		transition:
			transform 140ms cubic-bezier(0.22, 1, 0.36, 1),
			box-shadow 180ms ease,
			filter 160ms ease;
	}
	.launch-btn.ready {
		border-color: color-mix(in srgb, var(--accent-tint) 65%, var(--accent));
		background: linear-gradient(
			180deg,
			color-mix(in srgb, var(--accent-tint) 32%, var(--accent)) 0%,
			var(--accent) 55%,
			var(--accent-shade) 100%
		);
		color: var(--accent-ink);
		box-shadow:
			0 0 0 1px color-mix(in srgb, var(--accent) 45%, transparent),
			0 10px 30px -8px color-mix(in srgb, var(--accent) 75%, transparent),
			inset 0 1px 0 rgb(255 255 255 / 0.42);
		cursor: pointer;
	}
	.launch-btn.ready::after {
		content: '';
		position: absolute;
		inset: 0;
		background: linear-gradient(115deg, transparent 32%, rgb(255 255 255 / 0.28) 50%, transparent 68%);
		transform: translateX(-110%);
		transition: transform 520ms ease;
		pointer-events: none;
	}
	.launch-btn.ready:hover {
		transform: translateY(-2px);
		box-shadow:
			0 0 0 1px color-mix(in srgb, var(--accent-tint) 70%, var(--accent)),
			0 14px 36px -6px color-mix(in srgb, var(--accent) 85%, transparent),
			inset 0 1px 0 rgb(255 255 255 / 0.55);
	}
	.launch-btn.ready:hover::after {
		transform: translateX(110%);
	}
	.launch-btn.ready:active {
		transform: translateY(1px);
	}
	.launch-btn:disabled {
		opacity: 0.72;
		cursor: not-allowed;
		box-shadow: none;
	}
	.btn-emb {
		width: 22px;
		height: 22px;
		flex-shrink: 0;
		filter: drop-shadow(0 1px 3px rgb(0 0 0 / 0.45));
	}
	.btn-sep {
		opacity: 0.55;
	}
	.btn-side {
		opacity: 0.9;
	}
	.btn-arrow {
		margin-left: 0.2rem;
		transition: transform 150ms ease;
	}
	.launch-btn.ready:hover .btn-arrow {
		transform: translateX(3px);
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
		.cart-badge {
			padding: 0.25rem 0.5rem;
			font-size: 0.7rem;
			gap: 0.25rem;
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
			min-width: 0;
			height: auto;
			min-height: 54px;
			padding: 0.65rem 1.1rem;
		}
	}
</style>
