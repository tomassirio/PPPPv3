<script lang="ts">
	// Mystery Gift: an item or a Pokémon into one Pib's PC, or every Pib's with a run. It lands with
	// their next report, like a claimed reward. Rendered inside .admin (admin.css).
	import * as brain from '#lib/api.ts';
	import type { GiftItem, Person } from '#lib/api.ts';

	let { people, pib = null, names, onnote, onerror }: { people: Person[]; pib?: number | null; names: string[]; onnote: (m: string) => void; onerror: (e: unknown) => void } = $props();

	let items = $state<GiftItem[]>([]);
	brain.giftItems().then(
		(i) => (items = i),
		(e) => onerror(e)
	);

	let picked = $state<number | 'all'>('all');
	const to = $derived(pib ?? picked); // a Pib's page: theirs, fixed
	let kind = $state<'item' | 'pokemon'>('item');
	let item = $state(68); // Rare Candy
	let qty = $state(1);
	let species = $state(25);
	let level = $state(5);
	let busy = $state(false);

	const target = $derived(to === 'all' ? 'every Pib with a run' : `@${people.find((p) => p.pib === to)?.handle ?? to}`);
	const what = $derived(kind === 'item' ? `${qty}× ${items.find((i) => i.item === item)?.name ?? 'item'}` : `${names[species - 1] || `No. ${species}`} Lv ${level}`);

	async function send(e: Event) {
		e.preventDefault();
		busy = true;
		try {
			const dest = to === 'all' ? { all: true as const } : { pib: to };
			const r = await brain.sendMystery(kind === 'item' ? { ...dest, item, qty } : { ...dest, species, level });
			onnote(`Mystery Gift sent: ${what} to ${r.sent} Pib${r.sent === 1 ? '' : 's'}. It lands with their next report.`);
		} catch (err) {
			onerror(err);
		} finally {
			busy = false;
		}
	}
</script>

<form class="gift-form" onsubmit={send}>
	<label>
		To
		<select value={to} onchange={(e) => (picked = e.currentTarget.value === 'all' ? 'all' : Number(e.currentTarget.value))} disabled={pib != null}>
			<option value="all">Everyone with a run</option>
			{#each people as p (p.pib)}<option value={p.pib}>@{p.handle} · {p.name}</option>{/each}
		</select>
	</label>
	<div class="tag-row" role="group" aria-label="Gift kind">
		<button type="button" class="tag-btn" class:on={kind === 'item'} onclick={() => (kind = 'item')}>Item</button>
		<button type="button" class="tag-btn" class:on={kind === 'pokemon'} onclick={() => (kind = 'pokemon')}>Pokémon</button>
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
	<button type="submit" class="btn-primary" disabled={busy}>Send {what} to {target}</button>
</form>

<style>
	.gift-form {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: 0.6rem;
	}
	label {
		display: grid;
		gap: 0.2rem;
		font-size: 0.8rem;
	}
	input[type='number'] {
		width: 5rem;
	}
</style>
