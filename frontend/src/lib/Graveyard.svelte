<script lang="ts">
	import { dexSprite, type Grave } from './api.ts';

	// A USOABDNTT run's fainted Pokémon, latest first: nickname, species, level, where and when.
	let { graves, empty = 'Nobody has fainted yet.' }: { graves: Grave[]; empty?: string } = $props();
	const when = (at: string) => new Date(at).toLocaleString(undefined, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
</script>

{#if graves.length === 0}
	<p class="muted none">{empty}</p>
{:else}
	<ol class="graves">
		{#each graves as g (g.key.personality + ':' + g.key.otid)}
			<li>
				<img src={dexSprite(g.species)} alt="" width="40" height="40" />
				<span class="who"><b>{g.nickname}</b><small>{g.speciesName} · Lv {g.level}</small></span>
				<span class="where"><span>{g.area}</span><small>{when(g.at)}</small></span>
			</li>
		{/each}
	</ol>
{/if}

<style>
	.none {
		margin: 0;
	}
	.graves {
		display: grid;
		gap: 0.4rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: grid;
		grid-template-columns: 40px minmax(0, 1fr) minmax(0, 44%);
		align-items: center;
		gap: 0.65rem;
		padding: 0.4rem 0.6rem;
		border-radius: 10px;
		background: var(--sunk);
	}
	img {
		image-rendering: pixelated;
		filter: grayscale(1);
		opacity: 0.75;
	}
	.who,
	.where {
		display: grid;
		gap: 0.1rem;
		min-width: 0;
	}
	.who b {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.where {
		justify-items: end;
		text-align: right;
		color: var(--text-2);
		font-size: 0.9rem;
	}
	small {
		color: var(--muted);
		font-size: 0.8rem;
	}
</style>
