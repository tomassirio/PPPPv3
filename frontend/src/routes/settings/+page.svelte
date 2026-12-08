<script lang="ts">
	// One section per setting. Email alerts: a digest of unread alerts,
	// at most one an hour, to the sign-in address.
	import * as brain from '#lib/api.ts';
	import HandleForm from '#lib/HandleForm.svelte';
	import GoDark from '#lib/GoDark.svelte';

	let pib = $state<brain.Pib | null>(null);
	let error = $state('');
	brain.me().then((p) => (pib = p), (e) => (error = e.message));

	async function toggle(e: Event) {
		const box = e.currentTarget as HTMLInputElement; // currentTarget is null once we await
		const on = box.checked;
		error = '';
		try {
			await brain.setEmailAlerts(on);
			if (pib) pib.emailAlerts = on;
		} catch (err) {
			error = (err as Error).message;
			box.checked = !on;
		}
	}
</script>

<main class="settings">
	<h1>Settings</h1>
	<section class="win"><HandleForm /></section>
	{#if pib}
		<section>
			<h2>Email</h2>
			<label class="check">
				<input type="checkbox" checked={pib.emailAlerts} onchange={toggle} />
				Email me my unread alerts
			</label>
			<p class="muted">To {pib.email}, at most once an hour. Alerts you read within 5 minutes are never mailed.</p>
		</section>
	{/if}
	<section class="win"><GoDark /></section>
	{#if error}<p class="down" role="alert">{error}</p>{/if}
</main>

<style>
	.settings {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
	}
	section {
		max-width: 40rem;
	}
	.check {
		min-height: 44px;
		display: flex;
		align-items: center;
		gap: 10px;
	}
	input[type='checkbox'] {
		width: 20px;
		height: 20px;
		accent-color: var(--accent);
	}
</style>
