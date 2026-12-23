<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import FrontLine from '#lib/FrontLine.svelte';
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

<svelte:head><title>Sign in · PPPPv3</title></svelte:head>

{#await signedOut then out}
	{#if out}
		<FrontLine>
			{#snippet children(crash)}<SignIn onclick={crash} />{/snippet}
		</FrontLine>
	{/if}
{:catch e}
	<FrontLine>
		{#snippet children()}<p class="down" role="alert">{e.message}</p>{/snippet}
	</FrontLine>
{/await}

<style>
	.down {
		margin: 0;
		padding: 16px 18px;
		border-radius: 16px;
		background: #14090f;
		color: #fff8ee;
		font-weight: 700;
		text-align: center;
	}
</style>
