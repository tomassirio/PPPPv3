<script module lang="ts">
	export type Part = 'picture' | 'character';
</script>

<script lang="ts">
	// Your trainer card's Edit. On the left, you as others see you, with your handle; on the right, every
	// picture or character to pick from. A pick is saved at once. Whoever opens it calls edit(part).
	import { spriteSheet, type Game, type Pib, type Side } from '#lib/api.ts';
	import Avatar from '#lib/Avatar.svelte';
	import AvatarPick from '#lib/AvatarPick.svelte';
	import HandleForm from '#lib/HandleForm.svelte';
	import TrainerPicker from '#lib/TrainerPicker.svelte';
	import { icons } from '#lib/icons.ts';
	import { live } from '#lib/live.svelte.ts';

	/** game: the current run's; without one there is no character to dress. */
	let { pib, game, side, sprite, onpib, onsprite }: { pib: Pib; game?: Game; side?: Side; sprite: string; onpib: (p: Pib) => void; onsprite: (sprite: string) => void } = $props();

	let el: HTMLDialogElement;
	let part = $state<Part>('picture');
	let shown = $state(false);
	let error = $state('');

	export function edit(which: Part) {
		part = which;
		error = '';
		shown = true;
		el.showModal();
	}
	function picked(p: Pib) {
		error = '';
		live.picture = p.picture ?? '';
		onpib(p);
	}
	const fail = (m: string) => (error = m);
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog class="framed edge edit" data-side={side} bind:this={el} aria-label="Edit your trainer card" onclose={() => (shown = false)} onclick={(e) => e.target === el && el.close()}>
	{#if shown}
		<div class="in">
			<section class="you" aria-label="You">
				<div class="stage">
					{#if pib.picture?.startsWith('/')}<img class="mon" src={pib.picture} alt="" />
					{:else}<span class="face"><Avatar name={pib.name} picture={pib.picture} /></span>{/if}
					{#if game}<span class="spr" style:background-image="url({spriteSheet(game, sprite || 'brendan')})" aria-hidden="true"></span>{/if}
				</div>
				<div class="who">
					<b>{pib.name}</b>
					<HandleForm />
				</div>
			</section>
			<section class="pick">
				<header>
					{#if game}
						<div class="seg" role="tablist" aria-label="What to change">
							<button type="button" role="tab" aria-selected={part === 'picture'} onclick={() => (part = 'picture')}>Picture</button>
							<button type="button" role="tab" aria-selected={part === 'character'} onclick={() => (part = 'character')}>Character</button>
						</div>
					{:else}<b>Picture</b>{/if}
					<button type="button" class="close" aria-label="Close" onclick={() => el.close()}>
						<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d={icons.close} /></svg>
					</button>
				</header>
				{#if error}<p class="down" role="alert">{error}</p>{/if}
				{#if part === 'character' && game}
					<TrainerPicker {game} current={sprite} onchange={(s) => ((error = ''), onsprite(s))} onerror={fail} />
				{:else}
					<AvatarPick {pib} onchange={picked} onerror={fail} />
				{/if}
			</section>
		</div>
	{/if}
</dialog>

<style>
	.edit {
		box-sizing: border-box;
		width: min(860px, calc(100vw - 2rem));
		height: min(600px, calc(100dvh - 2rem)); /* the same for both parts: no jump between them */
		padding: 0;
		border: 1px solid var(--border-strong);
		border-radius: 16px;
		background: var(--panel);
		color: var(--text);
		overflow: hidden;
		outline: none; /* it takes the focus when it opens */
	}
	.edit::backdrop {
		background: var(--scrim);
		backdrop-filter: blur(3px);
	}
	.in {
		height: 100%;
		display: grid;
		grid-template-columns: 264px minmax(0, 1fr);
	}
	.you {
		display: flex;
		flex-direction: column;
		background: var(--sunk);
		border-right: 1px solid var(--rule);
	}
	/* You, in your side's scenery: your Pokémon (or photo) and your character. */
	.stage {
		position: relative;
		flex: 1;
		min-height: 0;
		display: grid;
		place-items: center;
		background: var(--face-bg) center / cover;
		overflow: hidden;
	}
	.face {
		width: 168px;
		height: 168px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		overflow: hidden;
		background: var(--accent);
		color: var(--accent-ink);
		font-size: 3rem;
		font-weight: 700;
		box-shadow:
			0 0 0 4px var(--accent),
			0 10px 28px rgb(0 0 0 / 0.5);
	}
	.mon {
		width: 192px;
		height: 192px;
		image-rendering: pixelated;
		filter: drop-shadow(0 8px 10px rgb(0 0 0 / 0.45));
	}
	.stage .spr {
		position: absolute;
		right: 22px;
		bottom: 14px;
		filter: drop-shadow(0 4px 4px rgb(0 0 0 / 0.55));
	}
	.who {
		flex: none;
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 0.75rem;
		padding: 1.1rem;
	}
	.who > b {
		font-size: 1.25rem;
		line-height: 1.2;
		overflow-wrap: anywhere;
	}
	.pick {
		min-width: 0;
		min-height: 0;
		display: flex;
		flex-direction: column;
	}
	header {
		flex: none;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
		padding: 0.9rem 1rem 0.75rem;
	}
	.close {
		flex: none;
		display: grid;
		place-items: center;
		width: 36px;
		min-height: 36px;
		padding: 0;
		border: 0;
		border-radius: 50%;
		background: transparent;
		color: var(--muted);
	}
	.close:hover {
		background: var(--raised);
		color: var(--text);
	}
	.down {
		margin: 0 1rem 0.5rem;
	}

	/* Both pickers: a row of groups, then tiles that scroll. */
	.pick :global(.groups) {
		flex: none;
		display: flex;
		align-items: center;
		gap: 1.1rem;
		padding: 0 1rem;
		border-bottom: 1px solid var(--rule);
		overflow-x: auto;
		scrollbar-width: none;
	}
	.pick :global(.groups button) {
		flex: none;
		min-height: 38px;
		padding: 0;
		border: 0;
		border-bottom: 2px solid transparent;
		border-radius: 0;
		background: none;
		color: var(--muted);
		font-size: 0.85rem;
	}
	.pick :global(.groups button:hover) {
		color: var(--text);
	}
	.pick :global(.groups [aria-selected='true']) {
		border-color: var(--accent);
		color: var(--text);
	}
	.pick :global(.tiles) {
		position: relative;
		flex: 1;
		min-height: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(80px, 1fr));
		grid-auto-rows: max-content;
		align-content: start;
		gap: 6px;
		padding: 0.8rem 1rem 1rem;
		overflow-y: auto;
		scrollbar-width: thin;
		scrollbar-color: var(--border-strong) transparent;
	}
	.pick :global(.tiles button) {
		min-width: 0;
		min-height: 80px;
		padding: 6px 4px;
		border: 0;
		border-radius: 12px;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 4px;
		background: transparent;
		color: var(--text-2);
		font-size: 0.72rem;
		font-weight: 500;
	}
	.pick :global(.tiles button:hover) {
		background: var(--raised);
	}
	.pick :global(.tiles [aria-checked='true']) {
		background: var(--face-bg) center / cover;
		box-shadow: inset 0 0 0 2px var(--accent);
		color: #fff;
	}
	/* A character from its sheet (nine frames of 16×32), three times its size, without the air above. */
	.edit :global(.spr) {
		flex: none;
		width: 48px;
		height: 72px;
		background-repeat: no-repeat;
		background-size: 432px 96px;
		background-position: 0 100%;
		image-rendering: pixelated;
	}

	/* Phones: you on top, in a row. */
	@media (max-width: 700px) {
		.edit {
			width: calc(100vw - 1rem);
			height: calc(100dvh - 1rem);
			max-width: none;
			max-height: none;
		}
		.in {
			grid-template: auto minmax(0, 1fr) / minmax(0, 1fr);
		}
		.you {
			flex-direction: row;
			border-right: 0;
			border-bottom: 1px solid var(--rule);
		}
		.stage {
			flex: 0 0 136px;
			min-height: 136px;
		}
		.face {
			width: 88px;
			height: 88px;
			font-size: 1.7rem;
		}
		.mon {
			width: 128px;
			height: 128px;
		}
		.pick :global(.tiles) {
			grid-template-columns: repeat(auto-fill, minmax(72px, 1fr));
		}
		.stage .spr {
			right: 4px;
			bottom: 4px;
			scale: 0.667;
			transform-origin: 100% 100%;
		}
		.who {
			flex: 1;
			min-width: 0;
			align-content: center;
			gap: 0.5rem;
			padding: 0.8rem;
		}
	}
</style>
