<script lang="ts">
	import FrontLine from '#lib/FrontLine.svelte';
</script>

<svelte:head><title>Request sent · PPPPv3</title></svelte:head>

<FrontLine>
	{#snippet children()}
		<div class="sent">
			<div role="status">
				<b>Request sent</b>
				<p>An admin has to let you in. After that, sign in again.</p>
			</div>
			<a href="/">Back to sign in</a>
		</div>
	{/snippet}
</FrontLine>

<style>
	.sent {
		padding: 18px 20px 20px;
		border-radius: 18px;
		background: #14090f;
		color: #fff8ee;
		text-align: center;
	}
	b {
		font: 400 24px/1.1 'Dela Gothic One', var(--font-display);
		color: #ffd24a;
	}
	p {
		margin: 10px 0 14px;
		font: 600 15px/1.4 var(--font-body);
	}
	a {
		display: block;
		padding: 14px;
		border-radius: 10px;
		background: #fff8ee;
		color: #14090f;
		font: 800 15px/1 var(--font-body);
		text-decoration: none;
	}
</style>
