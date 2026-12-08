<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import Splash from '#lib/Splash.svelte';

	// Signed in: straight to the game, or to picking a side first. Signed out: the sign-in page.
	const signedOut = brain.me().then(async (p) => {
		if (!p) return true;
		await goto((await brain.run()) ? '/play' : '/start', { replaceState: true });
		return false;
	});
	const options = brain.signInOptions();
</script>

{#await signedOut then out}
	{#if out}
		<Splash>
			<p class="lead">Your own Game Boy Advance: Ruby, Sapphire or Emerald, for Team Magma or Team Aqua.</p>
			{#await options then o}
				{#if o.google}
					<a class="button light pill google" href={brain.googleSignIn}>
						<svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" aria-hidden="true"><path d="M20 12h-8M20 12a8 8 0 1 1-2.3-5.6" /></svg>
						Sign in with Google
					</a>
				{/if}
				{#if o.dev}
					<!-- Dev login (local only): a plain GET form, so the browser follows the redirect and keeps the cookie. -->
					<form method="GET" action={brain.devSignIn}>
						<label>Email <input name="email" type="email" required autocomplete="email" /></label>
						<label class="check"><input name="admin" type="checkbox" value="true" /> Admin</label>
						<button class="light pill">Sign in (dev)</button>
					</form>
				{/if}
				{#if !o.google && !o.dev}<p class="down">No way to sign in is configured.</p>{/if}
			{/await}
			<p class="muted small">Not on the list yet? Signing in sends an access request.</p>
		</Splash>
	{/if}
{:catch e}
	<Splash><p class="down" role="alert">{e.message}</p></Splash>
{/await}

<style>
	p {
		margin: 0;
	}
	.lead {
		max-width: 32rem;
		font-size: 1.35rem;
		line-height: 1.45;
		color: #e3e1ee;
	}
	.google {
		height: 60px;
		padding: 0 28px;
		font-size: 1.1rem;
	}
	form {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: end;
	}
	label {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
		font-size: 0.9rem;
		color: var(--text-2);
		text-align: left;
	}
	label.check {
		flex-direction: row;
		align-items: center;
		min-height: 44px;
	}
	input[type='email'] {
		min-height: 44px;
		padding: 0 0.75rem;
		background: rgb(13 14 23 / 0.7);
		color: var(--text);
		border: 1px solid var(--border);
		border-radius: 12px;
		font: inherit;
	}
	.small {
		font-size: 0.85rem;
	}
	@media (max-width: 900px) {
		.lead {
			font-size: 1rem;
		}
		.google {
			width: 100%;
			height: 56px;
		}
		form {
			justify-content: center;
		}
	}
</style>
