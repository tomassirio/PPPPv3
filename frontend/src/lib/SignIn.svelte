<script lang="ts">
	// Google, and locally the dev form. `onclick` lets the stage play its crash before the link goes.
	import * as brain from '#lib/api.ts';

	let { onclick }: { onclick?: (e: MouseEvent) => void } = $props();
	const options = brain.signInOptions();
</script>

<div class="signin">
	{#await options}
		<div class="go wait" role="status" aria-label="Loading sign-in options"></div>
	{:then o}
		{#if o.google}
			<a class="go" href={brain.googleSignIn} data-sveltekit-reload {onclick}>
				<svg viewBox="0 0 48 48" aria-hidden="true">
					<path fill="#EA4335" d="M24 9.5c3.5 0 6.7 1.2 9.2 3.6l6.9-6.9C35.9 2.4 30.5 0 24 0 14.6 0 6.5 5.4 2.6 13.2l8 6.2C12.4 13.7 17.7 9.5 24 9.5z" />
					<path fill="#4285F4" d="M47 24.6c0-1.6-.2-3.1-.4-4.6H24v9h12.9c-.6 3-2.2 5.5-4.8 7.2l7.7 6C44.4 38 47 31.9 47 24.6z" />
					<path fill="#FBBC05" d="M10.5 28.6a14.5 14.5 0 0 1 0-9.2l-8-6.2a24 24 0 0 0 0 21.6z" />
					<path fill="#34A853" d="M24 48c6.5 0 11.9-2.1 15.9-5.8l-7.7-6c-2.2 1.5-4.9 2.3-8.2 2.3-6.3 0-11.6-4.2-13.5-9.9l-8 6.2C6.5 42.6 14.6 48 24 48z" />
				</svg>
				Sign in with Google
			</a>
		{/if}
		{#if o.dev}
			<!-- Local only: a plain GET form, so the browser follows the redirect and keeps the cookie. -->
			<form method="GET" action={brain.devSignIn}>
				<input
					name="email"
					type="email"
					aria-label="Email"
					placeholder="Email"
					autocapitalize="none"
					autocomplete="email"
					enterkeyhint="go"
					required
				/>
				<label><input name="admin" type="checkbox" value="true" /> Admin</label>
				<button type="submit">Dev</button>
			</form>
		{/if}
		{#if !o.google && !o.dev}
			<p role="alert">No way to sign in is configured.</p>
		{/if}
	{:catch e}
		<p role="alert">{e.message}</p>
	{/await}
</div>

<style>
	.signin {
		--black: #14090f;
		--cream: #fff8ee;
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	.go {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 14px;
		height: 66px;
		box-sizing: border-box;
		border: 4px solid var(--black);
		border-radius: 18px;
		background: var(--cream);
		color: var(--black);
		font: 800 19px/1 var(--font-body);
		text-decoration: none;
		white-space: nowrap;
		box-shadow:
			0 7px 0 var(--black),
			0 22px 40px #0008;
		transition:
			transform 0.12s,
			box-shadow 0.12s;
	}
	.go svg {
		width: 26px;
		height: 26px;
	}
	a.go:hover {
		transform: translateY(-3px);
		box-shadow:
			0 10px 0 var(--black),
			0 26px 44px #0009;
	}
	a.go:active {
		transform: translateY(6px);
		box-shadow: 0 1px 0 var(--black);
	}
	.go:focus-visible,
	form :focus-visible {
		outline: 4px solid #ffd24a;
		outline-offset: 3px;
	}
	.wait {
		opacity: 0.55;
	}
	form {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px;
		border-radius: 14px;
		background: var(--black);
		color: var(--cream);
		font: 700 14px/1 var(--font-body);
	}
	input[type='email'] {
		flex: 1;
		min-width: 0;
		height: 42px;
		box-sizing: border-box;
		padding: 0 12px;
		border: 0;
		border-radius: 8px;
		background: var(--cream);
		color: var(--black);
		font: 600 16px/1 var(--font-body);
	}
	label {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	button {
		height: 42px;
		padding: 0 14px;
		border: 0;
		border-radius: 8px;
		background: #ffd24a;
		color: var(--black);
		font: 800 14px/1 var(--font-body);
	}
	p {
		margin: 0;
		padding: 14px 16px;
		border-radius: 14px;
		background: var(--black);
		color: var(--cream);
		font-weight: 700;
		text-align: center;
	}
	@media (orientation: landscape) and (max-height: 500px) {
		.go {
			height: 54px;
		}
		.signin {
			gap: 12px;
		}
	}
</style>
