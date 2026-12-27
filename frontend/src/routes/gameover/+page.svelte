<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import { icons } from '#lib/icons.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import { playTime } from '#lib/nuzlocke.ts';
	import { gameOverLine } from '#lib/hostline.ts';
	import Graveyard from '#lib/Graveyard.svelte';
	import HostCard from '#lib/HostCard.svelte';

	// A USOABDNTT game over: memorial for the ended run, the side's host saying goodbye, its Graveyard
	// and how far it got, then Start over: a new run on the same side with a fresh save, in any mode.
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

	const lastFall = $derived(view?.graves[0] ?? null);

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

<svelte:head><title>Game over · PPPPv3</title></svelte:head>

<main class="over-page" data-side={view?.run.side}>
	{#if view}
		<section class="hero poster-head" style:--stagger={0}>
			<div class="eyebrow">
				<span class="side-pill">
					<span class="emb" data-side={view.run.side} aria-hidden="true"></span>
					<span>{sideName[view.run.side]}</span>
				</span>
				<span class="game-tag" data-game={view.run.game}>{gameName[view.run.game]}</span>
				<span class="over-chip">Nuzlocke</span>
			</div>

			<h1 class="poster-title">GAME OVER</h1>

			<p class="sub">
				{#if lastFall}
					Run ended at <b>{lastFall.area}</b> · No living Pokémon left
				{:else}
					No living Pokémon left
				{/if}
			</p>

			{#if view.far}
				<dl class="stats" aria-label="Run summary">
					<div class="stat">
						<dt>Badges</dt>
						<dd class="num">{view.far.badges}<small>/8</small></dd>
						<span class="pips" aria-hidden="true">
							{#each { length: 8 } as _, i (i)}<i class:lit={i < view.far.badges}></i>{/each}
						</span>
					</div>
					<div class="stat">
						<dt>Caught</dt>
						<dd class="num">{view.far.dexOwned}</dd>
					</div>
					<div class="stat fallen-stat">
						<dt>Fallen</dt>
						<dd class="num">{view.graves.length}</dd>
					</div>
					<div class="stat">
						<dt>Play time</dt>
						<dd class="num">{playTime(view.far.playSeconds)}</dd>
					</div>
				</dl>
			{/if}
		</section>

		<div class="host-wrap" style:--stagger={1}>
			<HostCard line={gameOverLine(view.far, view.graves.length, view.run.side)} inline />
		</div>

		<section class="win memorial" aria-label="Graveyard" style:--stagger={2}>
			<header class="mem-head">
				<span class="mem-title">
					<span class="cross" aria-hidden="true">✝</span>
					<h2>In memoriam</h2>
				</span>
				<span class="mem-count num">{view.graves.length} fallen</span>
			</header>

			<Graveyard graves={view.graves} empty="No fallen Pokémon recorded." markFirst />
		</section>

		<section class="win restart-card" style:--stagger={3}>
			<p class="keep-note">
				Your Points and the turf you won stay. Your next run starts fresh on <b>{sideName[view.run.side]}</b>, in any mode.
			</p>
			<button class="primary restart-btn" disabled={busy} onclick={again}>
				<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
					<path d={icons.restart} />
				</svg>
				<span>{busy ? 'Starting…' : 'Start over'}</span>
			</button>
			{#if error}<p class="down" role="alert">{error}</p>{/if}
		</section>
	{:else if view === null}
		<div class="err-card" role="alert">
			<p class="down">Could not load your run. Try again in a moment.</p>
		</div>
	{/if}
</main>

<style>
	.over-page {
		--dead: #e05252;
		--dead-soft: color-mix(in srgb, var(--dead) 14%, transparent);
		display: grid;
		align-content: start;
		gap: 1rem;
		max-width: 38rem;
		width: 100%;
		min-height: calc(100dvh - 52px);
		margin: 0 auto;
		padding: 1.5rem 1.25rem max(2.25rem, env(safe-area-inset-bottom));
		box-sizing: border-box;
	}

	h1,
	h2,
	p,
	dl,
	dd {
		margin: 0;
	}

	/* Hero poster header straight on Mt Pyre */
	.hero {
		position: relative;
		display: grid;
		gap: 0.75rem;
		padding: 0.4rem 0 0.25rem;
	}

	.eyebrow {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 0.45rem;
		font-size: 0.8rem;
		font-weight: 700;
	}

	.side-pill,
	.game-tag,
	.over-chip {
		display: inline-flex;
		align-items: center;
		gap: 0.35rem;
		padding: 0.28rem 0.75rem;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
	}

	.side-pill {
		color: var(--accent-tint);
	}

	.side-pill .emb {
		--s: 15px;
	}

	.game-tag[data-game='ruby'] {
		color: #f87171;
	}
	.game-tag[data-game='sapphire'] {
		color: #38bdf8;
	}
	.game-tag[data-game='emerald'] {
		color: #4ade80;
	}

	.over-chip {
		margin-left: auto;
		background: var(--dead);
		color: var(--cream);
		font-family: var(--font-label);
		font-size: 0.68rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
	}

	.hero h1 {
		--title: clamp(2.2rem, 8.5vw, 3.8rem);
		margin: 0.15em 0 0.1em;
	}

	.sub {
		width: fit-content;
		padding: 0.35rem 0.85rem;
		background: var(--black);
		color: color-mix(in srgb, var(--cream) 82%, transparent);
		font-size: 0.88rem;
		line-height: 1.4;
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
	}

	.sub b {
		color: var(--cream);
		font-weight: 700;
	}

	/* Four sharp poster stat blocks */
	.stats {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 6px;
		margin-top: 0.25rem;
	}

	.stat {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		justify-content: center;
		gap: 0.2rem;
		padding: 0.7rem 0.85rem;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(0 4px, 100% 0, 98.5% 98%, 1% 100%);
		min-width: 0;
	}

	.stat dt {
		font-family: var(--font-label);
		font-size: 0.64rem;
		letter-spacing: 0.05em;
		text-transform: uppercase;
		color: color-mix(in srgb, var(--cream) 68%, transparent);
	}

	.stat dd {
		font: 400 1.65rem/1.05 var(--poster);
		color: var(--cream);
		font-variant-numeric: tabular-nums;
	}

	.stat dd small {
		font-family: var(--font-body);
		font-size: 0.78rem;
		font-weight: 700;
		color: color-mix(in srgb, var(--cream) 68%, transparent);
		margin-left: 2px;
	}

	.stat.fallen-stat {
		background: var(--cream);
		color: var(--black);
	}
	.stat.fallen-stat dt {
		color: #5b4853;
	}
	.stat.fallen-stat dd {
		color: #b42318;
	}

	.pips {
		display: flex;
		gap: 3px;
		margin-top: 0.15rem;
	}

	.pips i {
		width: 6px;
		height: 6px;
		background: rgb(255 255 255 / 0.22);
	}

	.pips i.lit {
		background: var(--gold);
	}

	/* Host farewell */
	.host-wrap {
		width: 100%;
	}

	/* Memorial / Graveyard slab */
	.memorial {
		display: grid;
		gap: 0.7rem;
		padding: 0.95rem 1.05rem 1.05rem;
		border-radius: 0;
		clip-path: polygon(0 5px, 100% 0, 99% 99%, 0.8% 100%);
	}

	.mem-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
	}

	.mem-title {
		display: inline-flex;
		align-items: center;
		gap: 0.45rem;
	}

	.cross {
		font-size: 1rem;
		color: var(--dead);
	}

	.mem-head h2 {
		font: 400 1.25rem/1 var(--poster);
		letter-spacing: -0.02em;
		color: var(--text);
	}

	.mem-count {
		padding: 0.2rem 0.65rem;
		background: var(--dead);
		color: var(--cream);
		clip-path: polygon(5px 0, 100% 0, calc(100% - 5px) 100%, 0 100%);
		font-size: 0.74rem;
		font-weight: 800;
	}

	/* Restart CTA slab */
	.restart-card {
		display: grid;
		gap: 0.85rem;
		padding: 1.05rem 1.15rem;
		border-radius: 0;
		clip-path: polygon(0.8% 0, 100% 4px, 99% 100%, 0 98%);
		text-align: center;
	}

	.keep-note {
		font-size: 0.88rem;
		line-height: 1.48;
		color: var(--text-2);
		text-wrap: balance;
	}

	.keep-note b {
		color: var(--accent-tint);
		font-weight: 700;
	}

	.restart-btn {
		width: 100%;
		min-height: 50px;
		border: 0;
		border-radius: 0;
		background: var(--accent);
		color: var(--black);
		clip-path: polygon(1% 0, 99% 4px, 100% calc(100% - 4px), 0 100%);
		font: 400 1.25rem/1 var(--poster);
		letter-spacing: -0.02em;
	}

	.err-card {
		padding: 1.25rem;
		background: var(--panel);
		text-align: center;
	}

	/* Gentle staggered entrance after the GameOver screen fades to black. */
	.over-page > :global(*) {
		animation: rise-in 0.55s cubic-bezier(0.22, 1, 0.36, 1) calc(var(--stagger, 0) * 80ms) both;
	}

	@keyframes rise-in {
		from {
			opacity: 0;
			transform: translateY(10px);
		}
	}

	@media (max-width: 560px) {
		.over-page {
			gap: 0.85rem;
			padding: 0.85rem 0.85rem max(1.75rem, env(safe-area-inset-bottom));
		}
		.stats {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.memorial {
			padding: 0.85rem;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.over-page > :global(*) {
			animation: none;
		}
	}
</style>
