<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	// The Hall of Fame: Hoenn Trophy Room with tabbed Seasons, Server Firsts, and Record Holders.
	import * as brain from '#lib/api.ts';
	import { sideName } from '#lib/names.ts';
	import { recordValue } from '#lib/score.ts';
	import Empty from '#lib/Empty.svelte';
	import { icons } from '#lib/icons.ts';

	type Tab = 'seasons' | 'firsts' | 'records';

	const data = brain.hall();
	const day = (at: string) => new Date(at).toLocaleDateString([], { day: 'numeric', month: 'short', year: 'numeric' });
	const pct = (x: number) => `${Math.round(x * 100)}%`;
	const short = { magma: 'Magma', aqua: 'Aqua' } as const;

	let tab = $state<Tab>('seasons');
	let autoPicked = false;

	$effect(() => {
		data.then((h) => {
			if (autoPicked) return;
			autoPicked = true;
			if (!h.seasons.length && !h.grands.length) {
				if (h.firsts.length) tab = 'firsts';
				else if (h.holders.length) tab = 'records';
			}
		}).catch(() => {});
	});
</script>

<svelte:head><title>Hall of Fame · PPPPv3</title></svelte:head>

{#snippet who(w: { pib: number; name: string; side: brain.Side | '' })}
	<a class="who" href="/trainer/{w.pib}" data-side={w.side || undefined}><i aria-hidden="true"></i><span style:color={inkOf(w)}>{w.name}</span></a>
{/snippet}

<main>
	<header class="framed hero poster-head">
		<div class="hero-left">
			<span class="trophy-emblem" aria-hidden="true">
				<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
					<path d="M6 9H4.5a2.5 2.5 0 0 1 0-5H6" />
					<path d="M18 9h1.5a2.5 2.5 0 0 0 0-5H18" />
					<path d="M4 22h16" />
					<path d="M10 14.66V17c0 .55-.47.98-.97 1.21C7.85 18.75 7 20.24 7 22" />
					<path d="M14 14.66V17c0 .55.47.98.97 1.21C16.15 18.75 17 20.24 17 22" />
					<path d="M18 2H6v7a6 6 0 0 0 12 0V2Z" />
				</svg>
			</span>
			<div class="hero-copy">
				<h1 class="poster-title">Hall</h1>
			</div>
		</div>

		{#await data then h}
			{#if h.seasons.length || h.grands.length || h.firsts.length || h.holders.length}
				<div class="tab-bar" role="tablist" aria-label="Hall of Fame sections">
					<button type="button" role="tab" aria-selected={tab === 'seasons'} onclick={() => (tab = 'seasons')}>
						<span>Seasons</span>
						<span class="tab-count num">{h.seasons.length}</span>
					</button>
					<button type="button" role="tab" aria-selected={tab === 'firsts'} onclick={() => (tab = 'firsts')}>
						<span>Server Firsts</span>
						<span class="tab-count num">{h.firsts.length}</span>
					</button>
					<button type="button" role="tab" aria-selected={tab === 'records'} onclick={() => (tab = 'records')}>
						<span>Record Holders</span>
						<span class="tab-count num">{h.holders.length}</span>
					</button>
				</div>
			{/if}
		{:catch}
			<!-- handled below -->
		{/await}
	</header>

	{#await data}
		<div class="win loading" role="status"><p class="muted">Loading Hall of Fame…</p></div>
	{:then h}
		{#if !h.seasons.length && !h.grands.length && !h.firsts.length && !h.holders.length}
			<Empty icon={icons.hall} title="The Hall is empty" line="Seasons, server firsts and records land here as they happen." label="Back to Play" href="/play" />
		{:else}
			<div class="panel-scroll frame-room" role="tabpanel">
				{#if tab === 'seasons'}
					<div class="seasons-stack">
						{#if h.grands.length}
							<div class="sub-block">
								<h2 class="pixel sub-h">Grand Champions</h2>
								<div class="grand-grid">
									{#each h.grands as g (g.season)}
										<article class="grand win" data-side={g.side === 'both' ? undefined : g.side}>
											<div class="s-head">
												<span class="pixel s-n grand-n">C{g.cycle}</span>
												<div class="s-what">
													<div class="s-title-row">
														<b>{g.side === 'both' ? 'Magma & Aqua Tied' : `${sideName[g.side]} Grand Champion`}</b>
														<span class="outcome-pill gold-pill label">CYCLE {g.cycle}</span>
													</div>
													<small class="muted">Closed {day(g.at)}</small>
												</div>
											</div>
											<ul class="picks">
												{#each g.picks as p (p.pib)}
													<li>{@render who(p)}<span class="muted">picked</span><b class="pack-name">{p.pack}</b></li>
												{:else}
													<li class="muted">No pack picked yet.</li>
												{/each}
											</ul>
										</article>
									{/each}
								</div>
							</div>
						{/if}

						<div class="sub-block">
							{#if h.grands.length}<h2 class="pixel sub-h">Closed Seasons</h2>{/if}
							{#each h.seasons as x (x.n)}
								<article class="season win" data-side={x.winner || undefined} class:draw={!x.winner}>
									<div class="s-head">
										<span class="pixel s-n">S{x.n}</span>
										<div class="s-what">
											<div class="s-title-row">
												<b class="winner-label">
													{x.winner ? `${sideName[x.winner]} Victory` : 'Season Draw'}
												</b>
												<span class="outcome-pill label" data-side={x.winner || undefined}>
													{x.winner ? `${short[x.winner].toUpperCase()} WON` : 'DRAW'}
												</span>
											</div>
											<small class="muted">{day(x.from)} – {day(x.to)} · Cycle {x.cycle}</small>
										</div>
										{#if x.prize}<span class="prize label">★ {x.prize.toUpperCase()}</span>{/if}
									</div>

									<div class="war-result">
										<div class="share-l num">
											<span class="ink" data-side="magma">Magma {pct(x.share.magma)}</span>
											<span class="ink" data-side="aqua">Aqua {pct(x.share.aqua)}</span>
										</div>
										<div class="share" role="img" aria-label="Final map share: Magma {pct(x.share.magma)}, Aqua {pct(x.share.aqua)}">
											<span class="m" style:width={pct(x.share.magma)}></span>
											<span class="a" style:width={pct(x.share.aqua)}></span>
										</div>
									</div>

									{#if x.podium.length}
										<ol class="podium">
											{#each x.podium as p, i (p.pib)}
												<li class="p-place-{i + 1}">
													<span class="pixel place">#{i + 1}</span>
													{@render who(p)}
													<small class="num muted">{p.points} pts</small>
												</li>
											{/each}
										</ol>
									{/if}
								</article>
							{:else}
								<div class="win empty-tab">
									<p class="muted">No season has closed yet — the current turf war is still raging.</p>
								</div>
							{/each}
						</div>
					</div>
				{:else if tab === 'firsts'}
					{#if h.firsts.length}
						<ul class="firsts-grid">
							{#each h.firsts as f (f.what)}
								<li class="first-card win">
									<div class="f-head">
										<span class="star" aria-hidden="true">
											<svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
												<path d="M12 2l2.9 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l7.1-1.01L12 2z" />
											</svg>
										</span>
										<div class="f-text">
											<b>{f.what}</b>
											<small class="muted">{f.hint}</small>
										</div>
									</div>
									<div class="f-foot">
										<span class="winner-badge" data-side={f.side || undefined}>
											{@render who(f)}
										</span>
										<time class="muted" datetime={f.at}>{day(f.at)}</time>
									</div>
								</li>
							{/each}
						</ul>
					{:else}
						<div class="win empty-tab"><p class="muted">No server firsts claimed yet — be the first to make history.</p></div>
					{/if}
				{:else}
					{#if h.holders.length}
						<ul class="holders-grid">
							{#each h.holders as r (r.id)}
								<li class="holder-card win" data-side={r.side}>
									<a class="rec-link" href="/scoreboard?view=records&record={r.id}">
										<span class="rec-cat label">{r.record}</span>
										<b class="rec-val num">{recordValue(r.id, r.value)}</b>
										<span class="beat-cue">Beat this →</span>
									</a>
									<div class="rec-foot">
										<span class="holder-badge" data-side={r.side}>
											{@render who(r)}
										</span>
										<small class="muted">{day(r.at)}</small>
									</div>
								</li>
							{/each}
						</ul>
					{:else}
						<div class="win empty-tab"><p class="muted">No records set yet.</p></div>
					{/if}
				{/if}
			</div>
		{/if}
	{:catch e}
		<p class="down" role="alert">{e.message}</p>
	{/await}
</main>

<style>
	main {
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}
	/* Viewport-locked Hoenn Trophy Room on desktop */
	@media (min-width: 900px) and (min-height: 501px) {
		main {
			height: calc(100dvh - 48px);
			overflow: hidden;
			padding: 1.15rem 2rem 1.25rem;
		}
	}
	.pixel {
		font-family: var(--font-pixel);
		font-weight: 400;
	}

	/* Compact Trophy Room Hero + Tab Bar */
	.hero {
		flex-shrink: 0;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.85rem 1.25rem;
		padding: 0.9rem 1.15rem;
		border-radius: 16px;
		background:
			radial-gradient(ellipse 65% 110% at 0% 0%, color-mix(in srgb, var(--gold) 16%, transparent), transparent 65%),
			var(--panel);
		border: 1px solid color-mix(in srgb, var(--gold) 35%, var(--border));
	}
	.hero-left {
		display: flex;
		align-items: center;
		gap: 0.85rem;
		min-width: 0;
	}
	.trophy-emblem {
		flex-shrink: 0;
		width: 44px;
		height: 44px;
		border-radius: 12px;
		display: grid;
		place-items: center;
		background: linear-gradient(145deg, color-mix(in srgb, var(--gold) 26%, var(--sunk)), var(--sunk));
		border: 1px solid color-mix(in srgb, var(--gold) 55%, var(--border));
		color: var(--gold);
		box-shadow: 0 4px 16px -4px rgb(242 193 78 / 0.35);
	}
	.hero-copy {
		min-width: 0;
	}
	.hero-copy h1 {
		margin: 0;
		color: var(--gold);
		font-size: clamp(1.25rem, 2vw, 1.65rem);
		letter-spacing: 0.02em;
	}

	.tab-bar {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		padding: 4px;
		border-radius: 12px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.tab-bar button {
		min-height: 34px;
		padding: 0 0.8rem;
		border: 0;
		border-radius: 8px;
		background: transparent;
		color: var(--muted);
		font-size: 0.82rem;
		font-weight: 600;
		gap: 0.45rem;
	}
	.tab-bar button:hover {
		color: var(--text);
		background: color-mix(in srgb, var(--raised) 60%, transparent);
	}
	.tab-bar button[aria-selected='true'] {
		background: var(--panel);
		color: var(--gold);
		box-shadow: 0 1px 4px rgb(0 0 0 / 0.35), inset 0 0 0 1px color-mix(in srgb, var(--gold) 35%, transparent);
	}
	.tab-count {
		padding: 1px 6px;
		border-radius: 999px;
		font-size: 0.72rem;
		background: var(--sunk);
		color: var(--text-2);
	}
	.tab-bar button[aria-selected='true'] .tab-count {
		background: color-mix(in srgb, var(--gold) 18%, var(--sunk));
		color: var(--gold);
	}

	/* Scrollable active tab panel */
	.panel-scroll {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding-right: 2px;
	}
	ul,
	ol {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.loading,
	.empty-tab {
		text-align: center;
		padding: 2.5rem 1.5rem;
	}
	.loading p,
	.empty-tab p {
		margin: 0;
	}

	/* Seasons Tab */
	.seasons-stack {
		display: flex;
		flex-direction: column;
		gap: 1.25rem;
	}
	.sub-block {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}
	.sub-h {
		margin: 0;
		font-size: 0.85rem;
		color: var(--muted);
		letter-spacing: 0.04em;
	}
	.grand-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(290px, 1fr));
		gap: 0.75rem;
	}
	.season,
	.grand {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
		padding: 1.1rem 1.25rem;
		border-left: 4px solid var(--accent);
		background:
			radial-gradient(ellipse 55% 90% at 0% 0%, color-mix(in srgb, var(--accent) 11%, transparent), transparent 65%),
			var(--panel);
	}
	.season.draw {
		border-left-color: var(--contested);
		background:
			radial-gradient(ellipse 55% 90% at 0% 0%, color-mix(in srgb, var(--contested) 10%, transparent), transparent 65%),
			var(--panel);
	}
	.s-head {
		display: flex;
		align-items: center;
		gap: 0.9rem;
		flex-wrap: wrap;
	}
	.s-n {
		font-size: 1.45rem;
		color: var(--accent-tint);
		min-width: 3rem;
		text-align: center;
		padding: 0.25rem 0.5rem;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid color-mix(in srgb, var(--accent) 35%, var(--border));
	}
	.grand-n {
		color: var(--gold);
		border-color: color-mix(in srgb, var(--gold) 45%, var(--border));
	}
	.s-what {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 3px;
	}
	.s-title-row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
	}
	.winner-label {
		font-size: 1.05rem;
		color: var(--text);
	}
	.outcome-pill {
		padding: 0.15rem 0.5rem;
		border-radius: 999px;
		font-size: 0.65rem;
		background: color-mix(in srgb, var(--contested) 16%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--contested) 45%, transparent);
		color: var(--contested);
	}
	.outcome-pill[data-side] {
		background: color-mix(in srgb, var(--accent) 18%, var(--sunk));
		border-color: color-mix(in srgb, var(--accent) 50%, transparent);
		color: var(--accent-tint);
	}
	.gold-pill {
		background: color-mix(in srgb, var(--gold) 18%, var(--sunk));
		border-color: color-mix(in srgb, var(--gold) 50%, transparent);
		color: var(--gold);
	}
	.prize {
		padding: 0.25rem 0.65rem;
		border-radius: 999px;
		background: color-mix(in srgb, var(--gold) 14%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--gold) 55%, transparent);
		color: var(--gold);
		white-space: nowrap;
		font-size: 0.7rem;
	}
	.war-result {
		display: flex;
		flex-direction: column;
		gap: 0.35rem;
	}
	.share-l {
		display: flex;
		justify-content: space-between;
		font-size: 0.82rem;
	}
	.share {
		display: flex;
		height: 12px;
		border-radius: 999px;
		overflow: hidden;
		background: var(--nobody);
		border: 1px solid var(--border);
	}
	.share .m {
		background: linear-gradient(90deg, var(--magma-shade), var(--magma));
	}
	.share .a {
		background: linear-gradient(90deg, var(--aqua), var(--aqua-shade));
		margin-left: auto;
	}
	.podium {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0.55rem;
	}
	.podium li {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		padding: 0.5rem 0.65rem;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--rule);
		min-width: 0;
	}
	.podium li.p-place-1 {
		border-color: color-mix(in srgb, var(--gold) 55%, var(--border));
		background: color-mix(in srgb, var(--gold) 7%, var(--sunk));
	}
	.place {
		font-size: 0.75rem;
		color: var(--muted);
	}
	.p-place-1 .place {
		color: var(--gold);
	}
	.podium small {
		margin-left: auto;
		white-space: nowrap;
		font-size: 0.76rem;
	}
	.picks li {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0.4rem;
		padding: 0.3rem 0;
		font-size: 0.88rem;
	}
	.pack-name {
		color: var(--gold);
	}

	/* Shared trainer link */
	.who {
		display: inline-flex;
		align-items: center;
		gap: 0.4rem;
		color: var(--text);
		text-decoration: none;
		font-weight: 600;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.who:hover {
		text-decoration: underline;
	}
	.who i {
		flex: none;
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--accent);
	}

	/* Server Firsts Tab: 2-column golden milestone cards */
	.firsts-grid {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 0.75rem;
	}
	.first-card {
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		gap: 0.75rem;
		padding: 1rem 1.1rem;
		border: 1px solid color-mix(in srgb, var(--gold) 42%, var(--border));
		background:
			radial-gradient(ellipse 70% 80% at 0% 0%, color-mix(in srgb, var(--gold) 12%, transparent), transparent 65%),
			var(--panel);
		transition: border-color 140ms ease, transform 140ms ease;
	}
	.first-card:hover {
		border-color: color-mix(in srgb, var(--gold) 70%, var(--border));
	}
	.f-head {
		display: flex;
		align-items: flex-start;
		gap: 0.75rem;
	}
	.star {
		flex: none;
		width: 34px;
		height: 34px;
		border-radius: 10px;
		display: grid;
		place-items: center;
		background: linear-gradient(145deg, #ffe28a, #c98f18);
		color: #1c1300;
		box-shadow: 0 3px 12px -3px rgb(242 193 78 / 0.45);
	}
	.f-text {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 3px;
	}
	.f-text b {
		font-size: 0.98rem;
		color: var(--gold);
		line-height: 1.25;
	}
	.f-text small {
		font-size: 0.8rem;
		line-height: 1.35;
	}
	.f-foot {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		padding-top: 0.55rem;
		border-top: 1px solid var(--rule);
	}
	.f-foot time {
		font-size: 0.76rem;
		white-space: nowrap;
	}
	.winner-badge,
	.holder-badge {
		display: inline-flex;
		align-items: center;
		padding: 0.22rem 0.6rem;
		border-radius: 999px;
		background: var(--sunk);
		border: 1px solid var(--border);
		max-width: 72%;
		font-size: 0.84rem;
	}
	.winner-badge[data-side],
	.holder-badge[data-side] {
		background: color-mix(in srgb, var(--accent) 14%, var(--sunk));
		border-color: color-mix(in srgb, var(--accent) 42%, transparent);
	}

	/* Record Holders Tab: 3-column trophy grid */
	.holders-grid {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0.75rem;
	}
	.holder-card {
		position: relative;
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		gap: 0.75rem;
		padding: 1rem 1.1rem;
		min-width: 0;
		border-top: 3px solid var(--accent);
		background:
			radial-gradient(ellipse 80% 60% at 50% 0%, color-mix(in srgb, var(--accent) 10%, transparent), transparent 70%),
			var(--panel);
		transition: border-color 140ms ease, background 140ms ease, transform 140ms ease;
	}
	.holder-card:hover {
		background:
			radial-gradient(ellipse 80% 60% at 50% 0%, color-mix(in srgb, var(--accent) 16%, transparent), transparent 70%),
			var(--raised);
		border-color: var(--accent);
	}
	.rec-link {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
		text-decoration: none;
	}
	.rec-link::after {
		content: '';
		position: absolute;
		inset: 0;
	}
	.rec-cat {
		font-size: 0.7rem;
		text-transform: uppercase;
		color: var(--muted);
	}
	.rec-val {
		font-size: 1.7rem;
		line-height: 1.15;
		color: var(--accent-tint);
		letter-spacing: -0.02em;
	}
	.beat-cue {
		margin-top: 0.15rem;
		font-size: 0.75rem;
		font-weight: 600;
		color: var(--muted);
		transition: color 140ms ease;
	}
	.holder-card:hover .beat-cue {
		color: var(--gold);
	}
	.rec-foot {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		padding-top: 0.55rem;
		border-top: 1px solid var(--rule);
	}
	.rec-foot small {
		font-size: 0.74rem;
		white-space: nowrap;
	}
	.holder-card .who {
		position: relative;
		z-index: 1;
	}

	@media (max-width: 1080px) {
		.holders-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	@media (max-width: 767px) and (min-height: 501px) {
		main {
			gap: 0.7rem;
		}
		.hero {
			padding: 0.7rem 0.85rem;
			gap: 0.6rem;
		}
		.trophy-emblem {
			width: 36px;
			height: 36px;
		}
		.podium,
		.firsts-grid,
		.holders-grid {
			grid-template-columns: minmax(0, 1fr);
		}
		.tab-bar {
			width: 100%;
			justify-content: space-between;
		}
		.tab-bar button {
			flex: 1;
			min-height: 36px;
			padding: 0 0.45rem;
			font-size: 0.76rem;
		}
		.s-n {
			font-size: 1.15rem;
			min-width: 2.4rem;
		}
	}
	@media (max-height: 500px) and (max-width: 960px) {
		main {
			gap: 0.6rem;
		}
		.hero {
			padding: 0.5rem 0.8rem;
			gap: 0.5rem 0.85rem;
		}
		.trophy-emblem {
			width: 32px;
			height: 32px;
		}
		.hero-copy h1 {
			font-size: 1.1rem;
		}
		.tab-bar button {
			min-height: 30px;
			padding: 0 0.6rem;
			font-size: 0.75rem;
		}
		.holders-grid,
		.firsts-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
