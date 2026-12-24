<script lang="ts">
	// A Pib's saved moments, newest first, to go back to. Rendered inside a tall Sheet.
	import { onMount } from 'svelte';
	import * as brain from '#lib/api.ts';
	import type { Snapshot } from '#lib/api.ts';
	import { ask } from '#lib/confirm.ts';
	import FitList from '#lib/admin/FitList.svelte';

	let { pib, who, ondone, onerror }: { pib: number; who: string; ondone: (m: string) => void; onerror: (e: unknown) => void } = $props();

	let saves = $state<Snapshot[] | null>(null);
	onMount(() => {
		brain.snapshots(pib).then(
			(s) => (saves = s),
			(e) => ((saves = []), onerror(e))
		);
	});
	const why: Record<string, string> = {
		auto: 'While playing',
		manual: 'Saved by an admin',
		park: 'When they left',
		close: 'When it was stopped',
		'pre-restore': 'Before going back',
		'pre-link': 'Before a link',
		restored: 'Went back to it'
	};

	async function back(s: Snapshot) {
		const when = new Date(s.time).toLocaleString();
		if (!(await ask({ title: `Take ${who} back to ${when}?`, body: 'Their game now is saved first, if it is running.', ok: 'Go back', danger: true }))) return;
		try {
			await brain.restoreSnapshot(pib, s.stamp);
			ondone(`${who} is back at ${when}.`);
		} catch (e) {
			onerror(e);
		}
	}
</script>

{#if saves === null}
	<p class="muted">Loading…</p>
{:else}
	<FitList items={saves} rowH={58} empty="No saves yet.">
		{#snippet row(s)}
			<div class="admin-row">
				<span class="grow"><b>{new Date(s.time).toLocaleString()}</b><small>{why[s.reason ?? ''] ?? s.reason ?? ''}</small></span>
				{#if s === saves?.[0]}<span class="tag ok">Latest</span>{/if}
				<button type="button" onclick={() => back(s)}>Go back</button>
			</div>
		{/snippet}
	</FitList>
{/if}
