<script lang="ts">
	import { initials } from '#lib/names.ts';

	let { name, picture = '', alt = '' }: { name: string; picture?: string; alt?: string } = $props();
	let broken = $state(false);

	$effect(() => {
		picture;
		broken = false;
	});
</script>

{#if picture && !broken}
	<img class:mon={picture.startsWith('/')} src={picture} {alt} referrerpolicy="no-referrer" loading="lazy" onerror={() => (broken = true)} />
{:else}
	{initials(name)}
{/if}

<style>
	img {
		width: 100%;
		height: 100%;
		object-fit: cover;
		border-radius: inherit;
		display: block;
	}
	/* A Pokémon (not a photo): in front of its trainer's team's scenery. */
	.mon {
		background: var(--face-bg) center / cover;
	}
</style>
