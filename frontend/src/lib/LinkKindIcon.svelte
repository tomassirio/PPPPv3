<script lang="ts">
	// A Cable Club room's pixel icon (game things get pixel icons): Trade two arrows, Single Battle a
	// Poké Ball, Multi Battle two, Record Corner a record. size: its width in px (4:3).
	let { kind, size = 32 }: { kind: string; size?: number } = $props();
</script>

{#snippet ball(x: number, y: number, big: boolean)}
	<g transform="translate({x} {y})">
		{#if big}
			<path fill="#1b1b1f" d="M4 0h4v1h2v1h1v2h1v4h-1v2h-1v1H8v1H4v-1H2v-1H1V8H0V4h1V2h1V1h2z" />
			<path fill="#e04a3a" d="M4 1h4v1H4zM2 2h8v2H2zM1 4h3v1H1zM8 4h3v1H8z" />
			<path fill="#f4f1e8" d="M1 7h3v1H1zM8 7h3v1H8zM2 8h8v2H2zM4 10h4v1H4zM5 5h2v2H5z" />
		{:else}
			<path fill="#1b1b1f" d="M2 0h4v1h1v1h1v4H7v1H6v1H2V7H1V6H0V2h1V1h1z" />
			<path fill="#e04a3a" d="M2 1h4v1h1v1H1V2h1z" />
			<path fill="#f4f1e8" d="M1 5h6v1H6v1H2V6H1zM3 3h2v1H3z" />
		{/if}
	</g>
{/snippet}

<!-- Pixel icons for the counter's rooms (game things get pixel icons, the app's own line icons). -->
	<svg class="kind" style:width="{size}px" style:height="{size * 0.75}px" viewBox="0 0 16 12" shape-rendering="crispEdges" aria-hidden="true">
		{#if kind === 'trade'}
			<path fill="var(--accent-tint)" d="M3 2h7v2H3zM10 0h1v6h-1zM11 1h1v4h-1zM12 2h1v2h-1z" />
			<path fill="currentColor" d="M6 7h7v2H6zM5 5h1v6H5zM4 6h1v4H4zM3 7h1v2H3z" />
		{:else if kind === 'battle'}
			{@render ball(2, 0, true)}
		{:else if kind === 'multi'}
			{@render ball(1, 4, false)}{@render ball(7, 0, false)}
		{:else}
			<path fill="#55555f" d="M6 0h4v1h2v1h1v2h1v4h-1v2h-1v1h-2v1H6v-1H4v-1H3V8H2V4h1V2h1V1h2z" />
			<path fill="#33333b" d="M6 2h4v1h1v1h1v4h-1v1h-1v1H6V9H5V8H4V4h1V3h1z" />
			<path fill="#9a9aa6" d="M5 2h2v1H5zM4 3h1v2H4z" />
			<path fill="var(--accent)" d="M6 4h4v4H6z" />
			<path fill="#1b1b1f" d="M7 5h2v2H7z" />
		{/if}
	</svg>

<style>
	.kind {
		flex: none;
		align-self: center;
		image-rendering: pixelated;
	}
</style>
