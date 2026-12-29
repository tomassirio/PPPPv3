<script lang="ts">
	// Your own Pokémon's stat card on /play: a tap on one in the party opens it, as a window with the
	// party's sprites on top to switch. The card is the foe's (BattleFoe, mode "own"); the numbers come
	// from the running game when it opens and again whenever the party changes. In a battle, "Send out"
	// has the game's own menus pick it (the brain's gen3.Switcher), when they would let you.
	import { untrack } from 'svelte';
	import { fly } from 'svelte/transition';
	import { effects } from '#lib/calm.svelte.ts';
	import { live } from '#lib/live.svelte.ts';
	import * as brain from '#lib/api.ts';
	import BattleFoe from '#lib/BattleFoe.svelte';
	import { icons } from '#lib/icons.ts';
	import { ailment, monKeys } from '#lib/party.ts';

	// pick: the key (monKeys) of the one on show; null: closed.
	let { party, pick = $bindable(), linked = false }: { party: brain.Progress['party']; pick: string | null; linked?: boolean } = $props();

	let el: HTMLDialogElement | undefined = $state();
	let mons = $state<brain.FoeMon[]>([]);
	let err = $state('');

	// Eggs have no card. Keys without them on both sides, so clones match too.
	const hatched = $derived(party.filter((m) => !m.egg));
	const keys = $derived(monKeys(hatched));
	const at = $derived(pick === null ? -1 : keys.indexOf(pick));
	const mon = $derived(pick === null ? undefined : mons[monKeys(mons).indexOf(pick)]);

	$effect(() => {
		if (pick !== null && !el?.open) el?.showModal();
	});
	let asked = 0;
	$effect(() => {
		void party;
		if (pick === null) return;
		untrack(() => {
			const n = ++asked;
			brain.partyCards().then(
				(m) => n === asked && ((mons = m), (err = '')),
				(e) => n === asked && (err = e.message)
			);
		});
	});

	// The card comes in from the side of the one picked.
	let way = $state(1);
	function show(i: number) {
		way = i > at ? 1 : -1;
		err = '';
		pick = keys[i];
	}

	const own = $derived(at < 0 ? undefined : hatched[at]);
	const canSend = $derived(!!live.foe && !live.foe.wally && !linked && !!own?.personality && own.hp > 0 && !live.foe.out?.includes(own.personality));
	let sending = $state(false);
	async function send() {
		if (sending || !own?.personality) return;
		sending = true;
		err = '';
		try {
			await brain.sendOut(own.personality);
			el?.close();
		} catch (e) {
			err = (e as Error).message;
		} finally {
			sending = false;
		}
	}

	function closed() {
		err = '';
		pick = null;
		// The browser gives the focus back to the party's button, which would keep the game's keys.
		(document.activeElement as HTMLElement | null)?.blur();
	}
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog class="hp-dialog edge mon-stats" bind:this={el} aria-label="Your Pokémon" onclose={closed} onclick={(e) => e.target === el && el.close()}>
	{#if pick !== null}
		<div class="in">
			<div class="top">
				<div class="tabs" role="group" aria-label="Your party">
					{#each hatched as m, i (keys[i])}
						<button type="button" class:fainted={ailment(m) === 'FNT'} aria-pressed={i === at} aria-label={m.nick || `No. ${m.dex}`} onclick={() => show(i)}>
							<img class="pi" src={brain.dexSprite(m.dex, m.shiny)} alt="" width="40" height="40" />
						</button>
					{/each}
				</div>
				<button type="button" class="x" aria-label="Close" onclick={() => el?.close()}>
					<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" aria-hidden="true"><path d={icons.close} /></svg>
				</button>
			</div>
			{#if mon}
				{#key pick}<div in:fly={{ x: way * 40, duration: effects.calm ? 0 : 260 }}><BattleFoe mode="own" own={mon} nick={own?.nick} /></div>{/key}
			{:else}<p class="muted" role="status">{err || 'Loading…'}</p>{/if}
			{#if canSend}
				<div class="send">
					{#if err && mon}<span role="alert">{err}</span>{/if}
					<button type="button" disabled={sending} onclick={send}>Send out</button>
				</div>
			{/if}
		</div>
	{/if}
</dialog>

<style>
	.mon-stats {
		width: min(680px, calc(100vw - 24px));
		max-height: calc(100dvh - 24px - env(safe-area-inset-top) - env(safe-area-inset-bottom));
		padding: 0;
		overflow-y: auto;
	}
	.in {
		container-type: inline-size;
		padding: 14px 16px 16px;
		overflow-x: clip;
	}
	.send {
		position: sticky;
		bottom: 0;
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: 12px;
		padding-top: 12px;
	}
	.send span {
		padding: 4px 10px;
		background: var(--black);
		color: var(--cream);
		font-size: 0.85rem;
		font-weight: 700;
	}
	p::first-letter,
	.send span::first-letter {
		text-transform: uppercase;
	}
	.send button {
		min-height: 46px;
		padding: 0 26px 2px;
		border: 0;
		border-radius: 0;
		background: var(--accent);
		color: var(--accent-ink);
		font: 400 1.05rem/1 var(--poster);
		clip-path: polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%);
	}
	.top {
		display: flex;
		align-items: center;
		gap: 10px;
		padding-bottom: 12px;
	}
	.tabs {
		flex: 1;
		min-width: 0;
		display: grid;
		grid-template-columns: repeat(6, minmax(0, 52px));
		gap: 6px;
	}
	.tabs button {
		height: 46px;
		min-height: 0;
		padding: 0;
		display: grid;
		place-items: center;
		border-radius: 10px;
		background: var(--sunk);
		transition:
			translate 0.25s cubic-bezier(0.22, 1, 0.36, 1),
			background-color 0.15s;
	}
	.tabs button[aria-pressed='true'] {
		border-color: var(--accent);
		background: var(--accent-soft);
		translate: 0 -3px;
	}
	.tabs .fainted img {
		filter: grayscale(1);
		opacity: 0.5;
	}
	.x {
		flex: none;
		width: 44px;
		height: 44px;
		min-height: 0;
		padding: 0;
		display: grid;
		place-items: center;
		border-radius: 999px;
		color: var(--text-2);
	}
	p {
		margin: 0;
		min-height: 220px;
		display: grid;
		place-items: center;
	}
	@media (max-height: 500px) {
		.in {
			padding-block: 8px 10px;
		}
		.top {
			padding-bottom: 6px;
		}
		.tabs button,
		.x {
			height: 40px;
		}
	}
</style>
