<script lang="ts">
	import Splash from '#lib/Splash.svelte';
</script>

<Splash>
	<p class="lead">Your request is in. An admin will let you in; then sign in again.</p>
	<a class="button light pill" href="/">Back</a>
</Splash>

<style>
	.lead {
		margin: 0;
		max-width: 32rem;
		font-size: 1.35rem;
		line-height: 1.45;
		color: var(--text-2);
	}
</style>
