<script lang="ts">
	import { dexSprite, type Grave } from './api.ts';

	// A USOABDNTT run's fainted Pokémon as Mt Pyre gravestones, latest first: nickname, species, level, where and when.
	let { graves, empty = 'Nobody has fainted yet.', markFirst = false }: { graves: Grave[]; empty?: string; markFirst?: boolean } = $props();
	const when = (at: string) => new Date(at).toLocaleDateString(undefined, { day: 'numeric', month: 'short' });
</script>

{#if graves.length === 0}
	<p class="muted none">{empty}</p>
{:else}
	<ol class="yard" aria-label="Graveyard, {graves.length} fallen">
		{#each graves as g, i (g.key.personality + ':' + g.key.otid)}
			<li class:final={markFirst && i === 0}>
				<div class="stone">
					{#if markFirst && i === 0}<span class="final-tag">Final fall</span>{/if}
					<img src={dexSprite(g.species)} alt="" width="48" height="48" loading="lazy" />
					<b>{g.nickname}</b>
					<small class="sp">{g.speciesName} · Lv {g.level}</small>
					<small class="at">{g.area} · {when(g.at)}</small>
				</div>
			</li>
		{/each}
	</ol>
{/if}

<style>
	.none {
		margin: 0;
	}
	.yard {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(7.6rem, 1fr));
		align-items: end;
		gap: 12px 10px;
		margin: 0;
		padding: 14px 12px 10px;
		list-style: none;
		background: linear-gradient(#14090f 0 0) bottom / 100% 14px no-repeat, #2b2440;
	}
	li {
		display: flex;
		align-items: flex-end;
		padding-bottom: 4px;
	}
	li:nth-child(3n + 2) {
		padding-bottom: 10px;
	}
	.stone {
		position: relative;
		width: 100%;
		box-sizing: border-box;
		display: grid;
		justify-items: center;
		gap: 2px;
		padding: 10px 7px 10px;
		border: 3px solid #14090f;
		border-radius: 3.4rem 3.4rem 0 0;
		background: #a99fc6;
		color: #14090f;
		text-align: center;
	}
	li.final .stone {
		background: var(--cream);
		outline: 2px solid #e05252;
		outline-offset: 2px;
	}
	.final-tag {
		padding: 1px 6px;
		background: #e05252;
		color: var(--cream);
		font-family: var(--font-label);
		font-size: 0.6rem;
		font-weight: 700;
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}
	img {
		display: block;
		image-rendering: pixelated;
		filter: grayscale(1) contrast(1.06);
	}
	b {
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font: 400 0.88rem/1.15 var(--poster);
		color: #14090f;
	}
	.sp {
		font-size: 0.7rem;
		font-weight: 700;
		color: #2b2440;
	}
	.at {
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.66rem;
		color: #3a3154;
	}
</style>
