<script lang="ts">
	// Going dark (social spec, "Footprints and going dark"): an hour with no footprints, in the game or
	// on the turf map, once a day. Ghosts, chat and points are unaffected. Settings takes it when it exists.
	import { goDark } from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';

	let until = $state<string | null>(null);
	let error = $state('');
	let now = $state(Date.now());
	$effect(() => {
		const t = setInterval(() => (now = Date.now()), 30_000);
		return () => clearInterval(t);
	});
	const end = $derived(until ?? live.hello?.me.dark_until ?? null);
	const dark = $derived(end !== null && Date.parse(end) > now);
	const clock = (iso: string) => new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });

	async function go() {
		error = '';
		try {
			until = (await goDark()).until;
		} catch (e) {
			error = (e as Error).message;
		}
	}
</script>

<section class="dark">
	<h2>Go dark</h2>
	<p class="muted">An hour with no footprints, in the game or on this map. Once a day.</p>
	{#if dark && end}
		<p>You are dark until {clock(end)}.</p>
	{:else}
		<button class="pill" onclick={go}>Go dark for an hour</button>
	{/if}
	{#if error}<p class="down" role="alert">{error}</p>{/if}
</section>

<style>
	.dark {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 0.5rem;
	}
	.dark p,
	.dark h2 {
		margin: 0;
	}
</style>
