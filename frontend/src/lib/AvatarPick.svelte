<script lang="ts">
	// Your picture (in EditYou, whose styles these tiles wear): your Google photo, if you have one, or any
	// Pokémon, by region. Everyone sees it wherever your picture shows.
	import * as brain from './api.ts';

	let { pib, onchange, onerror }: { pib: brain.Pib; onchange: (p: brain.Pib) => void; onerror: (message: string) => void } = $props();

	const regions = [
		{ name: 'Kanto', from: 1, to: 151 },
		{ name: 'Johto', from: 152, to: 251 },
		{ name: 'Hoenn', from: 252, to: 386 }
	];
	const worn = $derived(Number(/\/avatars\/(\d+)\.png$/.exec(pib.picture ?? '')?.[1] ?? 0));
	// Opens at the one you wear.
	// svelte-ignore state_referenced_locally
	let region = $state(regions.find((r) => worn >= r.from && worn <= r.to) ?? regions[2]);

	async function pick(avatar: string) {
		try {
			onchange(await brain.setAvatar(avatar));
		} catch (e) {
			onerror((e as Error).message);
		}
	}
	/** The one you wear, in view when its region opens (the tiles scroll, not the page). */
	const show = (el: HTMLElement) => {
		if (el.getAttribute('aria-checked') === 'true' && el.parentElement) el.parentElement.scrollTop = el.offsetTop - 100;
	};
</script>

<div class="groups" role="tablist" aria-label="Region">
	{#each regions as r (r.name)}<button type="button" role="tab" aria-selected={region.name === r.name} onclick={() => (region = r)}>{r.name}</button>{/each}
</div>
{#key region.name}
	<div class="tiles" role="radiogroup" aria-label="Your picture">
		{#if pib.photo}
			<button type="button" role="radio" aria-checked={pib.picture === pib.photo} aria-label="Your photo" onclick={() => pick('')}><img class="photo" src={pib.photo} alt="" referrerpolicy="no-referrer" /></button>
		{/if}
		{#each { length: region.to - region.from + 1 } as _, i (i)}
			{@const n = region.from + i}
			<button type="button" role="radio" aria-checked={worn === n} aria-label="Pokémon {n}" onclick={() => worn !== n && pick(`mon:${n}`)} {@attach (el) => show(el)}
				><img src={brain.avatarURL(n)} alt="" width="64" height="64" loading="lazy" /></button
			>
		{/each}
	</div>
{/key}

<style>
	img {
		display: block;
		width: 64px;
		height: 64px;
		image-rendering: pixelated;
	}
	.photo {
		border-radius: 50%;
		object-fit: cover;
		image-rendering: auto;
	}
</style>
