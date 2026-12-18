<script lang="ts">
	import * as brain from '#lib/api.ts';
	import type { Snapshot } from '#lib/api.ts';
	import { ask } from '#lib/confirm.ts';
	import Pagination from '#lib/admin/Pagination.svelte';

	let {
		pib,
		who,
		snaps,
		loading = false,
		onrestored,
		onnote,
		onerror
	}: {
		pib: number;
		who: string;
		snaps: Snapshot[] | null;
		loading?: boolean;
		onrestored: () => void;
		onnote: (m: string) => void;
		onerror: (e: unknown) => void;
	} = $props();

	const pageSize = 10;
	let page = $state(1);

	const list = $derived(snaps ?? []);
	const totalPages = $derived(Math.max(1, Math.ceil(list.length / pageSize)));
	const safePage = $derived(Math.min(page, totalPages));
	const visible = $derived(list.slice((safePage - 1) * pageSize, safePage * pageSize));

	const tierLabel: Record<string, string> = {
		recent: 'Recent',
		hourly: 'Hourly',
		daily: 'Daily',
		pinned: 'Pinned'
	};

	const reasonLabel: Record<string, string> = {
		auto: 'Auto (5m active)',
		manual: 'Manual save',
		park: 'Auto-park',
		close: 'Closed',
		'pre-restore': 'Before restore',
		'pre-link': 'Before Link',
		restored: 'Restored'
	};

	async function restore(s: Snapshot) {
		const when = new Date(s.time).toLocaleString();
		if (
			!(await ask({
				title: `Restore ${who}?`,
				body: `Back to ${when}. A pre-restore safety snapshot is written first if their console is running.`,
				ok: 'Restore',
				danger: true
			}))
		) {
			return;
		}
		try {
			await brain.restoreSnapshot(pib, s.stamp);
			onnote(`Restored ${who} to ${when}.`);
			onrestored();
		} catch (e) {
			onerror(e);
		}
	}
</script>

{#if loading || snaps === null}
	<p class="empty compact">Loading snapshots…</p>
{:else if list.length === 0}
	<p class="empty compact">No save snapshots yet.</p>
{:else}
	<ul class="snap-list">
		{#each visible as s, idx (s.stamp)}
			{@const isNewest = safePage === 1 && idx === 0}
			<li class="snap-row">
				<div class="snap-main">
					<time datetime={s.time}>{new Date(s.time).toLocaleString()}</time>
					{#if isNewest}<span class="status-tag ok">boots next</span>{/if}
					{#if s.tier}<span class="snap-tier" data-tier={s.tier}>{tierLabel[s.tier] ?? s.tier}</span>{/if}
					{#if s.reason}<span class="muted snap-reason">{reasonLabel[s.reason] ?? s.reason}</span>{/if}
				</div>
				<div class="row-actions">
					<span class="muted mono">{Math.max(1, Math.round(s.size / 1024))} KB</span>
					<button type="button" onclick={() => restore(s)}>Restore</button>
				</div>
			</li>
		{/each}
	</ul>
	<Pagination page={safePage} {totalPages} total={list.length} {pageSize} onchange={(p) => (page = p)} />
{/if}
