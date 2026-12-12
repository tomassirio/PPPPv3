<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import type { Mode } from '#lib/api.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { modes, rates } from '#lib/modes.ts';

	// Right after the side pick (canvas ModePickDesk). No run yet: the side comes first.
	brain.run().then((r) => void (r || goto('/start', { replaceState: true })), () => {});

	let picked = $state<Mode>();
	// Phones show one card at a time (CSS scroll snap); at is the one in view, for the dots.
	let track = $state<HTMLElement>();
	let at = $state(0);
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
	<div class="modes" role="radiogroup" aria-label="Play mode" bind:this={track} onscroll={() => track && (at = Math.round(track.scrollLeft / track.clientWidth))}>
		{#each modes as m (m.id)}
			<button class="panel mode" role="radio" aria-checked={picked === m.id} onclick={() => (picked = m.id)}>
				<img src="/modes/{m.id}.webp" alt="" width="1200" height="903" />
				<h2>{m.name}</h2>
				<p class="rate">{rates(m)}</p>
				<p class="muted">{m.text}</p>
			</button>
		{/each}
	</div>
	<div class="dots">
		{#each modes as m, i (m.id)}
			<button aria-label={m.name} aria-current={at === i} onclick={() => track?.children[i].scrollIntoView({ behavior: 'smooth', block: 'nearest', inline: 'center' })}></button>
		{/each}
	</div>
	<button class="primary pill" disabled={!picked} onclick={go}>
		{modes.find((m) => m.id === picked)?.start ?? 'Pick one'}
	</button>
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	<p class="muted small">Later you can step down in Settings (Never Taxi to Experienced to Rookie), never up.</p>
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
		grid-template-columns: repeat(3, minmax(0, 20rem));
		gap: 1rem;
	}
	.mode {
		display: grid;
		align-content: start;
		gap: 0.5rem;
		padding: 1.25rem;
		text-align: left;
		cursor: pointer;
		border: 2px solid transparent;
	}
	/* The mode's picture bleeds to the card's edges (art in static/modes, 1200 px WebP). */
	.mode img {
		width: calc(100% + 2.5rem);
		height: auto;
		aspect-ratio: 4 / 3;
		object-fit: cover;
		margin: -1.25rem -1.25rem 0.25rem;
		border-radius: inherit;
		border-bottom-left-radius: 0;
		border-bottom-right-radius: 0;
	}
	.mode[aria-checked='true'] {
		border-color: var(--accent);
	}
	.rate {
		font-weight: 600;
	}
	.small {
		font-size: 0.85rem;
	}
	.dots {
		display: none;
		gap: 0.5rem;
	}
	.dots button {
		width: 0.6rem;
		height: 0.6rem;
		padding: 0;
		border: 0;
		border-radius: 50%;
		background: var(--muted);
		opacity: 0.4;
		cursor: pointer;
	}
	.dots button[aria-current='true'] {
		background: var(--accent);
		opacity: 1;
	}
	/* Phones: one card at a time, swiped sideways, dots below for where you are. */
	@media (max-width: 900px) {
		main {
			grid-template-columns: minmax(0, 1fr);
			align-content: start;
		}
		.modes {
			justify-self: stretch;
			grid-template-columns: none;
			grid-auto-flow: column;
			grid-auto-columns: 100%;
			overflow-x: auto;
			overscroll-behavior-x: contain;
			scroll-snap-type: x mandatory;
			scrollbar-width: none;
			padding-block: 0.25rem;
		}
		.dots {
			display: flex;
		}
		.mode {
			scroll-snap-align: center;
		}
		.mode img {
			aspect-ratio: 16 / 10;
		}
	}
</style>
