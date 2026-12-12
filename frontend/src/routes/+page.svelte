<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import Splash from '#lib/Splash.svelte';
	import SignIn from '#lib/SignIn.svelte';

	// Signed in: to the game, or first to picking a side, then a mode. Signed out: the sign-in page.
	const signedOut = brain.me().then(async (p) => {
		if (!p) return true;
		await goto(!(await brain.run()) ? '/start' : p.mode ? '/play' : '/mode', { replaceState: true });
		return false;
	});
</script>

{#await signedOut then out}
	{#if out}
		<Splash>
			<p class="lead">Your own Game Boy Advance: Ruby, Sapphire or Emerald, for Team Magma or Team Aqua.</p>
			<SignIn />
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
	.small {
		font-size: 0.85rem;
	}
	@media (max-width: 900px) {
		.lead {
			font-size: 1rem;
		}
	}
</style>
