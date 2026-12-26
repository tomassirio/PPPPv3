<script lang="ts">
	// What one more catch, trainer or ghost would do for your side in a zone, a tile each (turf.ts oneMore).
	import type { Side } from '#lib/api.ts';
	import EarnIcon from '#lib/EarnIcon.svelte';
	import type { Act } from '#lib/turf.ts';

	let { acts, side }: { acts: Act[]; side: Side | null } = $props();
	const name = { catch: 'Catch', trainer: 'Trainer', ghost: 'Ghost' };
	const outcome = { takes: 'Takes it', saves: 'Saves it', keeps: 'No change', short: 'No change' };
</script>

<ul class="acts" aria-label="What one more would do for your side">
	{#each acts as a (a.key)}
		<li class:good={a.verdict === 'takes' || a.verdict === 'saves'} data-side={side ?? undefined} title="{a.note}: {a.after}% of the zone's points after it">
			<EarnIcon kind={a.key} size={28} />
			<span>{name[a.key]}</span>
			<b class="num">+{Math.round(a.add * 10) / 10}</b>
			<small>{outcome[a.verdict]}{#if a.swing}<br />+{a.swing}% map{/if}</small>
		</li>
	{/each}
</ul>

<style>
	.acts {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 7px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.acts li {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr);
		align-items: center;
		gap: 0 7px;
		padding: 7px 8px;
		border-radius: 10px;
		border: 1px solid var(--border);
		background: color-mix(in srgb, var(--sunk) 70%, transparent);
		font-size: 0.76rem;
		line-height: 1.25;
		color: var(--text-2);
	}
	.acts li :global(svg) {
		grid-row: 1 / 3;
	}
	.acts b {
		font-size: 1.05rem;
		color: var(--text);
	}
	.acts small {
		grid-column: 1 / -1;
		margin-top: 4px;
		text-align: center;
		font-size: 0.74rem;
		color: var(--muted);
	}
	.acts .good {
		border-color: var(--accent);
		background: color-mix(in srgb, var(--accent) 16%, var(--sunk));
	}
	.good small {
		color: var(--accent-tint);
		font-weight: 700;
	}
	:global(.paper) .acts li {
		border: 0;
		border-radius: 0;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
	}
	:global(.paper) .acts :is(b, small) {
		color: inherit;
	}
	:global(.paper) .acts .good {
		background: var(--accent);
		color: var(--black);
	}
</style>
