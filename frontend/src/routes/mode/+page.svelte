<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import type { Mode } from '#lib/api.ts';
	import { me } from '#lib/mode.svelte.ts';

	// Right after the side pick (canvas ModePickDesk). No run yet: the side comes first.
	brain.run().then((r) => void (r || goto('/start', { replaceState: true })), () => {});

	const modes: { id: Mode; name: string; text: string }[] = [
		{ id: 'rookie', name: 'Rookie', text: 'What now? shows up when you are stuck, and battle advice beside the screen.' },
		{ id: 'normal', name: 'Normal', text: 'Just the game. What now? and advice are in the menu if you want them.' }
	];
	let picked = $state<Mode>();
	let error = $state('');

	async function go() {
		if (!picked) return;
		error = '';
		try {
			me.mode = (await brain.setMode(picked)).mode;
			await goto('/play');
		} catch (e) {
			error = (e as Error).message;
		}
	}
</script>

<main>
	<h1>How do you want to start?</h1>
	<div class="modes" role="radiogroup" aria-label="Play mode">
		{#each modes as m (m.id)}
			<button class="panel mode" role="radio" aria-checked={picked === m.id} onclick={() => (picked = m.id)}>
				<h2>{m.name}</h2>
				<p class="muted">{m.text}</p>
			</button>
		{/each}
	</div>
	<button class="primary pill" disabled={!picked} onclick={go}>
		{picked === 'rookie' ? 'Start as a Rookie' : picked === 'normal' ? 'Start as Normal' : 'Pick one'}
	</button>
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	<p class="muted small">Change any time in Settings</p>
</main>

<style>
	main {
		display: grid;
		justify-items: center;
		align-content: center;
		gap: 1.25rem;
		min-height: 80dvh;
		padding: 1.5rem;
		text-align: center;
	}
	h1,
	h2,
	p {
		margin: 0;
	}
	.modes {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 18rem));
		gap: 1rem;
	}
	.mode {
		display: grid;
		gap: 0.5rem;
		padding: 1.25rem;
		text-align: left;
		cursor: pointer;
		border: 2px solid transparent;
	}
	.mode[aria-checked='true'] {
		border-color: var(--accent);
	}
	.small {
		font-size: 0.85rem;
	}
	@media (max-width: 600px) {
		.modes {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
