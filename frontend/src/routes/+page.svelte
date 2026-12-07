<script lang="ts">
	// The husk's only page: proves browser → nginx → brain → Postgres/Redis end to end.
	type Status = { version: string; postgres: string; redis: string };

	const status: Promise<Status> = fetch('/api/v1/status').then((r) => {
		if (!r.ok) throw new Error(`brain answered ${r.status}`);
		return r.json();
	});
</script>

<main>
	<h1>PPPPv3</h1>
	<p class="sides"><span class="magma">Magma</span> vs <span class="aqua">Aqua</span></p>
	{#await status}
		<p class="muted">Asking the brain…</p>
	{:then s}
		<dl>
			<dt>Brain</dt><dd class="ok">{s.version}</dd>
			<dt>Postgres</dt><dd class={s.postgres}>{s.postgres}</dd>
			<dt>Redis</dt><dd class={s.redis}>{s.redis}</dd>
		</dl>
	{:catch e}
		<p class="down">{e.message}</p>
	{/await}
</main>

<style>
	main {
		max-width: 28rem;
		margin: 0 auto;
		padding: 4rem 1.5rem;
	}
	h1 {
		font-family: var(--font-display);
		font-weight: 400;
		font-size: 3rem;
		margin: 0;
	}
	.sides {
		font-size: 1.25rem;
		margin: 0.25rem 0 2rem;
	}
	.magma {
		color: var(--magma);
	}
	.aqua {
		color: var(--aqua);
	}
	dl {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: 0.5rem 1.5rem;
		margin: 0;
	}
	dt {
		color: var(--muted);
	}
	dd {
		margin: 0;
	}
	.muted {
		color: var(--muted);
	}
	.ok {
		color: var(--ok);
	}
	.down {
		color: var(--down);
	}
</style>
