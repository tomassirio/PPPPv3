<script lang="ts">
	// Player History ("help one player"): a Pib's events across every topic and the archive, newest
	// first, and their rows as of a time. The Control Center's History tab and a Pib's page (Recent,
	// Link cable: topic fixed) share it. Rendered inside .admin (admin.css).
	import { untrack } from 'svelte';
	import * as brain from '#lib/api.ts';
	import type { HistoryEvent } from '#lib/api.ts';

	let { pib, topic: fixed = '', onerror }: { pib: number | null; topic?: string; onerror: (e: unknown) => void } = $props();

	let topic = $state('');
	let kind = $state('');
	let from = $state('');
	let to = $state('');
	let at = $state('');
	let busy = $state(false);
	let history = $state<HistoryEvent[] | null>(null);
	let topics = $state<string[]>([]);
	let stateAt = $state<{ at: string; tables: Record<string, Record<string, unknown>[]> } | null>(null);
	const iso = (local: string) => (local ? new Date(local).toISOString() : undefined); // a datetime-local, in the admin's zone
	const kinds = $derived([...new Set((history ?? []).map((e) => e.kind))].sort());

	async function load() {
		if (pib == null) return;
		busy = true;
		try {
			const r = await brain.pibEvents(pib, { topic: fixed || topic, kind, from: iso(from), to: iso(to) });
			history = r.events.reverse(); // newest first
			topics = r.topics;
		} catch (e) {
			onerror(e);
		} finally {
			busy = false;
		}
	}

	async function loadState(e?: HistoryEvent) {
		if (pib == null) return;
		busy = true;
		try {
			stateAt = e ? await brain.pibState(pib, e.at, e.id) : await brain.pibState(pib, iso(at));
		} catch (e) {
			onerror(e);
		} finally {
			busy = false;
		}
	}

	// A new Pib: their events at once, the old rows gone.
	$effect(() => {
		void pib;
		untrack(() => {
			history = stateAt = null;
			load();
		});
	});
</script>

<section class="panel-card">
	<div class="card-head">
		<div>
			<h2>{fixed === 'ev:link' ? 'Link cable' : 'Player History'}</h2>
			<p class="hint">
				{fixed === 'ev:link' ? 'Cable Club sessions, trades, battles and invasions, newest first.' : 'Everything one Pib did and had done to them, across every topic and the archive, newest first.'}
			</p>
		</div>
		{#if history}<span class="count-pill">{history.length} events</span>{/if}
	</div>
	<form class="history-filters" onsubmit={(e) => (e.preventDefault(), load())}>
		{#if !fixed}
			<label>
				Topic
				<select bind:value={topic}>
					<option value="">All topics</option>
					{#each topics.length ? topics : ['ev:game', 'ev:world', 'ev:player', 'ev:delivery', 'ev:link', 'ev:social', 'ev:admin'] as t (t)}
						<option value={t}>{t}</option>
					{/each}
				</select>
			</label>
		{/if}
		<label>
			Kind
			<input list="history-kinds" placeholder="any (comma for several)" bind:value={kind} />
			<datalist id="history-kinds">
				{#each kinds as k (k)}<option value={k}></option>{/each}
			</datalist>
		</label>
		<label>From <input type="datetime-local" bind:value={from} /></label>
		<label>To <input type="datetime-local" bind:value={to} /></label>
		<button type="submit" class="btn-ok" disabled={busy || pib == null}>Show events</button>
	</form>
	{#if pib == null}
		<p class="empty">Pick a Pib to see their events.</p>
	{:else if history === null}
		<p class="empty">Loading…</p>
	{:else if history.length === 0}
		<p class="empty">No events match.</p>
	{:else}
		<ul class="list history">
			{#each history as e (e.topic + e.id)}
				<li class="row">
					<div class="row-main">
						<time class="muted" datetime={e.at}>{new Date(e.at).toLocaleString()}</time>
						<span class="topic-tag" data-topic={e.topic}>{e.topic.replace('ev:', '')}</span>
						<strong>{e.kind}</strong>
						<span class="summary">{e.summary}</span>
					</div>
					<div class="row-actions">
						<button type="button" title="Their rows just after this event" onclick={() => loadState(e)}>State here</button>
						{#if e.data !== undefined}
							<details>
								<summary>Data</summary>
								<pre>{JSON.stringify(e.data, null, 2)}</pre>
							</details>
						{/if}
					</div>
				</li>
			{/each}
		</ul>
	{/if}
</section>

{#if !fixed}
	<section class="panel-card">
		<div class="card-head">
			<div>
				<h2>State at a Time</h2>
				<p class="hint">Their rows in every table as a replay of the events up to then rebuilds them. Nothing live changes.</p>
			</div>
			<form class="history-filters" onsubmit={(ev) => (ev.preventDefault(), loadState())}>
				<input type="datetime-local" step="1" aria-label="State at" bind:value={at} />
				<button type="submit" class="btn-ok" disabled={busy || pib == null}>{at ? 'Rebuild' : 'Rebuild now'}</button>
			</form>
		</div>
		{#if stateAt}
			<p class="hint">As of {new Date(stateAt.at).toLocaleString()}</p>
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
			<p class="empty">Pick a time, or "State here" on an event.</p>
		{/if}
	</section>
{/if}
