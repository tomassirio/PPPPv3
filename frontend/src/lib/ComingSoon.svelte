<script lang="ts">
	// The launch gate's page: every route shows it while the gate is closed and you are not an admin.
	import FrontLine from '#lib/FrontLine.svelte';
	import SignIn from '#lib/SignIn.svelte';
	import { clock } from '#lib/turf.ts';

	let { launchAt }: { launchAt: string | null } = $props();
	let now = $state(Date.now());

	$effect(() => {
		const t = setInterval(() => (now = Date.now()), 1000);
		return () => clearInterval(t);
	});
	// At zero, ask the gate again (a few seconds late, so a brain clock just behind ours has opened it).
	$effect(() => {
		if (!launchAt) return;
		const t = setTimeout(() => location.reload(), Math.max(0, Date.parse(launchAt) - Date.now()) + 3000);
		return () => clearTimeout(t);
	});
	const left = $derived(launchAt ? clock(launchAt, now) : '');
</script>

<svelte:head><title>Coming soon · PPPPv3</title></svelte:head>

<FrontLine>
	{#snippet children(crash)}
		<div class="soon">
			{#if launchAt}
				<span>Doors open in</span>
				<b aria-live="off">{left === 'now' ? 'Starting…' : left}</b>
			{:else}
				<b>Coming soon</b>
			{/if}
		</div>
		<details>
			<summary>Admin</summary>
			<SignIn onclick={crash} />
		</details>
	{/snippet}
</FrontLine>

<style>
	.soon {
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding: 18px 20px 20px;
		border-radius: 18px;
		background: #14090f;
		color: #fff8ee;
		text-align: center;
		font: 800 14px/1 var(--font-body);
	}
	b {
		font: 400 30px/1 'Dela Gothic One', var(--font-display);
		font-variant-numeric: tabular-nums;
		color: #ffd24a;
	}
	details {
		margin-top: 8px;
		text-align: center;
	}
	summary {
		display: inline-block;
		margin-bottom: 8px;
		padding: 10px 14px;
		border-radius: 10px;
		background: #14090fcc;
		color: #fff8ee;
		font: 700 13px/1 var(--font-body);
		list-style: none;
		cursor: pointer;
	}
	summary::-webkit-details-marker {
		display: none;
	}
</style>
