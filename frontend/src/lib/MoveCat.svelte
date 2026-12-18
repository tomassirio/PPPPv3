<script lang="ts">
	// Gen 3 move category icon: physical (Normal..Steel), special (Fire..Dark), status (power 0).
	import type { MoveCategory } from '#lib/api.ts';

	let { category }: { category: MoveCategory | undefined } = $props();
</script>

{#if category === 'physical'}
	<span class="cat phys" title="Physical (Attack / Defense)" aria-label="Physical">
		<svg viewBox="0 0 16 16" width="13" height="13" aria-hidden="true">
			<path fill="currentColor" d="M8 1l1.7 3.6L13.5 3l-1.6 3.7L15 8l-3.1 1.3 1.6 3.7-3.8-1.6L8 15l-1.7-3.6L2.5 13l1.6-3.7L1 8l3.1-1.3L2.5 3l3.8 1.6z" />
		</svg>
	</span>
{:else if category === 'special'}
	<span class="cat spec" title="Special (Sp. Atk / Sp. Def)" aria-label="Special">
		<svg viewBox="0 0 16 16" width="13" height="13" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true">
			<ellipse cx="8" cy="8" rx="6.2" ry="4.2" />
			<ellipse cx="8" cy="8" rx="3.2" ry="2.1" />
			<circle cx="8" cy="8" r="1" fill="currentColor" stroke="none" />
		</svg>
	</span>
{:else if category === 'status'}
	<span class="cat stat" title="Status move" aria-label="Status">
		<svg viewBox="0 0 16 16" width="13" height="13" aria-hidden="true">
			<circle cx="8" cy="8" r="6" fill="none" stroke="currentColor" stroke-width="1.6" />
			<path fill="currentColor" d="M8 2a6 6 0 0 1 0 12 3 3 0 0 1 0-6 3 3 0 0 0 0-6z" />
		</svg>
	</span>
{/if}

<style>
	.cat {
		display: inline-grid;
		place-items: center;
		width: 18px;
		height: 16px;
		border-radius: 4px;
		flex-shrink: 0;
	}
	.phys {
		color: #fff;
		background: #d9532f;
	}
	.spec {
		color: #fff;
		background: #4b70d6;
	}
	.stat {
		color: #fff;
		background: #767d8a;
	}
</style>
