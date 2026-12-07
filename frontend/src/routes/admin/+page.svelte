<script lang="ts">
	import { api } from '#lib/api.ts';

	type Request = { email: string; name: string; createdAt: string };

	let requests = $state<Request[]>([]);
	let error = $state('');

	api<Request[]>('GET', '/api/v1/admin/access-requests').then(
		(r) => (requests = r),
		(e) => (error = e.message)
	);

	async function decide(email: string, verdict: 'approve' | 'deny') {
		try {
			await api('POST', `/api/v1/admin/access-requests/${encodeURIComponent(email)}/${verdict}`);
			requests = requests.filter((r) => r.email !== email);
		} catch (e) {
			error = (e as Error).message;
		}
	}
</script>

<main>
	<h1>Access requests</h1>
	{#if error}<p class="down">{error}</p>{/if}
	{#if !error && requests.length === 0}<p class="muted">Nobody is waiting.</p>{/if}
	<ul>
		{#each requests as r (r.email)}
			<li>
				<span><b>{r.name}</b> <span class="muted">{r.email}</span></span>
				<button onclick={() => decide(r.email, 'approve')}>Let in</button>
				<button onclick={() => decide(r.email, 'deny')}>Deny</button>
			</li>
		{/each}
	</ul>
	<p><a href="/">Back</a></p>
</main>

<style>
	main {
		max-width: 40rem;
		margin: 0 auto;
		padding: 4rem 1.5rem;
	}
	h1 {
		font-family: var(--font-display);
		font-weight: 400;
	}
	ul {
		list-style: none;
		padding: 0;
	}
	li {
		display: flex;
		gap: 1rem;
		align-items: center;
		padding: 0.75rem 0;
		border-top: 1px solid var(--rule);
	}
	li > span {
		flex: 1;
	}
	button {
		min-height: 44px;
		padding: 0 1rem;
		color: var(--paper);
		background: none;
		border: 1px solid var(--rule);
		border-radius: 6px;
		font: inherit;
		cursor: pointer;
	}
	a {
		color: var(--paper);
	}
	.muted {
		color: var(--muted);
	}
	.down {
		color: var(--down);
	}
</style>
