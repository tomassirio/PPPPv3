<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import type { Mode } from '#lib/api.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { modes } from '#lib/modes.ts';
	import { championLine } from '#lib/nuzlocke.ts';

	// Right after the side pick (canvas ModePickDesk), and after a Never Taxi game over's Start over. No
	// run yet: the side comes first (or the Game over screen, after one).
	let run = $state<brain.Run | null>(null);
	brain.run().then(
		async (r) => void ((run = r) || goto((await brain.endedRun()) ? '/gameover' : '/start', { replaceState: true })),
		() => {}
	);

	let picked = $state<Mode>();
	// Phones show one card at a time (CSS scroll snap); at is the one in view, for the dots.
	let track = $state<HTMLElement>();
	let at = $state(0);
	let error = $state('');
	// lo and hi colour a rate below or above Experienced's ×1.
	const tone = (r: number) => (r < 1 ? 'lo' : r > 1 ? 'hi' : '');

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
	{#if championLine(run)}<p class="champion">{championLine(run)}</p>{/if}
	<div class="modes" role="radiogroup" aria-label="Play mode" bind:this={track} onscroll={() => track && (at = Math.round(track.scrollLeft / track.clientWidth))}>
		{#each modes as m (m.id)}
			<button class="panel mode" role="radio" aria-checked={picked === m.id} onclick={() => (picked = m.id)}>
				<img src="/modes/{m.id}.webp" alt="" width="1200" height="903" />
				{#if picked === m.id}<span class="tick" aria-hidden="true">✓</span>{/if}
				<span class="name">{m.name}</span>
				<span class="tag">{m.tag}</span>
				<span class="stats">
					<span class="stat {tone(m.turf)}"><b>×{m.turf}</b><small>Turf weight</small></span>
					<span class="stat {tone(m.points)}"><b>×{m.points}</b><small>Points</small></span>
				</span>
				<span class="perks">
					{#each m.perks as p (p)}<span>{p}</span>{/each}
				</span>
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
	<aside class="ladder">
		<p>You can step down later in Settings, never back up.</p>
		<p class="steps" aria-label="Step-down order: Never Taxi, then Experienced, then Rookie">
			<span>Never Taxi</span><i aria-hidden="true">→</i><span>Experienced</span><i aria-hidden="true">→</i><span>Rookie</span>
		</p>
	</aside>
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
	p {
		margin: 0;
	}
	.modes {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 20rem));
		gap: 1rem;
	}
	.mode {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: stretch;
		justify-content: flex-start;
		gap: 0.6rem;
		padding: 0 0 1.25rem;
		overflow: hidden;
		text-align: left;
		cursor: pointer;
		border: 2px solid transparent;
		transition: border-color 0.15s, transform 0.15s;
	}
	.mode > :not(img) {
		margin-inline: 1.25rem;
	}
	.mode[aria-checked='true'] {
		border-color: var(--accent);
		box-shadow: 0 0 0 4px color-mix(in srgb, var(--accent) 20%, transparent);
	}
	/* The mode's picture, edge to edge (art in static/modes, 1200 px WebP). */
	.mode img {
		width: 100%;
		height: auto;
		aspect-ratio: 4 / 3;
		object-fit: cover;
		margin-bottom: 0.4rem;
	}
	.tick {
		position: absolute;
		top: 0.75rem;
		right: 0;
		display: grid;
		place-items: center;
		width: 2rem;
		height: 2rem;
		border-radius: 50%;
		background: var(--accent);
		color: var(--bg);
		font-weight: 800;
	}
	.name {
		font-size: 1.15rem;
		font-weight: 700;
		line-height: 1.25;
	}
	.tag {
		color: var(--muted);
	}
	.champion {
		color: var(--accent);
		font-weight: 600;
	}
	.stats {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.5rem;
	}
	.stat {
		display: grid;
		gap: 0.1rem;
		padding: 0.5rem 0.75rem;
		border-radius: 10px;
		background: var(--sunk);
	}
	.stat b {
		font-size: 1.3rem;
		font-variant-numeric: tabular-nums;
	}
	.stat small {
		color: var(--muted);
		font-size: 0.75rem;
		text-transform: uppercase;
		letter-spacing: 0.06em;
	}
	.stat.lo b {
		color: var(--muted);
	}
	.stat.hi b {
		color: var(--accent);
	}
	.perks {
		display: grid;
		gap: 0.35rem;
		color: var(--text-2);
		font-size: 0.95rem;
	}
	.perks span {
		position: relative;
		padding-left: 1.35rem;
	}
	.perks span::before {
		content: '✓';
		position: absolute;
		left: 0;
		color: var(--accent);
		font-weight: 700;
	}
	.dots {
		display: none;
	}
	/* A 24 px tap target around an 8 px dot; the one in view stretches into a pill. */
	.dots button {
		min-height: 24px;
		width: 24px;
		padding: 0;
		border: 0;
		background: none;
	}
	.dots button::after {
		content: '';
		width: 8px;
		height: 8px;
		border-radius: 4px;
		background: var(--border-strong);
		transition: width 0.2s, background 0.2s;
	}
	.dots button[aria-current='true'] {
		width: 36px;
	}
	.dots button[aria-current='true']::after {
		width: 24px;
		background: var(--accent);
	}
	.dots button:hover:not(:disabled) {
		background: none;
	}
	.ladder {
		display: grid;
		justify-items: center;
		gap: 0.6rem;
		padding: 0.85rem 1.1rem;
		border: 1px dashed var(--border-strong);
		border-radius: 12px;
		color: var(--muted);
		font-size: 0.9rem;
	}
	.steps {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		align-items: center;
		gap: 0.4rem;
	}
	.steps i {
		font-style: normal;
	}
	.steps span {
		padding: 0.2rem 0.65rem;
		border-radius: 999px;
		background: var(--raised);
		color: var(--text-2);
		font-size: 0.8rem;
		font-weight: 600;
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
		.mode {
			scroll-snap-align: center;
		}
		.mode img {
			aspect-ratio: 16 / 10;
		}
		.dots {
			display: flex;
		}
	}
</style>
