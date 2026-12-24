<script lang="ts">
	// What happened to a Pib, newest first, in plain words. Technical: the time range, the play-clock
	// reports, an event's data, and their database rows rebuilt from the events.
	import * as brain from '#lib/api.ts';
	import type { HistoryEvent, HistoryFilter } from '#lib/api.ts';
	import FitList from '#lib/admin/FitList.svelte';
	import Sheet from '#lib/admin/Sheet.svelte';
	import Text from '#lib/admin/Text.svelte';

	let { pib, onerror }: { pib: number; onerror: (e: unknown) => void } = $props();

	const kinds: { id: NonNullable<HistoryFilter['category']>; label: string }[] = [
		{ id: '', label: 'Everything' },
		{ id: 'milestones', label: 'Game' },
		{ id: 'admin', label: 'Admins' },
		{ id: 'delivery', label: 'Gifts' },
		{ id: 'link', label: 'Link and invasions' },
		{ id: 'social', label: 'Chat and notes' }
	];
	let category = $state<NonNullable<HistoryFilter['category']>>('');
	let clock = $state(false);
	let from = $state('');
	let to = $state('');

	let events = $state<HistoryEvent[]>([]);
	let total = $state(0);
	let page = $state(1);
	let size = 0;
	let loaded = $state(false);
	let asked = 0;

	const iso = (local: string) => (local ? new Date(local).toISOString() : undefined);

	async function load(p: number, n = size) {
		size = n;
		page = p;
		const mine = ++asked;
		try {
			const r = await brain.pibEvents(pib, { category, heartbeats: clock, from: iso(from), to: iso(to), page: p, pageSize: n });
			if (mine !== asked) return; // a newer question is out
			events = r.events;
			total = r.total;
			page = r.page;
		} catch (e) {
			onerror(e);
		}
		loaded = true;
	}

	let technical = $state(false);
	let picked = $state<HistoryEvent | null>(null);
	let rows = $state('');
	let busy = $state(false);

	async function rebuild(e?: HistoryEvent) {
		busy = true;
		try {
			const s = await brain.pibState(pib, e?.at ?? iso(to), e?.id);
			rows = JSON.stringify(Object.fromEntries(Object.entries(s.tables).filter(([, r]) => r.length)), null, 2);
			technical = false;
		} catch (err) {
			onerror(err);
		} finally {
			busy = false;
		}
	}
	const title = (e: HistoryEvent) => (e.kind === 'report' ? e.summary : e.kind.replaceAll('_', ' '));
</script>

<div class="pick">
	<select aria-label="Show" bind:value={category} onchange={() => load(1)}>
		{#each kinds as k (k.id)}<option value={k.id}>{k.label}</option>{/each}
	</select>
	<button type="button" onclick={() => (technical = true)}>Technical</button>
</div>
<FitList items={events} {total} bind:page rowH={58} onpage={load} empty={loaded ? 'Nothing happened.' : 'Loading…'}>
	{#snippet row(e)}
		<button type="button" class="admin-row" onclick={() => ((picked = e), (rows = ''))}>
			<span class="grow"><b class="what">{title(e)}</b><small>{new Date(e.at).toLocaleString()}{e.kind !== 'report' && e.summary ? ` · ${e.summary}` : ''}</small></span>
		</button>
	{/snippet}
</FitList>

{#if technical}
	<Sheet title="Technical" onclose={() => (technical = false)}>
		<form class="fields" onsubmit={(e) => (e.preventDefault(), (technical = false), load(1))}>
			<label>From <input type="datetime-local" bind:value={from} /></label>
			<label>To <input type="datetime-local" bind:value={to} /></label>
			<label class="check"><input type="checkbox" bind:checked={clock} /> Every report of the game</label>
			<button type="submit" class="primary">Show these events</button>
			<button type="button" disabled={busy} onclick={() => ((picked = null), rebuild())}>{busy ? 'Rebuilding…' : 'Rebuild their rows then'}</button>
		</form>
	</Sheet>
{/if}
{#if picked && !rows}
	{@const e = picked}
	<Sheet title={title(e)} tall onclose={() => !rows && (picked = null)}>
		<Text text={`${e.topic} ${e.id}\n${e.at}\n\n${e.data === undefined ? 'Too big to show.' : JSON.stringify(e.data, null, 2)}`} />
		<button type="button" disabled={busy} onclick={() => rebuild(e)}>{busy ? 'Rebuilding…' : 'Their rows after this'}</button>
	</Sheet>
{/if}
{#if rows}
	<Sheet title="Database rows" tall onclose={() => ((rows = ''), (picked = null))}>
		<Text text={rows} />
	</Sheet>
{/if}

<style>
	.pick {
		display: flex;
		gap: 8px;
	}
	.pick select {
		flex: 1;
		min-width: 0;
	}
	.what::first-letter {
		text-transform: uppercase;
	}
	.check {
		display: flex;
		align-items: center;
		gap: 8px;
		min-height: 44px;
	}
</style>
