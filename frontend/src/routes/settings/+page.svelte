<script lang="ts">
	// One section per setting, each its own component (alerts and going dark join with their plans).
	import HandleForm from '#lib/HandleForm.svelte';
</script>

<main class="settings">
	<h1>Settings</h1>
	<section class="win"><HandleForm /></section>
</main>

<style>
	.settings {
		max-width: 40rem;
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
	}
</style>
