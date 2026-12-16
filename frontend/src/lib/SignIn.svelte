<script lang="ts">
	// The ways in this brain offers: Google, and the dev login (local only).
	import * as brain from '#lib/api.ts';

	const options = brain.signInOptions();
</script>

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
			<label>Email <input name="email" type="email" inputmode="email" enterkeyhint="go" autocapitalize="none" required autocomplete="email" /></label>
			<label class="check"><input name="admin" type="checkbox" value="true" /> Admin</label>
			<button class="light pill">Sign in (dev)</button>
		</form>
	{/if}
	{#if !o.google && !o.dev}<p class="down">No way to sign in is configured.</p>{/if}
{/await}

<style>
	p {
		margin: 0;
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
		font-size: 16px;
		box-sizing: border-box;
	}
	@media (max-width: 900px) {
		.google {
			width: 100%;
			height: 56px;
		}
		form {
			justify-content: center;
			width: 100%;
		}
		label:has(input[type='email']),
		input[type='email'] {
			width: 100%;
		}
	}
</style>
