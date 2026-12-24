<script lang="ts">
	// Settings' Mode: the three modes as cards, yours marked. Only a step down is open, and it asks first:
	// the brain never lets a Pib back up (pibs.SetMode).
	import * as brain from './api.ts';
	import { ask } from './confirm.ts';
	import { me } from './mode.svelte.ts';
	import { modes, rank, stepDown } from './modes.ts';
	import { championLine } from './nuzlocke.ts';

	let { pib, run, onerror }: { pib: brain.Pib; run: brain.Run | null; onerror: (message: string) => void } = $props();

	async function pick(to: brain.Mode) {
		onerror('');
		if (pib.mode === to) return;
		if (pib.mode && !(await ask({ ...stepDown(pib.mode, to, !!run?.clearedAt), ok: `Switch to ${modes[rank(to)].name}`, cancel: 'Stay', danger: true }))) return;
		try {
			pib.mode = me.mode = (await brain.setMode(to)).mode;
		} catch (e) {
			onerror((e as Error).message);
		}
	}
</script>

{#if championLine(run)}<p class="champion">{championLine(run)}</p>{/if}
<div class="modes">
	{#each modes.toReversed() as m (m.id)}
		{@const mine = pib.mode === m.id}
		{@const locked = !!pib.mode && rank(m.id) > rank(pib.mode)}
		<article class:mine class:locked aria-label={m.name}>
			<img src="/modes/{m.id}.webp" alt="" width="1200" height="904" />
			<div class="text">
				<h3>{m.name}</h3>
				<p class="muted">{#if m.subtitle}<b>{m.subtitle}.</b> {/if}{m.tag}</p>
				{#if !run?.clearedAt}<p class="rates"><b>×{m.turf}</b> turf <b>×{m.points}</b> weekly points</p>{/if}
				<ul>{#each m.features as f (f.title)}<li><b>{f.title}:</b> {f.text}</li>{/each}</ul>
				{#if mine}<p class="foot now">You play this</p>
				{:else if locked}<p class="foot muted">Locked: modes only go down</p>
				{:else}<button type="button" onclick={() => pick(m.id)}>Switch to {m.short}</button>{/if}
			</div>
		</article>
	{/each}
</div>

<style>
	p,
	h3,
	ul {
		margin: 0;
	}
	.champion {
		color: var(--gold);
	}
	.modes {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 1rem;
	}
	article {
		display: flex;
		flex-direction: column;
		border: 1px solid var(--border);
		border-radius: 14px;
		background: var(--sunk);
		overflow: hidden;
	}
	.mine {
		border-color: var(--accent);
		box-shadow: 0 0 0 1px var(--accent);
	}
	img {
		width: 100%;
		height: auto;
		aspect-ratio: 16 / 9;
		object-fit: cover;
	}
	.locked img {
		filter: grayscale(1) brightness(0.6);
	}
	.text {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		padding: 0.9rem 1rem 1rem;
		font-size: 0.88rem;
		line-height: 1.4;
	}
	h3 {
		font-size: 1.15rem;
	}
	.rates b {
		font-size: 1.05rem;
	}
	.rates b + :global(b),
	.rates b:last-of-type {
		margin-left: 0.6rem;
	}
	ul {
		padding-left: 1.1rem;
		color: var(--text-2);
		font-size: 0.84rem;
	}
	.foot,
	button {
		margin-top: auto;
	}
	.foot {
		padding-top: 0.5rem;
		font-weight: 600;
	}
	.now {
		color: var(--accent-tint);
	}
	@media (max-width: 767px) {
		.modes {
			grid-template-columns: minmax(0, 1fr);
		}
		.mine {
			order: -1;
		}
		.locked {
			order: 1;
		}
	}
</style>
