<script lang="ts">
	import { typeColor, verdict } from '#lib/advice.ts';
	import { setAdvice } from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';

	// Battle advice: who the Rookie is fighting, how each of their moves lands on it, the move to pick,
	// and whether the wild one is new for the Pokédex.
	// bare: in /play's dynamic panel, which is its frame.
	let { bare = false }: { bare?: boolean } = $props();
	let kept: typeof live.battle = null; // in the panel the last advice stays until the ink covers it
	const b = $derived(live.battle ? (kept = live.battle) : bare ? kept : null);
	const shownFoes = $derived(live.foe ? [] : (b?.foes ?? [])); // the foe card above says who it is
	let error = $state('');

	async function turnOff() {
		try {
			await setAdvice(false); // Settings turns it back on
			live.battle = null;
		} catch (e) {
			error = e instanceof Error ? e.message : 'Could not turn off';
			setTimeout(() => (error = ''), 4000);
		}
	}
</script>

{#snippet types(list: string[])}
	{#each list as t (t)}<span class="type" style:--t={typeColor(t)}>{t}</span>{/each}
{/snippet}

{#if b?.on && (b.mons?.length || b.catch)}
	<section class="advice" class:bare aria-live="polite" aria-label="Battle advice">
		<header>
			<span class="hp-chip">Battle advice</span>
			<button type="button" class="off" onclick={turnOff}>Turn off</button>
		</header>
		{#if error}<p class="err" role="alert">{error}</p>{/if}
		{#each shownFoes as f, i (i)}
			<p class="vs"><span class="muted">vs</span> <b>{f.name}</b> {@render types(f.types)}</p>
		{/each}
		{#each b.mons ?? [] as m, i (i)}
			{@const best = m.moves.find((h) => h.best)}
			<div class="mon">
				<p class="pick">
					{#if best}Your <b>{m.name}</b>: use <b class="best-move">{best.move}</b>{#if b.double}<span class="muted"> on {best.foe}</span>{/if}
					{:else}Your <b>{m.name}</b> has no attacking move that works here.{/if}
				</p>
				<ul>
					{#each m.moves as h, j (j)}
						{@const v = verdict(h)}
						<li class:best={h.best}>
							<span class="move">{h.move}</span>
							{@render types([h.type])}
							{#if b.double}<span class="foe">on {h.foe}</span>{/if}
							<span class="v {v.kind}">{v.text}</span>
						</li>
					{/each}
				</ul>
			</div>
		{/each}
		{#if b.catch}<p class="catch"><b>Catch it!</b> {b.catch}</p>{/if}
	</section>
{/if}

<style>
	/* The host panel's frame, inline (2026-12-15-host-panels-design.md): the side's glow and edge. */
	.advice {
		display: grid;
		gap: 0.6rem;
		padding: 0.85rem 1rem;
		border-radius: 16px;
		background:
			radial-gradient(ellipse 90% 45% at 50% 0%, color-mix(in srgb, var(--accent) 12%, transparent), transparent 70%),
			var(--panel);
		border: 1px solid color-mix(in srgb, var(--accent) 45%, var(--border-strong));
		box-sizing: border-box;
	}
	.advice.bare {
		padding: 0;
		border: 0;
		border-radius: 0;
		background: none;
		align-content: start;
	}
	/* A short phone's strip: it scrolls, never grows over the game. */
	@media (max-width: 767px) {
		.advice {
			overflow: auto;
			max-height: min(20rem, 40cqh);
		}
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	p,
	ul {
		margin: 0;
	}
	.off {
		min-height: 28px;
		padding: 0 0.7rem;
		border-radius: 999px;
		border-color: var(--border-strong);
		background: var(--sunk);
		font-size: 0.75rem;
		color: var(--text-2);
	}
	@media (pointer: coarse) {
		.off {
			min-height: 44px;
			padding: 0 0.95rem;
		}
	}
	.vs {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.35rem;
		font-size: 1.05rem;
	}
	.pick {
		padding: 0.5rem 0.7rem;
		border-radius: 10px;
		background: var(--sunk);
		color: var(--text-2);
	}
	.best-move {
		color: var(--ok);
	}
	ul {
		list-style: none;
		padding: 0;
		display: grid;
		gap: 0.15rem;
		margin-top: 0.4rem;
	}
	li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.25rem 0.5rem;
		padding: 0.3rem 0.5rem;
		border-radius: 8px;
		font-size: 0.9rem;
	}
	li.best {
		background: color-mix(in srgb, var(--ok) 12%, transparent);
	}
	.move {
		color: var(--text);
		font-weight: 600;
	}
	.type {
		padding: 0.05rem 0.45rem;
		border-radius: 999px;
		font-size: 0.7rem;
		font-weight: 700;
		color: #111;
		background: var(--t);
	}
	.foe {
		color: var(--muted);
		font-size: 0.8rem;
	}
	.v {
		margin-left: auto;
		font-size: 0.8rem;
		font-weight: 600;
	}
	.v.strong {
		color: var(--ok);
	}
	.v.normal {
		color: var(--text-2);
	}
	.v.weak {
		color: var(--hp-mid);
	}
	.v.none {
		color: var(--alert);
	}
	.v.status {
		color: var(--muted);
		font-weight: 400;
	}
	.err {
		color: var(--muted);
		font-size: 0.8rem;
	}
	.catch {
		padding: 0.55rem 0.75rem;
		border-radius: 10px;
		background: color-mix(in srgb, var(--gold) 12%, var(--sunk));
		border: 1px solid var(--gold);
		color: var(--text-2);
		font-size: 0.9rem;
	}
	.catch b {
		color: var(--gold);
	}
</style>
