<script lang="ts">
	// The ball a Pokémon was caught in, drawn by us (no game art): a 12-pixel ball per Gen 3 ball, item
	// ids 1 Master .. 12 Premier. Unknown ids draw nothing.
	let { id, size = 12 }: { id?: number; size?: number } = $props();

	type Look = { name: string; top: string; bottom?: string; marks?: string; mark?: string };
	const looks: Record<number, Look> = {
		1: { name: 'Master Ball', top: '#7b3fb8', mark: '#e86bb0', marks: 'M2 3h2v2H2zM8 3h2v2H8z' },
		2: { name: 'Ultra Ball', top: '#2b2b2b', mark: '#f2c230', marks: 'M3 1h2v4H3zM7 1h2v4H7z' },
		3: { name: 'Great Ball', top: '#3b6fd8', mark: '#e3350d', marks: 'M2 2h3v2H2zM7 2h3v2H7z' },
		4: { name: 'Poké Ball', top: '#e3350d' },
		5: { name: 'Safari Ball', top: '#5f7f34', bottom: '#d9c98a', mark: '#c9b26b', marks: 'M3 2h2v2H3zM7 1h2v2H7z' },
		6: { name: 'Net Ball', top: '#2fa6a8', mark: '#bff3f0', marks: 'M2 3h8v1H2zM4 1h1v5H4zM7 1h1v5H7z' },
		7: { name: 'Dive Ball', top: '#2f6fd0', mark: '#8fd0ff', marks: 'M2 2h2v1H2zM5 3h2v1H5zM8 2h2v1H8z' },
		8: { name: 'Nest Ball', top: '#9ac43c', bottom: '#e0c27a' },
		9: { name: 'Repeat Ball', top: '#e8862a', mark: '#f5d33a', marks: 'M2 2h3v1H2zM2 4h3v1H2zM7 2h3v1H7zM7 4h3v1H7z' },
		10: { name: 'Timer Ball', top: '#f4f4f4', mark: '#e03a2a', marks: 'M1 4h10v1H1zM3 1h1v4H3zM8 1h1v4H8z' },
		11: { name: 'Luxury Ball', top: '#2b2b2b', mark: '#d8b23a', marks: 'M1 4h10v1H1zM5 1h2v1H5z' },
		12: { name: 'Premier Ball', top: '#f4f4f4', mark: '#e3350d', marks: 'M1 5h10v1H1z' }
	};
	const look = $derived(id ? looks[id] : undefined);
	const clip = $props.id();
</script>

{#if look}
	<svg class="ball" width={size} height={size} viewBox="0 0 12 12" shape-rendering="crispEdges" role="img" aria-label={look.name}>
		<title>{look.name}</title>
		<clipPath id="b{clip}"><circle cx="6" cy="6" r="5.5" /></clipPath>
		<g clip-path="url(#b{clip})">
			<rect width="12" height="6" fill={look.top} />
			<rect y="6" width="12" height="6" fill={look.bottom ?? '#f4f4f4'} />
			{#if look.marks}<path d={look.marks} fill={look.mark} />{/if}
			<rect y="5.5" width="12" height="1" fill="#1d1f1c" />
		</g>
		<circle cx="6" cy="6" r="5.5" fill="none" stroke="#1d1f1c" stroke-width="1" shape-rendering="geometricPrecision" />
		<circle cx="6" cy="6" r="1.6" fill="#f4f4f4" stroke="#1d1f1c" stroke-width="0.8" shape-rendering="geometricPrecision" />
	</svg>
{/if}

<style>
	.ball {
		flex: none;
		vertical-align: -1px;
	}
</style>
