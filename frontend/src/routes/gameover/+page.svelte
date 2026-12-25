<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import { icons } from '#lib/icons.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import { playTime } from '#lib/nuzlocke.ts';
	import { gameOverLine } from '#lib/hostline.ts';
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
	const when = (at: string) => new Date(at).toLocaleString(undefined, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });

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
		<section class="hero" style:--stagger={0}>
			<svg class="hero-mark" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
				<path d={icons.nuzlocke} />
			</svg>

			<div class="eyebrow">
				<span class="side-pill">
					<span class="emb" data-side={view.run.side} aria-hidden="true"></span>
					<span>{sideName[view.run.side]}</span>
				</span>
				<span class="sep" aria-hidden="true">·</span>
				<span class="game-tag" data-game={view.run.game}>{gameName[view.run.game]}</span>
				<span class="over-chip">Nuzlocke</span>
			</div>

			<h1>GAME OVER</h1>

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

		<section class="memorial" aria-label="Graveyard" style:--stagger={2}>
			<header class="mem-head">
				<span class="mem-title">
					<span class="cross" aria-hidden="true">✝</span>
					<h2>In memoriam</h2>
				</span>
				<span class="mem-count num">{view.graves.length} fallen</span>
			</header>

			{#if view.graves.length === 0}
				<p class="muted mem-empty">No fallen Pokémon recorded.</p>
			{:else}
				<ol class="graves">
					{#each view.graves as g, i (g.key.personality + ':' + g.key.otid)}
						<li class:final={i === 0}>
							<span class="sprite-well">
								<img src={brain.dexSprite(g.species)} alt="" width="44" height="44" />
							</span>
							<span class="who">
								<span class="name-row">
									<b>{g.nickname}</b>
									{#if i === 0}<span class="final-tag">Final fall</span>{/if}
								</span>
								<small>{g.speciesName} · Lv {g.level}</small>
							</span>
							<span class="where">
								<span class="area">{g.area}</span>
								<small>{when(g.at)}</small>
							</span>
						</li>
					{/each}
				</ol>
			{/if}
		</section>

		<section class="restart-card" style:--stagger={3}>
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

	/* Hero memorial banner */
	.hero {
		position: relative;
		overflow: hidden;
		display: grid;
		gap: 0.7rem;
		padding: 1.35rem 1.35rem 1.15rem;
		border-radius: 18px;
		background:
			radial-gradient(ellipse 85% 65% at 50% -10%, color-mix(in srgb, var(--dead) 22%, transparent), transparent 72%),
			radial-gradient(ellipse 70% 50% at 100% 100%, color-mix(in srgb, var(--accent) 12%, transparent), transparent 70%),
			var(--panel);
		border: 1px solid color-mix(in srgb, var(--dead) 34%, var(--border-strong));
		box-shadow:
			0 22px 48px -28px rgb(0 0 0 / 0.8),
			inset 0 1px 0 rgb(255 255 255 / 0.05);
	}

	.hero-mark {
		position: absolute;
		right: -10px;
		top: -12px;
		width: 128px;
		height: 128px;
		color: var(--dead);
		opacity: 0.08;
		pointer-events: none;
	}

	.eyebrow {
		position: relative;
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 0.45rem;
		font-size: 0.78rem;
		font-weight: 600;
		color: var(--text-2);
	}

	.side-pill {
		display: inline-flex;
		align-items: center;
		gap: 0.35rem;
		color: var(--accent-tint);
	}

	.side-pill .emb {
		--s: 15px;
	}

	.sep {
		color: var(--border-strong);
	}

	.game-tag {
		font-weight: 700;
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
		padding: 0.16rem 0.55rem;
		border-radius: 999px;
		background: var(--dead-soft);
		border: 1px solid color-mix(in srgb, var(--dead) 40%, transparent);
		color: color-mix(in srgb, var(--dead) 80%, var(--text));
		font-family: var(--font-label);
		font-size: 0.65rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
	}

	h1 {
		position: relative;
		font-family: var(--font-pixel);
		font-size: clamp(1.85rem, 6.5vw, 2.75rem);
		font-weight: 400;
		line-height: 1.05;
		letter-spacing: 0.05em;
		color: var(--text);
		text-shadow: 0 3px 0 rgb(0 0 0 / 0.35);
	}

	.sub {
		position: relative;
		font-size: 0.9rem;
		line-height: 1.4;
		color: var(--muted);
	}

	.sub b {
		color: var(--text-2);
		font-weight: 600;
	}

	/* Unified 4-cell run summary bar */
	.stats {
		position: relative;
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 1px;
		margin-top: 0.35rem;
		border-radius: 12px;
		overflow: hidden;
		background: var(--border);
		border: 1px solid var(--border);
	}

	.stat {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		justify-content: center;
		gap: 0.2rem;
		padding: 0.7rem 0.8rem;
		background: var(--sunk);
		min-width: 0;
	}

	.stat dt {
		font-family: var(--font-label);
		font-size: 0.62rem;
		letter-spacing: 0.05em;
		text-transform: uppercase;
		color: var(--muted);
	}

	.stat dd {
		font-size: 1.3rem;
		font-weight: 800;
		line-height: 1.1;
		color: var(--text);
		font-variant-numeric: tabular-nums;
	}

	.stat dd small {
		font-size: 0.76rem;
		font-weight: 600;
		color: var(--muted);
		margin-left: 1px;
	}

	.stat.fallen-stat dd {
		color: color-mix(in srgb, var(--dead) 85%, var(--text));
	}

	.pips {
		display: flex;
		gap: 3px;
		margin-top: 0.15rem;
	}

	.pips i {
		width: 6px;
		height: 6px;
		border-radius: 2px;
		background: var(--border-strong);
		opacity: 0.55;
	}

	.pips i.lit {
		background: var(--gold);
		opacity: 1;
	}

	/* Host farewell */
	.host-wrap {
		width: 100%;
	}

	/* Memorial / Graveyard */
	.memorial {
		display: grid;
		gap: 0.75rem;
		padding: 1rem 1.1rem;
		border-radius: 16px;
		background: var(--panel);
		border: 1px solid var(--border);
	}

	.mem-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		padding-bottom: 0.6rem;
		border-bottom: 1px solid var(--rule);
	}

	.mem-title {
		display: inline-flex;
		align-items: center;
		gap: 0.45rem;
	}

	.cross {
		font-size: 0.9rem;
		color: var(--dead);
		opacity: 0.85;
	}

	.mem-head h2 {
		font-family: var(--font-label);
		font-size: 0.76rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--text-2);
	}

	.mem-count {
		padding: 0.14rem 0.5rem;
		border-radius: 999px;
		background: var(--sunk);
		border: 1px solid var(--border);
		font-size: 0.72rem;
		font-weight: 600;
		color: var(--muted);
	}

	.mem-empty {
		font-size: 0.88rem;
		padding: 0.4rem 0;
	}

	.graves {
		display: grid;
		gap: 0.5rem;
		margin: 0;
		padding: 0;
		list-style: none;
		max-height: 21rem;
		overflow-y: auto;
	}

	.graves li {
		display: grid;
		grid-template-columns: 48px minmax(0, 1fr) auto;
		align-items: center;
		gap: 0.75rem;
		padding: 0.55rem 0.75rem;
		border-radius: 12px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}

	.graves li.final {
		background:
			linear-gradient(90deg, color-mix(in srgb, var(--dead) 10%, var(--sunk)), var(--sunk) 55%);
		border-color: color-mix(in srgb, var(--dead) 32%, var(--border));
	}

	.sprite-well {
		width: 48px;
		height: 48px;
		border-radius: 11px;
		display: grid;
		place-items: center;
		background: radial-gradient(circle at 50% 60%, rgb(255 255 255 / 0.05), transparent 72%), var(--panel);
		border: 1px solid var(--border);
		flex-shrink: 0;
	}

	.sprite-well img {
		width: 44px;
		height: 44px;
		image-rendering: pixelated;
		filter: grayscale(1) contrast(1.05);
		opacity: 0.78;
	}

	.who,
	.where {
		display: grid;
		gap: 0.16rem;
		min-width: 0;
	}

	.name-row {
		display: flex;
		align-items: center;
		gap: 0.4rem;
		min-width: 0;
	}

	.who b {
		font-size: 0.95rem;
		color: var(--text);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.final-tag {
		flex-shrink: 0;
		padding: 0.08rem 0.42rem;
		border-radius: 999px;
		background: var(--dead-soft);
		color: color-mix(in srgb, var(--dead) 82%, var(--text));
		font-size: 0.65rem;
		font-weight: 700;
		letter-spacing: 0.02em;
	}

	.who small,
	.where small {
		font-size: 0.78rem;
		color: var(--muted);
	}

	.where {
		justify-items: end;
		text-align: right;
	}

	.area {
		font-size: 0.84rem;
		font-weight: 600;
		color: var(--text-2);
	}

	/* Restart CTA card */
	.restart-card {
		display: grid;
		gap: 0.9rem;
		padding: 1.05rem 1.15rem;
		border-radius: 16px;
		background:
			radial-gradient(ellipse 90% 100% at 50% 120%, color-mix(in srgb, var(--accent) 14%, transparent), transparent 72%),
			var(--panel);
		border: 1px solid color-mix(in srgb, var(--accent) 28%, var(--border));
		text-align: center;
	}

	.keep-note {
		font-size: 0.85rem;
		line-height: 1.48;
		color: var(--muted);
		text-wrap: balance;
	}

	.keep-note b {
		color: var(--accent-tint);
		font-weight: 600;
	}

	.restart-btn {
		width: 100%;
		min-height: 48px;
		border-radius: 12px;
		font-size: 0.95rem;
		font-weight: 700;
		letter-spacing: 0.01em;
	}

	.err-card {
		padding: 1.25rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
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
			padding: 1rem 0.9rem max(1.75rem, env(safe-area-inset-bottom));
		}
		.hero {
			padding: 1.1rem 1rem 1rem;
			border-radius: 16px;
		}
		.stats {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.memorial {
			padding: 0.9rem;
		}
		.graves {
			max-height: none;
		}
		.graves li {
			grid-template-columns: 44px minmax(0, 1fr) auto;
			gap: 0.6rem;
			padding: 0.5rem 0.65rem;
		}
		.sprite-well {
			width: 44px;
			height: 44px;
		}
		.sprite-well img {
			width: 40px;
			height: 40px;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.over-page > :global(*) {
			animation: none;
		}
	}
</style>
