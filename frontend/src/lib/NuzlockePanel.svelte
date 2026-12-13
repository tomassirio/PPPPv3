<script lang="ts">
	import { onMount } from 'svelte';
	import * as brain from './api.ts';
	import Graveyard from './Graveyard.svelte';
	import { live } from './live.svelte.ts';
	import { me } from './mode.svelte.ts';
	import { areaLine, nameError } from './nuzlocke.ts';

	// Never Taxi beside the screen: the area you are in (what you may catch there), the required
	// "Name your POKéMON" box while a Pokémon wears its species' name, and (not compact) the Graveyard.
	// The brain pushes the panel on change (live.nuzlocke); this reads the start and the Graveyard.
	let { compact = false }: { compact?: boolean } = $props();

	let view = $state<brain.NuzlockeView | null>(null);
	let named = $state<string[]>([]); // keys typed here, until the brain's next panel
	let name = $state('');
	let error = $state('');
	let busy = $state(false);

	const load = () => brain.nuzlocke().then((v) => (view = v), () => {});
	onMount(load);
	$effect(() => {
		if (live.graves) load(); // somebody fainted: the Graveyard grew
	});

	const keyOf = (u: brain.Unnamed) => `${u.key.personality}:${u.key.otid}`;
	const panel = $derived(
		me.mode !== 'nuzlocke' ? null : (live.nuzlocke ?? (view?.run.active && !view.run.clearedAt ? { status: view.status, unnamed: view.unnamed } : null))
	);
	const unnamed = $derived((panel?.unnamed ?? []).filter((u) => !named.includes(keyOf(u))));
	const mon = $derived(unnamed[0]);
	const line = $derived(panel ? areaLine(panel.status) : '');

	async function give(e: SubmitEvent) {
		e.preventDefault();
		if (!mon) return;
		error = nameError(name, mon.species);
		if (error) return;
		busy = true;
		try {
			await brain.nameMon(mon.key, name.trim());
			named = [...named, keyOf(mon)];
			name = '';
		} catch (err) {
			error = (err as Error).message;
		} finally {
			busy = false;
		}
	}
</script>

{#if panel}
	<section class="nuz" class:compact aria-label="Never Taxi">
		{#if line}
			<p class="area" data-kind={panel.status.kind}>
				<span class="place">{panel.status.area}</span>
				<b>{line}</b>
			</p>
		{/if}
		{#if mon}
			<form class="name" onsubmit={give}>
				<label for="nuz-name">
					<b>Name your POKéMON</b>
					<span>{mon.species} · Lv {mon.level}{unnamed.length > 1 ? ` · 1 of ${unnamed.length}` : ''}</span>
				</label>
				<div class="row">
					<input id="nuz-name" bind:value={name} maxlength="10" autocomplete="off" spellcheck="false" placeholder="Up to 10 letters" oninput={() => (error = '')} />
					<button class="primary" disabled={busy}>Name it</button>
				</div>
				{#if error}<p class="err" role="alert">{error}</p>{:else if !compact}<p class="hint">Every Pokémon needs a nickname. It goes into your game.</p>{/if}
			</form>
		{/if}
		{#if !compact && view}
			<details class="grave">
				<summary>Graveyard <span class="num">{view.graves.length}</span></summary>
				<Graveyard graves={view.graves} />
			</details>
		{/if}
	</section>
{/if}

<style>
	.nuz {
		display: grid;
		gap: 0.6rem;
		padding: 0.85rem 1rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
		box-sizing: border-box;
	}
	.compact {
		padding: 0.55rem 0.7rem;
		gap: 0.45rem;
	}
	p {
		margin: 0;
	}
	.area {
		display: grid;
		gap: 0.1rem;
	}
	.place {
		color: var(--muted);
		font-size: 0.75rem;
		text-transform: uppercase;
		letter-spacing: 0.06em;
	}
	.area b {
		font-size: 1rem;
	}
	.area[data-kind='free'] b,
	.area[data-kind='encounter'] b,
	.area[data-kind='shiny'] b,
	.area[data-kind='static'] b {
		color: var(--accent);
	}
	.area[data-kind='used'] b,
	.area[data-kind='dupe'] b {
		color: var(--text-2);
	}
	.name {
		display: grid;
		gap: 0.4rem;
		padding: 0.65rem 0.75rem;
		border-radius: 10px;
		background: var(--accent-soft);
		border: 1px solid var(--accent-shade);
	}
	label {
		display: grid;
		gap: 0.1rem;
	}
	label span {
		color: var(--text-2);
		font-size: 0.9rem;
	}
	.row {
		display: flex;
		gap: 0.4rem;
	}
	input {
		flex: 1;
		min-width: 0;
		font: inherit;
	}
	.hint {
		color: var(--muted);
		font-size: 0.8rem;
	}
	.err {
		color: var(--alert);
		font-size: 0.85rem;
	}
	.grave summary {
		cursor: pointer;
		font-weight: 600;
	}
	.grave summary .num {
		color: var(--muted);
		font-weight: 400;
	}
	.grave[open] summary {
		margin-bottom: 0.5rem;
	}
</style>
