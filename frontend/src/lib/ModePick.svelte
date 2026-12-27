<script lang="ts">
	// Settings' Mode: the three modes as posters, yours the big cream one. Only a step down is open, and it asks first:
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
				<h3 title={m.name}>{m.subtitle ?? m.short}</h3>
				{#if !run?.clearedAt}<p class="rates"><span><b>×{m.turf}</b>turf</span><span><b>×{m.points}</b>weekly points</span></p>{/if}
				<ul>
					{#each m.features as f (f.title)}
						<li><details name="feature-{m.id}"><summary>{f.title}</summary>{f.text}</details></li>
					{/each}
				</ul>
				{#if mine}<p class="foot now">You play this</p>
				{:else if locked}<p class="foot">Locked: modes only go down</p>
				{:else}<button type="button" onclick={() => pick(m.id)}>Switch</button>{/if}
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
		width: fit-content;
		padding: 0.5rem 0.8rem;
		background: var(--black);
		color: #ffd24a;
		font-weight: 700;
	}
	.modes {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		align-items: start;
		gap: 0.9rem;
	}
	article {
		display: flex;
		flex-direction: column;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(1% 0, 99% 5px, 100% calc(100% - 5px), 0 100%);
	}
	article:not(.mine) {
		margin-top: 2.4rem;
	}
	.mine {
		background: var(--cream);
		color: var(--black);
		clip-path: polygon(0 6px, 100% 0, 98.6% 100%, 1% calc(100% - 4px));
	}
	img {
		width: 100%;
		height: auto;
		aspect-ratio: 16 / 11;
		object-fit: cover;
	}
	.locked img {
		filter: grayscale(1) brightness(0.6);
	}
	.text {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 0.9rem;
		padding: 1.1rem 1.4rem 1.6rem;
	}
	h3 {
		font: 400 clamp(1.35rem, 2vw, 2.1rem) / 1.05 var(--poster);
		letter-spacing: -0.03em;
	}
	.rates {
		display: flex;
		flex-wrap: wrap;
		gap: 0.4rem 1.1rem;
		font-weight: 800;
		font-size: 0.86rem;
	}
	.rates span {
		display: grid;
		gap: 2px;
	}
	.rates b {
		font: 400 clamp(1.35rem, 2.2vw, 2rem) / 1 var(--poster);
		letter-spacing: -0.03em;
		color: #ffd24a;
	}
	.mine .rates b {
		color: #b3260f;
	}
	/* The rules by name; one opens to say what it does. */
	ul {
		display: grid;
		gap: 6px;
		padding: 0;
		list-style: none;
	}
	details {
		padding: 0.5rem 0.9rem;
		background: #33232d;
		color: var(--cream);
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
		font-size: 0.86rem;
		line-height: 1.35;
	}
	.mine details {
		background: var(--black);
	}
	summary {
		font-weight: 800;
		font-size: 0.94rem;
		list-style: none;
		cursor: pointer;
	}
	summary::-webkit-details-marker {
		display: none;
	}
	summary:focus-visible {
		outline-offset: -2px;
	}
	.foot,
	button {
		margin-top: auto;
	}
	.foot {
		font-weight: 700;
	}
	.now {
		width: fit-content;
		padding: 0.6rem 1rem;
		rotate: -3deg;
		background: var(--accent);
		font: 400 1.3rem/1 var(--poster);
	}
	button {
		min-height: 52px;
		border: 0;
		border-radius: 0;
		background: var(--accent);
		color: var(--black);
		font: 400 1.3rem/1 var(--poster);
		clip-path: polygon(9px 0, 100% 0, calc(100% - 9px) 100%, 0 100%);
	}
	button:hover:not(:disabled) {
		background: var(--cream);
	}
	button:focus-visible {
		outline-offset: -4px;
	}
	@media (max-width: 767px) {
		.modes {
			grid-template-columns: minmax(0, 1fr);
		}
		article:not(.mine) {
			margin-top: 0;
		}
		.mine {
			order: -1;
		}
		.locked {
			order: 1;
		}
	}
</style>
