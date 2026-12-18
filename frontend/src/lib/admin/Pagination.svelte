<script lang="ts">
	let {
		page,
		totalPages,
		total,
		pageSize,
		onchange
	}: {
		page: number;
		totalPages: number;
		total: number;
		pageSize: number;
		onchange: (next: number) => void;
	} = $props();

	const start = $derived(total === 0 ? 0 : (page - 1) * pageSize + 1);
	const end = $derived(Math.min(total, page * pageSize));

	const pages = $derived.by(() => {
		const out: (number | '…')[] = [];
		if (totalPages <= 7) {
			for (let i = 1; i <= totalPages; i++) out.push(i);
			return out;
		}
		out.push(1);
		if (page > 3) out.push('…');
		for (let i = Math.max(2, page - 1); i <= Math.min(totalPages - 1, page + 1); i++) out.push(i);
		if (page < totalPages - 2) out.push('…');
		out.push(totalPages);
		return out;
	});
</script>

{#if total > 0}
	<nav class="pager" aria-label="Pagination">
		<span class="pager-meta">Showing {start}–{end} of {total}</span>
		{#if totalPages > 1}
			<div class="pager-btns">
				<button type="button" class="pager-btn" disabled={page <= 1} onclick={() => onchange(page - 1)}>Prev</button>
				{#each pages as p, i (p === '…' ? `e-${i}` : p)}
					{#if p === '…'}
						<span class="pager-gap" aria-hidden="true">…</span>
					{:else}
						<button type="button" class="pager-btn" class:on={p === page} aria-current={p === page ? 'page' : undefined} onclick={() => onchange(p)}>{p}</button>
					{/if}
				{/each}
				<button type="button" class="pager-btn" disabled={page >= totalPages} onclick={() => onchange(page + 1)}>Next</button>
			</div>
		{/if}
	</nav>
{/if}
