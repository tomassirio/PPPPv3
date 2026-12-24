<script lang="ts" generics="T">
	// A list that never scrolls: as many rows as fit its box, then Prev and Next. The box takes the height
	// left to it (flex: 1). rowH: a row's height with its gap; minW: columns at least that wide (0: one);
	// ratio: a row is also that much of its column's width tall (screens). onpage: the brain pages, items
	// is one page of total.
	import type { Snippet } from 'svelte';

	let {
		items,
		row,
		rowH = 56,
		minW = 0,
		ratio = 0,
		empty = 'Nothing here.',
		total,
		page = $bindable(1),
		onpage
	}: {
		items: T[];
		row: Snippet<[T]>;
		rowH?: number;
		minW?: number;
		ratio?: number;
		empty?: string;
		total?: number;
		page?: number;
		onpage?: (page: number, size: number) => void;
	} = $props();

	let w = $state(0);
	let h = $state(0);
	const cols = $derived.by(() => {
		const byWidth = minW ? Math.max(1, Math.floor(w / minW)) : 1;
		return ratio ? Math.max(byWidth, Math.ceil(w / Math.max(60, (h - rowH) / ratio))) : byWidth; // one row fits at least
	});
	const height = $derived(rowH + (w / cols) * ratio);
	const size = $derived(h ? cols * Math.max(1, Math.floor(h / height)) : 0);
	const count = $derived(total ?? items.length);
	const pages = $derived(Math.max(1, Math.ceil(count / (size || 1))));
	const at = $derived(Math.min(page, pages));
	const shown = $derived(onpage ? items.slice(0, size) : items.slice((at - 1) * size, at * size));

	let asked = 0;
	$effect(() => {
		if (!size || !onpage || size === asked) return;
		asked = size;
		onpage(1, size);
	});
	function go(to: number) {
		page = to;
		onpage?.(to, size);
	}
</script>

<div class="fit">
	<div class="box" bind:clientWidth={w} bind:clientHeight={h}>
		{#if count === 0}
			<p class="empty">{empty}</p>
		{:else}
			<ul style:grid-template-columns="repeat({cols}, minmax(0, 1fr))" style:grid-auto-rows="{height}px">
				{#each shown as item, i (i)}<li>{@render row(item)}</li>{/each}
			</ul>
		{/if}
	</div>
	<nav aria-label="Pages" class:off={pages < 2}>
		<button type="button" disabled={at <= 1} onclick={() => go(at - 1)}>Prev</button>
		<span aria-live="polite">{at} of {pages}</span>
		<button type="button" disabled={at >= pages} onclick={() => go(at + 1)}>Next</button>
	</nav>
</div>

<style>
	.fit {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	/* Its height is what is left, never its rows': the count comes from it. */
	.box {
		flex: 1 1 0;
		min-height: 0;
		overflow: hidden;
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
	}
	li {
		min-width: 0;
		box-sizing: border-box;
		padding: 0 3px 6px;
		display: grid;
	}
	.empty {
		margin: 0;
		padding: 1rem 0;
		color: var(--muted);
	}
	/* Its room is kept with one page too: the box above would change size, and the count with it. */
	nav {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 12px;
		font-size: 0.82rem;
		font-variant-numeric: tabular-nums;
	}
	nav.off {
		visibility: hidden;
	}
	/* A phone on its side: beside the rows, there is no height to spare. */
	@media (max-height: 500px) {
		.fit {
			flex-direction: row;
			align-items: flex-end;
		}
		.box {
			align-self: stretch;
		}
		nav.off {
			display: none;
		}
	}
</style>
