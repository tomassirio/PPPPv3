<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import Splash from '#lib/Splash.svelte';
	import SignIn from '#lib/SignIn.svelte';

	// Signed in: to the game, or first to picking a side, then a mode; after a USOABDNTT game over, to
	// its screen. Signed out: the sign-in page.
	const signedOut = brain.me().then(async (p) => {
		if (!p) return true;
		const run = await brain.run();
		const to = run ? (p.mode ? '/play' : '/mode') : (await brain.endedRun()) ? '/gameover' : '/start';
		await goto(to, { replaceState: true });
		return false;
	});
</script>

{#await signedOut}
	<Splash><p class="muted loading" role="status">Loading…</p></Splash>
{:then out}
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
		color: var(--text-2);
	}
	.loading {
		font-size: 0.9rem;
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
