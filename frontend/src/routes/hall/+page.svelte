<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	// The Hall of Fame (4e): closed seasons, Grand Champions, server firsts and each record's holder,
	// newest first. Ceremonial: side colours, the pixel font for headings, gold for firsts.
	import * as brain from '#lib/api.ts';
	import { sideName } from '#lib/names.ts';
	import { recordValue } from '#lib/score.ts';
	import Empty from '#lib/Empty.svelte';
	import { icons } from '#lib/icons.ts';

	const data = brain.hall();
	const day = (at: string) => new Date(at).toLocaleDateString([], { day: 'numeric', month: 'short', year: 'numeric' });
	const pct = (x: number) => `${Math.round(x * 100)}%`;
	const short = { magma: 'Magma', aqua: 'Aqua' } as const;
</script>

<svelte:head><title>Hall of Fame · PPPPv3</title></svelte:head>

{#snippet who(w: { pib: number; name: string; side: brain.Side | '' })}
	<a class="who" href="/trainer/{w.pib}" data-side={w.side || undefined}><i aria-hidden="true"></i><span style:color={inkOf(w)}>{w.name}</span></a>
{/snippet}

<main>
	<header>
		<h1 class="pixel">Hall of Fame</h1>
		<p class="muted">Who won what, who got there first, and who holds every record.</p>
	</header>

	{#await data then h}
		{#if !h.seasons.length && !h.firsts.length && !h.holders.length}
			<Empty icon={icons.hall} title="The Hall is empty" line="Seasons, server firsts and records land here as they happen." label="Back to Play" href="/play" />
		{:else}
			<section aria-labelledby="h-seasons">
				<h2 class="pixel" id="h-seasons">Seasons</h2>
				{#each h.seasons as x (x.n)}
					<article class="season win" data-side={x.winner || undefined}>
						<div class="s-head">
							<span class="pixel s-n">S{x.n}</span>
							<div class="s-what">
								<b>{x.winner ? `${sideName[x.winner]} won` : 'A draw'}</b>
								<small class="muted">{day(x.from)} – {day(x.to)} · cycle {x.cycle}</small>
							</div>
							{#if x.prize}<span class="prize label">{x.prize.toUpperCase()}</span>{/if}
						</div>
						<div class="share" role="img" aria-label="Map share: Magma {pct(x.share.magma)}, Aqua {pct(x.share.aqua)}">
							<span class="m" style:width={pct(x.share.magma)}></span><span class="a" style:width={pct(x.share.aqua)}></span>
						</div>
						<small class="muted share-l"><span>Magma {pct(x.share.magma)}</span><span>Aqua {pct(x.share.aqua)}</span></small>
						{#if x.podium.length}
							<ol class="podium">
								{#each x.podium as p, i (p.pib)}
									<li><span class="pixel place">{i + 1}</span>{@render who(p)}<small class="num muted">{p.points} pts</small></li>
								{/each}
							</ol>
						{/if}
					</article>
				{:else}
					<p class="muted">No season has closed yet.</p>
				{/each}
			</section>

			{#if h.grands.length}
				<section aria-labelledby="h-grand">
					<h2 class="pixel" id="h-grand">Grand Champions</h2>
					{#each h.grands as g (g.season)}
						<article class="grand win" data-side={g.side === 'both' ? undefined : g.side}>
							<div class="s-head">
								<span class="pixel s-n">C{g.cycle}</span>
								<div class="s-what">
									<b>{g.side === 'both' ? 'Magma and Aqua, tied' : sideName[g.side]}</b>
									<small class="muted">Cycle {g.cycle} · closed {day(g.at)}</small>
								</div>
							</div>
							<ul class="picks">
								{#each g.picks as p (p.pib)}
									<li>{@render who(p)}<span class="muted">picked</span><b>{p.pack}</b></li>
								{:else}
									<li class="muted">No pack picked yet.</li>
								{/each}
							</ul>
						</article>
					{/each}
				</section>
			{/if}

			<div class="cols">
				<section aria-labelledby="h-firsts">
					<h2 class="pixel" id="h-firsts">Server firsts</h2>
					<ul class="firsts">
						{#each h.firsts as f (f.what)}
							<li class="win">
								<span class="star" aria-hidden="true">★</span>
								<span class="f-text"><b>{f.what}</b><small class="muted">{f.hint}</small></span>
								<span class="f-who">{@render who(f)}<small class="muted">{day(f.at)}</small></span>
							</li>
						{:else}
							<li class="muted">No firsts yet.</li>
						{/each}
					</ul>
				</section>

				<section aria-labelledby="h-records">
					<h2 class="pixel" id="h-records">Record holders</h2>
					<ul class="holders">
						{#each h.holders as r (r.id)}
							<li class="win" data-side={r.side}>
								<small class="muted">{r.record}</small>
								<b class="num">{recordValue(r.id, r.value)}</b>
								<span class="f-who">{@render who(r)}<small class="muted">{short[r.side]} · {day(r.at)}</small></span>
							</li>
						{:else}
							<li class="muted">No records yet.</li>
						{/each}
					</ul>
				</section>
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
		gap: 1.5rem;
	}
	.pixel {
		font-family: var(--font-pixel);
		font-weight: 400;
	}
	header h1 {
		margin: 0;
		color: var(--gold);
		letter-spacing: 0.02em;
	}
	header p {
		margin: 0.3rem 0 0;
		font-size: 0.9rem;
	}
	h2 {
		margin: 0 0 0.75rem;
		font-size: 1rem;
		color: var(--text-2);
	}
	section {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}
	section > h2 {
		margin: 0;
	}
	ul,
	ol {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.season,
	.grand {
		display: flex;
		flex-direction: column;
		gap: 0.6rem;
		border-left: 4px solid var(--accent);
	}
	.s-head {
		display: flex;
		align-items: center;
		gap: 0.9rem;
	}
	.s-n {
		font-size: 1.5rem;
		color: var(--accent-tint);
		min-width: 3rem;
	}
	.s-what {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
	}
	.s-what b {
		color: var(--accent-tint);
	}
	.prize {
		padding: 0.2rem 0.6rem;
		border-radius: 999px;
		border: 1px solid var(--gold);
		color: var(--gold);
		white-space: nowrap;
	}
	.share {
		display: flex;
		height: 10px;
		border-radius: 999px;
		overflow: hidden;
		background: var(--nobody);
	}
	.share .m {
		background: var(--magma);
	}
	.share .a {
		background: var(--aqua);
		margin-left: auto;
	}
	.share-l {
		display: flex;
		justify-content: space-between;
		font-size: 0.75rem;
	}
	.podium {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0.5rem;
	}
	.podium li {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		padding: 0.45rem 0.6rem;
		border-radius: 10px;
		background: var(--sunk);
		min-width: 0;
	}
	.podium li:first-child {
		outline: 1px solid var(--gold);
	}
	.place {
		color: var(--gold);
	}
	.podium small {
		margin-left: auto;
		white-space: nowrap;
	}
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
	.picks li {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0.4rem;
		padding: 0.3rem 0;
	}
	.cols {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 1.25rem;
		align-items: start;
	}
	.firsts {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
	}
	.firsts li {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		border: 1px solid color-mix(in srgb, var(--gold) 45%, var(--border));
	}
	.star {
		flex: none;
		width: 32px;
		height: 32px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--gold);
		color: var(--bg);
	}
	.f-text {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
	}
	.f-text b {
		color: var(--gold);
	}
	.f-text small,
	.f-who small {
		font-size: 0.75rem;
	}
	.f-who {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		min-width: 0;
		max-width: 45%;
	}
	.holders {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 0.5rem;
	}
	.holders li {
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 0;
		border-top: 3px solid var(--accent);
	}
	.holders b {
		font-size: 1.3rem;
		color: var(--accent-tint);
	}
	.holders .f-who {
		align-items: flex-start;
		max-width: 100%;
	}
	@media (max-width: 900px) {
		.cols {
			grid-template-columns: minmax(0, 1fr);
		}
	}
	@media (max-width: 767px) {
		.podium {
			grid-template-columns: minmax(0, 1fr);
		}
		.s-n {
			font-size: 1.2rem;
			min-width: 2.4rem;
		}
	}
</style>
