<script lang="ts">
	// A Rookie's mentors (/team and Settings): who they are, and Drop.
	import * as brain from './api.ts';
	import type { Mentee, Side } from './api.ts';
	import { ask } from './confirm.ts';
	import { inkOf } from './tones.svelte.ts';

	let { mentors, side, ondrop }: { mentors: Mentee[]; side?: Side; ondrop: (pib: number) => void } = $props();
	let error = $state('');

	async function drop(m: Mentee) {
		if (!(await ask({ title: `Drop ${m.name} as your mentor?`, body: 'You can pick another mentor afterwards.', ok: 'Drop', danger: true }))) return;
		error = '';
		try {
			await brain.dropMentor(m.pib);
			ondrop(m.pib);
		} catch (e) {
			error = (e as Error).message;
		}
	}
</script>

<section class="win mentors" aria-label="Your mentors">
	<h2>Your mentors</h2>
	{#each mentors as m (m.pib)}
		<div class="row">
			<a href="/trainer/{m.pib}"><b class="ink" data-side={side} style:color={inkOf({ pib: m.pib, side })}>{m.name}</b></a>
			<button type="button" onclick={() => drop(m)}>Drop</button>
		</div>
	{:else}
		<p class="muted">No mentor yet. Experienced players on your side can pick you.</p>
	{/each}
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	<p class="muted small">A mentor sends you gifts for your PC and earns a bonus on your points. It costs you nothing.</p>
</section>

<style>
	h2 {
		margin: 0 0 0.5rem;
		font-size: 1rem;
	}
	p {
		margin: 0;
	}
	.small {
		margin-top: 0.6rem;
		font-size: 0.8rem;
	}
	.row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		padding: 0.35rem 0;
		border-bottom: 1px solid var(--rule);
	}
	.row a {
		text-decoration: none;
	}
	.row button {
		min-height: 36px;
	}
</style>
