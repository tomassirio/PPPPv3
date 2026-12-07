<script lang="ts">
	import * as brain from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';

	const pib = brain.me();
	const run = brain.run();
	let progress = $state<brain.Progress | null>(null);
	$effect(() => {
		const load = () => brain.progress().then((p) => (progress = p), () => {});
		load();
		const t = setInterval(load, 30_000);
		return () => clearInterval(t);
	});
	const played = (s: number) => `${Math.floor(s / 3600)}:${String(Math.floor(s / 60) % 60).padStart(2, '0')}`;
	const status = brain.status();
	const options = brain.signInOptions();

	async function signOut() {
		await brain.signOut();
		location.reload();
	}
</script>

<main>
	<h1>PPPPv3</h1>
	<p class="sides"><span class="magma">Magma</span> vs <span class="aqua">Aqua</span></p>

	{#await pib then p}
		{#if p}
			<p>Signed in as <b>{p.name}</b></p>
			{#await run then r}
				{#if r}
					<p class="run"><b class={r.side}>{sideName[r.side]}</b> · {gameName[r.game]}</p>
					{#if progress}
						<p class="muted">
							{progress.trainer} · Badges {progress.badges} · Pokédex {progress.dexSeen} seen / {progress.dexOwned} caught
							· {played(progress.playSeconds)} played
						</p>
					{/if}
					<p><a class="button" href="/play">Play</a> <a href="/turf">Turf map</a> · <a href="/team">Team</a></p>
					<p><a href="/start">Switch game or side</a></p>
				{:else}
					<p><a class="button" href="/start">Pick your side</a></p>
				{/if}
			{/await}
			<nav>
				{#if p.role === 'admin'}<a href="/admin">Admin</a>{/if}
				<button onclick={signOut}>Sign out</button>
			</nav>
		{:else}
			{#await options then o}
				{#if o.google}<a class="button" href={brain.googleSignIn}>Sign in with Google</a>{/if}
				{#if o.dev}
					<!-- Dev login (local only): a plain GET form, so the browser follows the redirect and keeps the cookie. -->
					<form method="GET" action={brain.devSignIn}>
						<label>Email <input name="email" type="email" required autocomplete="email" /></label>
						<label class="check"><input name="admin" type="checkbox" value="true" /> Admin</label>
						<button>Sign in (dev)</button>
					</form>
				{/if}
				{#if !o.google && !o.dev}<p class="down">No way to sign in is configured.</p>{/if}
			{/await}
		{/if}
	{/await}

	<footer class="muted">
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
	h1 {
		font-size: 3rem;
		margin: 0;
	}
	.sides {
		font-size: 1.25rem;
		margin: 0.25rem 0 2rem;
	}
	.run {
		font-size: 1.25rem;
	}
	nav {
		display: flex;
		gap: 1rem;
		align-items: center;
		margin-top: 2rem;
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
	}
</style>
