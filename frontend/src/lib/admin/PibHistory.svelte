<script lang="ts">
	// Player Activity & Audit Timeline: readable, paginated events with 30s heartbeats hidden by
	// default, category filter chips, and an Advanced collapsed drawer for event-sourced State Replay.
	import { untrack } from 'svelte';
	import * as brain from '#lib/api.ts';
	import type { HistoryEvent, HistoryFilter } from '#lib/api.ts';
	import Pagination from '#lib/admin/Pagination.svelte';

	let { pib, onerror }: { pib: number | null; onerror: (e: unknown) => void } = $props();

	type Cat = '' | 'milestones' | 'admin' | 'delivery' | 'link' | 'social';
	const categories: { id: Cat; label: string }[] = [
		{ id: '', label: 'All' },
		{ id: 'milestones', label: 'Milestones' },
		{ id: 'admin', label: 'Admin & Mod' },
		{ id: 'delivery', label: 'Gifts & Delivery' },
		{ id: 'link', label: 'Link & PvP' },
		{ id: 'social', label: 'Chat & Social' }
	];

	const catLabel: Record<string, string> = {
		milestones: 'Milestone',
		admin: 'Admin',
		delivery: 'Delivery',
		link: 'Link',
		social: 'Social',
		heartbeat: 'Heartbeat',
		other: 'Other'
	};

	const pageSize = 25;
	let category = $state<Cat>('');
	let includeHeartbeats = $state(false);
	let from = $state('');
	let to = $state('');
	let page = $state(1);

	let busy = $state(false);
	let events = $state<HistoryEvent[] | null>(null);
	let total = $state(0);
	let totalPages = $state(1);

	let at = $state('');
	let stateOpen = $state(false);
	let stateBusy = $state(false);
	let stateAt = $state<{ at: string; tables: Record<string, Record<string, unknown>[]> } | null>(null);

	const iso = (local: string) => (local ? new Date(local).toISOString() : undefined);

	async function load(nextPage = page) {
		if (pib == null) return;
		page = nextPage;
		busy = true;
		try {
			const f: HistoryFilter = {
				category,
				heartbeats: includeHeartbeats,
				from: iso(from),
				to: iso(to),
				page: nextPage,
				pageSize
			};
			const r = await brain.pibEvents(pib, f);
			events = r.events;
			total = r.total;
			page = r.page;
			totalPages = r.totalPages;
		} catch (e) {
			onerror(e);
		} finally {
			busy = false;
		}
	}

	async function loadState(e?: HistoryEvent) {
		if (pib == null) return;
		stateOpen = true;
		stateBusy = true;
		try {
			stateAt = e ? await brain.pibState(pib, e.at, e.id) : await brain.pibState(pib, iso(at));
		} catch (err) {
			onerror(err);
		} finally {
			stateBusy = false;
		}
	}

	function setCategory(c: Cat) {
		category = c;
		load(1);
	}

	function toggleHeartbeats() {
		includeHeartbeats = !includeHeartbeats;
		load(1);
	}

	$effect(() => {
		void pib;
		untrack(() => {
			events = null;
			stateAt = null;
			page = 1;
			load(1);
		});
	});
</script>

<section class="panel-card">
	<div class="card-head">
		<div>
			<h2>Activity &amp; Audit Timeline</h2>
			<p class="hint">Milestones, moderation actions, Mystery Gift deliveries, Link battles/trades, and chat events. Movement &amp; 30-second heartbeats are hidden by default.</p>
		</div>
		{#if events !== null}<span class="count-pill">{total} event{total === 1 ? '' : 's'}</span>{/if}
	</div>

	<div class="activity-controls">
		<div class="tag-row" role="group" aria-label="Filter activity by category">
			{#each categories as c (c.id)}
				<button type="button" class="tag-btn" class:on={category === c.id} onclick={() => setCategory(c.id)}>{c.label}</button>
			{/each}
		</div>

		<label class="toggle-check">
			<input type="checkbox" checked={includeHeartbeats} onchange={toggleHeartbeats} />
			<span>Include movement &amp; heartbeats</span>
		</label>
	</div>

	<form class="history-filters" onsubmit={(e) => (e.preventDefault(), load(1))}>
		<label>From <input type="datetime-local" bind:value={from} /></label>
		<label>To <input type="datetime-local" bind:value={to} /></label>
		<button type="submit" disabled={busy || pib == null}>Apply range</button>
		{#if from || to}
			<button type="button" class="ghost-btn" onclick={() => ((from = ''), (to = ''), load(1))}>Clear</button>
		{/if}
	</form>

	{#if pib == null}
		<p class="empty">Pick a player to inspect their activity.</p>
	{:else if events === null}
		<p class="empty">Loading activity…</p>
	{:else if events.length === 0}
		<p class="empty">No matching activity events.{includeHeartbeats ? '' : ' Try enabling movement & heartbeats or clearing filters.'}</p>
	{:else}
		<ul class="list history">
			{#each events as e (e.topic + e.id)}
				<li class="row">
					<div class="row-main">
						<time class="muted mono" datetime={e.at}>{new Date(e.at).toLocaleString()}</time>
						<span class="cat-tag" data-cat={e.category ?? 'other'}>{catLabel[e.category ?? 'other'] ?? e.topic.replace('ev:', '')}</span>
						{#if e.kind === 'report' && e.summary}
							<strong>{e.summary}</strong>
						{:else}
							<strong class="ev-kind">{e.kind.replaceAll('_', ' ')}</strong>
							{#if e.summary}<span class="summary">{e.summary}</span>{/if}
						{/if}
					</div>
					<div class="row-actions">
						{#if stateOpen}
							<button type="button" class="ghost-btn" title="Replay database rows just after this event" onclick={() => loadState(e)}>Replay here</button>
						{/if}
						{#if e.data !== undefined}
							<details class="payload-box">
								<summary>JSON</summary>
								<pre>{JSON.stringify(e.data, null, 2)}</pre>
							</details>
						{/if}
					</div>
				</li>
			{/each}
		</ul>
		<Pagination {page} {totalPages} {total} {pageSize} onchange={(p) => load(p)} />
	{/if}
</section>

<details class="panel-card advanced-drawer" bind:open={stateOpen}>
	<summary class="advanced-summary">
		<div>
			<strong>Advanced: Replay DB State at a Time</strong>
			<span class="hint">Developer debugger — replays Redis event streams into temporary Postgres tables without changing live data.</span>
		</div>
	</summary>
	<div class="advanced-body">
		<form class="history-filters" onsubmit={(ev) => (ev.preventDefault(), loadState())}>
			<label>
				Timestamp (optional, defaults to now)
				<input type="datetime-local" step="1" aria-label="State at" bind:value={at} />
			</label>
			<button type="submit" class="btn-ok" disabled={stateBusy || pib == null}>{stateBusy ? 'Replaying…' : at ? 'Rebuild at time' : 'Rebuild now'}</button>
		</form>
		{#if stateBusy}
			<p class="empty">Replaying event stream into temporary tables…</p>
		{:else if stateAt}
			<p class="hint">Replayed state as of {new Date(stateAt.at).toLocaleString()}</p>
			<ul class="list">
				{#each Object.entries(stateAt.tables).sort((a, b) => Number(!b[1].length) - Number(!a[1].length) || a[0].localeCompare(b[0])) as [table, rows] (table)}
					<li class="row state-row">
						<details open={rows.length > 0 && rows.length <= 3}>
							<summary><strong>{table}</strong> <span class="muted">{rows.length} row{rows.length === 1 ? '' : 's'}</span></summary>
							{#if rows.length}<pre>{JSON.stringify(rows, null, 2)}</pre>{/if}
						</details>
					</li>
				{/each}
			</ul>
		{:else}
			<p class="empty compact">Pick a timestamp above, or click "Replay state" on any timeline event.</p>
		{/if}
	</div>
</details>
