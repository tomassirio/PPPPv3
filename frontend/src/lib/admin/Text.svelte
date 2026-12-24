<script lang="ts">
	// A long text (an event's JSON, a replay's rows) by pages: its lines, cut where the box ends.
	import FitList from '#lib/admin/FitList.svelte';

	let { text }: { text: string } = $props();
	let w = $state(0);
	const chars = $derived(Math.max(20, Math.floor((w - 6) / 7.3))); // 12px monospace: 7.2px a letter
	const lines = $derived(w ? text.split('\n').flatMap((l) => l.match(new RegExp(`.{1,${chars}}`, 'gu')) ?? ['']) : []);
</script>

<div class="text" bind:clientWidth={w}>
	<FitList items={lines} rowH={18}>
		{#snippet row(l)}<code>{l}</code>{/snippet}
	</FitList>
</div>

<style>
	.text {
		flex: 1;
		min-height: 0;
		display: flex;
	}
	code {
		height: 18px;
		font: 12px/18px ui-monospace, Menlo, Consolas, monospace;
		white-space: pre;
	}
</style>
