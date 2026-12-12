<script lang="ts">
	import { chip } from '#lib/advice.ts';
	import { setAdvice } from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';

	// Battle advice: a Rookie's moves against each foe, and whether the wild one is new for the Pokédex.
	const b = $derived(live.battle);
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

{#if b?.on && (b.mons?.length || b.catch)}
	<section class="advice" aria-live="polite">
		<header>
			<h2>Battle advice</h2>
			<button type="button" onclick={turnOff}>Turn off</button>
		</header>
		{#if error}<p class="err" role="alert">{error}</p>{/if}
		{#each b.mons ?? [] as m, i (i)}
			<div class="mon">
				<h3>{m.name}</h3>
				<ul>
					{#each m.moves as h, j (j)}
						{@const c = chip(h)}
						<li>
							<span class="move">{h.move}</span>
							{#if b.double}<span class="foe">vs {h.foe}</span>{/if}
							{#if c}<span class="chip {c.kind}">{c.text}</span>{/if}
						</li>
					{/each}
				</ul>
			</div>
		{/each}
		{#if b.catch}<p class="catch">{b.catch}</p>{/if}
	</section>
{/if}

<style>
	.advice {
		display: grid;
		gap: 0.5rem;
		padding: 0.85rem 1rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
		border-left: 3px solid var(--accent);
		box-sizing: border-box;
		overflow: auto; /* a short phone's strip: it scrolls, never grows over the game */
		max-height: min(16rem, 40cqh);
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	h2,
	h3,
	p,
	ul {
		margin: 0;
	}
	h2 {
		font-size: 0.95rem;
	}
	h3 {
		font-size: 0.85rem;
		color: var(--muted);
	}
	header button {
		min-height: 32px;
		padding: 0 0.5rem;
		font-size: 0.8rem;
	}
	ul {
		list-style: none;
		padding: 0;
		display: grid;
		gap: 0.25rem;
	}
	li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.25rem 0.5rem;
		font-size: 0.9rem;
	}
	.move {
		color: var(--text-2);
	}
	.foe {
		color: var(--muted);
		font-size: 0.8rem;
	}
	.chip {
		margin-left: auto;
		padding: 0.1rem 0.5rem;
		border-radius: 999px;
		font-size: 0.75rem;
		border: 1px solid var(--border);
	}
	.chip.super {
		background: var(--accent);
		color: var(--accent-ink);
		border-color: var(--accent);
		font-weight: 700;
	}
	.chip.weak,
	.chip.status {
		color: var(--muted);
	}
	.chip.none {
		color: var(--muted);
		text-decoration: line-through;
	}
	.err {
		color: var(--muted);
		font-size: 0.8rem;
	}
	.catch {
		padding: 0.5rem 0.75rem;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--accent);
		color: var(--text-2);
		font-size: 0.9rem;
	}
</style>
