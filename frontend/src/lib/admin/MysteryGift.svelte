<script lang="ts">
	// Mystery Gift: an item or a Pokémon into one Pib's PC, or every Pib's with a run (pib null). It lands
	// with their next report, like a claimed reward. Rendered inside a Sheet.
	import * as brain from '#lib/api.ts';
	import type { GiftItem } from '#lib/api.ts';

	let { pib, who, names, ondone, onerror }: { pib: number | null; who: string; names: string[]; ondone: (m: string) => void; onerror: (e: unknown) => void } = $props();

	let items = $state<GiftItem[]>([]);
	brain.giftItems().then(
		(i) => (items = i),
		(e) => onerror(e)
	);

	let kind = $state<'item' | 'pokemon'>('item');
	let item = $state(68); // Rare Candy
	let qty = $state(1);
	let species = $state(25);
	let level = $state(5);
	let busy = $state(false);

	const what = $derived(kind === 'item' ? `${qty}× ${items.find((i) => i.item === item)?.name ?? 'item'}` : `${names[species - 1] || `No. ${species}`} Lv ${level}`);

	async function send(e: Event) {
		e.preventDefault();
		busy = true;
		try {
			const dest = pib === null ? { all: true as const } : { pib };
			const r = await brain.sendMystery(kind === 'item' ? { ...dest, item, qty } : { ...dest, species, level });
			ondone(`Sent ${what} to ${pib === null ? `${r.sent} Pib${r.sent === 1 ? '' : 's'}` : who}.`);
		} catch (err) {
			onerror(err);
		} finally {
			busy = false;
		}
	}
</script>

<form class="fields" onsubmit={send}>
	<div class="switch" role="group" aria-label="Gift">
		<button type="button" aria-pressed={kind === 'item'} onclick={() => (kind = 'item')}>Item</button>
		<button type="button" aria-pressed={kind === 'pokemon'} onclick={() => (kind = 'pokemon')}>Pokémon</button>
	</div>
	{#if kind === 'item'}
		<label>
			Item
			<select bind:value={item}>
				{#each items as i (i.item)}<option value={i.item}>{i.name}</option>{/each}
			</select>
		</label>
		<label>How many <input type="number" min="1" max="99" bind:value={qty} required /></label>
	{:else}
		<label>
			Pokémon
			<select bind:value={species}>
				{#each { length: 386 }, i (i)}<option value={i + 1}>No. {i + 1} {names[i] ?? ''}</option>{/each}
			</select>
		</label>
		<label>Level <input type="number" min="1" max="100" bind:value={level} required /></label>
	{/if}
	<button type="submit" class="primary" disabled={busy}>Send {what} to {who}</button>
</form>
