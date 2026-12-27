<script lang="ts">
	// Settings' Handheld: the phone's shell. The big one and every small one are the real thing
	// (Handheld.svelte), upright (the SP) or on its side (the GBA).
	import Handheld from './Handheld.svelte';
	import { SHELLS, resolveShell, type Prefs, type ShellGroup } from './prefs.ts';
	import type { Side } from './api.ts';

	let { prefs, side, onchange }: { prefs: Prefs; side: Side | null; onchange: (next: Prefs) => void } = $props();
	const groups: [ShellGroup, string][] = [['classic', 'Classic'], ['pokemon', 'Pokémon'], ['special', 'Special']];
	// svelte-ignore state_referenced_locally
	let group = $state<ShellGroup>(SHELLS.find((s) => s.id === prefs.shell)?.group ?? 'classic');
	let form = $state<'sp' | 'gba'>('sp');
</script>

<div class="pick">
	<div class="stage {form}"><Handheld shell={resolveShell(prefs.shell, prefs.plastic, side)} {form} /></div>
	<div class="side">
		<div class="bars">
			<div class="seg" role="group" aria-label="How you hold it">
				<button type="button" aria-pressed={form === 'sp'} onclick={() => (form = 'sp')}>Upright</button>
				<button type="button" aria-pressed={form === 'gba'} onclick={() => (form = 'gba')}>Sideways</button>
			</div>
			<div class="seg" role="group" aria-label="Plastic">
				<button type="button" aria-pressed={prefs.plastic === 'solid'} onclick={() => onchange({ ...prefs, plastic: 'solid' })}>Solid</button>
				<button type="button" aria-pressed={prefs.plastic === 'clear'} onclick={() => onchange({ ...prefs, plastic: 'clear' })}>Clear</button>
			</div>
			<div class="seg" role="tablist" aria-label="Editions">
				{#each groups as [id, label] (id)}<button type="button" role="tab" aria-selected={group === id} onclick={() => (group = id)}>{label}</button>{/each}
			</div>
		</div>
		<div class="shells" role="radiogroup" aria-label="Shell">
			{#each SHELLS.filter((s) => s.group === group) as s (s.id)}
				<button type="button" role="radio" aria-checked={prefs.shell === s.id} onclick={() => onchange({ ...prefs, shell: s.id })}>
					<Handheld shell={resolveShell(s.id, prefs.plastic, side)} form={form === 'sp' ? 'pad' : 'gba'} />
					<span>{s.label}</span>
				</button>
			{/each}
		</div>
	</div>
</div>

<style>
	.pick {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr);
		gap: 1.5rem;
		min-height: 0;
	}
	.stage {
		width: min(20rem, (100dvh - 13rem) * 0.643); /* the SP's 390:606 in the height there is */
	}
	.stage.gba {
		width: clamp(20rem, 32vw, 34rem);
		align-self: start;
	}
	.stage {
		rotate: -3deg;
		margin: 0.6rem 0.8rem;
	}
	.side {
		display: flex;
		flex-direction: column;
		gap: 0.9rem;
		min-width: 0;
		min-height: 0;
	}
	.bars {
		display: flex;
		flex-wrap: wrap;
		gap: 0.6rem;
	}
	.shells {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(8.5rem, 1fr));
		gap: 0.7rem;
		align-content: start;
		grid-auto-rows: max-content;
		min-height: 0;
		padding: 3px;
		overflow-y: auto;
		scrollbar-width: thin;
	}
	.shells button {
		display: flex;
		flex-direction: column;
		align-items: stretch;
		gap: 0.5rem;
		min-width: 0;
		height: auto;
		padding: 0.6rem 0.6rem 0.5rem;
		border: 0;
		border-radius: 0;
		background: var(--black);
		color: var(--cream);
		font: 400 0.95rem/1.15 var(--poster);
		text-align: center;
	}
	.shells button:nth-child(odd) {
		clip-path: polygon(0 5px, 100% 0, 98.6% 100%, 1% calc(100% - 4px));
	}
	.shells button:nth-child(even) {
		clip-path: polygon(1% 0, 99% 4px, 100% calc(100% - 4px), 0 100%);
	}
	.shells button:hover {
		background: var(--raised);
	}
	.shells button:focus-visible {
		outline-offset: -4px;
	}
	.shells button[aria-checked='true'] {
		background: var(--cream);
		color: var(--black);
	}
	@media (max-width: 1150px) {
		.shells {
			overflow: visible;
		}
	}
	@media (max-width: 767px) {
		.pick {
			grid-template-columns: minmax(0, 1fr);
			gap: 1rem;
		}
		.stage {
			width: min(13rem, 100%);
			justify-self: center;
		}
		.stage.gba {
			width: 100%;
			margin-inline: 0;
		}
		.shells {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
