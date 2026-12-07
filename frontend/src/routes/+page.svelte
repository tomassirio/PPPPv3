<script lang="ts">
	import { api, me } from '#lib/api.ts';

	type Status = { version: string; postgres: string; redis: string };

	const pib = me();
	const status: Promise<Status> = api('GET', '/api/v1/status');
	const options = api<{ google: boolean; dev: boolean }>('GET', '/api/v1/auth/options');

	async function signOut() {
		await api('POST', '/api/v1/auth/logout');
		location.reload();
	}
</script>

<main>
	<h1>PPPPv3</h1>
	<p class="sides"><span class="magma">Magma</span> vs <span class="aqua">Aqua</span></p>

	{#await pib then p}
		{#if p}
			<p>Signed in as <b>{p.name}</b></p>
			<nav>
				{#if p.role === 'admin'}<a href="/admin">Admin</a>{/if}
				<button onclick={signOut}>Sign out</button>
			</nav>
		{:else}
			{#await options then o}
				{#if o.google}<a class="button" href="/api/v1/auth/google">Sign in with Google</a>{/if}
				{#if o.dev}
					<!-- Dev login (local only): a plain GET form, so the browser follows the redirect and keeps the cookie. -->
					<form method="GET" action="/api/v1/auth/dev">
						<label>Email <input name="email" type="email" required autocomplete="email" /></label>
						<label class="check"><input name="admin" type="checkbox" value="true" /> Admin</label>
						<button>Sign in (dev)</button>
					</form>
				{/if}
				{#if !o.google && !o.dev}<p class="down">No way to sign in is configured.</p>{/if}
			{/await}
		{/if}
	{/await}

	<footer>
		{#await status then s}
			<span>v{s.version}</span>
			<span class={s.postgres}>Postgres {s.postgres}</span>
			<span class={s.redis}>Redis {s.redis}</span>
		{:catch e}
			<span class="down">{e.message}</span>
		{/await}
	</footer>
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
	nav {
		display: flex;
		gap: 1rem;
		align-items: center;
	}
	a,
	button {
		color: var(--paper);
		font: inherit;
	}
	.button,
	button {
		display: inline-block;
		min-height: 44px;
		padding: 0.6rem 1rem;
		border: 1px solid var(--rule);
		border-radius: 6px;
		background: none;
		cursor: pointer;
		text-decoration: none;
		box-sizing: border-box;
	}
	form {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: end;
		margin-top: 1rem;
	}
	label {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
		font-size: 0.9rem;
		color: var(--muted);
	}
	label.check {
		flex-direction: row;
		align-items: center;
		min-height: 44px;
	}
	input[type='email'] {
		min-height: 44px;
		padding: 0 0.75rem;
		background: none;
		color: var(--paper);
		border: 1px solid var(--rule);
		border-radius: 6px;
		font: inherit;
	}
	footer {
		display: flex;
		gap: 1rem;
		margin-top: 4rem;
		font-size: 0.8rem;
		color: var(--muted);
	}
	.ok {
		color: var(--ok);
	}
	.down {
		color: var(--down);
	}
</style>
