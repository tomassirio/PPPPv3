<script lang="ts">
	// Dev tools: the war bar at any share, the daily reports and the tier-ups, on the admin's screen only.
	import * as brain from '#lib/api.ts';
	import type { Report as ReportData, Side } from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';
	import { scenarios } from '#lib/reportScenarios.ts';
	import { ladder, type Grade } from '#lib/tiers.ts';
	import Report from '#lib/Report.svelte';
	import TierUp from '#lib/TierUp.svelte';
	import FitList from '#lib/admin/FitList.svelte';

	let { act }: { act: (done: string, fn: () => Promise<unknown>) => void } = $props();

	let report = $state<ReportData | null>(null);
	let tier = $state<{ from: Grade; to: Grade; score: number } | null>(null);
	let side = $state<Side>('magma');
	let war = $state(50);
	const steps = ladder.slice(1).map((t, i) => ({ from: ladder[i].grade, to: t.grade, score: t.at + 4 }));
</script>

<div class="line">
	<label>Magma % <input type="number" min="0" max="100" bind:value={war} /></label>
	<button type="button" onclick={() => (live.warPreview = Math.min(100, Math.max(0, war || 0)))}>Show</button>
	<button type="button" disabled={live.warPreview === null} onclick={() => (live.warPreview = null)}>Clear</button>
</div>
<div class="line">
	<select aria-label="Side" bind:value={side}><option value="magma">Magma</option><option value="aqua">Aqua</option></select>
	<select aria-label="Play a tier-up" value="" onchange={(e) => ((tier = steps[Number(e.currentTarget.value)]), (e.currentTarget.value = ''))}>
		<option value="" disabled>Play a tier-up</option>
		{#each steps as s, i (s.to)}<option value={i}>{s.from} to {s.to}</option>{/each}
	</select>
	<button type="button" onclick={() => act('Your report plays again.', brain.resetReport)}>Unclaim my report</button>
</div>
<FitList items={scenarios} rowH={58} minW={260}>
	{#snippet row(s)}
		<button type="button" class="admin-row" onclick={() => (report = s.report)}><span class="grow"><b>{s.label}</b><small>{s.detail}</small></span></button>
	{/snippet}
</FitList>

{#if tier}<TierUp from={tier.from} to={tier.to} score={tier.score} {side} onclose={() => (tier = null)} />{/if}
{#if report}<Report {report} demo onclose={() => (report = null)} />{/if}

<style>
	.line {
		display: flex;
		gap: 8px;
		align-items: center;
	}
	.line > * {
		flex: 1;
		min-width: 0;
	}
	.line > label {
		flex: none;
		display: flex;
		align-items: center;
		gap: 8px;
		white-space: nowrap;
		font-size: 0.8rem;
	}
	label input {
		width: 4.5rem;
	}
</style>
