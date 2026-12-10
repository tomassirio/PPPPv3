<script lang="ts">
	// The launch gate's page: every route shows it while the gate is closed and you are not an admin.
	import Splash from '#lib/Splash.svelte';
	import SignIn from '#lib/SignIn.svelte';
	import { countdown } from '#lib/turf.ts';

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
	const left = $derived(launchAt ? countdown(launchAt, now) : '');
</script>

<Splash>
	<p class="lead">Magma vs Aqua: the war for Hoenn.</p>
	<div class="soon">
		<span class="label">Coming soon</span>
		<b class="num" aria-live="off">{launchAt ? (left === 'now' ? 'Starting…' : left) : 'Soon'}</b>
	</div>
	<details>
		<summary>Admin sign in</summary>
		<div class="in"><SignIn /></div>
	</details>
</Splash>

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
	.soon {
		display: flex;
		flex-direction: column;
		gap: 0.35rem;
	}
	.soon b {
		font-family: var(--font-pixel);
		font-size: clamp(1.6rem, 6vw, 2.6rem);
		color: var(--gold);
	}
	summary {
		cursor: pointer;
		font-size: 0.85rem;
		color: var(--muted);
		text-decoration: underline;
		list-style: none;
	}
	summary::-webkit-details-marker {
		display: none;
	}
	.in {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
		margin-top: 0.75rem;
	}
	@media (max-width: 900px) {
		.lead {
			font-size: 1rem;
		}
	}
</style>
